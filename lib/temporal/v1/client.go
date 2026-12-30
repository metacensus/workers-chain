package temporal

import (
	"github.com/metacensus/library-api/go/kit/propagate"
	"github.com/metacensus/workers-chain/lib/workers/config"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/workflow"
)

// NewClient creates a Temporal client from the worker's Config
func NewClient(cfg *config.Config) (client.Client, error) {
	return client.Dial(clientOptions(cfg))
}

// NewNamespaceClient creates a Temporal namespace client for namespace management operations
func NewNamespaceClient(cfg *config.Config) (client.NamespaceClient, error) {
	return client.NewNamespaceClient(clientOptions(cfg))
}

func clientOptions(cfg *config.Config) client.Options {
	return client.Options{
		HostPort:  cfg.Temporal.Address,
		Namespace: cfg.Temporal.Namespace,
		// A nil TLS dials plaintext.
		ConnectionOptions: client.ConnectionOptions{TLS: cfg.Temporal.TLS},
		// The request id rides every workflow and activity this client starts,
		// and the workers built on it.
		ContextPropagators: []workflow.ContextPropagator{propagate.RequestID()},
	}
}
