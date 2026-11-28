package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/Kush-Singh-26/goktave/internal/backend"
	"github.com/Kush-Singh-26/goktave/internal/config"
	"github.com/Kush-Singh-26/goktave/internal/logger"
	"github.com/Kush-Singh-26/goktave/internal/mpris"
	"github.com/Kush-Singh-26/goktave/internal/player"
	"github.com/Kush-Singh-26/goktave/internal/server"
	"github.com/Kush-Singh-26/goktave/internal/ui"
)

func main() {
	serve := flag.Bool("serve", false, "Run headless HTTP API server (no TUI)")
	addr := flag.String("addr", "127.0.0.1:7373", "Listen address for --serve")
	flag.Parse()

	// Initialize logger
	cfg := config.Default()
	cleanup, err := logger.Init(cfg.ConfigDir)
	if err != nil {
		fmt.Printf("Fatal: Could not initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer cleanup()

	logger.L.Info("Goktave starting...")

	// Initialize config (already initialized above for logger)

	// Dependency check (honors YTDLP_PATH override)
	if err := backend.CheckDependencies(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "Fatal error: %v\n", err)
		os.Exit(1)
	}

	b, err := backend.New(cfg)
	if err != nil {
		logger.L.Error("Could not initialize backend", "err", err)
		os.Exit(1)
	}
	defer b.Close()
	eng := b.Engine

	if *serve {
		mgr, err := mpris.Start(
			func() { eng.TogglePause() },
			func() {
				if eng.GetState() == player.StatePaused {
					eng.TogglePause()
				}
			},
			func() {
				if eng.GetState() == player.StatePlaying {
					eng.TogglePause()
				}
			},
			func() { eng.Next() },
			func() { eng.Prev() },
			func(offset time.Duration) { eng.Seek(eng.GetPlayPosition() + offset) },
			func(position time.Duration) { eng.Seek(position) },
		)
		if err == nil {
			eng.SetMPRIS(mgr)
		}
		ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
		defer cancel()
		ready := make(chan string, 1)
		go func() {
			fmt.Printf("GOKTAVE_READY %s\n", <-ready)
		}()
		logger.L.Info("Serving HTTP API", "addr", *addr)
		if err := server.New(eng).Listen(ctx, *addr, ready); err != nil && ctx.Err() == nil {
			logger.L.Error("Server error", "err", err)
			os.Exit(1)
		}
		return
	}

	// Initialize the UI Model
	m := ui.NewModel(eng)

	// Launch the Bubble Tea program using the Alternate Screen buffer
	p := tea.NewProgram(m)

	manager, err := mpris.Start(
		func() {
			eng.TogglePause()
		},
		func() {
			if eng.GetState() == player.StatePaused {
				eng.TogglePause()
			}
		},
		func() {
			if eng.GetState() == player.StatePlaying {
				eng.TogglePause()
			}
		},
		func() {
			eng.Next()
		},
		func() {
			eng.Prev()
		},
		func(offset time.Duration) { eng.Seek(eng.GetPlayPosition() + offset) },
		func(position time.Duration) { eng.Seek(position) },
	)
	if err == nil {
		eng.SetMPRIS(manager)
	} else {
		logger.L.Warn("MPRIS start failed", "err", err)
	}

	if _, err := p.Run(); err != nil {
		logger.L.Error("Error running program", "err", err)
		os.Exit(1)
	}
}
