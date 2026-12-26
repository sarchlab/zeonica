// Package kerneltest runs testbench kernels as regression tests that check both
// the kernel output and the simulated cycle count.
package kerneltest

import (
	"log/slog"
	"path/filepath"
	"testing"

	"github.com/sarchlab/zeonica/core"
	"github.com/sarchlab/zeonica/runtimecfg"
)

// DefaultArchSpec is the shared arch spec, relative to a testbench directory.
const DefaultArchSpec = "../../arch_spec/arch_spec.yaml"

// overrideEnv lists the environment variables that change what a testbench runs
// or how it is timed.
var overrideEnv = []string{
	"ZEONICA_ARCH_SPEC",
	"ZEONICA_BD_ROUNDS",
	"ZEONICA_GEP_ARG0",
	"ZEONICA_GEP_ARG1",
	"ZEONICA_MLP_ROUNDS",
	"ZEONICA_MLP_WEIGHT_MAX",
	"ZEONICA_MLP_WEIGHT_MIN",
	"ZEONICA_OPERATION_LATENCY_FILE",
	"ZEONICA_PROGRAM_DIR",
	"ZEONICA_PROGRAM_YAML",
	"ZEONICA_RAND_SEED",
	"ZEONICA_READY_HELD_RUN_MODE",
	"ZEONICA_STRICT_FAIL_ON_VIOLATION",
	"ZEONICA_STRICT_MAX_SLIP",
	"ZEONICA_TIMING_SIDECAR",
	"ZEONICA_TRACE_READY_HELD",
}

// Case describes one kernel run and its expected result.
type Case struct {
	// Name is the test name used for the runtime and its report.
	Name string
	// ArchSpec and Program are paths relative to the testbench directory.
	ArchSpec string
	Program  string
	// Env holds extra environment variables for the testbench, such as a seed.
	Env map[string]string
	// Kernel runs the testbench and returns the number of wrong outputs.
	Kernel func(rt *runtimecfg.Runtime) int
	// WantCycles is the golden totalCycles of the generated report. Update it
	// only when a timing change is intended, and explain the change in the
	// commit message.
	WantCycles int64
}

// Run executes the kernel and checks its output and cycle count.
func Run(t *testing.T, c Case) {
	t.Helper()

	IsolateEnv(t)
	t.Setenv("ZEONICA_PROGRAM_YAML", absPath(t, c.Program))
	for name, value := range c.Env {
		t.Setenv(name, value)
	}

	rt, err := runtimecfg.LoadRuntime(absPath(t, c.ArchSpec), c.Name)
	if err != nil {
		t.Fatalf("load runtime: %v", err)
	}
	rt.Config.LogPath = filepath.Join(t.TempDir(), c.Name+".json.log")

	traceLog, err := rt.InitTraceLogger(core.LevelTrace)
	if err != nil {
		t.Fatalf("init trace logger: %v", err)
	}
	mismatch := c.Kernel(rt)
	if err := runtimecfg.CloseTraceLog(traceLog); err != nil {
		t.Fatalf("close trace log: %v", err)
	}

	passed := mismatch == 0
	result, _, err := rt.GenerateAndSaveReport(0, &passed, &mismatch)
	if err != nil {
		t.Fatalf("generate report: %v", err)
	}

	if mismatch != 0 {
		t.Errorf("%s: %d wrong outputs", c.Name, mismatch)
	}
	CheckCycles(t, c.Name, result.TotalCycles, c.WantCycles)
}

// CheckCycles compares a cycle count with its golden value.
func CheckCycles(t *testing.T, name string, got, want int64) {
	t.Helper()

	if got != want {
		t.Errorf("%s: totalCycles = %d, want %d; update the golden value only if this timing change is intended",
			name, got, want)
	}
}

// IsolateEnv clears the testbench environment overrides and restores the global
// trace state when the test ends.
func IsolateEnv(t *testing.T) {
	t.Helper()

	for _, name := range overrideEnv {
		t.Setenv(name, "")
	}

	oldLogger := slog.Default()
	oldTraceEnabled := core.TraceEnabled()
	t.Cleanup(func() {
		slog.SetDefault(oldLogger)
		core.SetTraceEnabled(oldTraceEnabled)
		core.SetTraceObserver(nil)
	})
}

func absPath(t *testing.T, path string) string {
	t.Helper()

	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatalf("resolve %s: %v", path, err)
	}
	return abs
}
