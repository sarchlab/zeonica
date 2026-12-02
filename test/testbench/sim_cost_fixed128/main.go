package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/sarchlab/zeonica/cgra"
	"github.com/sarchlab/zeonica/core"
	"github.com/sarchlab/zeonica/runtimecfg"
)

const (
	fabricSize       = 128
	defaultActive    = 128
	defaultSeed      = int64(12345)
	defaultValueSpan = 10
)

func getenvInt(name string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return parsed
}

func getenvInt64(name string, fallback int64) int64 {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}
	parsed, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return fallback
	}
	return parsed
}

func resolveProgramPath() (string, error) {
	fromEnv := strings.TrimSpace(os.Getenv("ZEONICA_PROGRAM_YAML"))
	if fromEnv != "" {
		if _, err := os.Stat(fromEnv); err == nil {
			return fromEnv, nil
		}
		return "", fmt.Errorf("ZEONICA_PROGRAM_YAML points to a missing file: %s", fromEnv)
	}

	candidates := []string{
		"generated/current.yaml",
		"gemm.yaml",
	}
	if _, thisFile, _, ok := runtime.Caller(0); ok {
		base := filepath.Dir(thisFile)
		candidates = append(candidates,
			filepath.Clean(filepath.Join(base, "generated", "current.yaml")),
			filepath.Clean(filepath.Join(base, "gemm.yaml")),
		)
	}
	return firstExistingPath("program yaml", candidates)
}

func resolveArchSpecPath() (string, error) {
	fromEnv := strings.TrimSpace(os.Getenv("ZEONICA_ARCH_SPEC"))
	if fromEnv != "" {
		if _, err := os.Stat(fromEnv); err == nil {
			return fromEnv, nil
		}
		return "", fmt.Errorf("ZEONICA_ARCH_SPEC points to a missing file: %s", fromEnv)
	}
	candidates := []string{"arch_spec.yaml"}
	if _, thisFile, _, ok := runtime.Caller(0); ok {
		candidates = append(candidates, filepath.Clean(filepath.Join(filepath.Dir(thisFile), "arch_spec.yaml")))
	}
	return firstExistingPath("arch spec", candidates)
}

func firstExistingPath(label string, candidates []string) (string, error) {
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
	return "", fmt.Errorf("cannot locate %s, tried: %s", label, strings.Join(normalized, ", "))
}

func deterministicValue(seed int64, i, j int) uint32 {
	v := (int(seed)%defaultValueSpan + i*17 + j*31 + 97) % defaultValueSpan
	return uint32(v)
}

func computeGemm(A, B [][]uint32, rows, cols, kdim int) [][]uint32 {
	C := make([][]uint32, rows)
	for i := 0; i < rows; i++ {
		C[i] = make([]uint32, cols)
		for j := 0; j < cols; j++ {
			var sum uint32
			for k := 0; k < kdim; k++ {
				sum += A[i][k] * B[k][j]
			}
			C[i][j] = sum
		}
	}
	return C
}

//nolint:gocyclo
func runCase(rt *runtimecfg.Runtime, activeSize, kDim int, seed int64) int {
	if activeSize > rt.Config.Rows || activeSize > rt.Config.Columns {
		panic(fmt.Sprintf(
			"active size %d exceeds fabric %dx%d",
			activeSize, rt.Config.Rows, rt.Config.Columns,
		))
	}

	driver := rt.Driver
	programPath, err := resolveProgramPath()
	if err != nil {
		panic(err)
	}
	program := core.LoadProgramFileFromYAML(programPath)
	if len(program) == 0 {
		panic(fmt.Sprintf("failed to load program from %s", programPath))
	}

	for x := 0; x < rt.Config.Columns; x++ {
		for y := 0; y < rt.Config.Rows; y++ {
			coord := fmt.Sprintf("(%d,%d)", x, y)
			if prog, exists := program[coord]; exists {
				driver.MapProgram(prog, [2]int{x, y})
			}
		}
	}

	A := make([][]uint32, activeSize)
	for i := 0; i < activeSize; i++ {
		A[i] = make([]uint32, kDim)
		for k := 0; k < kDim; k++ {
			A[i][k] = deterministicValue(seed, i, k)
		}
	}

	B := make([][]uint32, kDim)
	for k := 0; k < kDim; k++ {
		B[k] = make([]uint32, activeSize)
		for j := 0; j < activeSize; j++ {
			B[k][j] = deterministicValue(seed+1, k, j)
		}
	}

	expected := computeGemm(A, B, activeSize, activeSize, kDim)

	aData := make([]uint32, 0, kDim*activeSize)
	for k := 0; k < kDim; k++ {
		for row := 0; row < activeSize; row++ {
			aData = append(aData, A[row][k])
		}
	}
	bData := make([]uint32, 0, kDim*activeSize)
	for k := 0; k < kDim; k++ {
		for col := 0; col < activeSize; col++ {
			bData = append(bData, B[k][col])
		}
	}

	driver.FeedIn(aData, cgra.West, [2]int{0, activeSize}, activeSize, "R")
	driver.FeedIn(bData, cgra.South, [2]int{0, activeSize}, activeSize, "R")

	start := time.Now()
	driver.Run()
	elapsed := time.Since(start)
	fmt.Printf(
		"run finished: active=%dx%d k=%d seed=%d run_elapsed_sec=%.9f\n",
		activeSize, activeSize, kDim, seed, elapsed.Seconds(),
	)

	mismatch := 0
	for y := 0; y < activeSize; y++ {
		for x := 0; x < activeSize; x++ {
			got := driver.ReadMemory(x, y, 0)
			want := expected[y][x]
			if got != want {
				mismatch++
			}
		}
	}
	return mismatch
}

//nolint:gocyclo
func main() {
	activeSize := getenvInt("ZEONICA_ACTIVE_SIZE", defaultActive)
	kDim := getenvInt("ZEONICA_K_DIM", activeSize)
	seed := getenvInt64("ZEONICA_RAND_SEED", defaultSeed)
	caseName := strings.TrimSpace(os.Getenv("ZEONICA_CASE_NAME"))
	if caseName == "" {
		caseName = fmt.Sprintf("sim_cost_fixed128_a%d", activeSize)
	}

	if activeSize <= 0 {
		panic(fmt.Sprintf("ZEONICA_ACTIVE_SIZE must be > 0, got %d", activeSize))
	}
	if kDim <= 0 {
		panic(fmt.Sprintf("ZEONICA_K_DIM must be > 0, got %d", kDim))
	}

	archSpecPath, err := resolveArchSpecPath()
	if err != nil {
		panic(err)
	}
	rt, err := runtimecfg.LoadRuntime(archSpecPath, caseName)
	if err != nil {
		panic(err)
	}
	if activeSize > rt.Config.Rows || activeSize > rt.Config.Columns {
		panic(fmt.Sprintf(
			"ZEONICA_ACTIVE_SIZE=%d exceeds runtime fabric %dx%d",
			activeSize, rt.Config.Rows, rt.Config.Columns,
		))
	}

	traceLog, err := rt.InitTraceLogger(core.LevelTrace)
	if err != nil {
		panic(err)
	}
	mismatch := runCase(rt, activeSize, kDim, seed)
	if err := runtimecfg.CloseTraceLog(traceLog); err != nil {
		panic(err)
	}

	passed := mismatch == 0
	reportPath, err := rt.GenerateSaveAndPrintReport(5, &passed, &mismatch)
	if err != nil {
		panic(err)
	}
	fmt.Printf("report saved: %s\n", reportPath)
	if mismatch != 0 {
		os.Exit(1)
	}
}
