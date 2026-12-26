package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/sarchlab/akita/v4/sim"
	"github.com/sarchlab/zeonica/api"
	"github.com/sarchlab/zeonica/cgra"
	"github.com/sarchlab/zeonica/config"
	"github.com/sarchlab/zeonica/core"
)

func operands(impls ...string) core.OperandList {
	list := core.OperandList{}
	for _, impl := range impls {
		list.Operands = append(list.Operands, core.Operand{Impl: impl, Color: "R"})
	}
	return list
}

// addThenReturn builds a program that adds one to src and returns the sum.
func addThenReturn(src string) core.Program {
	return core.Program{EntryBlocks: []core.EntryBlock{{
		InstructionGroups: []core.InstructionGroup{
			{Operations: []core.Operation{
				{OpCode: "ADD", ID: 7, SrcOperands: operands(src, "#1"), DstOperands: operands("$0")},
			}},
			{Operations: []core.Operation{
				{OpCode: "RETURN_VALUE", ID: 8, SrcOperands: operands("$0")},
			}},
		},
	}}}
}

func newDeviceAndDriver() (sim.Engine, cgra.Device, api.Driver) {
	engine := sim.NewSerialEngine()
	driver := api.DriverBuilder{}.
		WithEngine(engine).
		WithFreq(1 * sim.GHz).
		Build("Driver")
	device := config.DeviceBuilder{}.
		WithEngine(engine).
		WithFreq(1 * sim.GHz).
		WithWidth(2).
		WithHeight(1).
		Build("Device")
	driver.RegisterDevice(device)
	return engine, device, driver
}

// runAndRecover runs the driver and returns the panic message, if any.
func runAndRecover(driver api.Driver) (message string) {
	defer func() {
		if r := recover(); r != nil {
			message = fmt.Sprint(r)
		}
	}()
	driver.Run()
	return ""
}

func TestRunReportsDeadlockWithoutReturn(t *testing.T) {
	engine, device, driver := newDeviceAndDriver()
	// Nothing ever sends to the east port of PE(0,0).
	driver.MapProgram(addThenReturn("East"), [2]int{0, 0})
	engine.Schedule(sim.MakeTickEvent(device.GetTile(0, 0).GetTickingComponent(), 0))

	message := runAndRecover(driver)
	for _, want := range []string{"deadlock", "no core reached its return", "PE(0,0) ADD id=7: operand_wait"} {
		if !strings.Contains(message, want) {
			t.Errorf("panic message %q does not contain %q", message, want)
		}
	}
}

func TestRunReportsUnacceptedFeedIn(t *testing.T) {
	_, _, driver := newDeviceAndDriver()
	// PE(0,0) has no program, so its buffers fill up and the rest is never sent.
	driver.FeedIn(make([]uint32, 100), cgra.West, [2]int{0, 1}, 1, "R")

	message := runAndRecover(driver)
	if !strings.Contains(message, "1 FeedIn task(s) were not fully accepted") {
		t.Errorf("unexpected panic message: %q", message)
	}
}

func TestRunAcceptsCompletedProgram(t *testing.T) {
	_, device, driver := newDeviceAndDriver()
	driver.MapProgram(addThenReturn("West"), [2]int{0, 0})
	driver.FeedIn([]uint32{41}, cgra.West, [2]int{0, 1}, 1, "R")

	if message := runAndRecover(driver); message != "" {
		t.Fatalf("unexpected panic: %s", message)
	}
	if got := device.GetTile(0, 0).GetRetVal(); got != 42 {
		t.Errorf("return value = %d, want 42", got)
	}
}
