package content

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark-meta"
	"github.com/yuin/goldmark/parser"
)

// Page represents a content page with metadata
type Page struct {
	Path    string                 `json:"path"`
	Content string                 `json:"content"`
	HTML    string                 `json:"html"`
	Meta    map[string]interface{} `json:"meta"`
	Title   string                 `json:"title"`
	Date    string                 `json:"date"`
	URL     string                 `json:"url"`
}

// Processor handles markdown to HTML conversion
type Processor struct {
	md goldmark.Markdown
}

// NewProcessor creates a new content processor
func NewProcessor() *Processor {
	md := goldmark.New(
		goldmark.WithExtensions(
			meta.Meta,
		),
	)

	return &Processor{
		md: md,
	}
}

// ProcessFile processes a single markdown file
func (p *Processor) ProcessFile(filePath string, contentDir string) (*Page, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read file %s: %w", filePath, err)
	}

	var buf bytes.Buffer
	context := parser.NewContext()

	if err := p.md.Convert(data, &buf, parser.WithContext(context)); err != nil {
		return nil, fmt.Errorf("convert markdown: %w", err)
	}

	// Extract metadata
	metaData := meta.Get(context)

	// Generate URL path
	relPath, err := filepath.Rel(contentDir, filePath)
	if err != nil {
		return nil, fmt.Errorf("get relative path: %w", err)
	}

	// Convert .md to .html and clean up path
	urlPath := strings.TrimSuffix(relPath, filepath.Ext(relPath)) + ".html"
	urlPath = strings.ReplaceAll(urlPath, "\\", "/") // normalize for web

	page := &Page{
		Path:    filePath,
		Content: string(data),
		HTML:    buf.String(),
		Meta:    metaData,
		URL:     "/" + urlPath,
	}

	// Extract common metadata
	if title, ok := metaData["title"].(string); ok {
		page.Title = title
	}

	if date, ok := metaData["date"].(string); ok {
		page.Date = date
	}

	return page, nil
}

// ProcessDirectory processes all markdown files in a directory
func (p *Processor) ProcessDirectory(contentDir string) ([]*Page, error) {
	var pages []*Page

	err := filepath.Walk(contentDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && strings.HasSuffix(strings.ToLower(path), ".md") {
			page, err := p.ProcessFile(path, contentDir)
			if err != nil {
				return fmt.Errorf("process file %s: %w", path, err)
			}
			pages = append(pages, page)
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("walk content directory: %w", err)
	}

	return pages, nil
}
