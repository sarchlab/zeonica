// Package config provides a default configuration for the CGRA device.
package config

import (
	"fmt"

	"github.com/sarchlab/akita/v4/mem/idealmemcontroller"
	"github.com/sarchlab/akita/v4/mem/mem"
	"github.com/sarchlab/akita/v4/monitoring"
	"github.com/sarchlab/akita/v4/sim"
	"github.com/sarchlab/akita/v4/sim/directconnection"
	"github.com/sarchlab/zeonica/cgra"
	"github.com/sarchlab/zeonica/core"
)

// DeviceBuilder can build CGRA devices.
type DeviceBuilder struct {
	engine  sim.Engine
	freq    sim.Freq
	monitor *monitoring.Monitor
	//portFactory   portFactory
	width, height          int
	memoryMode             string         // simple or shared or local
	memoryShare            map[[2]int]int //map[[x, y]]GroupID
	sharedMemoryBase       map[[2]int]uint32
	sharedMemoryModel      string
	sharedMemoryBanks      int
	sharedMemoryLatency    int
	sharedMemoryInterleave uint64
	executionPolicy        string
	strictMaxSlip          int64
	strictFailOnViolation  bool
	corePortIncomingCap    int
	corePortOutgoingCap    int
	enableFIFOModel        bool
	enableQueueWatches     bool
	queueWatches           []core.QueueWatchSpec
	numRegisters           int
	localMemoryWords       int
	enableVectorPE         bool
	vectorLanes            int
	linkOverrides          []LinkOverride
}

// LinkOverride adds or removes the link from tile (SrcX, SrcY) to tile (DstX, DstY).
//
// Neighbors are linked in both directions by default, and removing a link only
// removes the given direction. A link between non-adjacent tiles is added in both
// directions, unless another entry removes the opposite one.
type LinkOverride struct {
	SrcX, SrcY int
	DstX, DstY int
	Existence  bool
}

func (l LinkOverride) link() directedLink {
	return directedLink{srcX: l.SrcX, srcY: l.SrcY, dstX: l.DstX, dstY: l.DstY}
}

// directedLink is one direction of the link between two tiles.
type directedLink struct {
	srcX, srcY int
	dstX, dstY int
}

func (l directedLink) reverse() directedLink {
	return directedLink{srcX: l.dstX, srcY: l.dstY, dstX: l.srcX, dstY: l.srcY}
}

// type portFactory interface {
// 	make(c sim.Component, name string) sim.Port
// }

// WithEngine sets the engine that drives the device simulation.
func (d DeviceBuilder) WithEngine(engine sim.Engine) DeviceBuilder {
	d.engine = engine
	return d
}

// WithFreq sets the frequency of the device.
func (d DeviceBuilder) WithFreq(freq sim.Freq) DeviceBuilder {
	d.freq = freq
	return d
}

// WithMonitor sets the monitor that monitors the device.
func (d DeviceBuilder) WithMonitor(monitor *monitoring.Monitor) DeviceBuilder {
	d.monitor = monitor
	return d
}

// WithWidth sets the width of CGRA mesh.
func (d DeviceBuilder) WithWidth(width int) DeviceBuilder {
	d.width = width
	return d
}

// WithHeight sets the height of CGRA mesh.
func (d DeviceBuilder) WithHeight(height int) DeviceBuilder {
	d.height = height
	return d
}

// WithMemoryMode sets the memory mode (simple or shared).
func (d DeviceBuilder) WithMemoryMode(mode string) DeviceBuilder {
	if mode != "simple" && mode != "shared" && mode != "local" {
		panic("Invalid memory mode: " + mode)
	}
	d.memoryMode = mode
	return d
}

// WithMemoryShare sets the memory sharing configuration.
func (d DeviceBuilder) WithMemoryShare(share map[[2]int]int) DeviceBuilder {
	d.memoryShare = share
	return d
}

// WithSharedMemoryBase sets per-tile logical-to-shared address offsets.
func (d DeviceBuilder) WithSharedMemoryBase(bases map[[2]int]uint32) DeviceBuilder {
	d.sharedMemoryBase = bases
	return d
}

func (d DeviceBuilder) WithSharedMemoryModel(model string) DeviceBuilder {
	d.sharedMemoryModel = model
	return d
}

func (d DeviceBuilder) WithSharedMemoryBankConfig(banks, baseLatency int, interleaveBytes uint64) DeviceBuilder {
	d.sharedMemoryBanks = banks
	d.sharedMemoryLatency = baseLatency
	d.sharedMemoryInterleave = interleaveBytes
	return d
}

// WithExecutionPolicy sets core execution policy.
func (d DeviceBuilder) WithExecutionPolicy(policy string) DeviceBuilder {
	d.executionPolicy = policy
	return d
}

// WithStrictTimingConfig sets strict timing replay controls.
func (d DeviceBuilder) WithStrictTimingConfig(maxSlip int64, failOnViolation bool) DeviceBuilder {
	d.strictMaxSlip = maxSlip
	d.strictFailOnViolation = failOnViolation
	return d
}

// WithCorePortBufferDepth sets core port incoming/outgoing capacities.
func (d DeviceBuilder) WithCorePortBufferDepth(incoming, outgoing int) DeviceBuilder {
	d.corePortIncomingCap = incoming
	d.corePortOutgoingCap = outgoing
	return d
}

// WithEnableFIFOModel toggles FIFO-based core execution model.
func (d DeviceBuilder) WithEnableFIFOModel(enabled bool) DeviceBuilder {
	d.enableFIFOModel = enabled
	return d
}

// WithEnableQueueWatches toggles optional queue-occupancy instrumentation.
func (d DeviceBuilder) WithEnableQueueWatches(enabled bool) DeviceBuilder {
	d.enableQueueWatches = enabled
	return d
}

// WithQueueWatches sets optional queue watch definitions for all cores.
func (d DeviceBuilder) WithQueueWatches(queueWatches []core.QueueWatchSpec) DeviceBuilder {
	if len(queueWatches) == 0 {
		d.queueWatches = nil
		return d
	}
	d.queueWatches = append([]core.QueueWatchSpec(nil), queueWatches...)
	return d
}

// WithRegisterCount sets register-file size per core.
func (d DeviceBuilder) WithRegisterCount(num int) DeviceBuilder {
	d.numRegisters = num
	return d
}

// WithLocalMemoryWords sets local memory size (in words) per core.
func (d DeviceBuilder) WithLocalMemoryWords(words int) DeviceBuilder {
	d.localMemoryWords = words
	return d
}

// WithVectorConfig configures optional vector PE execution.
func (d DeviceBuilder) WithVectorConfig(enabled bool, lanes int) DeviceBuilder {
	d.enableVectorPE = enabled
	d.vectorLanes = lanes
	return d
}

// WithLinkOverrides sets the links from the arch spec's link_overrides.
func (d DeviceBuilder) WithLinkOverrides(links []LinkOverride) DeviceBuilder {
	d.linkOverrides = links
	return d
}

// Build creates a CGRA device.
func (d DeviceBuilder) Build(name string) cgra.Device {
	dev := &device{
		Name:   name,
		Width:  d.width,
		Height: d.height,
		Tiles:  make([][]*tile, d.height),
	}

	// Skip link sides must be registered before the tiles are created.
	skipLinks, removedLinks := d.resolveLinks()
	for _, link := range skipLinks {
		cgra.RegisterSkipLinkSide(link.dstX-link.srcX, link.dstY-link.srcY)
		cgra.RegisterSkipLinkSide(link.srcX-link.dstX, link.srcY-link.dstY)
	}

	d.createTiles(dev, name)
	d.connectTiles(dev, skipLinks, removedLinks)
	d.createSharedMemory(dev)

	return dev
}

// resolveLinks applies the link overrides on top of the mesh.
// If a link has several entries, the last one wins.
//
// skipLinks holds one link per pair of non-adjacent tiles.
// removed is true for the links that do not exist.
func (d DeviceBuilder) resolveLinks() (skipLinks []directedLink, removed map[directedLink]bool) {
	removed = make(map[directedLink]bool, len(d.linkOverrides))
	for _, override := range d.linkOverrides {
		d.mustBeValidLink(override)
		removed[override.link()] = !override.Existence
	}

	seen := make(map[directedLink]bool)
	for _, override := range d.linkOverrides {
		link := override.link()

		// The mesh already connects neighbors.
		if cgra.IsAdjacent(link.dstX-link.srcX, link.dstY-link.srcY) {
			continue
		}

		// Both directions share one connection.
		if seen[link] || seen[link.reverse()] {
			continue
		}
		seen[link] = true
		skipLinks = append(skipLinks, link)

		// The mesh has no skip links, so a single entry decides both directions.
		if _, found := removed[link.reverse()]; !found {
			removed[link.reverse()] = removed[link]
		}
	}

	return skipLinks, removed
}

func (d DeviceBuilder) mustBeValidLink(link LinkOverride) {
	inGrid := func(x, y int) bool {
		return x >= 0 && x < d.width && y >= 0 && y < d.height
	}

	if !inGrid(link.SrcX, link.SrcY) || !inGrid(link.DstX, link.DstY) {
		panic(fmt.Sprintf(
			"link (%d,%d)->(%d,%d) is outside the %dx%d grid",
			link.SrcX, link.SrcY, link.DstX, link.DstY, d.width, d.height,
		))
	}

	if link.SrcX == link.DstX && link.SrcY == link.DstY {
		panic(fmt.Sprintf(
			"link (%d,%d)->(%d,%d) connects a tile to itself",
			link.SrcX, link.SrcY, link.DstX, link.DstY,
		))
	}
}

//nolint:funlen,gocyclo
func (d DeviceBuilder) createSharedMemory(dev *device) {
	if d.memoryMode == "shared" {
		// Create shared memory controller

		controllers := make(map[int]sim.Component)
		connections := make(map[int]*directconnection.Comp)

		for x := 0; x < d.width; x++ {
			for y := 0; y < d.height; y++ {
				tile := dev.Tiles[y][x]
				groupID, ok := d.memoryShare[[2]int{x, y}]
				if !ok {
					continue
				}
				tile.SharedMemoryBase = d.sharedMemoryBase[[2]int{x, y}]
				if _, ok := controllers[groupID]; !ok {
					// has not been created yet, create it
					var controller sim.Component
					if d.sharedMemoryModel == "banked" {
						controller = newBankedSharedMemoryController(
							"SharedMemory",
							d.engine,
							d.freq,
							BankedSharedMemoryConfig{
								Banks:           d.sharedMemoryBanks,
								BaseLatency:     d.sharedMemoryLatency,
								InterleaveBytes: d.sharedMemoryInterleave,
								Capacity:        4 * mem.GB,
							},
						)
					} else {
						controller = idealmemcontroller.MakeBuilder().
							WithEngine(d.engine).
							WithNewStorage(4 * mem.GB).
							WithLatency(5).
							Build("SharedMemory")
					}
					controllers[groupID] = controller

					name := fmt.Sprintf("SharedMemory%d%d", x, y)

					conn := directconnection.MakeBuilder().
						WithEngine(d.engine).
						WithFreq(d.freq).
						Build(name)
					conn.PlugIn(controller.GetPortByName("Top"))
					conn.PlugIn(tile.Core.GetPortByName("Router"))
					connections[groupID] = conn
					tile.SetRemotePort(cgra.Router, controller.GetPortByName("Top").AsRemote())
					if accessor, ok := controller.(core.SharedSRAMAccessor); ok {
						tile.Core.SetSharedSRAMAccessor(accessor)
					}
					tile.SharedMemoryController = controller
					dev.SharedMemoryControllers = append(dev.SharedMemoryControllers, controller)

					fmt.Println("Connect Tile (", x, ",", y, ") to SharedMemory Controller (", groupID, ") (new-created)")
				} else {
					// plug in the controller to the tile
					fmt.Println("Connect Tile (", x, ",", y, ") to SharedMemory Controller (", groupID, ") (already-created)")
					connections[groupID].PlugIn(tile.Core.GetPortByName("Router"))
					tile.SetRemotePort(cgra.Router, controllers[groupID].GetPortByName("Top").AsRemote())
					if accessor, ok := controllers[groupID].(core.SharedSRAMAccessor); ok {
						tile.Core.SetSharedSRAMAccessor(accessor)
					}
					tile.SharedMemoryController = controllers[groupID]
					dev.SharedMemoryControllers = append(dev.SharedMemoryControllers, controllers[groupID])
				}
			}
		}
	} else if d.memoryMode == "local" {
		// create DRAM for each of the tiles
		for y := 0; y < d.height; y++ {
			for x := 0; x < d.width; x++ {
				tile := dev.Tiles[y][x]
				drams := idealmemcontroller.MakeBuilder().
					WithEngine(d.engine).
					WithNewStorage(4 * mem.GB).
					WithLatency(5).
					Build("DRAM")

				conn := directconnection.MakeBuilder().
					WithEngine(d.engine).
					WithFreq(d.freq).
					Build("DRAMConn")

				conn.PlugIn(drams.GetPortByName("Top"))
				conn.PlugIn(tile.Core.GetPortByName("Router")) // use router as the memory port

				// set the remote port of the tile to the DRAM port
				tile.SetRemotePort(cgra.Router, drams.GetPortByName("Top").AsRemote())

				tile.SharedMemoryController = drams
				dev.SharedMemoryControllers = append(dev.SharedMemoryControllers, drams)

				fmt.Println("Init DRAM for tile", tile.Core.Name(), "at", x, y)
			}
		}
	}
}

func (d DeviceBuilder) createTiles(
	dev *device,
	name string,
) {
	var exit = false
	var retVal = uint32(0)
	var exitReqTimestamp = float64(0)
	for y := 0; y < d.height; y++ {
		dev.Tiles[y] = make([]*tile, d.width)
		for x := 0; x < d.width; x++ {
			tile := &tile{}
			coreName := fmt.Sprintf("%s.Tile[%d][%d].Core", name, y, x)
			tile.Core = core.Builder{}.
				WithEngine(d.engine).
				WithFreq(d.freq).
				WithExitAddr(&exit).
				WithRetValAddr(&retVal).
				WithExitReqAddr(&exitReqTimestamp).
				WithExecutionPolicy(d.executionPolicy).
				WithStrictTimingConfig(d.strictMaxSlip, d.strictFailOnViolation).
				WithPortBufferDepth(d.corePortIncomingCap, d.corePortOutgoingCap).
				WithEnableFIFOModel(d.enableFIFOModel).
				WithEnableQueueWatches(d.enableQueueWatches).
				WithQueueWatches(d.queueWatches).
				WithRegisterCount(d.numRegisters).
				WithLocalMemoryWords(d.localMemoryWords).
				WithVectorConfig(d.enableVectorPE, d.vectorLanes).
				WithBlockingMemoryOps(d.memoryMode == "shared").
				WithSharedMemoryBase(d.sharedMemoryBase[[2]int{x, y}]).
				Build(coreName)

			if d.monitor != nil {
				d.monitor.RegisterComponent(tile.Core)
			}

			tile.Core.MapProgram(core.Program{}, x, y)

			dev.Tiles[y][x] = tile
		}
	}
}

func (d DeviceBuilder) connectTiles(dev *device, skipLinks []directedLink, removedLinks map[directedLink]bool) {
	for y := 0; y < d.height; y++ {
		for x := 0; x < d.width; x++ {
			currentTile := dev.Tiles[y][x]
			// connect to the East tile
			if x < d.width-1 {
				eastTile := dev.Tiles[y][x+1]
				d.connectTilePorts(currentTile, cgra.East, eastTile, cgra.West, removedLinks)
			}
			// connect to the North tile
			if y < d.height-1 {
				northTile := dev.Tiles[y+1][x]
				d.connectTilePorts(currentTile, cgra.North, northTile, cgra.South, removedLinks)
			}
			// connect to the North East tile
			if y < d.height-1 && x < d.width-1 {
				northEastTile := dev.Tiles[y+1][x+1]
				d.connectTilePorts(currentTile, cgra.NorthEast, northEastTile, cgra.SouthWest, removedLinks)
			}
			// connect to the North West tile
			if y < d.height-1 && x > 0 {
				northWestTile := dev.Tiles[y+1][x-1]
				d.connectTilePorts(currentTile, cgra.NorthWest, northWestTile, cgra.SouthEast, removedLinks)
			}
		}
	}

	for _, link := range skipLinks {
		dx, dy := link.dstX-link.srcX, link.dstY-link.srcY
		d.connectTilePorts(
			dev.Tiles[link.srcY][link.srcX], cgra.RegisterSkipLinkSide(dx, dy),
			dev.Tiles[link.dstY][link.dstX], cgra.RegisterSkipLinkSide(-dx, -dy),
			removedLinks,
		)
	}
}

// connectTilePorts connects two tiles in both directions, except for the
// directions in removedLinks.
func (d DeviceBuilder) connectTilePorts(srcTile *tile,
	srcSide cgra.Side,
	dstTile *tile,
	dstSide cgra.Side,
	removedLinks map[directedLink]bool) {
	link := directedLink{
		srcX: srcTile.GetTileX(), srcY: srcTile.GetTileY(),
		dstX: dstTile.GetTileX(), dstY: dstTile.GetTileY(),
	}
	forwardRemoved, backwardRemoved := removedLinks[link], removedLinks[link.reverse()]

	if forwardRemoved {
		srcTile.Core.DisableSend(srcSide)
		dstTile.Core.DisableRecv(dstSide)
	}
	if backwardRemoved {
		dstTile.Core.DisableSend(dstSide)
		srcTile.Core.DisableRecv(srcSide)
	}
	if forwardRemoved && backwardRemoved {
		return
	}

	srcPort := srcTile.GetPort(srcSide)
	dstPort := dstTile.GetPort(dstSide)

	connName := fmt.Sprintf("%s.%s.%s.%s",
		srcTile.Core.Name(), srcSide.PortName(),
		dstTile.Core.Name(), dstSide.PortName(),
	)
	conn := directconnection.MakeBuilder().
		WithEngine(d.engine).
		WithFreq(d.freq).
		Build(connName)

	conn.PlugIn(srcPort)
	conn.PlugIn(dstPort)

	if !forwardRemoved {
		srcTile.SetRemotePort(srcSide, dstPort.AsRemote())
	}
	if !backwardRemoved {
		dstTile.SetRemotePort(dstSide, srcPort.AsRemote())
	}
}
