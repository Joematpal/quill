package quill

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/joematpal/advent/pkg/slogutils"
)

type WRFS interface {
	io.WriteCloser
	Flush() error
}

var (
	logrOnce sync.Once
	logr     *slog.Logger
	logrFile WRFS
	logrErr  error
)

type Flusher interface {
	Flush() error
}
type FlushWriter interface {
	Flusher
	io.Writer
}
type FlushFile struct {
	FlushWriter
	io.Closer
}

func (f FlushFile) Close() error {
	return f.Closer.Close()
}

func GetLogger(ctx context.Context, config *Config) (*slog.Logger, error) {
	logrOnce.Do(func() {
		if config.LogDest == "" {
			config.LogDest = filepath.Join(filepath.Dir(config.Config), "logs.txt")
		}
		os.MkdirAll(filepath.Dir(config.LogDest), 0666)
		f, err := os.Create(config.LogDest)
		if err != nil {
			logrErr = fmt.Errorf("create %s: %v", config.LogDest, err)
			return
		}
		// Periodic flush
		ticker := time.NewTicker(5 * time.Second)

		logrFile = FlushFile{bufio.NewWriter(f), f}
		writer := logrFile

		logLevel := slog.LevelInfo

		switch strings.ToUpper(config.LogLevel) {
		case slog.LevelDebug.String():
			logLevel = slog.LevelDebug
		case slog.LevelInfo.String():
			logLevel = slog.LevelInfo
		case slog.LevelWarn.String():
			logLevel = slog.LevelWarn
		case slog.LevelError.String():
			logLevel = slog.LevelError
		}

		var handler slog.Handler
		handler = slog.NewTextHandler(writer, &slog.HandlerOptions{
			Level: logLevel,
		})
		handler = slogutils.NewEntityHandler(handler, map[slogutils.EntityName]slog.Level{
			Entity_cli_load_config: slog.LevelError,
		})

		go func() {
			defer ticker.Stop()
			for {
				select {
				case <-ticker.C:
					err := logrFile.Flush()
					if err != nil {
						log.Printf("flush error: %v", err)
					}
				case <-ctx.Done():
					// Final flush before exiting
					if err := logrFile.Flush(); err != nil {
						log.Printf("final flush error: %v", err)
					}
					return
				}
			}
		}()
		logr = slog.New(handler)
	})
	return logr, logrErr
}

type Logger interface {
	Debug(string, ...any)
	Info(string, ...any)
	Warn(string, ...any)
	Error(string, ...any)
}

type NoOpLogger struct{}

func (l NoOpLogger) Debug(string, ...any) {}
func (l NoOpLogger) Info(string, ...any)  {}
func (l NoOpLogger) Warn(string, ...any)  {}
func (l NoOpLogger) Error(string, ...any) {}
