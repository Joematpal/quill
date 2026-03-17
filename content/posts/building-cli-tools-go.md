---
title: "Building CLI Tools in Go: Lessons Learned"
date: "2024-01-30"
author: "John Doe"
tags: ["go", "cli", "tools", "cobra"]
layout: "post"
---

# Building CLI Tools in Go: Lessons Learned

Over the past few months, I've built several command-line tools in Go, and I wanted to share some insights about what makes Go such a great choice for CLI applications.

## Why Go for CLI Tools?

Go has become my go-to language for building command-line tools, and here's why:

### 1. **Single Binary Distribution**
```bash
# No runtime dependencies - just ship the binary
go build -o mytool
./mytool --help
```

This is huge for CLI tools. Users don't need to install runtimes, manage dependencies, or worry about version conflicts.

### 2. **Cross-Compilation Magic**
```bash
# Build for multiple platforms from one machine
GOOS=windows GOARCH=amd64 go build -o mytool.exe
GOOS=linux GOARCH=amd64 go build -o mytool-linux
GOOS=darwin GOARCH=arm64 go build -o mytool-mac-arm64
```

### 3. **Excellent Libraries**
The Go ecosystem has fantastic libraries for CLI development:

- **cobra** - Feature-rich CLI framework
- **viper** - Configuration management
- **survey** - Interactive prompts
- **color** - Terminal colors and formatting

## Real Examples from My Projects

### Project 1: Note Manager
A simple tool for managing markdown notes with search and tagging.

```go
func main() {
    rootCmd := &cobra.Command{
        Use:   "notes",
        Short: "A fast note management tool",
    }
    
    rootCmd.AddCommand(newCmd, listCmd, searchCmd)
    rootCmd.Execute()
}
```

**Key learnings:**
- Use `cobra` for command structure - it handles flags, subcommands, and help automatically
- Implement `--json` output for scriptability
- Add `--verbose` flag early, even if you don't think you need it

### Project 2: Git Workflow Helper
Automates common git workflows with safety checks.

```go
// Check if working directory is clean
func isWorkingDirectoryClean() bool {
    cmd := exec.Command("git", "status", "--porcelain")
    output, _ := cmd.Output()
    return len(output) == 0
}
```

**Key learnings:**
- Always validate state before destructive operations
- Use `os/exec` carefully - validate commands and handle errors properly
- Provide dry-run modes (`--dry-run`) for testing

## Best Practices I've Learned

### 1. **Configuration Hierarchy**
```go
// Priority order:
// 1. Command line flags
// 2. Environment variables  
// 3. Config file
// 4. Defaults

viper.AutomaticEnv()
viper.SetConfigName("config")
viper.AddConfigPath("$HOME/.mytool")
```

### 2. **Error Handling**
```go
func run() error {
    if err := validateInput(); err != nil {
        return fmt.Errorf("invalid input: %w", err)
    }
    
    if err := processData(); err != nil {
        return fmt.Errorf("processing failed: %w", err)
    }
    
    return nil
}

func main() {
    if err := run(); err != nil {
        fmt.Fprintf(os.Stderr, "Error: %v\n", err)
        os.Exit(1)
    }
}
```

### 3. **Progress Indication**
```go
// For long-running operations
bar := progressbar.Default(100, "processing files...")
for i := range files {
    processFile(files[i])
    bar.Add(1)
}
```

## Common Pitfalls to Avoid

1. **Not handling signals** - Use `context` and `signal.Notify()` for graceful shutdowns
2. **Ignoring cross-platform differences** - File paths, permissions, line endings
3. **Poor error messages** - Users need actionable error information
4. **No testing** - CLI tools can be tricky to test, but it's worth the effort

## Testing CLI Tools

```go
func TestCommand(t *testing.T) {
    // Create a buffer to capture output
    var buf bytes.Buffer
    
    cmd := &cobra.Command{
        Use: "test",
        Run: func(cmd *cobra.Command, args []string) {
            fmt.Fprint(&buf, "Hello, World!")
        },
    }
    
    cmd.Execute()
    
    assert.Equal(t, "Hello, World!", buf.String())
}
```

## What I'm Building Next

Currently working on:
- **Quill** - The static site generator that powers this blog
- **DevSync** - A tool for syncing development environments across machines
- **LogAnalyzer** - Parse and analyze application logs with custom filters

## Resources

If you're getting started with CLI tools in Go:

- [Cobra Generator](https://github.com/spf13/cobra) - Scaffolding tool
- [CLI Guidelines](https://clig.dev/) - Excellent principles for CLI design
- [Go CLI Tutorial](https://golang.org/doc/tutorial/command-line-basics) - Official tutorial

Go makes building CLI tools enjoyable and the result is always fast, reliable, and easy to distribute. Give it a try for your next automation project!