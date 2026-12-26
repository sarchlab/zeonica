package main

import (
	"testing"

	"github.com/sarchlab/zeonica/test/testbench/internal/kerneltest"
)

func TestGemm(t *testing.T) {
	kerneltest.Run(t, kerneltest.Case{
		Name:     "gemm",
		ArchSpec: kerneltest.DefaultArchSpec,
		Program:  "gemm.yaml",
		Kernel:   Gemm,
		WantCycles: map[string]int64{
			kerneltest.InOrder: 1195,
			kerneltest.Elastic: 2269,
		},
	})
}

// TestGemmFIFOModel covers a program with an instruction group in which one
// operation reads a register that another one writes.
func TestGemmFIFOModel(t *testing.T) {
	kerneltest.Run(t, kerneltest.Case{
		Name:            "gemm_fifo",
		ArchSpec:        kerneltest.DefaultArchSpec,
		Program:         "gemm.yaml",
		Kernel:          Gemm,
		EnableFIFOModel: true,
		WantCycles: map[string]int64{
			kerneltest.InOrder: 1195,
			kerneltest.Elastic: 2269,
		},
	})
}
