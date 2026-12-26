package main

import (
	"testing"

	"github.com/sarchlab/zeonica/test/testbench/internal/kerneltest"
)

func TestFir(t *testing.T) {
	kerneltest.Run(t, kerneltest.Case{
		Name:     "fir",
		ArchSpec: kerneltest.DefaultArchSpec,
		Program:  "tmp-generated-instructions.yaml",
		Kernel:   Fir,
		WantCycles: map[string]int64{
			kerneltest.InOrder: 165,
			kerneltest.Elastic: 333,
		},
	})
}
