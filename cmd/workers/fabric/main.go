package main

import (
	"log/slog"
	"os"

	"github.com/metacensus/library-api/go/kit"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"

	"github.com/metacensus/workers-chain/lib/workers"
	"github.com/metacensus/workers-chain/lib/workers/config"
	"github.com/metacensus/workers-chain/lib/workers/fabric"
)

func main() {
	log := kit.NewLogger(os.Stderr)

	// Initialize configuration from environment.
	// The shared fabric worker is operator-owned: OPERATOR_ID is required
	// (loaded via fx in the fabric module), no ORG_ID.
	config.InitializeTemporal()
	config.InitializeVault()
	config.InitializeKubernetes()
	config.InitializeWorker()

	cfg := config.GetTemporal()
	log.Info("connecting to Temporal", "address", cfg.Address)

	app := fx.New(
		fx.Supply(log),
		fx.WithLogger(func(log *slog.Logger) fxevent.Logger { return &fxevent.SlogLogger{Logger: log} }),

		// Include fabric worker module
		fabric.Module,

		// Start healthcheck server (shared)
		fx.Invoke(workers.StartHealthcheck),

		// Run the worker (shared)
		fx.Invoke(workers.RunWorker),
	)

	app.Run()
}
