package quill

import (
	"bytes"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strings"

	"github.com/joematpal/quill/internal/content"
)

// Renderer handles template rendering
type Renderer struct {
	templates *template.Template
	baseDir   string
}

// NewRenderer creates a new template renderer
func NewRenderer(templatesDir string) (*Renderer, error) {
	r := &Renderer{
		baseDir: templatesDir,
	}

	err := r.loadTemplates()
	if err != nil {
		return nil, fmt.Errorf("load templates: %w", err)
	}

	return r, nil
}

// loadTemplates loads all template files
func (r *Renderer) loadTemplates() error {
	if _, err := os.Stat(r.baseDir); os.IsNotExist(err) {
		// Create basic default template if templates directory doesn't exist
		r.templates = template.New("default").Funcs(template.FuncMap{
			"safeHTML": func(s string) template.HTML {
				return template.HTML(s)
			},
		})

		_, err := r.templates.Parse(`<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>{{.Title}}</title>
</head>
<body>
    <h1>{{.Title}}</h1>
    <div>{{.HTML | safeHTML}}</div>
</body>
</html>`)

		return err
	}

	// Load templates from directory
	pattern := filepath.Join(r.baseDir, "*.html")
	tmpl, err := template.New("").Funcs(template.FuncMap{
		"safeHTML": func(s string) template.HTML {
			return template.HTML(s)
		},
	}).ParseGlob(pattern)

	if err != nil {
		return fmt.Errorf("parse templates: %w", err)
	}

	r.templates = tmpl
	return nil
}

// RenderPage renders a page using the appropriate template
func (r *Renderer) RenderPage(page *content.Page, siteData map[string]interface{}) (string, error) {
	// Determine template to use
	templateName := "default"
	if layout, ok := page.Meta["layout"].(string); ok {
		templateName = layout
	}

	// Look for template with .html extension if needed
	tmpl := r.templates.Lookup(templateName)
	if tmpl == nil {
		tmpl = r.templates.Lookup(templateName + ".html")
	}
	if tmpl == nil {
		// Fallback to default template
		tmpl = r.templates.Lookup("default")
		if tmpl == nil {
			// Use the first available template
			for _, t := range r.templates.Templates() {
				tmpl = t
				break
			}
		}
	}

	if tmpl == nil {
		return "", fmt.Errorf("no template found for page %s", page.Path)
	}

	// Prepare template data
	data := map[string]interface{}{
		"Page":    page,
		"Site":    siteData,
		"Title":   page.Title,
		"Content": page.Content,
		"HTML":    page.HTML,
		"Meta":    page.Meta,
		"URL":     page.URL,
	}

	// Merge page meta into root data
	for k, v := range page.Meta {
		if _, exists := data[k]; !exists {
			data[k] = v
		}
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("execute template %s: %w", templateName, err)
	}

	return buf.String(), nil
}

// InjectLiveReload injects live reload script before </body> tag
func (r *Renderer) InjectLiveReload(html string) string {
	script := `<script>
  const es = new EventSource("/_quill/reload");
  es.onmessage = () => window.location.reload();
</script>`

	// Find the closing body tag and inject before it
	bodyEnd := "</body>"
	if idx := strings.LastIndex(strings.ToLower(html), bodyEnd); idx != -1 {
		return html[:idx] + script + "\n" + html[idx:]
	}

	// If no body tag found, append at the end
	return html + script
}

// StripLiveReload removes live reload script for production builds
func (r *Renderer) StripLiveReload(html string) string {
	// Remove the live reload script
	scriptStart := `<script>
  const es = new EventSource("/_quill/reload");
  es.onmessage = () => window.location.reload();
</script>`

	return strings.ReplaceAll(html, scriptStart, "")
}
