package main

import (
	"testing"

	"github.com/sarchlab/zeonica/test/testbench/internal/kerneltest"
)

func TestAxpy(t *testing.T) {
	kerneltest.Run(t, kerneltest.Case{
		Name:       "axpy",
		ArchSpec:   kerneltest.DefaultArchSpec,
		Program:    "tmp-generated-instructions.yaml",
		Kernel:     Axpy,
		WantCycles: 183,
	})
}
