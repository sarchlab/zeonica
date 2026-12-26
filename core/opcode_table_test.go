package core

import (
	"fmt"
	"testing"

	"github.com/sarchlab/zeonica/cgra"
	"github.com/sarchlab/zeonica/internal/opcodetest"
)

// opcodesTestedElsewhere lists the scalar opcodes that the shared table cannot
// express, with the reason.
var opcodesTestedElsewhere = map[string]string{
	"NOP":        "has no result",
	"TRIGGER":    "has no result",
	"PHI_START":  "stateful, see TestStatefulOpcodes",
	"PHI_CONST":  "stateful, see TestStatefulOpcodes",
	"GRANT_ONCE": "stateful, see TestStatefulOpcodes",
	"LOAD":       "memory, see TestDirectMemoryOpcodes",
	"LDD":        "memory, see TestDirectMemoryOpcodes",
	"STORE":      "memory, see TestDirectMemoryOpcodes",
	"STD":        "memory, see TestDirectMemoryOpcodes",
	"LD":         "memory, see test/mem",
	"LDW":        "memory, see test/mem",
	"ST":         "memory, see test/mem",
	"STW":        "memory, see test/mem",
	"JMP":        "legacy branch, not used by any kernel",
	"BEQ":        "legacy branch, not used by any kernel",
	"BNE":        "legacy branch, not used by any kernel",
	"BLT":        "legacy branch, not used by any kernel",
}

func newOpcodeTestState() coreState {
	state := newCastTestState()
	state.States = make(map[string]interface{})
	state.Memory = make([]uint32, 8)
	return state
}

func registerOperands(first, count int) OperandList {
	list := OperandList{}
	for i := 0; i < count; i++ {
		list.Operands = append(list.Operands, Operand{Impl: fmt.Sprintf("$%d", first+i), Color: "RED"})
	}
	return list
}

// evalOpcode runs the opcode on registers $0.. and returns what it writes to two
// destination registers.
func evalOpcode(state *coreState, opCode string, srcs []cgra.Data) [2]cgra.Data {
	const firstDst = 8
	copy(state.Registers, srcs)
	op := Operation{
		OpCode:      opCode,
		ID:          1,
		SrcOperands: registerOperands(0, len(srcs)),
		DstOperands: registerOperands(firstDst, 2),
	}
	emu := instEmulator{}
	for dst, value := range emu.RunOperation(op, state, 0) {
		emu.writeOperand(dst, value, state)
	}
	return [2]cgra.Data{state.Registers[firstDst], state.Registers[firstDst+1]}
}

func checkResults(t *testing.T, label string, got [2]cgra.Data, want cgra.Data) {
	t.Helper()
	for i, value := range got {
		if value.Pred != want.Pred || (want.Pred && value.First() != want.First()) {
			t.Errorf("%s: destination %d = %#x(%t), want %#x(%t)",
				label, i, value.First(), value.Pred, want.First(), want.Pred)
		}
	}
}

func TestOpcodeTable(t *testing.T) {
	covered := make(map[string]bool)
	for _, c := range opcodetest.Shared() {
		covered[c.OpCode] = true
		state := newOpcodeTestState()
		checkResults(t, fmt.Sprintf("%s%v", c.OpCode, c.Srcs), evalOpcode(&state, c.OpCode, c.Srcs), c.Want)
	}

	for opCode := range (instEmulator{}).scalarOpcodeFuncs() {
		if !covered[opCode] && opcodesTestedElsewhere[opCode] == "" {
			t.Errorf("opcode %s has no case in opcodetest.Shared", opCode)
		}
	}
}

func TestVerifyOnlyOpcodesAreRejected(t *testing.T) {
	for _, c := range opcodetest.VerifyOnly() {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("core now supports %s; move its cases to opcodetest.Shared", c.OpCode)
				}
			}()
			state := newOpcodeTestState()
			evalOpcode(&state, c.OpCode, c.Srcs)
		}()
	}
}

func TestStatefulOpcodes(t *testing.T) {
	on := func(v uint32) cgra.Data { return cgra.NewScalarWithPred(v, true) }
	off := func(v uint32) cgra.Data { return cgra.NewScalarWithPred(v, false) }

	type step struct {
		srcs []cgra.Data
		want cgra.Data
	}
	tests := map[string][]step{
		"GRANT_ONCE": {
			{srcs: []cgra.Data{on(9)}, want: on(9)},
			{srcs: []cgra.Data{on(9)}, want: off(9)},
		},
		// The first execution takes the initial value and ignores the back-edge.
		"PHI_START": {
			{srcs: []cgra.Data{on(1), on(2)}, want: on(1)},
			{srcs: []cgra.Data{off(1), on(3)}, want: on(3)},
			{srcs: []cgra.Data{on(4), off(5)}, want: on(4)},
			{srcs: []cgra.Data{off(4), off(5)}, want: off(5)},
		},
		"PHI_CONST": {
			{srcs: []cgra.Data{on(1), on(2)}, want: on(1)},
			{srcs: []cgra.Data{on(1), on(3)}, want: on(3)},
			{srcs: []cgra.Data{on(1), off(4)}, want: off(4)},
		},
	}
	for opCode, steps := range tests {
		state := newOpcodeTestState()
		for i, s := range steps {
			checkResults(t, fmt.Sprintf("%s step %d", opCode, i), evalOpcode(&state, opCode, s.srcs), s.want)
		}
	}
}

func TestDirectMemoryOpcodes(t *testing.T) {
	on := func(v uint32) cgra.Data { return cgra.NewScalarWithPred(v, true) }
	off := func(v uint32) cgra.Data { return cgra.NewScalarWithPred(v, false) }

	for _, ops := range [][2]string{{"STORE", "LOAD"}, {"STD", "LDD"}} {
		store, load := ops[0], ops[1]
		state := newOpcodeTestState()

		evalOpcode(&state, store, []cgra.Data{on(42), on(3)})
		checkResults(t, load, evalOpcode(&state, load, []cgra.Data{on(3)}), on(42))

		// Predicated-off accesses must not touch memory, even out of bounds.
		evalOpcode(&state, store, []cgra.Data{off(7), on(3)})
		evalOpcode(&state, store, []cgra.Data{on(7), off(3)})
		if state.Memory[3] != 42 {
			t.Errorf("predicated-off %s changed memory to %d", store, state.Memory[3])
		}
		checkResults(t, load+" off", evalOpcode(&state, load, []cgra.Data{off(1000)}), off(0))

		for _, access := range []struct {
			opCode string
			srcs   []cgra.Data
		}{{load, []cgra.Data{on(8)}}, {store, []cgra.Data{on(1), on(8)}}} {
			func() {
				defer func() {
					if recover() == nil {
						t.Errorf("out-of-bounds %s did not panic", access.opCode)
					}
				}()
				evalOpcode(&state, access.opCode, access.srcs)
			}()
		}
	}
}
