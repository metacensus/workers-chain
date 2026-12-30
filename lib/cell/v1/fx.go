package cell

import (
	pb "github.com/metacensus/workers-chain/gen/cell/v1"
	"github.com/metacensus/workers-chain/lib/workers/config"
	"go.temporal.io/sdk/worker"
	"go.uber.org/fx"
)

// Module provides cell v1 workflows for dependency injection
var Module = fx.Options(
	// Provide Workflows implementing pb.CellWorkflows interface.
	// Cell workflows act on behalf of explicit owners; the injected operator
	// identifies the platform operator for InitFabric, and the worker's Config
	// the namespace and queue its Nexus endpoints target.
	fx.Provide(func(operator *config.OperatorConfig, cfg *config.Config) pb.CellWorkflows {
		return NewWorkflows(operator, cfg)
	}),
)

// RegisterWorkflows registers cell workflows with the worker
func RegisterWorkflows(w worker.Worker, workflows pb.CellWorkflows) {
	pb.RegisterCellWorkflows(w, workflows)
}
