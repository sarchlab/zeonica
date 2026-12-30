package config

import (
	"fmt"
	"strings"
	"testing"

	"github.com/sarchlab/akita/v4/sim"
	"github.com/sarchlab/zeonica/core"
)

func linkOverride(srcX, srcY, dstX, dstY int, existence bool) LinkOverride {
	return LinkOverride{SrcX: srcX, SrcY: srcY, DstX: dstX, DstY: dstY, Existence: existence}
}

func redOperands(names ...string) core.OperandList {
	var list core.OperandList
	for _, name := range names {
		list.Operands = append(list.Operands, core.Operand{Impl: name, Color: "RED"})
	}
	return list
}

// singleOpProgram runs one operation. Its ID is 7 so that errors can be checked for it.
func singleOpProgram(opCode string, src, dst core.OperandList) core.Program {
	return core.Program{EntryBlocks: []core.EntryBlock{{
		InstructionGroups: []core.InstructionGroup{{
			Operations: []core.Operation{{OpCode: opCode, ID: 7, SrcOperands: src, DstOperands: dst}},
		}},
	}}}
}

func sendProgram(side string) core.Program {
	return singleOpProgram("CONSTANT", redOperands("#42"), redOperands(side))
}

func recvProgram(side string) core.Program {
	return singleOpProgram("RETURN_VALUE", redOperands(side), core.OperandList{})
}

// mapProgramPanic returns the panic message of MapProgram, or "" if it accepts the program.
func mapProgramPanic(links []LinkOverride, program core.Program, x, y int) (message string) {
	tile := buildSkipLinkDevice(sim.NewSerialEngine(), 4, 2, links).GetTile(x, y)

	defer func() {
		if r := recover(); r != nil {
			message = fmt.Sprint(r)
		}
	}()
	tile.MapProgram(program, x, y)

	return ""
}

type rejectedProgramCase struct {
	links   []LinkOverride
	program core.Program
	x, y    int
	want    string
}

func runRejectedProgramCases(t *testing.T, cases map[string]rejectedProgramCase) {
	t.Helper()

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got := mapProgramPanic(tc.links, tc.program, tc.x, tc.y)
			if !strings.Contains(got, tc.want) {
				t.Fatalf("panic = %q, want it to contain %q", got, tc.want)
			}
		})
	}
}

func TestProgramOnRemovedMeshLinkPanics(t *testing.T) {
	runRejectedProgramCases(t, map[string]rejectedProgramCase{
		"send": {
			links:   []LinkOverride{linkOverride(1, 0, 2, 0, false)},
			program: sendProgram("EAST"), x: 1, y: 0,
			want: "tile (1,0): CONSTANT (id 7) sends to East",
		},
		"receive": {
			links:   []LinkOverride{linkOverride(1, 0, 2, 0, false)},
			program: recvProgram("WEST"), x: 2, y: 0,
			want: "tile (2,0): RETURN_VALUE (id 7) receives from West",
		},
		"opposite direction of the wiring order": {
			links:   []LinkOverride{linkOverride(2, 0, 1, 0, false)},
			program: sendProgram("West"), x: 2, y: 0,
			want: "tile (2,0): CONSTANT (id 7) sends to West",
		},
		"vertical link": {
			links:   []LinkOverride{linkOverride(1, 0, 1, 1, false)},
			program: recvProgram("SOUTH"), x: 1, y: 1,
			want: "tile (1,1): RETURN_VALUE (id 7) receives from South",
		},
		"north east link": {
			links:   []LinkOverride{linkOverride(1, 0, 2, 1, false)},
			program: sendProgram("NORTHEAST"), x: 1, y: 0,
			want: "tile (1,0): CONSTANT (id 7) sends to NorthEast",
		},
		"north west link": {
			links:   []LinkOverride{linkOverride(1, 0, 0, 1, false)},
			program: sendProgram("NORTHWEST"), x: 1, y: 0,
			want: "tile (1,0): CONSTANT (id 7) sends to NorthWest",
		},
		"last entry removes": {
			links:   []LinkOverride{linkOverride(1, 0, 2, 0, true), linkOverride(1, 0, 2, 0, false)},
			program: sendProgram("EAST"), x: 1, y: 0,
			want: "tile (1,0): CONSTANT (id 7) sends to East",
		},
	})
}

func TestProgramOnRemovedSkipLinkPanics(t *testing.T) {
	runRejectedProgramCases(t, map[string]rejectedProgramCase{
		"last entry removes": {
			links:   []LinkOverride{linkOverride(0, 0, 2, 0, true), linkOverride(0, 0, 2, 0, false)},
			program: sendProgram("X2Y0"), x: 0, y: 0,
			want: "tile (0,0): CONSTANT (id 7) sends to X2Y0",
		},
		"never added": {
			links:   []LinkOverride{linkOverride(0, 0, 3, 0, false)},
			program: recvProgram("X3Y0"), x: 0, y: 0,
			want: "tile (0,0): RETURN_VALUE (id 7) receives from X3Y0",
		},
		"one direction": {
			links:   []LinkOverride{linkOverride(0, 0, 2, 0, true), linkOverride(2, 0, 0, 0, false)},
			program: sendProgram("X-2Y0"), x: 2, y: 0,
			want: "tile (2,0): CONSTANT (id 7) sends to X-2Y0",
		},
	})
}

func TestProgramAvoidingRemovedLinkIsAccepted(t *testing.T) {
	removeEast := []LinkOverride{linkOverride(1, 0, 2, 0, false)}
	cases := map[string]struct {
		program core.Program
		x, y    int
	}{
		"opposite send":        {sendProgram("WEST"), 2, 0},
		"opposite receive":     {recvProgram("EAST"), 1, 0},
		"other side":           {sendProgram("NORTH"), 1, 0},
		"same side other tile": {sendProgram("EAST"), 0, 0},
		"unwired grid edge":    {recvProgram("SOUTH"), 1, 0},
		"register":             {sendProgram("$0"), 1, 0},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := mapProgramPanic(removeEast, tc.program, tc.x, tc.y); got != "" {
				t.Fatalf("unexpected panic: %s", got)
			}
		})
	}
}

// Each case sends 42 from one tile to another over a link that must still work.
func TestRemainingLinkCarriesData(t *testing.T) {
	cases := map[string]struct {
		links            []LinkOverride
		srcX, dstX       int
		sendTo, recvFrom string
	}{
		"forward, backward removed": {
			links: []LinkOverride{linkOverride(2, 0, 1, 0, false)},
			srcX:  1, sendTo: "EAST", dstX: 2, recvFrom: "WEST",
		},
		"backward, forward removed": {
			links: []LinkOverride{linkOverride(1, 0, 2, 0, false)},
			srcX:  2, sendTo: "WEST", dstX: 1, recvFrom: "EAST",
		},
		"last entry restores": {
			links: []LinkOverride{linkOverride(1, 0, 2, 0, false), linkOverride(1, 0, 2, 0, true)},
			srcX:  1, sendTo: "EAST", dstX: 2, recvFrom: "WEST",
		},
		"skip link, last entry restores": {
			links: []LinkOverride{linkOverride(0, 0, 2, 0, false), linkOverride(0, 0, 2, 0, true)},
			srcX:  0, sendTo: "X2Y0", dstX: 2, recvFrom: "X-2Y0",
		},
		"skip link, one entry adds both directions": {
			links: []LinkOverride{linkOverride(0, 0, 2, 0, true)},
			srcX:  2, sendTo: "X-2Y0", dstX: 0, recvFrom: "X2Y0",
		},
		"skip link, removed direction listed first": {
			links: []LinkOverride{linkOverride(2, 0, 0, 0, false), linkOverride(0, 0, 2, 0, true)},
			srcX:  0, sendTo: "X2Y0", dstX: 2, recvFrom: "X-2Y0",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			engine := sim.NewSerialEngine()
			dev := buildSkipLinkDevice(engine, 4, 1, tc.links)
			runDevice(engine, dev, map[string]core.Program{
				fmt.Sprintf("(%d,0)", tc.srcX): sendProgram(tc.sendTo),
				fmt.Sprintf("(%d,0)", tc.dstX): recvProgram(tc.recvFrom),
			})

			if got := dev.GetTile(tc.dstX, 0).GetRetVal(); got != 42 {
				t.Fatalf("tile (%d,0) returned %d, want 42", tc.dstX, got)
			}
		})
	}
}

// Mapping the program before the tiles are connected bypasses the check in
// MapProgram, so this shows that the removed link itself is gone.
func TestRemovedLinkIsNotWired(t *testing.T) {
	eastward, westward := linkOverride(0, 0, 1, 0, false), linkOverride(1, 0, 0, 0, false)
	cases := map[string]struct {
		links  []LinkOverride
		srcX   int
		sendTo string
	}{
		"eastward":        {[]LinkOverride{eastward}, 0, "EAST"},
		"westward":        {[]LinkOverride{westward}, 1, "WEST"},
		"both directions": {[]LinkOverride{eastward, westward}, 0, "EAST"},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			engine := sim.NewSerialEngine()
			builder := DeviceBuilder{}.
				WithEngine(engine).
				WithFreq(1 * sim.GHz).
				WithWidth(2).
				WithHeight(1).
				WithLinkOverrides(tc.links)
			dev := &device{Name: "Device", Width: 2, Height: 1, Tiles: make([][]*tile, 1)}
			builder.createTiles(dev, "Device")
			dev.GetTile(tc.srcX, 0).MapProgram(sendProgram(tc.sendTo), tc.srcX, 0)
			skipLinks, removedLinks := builder.resolveLinks()
			builder.connectTiles(dev, skipLinks, removedLinks)

			defer func() {
				if r := recover(); !strings.Contains(fmt.Sprint(r), "dst is not given") {
					t.Fatalf("sending on a removed link: got panic %v, want a missing destination", r)
				}
			}()
			runDevice(engine, dev, nil)
		})
	}
}
