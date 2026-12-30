package config

import (
	"fmt"
	"os"

	"github.com/metacensus/library-api/go/kit/env"
)

// Config is a worker's environment, read once at startup by Load and handed
// to whatever needs it. Nothing else reads the environment.
type Config struct {
	Temporal env.Temporal
	// TaskQueue is TEMPORAL_TASK_QUEUE, the queue the worker polls.
	TaskQueue string
	// HealthCheckAddress is HEALTH_CHECK_ADDRESS, where the health endpoint listens.
	HealthCheckAddress string
	Vault              Vault
	// KubeconfigPath is KUBECONFIG, the cluster credential; empty for in-cluster.
	KubeconfigPath string
	// OperatorID is OPERATOR_ID, the platform operator.
	OperatorID string
	// OrgID is ORG_ID, the org a shard worker acts as; empty on the infra and
	// fabric workers.
	OrgID string
}

// Vault is the worker's Vault connection.
type Vault struct {
	// Address is VAULT_ADDR, Vault's URL.
	Address string
	// Role is VAULT_ROLE, the Kubernetes auth role the worker logs in as.
	Role string
}

// Load reads the worker's environment, naming every problem at once.
func Load() (*Config, error) {
	return load(os.Getenv)
}

func load(getenv func(string) string) (*Config, error) {
	r := env.New(getenv)
	cfg := &Config{
		Temporal:           r.Temporal(),
		TaskQueue:          r.Required("TEMPORAL_TASK_QUEUE"),
		HealthCheckAddress: r.HealthCheckAddress(),
		Vault: Vault{
			Address: r.Required("VAULT_ADDR"),
			Role:    r.Optional("VAULT_ROLE"),
		},
		KubeconfigPath: r.Optional("KUBECONFIG"),
		OperatorID:     r.Required("OPERATOR_ID"),
		OrgID:          r.Optional("ORG_ID"),
	}
	return cfg, r.Err()
}

// Operator is the platform operator cfg names.
func Operator(cfg *Config) *OperatorConfig {
	operator := NewOperatorConfig(cfg.OperatorID)
	return &operator
}

// Org is the org a shard worker acts as, which cfg must name.
func Org(cfg *Config) (*OrgConfig, error) {
	if cfg.OrgID == "" {
		return nil, fmt.Errorf("ORG_ID is unset")
	}
	org := NewOrgConfig(cfg.OrgID)
	return &org, nil
}
