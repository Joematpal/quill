package quill

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/user"
	"path/filepath"
	"slices"

	cli "github.com/urfave/cli/v3"

	"github.com/joematpal/quill/internal/flags"
	"github.com/joematpal/quill/pkg/cli_config"

	"gopkg.in/yaml.v3"
)

type yamlUnmarshalFunc func(in []byte, out any) error

func (f yamlUnmarshalFunc) Unmarshal(in []byte, out any) error {
	return f(in, out)
}

var (
	Entity_cli_load_config = "cli_load_config"
)

func NewApp() (*cli.Command, error) {

	// Setup config directory and file
	usr, err := user.Current()
	if err != nil {
		log.Fatal(err)
	}

	cfg, err := cli_config.NewCLIConfig(&Config{})
	if err != nil {
		return nil, err
	}
	configdir := filepath.Join(usr.HomeDir, ".quill")
	if err := os.MkdirAll(configdir, 0755); err != nil {
		log.Fatal(err)
	}

	// Look for quill.yaml in current directory first, fall back to home directory config
	var configsrc string
	if _, err := os.Stat("quill.yaml"); err == nil {
		// Use quill.yaml in current directory if it exists
		configsrc = "quill.yaml"
	} else {
		// Fall back to home directory config
		configsrc = filepath.Join(configdir, "config.yml")
		_, err = os.Stat(configsrc)
		if err != nil && !os.IsNotExist(err) {
			log.Fatal(err)
		}
		if os.IsNotExist(err) {
			// Create empty config file if it doesn't exist
			if err := os.WriteFile(configsrc, []byte{}, 0644); err != nil {
				log.Fatal(err)
			}
		}
	}

	before := func(ctx context.Context, c *cli.Command) (context.Context, error) {
		ctx, err = cfg.Before(configsrc)(ctx, c)
		if err != nil {
			return ctx, fmt.Errorf("cfg before: %v", err)
		}
		logr, err = GetLogger(ctx, cfg.GetCfg())
		if err != nil {
			return ctx, fmt.Errorf("get logger: %v", err)
		}
		return ctx, nil
	}

	return &cli.Command{
		Name:   "quill",
		Usage:  "A lightweight static site generator",
		Flags:  slices.Concat(flags.Quill(yaml.Unmarshal, configsrc)),
		Before: before,
		Action: func(ctx context.Context, c *cli.Command) error {
			return nil
		},
		Commands: []*cli.Command{
			{
				Name:   "init",
				Usage:  "Initialize a new Quill site in the current directory",
				Flags:  flags.Quill(yaml.Unmarshal, configsrc),
				Before: before,
				Action: func(ctx context.Context, c *cli.Command) error {
					return runInit(ctx, c, cfg.GetCfg())
				},
			},
			{
				Name:      "create",
				Usage:     "Create new content of specified type",
				ArgsUsage: "<type> <title>",
				Flags:     flags.Quill(yaml.Unmarshal, configsrc),
				Before:    before,
				Action: func(ctx context.Context, c *cli.Command) error {
					return runCreate(ctx, c, cfg.GetCfg())
				},
				Commands: []*cli.Command{
					{
						Name:      "content-type",
						Usage:     "Create a new content type definition; to store in local quill.yaml",
						ArgsUsage: "<name>",
						Flags:     flags.Quill(yaml.Unmarshal, configsrc),
						Before:    before,
						Action: func(ctx context.Context, c *cli.Command) error {
							return runCreateContentType(ctx, c, cfg.GetCfg())
						},
					},
				},
			},

			{
				Name:   "serve",
				Usage:  "Start local dev server with live reload",
				Flags:  flags.Quill(yaml.Unmarshal, configsrc),
				Before: before,
				Action: func(ctx context.Context, c *cli.Command) error {
					logr, err := GetLogger(ctx, cfg.GetCfg())
					if err != nil {
						return err
					}
					return runServe(ctx, c, cfg.GetCfg(), logr)
				},
			},
			{
				Name:   "build",
				Usage:  "Render content to dist/",
				Flags:  flags.Quill(yaml.Unmarshal, configsrc),
				Before: before,
				Action: func(ctx context.Context, c *cli.Command) error {
					logr, err := GetLogger(ctx, cfg.GetCfg())
					if err != nil {
						return err
					}
					return runBuild(ctx, c, cfg.GetCfg(), logr)
				},
			},
			{
				Name:   "publish",
				Usage:  "Deploy dist/ to configured target",
				Flags:  flags.Quill(yaml.Unmarshal, configsrc),
				Before: before,
				Action: func(ctx context.Context, c *cli.Command) error {
					target := c.String("target")
					if target == "" {
						target = "git" // default
					}
					fmt.Printf("Publishing to %s...\n", target)
					// TODO: Implement publish functionality
					return nil
				},
			},
		},
	}, nil
}

// runBuild executes the build command
func runBuild(ctx context.Context, c *cli.Command, config *Config, logr *slog.Logger) error {
	// Set defaults if not configured
	if config.Build.Content == "" {
		config.Build.Content = "content/"
	}
	if config.Build.Output == "" {
		config.Build.Output = "dist/"
	}
	if config.Build.Static == "" {
		config.Build.Static = "static/"
	}
	if config.Build.Templates == "" {
		config.Build.Templates = "templates/"
	}

	builder, err := NewBuilder(config, logr.With("entity", "builder"))
	if err != nil {
		return fmt.Errorf("create builder: %w", err)
	}

	return builder.Build(false) // false = production build (no live reload)
}

// runServe executes the serve command
func runServe(ctx context.Context, c *cli.Command, config *Config, logr *slog.Logger) error {
	// Set defaults if not configured
	if config.Build.Content == "" {
		config.Build.Content = "content/"
	}
	if config.Build.Output == "" {
		config.Build.Output = "dist/"
	}
	if config.Build.Static == "" {
		config.Build.Static = "static/"
	}
	if config.Build.Templates == "" {
		config.Build.Templates = "templates/"
	}
	if config.Server.Host == "" {
		config.Server.Host = c.String("host")
		if config.Server.Host == "" {
			config.Server.Host = "localhost"
		}
	}
	if config.Server.Port == "" {
		config.Server.Port = c.String("port")
		if config.Server.Port == "" {
			config.Server.Port = "3000"
		}
	}

	srv, err := NewServer(config, logr.With("entity", "server"))
	if err != nil {
		return fmt.Errorf("create server: %w", err)
	}

	return srv.Start(ctx)
}

// runInit initializes a new Quill site
func runInit(ctx context.Context, c *cli.Command, config *Config) error {
	// Check if current directory is empty or ask for confirmation
	if files, err := os.ReadDir("."); err != nil {
		return fmt.Errorf("read directory: %w", err)
	} else if len(files) > 0 {
		// Directory not empty - ask for confirmation
		fmt.Print("Current directory is not empty. Continue? (y/N): ")
		var response string
		fmt.Scanln(&response)
		if response != "y" && response != "Y" {
			fmt.Println("Initialization cancelled.")
			return nil
		}
	}

	fmt.Println("🚀 Initializing new Quill site...")
	fmt.Println()

	// Always create basic directories
	basicDirs := []string{
		"content",
		"templates",
		"static",
		"static/css",
	}

	fmt.Println("Creating essential directories...")
	for _, dir := range basicDirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("create directory %s: %w", dir, err)
		}
		fmt.Printf("✅ Created: %s/\n", dir)
	}
	fmt.Println()

	// Interactive content type selection
	fmt.Println("Select content types to set up:")
	contentTypes := map[string]string{
		"posts":     "Blog posts (content/posts/)",
		"pages":     "Static pages (content/pages/)",
		"projects":  "Portfolio/projects (content/projects/)",
		"docs":      "Documentation (content/docs/)",
		"tutorials": "Tutorials/guides (content/tutorials/)",
	}

	selectedTypes := []string{}
	for key, desc := range contentTypes {
		fmt.Printf("Add %s? (Y/n): ", desc)
		var response string
		fmt.Scanln(&response)
		if response == "" || response == "y" || response == "Y" {
			dir := "content/" + key
			if err := os.MkdirAll(dir, 0755); err != nil {
				return fmt.Errorf("create directory %s: %w", dir, err)
			}
			fmt.Printf("✅ Created: %s/\n", dir)
			selectedTypes = append(selectedTypes, key)
		}
	}

	// Optional static directories
	fmt.Println()
	fmt.Println("Optional static asset directories:")
	optionalDirs := map[string]string{
		"static/js":     "JavaScript files",
		"static/images": "Images and media",
	}

	for dir, desc := range optionalDirs {
		fmt.Printf("Create %s for %s? (y/N): ", dir, desc)
		var response string
		fmt.Scanln(&response)
		if response == "y" || response == "Y" {
			if err := os.MkdirAll(dir, 0755); err != nil {
				return fmt.Errorf("create directory %s: %w", dir, err)
			}
			fmt.Printf("✅ Created: %s/\n", dir)
		}
	}
	fmt.Println()

	// Create config file
	configContent := `site:
	 title: "My Quill Site"
	 base_url: "https://example.com"

build:
	 content: "content/"
	 output: "dist/"
	 static: "static/"
	 templates: "templates/"

server:
	 host: "localhost"
	 port: "3000"

content_types:
	 post:
	   directory: "content/posts/"
	   template: "post"
	   url_pattern: "/posts/{slug}.html"
	   filename_pattern: "{date}-{slug}.md"
	   default_metadata:
	     layout: "post"
	     author: "Author Name"
	     tags: []
	     draft: false
	   
	 page:
	   directory: "content/pages/"
	   template: "page"
	   url_pattern: "/{slug}.html"
	   filename_pattern: "{slug}.md"
	   default_metadata:
	     layout: "page"
	     
	 project:
	   directory: "content/projects/"
	   template: "project"
	   url_pattern: "/projects/{slug}.html"
	   filename_pattern: "{slug}.md"
	   default_metadata:
	     layout: "project"
	     status: "completed"
	     tech_stack: []
	     github_url: ""
	     live_url: ""
`

	if err := os.WriteFile("quill.yaml", []byte(configContent), 0644); err != nil {
		return fmt.Errorf("create config file: %w", err)
	}
	fmt.Println("Created: quill.yaml")

	// Create sample content
	indexContent := `---
title: "Home"
layout: "default"
---

# Welcome to Your Quill Site

This is your new static site generated with Quill!

## Getting Started

1. Edit this file at ` + "`content/index.md`" + `
2. Create your first blog post: ` + "`quill create post my-first-post`" + `
3. Start the development server: ` + "`quill serve`" + `

Happy writing! ✨
`

	if err := os.WriteFile("content/index.md", []byte(indexContent), 0644); err != nil {
		return fmt.Errorf("create index content: %w", err)
	}
	fmt.Println("Created: content/index.md")

	// Create default template
	defaultTemplate := `<!DOCTYPE html>
<html lang="en">
<head>
	   <meta charset="UTF-8">
	   <meta name="viewport" content="width=device-width, initial-scale=1.0">
	   <title>{{.Title}} | {{.Site.Title}}</title>
	   <link rel="stylesheet" href="/css/style.css">
</head>
<body>
	   <header>
	       <h1><a href="/">{{.Site.Title}}</a></h1>
	       <nav>
	           <a href="/">Home</a>
	           <a href="/about.html">About</a>
	       </nav>
	   </header>
	   
	   <main>
	       {{.HTML | safeHTML}}
	   </main>
	   
	   <footer>
	       <p>&copy; 2024 {{.Site.Title}}. Built with Quill.</p>
	   </footer>
</body>
</html>`

	if err := os.WriteFile("templates/default.html", []byte(defaultTemplate), 0644); err != nil {
		return fmt.Errorf("create default template: %w", err)
	}
	fmt.Println("Created: templates/default.html")

	// Create basic CSS
	cssContent := `body {
	   font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', 'Roboto', sans-serif;
	   line-height: 1.6;
	   max-width: 800px;
	   margin: 0 auto;
	   padding: 20px;
	   color: #333;
}

header {
	   border-bottom: 1px solid #eee;
	   margin-bottom: 2rem;
	   padding-bottom: 1rem;
}

header h1 a {
	   text-decoration: none;
	   color: #333;
}

nav a {
	   margin-right: 1rem;
	   text-decoration: none;
	   color: #007bff;
}

footer {
	   border-top: 1px solid #eee;
	   margin-top: 2rem;
	   padding-top: 1rem;
	   text-align: center;
	   color: #666;
}
`

	if err := os.WriteFile("static/css/style.css", []byte(cssContent), 0644); err != nil {
		return fmt.Errorf("create CSS file: %w", err)
	}
	fmt.Println("Created: static/css/style.css")

	fmt.Println("\n✅ Quill site initialized successfully!")
	fmt.Println("\nNext steps:")
	fmt.Println("1. quill serve    # Start development server")
	fmt.Println("2. quill build    # Build static site")
	fmt.Println("3. Edit content/index.md to customize your homepage")

	return nil
}

// runCreate creates new content with interactive metadata collection
func runCreate(ctx context.Context, c *cli.Command, config *Config) error {
	args := c.Args().Slice()

	// Create metadata manager
	metadataMgr := NewMetadataManager(config)

	// If no args, show available content types
	if len(args) < 1 {
		fmt.Println("Usage: quill create <type>")
		fmt.Println("\nAvailable content types:")
		if len(config.ContentTypes) == 0 {
			fmt.Println("  No content types defined in quill.yaml")
			return fmt.Errorf("no content types configured")
		}

		for name, ct := range config.ContentTypes {
			fmt.Printf("  %s - %s\n", name, ct.Directory)
		}
		return fmt.Errorf("please specify a content type")
	}

	contentType := args[0]

	// Check if content type exists in config
	if _, exists := config.ContentTypes[contentType]; !exists {
		fmt.Printf("❌ Unknown content type: %s\n", contentType)
		fmt.Println("\nAvailable content types:")
		for name, ct := range config.ContentTypes {
			fmt.Printf("  %s - %s\n", name, ct.Directory)
		}
		return fmt.Errorf("unknown content type: %s", contentType)
	}

	fmt.Printf("🚀 Creating new %s\n\n", contentType)

	// Use the interactive metadata manager to create content
	filePath, err := metadataMgr.CreateContent(contentType, make(map[string]string), true)
	if err != nil {
		return fmt.Errorf("create content: %w", err)
	}

	fmt.Printf("\n✅ Created %s: %s\n", contentType, filePath)
	fmt.Println("\n💡 Next steps:")
	fmt.Printf("   1. Edit the file: %s\n", filePath)
	fmt.Printf("   2. Run 'quill build' to generate the site\n")
	fmt.Printf("   3. Run 'quill serve' to preview changes\n")

	return nil
}

// runCreateContentType creates a new content type interactively
func runCreateContentType(ctx context.Context, c *cli.Command, config *Config) error {
	args := c.Args().Slice()
	if len(args) < 1 {
		return fmt.Errorf("usage: quill create content-type <name>")
	}

	contentTypeName := args[0]

	// Check if content type already exists
	if _, exists := config.ContentTypes[contentTypeName]; exists {
		return fmt.Errorf("content type '%s' already exists", contentTypeName)
	}

	// Create metadata manager
	metadataMgr := NewMetadataManager(config)

	// Create the content type interactively
	if err := metadataMgr.CreateContentType(contentTypeName, true); err != nil {
		return fmt.Errorf("create content type: %w", err)
	}

	// Save the updated config to quill.yaml
	configData, err := yaml.Marshal(config)
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}

	if err := os.WriteFile("quill.yaml", configData, 0644); err != nil {
		return fmt.Errorf("write quill.yaml: %w", err)
	}

	fmt.Printf("\n✅ Content type '%s' created and saved to quill.yaml\n", contentTypeName)
	fmt.Printf("💡 You can now use: quill create %s\n", contentTypeName)

	return nil
}
