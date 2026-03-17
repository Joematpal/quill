package content

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// ContentMetadata represents metadata for content management
type ContentMetadata struct {
	// Core fields
	Path     string `json:"path"`
	URL      string `json:"url"`
	Title    string `json:"title"`
	Date     string `json:"date"`
	Modified string `json:"modified"`
	Type     string `json:"type"`

	// Extended metadata from frontmatter
	Meta map[string]interface{} `json:"meta"`

	// Content info
	WordCount   int      `json:"word_count"`
	ReadingTime int      `json:"reading_time"` // in minutes
	Tags        []string `json:"tags"`
	Categories  []string `json:"categories"`
	Author      string   `json:"author"`
	Summary     string   `json:"summary"`
	Draft       bool     `json:"draft"`
}

// ContentIndex represents the complete content index for navigation/listings
type ContentIndex struct {
	Generated string            `json:"generated"`
	Total     int               `json:"total"`
	Contents  []ContentMetadata `json:"contents"`
	Tags      map[string]int    `json:"tags"`    // tag -> count
	Authors   map[string]int    `json:"authors"` // author -> count
	Types     map[string]int    `json:"types"`   // content type -> count
}

// MetadataManager handles metadata operations
type MetadataManager struct {
	processor  *Processor
	contentDir string
	outputDir  string
}

// NewMetadataManager creates a new metadata manager
func NewMetadataManager(contentDir, outputDir string) *MetadataManager {
	return &MetadataManager{
		processor:  NewProcessor(),
		contentDir: contentDir,
		outputDir:  outputDir,
	}
}

// ExtractMetadata extracts metadata from a page
func (mm *MetadataManager) ExtractMetadata(page *Page) (*ContentMetadata, error) {
	// Get file info for modification time
	fileInfo, err := os.Stat(page.Path)
	if err != nil {
		return nil, fmt.Errorf("get file info: %w", err)
	}

	metadata := &ContentMetadata{
		Path:     page.Path,
		URL:      page.URL,
		Title:    page.Title,
		Date:     page.Date,
		Modified: fileInfo.ModTime().Format(time.RFC3339),
		Meta:     page.Meta,
		Type:     mm.inferContentType(page.Path),
	}

	// Extract additional fields from meta
	if author, ok := page.Meta["author"].(string); ok {
		metadata.Author = author
	}

	if summary, ok := page.Meta["summary"].(string); ok {
		metadata.Summary = summary
	}

	if draft, ok := page.Meta["draft"].(bool); ok {
		metadata.Draft = draft
	}

	// Extract tags
	if tagsInterface, ok := page.Meta["tags"]; ok {
		if tags, ok := tagsInterface.([]interface{}); ok {
			for _, tag := range tags {
				if tagStr, ok := tag.(string); ok {
					metadata.Tags = append(metadata.Tags, tagStr)
				}
			}
		}
	}

	// Extract categories
	if categoriesInterface, ok := page.Meta["categories"]; ok {
		if categories, ok := categoriesInterface.([]interface{}); ok {
			for _, category := range categories {
				if catStr, ok := category.(string); ok {
					metadata.Categories = append(metadata.Categories, catStr)
				}
			}
		}
	}

	// Calculate word count and reading time
	wordCount := mm.countWords(page.Content)
	metadata.WordCount = wordCount
	metadata.ReadingTime = mm.calculateReadingTime(wordCount)

	return metadata, nil
}

// GenerateContentIndex creates a complete content index
func (mm *MetadataManager) GenerateContentIndex() (*ContentIndex, error) {
	pages, err := mm.processor.ProcessDirectory(mm.contentDir)
	if err != nil {
		return nil, fmt.Errorf("process content directory: %w", err)
	}

	index := &ContentIndex{
		Generated: time.Now().Format(time.RFC3339),
		Contents:  make([]ContentMetadata, 0, len(pages)),
		Tags:      make(map[string]int),
		Authors:   make(map[string]int),
		Types:     make(map[string]int),
	}

	for _, page := range pages {
		metadata, err := mm.ExtractMetadata(page)
		if err != nil {
			return nil, fmt.Errorf("extract metadata for %s: %w", page.Path, err)
		}

		// Skip drafts in production
		if metadata.Draft && !mm.isDevMode() {
			continue
		}

		index.Contents = append(index.Contents, *metadata)

		// Update counts
		for _, tag := range metadata.Tags {
			index.Tags[tag]++
		}

		if metadata.Author != "" {
			index.Authors[metadata.Author]++
		}

		index.Types[metadata.Type]++
	}

	// Sort contents by date (newest first)
	sort.Slice(index.Contents, func(i, j int) bool {
		return index.Contents[i].Date > index.Contents[j].Date
	})

	index.Total = len(index.Contents)
	return index, nil
}

// SaveContentIndex saves the content index as JSON
func (mm *MetadataManager) SaveContentIndex(index *ContentIndex) error {
	// Ensure output directory exists
	if err := os.MkdirAll(mm.outputDir, 0755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	// Save complete index
	indexPath := filepath.Join(mm.outputDir, "content-index.json")
	if err := mm.saveJSON(indexPath, index); err != nil {
		return fmt.Errorf("save content index: %w", err)
	}

	// Save separate files for different content types
	typeGroups := mm.groupByType(index.Contents)
	for contentType, contents := range typeGroups {
		typeIndex := &ContentIndex{
			Generated: index.Generated,
			Total:     len(contents),
			Contents:  contents,
			Tags:      make(map[string]int),
			Authors:   make(map[string]int),
			Types:     map[string]int{contentType: len(contents)},
		}

		// Recalculate counts for this type
		for _, content := range contents {
			for _, tag := range content.Tags {
				typeIndex.Tags[tag]++
			}
			if content.Author != "" {
				typeIndex.Authors[content.Author]++
			}
		}

		typePath := filepath.Join(mm.outputDir, fmt.Sprintf("%s-index.json", contentType))
		if err := mm.saveJSON(typePath, typeIndex); err != nil {
			return fmt.Errorf("save %s index: %w", contentType, err)
		}
	}

	return nil
}

// GetMetadata retrieves metadata for a specific content file
func (mm *MetadataManager) GetMetadata(relativePath string) (*ContentMetadata, error) {
	fullPath := filepath.Join(mm.contentDir, relativePath)
	page, err := mm.processor.ProcessFile(fullPath, mm.contentDir)
	if err != nil {
		return nil, fmt.Errorf("process file: %w", err)
	}

	return mm.ExtractMetadata(page)
}

// UpdateMetadata updates metadata in a content file
func (mm *MetadataManager) UpdateMetadata(relativePath string, newMeta map[string]interface{}) error {
	fullPath := filepath.Join(mm.contentDir, relativePath)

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
	fullPath := filepath.Join(mm.contentDir, relativePath)
	if err := os.Remove(fullPath); err != nil {
		return fmt.Errorf("delete file: %w", err)
	}
	return nil
}

// Helper functions

func (mm *MetadataManager) inferContentType(path string) string {
	dir := filepath.Dir(path)
	if strings.Contains(dir, "posts") {
		return "post"
	}
	if strings.Contains(dir, "pages") {
		return "page"
	}
	if filepath.Base(path) == "index.md" {
		return "index"
	}
	return "page"
}

func (mm *MetadataManager) countWords(content string) int {
	// Remove frontmatter
	parts := strings.Split(content, "---")
	if len(parts) >= 3 {
		content = strings.Join(parts[2:], "---")
	}

	// Simple word counting
	words := strings.Fields(content)
	return len(words)
}

func (mm *MetadataManager) calculateReadingTime(wordCount int) int {
	// Assume 200 words per minute reading speed
	return max(1, wordCount/200)
}

func (mm *MetadataManager) isDevMode() bool {
	// This would be set based on build context
	// For now, assume production mode
	return false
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
		return fmt.Errorf("create file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}

func (mm *MetadataManager) updateFrontmatter(content string, newMeta map[string]interface{}) (string, error) {
	parts := strings.Split(content, "---")
	if len(parts) < 3 {
		return "", fmt.Errorf("invalid frontmatter format")
	}

	// Parse existing frontmatter (simplified YAML handling)
	// In a real implementation, you'd want to use a proper YAML library
	frontmatter := "---\n"
	for key, value := range newMeta {
		switch v := value.(type) {
		case string:
			frontmatter += fmt.Sprintf("%s: \"%s\"\n", key, v)
		case []string:
			frontmatter += fmt.Sprintf("%s: [%s]\n", key, strings.Join(v, ", "))
		default:
			frontmatter += fmt.Sprintf("%s: %v\n", key, v)
		}
	}
	frontmatter += "---\n"

	// Reconstruct content
	bodyContent := strings.Join(parts[2:], "---")
	return frontmatter + bodyContent, nil
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
