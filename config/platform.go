package config

import (
	"fmt"

	"github.com/sarchlab/akita/v4/mem/idealmemcontroller"
	"github.com/sarchlab/akita/v4/sim"
	"github.com/sarchlab/zeonica/cgra"
	"github.com/sarchlab/zeonica/core"
)

type tileCore interface {
	sim.Component
	MapProgram(program interface{}, x int, y int)
	SetRemotePort(side cgra.Side, port sim.RemotePort)
	SetSharedSRAMAccessor(accessor core.SharedSRAMAccessor)
	GetMemory(x int, y int, addr uint32) uint32
	WriteMemory(x int, y int, data uint32, baseAddr uint32)
	GetTileX() int
	GetTileY() int
	GetRetVal() uint32
	GetTickingComponent() sim.Component
	Exited() bool
	HasReturn() bool
	StallDescription() string
}

type tile struct {
	Core                   tileCore
	SharedMemoryController sim.Component
	SharedMemoryBase       uint32
}

func (t tile) GetTickingComponent() sim.Component {
	return t.Core.GetTickingComponent()
}

// GetPort returns the of the tile by the side.
func (t tile) GetPort(side cgra.Side) sim.Port {
	switch side {
	case cgra.North:
		return t.Core.GetPortByName("North")
	case cgra.West:
		return t.Core.GetPortByName("West")
	case cgra.South:
		return t.Core.GetPortByName("South")
	case cgra.East:
		return t.Core.GetPortByName("East")
	case cgra.NorthEast:
		return t.Core.GetPortByName("NorthEast")
	case cgra.SouthEast:
		return t.Core.GetPortByName("SouthEast")
	case cgra.SouthWest:
		return t.Core.GetPortByName("SouthWest")
	case cgra.NorthWest:
		return t.Core.GetPortByName("NorthWest")
	case cgra.Router:
		return t.Core.GetPortByName("Router")
	default:
		panic("invalid side")
	}
}

func (t tile) GetTileX() int {
	return t.Core.GetTileX()
}

func (t tile) GetTileY() int {
	return t.Core.GetTileY()
}
func (t tile) String() string {
	return fmt.Sprintf("Tile(%d, %d)", t.Core.GetTileX(), t.Core.GetTileY())
}

// getMemory returns the memory of the tile.
func (t tile) GetMemory(x int, y int, addr uint32) uint32 {
	return t.Core.GetMemory(x, y, addr)
}

// writeMemory writes the memory of the tile.
func (t tile) WriteMemory(x int, y int, data uint32, baseAddr uint32) {
	t.Core.WriteMemory(x, y, data, baseAddr)
}

func (t tile) WriteSharedMemory(x int, y int, data []byte, baseAddr uint32) { // x, y is useless here
	fmt.Println("WriteSharedMemory(", x, ",", y, ") ", baseAddr, " <- ", data)
	var err error
	byteAddr := (t.SharedMemoryBase + baseAddr) * 4
	switch controller := t.SharedMemoryController.(type) {
	case *idealmemcontroller.Comp:
		err = controller.Storage.Write(uint64(byteAddr), data)
	case interface {
		WriteStorage(addr uint32, data []byte) error
	}:
		err = controller.WriteStorage(byteAddr, data)
	default:
		panic("shared memory controller does not support preload")
	}
	if err != nil {
		panic(err)
	}
}

func (t tile) ReadSharedMemory(x int, y int, addr uint32) uint32 { // x, y is useless here
	var data []byte
	var err error
	byteAddr := (t.SharedMemoryBase + addr) * 4
	switch controller := t.SharedMemoryController.(type) {
	case *idealmemcontroller.Comp:
		data, err = controller.Storage.Read(uint64(byteAddr), 4)
	case interface {
		ReadStorage(addr uint32, size uint64) ([]byte, error)
	}:
		data, err = controller.ReadStorage(byteAddr, 4)
	default:
		panic("shared memory controller does not support readback")
	}
	if err != nil {
		panic(err)
	}
	return uint32(data[0])<<24 | uint32(data[1])<<16 | uint32(data[2])<<8 | uint32(data[3])
}

// SetRemotePort sets the port that the core can send data to.
func (t tile) SetRemotePort(side cgra.Side, port sim.RemotePort) {
	t.Core.SetRemotePort(side, port)
}

// MapProgram sets the program that the tile needs to run.
func (t tile) MapProgram(program interface{}, x int, y int) {
	t.Core.MapProgram(program, x, y)
}

func (t tile) GetRetVal() uint32 {
	return t.Core.GetRetVal()
}

// A Device is a CGRA device that includes a large number of tiles. Tiles can be
// retrieved using d.Tiles[y][x].
type device struct {
	Name                    string
	Width, Height           int
	Tiles                   [][]*tile
	SharedMemoryControllers []sim.Component
}

// GetSize returns the width and height of the device.
func (d *device) GetSize() (int, int) {
	return d.Width, d.Height
}

// GetTile returns the tile at the given coordinates.
func (d *device) GetTile(x, y int) cgra.Tile {
	return d.Tiles[y][x]
}

// Completion reports whether the mapped programs are expected to return, whether
// one of them has returned, and which PEs are blocked.
func (d *device) Completion() (expectsReturn, returned bool, blocked []string) {
	for _, row := range d.Tiles {
		for _, t := range row {
			expectsReturn = expectsReturn || t.Core.HasReturn()
			returned = returned || t.Core.Exited()
			if stall := t.Core.StallDescription(); stall != "" {
				blocked = append(blocked, stall)
			}
		}
	}
	return expectsReturn, returned, blocked
}

// GetSidePorts returns the ports on the given side of the device.
func (d *device) GetSidePorts(
	side cgra.Side,
	portRange [2]int,
) []sim.Port {
	ports := make([]sim.Port, 0)

	switch side {
	case cgra.North:
		for x := portRange[0]; x < portRange[1]; x++ {
			ports = append(ports, d.Tiles[d.Height-1][x].GetPort(side))
		}
	case cgra.West:
		for y := portRange[0]; y < portRange[1]; y++ {
			ports = append(ports, d.Tiles[y][0].GetPort(side))
		}
	case cgra.South:
		for x := portRange[0]; x < portRange[1]; x++ {
			ports = append(ports, d.Tiles[0][x].GetPort(side))
		}
	case cgra.East:
		for y := portRange[0]; y < portRange[1]; y++ {
			ports = append(ports, d.Tiles[y][d.Width-1].GetPort(side))
		}
	default:
		panic("invalid side")
	}

	return ports
}
