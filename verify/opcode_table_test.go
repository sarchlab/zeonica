package verify

import (
	"fmt"
	"strings"
	"testing"

	"github.com/sarchlab/zeonica/cgra"
	"github.com/sarchlab/zeonica/core"
	"github.com/sarchlab/zeonica/internal/opcodetest"
)

const opcodeTestFirstDst = 8

func newOpcodeTestSimulator(gepStride int) *FunctionalSimulator {
	return NewFunctionalSimulator(nil, &ArchInfo{Rows: 1, Columns: 1, GepStride: gepStride})
}

func registerOperands(first, count int) core.OperandList {
	list := core.OperandList{}
	for i := 0; i < count; i++ {
		list.Operands = append(list.Operands, core.Operand{Impl: fmt.Sprintf("$%d", first+i)})
	}
	return list
}

// evalOpcode runs the opcode on registers $0.. and checks both destinations.
func evalOpcode(t *testing.T, fs *FunctionalSimulator, opCode string, srcs []cgra.Data, want cgra.Data) {
	t.Helper()

	for i, src := range srcs {
		fs.peStates[0][0].WriteReg(i, core.NewScalarWithPred(src.First(), src.Pred))
	}
	fs.executeOp(0, 0, &core.Operation{
		OpCode:      opCode,
		ID:          1,
		SrcOperands: registerOperands(0, len(srcs)),
		DstOperands: registerOperands(opcodeTestFirstDst, 2),
	})
	if fs.err != nil {
		t.Errorf("%s%v: %v", opCode, srcs, fs.err)
		return
	}

	for i := 0; i < 2; i++ {
		got := fs.peStates[0][0].ReadReg(opcodeTestFirstDst + i)
		if got.Pred != want.Pred || (want.Pred && got.First() != want.First()) {
			t.Errorf("%s%v: destination %d = %#x(%t), want %#x(%t)",
				opCode, srcs, i, got.First(), got.Pred, want.First(), want.Pred)
		}
	}
}

func TestOpcodeTable(t *testing.T) {
	cases := append(opcodetest.Shared(), opcodetest.VerifyOnly()...)
	for _, c := range cases {
		evalOpcode(t, newOpcodeTestSimulator(0), c.OpCode, c.Srcs, c.Want)
	}
}

func TestGrantOnceGrantsOnlyOnce(t *testing.T) {
	fs := newOpcodeTestSimulator(0)
	src := []cgra.Data{cgra.NewScalar(9)}
	evalOpcode(t, fs, "GRANT_ONCE", src, cgra.NewScalar(9))
	evalOpcode(t, fs, "GRANT_ONCE", src, cgra.NewScalarWithPred(9, false))
}

func TestThreeOperandGep(t *testing.T) {
	srcs := []cgra.Data{cgra.NewScalar(16), cgra.NewScalar(2), cgra.NewScalar(3)}
	evalOpcode(t, newOpcodeTestSimulator(4), "GEP", srcs, cgra.NewScalar(27))
}

func TestRunRejectsWhatItCannotSimulate(t *testing.T) {
	tests := map[string]core.Operation{
		"NO_SUCH_OP id=3: opcode is not supported": {
			OpCode: "NO_SUCH_OP", ID: 3,
		},
		"GEP id=4: three-operand GEP needs ArchInfo.GepStride": {
			OpCode: "GEP", ID: 4,
			SrcOperands: core.OperandList{Operands: []core.Operand{{Impl: "#1"}, {Impl: "#2"}, {Impl: "#3"}}},
			DstOperands: registerOperands(0, 1),
		},
	}
	for want, op := range tests {
		programs := map[string]core.Program{"(0,0)": {EntryBlocks: []core.EntryBlock{{
			InstructionGroups: []core.InstructionGroup{{Operations: []core.Operation{op}}},
		}}}}
		err := NewFunctionalSimulator(programs, &ArchInfo{Rows: 1, Columns: 1}).Run(10)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Run() error = %v, want it to contain %q", err, want)
		}
	}
}
