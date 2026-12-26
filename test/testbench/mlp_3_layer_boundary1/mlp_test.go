package main

import (
	"path/filepath"
	"testing"

	"github.com/sarchlab/zeonica/test/testbench/internal/kerneltest"
)

func TestMLP3LayerBoundary1(t *testing.T) {
	kerneltest.IsolateEnv(t)
	t.Setenv("ZEONICA_RAND_SEED", "1")
	// A zero weight makes every later value zero, which would hide wrong results.
	t.Setenv("ZEONICA_MLP_WEIGHT_MIN", "1")

	archSpec, err := filepath.Abs("arch_spec.yaml")
	if err != nil {
		t.Fatalf("resolve arch spec: %v", err)
	}
	// The testbench writes its logs and reports to the working directory.
	t.Chdir(t.TempDir())

	mismatch, summary := runBoundary1MLP(archSpec)
	if mismatch != 0 {
		t.Errorf("%d wrong outputs", mismatch)
	}
	for _, stage := range summary.Stages {
		kerneltest.CheckCycles(t, stage.Name, stage.DeltaCycles, 175)
	}
}
