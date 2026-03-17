package quill

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
)

// Server represents the development server
type Server struct {
	config      *Config
	builder     *Builder
	watcher     *fsnotify.Watcher
	clients     []chan string
	mux         *http.ServeMux
	logger      Logger
	metadataMgr *MetadataManager
}

// NewServer creates a new development server
func NewServer(config *Config, logger Logger) (*Server, error) {
	builder, err := NewBuilder(config, logger)
	if err != nil {
		return nil, fmt.Errorf("create builder: %w", err)
	}

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("create file watcher: %w", err)
	}

	metadataMgr := NewMetadataManager(config)

	s := &Server{
		config:      config,
		builder:     builder,
		watcher:     watcher,
		clients:     make([]chan string, 0),
		mux:         http.NewServeMux(),
		logger:      logger,
		metadataMgr: metadataMgr,
	}

	s.setupRoutes()
	return s, nil
}

// Start starts the development server
func (s *Server) Start(ctx context.Context) error {
	// Initial build
	if err := s.builder.Build(true); err != nil {
		return fmt.Errorf("initial build: %w", err)
	}

	// Setup file watching
	if err := s.setupWatching(); err != nil {
		return fmt.Errorf("setup file watching: %w", err)
	}

	// Start file watcher in goroutine
	go s.watchFiles(ctx)

	// Start HTTP server
	addr := fmt.Sprintf("%s:%s", s.config.Server.Host, s.config.Server.Port)
	if addr == ":" {
		addr = "localhost:3000"
	}

	s.logger.Info("Starting dev server", "addr", addr)
	s.logger.Info("Serving files from directory", "output", s.config.Build.Output)
	s.logger.Info("Watching for changes", "content", s.config.Build.Content,
		"templates", s.config.Build.Templates, "static", s.config.Build.Static)

	server := &http.Server{
		Addr:    addr,
		Handler: s.mux,
	}

	// Graceful shutdown
	go func() {
		<-ctx.Done()
		s.logger.Info("Shutting down server...")
		if err := server.Shutdown(context.Background()); err != nil {
			s.logger.Error("Server shutdown error", "error", err)
		}
		s.watcher.Close()
	}()

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("start server: %w", err)
	}

	return nil
}

// setupRoutes sets up HTTP routes
func (s *Server) setupRoutes() {
	// Live reload endpoint
	s.mux.HandleFunc("/_quill/reload", s.handleSSE)

	// Custom file serving with clean URL support
	s.mux.Handle("/", s.cleanURLHandler())
}

// cleanURLHandler creates a handler that serves .html files for clean URLs
func (s *Server) cleanURLHandler() http.Handler {
	fileServer := http.FileServer(http.Dir(s.config.Build.Output))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Try the original path first
		path := r.URL.Path
		fullPath := filepath.Join(s.config.Build.Output, path)

		// Check if the file exists as-is
		if _, err := os.Stat(fullPath); err == nil {
			fileServer.ServeHTTP(w, r)
			return
		}

		// If path doesn't end with .html and doesn't have an extension, try adding .html
		if !strings.HasSuffix(path, ".html") && !strings.Contains(filepath.Base(path), ".") {
			htmlPath := path + ".html"
			fullHtmlPath := filepath.Join(s.config.Build.Output, htmlPath)

			if _, err := os.Stat(fullHtmlPath); err == nil {
				// Create a new request with the .html path
				newReq := r.Clone(r.Context())
				newReq.URL.Path = htmlPath
				fileServer.ServeHTTP(w, newReq)
				return
			}
		}

		// If we get here, try the original file server (which will 404 if not found)
		fileServer.ServeHTTP(w, r)
	})
}

// handleSSE handles Server-Sent Events for live reload
func (s *Server) handleSSE(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// Create channel for this client
	clientChan := make(chan string, 1)
	s.clients = append(s.clients, clientChan)

	// Remove client when connection closes
	defer func() {
		for i, client := range s.clients {
			if client == clientChan {
				s.clients = append(s.clients[:i], s.clients[i+1:]...)
				break
			}
		}
		close(clientChan)
	}()

	// Send ping to keep connection alive
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			fmt.Fprintf(w, "data: ping\n\n")
			if flusher, ok := w.(http.Flusher); ok {
				flusher.Flush()
			}
		case msg := <-clientChan:
			fmt.Fprintf(w, "data: %s\n\n", msg)
			if flusher, ok := w.(http.Flusher); ok {
				flusher.Flush()
			}
		}
	}
}

// setupWatching sets up file system watching
func (s *Server) setupWatching() error {
	watchDirs := []string{
		s.config.Build.Content,
		s.config.Build.Templates,
		s.config.Build.Static,
	}

	for _, dir := range watchDirs {
		if err := s.addWatchRecursive(dir); err != nil {
			s.logger.Warn("Could not watch directory", "dir", dir, "error", err)
		}
	}

	return nil
}

// addWatchRecursive adds a directory and all subdirectories to the watcher
func (s *Server) addWatchRecursive(dir string) error {
	return filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return s.watcher.Add(path)
		}
		return nil
	})
}

// watchFiles watches for file system changes
func (s *Server) watchFiles(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-s.watcher.Events:
			if !ok {
				return
			}

			if s.shouldRebuild(event) {
				s.logger.Info("File changed, rebuilding", "file", event.Name)

				if err := s.builder.Build(true); err != nil {
					s.logger.Error("Build error", "error", err)
					continue
				}

				// Notify all connected clients
				for _, client := range s.clients {
					select {
					case client <- "reload":
					default:
						// Client channel is full, skip
					}
				}

				s.logger.Debug("Build complete, sent reload signal")
			}

		case err, ok := <-s.watcher.Errors:
			if !ok {
				return
			}
			s.logger.Error("Watcher error", "error", err)
		}
	}
}

// shouldRebuild determines if a file change should trigger a rebuild
func (s *Server) shouldRebuild(event fsnotify.Event) bool {
	if event.Op&fsnotify.Write != fsnotify.Write &&
		event.Op&fsnotify.Create != fsnotify.Create &&
		event.Op&fsnotify.Remove != fsnotify.Remove {
		return false
	}

	// Ignore hidden files and directories
	if strings.Contains(event.Name, "/.") || strings.Contains(event.Name, "\\.") {
		return false
	}

	// Ignore output directory changes
	if strings.HasPrefix(event.Name, s.config.Build.Output) {
		return false
	}

	return true
}
