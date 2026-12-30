package config

import (
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	full := map[string]string{
		"TEMPORAL_ADDRESS":     "temporal:7233",
		"TEMPORAL_NAMESPACE":   "infra",
		"TEMPORAL_TASK_QUEUE":  "infra",
		"HEALTH_CHECK_ADDRESS": ":8080",
		"VAULT_ADDR":           "http://vault:8200",
		"OPERATOR_ID":          "metacensus",
	}
	without := func(name string) map[string]string {
		env := map[string]string{}
		for k, v := range full {
			if k != name {
				env[k] = v
			}
		}
		return env
	}

	cases := []struct {
		name    string
		env     map[string]string
		wantErr string
	}{
		{name: "success - every required variable set", env: full},
		{name: "error - no HEALTH_CHECK_ADDRESS", env: without("HEALTH_CHECK_ADDRESS"), wantErr: "HEALTH_CHECK_ADDRESS"},
		{name: "error - no TEMPORAL_ADDRESS", env: without("TEMPORAL_ADDRESS"), wantErr: "TEMPORAL_ADDRESS"},
		{name: "error - no TEMPORAL_NAMESPACE", env: without("TEMPORAL_NAMESPACE"), wantErr: "TEMPORAL_NAMESPACE"},
		{name: "error - no TEMPORAL_TASK_QUEUE", env: without("TEMPORAL_TASK_QUEUE"), wantErr: "TEMPORAL_TASK_QUEUE"},
		{name: "error - no VAULT_ADDR", env: without("VAULT_ADDR"), wantErr: "VAULT_ADDR"},
		{name: "error - no OPERATOR_ID", env: without("OPERATOR_ID"), wantErr: "OPERATOR_ID"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := load(func(name string) string { return tc.env[name] })
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("err = %v, want one naming %s", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if cfg.Temporal.Address != "temporal:7233" || cfg.TaskQueue != "infra" || cfg.Vault.Address != "http://vault:8200" {
				t.Errorf("cfg = %+v, want the values set", cfg)
			}
		})
	}
}

func TestOrg(t *testing.T) {
	if _, err := Org(&Config{}); err == nil {
		t.Error("Org of a Config naming no ORG_ID: err = nil, want one")
	}
	org, err := Org(&Config{OrgID: "org1"})
	if err != nil || org.OrgID != "org1" {
		t.Errorf("Org = %+v, %v, want org1", org, err)
	}
}
