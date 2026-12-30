package config

// FieldManager is this product's server-side apply manager; another product
// writing the same object conflicts instead of silently overwriting.
const FieldManager = "workers-chain"

// OrgConfig holds fabric organization identity and provides derived values.
// Constructed by Org (from a worker's Config) or NewOrgConfig (from a typed
// Owner input).
type OrgConfig struct {
	OrgID string
}

// ============= Kubernetes Infrastructure =============

func (c OrgConfig) KubernetesNamespace() string {
	return ShardKubernetesNamespacePrefix + c.OrgID
}

func (c OrgConfig) WorkerServiceAccountName() string {
	return "fabric-worker-" + c.OrgID
}

func (c OrgConfig) WorkerDeploymentName() string {
	return "fabric-worker-" + c.OrgID
}

// ============= Temporal Orchestration =============

func (c OrgConfig) TemporalNamespace() string {
	return ShardKubernetesNamespacePrefix + c.OrgID
}

func (c OrgConfig) NexusEndpointBootstrapShard() string {
	return "fabric-shard-" + c.OrgID + "-BootstrapShard"
}

// NexusEndpointCreateCertificate names the endpoint this org uses to reach the
// operator's certificate authority. It is per-org so the endpoint itself
// identifies the requester: the Temporal server admits only this org's
// namespace to it, and refuses requests that declare a different requester.
func (c OrgConfig) NexusEndpointCreateCertificate() string {
	return "fabric-shard-" + c.OrgID + "-CreateCertificate"
}

// ============= Vault Security/RBAC =============

func (c OrgConfig) VaultBasePath() string {
	return shardVaultPrefix + c.OrgID
}

func (c OrgConfig) WorkerVaultPolicyName() string {
	return "fabric-shard-" + c.OrgID + "-worker"
}

func (c OrgConfig) WorkerVaultAuthRole() string {
	return "fabric-shard-" + c.OrgID + "-worker"
}

// VaultSecretPath constructs a full Vault KV v2 secret path.
// Example: VaultSecretPath("database/cert-store/credentials") → "secret/fabric/shard/org1/database/cert-store/credentials"
func (c OrgConfig) VaultSecretPath(subpath string) string {
	if subpath == "" {
		return "secret/" + c.VaultBasePath()
	}
	return "secret/" + c.VaultBasePath() + "/" + subpath
}
