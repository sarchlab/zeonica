package main

import (
	"testing"

	"github.com/sarchlab/zeonica/test/testbench/internal/kerneltest"
)

func TestHistogram(t *testing.T) {
	kerneltest.Run(t, kerneltest.Case{
		Name:     "histogram",
		ArchSpec: kerneltest.DefaultArchSpec,
		Program:  "tmp-generated-instructions.yaml",
		Env:      map[string]string{"ZEONICA_RAND_SEED": "1"},
		Kernel:   Histogram,
		WantCycles: map[string]int64{
			kerneltest.InOrder: 227,
			kerneltest.Elastic: 227,
		},
	})
}

// TestHistogramFIFOModel covers a program with an instruction group in which one
// operation reads a register that another one writes.
func TestHistogramFIFOModel(t *testing.T) {
	kerneltest.Run(t, kerneltest.Case{
		Name:            "histogram_fifo",
		ArchSpec:        kerneltest.DefaultArchSpec,
		Program:         "tmp-generated-instructions.yaml",
		Env:             map[string]string{"ZEONICA_RAND_SEED": "1"},
		Kernel:          Histogram,
		EnableFIFOModel: true,
		WantCycles: map[string]int64{
			kerneltest.InOrder: 227,
			kerneltest.Elastic: 227,
		},
	})
}
