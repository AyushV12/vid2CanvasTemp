// Command server is the vid2canvas backend: it serves the React build, the
// DZI files under data_path, and the API the frontend calls.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"annotations/internal/config"
	"annotations/internal/handlers"
	"annotations/internal/media"
	"annotations/internal/repositories/filesystem"
	"annotations/internal/router"
	"annotations/internal/services"
	"annotations/internal/workspace"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	portFlag := flag.Int("port", 0, "server port (overrides config)")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	if *portFlag != 0 {
		cfg.Port = *portFlag
	}

	level := slog.LevelInfo
	if cfg.AppEnv == "development" {
		level = slog.LevelDebug
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: level})))

	ws := workspace.New(cfg.DataPath)
	campaignRepo := filesystem.NewCampaignRepository(ws)
	campaignService := services.NewCampaignService(campaignRepo, ws)
	toolPaths := media.Tools{Dir: cfg.ToolDir, UseBundled: cfg.UseBundledTools}
	toolset := media.New(toolPaths, media.ExecRunner{})
	dziService := services.NewDziService(filesystem.NewDziRepository(ws), ws, toolset, cfg.SaveVideos)
	if runtime.GOOS != "windows" {
		dziService.ExtractedModeUnavailable = "extractCSV has no " + runtime.GOOS + " build"
	}
	streamService := services.NewStreamService(cfg.Streams, cfg.RtspURL, cfg.BuildDir, toolPaths.Path(media.FFmpeg), media.ExecStarter{})
	// Stops a running DTG3 ffmpeg and removes its HLS files on exit.
	defer streamService.StopDTG3()

	handler := router.New(cfg, router.Handlers{
		Health:    handlers.NewHealthHandler(),
		Campaigns: handlers.NewCampaignHandler(campaignService),
		Dzis:      handlers.NewDziHandler(dziService),
		Streams:   handlers.NewStreamHandler(streamService),
		Archives:  handlers.NewArchiveHandler(dziService),
		Tools:     handlers.NewToolsHandler(toolset, cfg.ExtractCSVSample),
	})

	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		// No read or write timeout: DZI builds and streams run for minutes.
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errs := make(chan error, 1)
	go func() {
		slog.Info("server starting", "url", fmt.Sprintf("http://localhost:%d", cfg.Port), "config_dir", cfg.Dir, "data_path", cfg.DataPath)
		errs <- server.ListenAndServe()
	}()

	select {
	case err := <-errs:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		slog.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	}
}
