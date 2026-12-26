//go:build integration

package main

import (
	"testing"

	"github.com/sarchlab/zeonica/test/testbench/internal/kerneltest"
)

func TestFft(t *testing.T) {
	programPath, err := resolveProgramPath()
	if err != nil {
		t.Fatalf("FFT integration fixture is unavailable: %v", err)
	}

	kerneltest.Run(t, kerneltest.Case{
		Name:     "fft",
		ArchSpec: "arch_spec.yaml",
		Program:  programPath,
		Kernel:   Fft,
		WantCycles: map[string]int64{
			kerneltest.InOrder: 42126,
		},
	})
}
