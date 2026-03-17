package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/joematpal/quill/internal/quill"
)

func main() {
	// Create a context that cancels on SIGINT or SIGTERM
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		cancel()
	}()

	app, err := quill.NewApp()
	if err != nil {
		log.Fatal(err)
	}

	if err := app.Run(ctx, os.Args); err != nil {
		log.Fatal(err)
	}
}
