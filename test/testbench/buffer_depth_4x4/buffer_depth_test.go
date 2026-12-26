package main

import (
	"testing"

	"github.com/sarchlab/zeonica/test/testbench/internal/kerneltest"
)

func TestBufferDepth(t *testing.T) {
	kerneltest.Run(t, kerneltest.Case{
		Name:     "buffer_depth",
		ArchSpec: "arch_spec.yaml",
		Program:  "buffer_depth_4x4.yaml",
		Kernel:   runBufferDepth4x4,
		WantCycles: map[string]int64{
			kerneltest.InOrder: 260,
			kerneltest.Elastic: 1028,
		},
	})
}

func TestBufferDepth8(t *testing.T) {
	kerneltest.Run(t, kerneltest.Case{
		Name:     "buffer_depth8",
		ArchSpec: "arch_spec_depth8.yaml",
		Program:  "buffer_depth_4x4.yaml",
		Kernel:   runBufferDepth4x4,
		WantCycles: map[string]int64{
			kerneltest.InOrder: 260,
			kerneltest.Elastic: 1028,
		},
	})
}
