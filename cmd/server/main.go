package main

import (
	"context"
	"log"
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
			log.Fatalf("[ERROR] failed to load configuration: %v", err)
		}
	}

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "install":
			if err := installer.Install(cfg); err != nil {
				log.Fatalf("[ERROR] install failed: %v", err)
			}
			return
		case "uninstall":
			if err := installer.Uninstall(cfg); err != nil {
				log.Fatalf("[ERROR] uninstall failed: %v", err)
			}
			return
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cache := collector.NewCache(cfg)
	cache.Start(ctx)

	srv := api.NewServer(cfg.HTTPPort, cache)
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[ERROR] HTTP server failed: %v", err)
		}
	}()

	log.Printf("[START] Agent running | HTTP listening on %s", cfg.HTTPPort)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	sig := <-sigChan
	log.Printf("[STOP] Stopping agent (%v)...", sig)
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("[ERROR] HTTP shutdown error: %v", err)
	}
}
