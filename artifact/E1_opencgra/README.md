# E1: Routed-CGRA model vs. OpenCGRA RTL (Fig. 4)

This experiment reproduces Fig. 4: aligned steady-state cycles (4a) and
simulation time (4b) for nine kernels on a 4x4 routed CGRA, compared against
OpenCGRA RTL.

It produces **two variants from one set of Zeonica traces**. They differ only
in how the aligned window is cut from each trace:

| Variant | Window definition | Fig. 4a MAPE | Fig. 4b Zeonica time |
|---|---|---|---|
| `paper` | Per-kernel windows that reproduce the published figure | **7.39%** | values printed in the paper |
| `uniform` | One rule for every kernel: end of useful work | **8.54%** | measured on this machine |

The OpenCGRA RTL side is not rerun. Its values are provided as reference data
(see [Reference values](#reference-values)).

## Requirements

- Go 1.25 (tested with go1.25.3, linux/amd64)
- Python 3 with `matplotlib` and `numpy`
- This branch (`hpca27-ae/e1-opencgra` of https://github.com/sarchlab/zeonica),
  with the `test/Zeonica_Testbench` submodule initialized
  (`git submodule update --init`; tested at submodule commit `6ed5ac6`)

## Run

```bash
cd artifact/E1_opencgra
./run_all.sh
```

The Zeonica sources come from the repository that contains this directory
(`ZEONICA_DIR`, default `../..`).

This takes about one minute; `conv` is the longest kernel at about 6 s per run.

`./run_all.sh --skip-run` reuses the existing results and only recomputes the
windows and figures. The traces (`*.json.log`, about 80 MB, mostly conv) are
not committed. Without them, `--skip-run` uses the committed
`results/zeonica_run/events.csv`, which was extracted from those traces. Optional environment variables:

- `WARMUP` (default 1) and `REPS` (default 3): unmeasured and measured runs per kernel.
- `SOURCE` (default `head`): which Zeonica source to snapshot. `head` uses the
  checkout's git HEAD. `worktree` uses HEAD plus uncommitted edits to tracked
  files and is meant only for development.

Both MAPE values are checked automatically. Each `apply_windows.py` step
prints `PASS` or `FAIL`, and `run_all.sh` exits non-zero on any `FAIL`.

## What happens

1. **`scripts/run_zeonica.py`** prepares and runs the kernels.
   - It builds a clean source snapshot from the repository's git HEAD
     (without `artifact/`) and the submodule HEAD. Your working tree is never modified, and uncommitted edits are not
     used.
   - It builds each kernel binary listed in `config/kernels.json`.
   - It runs each kernel: warm-up runs, then measured runs.
   - It checks Zeonica's output against a CPU reference and fails if any kernel
     is incorrect.
   - It keeps each kernel's report and JSONL trace in `results/zeonica_run/kernels/<kernel>/`.
2. **`scripts/extract_events.py`** reads each trace and writes
   `results/zeonica_run/events.csv` with these candidate window ends:
   - `total_cycles`: the whole run.
   - `last_true_store_or_return`: the last predicate-true `STORE` or `RETURN*`,
     i.e. the end of useful work.
   - `last_true_any`: the last predicate-true operation of any kind.
3. **`scripts/apply_windows.py`** applies `config/windows_<variant>.json` and
   writes three files to `results/<variant>/`:
   - `aligned.csv`: per-kernel raw cycles, window rule, aligned cycles, source,
     reference value and APE.
   - `plot_input.csv`: the same columns as the paper's original `data.csv`.
   - `summary.json`: the MAPE and the PASS/FAIL check.
4. **`scripts/plot_rtl_comparison.py`** draws the figures into `figures/<variant>/`:
   - `rtl_cycle_comparison.{pdf,png}` is Fig. 4a.
   - `rtl_sim_time_comparison.{pdf,png}` is Fig. 4b.

   This script is the unmodified plotting script used for the paper (sha256 `efe15db3…`).

## The two window policies

Zeonica stops a kernel either when it returns or by quiescence detection:
after the last activity it waits a configurable number of idle cycles before
ending the run. The raw cycle count therefore includes a drain tail that is
not kernel execution. For relu, axpy, histogram, gemv and spmv this tail is
about 100 cycles. The aligned window removes it.

**`uniform`** (`config/windows_uniform.json`) ends every kernel's window one
cycle after its last predicate-true `STORE` or `RETURN*`. Some kernels keep
running after that point, for example spmv and gemm. The remaining activity is
only self-retriggering `CONSTANT`/`ICMP`/`NOT`/`AND` chains: no loads, no
stores, no arithmetic.

**`paper`** (`config/windows_paper.json`) reproduces the published values:

| Kernel | Window end | Aligned (paper) | End of useful work |
|---|---|---|---|
| fir, gemv, relu, histogram, spmv | end of useful work | same as uniform | same |
| bicg | whole run (`total_cycles`) | 857 | 849 |
| conv | whole run (`total_cycles`) | 21009 | 21008 |
| gemm | last predicate-true operation (`last_true_any`) | 1193 | 1094 |
| axpy | published value | 84 | 82 |

For axpy, no trace event reproduces the published value: its last STORE and
RETURN_VOID fire at cycle 81, which gives 82. The April 2026 trace from the
time of the paper's data gives the same 82, so the code did not change. The
published 84 equals the raw run (183) minus a fixed 99-cycle drain, the same
offset as relu (263 to 164). The published value 84 is used and marked
`source = legacy` in `results/paper/aligned.csv`, which lists the
trace-derived value next to it. With 82 the MAPE would be 7.63%.

The gemm difference matters most. After its last STORE (cycle 1092) and
RETURN_VOID (cycle 1093), gemm has about 100 cycles of constant/compare
activity. The published window keeps those cycles; the uniform window removes
them, exactly as spmv's tail is removed in both variants.

The fields plotted from `results/paper/plot_input.csv` are identical to the
paper's `data.csv`. The only differences are the raw-cycle columns, which are
not plotted: fir 165 vs 166 and gemm 1195 vs 1196, a one-cycle change between
code versions.

## Reference values

`reference/legacy_data.csv` is the paper's original data file
(sha256 `754fbdfa…be8`). `reference/opencgra_reference.csv` and
`reference/published_zeonica.csv` are column subsets of it.

- The OpenCGRA raw and aligned cycles and its simulation times come from
  OpenCGRA RTL runs. Some of those runs were done on another machine, and
  their logs were not retained.
- The OpenCGRA aligned windows exclude RTL configuration loading, the
  prologue, and the trailing drain after the kernel's last useful work, so
  both simulators drop the drain tail.
- `sad` is listed in the file but excluded from the figure because it
  deadlocks on the RTL.

## Timing boundary (Fig. 4b)

The measured Zeonica time is the external monotonic elapsed time around the
prebuilt kernel binary process, taken as the median of `REPS` runs after
`WARMUP` runs. Tracing is on, because the aligned windows are extracted from
the trace.

The `paper` variant plots the Zeonica times printed in the paper. The
`uniform` variant plots this machine's measurements. In both variants the
OpenCGRA times are the historical reference values.

## Zeonica changes relevant to this experiment

- **`49c03db` adds three-operand (2D) GEP support:** `base + index0*stride + index1`,
  which matches VectorCGRA `OPT_GEP_2D`.
  - The stride is set by `simulator.device.gep_stride`: 4 for gemm in
    `test/arch_spec/arch_spec.yaml`, and 70 for conv in
    `test/testbench/conv/arch_spec.yaml` (conv indexes `A[x/70][x%70]`).
  - A three-operand GEP with no stride configured panics.
  - The same commit fixes the gemm testbench's data layout to A@0, B@16, C@32.
  - Before this fix, gemm failed its correctness check. Its cycle count did not
    change.
- **`67c6090` adds the `REM` opcode,** which the conv program uses.
- **`0e901e0` commits the spmv and conv testbenches.**
  - conv's compiler-generated path now checks the kernel's return value against
    a CPU reference (140). Previously it reported success unconditionally.
  - With the correct GEP stride, conv's cycle count is unchanged (21009).
- `bicg` runs with `test/testbench/bicg/arch_spec_shared.yaml`. The default arch
  spec gives a different cycle count (742).

The shipped `results/` were produced from a clean snapshot of this branch
(`results/zeonica_run/provenance.json`). The branch adds only `artifact/` to
`0e901e0`, so the simulated sources are those of `0e901e0`.
