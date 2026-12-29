// simulates the fir kernel on an architecture whose two halves
// are joined only by skip links.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/sarchlab/akita/v4/sim"
	"github.com/sarchlab/zeonica/core"
	"github.com/sarchlab/zeonica/runtimecfg"
)

// FirSkipLinks runs the FIR testbench on the skip link architecture.
//
//nolint:gocyclo,funlen
func FirSkipLinks(rt *runtimecfg.Runtime) int {
	width := rt.Config.Columns
	height := rt.Config.Rows
	driver := rt.Driver
	device := rt.Device
	engine := rt.Engine

	programPath := os.Getenv("ZEONICA_PROGRAM_YAML")
	if programPath == "" {
		programPath = "tmp-generated-instructions.yaml"
	}
	program := core.LoadProgramFileFromYAML(programPath)

	fmt.Println("program:", program)

	if len(program) == 0 {
		panic("Failed to load program")
	}

	// The program must use the skip links in both directions, so that a
	// regenerated program cannot quietly turn this into a mesh test.
	for _, name := range []string{"X2Y0", "X-2Y0"} {
		count := countOperands(program, name)
		if count == 0 {
			panic(fmt.Sprintf("program has no %s operand", name))
		}
		fmt.Printf("%s operands: %d\n", name, count)
	}

	patchGEPArgs(program)

	for x := 0; x < width; x++ {
		for y := 0; y < height; y++ {
			coord := fmt.Sprintf("(%d,%d)", x, y)
			if prog, exists := program[coord]; exists {
				driver.MapProgram(prog, [2]int{x, y})
			}
		}
	}

	// fire all the cores in the beginning
	for x := 0; x < width; x++ {
		for y := 0; y < height; y++ {
			tile := device.GetTile(x, y)
			// convert to tileCore
			tickingComponent := tile.GetTickingComponent()
			engine.Schedule(sim.MakeTickEvent(tickingComponent, 0))
		}
	}

	const NTAPS = 32
	input := make([]int32, NTAPS)
	coeff := []int32{
		0, 1, 3, -2, 0, 0, -3, 1,
		0, 1, 3, -2, 0, 0, -3, 1,
		0, 1, 3, -2, 0, 0, -3, 1,
		0, 1, 3, -2, 0, 0, -3, 1,
	}

	for i := 0; i < NTAPS; i++ {
		input[i] = int32(i + 1)
	}

	var expected int32
	for i := 0; i < NTAPS; i++ {
		expected += input[i] * coeff[i]
	}

	// From tmp-generated-instructions.yaml:
	// LOAD (arg0/input) on tile (0,3); LOAD (arg2/coeff) on tile (0,2).
	inputTile := [2]int{0, 3}
	coeffTile := [2]int{0, 2}

	for addr, val := range input {
		driver.PreloadMemory(inputTile[0], inputTile[1], uint32(val), uint32(addr))
	}
	for addr, val := range coeff {
		driver.PreloadMemory(coeffTile[0], coeffTile[1], uint32(val), uint32(addr))
	}

	driver.Run()

	fmt.Println("========================")

	// RETURN_VALUE is on tile (1,2) in tmp-generated-instructions.yaml.
	retBits := device.GetTile(1, 2).GetRetVal()
	retVal := int32(retBits)
	fmt.Printf("retVal(bits=0x%08x) -> %d\n", retBits, retVal)

	mismatchCount := 0
	if retVal == expected {
		fmt.Println("FirSkipLinks tests passed!")
	} else {
		fmt.Printf("FirSkipLinks tests failed! expected=%d\n", expected)
		mismatchCount = 1
	}
	return mismatchCount
}

func countOperands(program map[string]core.Program, name string) int {
	count := 0
	for _, prog := range program {
		for _, block := range prog.EntryBlocks {
			for _, group := range block.InstructionGroups {
				for _, op := range group.Operations {
					for _, list := range []core.OperandList{op.SrcOperands, op.DstOperands} {
						for _, operand := range list.Operands {
							if operand.Impl == name {
								count++
							}
						}
					}
				}
			}
		}
	}
	return count
}

func patchGEPArgs(program map[string]core.Program) {
	for _, prog := range program {
		for _, block := range prog.EntryBlocks {
			for _, group := range block.InstructionGroups {
				for _, op := range group.Operations {
					if op.OpCode != "GEP" {
						continue
					}
					for k, operand := range op.SrcOperands.Operands {
						if operand.Impl == "arg0" || operand.Impl == "arg2" {
							op.SrcOperands.Operands[k].Impl = "#0"
						}
					}
				}
			}
		}
	}
}

func resolveArchSpecPath() (string, error) {
	fromEnv := strings.TrimSpace(os.Getenv("ZEONICA_ARCH_SPEC"))
	if fromEnv != "" {
		if _, err := os.Stat(fromEnv); err == nil {
			return fromEnv, nil
		}
		return "", fmt.Errorf("ZEONICA_ARCH_SPEC points to a missing file: %s", fromEnv)
	}

	candidates := []string{
		"test/testbench/fir_skip_links/arch_spec.yaml",
		"arch_spec.yaml",
	}

	if _, thisFile, _, ok := runtime.Caller(0); ok {
		candidates = append(candidates,
			filepath.Clean(filepath.Join(filepath.Dir(thisFile), "arch_spec.yaml")),
		)
	}

	seen := make(map[string]struct{}, len(candidates))
	normalized := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		clean := filepath.Clean(candidate)
		if _, exists := seen[clean]; exists {
			continue
		}
		seen[clean] = struct{}{}
		normalized = append(normalized, clean)
		if _, err := os.Stat(clean); err == nil {
			return clean, nil
		}
	}

	return "", fmt.Errorf("cannot locate arch spec, tried: %s", strings.Join(normalized, ", "))
}

func main() {
	const testName = "fir_skip_links"

	archSpecPath, err := resolveArchSpecPath()
	if err != nil {
		panic(err)
	}

	rt, err := runtimecfg.LoadRuntime(archSpecPath, testName)
	if err != nil {
		panic(err)
	}

	traceLog, err := rt.InitTraceLogger(core.LevelTrace)
	if err != nil {
		panic(err)
	}

	mismatchCount := FirSkipLinks(rt)

	if err := runtimecfg.CloseTraceLog(traceLog); err != nil {
		panic(err)
	}

	passed := mismatchCount == 0
	reportPath, err := rt.GenerateSaveAndPrintReport(5, &passed, &mismatchCount)
	if err != nil {
		panic(err)
	}
	fmt.Printf("report saved: %s\n", reportPath)
}
