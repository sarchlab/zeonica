package main

import (
	"testing"

	"github.com/sarchlab/zeonica/test/testbench/internal/kerneltest"
)

func TestGemm(t *testing.T) {
	kerneltest.Run(t, kerneltest.Case{
		Name:       "gemm",
		ArchSpec:   kerneltest.DefaultArchSpec,
		Program:    "gemm.yaml",
		Kernel:     Gemm,
		WantCycles: 1195,
	})
}
