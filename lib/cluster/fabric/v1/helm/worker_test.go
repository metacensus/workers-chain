package helm

import (
	"testing"

	"github.com/metacensus/workers-chain/lib/workers/config"
)

func TestWorkerValues_ImageTag(t *testing.T) {
	config.Version = "v1.2.3"
	t.Cleanup(func() { config.Version = "" })
	operator := config.NewOperatorConfig("metacensus")

	cases := []struct {
		name   string
		values *WorkerValues
	}{
		{name: "success - shard worker", values: NewWorkerValues(&config.Config{}, operator, config.NewOrgConfig("org1"))},
		{name: "success - fabric worker", values: NewOperatorWorkerValues(&config.Config{}, operator)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.values.Image.Tag; got != "v1.2.3" {
				t.Errorf("Image.Tag = %q, want %q", got, "v1.2.3")
			}
		})
	}
}

func TestWorkerValues_ImageRepository(t *testing.T) {
	operator := config.NewOperatorConfig("metacensus")

	cases := []struct {
		name   string
		values *WorkerValues
		want   string
	}{
		{name: "success - shard worker", values: NewWorkerValues(&config.Config{}, operator, config.NewOrgConfig("org1")), want: "metacensus/worker-fabric-shard"},
		{name: "success - fabric worker", values: NewOperatorWorkerValues(&config.Config{}, operator), want: "metacensus/worker-fabric"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.values.Image.Repository; got != tc.want {
				t.Errorf("Image.Repository = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestWorkerValues_Addresses(t *testing.T) {
	cfg := &config.Config{}
	cfg.Temporal.Address = "x:1"
	cfg.Vault.Address = "x:1"
	operator := config.NewOperatorConfig("metacensus")

	cases := []struct {
		name   string
		values *WorkerValues
	}{
		{name: "success - shard worker", values: NewWorkerValues(cfg, operator, config.NewOrgConfig("org1"))},
		{name: "success - fabric worker", values: NewOperatorWorkerValues(cfg, operator)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.values.Temporal.Address; got != "x:1" {
				t.Errorf("Temporal.Address = %q, want %q", got, "x:1")
			}
			if got := tc.values.Vault.Address; got != "x:1" {
				t.Errorf("Vault.Address = %q, want %q", got, "x:1")
			}
		})
	}
}
