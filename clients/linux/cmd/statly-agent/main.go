// Command statly-agent is the Statly Linux client. It collects usage metrics,
// buffers them locally, and uploads aggregates to a Statly server.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/linusthoreson/statly/clients/linux/internal/agent"
)

var version = "dev"

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo})))
	agent.Version = version

	configPath := flag.String("config", agent.DefaultConfigPath(), "path to agent config file")
	doInit := flag.Bool("init", false, "write a template config file and exit")
	flag.Parse()

	if *doInit {
		if err := writeTemplate(*configPath); err != nil {
			fmt.Fprintln(os.Stderr, "init failed:", err)
			os.Exit(1)
		}
		fmt.Println("wrote template config to", *configPath)
		fmt.Println("edit it to set server_url and api_key, then start the agent.")
		return
	}

	cfg, err := agent.LoadConfig(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n(run '%s -init' to create one)\n", err, os.Args[0])
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	slog.Info("statly-agent starting", "version", version, "server", cfg.ServerURL)
	if err := agent.New(cfg).Run(ctx); err != nil {
		slog.Error("agent stopped with error", "err", err)
		os.Exit(1)
	}
	slog.Info("statly-agent stopped")
}

func writeTemplate(path string) error {
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("%s already exists", path)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmpl := agent.Config{
		ServerURL:      "https://statly.example.com",
		APIKey:         "statly_REPLACE_ME",
		BucketSeconds:  60,
		UploadSeconds:  60,
		ConfigPollSecs: 300,
	}
	b, _ := json.MarshalIndent(tmpl, "", "  ")
	return os.WriteFile(path, append(b, '\n'), 0o600)
}
