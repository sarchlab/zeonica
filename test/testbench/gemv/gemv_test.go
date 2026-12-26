package main

import (
	"testing"

	"github.com/sarchlab/zeonica/test/testbench/internal/kerneltest"
)

func TestGemv(t *testing.T) {
	kerneltest.Run(t, kerneltest.Case{
		Name:       "gemv",
		ArchSpec:   kerneltest.DefaultArchSpec,
		Program:    "gemv.yaml",
		Kernel:     Gemv,
		WantCycles: 277,
	})
}
