package main

import (
	"log/slog"
	"os"

	"github.com/metacensus/library-api/go/kit"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"

	"github.com/metacensus/workers-chain/lib/workers"
	"github.com/metacensus/workers-chain/lib/workers/config"
	"github.com/metacensus/workers-chain/lib/workers/infra"
)

func main() {
	log := kit.NewLogger(os.Stderr)

	if config.Version == "" {
		log.Error("no release version: build with -ldflags -X lib/workers/config.Version, as the Dockerfile does")
		os.Exit(1)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Error("reading the environment", "error", err)
		os.Exit(1)
	}
	log.Info("connecting to Temporal", "address", cfg.Temporal.Address)

	app := fx.New(
		fx.Supply(log, cfg),
		fx.WithLogger(func(log *slog.Logger) fxevent.Logger { return &fxevent.SlogLogger{Logger: log} }),

		// Include infra worker module
		infra.Module,

		// Start healthcheck server (shared)
		fx.Invoke(workers.StartHealthcheck),

		// Run the worker (shared)
		fx.Invoke(workers.RunWorker),
	)

	app.Run()
}
