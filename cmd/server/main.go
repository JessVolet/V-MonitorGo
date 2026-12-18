package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"v-monitor/config"
	"v-monitor/installer"
	"v-monitor/internal/api"
	"v-monitor/internal/collector"
)

func main() {
	cfg, err := config.Charge("/etc/vmonitor-go/config.json")
	if err != nil {
		cfg, err = config.Charge("config.json")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error on charge the configuration\n")
			os.Exit(1)
		}
	}

	if len(os.Args) > 1 && os.Args[1] == "install" {
		if err := installer.Install(cfg); err != nil {
			fmt.Fprintf(os.Stderr, "Install error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cache := collector.NewCache(cfg)
	cache.Start(ctx)

	srv := api.NewServer(cfg.HTTPPort, cache)
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Fprintf(os.Stderr, "HTTP server error: %v\n", err)
		}
	}()

	fmt.Printf("Agent start | HTTP listening on %s\n", cfg.HTTPPort)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	sig := <-sigChan
	fmt.Printf("Stopping the agent (%v)...\n", sig)
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer shutdownCancel()
	_ = srv.Shutdown(shutdownCtx)
}
