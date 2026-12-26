package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/sarchlab/zeonica/test/testbench/internal/kerneltest"
)

// TestHistogramSlowDiv runs the histogram with a DIV that is slower than the
// mapping was compiled for. The RETURN does not wait for the DIV chain, so the
// default exit delay would drop the last stores.
func TestHistogramSlowDiv(t *testing.T) {
	tests := []struct {
		divLatency    int
		wantLastStore int64
		wantCycles    int64
	}{
		{divLatency: 8, wantLastStore: 265, wantCycles: 1127},
		{divLatency: 16, wantLastStore: 425, wantCycles: 1126},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("div=%d", tt.divLatency), func(t *testing.T) {
			latencyFile := filepath.Join(t.TempDir(), "latency.yaml")
			profile := fmt.Sprintf("default_latency: 1\nopcodes:\n  DIV: %d\n", tt.divLatency)
			if err := os.WriteFile(latencyFile, []byte(profile), 0o600); err != nil {
				t.Fatalf("write latency file: %v", err)
			}

			exitDelay := 1000
			kerneltest.Run(t, kerneltest.Case{
				Name:      "histogram_slow_div",
				ArchSpec:  kerneltest.DefaultArchSpec,
				Program:   "tmp-generated-instructions.yaml",
				ExitDelay: &exitDelay,
				Env: map[string]string{
					"ZEONICA_RAND_SEED":              "1",
					"ZEONICA_OPERATION_LATENCY_FILE": latencyFile,
				},
				WantLastStoreCycle: tt.wantLastStore,
				Kernel:             Histogram,
				WantCycles:         map[string]int64{kerneltest.InOrder: tt.wantCycles},
			})
		})
	}
}
