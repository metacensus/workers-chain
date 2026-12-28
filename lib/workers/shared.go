package workers

import (
	"context"
	"io/fs"
	"log/slog"

	helm "github.com/metacensus/library-temporal-kube/lib/helm/v1"
	kube "github.com/metacensus/library-temporal-kube/lib/kube/v1"
	charts "github.com/metacensus/workers-chain/helm"
	"github.com/metacensus/workers-chain/lib/healthcheck"
	"github.com/metacensus/workers-chain/lib/workers/config"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
	"go.uber.org/fx"
	"k8s.io/client-go/rest"
)

// Shared worker infrastructure

// NewWorker creates a Temporal worker from the client and environment configuration
func NewWorker(c client.Client, cfg *config.TemporalConfig) worker.Worker {
	return worker.New(c, cfg.TaskQueue, worker.Options{})
}

// ClusterModule hosts the library's Helm and Kubernetes activities over this
// worker's charts and credentials.
var ClusterModule = fx.Options(
	fx.Provide(Charts, RestConfig),
	helm.Module,
	kube.Module(kube.WithFieldManager(config.FieldManager)),
)

// Charts is the chart tree the worker renders, embedded in the binary.
func Charts() fs.FS {
	return charts.FS
}

// RestConfig is the worker's cluster credential: the kubeconfig KUBECONFIG
// names, or in-cluster when it names none.
func RestConfig(cfg *config.KubernetesConfig) (*rest.Config, error) {
	return kube.LoadConfig(cfg.KubeconfigPath, "")
}

// RegisterClusterActivities registers what ClusterModule provides.
func RegisterClusterActivities(w worker.Worker, h *helm.Activities, k *kube.Activities) {
	helm.RegisterActivities(w, h)
	kube.RegisterActivities(w, k)
}

// Shared lifecycle functions

// StartHealthcheck starts the healthcheck HTTP server in a goroutine
func StartHealthcheck(lc fx.Lifecycle, c client.Client, cfg *config.WorkerConfig, log *slog.Logger) {
	s := healthcheck.NewServer(c)

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				if err := s.Run(cfg.HealthCheckAddress); err != nil {
					log.ErrorContext(ctx, "healthcheck server stopped", "error", err)
				}
			}()
			log.InfoContext(ctx, "healthcheck server started", "address", cfg.HealthCheckAddress)
			return nil
		},
	})
}

// RunWorker runs the Temporal worker until interrupted
// A worker that stops with an error shuts the application down with exit code 1.
func RunWorker(lc fx.Lifecycle, sd fx.Shutdowner, w worker.Worker, temporalCfg *config.TemporalConfig, log *slog.Logger) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			// Start worker in background
			go func() {
				log.InfoContext(ctx, "starting Temporal worker", "task_queue", temporalCfg.TaskQueue)
				err := w.Run(worker.InterruptCh())
				if err != nil {
					log.ErrorContext(ctx, "worker stopped", "error", err)
					if err := sd.Shutdown(fx.ExitCode(1)); err != nil {
						log.ErrorContext(ctx, "shutdown failed", "error", err)
					}
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.InfoContext(ctx, "stopping worker")
			w.Stop()
			return nil
		},
	})
}
