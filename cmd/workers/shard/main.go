package main

import (
	"log/slog"
	"os"

	"github.com/metacensus/library-api/go/kit"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"

	"github.com/metacensus/workers-chain/lib/workers"
	"github.com/metacensus/workers-chain/lib/workers/config"
	"github.com/metacensus/workers-chain/lib/workers/shard"
)

func main() {
	log := kit.NewLogger(os.Stderr)

	// Initialize configuration from environment.
	// ORG_ID (worker identity) and OPERATOR_ID (platform context) are loaded
	// via fx in the shard module.
	config.InitializeTemporal()
	config.InitializeVault()
	config.InitializeKubernetes()
	config.InitializeWorker()

	cfg := config.GetTemporal()
	log.Info("connecting to Temporal", "address", cfg.Address)

	app := fx.New(
		fx.Supply(log),
		fx.WithLogger(func(log *slog.Logger) fxevent.Logger { return &fxevent.SlogLogger{Logger: log} }),

		// Include shard worker module
		shard.Module,

		// Start healthcheck server (shared)
		fx.Invoke(workers.StartHealthcheck),

		// Run the worker (shared)
		fx.Invoke(workers.RunWorker),
	)

	app.Run()
}
