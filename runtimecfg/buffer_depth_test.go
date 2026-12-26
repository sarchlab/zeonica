package runtimecfg

import (
	"fmt"
	"testing"

	"github.com/sarchlab/akita/v4/sim"
	"github.com/sarchlab/zeonica/core"
)

const (
	burstLength   = 12
	consumerDelay = 20
)

// TestCorePortBufferDepth sends a burst to a core that starts receiving late.
// The producer can only finish early if the port buffers hold the burst, so its
// finish time shows that the depths in the arch spec take effect. Most kernels
// do not show this: their cycle counts are the same at every depth.
//
// Each depth sizes both an akita port buffer and a queue in the core, so a link
// holds 2*(incoming+outgoing) values. 16 or more are enough for the whole burst.
func TestCorePortBufferDepth(t *testing.T) {
	for _, tc := range []struct {
		incoming, outgoing int
		want               int
	}{
		{1, 1, 31},
		{2, 2, 27},
		{4, 4, 12},
		{8, 8, 12},
		{8, 1, 12},
		{1, 8, 12},
	} {
		t.Run(fmt.Sprintf("in%d_out%d", tc.incoming, tc.outgoing), func(t *testing.T) {
			if got := producerFinishCycle(t, tc.incoming, tc.outgoing); got != tc.want {
				t.Errorf("producer finished at cycle %d, want %d", got, tc.want)
			}
		})
	}
}

func producerFinishCycle(t *testing.T, incoming, outgoing int) int {
	t.Helper()

	spec, err := Load("../test/arch_spec/arch_spec.yaml")
	if err != nil {
		t.Fatalf("load arch spec: %v", err)
	}
	fifo := true
	spec.Simulator.EnableFIFOModel = &fifo
	spec.Simulator.Device.PortIncomingBufferDepth = &incoming
	spec.Simulator.Device.PortOutgoingBufferDepth = &outgoing
	cfg, err := Resolve(spec, "buffer_depth")
	if err != nil {
		t.Fatalf("resolve runtime config: %v", err)
	}
	rt, err := BuildRuntime(cfg, nil)
	if err != nil {
		t.Fatalf("build runtime: %v", err)
	}

	producer, consumer := rt.Device.GetTile(0, 0), rt.Device.GetTile(1, 0)
	rt.Driver.MapProgram(burstProducer(), [2]int{0, 0})
	rt.Driver.MapProgram(lateConsumer(), [2]int{1, 0})
	rt.Engine.Schedule(sim.MakeTickEvent(producer.GetTickingComponent(), 0))
	rt.Engine.Schedule(sim.MakeTickEvent(consumer.GetTickingComponent(), 0))

	finish := -1
	rt.Engine.AcceptHook(hookFunc(func() {
		if finish < 0 && producer.GetMemory(0, 0, 0) == 1 {
			finish = int(float64(rt.Engine.CurrentTime())*1e9 + 0.5)
		}
	}))
	rt.Driver.Run()
	return finish
}

type hookFunc func()

func (f hookFunc) Func(sim.HookCtx) { f() }

// burstProducer sends the burst and then writes 1 to address 0.
func burstProducer() core.Program {
	groups := make([]core.InstructionGroup, 0, burstLength+1)
	for i := range burstLength {
		groups = append(groups, instruction("MOV", i, operands("#5"), operands("East")))
	}
	groups = append(groups, instruction("STORE", burstLength, operands("#1", "#0"), core.OperandList{}))
	return core.Program{EntryBlocks: []core.EntryBlock{{InstructionGroups: groups}}}
}

func lateConsumer() core.Program {
	groups := make([]core.InstructionGroup, 0, consumerDelay+burstLength+1)
	for i := range consumerDelay {
		groups = append(groups, instruction("MOV", i, operands("#0"), operands("$1")))
	}
	for i := range burstLength {
		groups = append(groups, instruction("MOV", consumerDelay+i, operands("West"), operands("$0")))
	}
	groups = append(groups,
		instruction("RETURN_VALUE", consumerDelay+burstLength, operands("$0"), core.OperandList{}))
	return core.Program{EntryBlocks: []core.EntryBlock{{InstructionGroups: groups}}}
}

func instruction(opcode string, id int, src, dst core.OperandList) core.InstructionGroup {
	return core.InstructionGroup{Operations: []core.Operation{
		{OpCode: opcode, ID: id, SrcOperands: src, DstOperands: dst},
	}}
}

func operands(impls ...string) core.OperandList {
	var list core.OperandList
	for _, impl := range impls {
		list.Operands = append(list.Operands, core.Operand{Impl: impl, Color: "R"})
	}
	return list
}
