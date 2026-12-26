package runtimecfg

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveExitDelay(t *testing.T) {
	tests := []struct {
		name    string
		spec    string
		want    *int
		wantErr bool
	}{
		{name: "unset", spec: "simulator: {}\n"},
		{name: "zero", spec: "simulator:\n  exit_delay: 0\n", want: intPtr(0)},
		{name: "set", spec: "simulator:\n  exit_delay: 500\n", want: intPtr(500)},
		{name: "negative", spec: "simulator:\n  exit_delay: -1\n", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "arch_spec.yaml")
			if err := os.WriteFile(path, []byte(tt.spec), 0o600); err != nil {
				t.Fatalf("write arch spec: %v", err)
			}
			spec, err := Load(path)
			if err != nil {
				t.Fatalf("load arch spec: %v", err)
			}

			cfg, err := Resolve(spec, "exit-delay")
			if tt.wantErr {
				if err == nil || !strings.Contains(err.Error(), "simulator.exit_delay") {
					t.Fatalf("error = %v, want one about simulator.exit_delay", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("resolve: %v", err)
			}
			if (cfg.ExitDelay == nil) != (tt.want == nil) ||
				(tt.want != nil && *cfg.ExitDelay != *tt.want) {
				t.Errorf("exit delay = %v, want %v", cfg.ExitDelay, tt.want)
			}
		})
	}
}
