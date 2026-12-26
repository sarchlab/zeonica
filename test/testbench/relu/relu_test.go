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

// TestReluFIFOModel covers a program with an instruction group in which one
// operation reads a register that another one writes.
func TestReluFIFOModel(t *testing.T) {
	kerneltest.Run(t, kerneltest.Case{
		Name:            "relu_fifo",
		ArchSpec:        kerneltest.DefaultArchSpec,
		Program:         "relu_instruction.yaml",
		Kernel:          Relu,
		EnableFIFOModel: true,
		WantCycles: map[string]int64{
			kerneltest.InOrder: 263,
			kerneltest.Elastic: 263,
		},
	})
}
