package core

import (
	"testing"

	"github.com/sarchlab/zeonica/cgra"
)

func TestReturnExitDelay(t *testing.T) {
	zero, fifty := 0, 50
	tests := []struct {
		name     string
		opCode   string
		delay    *int
		wantExit float64
	}{
		{name: "value default", opCode: "RETURN_VALUE", wantExit: 10},
		{name: "void default", opCode: "RETURN_VOID", wantExit: 10 + ExitDelay},
		{name: "value configured", opCode: "RETURN_VALUE", delay: &fifty, wantExit: 60},
		{name: "void configured", opCode: "RETURN_VOID", delay: &fifty, wantExit: 60},
		{name: "void configured to zero", opCode: "RETURN_VOID", delay: &zero, wantExit: 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state := newReturnState(tt.delay)
			runReturn(state, tt.opCode, 7, true, 10)

			if !*state.exit {
				t.Fatal("the RETURN did not request an exit")
			}
			if got := *state.requestExitTimestamp; got != tt.wantExit {
				t.Errorf("exit time = %v, want %v", got, tt.wantExit)
			}
		})
	}
}

func TestConfiguredExitDelayKeepsFirstReturn(t *testing.T) {
	delay := 50
	state := newReturnState(&delay)

	runReturn(state, "RETURN_VALUE", 6, false, 5)
	if *state.exit {
		t.Fatal("an invalid RETURN requested an exit")
	}
	runReturn(state, "RETURN_VALUE", 7, true, 10)
	runReturn(state, "RETURN_VALUE", 8, true, 20)

	if got := *state.retVal; got != 7 {
		t.Errorf("return value = %d, want 7 from the first RETURN", got)
	}
	if got := *state.requestExitTimestamp; got != 60 {
		t.Errorf("exit time = %v, want 60 from the first RETURN", got)
	}
}

func newReturnState(delay *int) *coreState {
	return &coreState{
		exit:                 new(bool),
		retVal:               new(uint32),
		requestExitTimestamp: new(float64),
		exitDelay:            delay,
		Registers:            make([]cgra.Data, 1),
		Directions:           map[string]bool{},
	}
}

func runReturn(state *coreState, opCode string, value uint32, pred bool, time float64) {
	state.Registers[0] = cgra.NewScalarWithPred(value, pred)
	instEmulator{}.RunOperation(Operation{
		OpCode:      opCode,
		SrcOperands: OperandList{Operands: []Operand{{Impl: "$0"}}},
	}, state, time)
}
