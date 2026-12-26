package main

import (
	"testing"

	"github.com/sarchlab/zeonica/test/testbench/internal/kerneltest"
)

func TestRelu(t *testing.T) {
	kerneltest.Run(t, kerneltest.Case{
		Name:     "relu",
		ArchSpec: kerneltest.DefaultArchSpec,
		Program:  "relu_instruction.yaml",
		Kernel:   Relu,
		WantCycles: map[string]int64{
			kerneltest.InOrder: 263,
			kerneltest.Elastic: 263,
		},
	})
}
