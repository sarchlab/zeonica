package config

import (
	"bytes"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/sarchlab/akita/v4/sim"
	"github.com/sarchlab/zeonica/cgra"
	"github.com/sarchlab/zeonica/core"
)

func buildSkipLinkDevice(engine sim.Engine, width, height int, links []LinkOverride) cgra.Device {
	return DeviceBuilder{}.
		WithEngine(engine).
		WithFreq(1 * sim.GHz).
		WithWidth(width).
		WithHeight(height).
		WithLinkOverrides(links).
		Build("Device")
}

func runDevice(engine sim.Engine, dev cgra.Device, programs map[string]core.Program) {
	width, height := dev.GetSize()
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			tile := dev.GetTile(x, y)
			if program, found := programs[fmt.Sprintf("(%d,%d)", x, y)]; found {
				tile.MapProgram(program, x, y)
			}
			engine.Schedule(sim.MakeTickEvent(tile.GetTickingComponent(), 0))
		}
	}

	if err := engine.Run(); err != nil {
		panic(err)
	}
}

func TestSkipLinkCarriesDataBothWays(t *testing.T) {
	programs := core.LoadProgramFileFromYAML("testdata/skip_link_4x1.yaml")
	links := []LinkOverride{
		{SrcX: 0, SrcY: 0, DstX: 2, DstY: 0, Existence: true},
		{SrcX: 2, SrcY: 0, DstX: 0, DstY: 0, Existence: true},
	}

	// Building twice checks that registration is idempotent.
	for run := range 2 {
		engine := sim.NewSerialEngine()
		dev := buildSkipLinkDevice(engine, 4, 1, links)
		runDevice(engine, dev, programs)

		if got := dev.GetTile(0, 0).GetRetVal(); got != 43 {
			t.Fatalf("run %d: tile (0,0) returned %d, want 43", run, got)
		}
	}
}

func TestUnregisteredSkipLinkSideOperandPanics(t *testing.T) {
	const unregistered = "X9Y-9"
	if _, found := cgra.LookupSkipLinkSide(unregistered); found {
		t.Fatalf("test needs %s to be unregistered", unregistered)
	}

	operand := core.Operand{Impl: unregistered, Color: "RED"}
	immediate := core.Operand{Impl: "#1", Color: "RED"}
	cases := map[string]core.Operation{
		"send": {
			OpCode:      "CONSTANT",
			SrcOperands: core.OperandList{Operands: []core.Operand{immediate}},
			DstOperands: core.OperandList{Operands: []core.Operand{operand}},
		},
		"receive": {
			OpCode:      "RETURN_VALUE",
			SrcOperands: core.OperandList{Operands: []core.Operand{operand}},
		},
	}

	for name, operation := range cases {
		t.Run(name, func(t *testing.T) {
			program := core.Program{EntryBlocks: []core.EntryBlock{{
				InstructionGroups: []core.InstructionGroup{{
					Operations: []core.Operation{operation},
				}},
			}}}

			engine := sim.NewSerialEngine()
			dev := buildSkipLinkDevice(engine, 4, 1, []LinkOverride{
				{SrcX: 0, SrcY: 0, DstX: 2, DstY: 0, Existence: true},
			})

			var recovered any
			func() {
				defer func() { recovered = recover() }()
				runDevice(engine, dev, map[string]core.Program{"(0,0)": program})
			}()

			if recovered == nil {
				t.Fatalf("expected a panic for operand %s", unregistered)
			}
			if !strings.Contains(fmt.Sprint(recovered), unregistered) {
				t.Fatalf("panic does not name the operand: %v", recovered)
			}
		})
	}
}

func TestInvalidLinkOverridePanics(t *testing.T) {
	cases := map[string]LinkOverride{
		"outside grid": {SrcX: 0, SrcY: 0, DstX: 4, DstY: 0, Existence: true},
		"self link":    {SrcX: 1, SrcY: 0, DstX: 1, DstY: 0, Existence: true},
	}

	for name, link := range cases {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatalf("expected a panic for link %+v", link)
				}
			}()
			buildSkipLinkDevice(sim.NewSerialEngine(), 4, 1, []LinkOverride{link})
		})
	}
}

func TestRemovedMeshLinkWarns(t *testing.T) {
	var logs bytes.Buffer
	defaultLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(defaultLogger) })

	buildSkipLinkDevice(sim.NewSerialEngine(), 4, 2, []LinkOverride{
		{SrcX: 1, SrcY: 0, DstX: 2, DstY: 0, Existence: false},
		{SrcX: 1, SrcY: 0, DstX: 2, DstY: 1, Existence: false},
		{SrcX: 0, SrcY: 0, DstX: 3, DstY: 0, Existence: false},
		{SrcX: 0, SrcY: 1, DstX: 1, DstY: 1, Existence: true},
	})

	output := logs.String()
	if !strings.Contains(output, "level=WARN") {
		t.Fatalf("expected a warning, got %q", output)
	}
	if !strings.Contains(output, "(1,0)->(2,0), (1,0)->(2,1)") {
		t.Fatalf("warning does not name the removed mesh links: %q", output)
	}
	// A removed skip link is not wired, so it is modeled correctly.
	if strings.Contains(output, "(0,0)->(3,0)") {
		t.Fatalf("warning names a skip link: %q", output)
	}
}

func TestNoWarningWithoutRemovedMeshLinks(t *testing.T) {
	var logs bytes.Buffer
	defaultLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(defaultLogger) })

	buildSkipLinkDevice(sim.NewSerialEngine(), 4, 1, []LinkOverride{
		{SrcX: 0, SrcY: 0, DstX: 2, DstY: 0, Existence: true},
	})

	if logs.Len() != 0 {
		t.Fatalf("expected no log output, got %q", logs.String())
	}
}
