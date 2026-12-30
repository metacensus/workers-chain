package helm

import "github.com/metacensus/workers-chain/lib/workers/config"

// WorkerValues represents the Helm values for a fabric worker deployment.
// The same chart deploys both the shared fabric worker (operator-owned, no org)
// and per-org shard workers.
type WorkerValues struct {
	Operator string `json:"operator"`
	// Org is the owner identifier used for resource naming
	// (org ID for shard workers, operator ID for the shared fabric worker)
	Org string `json:"org"`
	// OrgId is the ORG_ID env value; empty for the shared fabric worker,
	// which owns no organization
	OrgId string `json:"orgId"`
	// Namespace is the Kubernetes namespace the worker is deployed into
	Namespace      string            `json:"namespace"`
	Image          ImageConfig       `json:"image"`
	Replicas       int               `json:"replicas"`
	Temporal       TemporalConfig    `json:"temporal"`
	Vault          VaultConfig       `json:"vault"`
	LogLevel       string            `json:"logLevel"`
	HealthCheck    HealthCheckConfig `json:"healthCheck"`
	Resources      ResourceConfig    `json:"resources"`
	LivenessProbe  ProbeConfig       `json:"livenessProbe"`
	ReadinessProbe ProbeConfig       `json:"readinessProbe"`
	CommonLabels   CommonLabels      `json:"commonLabels"`
}

// TemporalConfig represents Temporal connection configuration
type TemporalConfig struct {
	Address   string `json:"address"`
	Namespace string `json:"namespace"`
	TaskQueue string `json:"taskQueue"`
}

// VaultConfig represents Vault connection configuration
type VaultConfig struct {
	Address string `json:"address"`
	Role    string `json:"role"`
}

// HealthCheckConfig represents health check port configuration
type HealthCheckConfig struct {
	Port int `json:"port"`
}

// ProbeConfig represents Kubernetes probe configuration
type ProbeConfig struct {
	Path                string `json:"path"`
	InitialDelaySeconds int    `json:"initialDelaySeconds"`
	PeriodSeconds       int    `json:"periodSeconds"`
}

// NewWorkerValues creates WorkerValues for a per-org shard worker. The worker
// dials the Temporal and Vault of cfg, the deploying worker's own.
func NewWorkerValues(cfg *config.Config, operatorCfg config.OperatorConfig, orgCfg config.OrgConfig) *WorkerValues {
	return newWorkerValues(
		cfg,
		operatorCfg.OwnerID(),
		orgCfg.OrgID,
		orgCfg.OrgID,
		orgCfg.KubernetesNamespace(),
		orgCfg.TemporalNamespace(),
		orgCfg.WorkerVaultAuthRole(),
		"metacensus/worker-fabric-shard",
	)
}

// NewOperatorWorkerValues creates WorkerValues for the shared fabric worker
// (operator-owned, deployed once into the "fabric" namespace). The worker
// dials the Temporal and Vault of cfg, the deploying worker's own.
func NewOperatorWorkerValues(cfg *config.Config, operatorCfg config.OperatorConfig) *WorkerValues {
	return newWorkerValues(
		cfg,
		operatorCfg.OwnerID(),
		operatorCfg.OwnerID(),
		"", // no ORG_ID: the fabric worker owns shared infrastructure, not an org
		operatorCfg.KubernetesNamespace(),
		operatorCfg.TemporalNamespace(),
		operatorCfg.WorkerVaultAuthRole(),
		"metacensus/worker-fabric",
	)
}

func newWorkerValues(cfg *config.Config, operator, org, orgID, kubeNamespace, temporalNamespace, vaultRole, imageRepository string) *WorkerValues {
	return &WorkerValues{
		Operator:  operator,
		Org:       org,
		OrgId:     orgID,
		Namespace: kubeNamespace,
		Image: ImageConfig{
			Repository: imageRepository,
			Tag:        config.Version,
			PullPolicy: "IfNotPresent",
		},
		Replicas: 1,
		Temporal: TemporalConfig{
			Address:   cfg.Temporal.Address,
			Namespace: temporalNamespace,
			TaskQueue: "infra",
		},
		Vault: VaultConfig{
			Address: cfg.Vault.Address,
			Role:    vaultRole,
		},
		LogLevel: "info",
		HealthCheck: HealthCheckConfig{
			Port: 8080,
		},
		Resources: ResourceConfig{
			Requests: ResourceRequirements{
				CPU:    "100m",
				Memory: "128Mi",
			},
			Limits: ResourceRequirements{
				CPU:    "500m",
				Memory: "512Mi",
			},
		},
		LivenessProbe: ProbeConfig{
			Path:                "/health",
			InitialDelaySeconds: 30,
			PeriodSeconds:       10,
		},
		ReadinessProbe: ProbeConfig{
			Path:                "/ready",
			InitialDelaySeconds: 10,
			PeriodSeconds:       5,
		},
		CommonLabels: DefaultCommonLabels(),
	}
}
