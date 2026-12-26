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
