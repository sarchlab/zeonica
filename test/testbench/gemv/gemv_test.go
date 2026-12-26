package main

import (
	"testing"

	"github.com/sarchlab/zeonica/test/testbench/internal/kerneltest"
)

func TestGemv(t *testing.T) {
	kerneltest.Run(t, kerneltest.Case{
		Name:     "gemv",
		ArchSpec: kerneltest.DefaultArchSpec,
		Program:  "gemv.yaml",
		Kernel:   Gemv,
		WantCycles: map[string]int64{
			kerneltest.InOrder: 277,
			kerneltest.Elastic: 435,
		},
	})
}
