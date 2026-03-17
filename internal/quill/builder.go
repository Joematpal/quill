package quill

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/joematpal/quill/internal/content"
)

// Builder handles the build process
type Builder struct {
	config    *Config
	processor *content.Processor
	renderer  *Renderer
	logger    Logger
}

// NewBuilder creates a new builder
func NewBuilder(config *Config, logger Logger) (*Builder, error) {
	processor := content.NewProcessor()

	renderer, err := NewRenderer(config.Build.Templates)
	if err != nil {
		return nil, fmt.Errorf("create renderer: %w", err)
	}

	if logger == nil {
		logger = NoOpLogger{}
	}

	return &Builder{
		config:    config,
		processor: processor,
		renderer:  renderer,
		logger:    logger,
	}, nil
}

// Build processes all content and generates the static site
func (b *Builder) Build(devMode bool) error {
	b.logger.Info("Building site", "from", b.config.Build.Content, "to", b.config.Build.Output)

	// Clean and create output directory
	if err := os.RemoveAll(b.config.Build.Output); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("clean output directory: %w", err)
	}

	if err := os.MkdirAll(b.config.Build.Output, 0755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	// Process content
	if err := b.buildContent(devMode); err != nil {
		return fmt.Errorf("build content: %w", err)
	}

	// Generate metadata JSON indexes
	if err := b.buildMetadataIndexes(); err != nil {
		return fmt.Errorf("build metadata indexes: %w", err)
	}

	// Copy static files
	if err := b.copyStatic(); err != nil {
		return fmt.Errorf("copy static files: %w", err)
	}

	b.logger.Info("Build complete!")
	return nil
}

// buildContent processes markdown files and generates HTML
func (b *Builder) buildContent(devMode bool) error {
	if _, err := os.Stat(b.config.Build.Content); os.IsNotExist(err) {
		b.logger.Warn("Content directory does not exist, skipping content build", "dir", b.config.Build.Content)
		return nil
	}

	pages, err := b.processor.ProcessDirectory(b.config.Build.Content)
	if err != nil {
		return fmt.Errorf("process content directory: %w", err)
	}

	siteData := map[string]interface{}{
		"Title":   b.config.Site.Title,
		"BaseURL": b.config.Site.BaseURL,
	}

	for _, page := range pages {
		html, err := b.renderer.RenderPage(page, siteData)
		if err != nil {
			return fmt.Errorf("render page %s: %w", page.Path, err)
		}

		// Inject live reload in dev mode
		if devMode {
			html = b.renderer.InjectLiveReload(html)
		} else {
			html = b.renderer.StripLiveReload(html)
		}

		// Write HTML file
		outputPath := filepath.Join(b.config.Build.Output, strings.TrimPrefix(page.URL, "/"))
		outputDir := filepath.Dir(outputPath)

		if err := os.MkdirAll(outputDir, 0755); err != nil {
			return fmt.Errorf("create output directory %s: %w", outputDir, err)
		}

		if err := os.WriteFile(outputPath, []byte(html), 0644); err != nil {
			return fmt.Errorf("write output file %s: %w", outputPath, err)
		}

		b.logger.Debug("Generated content", "source", page.Path, "output", outputPath)
	}

	return nil
}

// copyStatic copies static files to output directory
func (b *Builder) copyStatic() error {
	if _, err := os.Stat(b.config.Build.Static); os.IsNotExist(err) {
		b.logger.Warn("Static directory does not exist, skipping static files", "dir", b.config.Build.Static)
		return nil
	}

	return filepath.Walk(b.config.Build.Static, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Calculate relative path and destination
		relPath, err := filepath.Rel(b.config.Build.Static, path)
		if err != nil {
			return fmt.Errorf("get relative path: %w", err)
		}

		destPath := filepath.Join(b.config.Build.Output, relPath)

		if info.IsDir() {
			return os.MkdirAll(destPath, info.Mode())
		}

		// Copy file
		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read static file %s: %w", path, err)
		}

		if err := os.WriteFile(destPath, data, info.Mode()); err != nil {
			return fmt.Errorf("write static file %s: %w", destPath, err)
		}

		b.logger.Debug("Copied static file", "source", path, "output", destPath)
		return nil
	})
}

// buildMetadataIndexes generates JSON metadata indexes for content
func (b *Builder) buildMetadataIndexes() error {
	metadataMgr := NewMetadataManager(b.config)

	// Generate content index
	index, err := metadataMgr.GenerateContentIndex()
	if err != nil {
		return fmt.Errorf("generate content index: %w", err)
	}

	// Save content indexes
	if err := metadataMgr.SaveContentIndex(index); err != nil {
		return fmt.Errorf("save content index: %w", err)
	}

	b.logger.Info("Generated content indexes",
		"total_items", index.Total,
		"content_types", len(index.Types),
		"unique_tags", len(index.Tags),
		"unique_authors", len(index.Authors))

	return nil
}
