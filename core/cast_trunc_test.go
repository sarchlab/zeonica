package core

import (
	"testing"

	"github.com/sarchlab/zeonica/cgra"
)

func newCastTestState() coreState {
	state := newFIFOTestState(4, 4)
	state.Registers = make([]cgra.Data, 16)
	state.Code = Program{DefaultOperationLatency: 1}
	return state
}

func TestCastTruncScalarValues(t *testing.T) {
	emu := instEmulator{}
	negOne := int32(-1)
	negFortyTwo := int32(-42)
	minInt32 := int32(-2147483648)
	var wide uint64 = 0x123456789ABCDEF0
	truncLow32 := uint32(wide)

	tests := []struct {
		name  string
		input cgra.Data
		want  cgra.Data
	}{
		{"zero", cgra.NewScalarWithPred(0, true), cgra.NewScalarWithPred(0, true)},
		{"positive", cgra.NewScalarWithPred(42, true), cgra.NewScalarWithPred(42, true)},
		{"max_int32", cgra.NewScalarWithPred(0x7FFFFFFF, true), cgra.NewScalarWithPred(0x7FFFFFFF, true)},
		{"negative_one", cgra.NewScalarWithPred(uint32(negOne), true), cgra.NewScalarWithPred(uint32(negOne), true)},
		{"negative_val", cgra.NewScalarWithPred(uint32(negFortyTwo), true),
			cgra.NewScalarWithPred(uint32(negFortyTwo), true)},
		{"min_int32", cgra.NewScalarWithPred(uint32(minInt32), true), cgra.NewScalarWithPred(uint32(minInt32), true)},
		{"low_32bits", cgra.NewScalarWithPred(truncLow32, true), cgra.NewScalarWithPred(0x9ABCDEF0, true)},
		{"pred_false_pos", cgra.NewScalarWithPred(42, false), cgra.NewScalarWithPred(42, false)},
		{"pred_false_neg", cgra.NewScalarWithPred(uint32(negFortyTwo), false),
			cgra.NewScalarWithPred(uint32(negFortyTwo), false)},
	}

	op := Operation{
		OpCode:      "CAST_TRUNC",
		SrcOperands: OperandList{Operands: []Operand{{Impl: "$0", Color: "RED"}}},
		DstOperands: OperandList{Operands: []Operand{{Impl: "$1", Color: "RED"}}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			state := newCastTestState()
			state.Registers[0] = tc.input
			for dst, value := range emu.RunOperation(op, &state, 0) {
				emu.writeOperand(dst, value, &state)
			}
			got := state.Registers[1]
			if got.First() != tc.want.First() || got.Pred != tc.want.Pred {
				t.Fatalf("CAST_TRUNC(%#x, pred=%v): got (%#x, pred=%v), want (%#x, pred=%v)",
					tc.input.First(), tc.input.Pred, got.First(), got.Pred, tc.want.First(), tc.want.Pred)
			}
		})
	}
}

func TestCastTruncInPlaceAndMultipleDestinations(t *testing.T) {
	emu := instEmulator{}
	state := newCastTestState()
	state.Registers[0] = cgra.NewScalarWithPred(0xCAFEBABE, true)

	inPlace := Operation{
		OpCode:      "CAST_TRUNC",
		SrcOperands: OperandList{Operands: []Operand{{Impl: "$0", Color: "RED"}}},
		DstOperands: OperandList{Operands: []Operand{{Impl: "$0", Color: "RED"}}},
	}
	for dst, value := range emu.RunOperation(inPlace, &state, 0) {
		emu.writeOperand(dst, value, &state)
	}
	if state.Registers[0].First() != 0xCAFEBABE || !state.Registers[0].Pred {
		t.Fatalf("in-place CAST_TRUNC failed: got (%#x, pred=%v)",
			state.Registers[0].First(), state.Registers[0].Pred)
	}

	multiDst := Operation{
		OpCode:      "CAST_TRUNC",
		SrcOperands: OperandList{Operands: []Operand{{Impl: "$0", Color: "RED"}}},
		DstOperands: OperandList{Operands: []Operand{
			{Impl: "$1", Color: "RED"},
			{Impl: "$2", Color: "RED"},
		}},
	}
	for dst, value := range emu.RunOperation(multiDst, &state, 0) {
		emu.writeOperand(dst, value, &state)
	}
	for _, reg := range []int{1, 2} {
		if state.Registers[reg].First() != 0xCAFEBABE || !state.Registers[reg].Pred {
			t.Fatalf("multi-dst CAST_TRUNC reg $%d failed: got (%#x, pred=%v)",
				reg, state.Registers[reg].First(), state.Registers[reg].Pred)
		}
	}
}
