# Quill — Project Brief

## What it is
A lightweight static site generator and dev server written in Go. It renders markdown files with HTML templates into flat `.html` files, serves them locally during development with live reload, and publishes the output to a remote destination.

## Core commands
```bash
quill serve       # local dev server with file watcher + live reload
quill build       # render everything to dist/
quill publish     # deploy dist/ to configured target
```

## Tech stack
- **Go** — single binary, no runtime dependencies
- **goldmark** — markdown rendering (`github.com/yuin/goldmark`)
- **goldmark-meta** — YAML front matter in markdown files (`github.com/yuin/goldmark-meta`)
- **fsnotify** — file watching (`github.com/fsnotify/fsnotify`)
- **yaml.v3** — config parsing (`gopkg.in/yaml.v3`)
- **urfave/cli/v3** — CLI framework (`github.com/urfave/cli/v3`)
- **htmx** — bundled in static assets for use in templates

## Project structure
```
quill/
├── main.go
├── cmd/
│   ├── serve.go          # dev server + watcher + live reload
│   ├── build.go          # renders all content to dist/
│   └── publish.go        # deploys dist/ to target
├── internal/
│   ├── config/           # loads and merges global + local config
│   ├── content/          # markdown → HTML via goldmark
│   ├── renderer/         # applies templates to content
│   ├── watcher/          # fsnotify wrapper
│   ├── server/           # dev HTTP server + SSE live reload
│   └── publisher/
│       ├── git.go        # push dist/ to git branch (e.g. gh-pages)
│       ├── sftp.go       # upload dist/ over SFTP
│       └── files.go      # copy dist/ to local/network path
└── quill.yaml            # local project config
```

## Configuration

Quill uses a two-level config system. The local project config always takes precedence over the global config.

### Global config — `~/.quill/config.yaml`
Shared defaults across all projects. Good for publish credentials and personal preferences.
```yaml
publish:
  sftp:
    user: "deploy"
    key: "~/.ssh/id_rsa"

  git:
    remote: "origin"
```

### Local project config — `quill.yaml`
Lives at the root of each project. Overrides any matching values from the global config.
```yaml
site:
  title: "My Site"
  base_url: "https://example.com"

build:
  content: "content/"
  output: "dist/"
  static: "static/"
  templates: "templates/"

publish:
  git:
    branch: "gh-pages"
    remote: "origin"

  sftp:
    host: "example.com"
    user: "deploy"
    path: "/var/www/html"
    key: "~/.ssh/id_rsa"

  files:
    path: "/mnt/webserver/html"
```

### Config loading order
1. Load `~/.quill/config.yaml` (global defaults)
2. Load `quill.yaml` in the current working directory (project overrides)
3. Merge — local values win on conflict

## Content structure
Markdown files with YAML front matter:
```markdown
---
title: "My Post"
date: "2024-01-15"
---

# Hello World
```

## CLI — `urfave/cli/v3`

Use `github.com/urfave/cli/v3` for all CLI handling.

```go
app := &cli.Command{
    Name:  "quill",
    Usage: "A flat HTML site generator",
    Commands: []*cli.Command{
        {
            Name:  "serve",
            Usage: "Start local dev server with live reload",
            Action: runServe,
        },
        {
            Name:  "build",
            Usage: "Render content to dist/",
            Action: runBuild,
        },
        {
            Name:  "publish",
            Usage: "Deploy dist/ to configured target",
            Flags: []cli.Flag{
                &cli.StringFlag{
                    Name:  "target",
                    Usage: "Publish target: git, sftp, files",
                },
            },
            Action: runPublish,
        },
    },
}
```

## Dev server behavior (`quill serve`)
- Watches `content/`, `templates/`, `static/` for changes via fsnotify
- On change: rebuilds affected files, broadcasts reload signal via SSE
- Injects a `<script>` tag before `</body>` in dev mode only:
```html
<script>
  const es = new EventSource("/_quill/reload");
  es.onmessage = () => window.location.reload();
</script>
```
- Script is stripped automatically during `quill build`
- SSE endpoint lives at `/_quill/reload`

## Publishing

| Target  | Mechanism                                      |
|---------|------------------------------------------------|
| `git`   | Commit `dist/` and force push to target branch |
| `sftp`  | Upload `dist/` to remote server via SSH key    |
| `files` | Copy `dist/` to a local or network file path   |

## Windows installer
- Build a Windows installer using **goreleaser** + **NSIS** or **WiX Toolset**
- Installer adds `quill` to the system `PATH` automatically
- Single downloadable `.exe` from the GitHub Releases page
- Generated via a GitHub Actions workflow on tag push

## Build & release
- Use **goreleaser** for cross-platform builds (Windows, macOS, Linux)
- GitHub Actions workflow triggers on `git tag`
- Releases published to GitHub Releases with:
  - Binaries for Windows, macOS, Linux (amd64 + arm64)
  - Windows `.exe` installer attached