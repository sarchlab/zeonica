package main

import (
	"testing"

	"github.com/sarchlab/zeonica/test/testbench/internal/kerneltest"
)

func TestBiCGLocalMemory(t *testing.T) {
	kerneltest.Run(t, kerneltest.Case{
		Name:       "bicg_local",
		ArchSpec:   kerneltest.DefaultArchSpec,
		Program:    "bicg.yaml",
		Kernel:     BiCG,
		WantCycles: 742,
	})
}

func TestBiCGBankedSharedMemory(t *testing.T) {
	kerneltest.Run(t, kerneltest.Case{
		Name:       "bicg_shared",
		ArchSpec:   "arch_spec_shared.yaml",
		Program:    "bicg.yaml",
		Kernel:     BiCG,
		WantCycles: 857,
	})
}
