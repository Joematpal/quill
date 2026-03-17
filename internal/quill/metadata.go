package quill

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"charm.land/huh/v2"
	"github.com/joematpal/quill/internal/content"
	"github.com/rs/xid"
)

// ContentMetadata represents metadata for a content item
type ContentMetadata struct {
	ID          string                 `json:"id"` // XID for tracking
	Path        string                 `json:"path"`
	URL         string                 `json:"url"`
	Title       string                 `json:"title"`
	Date        string                 `json:"date"`
	Modified    string                 `json:"modified"`
	Type        string                 `json:"type"`
	Meta        map[string]interface{} `json:"meta"`
	WordCount   int                    `json:"word_count"`
	ReadingTime int                    `json:"reading_time"`
	Tags        []string               `json:"tags"`
	Categories  []string               `json:"categories"`
	Author      string                 `json:"author"`
	Summary     string                 `json:"summary"`
	Draft       bool                   `json:"draft"`
}

// ContentIndex represents the complete content index for navigation/listings
type ContentIndex struct {
	Generated string              `json:"generated"`
	Total     int                 `json:"total"`
	Contents  []ContentMetadata   `json:"contents"`
	Tags      map[string][]string `json:"tags"`    // tag -> content IDs
	Authors   map[string][]string `json:"authors"` // author -> content IDs
	Types     map[string][]string `json:"types"`   // content type -> content IDs
}

// MetadataManager handles metadata operations
type MetadataManager struct {
	config    *Config
	processor *content.Processor
}

// NewMetadataManager creates a new metadata manager
func NewMetadataManager(config *Config) *MetadataManager {
	return &MetadataManager{
		config:    config,
		processor: content.NewProcessor(),
	}
}

// CreateContent creates a new content file with metadata only (no content generation)
func (mm *MetadataManager) CreateContent(contentType string, values map[string]string, interactive bool) (string, error) {
	// Get content type configuration
	ct, exists := mm.config.ContentTypes[contentType]
	if !exists {
		return "", fmt.Errorf("content type '%s' not found. Available: %s",
			contentType, mm.getAvailableTypes())
	}

	// Collect metadata values
	metadata, err := mm.collectMetadata(contentType, ct, values, interactive)
	if err != nil {
		return "", fmt.Errorf("collect metadata: %w", err)
	}

	// Create file with frontmatter only
	filePath, err := mm.createFileWithMetadata(contentType, ct, metadata)
	if err != nil {
		return "", fmt.Errorf("create file: %w", err)
	}

	return filePath, nil
}

// toKebabCase converts a string to kebab-case
func toKebabCase(s string) string {
	// Convert camelCase to kebab-case
	re := regexp.MustCompile(`([a-z0-9])([A-Z])`)
	s = re.ReplaceAllString(s, `${1}-${2}`)

	// Convert spaces and underscores to hyphens
	s = regexp.MustCompile(`[\s_]+`).ReplaceAllString(s, "-")

	// Convert to lowercase
	s = strings.ToLower(s)

	// Remove any non-alphanumeric characters except hyphens
	s = regexp.MustCompile(`[^a-z0-9-]`).ReplaceAllString(s, "")

	// Remove duplicate hyphens and trim
	s = regexp.MustCompile(`-+`).ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")

	return s
}

// CreateContentType creates a new content type in quill.yaml
func (mm *MetadataManager) CreateContentType(name string, interactive bool) error {
	if !interactive {
		return fmt.Errorf("creating content types requires interactive mode")
	}

	if _, exists := mm.config.ContentTypes[name]; exists {
		return fmt.Errorf("content type '%s' already exists", name)
	}

	// Convert content type name to kebab case for consistent naming
	kebabName := toKebabCase(name)

	// Set up dynamic defaults based on content type name
	defaultDirectory := fmt.Sprintf("content/%s/", kebabName)
	defaultTemplate := kebabName
	defaultURLPattern := fmt.Sprintf("/%s/{slug}", kebabName)
	defaultFilenamePattern := "{date}-{slug}.md"

	var directory, template, urlPattern, filenamePattern string
	directory = defaultDirectory
	template = defaultTemplate
	urlPattern = defaultURLPattern
	filenamePattern = defaultFilenamePattern

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Directory").
				Description("Directory where files will be stored").
				Value(&directory).
				Placeholder(defaultDirectory),

			huh.NewInput().
				Title("Template").
				Description("Template file name").
				Value(&template).
				Placeholder(defaultTemplate),

			huh.NewInput().
				Title("URL Pattern").
				Description("URL pattern ({slug} will be replaced)").
				Value(&urlPattern).
				Placeholder(defaultURLPattern),

			huh.NewInput().
				Title("Filename Pattern").
				Description("Filename pattern ({slug}, {date} available)").
				Value(&filenamePattern).
				Placeholder(defaultFilenamePattern),
		),
	)

	if err := form.Run(); err != nil {
		return fmt.Errorf("form error: %w", err)
	}

	// Create the content type
	contentType := &ContentType{
		Directory:       directory,
		Template:        template,
		URLPattern:      urlPattern,
		FilenamePattern: filenamePattern,
		Metadata:        make(map[string]interface{}),
	}

	// Collect default metadata interactively
	if err := mm.collectDefaultMetadata(contentType); err != nil {
		return fmt.Errorf("collect default metadata: %w", err)
	}

	// Add to config
	if mm.config.ContentTypes == nil {
		mm.config.ContentTypes = make(map[string]*ContentType)
	}
	mm.config.ContentTypes[name] = contentType

	fmt.Printf("✅ Created content type '%s'\n", name)
	return nil
}

// GenerateContentIndex creates a complete content index JSON
func (mm *MetadataManager) GenerateContentIndex() (*ContentIndex, error) {
	pages, err := mm.processor.ProcessDirectory(mm.config.Build.Content)
	if err != nil {
		return nil, fmt.Errorf("process content directory: %w", err)
	}

	index := &ContentIndex{
		Generated: time.Now().Format(time.RFC3339),
		Contents:  make([]ContentMetadata, 0, len(pages)),
		Tags:      make(map[string][]string),
		Authors:   make(map[string][]string),
		Types:     make(map[string][]string),
	}

	for _, page := range pages {
		metadata, err := mm.extractMetadata(page)
		if err != nil {
			return nil, fmt.Errorf("extract metadata for %s: %w", page.Path, err)
		}

		// Skip drafts in production
		if metadata.Draft {
			continue
		}

		index.Contents = append(index.Contents, *metadata)

		// Update content ID lists
		for _, tag := range metadata.Tags {
			index.Tags[tag] = append(index.Tags[tag], metadata.ID)
		}
		if metadata.Author != "" {
			index.Authors[metadata.Author] = append(index.Authors[metadata.Author], metadata.ID)
		}
		index.Types[metadata.Type] = append(index.Types[metadata.Type], metadata.ID)
	}

	// Sort by date (newest first)
	sort.Slice(index.Contents, func(i, j int) bool {
		return index.Contents[i].Date > index.Contents[j].Date
	})

	index.Total = len(index.Contents)
	return index, nil
}

// SaveContentIndex saves the content index as JSON files
func (mm *MetadataManager) SaveContentIndex(index *ContentIndex) error {
	outputDir := mm.config.Build.Output
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	// Save complete index
	if err := mm.saveJSON(filepath.Join(outputDir, "content-index.json"), index); err != nil {
		return fmt.Errorf("save content index: %w", err)
	}

	// Save indexes by content type
	typeGroups := mm.groupByType(index.Contents)
	for contentType, contents := range typeGroups {
		// Get content IDs for this type
		var contentIDs []string
		for _, content := range contents {
			contentIDs = append(contentIDs, content.ID)
		}

		typeIndex := &ContentIndex{
			Generated: index.Generated,
			Total:     len(contents),
			Contents:  contents,
			Tags:      make(map[string][]string),
			Authors:   make(map[string][]string),
			Types:     map[string][]string{contentType: contentIDs},
		}

		// Recalculate ID lists for this type
		for _, content := range contents {
			for _, tag := range content.Tags {
				typeIndex.Tags[tag] = append(typeIndex.Tags[tag], content.ID)
			}
			if content.Author != "" {
				typeIndex.Authors[content.Author] = append(typeIndex.Authors[content.Author], content.ID)
			}
		}

		filename := fmt.Sprintf("%s-index.json", contentType)
		if err := mm.saveJSON(filepath.Join(outputDir, filename), typeIndex); err != nil {
			return fmt.Errorf("save %s index: %w", contentType, err)
		}
	}

	return nil
}

// GetMetadata retrieves metadata for a specific content file
func (mm *MetadataManager) GetMetadata(relativePath string) (*ContentMetadata, error) {
	fullPath := filepath.Join(mm.config.Build.Content, relativePath)
	page, err := mm.processor.ProcessFile(fullPath, mm.config.Build.Content)
	if err != nil {
		return nil, fmt.Errorf("process file: %w", err)
	}

	return mm.extractMetadata(page)
}

// UpdateMetadata updates metadata in a content file
func (mm *MetadataManager) UpdateMetadata(relativePath string, newMeta map[string]interface{}) error {
	fullPath := filepath.Join(mm.config.Build.Content, relativePath)

	// Read current file
	content, err := os.ReadFile(fullPath)
	if err != nil {
		return fmt.Errorf("read file: %w", err)
	}

	// Update frontmatter
	updatedContent, err := mm.updateFrontmatter(string(content), newMeta)
	if err != nil {
		return fmt.Errorf("update frontmatter: %w", err)
	}

	// Write back to file
	if err := os.WriteFile(fullPath, []byte(updatedContent), 0644); err != nil {
		return fmt.Errorf("write file: %w", err)
	}

	return nil
}

// DeleteContent removes a content file
func (mm *MetadataManager) DeleteContent(relativePath string) error {
	fullPath := filepath.Join(mm.config.Build.Content, relativePath)
	if err := os.Remove(fullPath); err != nil {
		return fmt.Errorf("delete file: %w", err)
	}
	return nil
}

// ListContentTypes lists all available content types
func (mm *MetadataManager) ListContentTypes() {
	fmt.Println("Available content types:")
	for name, ct := range mm.config.ContentTypes {
		fmt.Printf("  %s:\n", name)
		fmt.Printf("    Directory: %s\n", ct.Directory)
		fmt.Printf("    Template: %s\n", ct.Template)
		fmt.Printf("    URL Pattern: %s\n", ct.URLPattern)
		fmt.Printf("    Filename Pattern: %s\n", ct.FilenamePattern)
		if len(ct.Metadata) > 0 {
			fmt.Printf("    Metadata:\n")
			for key, value := range ct.Metadata {
				fmt.Printf("      %s: %v\n", key, value)
			}
		}
		fmt.Println()
	}
}

// Helper methods

func (mm *MetadataManager) collectMetadata(contentType string, ct *ContentType, provided map[string]string, interactive bool) (map[string]interface{}, error) {
	metadata := make(map[string]interface{})

	// Start with defaults
	for key, value := range ct.Metadata {
		metadata[key] = value
	}

	// Override with provided values
	for key, value := range provided {
		metadata[key] = value
	}

	// Interactive collection if needed
	if interactive {
		var title string

		// Always ask for title
		if _, exists := metadata["title"]; !exists {
			titleForm := huh.NewForm(
				huh.NewGroup(
					huh.NewInput().
						Title(fmt.Sprintf("Title for %s", contentType)).
						Value(&title).
						Validate(func(s string) error {
							if s == "" {
								return fmt.Errorf("title is required")
							}
							return nil
						}),
				),
			)

			if err := titleForm.Run(); err != nil {
				return nil, err
			}
			metadata["title"] = title
		}

		// Type-specific fields
		if err := mm.promptForTypeFields(contentType, metadata); err != nil {
			return nil, err
		}
	}

	return metadata, nil
}

func (mm *MetadataManager) promptForTypeFields(contentType string, metadata map[string]interface{}) error {
	switch contentType {
	case "post":
		var author, summary, tagsStr string
		var isDraft bool

		form := huh.NewForm(
			huh.NewGroup(
				huh.NewInput().Title("Author").Value(&author),
				huh.NewText().Title("Summary").Value(&summary),
				huh.NewInput().Title("Tags (comma-separated)").Value(&tagsStr),
				huh.NewConfirm().Title("Save as draft?").Value(&isDraft),
			),
		)

		if err := form.Run(); err != nil {
			return err
		}

		if author != "" {
			metadata["author"] = author
		}
		if summary != "" {
			metadata["summary"] = summary
		}
		if tagsStr != "" {
			tags := strings.Split(tagsStr, ",")
			for i, tag := range tags {
				tags[i] = strings.TrimSpace(tag)
			}
			metadata["tags"] = tags
		}
		metadata["draft"] = isDraft

	case "project":
		var status, techStr, githubURL, liveURL string
		var featured bool

		form := huh.NewForm(
			huh.NewGroup(
				huh.NewSelect[string]().
					Title("Status").
					Value(&status).
					Options(huh.NewOptions("planning", "in-progress", "completed", "on-hold")...),
				huh.NewInput().Title("Tech Stack (comma-separated)").Value(&techStr),
				huh.NewInput().Title("GitHub URL").Value(&githubURL),
				huh.NewInput().Title("Live URL").Value(&liveURL),
				huh.NewConfirm().Title("Featured?").Value(&featured),
			),
		)

		if err := form.Run(); err != nil {
			return err
		}

		metadata["status"] = status
		if techStr != "" {
			tech := strings.Split(techStr, ",")
			for i, t := range tech {
				tech[i] = strings.TrimSpace(t)
			}
			metadata["tech_stack"] = tech
		}
		if githubURL != "" {
			metadata["github_url"] = githubURL
		}
		if liveURL != "" {
			metadata["live_url"] = liveURL
		}
		metadata["featured"] = featured
	}

	return nil
}

func (mm *MetadataManager) collectDefaultMetadata(ct *ContentType) error {
	var addMetadata bool
	if err := huh.NewConfirm().Title("Add default metadata?").Value(&addMetadata).Run(); err != nil {
		return err
	}

	if !addMetadata {
		return nil
	}

	for {
		var fieldName, fieldValue string
		var addAnother bool

		form := huh.NewForm(
			huh.NewGroup(
				huh.NewInput().Title("Field Name").Value(&fieldName),
				huh.NewInput().Title("Default Value").Value(&fieldValue),
				huh.NewConfirm().Title("Add another?").Value(&addAnother),
			),
		)

		if err := form.Run(); err != nil {
			return err
		}

		if fieldName != "" {
			ct.Metadata[fieldName] = fieldValue
		}

		if !addAnother {
			break
		}
	}

	return nil
}

func (mm *MetadataManager) createFileWithMetadata(contentType string, ct *ContentType, metadata map[string]interface{}) (string, error) {
	// Generate filename
	filename := mm.generateFilename(ct.FilenamePattern, metadata)

	// Create target directory
	targetDir := ct.Directory
	if !filepath.IsAbs(targetDir) {
		targetDir = filepath.Join(mm.config.Build.Content, strings.TrimPrefix(targetDir, "content/"))
	}

	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return "", fmt.Errorf("create directory: %w", err)
	}

	filePath := filepath.Join(targetDir, filename)

	// Generate frontmatter only
	frontmatter := mm.generateFrontmatter(contentType, metadata)

	// Write minimal content (just frontmatter + title)
	content := frontmatter + "\n"
	if title, ok := metadata["title"].(string); ok {
		content += fmt.Sprintf("# %s\n\nContent goes here...\n", title)
	}

	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		return "", fmt.Errorf("write file: %w", err)
	}

	return filePath, nil
}

func (mm *MetadataManager) generateFilename(pattern string, metadata map[string]interface{}) string {
	filename := pattern

	// Replace {date}
	if strings.Contains(filename, "{date}") {
		filename = strings.ReplaceAll(filename, "{date}", time.Now().Format("2006-01-02"))
	}

	// Replace {slug}
	if strings.Contains(filename, "{slug}") {
		slug := "new-content"
		if title, ok := metadata["title"].(string); ok {
			slug = mm.slugify(title)
		}
		filename = strings.ReplaceAll(filename, "{slug}", slug)
	}

	return filename
}

func (mm *MetadataManager) generateFrontmatter(contentType string, metadata map[string]interface{}) string {
	var lines []string
	lines = append(lines, "---")

	// Required fields first
	if title, ok := metadata["title"].(string); ok {
		lines = append(lines, fmt.Sprintf("title: \"%s\"", title))
	}
	lines = append(lines, fmt.Sprintf("date: \"%s\"", time.Now().Format("2006-01-02")))
	lines = append(lines, fmt.Sprintf("type: \"%s\"", contentType))

	// Other metadata
	for key, value := range metadata {
		if key == "title" {
			continue
		}

		switch v := value.(type) {
		case string:
			if v != "" {
				lines = append(lines, fmt.Sprintf("%s: \"%s\"", key, v))
			}
		case bool:
			lines = append(lines, fmt.Sprintf("%s: %t", key, v))
		case []string:
			if len(v) > 0 {
				lines = append(lines, fmt.Sprintf("%s:", key))
				for _, item := range v {
					lines = append(lines, fmt.Sprintf("  - \"%s\"", item))
				}
			}
		}
	}

	lines = append(lines, "---")
	return strings.Join(lines, "\n")
}

func (mm *MetadataManager) extractMetadata(page *content.Page) (*ContentMetadata, error) {
	// Get file info
	var modified string
	if info, err := os.Stat(page.Path); err == nil {
		modified = info.ModTime().Format(time.RFC3339)
	}

	// Generate or get existing XID from metadata
	var contentID string
	if id, ok := page.Meta["id"].(string); ok && id != "" {
		_, err := xid.FromString(id)
		if err != nil {
			return nil, err
		}
		contentID = id
	} else {
		contentID = xid.New().String()
	}

	metadata := &ContentMetadata{
		ID:       contentID,
		Path:     page.Path,
		URL:      page.URL,
		Title:    page.Title,
		Date:     page.Date,
		Modified: modified,
		Meta:     page.Meta,
		Type:     mm.inferContentType(page.Path),
	}

	// Extract fields from meta
	if author, ok := page.Meta["author"].(string); ok {
		metadata.Author = author
	}
	if summary, ok := page.Meta["summary"].(string); ok {
		metadata.Summary = summary
	}
	if draft, ok := page.Meta["draft"].(bool); ok {
		metadata.Draft = draft
	}

	// Extract arrays
	if tagsInterface, ok := page.Meta["tags"]; ok {
		if tags, ok := tagsInterface.([]interface{}); ok {
			for _, tag := range tags {
				if tagStr, ok := tag.(string); ok {
					metadata.Tags = append(metadata.Tags, tagStr)
				}
			}
		}
	}

	// Calculate reading stats
	wordCount := mm.countWords(page.Content)
	metadata.WordCount = wordCount
	metadata.ReadingTime = max(1, wordCount/200)

	return metadata, nil
}

func (mm *MetadataManager) updateFrontmatter(content string, newMeta map[string]interface{}) (string, error) {
	parts := strings.Split(content, "---")
	if len(parts) < 3 {
		return "", fmt.Errorf("invalid frontmatter format")
	}

	// Generate new frontmatter
	var lines []string
	lines = append(lines, "---")

	for key, value := range newMeta {
		switch v := value.(type) {
		case string:
			lines = append(lines, fmt.Sprintf("%s: \"%s\"", key, v))
		case bool:
			lines = append(lines, fmt.Sprintf("%s: %t", key, v))
		case []string:
			if len(v) > 0 {
				lines = append(lines, fmt.Sprintf("%s:", key))
				for _, item := range v {
					lines = append(lines, fmt.Sprintf("  - \"%s\"", item))
				}
			}
		}
	}
	lines = append(lines, "---")

	newFrontmatter := strings.Join(lines, "\n")
	bodyContent := strings.Join(parts[2:], "---")

	return newFrontmatter + "\n" + bodyContent, nil
}

func (mm *MetadataManager) inferContentType(path string) string {
	dir := filepath.Dir(path)
	if strings.Contains(dir, "posts") {
		return "post"
	}
	if strings.Contains(dir, "projects") {
		return "project"
	}
	if strings.Contains(dir, "tutorials") {
		return "tutorial"
	}
	return "page"
}

func (mm *MetadataManager) countWords(content string) int {
	// Remove frontmatter
	if parts := strings.Split(content, "---"); len(parts) >= 3 {
		content = strings.Join(parts[2:], "---")
	}
	return len(strings.Fields(content))
}

func (mm *MetadataManager) groupByType(contents []ContentMetadata) map[string][]ContentMetadata {
	groups := make(map[string][]ContentMetadata)
	for _, content := range contents {
		groups[content.Type] = append(groups[content.Type], content)
	}
	return groups
}

func (mm *MetadataManager) saveJSON(path string, data interface{}) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}

func (mm *MetadataManager) getAvailableTypes() string {
	var types []string
	for name := range mm.config.ContentTypes {
		types = append(types, name)
	}
	return strings.Join(types, ", ")
}

func (mm *MetadataManager) slugify(s string) string {
	result := strings.ToLower(s)
	result = strings.ReplaceAll(result, " ", "-")
	var cleaned strings.Builder
	for _, r := range result {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			cleaned.WriteRune(r)
		}
	}
	result = cleaned.String()
	for strings.Contains(result, "--") {
		result = strings.ReplaceAll(result, "--", "-")
	}
	return strings.Trim(result, "-")
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
