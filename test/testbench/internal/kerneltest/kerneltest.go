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
	// ExitDelay sets simulator.exit_delay; nil keeps the arch spec's value.
	ExitDelay *int
	// Env holds extra environment variables for the testbench, such as a seed.
	Env map[string]string
	// WantLastStoreCycle is the expected lastStoreCycle of the report, checked
	// under every policy. Zero skips the check.
	WantLastStoreCycle int64
	// Kernel runs the testbench and returns the number of wrong outputs.
	Kernel func(rt *runtimecfg.Runtime) int
	// WantCycles maps each execution policy to run to the golden totalCycles of
	// the generated report. Update a value only when a timing change is intended,
	// and explain the change in the commit message.
	WantCycles map[string]int64
}

// Execution policies for Case.WantCycles. Most kernels cannot run under
// StrictTimed: it panics when an operation misses its scheduled step.
const (
	InOrder     = core.ExecutionPolicyInOrderDataflow
	Elastic     = core.ExecutionPolicyElasticScheduled
	StrictTimed = core.ExecutionPolicyStrictTimed
)

// Run executes the kernel under each policy and checks its output and cycle
// count.
func Run(t *testing.T, c Case) {
	t.Helper()

	for policy, wantCycles := range c.WantCycles {
		t.Run(policy, func(t *testing.T) {
			runPolicy(t, c, policy, wantCycles)
		})
	}
}

func runPolicy(t *testing.T, c Case, policy string, wantCycles int64) {
	t.Helper()

	IsolateEnv(t)
	t.Setenv("ZEONICA_PROGRAM_YAML", absPath(t, c.Program))
	for name, value := range c.Env {
		t.Setenv(name, value)
	}

	rt := loadRuntime(t, c, policy)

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
	CheckCycles(t, c.Name, result.TotalCycles, wantCycles)
	if c.WantLastStoreCycle != 0 {
		checkLastStore(t, c, result.LastStoreCycle)
	}
}

func checkLastStore(t *testing.T, c Case, got *int64) {
	t.Helper()

	if got == nil {
		t.Errorf("%s: no valid store, want the last one at cycle %d", c.Name, c.WantLastStoreCycle)
		return
	}
	if *got != c.WantLastStoreCycle {
		t.Errorf("%s: lastStoreCycle = %d, want %d", c.Name, *got, c.WantLastStoreCycle)
	}
}

func loadRuntime(t *testing.T, c Case, policy string) *runtimecfg.Runtime {
	t.Helper()

	specPath := absPath(t, c.ArchSpec)
	spec, err := runtimecfg.Load(specPath)
	if err != nil {
		t.Fatalf("load arch spec: %v", err)
	}
	spec.Simulator.ExecutionPolicy = policy
	cfg, err := runtimecfg.ResolveWithSpecPath(spec, specPath, c.Name)
	if err != nil {
		t.Fatalf("resolve runtime config: %v", err)
	}
	cfg.LogPath = filepath.Join(t.TempDir(), c.Name+".json.log")
	if c.ExitDelay != nil {
		cfg.ExitDelay = c.ExitDelay
	}

	rt, err := runtimecfg.BuildRuntime(cfg, nil)
	if err != nil {
		t.Fatalf("build runtime: %v", err)
	}
	return rt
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
