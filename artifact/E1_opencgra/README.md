# E1: Routed-CGRA model vs. OpenCGRA RTL

Paper: Sec. IV-B, **Fig. 4**.

- Fig. 4a: aligned steady-state cycles of nine kernels on a 4x4 routed CGRA,
  Zeonica vs. OpenCGRA RTL. **MAPE 7.39%.**
- Fig. 4b: simulation time, Zeonica vs. OpenCGRA RTL.

Zeonica is rerun. The OpenCGRA RTL is not rerun; its cycles and times are
reference data in `reference/`.

## Run

```bash
./run_all.sh              # about 1 minute
./run_all.sh --skip-run   # redraw from the shipped results
```

Requires Go 1.25 and Python 3 with `matplotlib` and `numpy`, and the
`test/Zeonica_Testbench` submodule. Expected output:

```
MAPE = 7.39%  (expected 7.39%)  PASS
```

`run_all.sh` exits non-zero if the MAPE check fails. `WARMUP` (default 1) and
`REPS` (default 3) set the runs per kernel.

## Output

| Path | Content |
|---|---|
| `figures/paper/` | Fig. 4a and 4b with the Zeonica times printed in the paper |
| `figures/measured/` | Fig. 4a, and Fig. 4b with this machine's Zeonica times |
| `results/paper/aligned.csv` | per-kernel raw and aligned cycles, reference cycles, APE |
| `results/zeonica_run/` | per-kernel reports, run times, `events.csv`, provenance |

## Files

- `scripts/run_zeonica.py` builds the kernels from a snapshot of the
  repository's git HEAD and runs them; every kernel checks its output against
  a CPU reference.
- `scripts/extract_events.py` reads each trace into `events.csv`.
- `scripts/apply_windows.py` applies the aligned windows in
  `config/windows_paper.json` and computes the MAPE:
  - fir, gemv, relu, histogram, spmv: up to the last predicate-true `STORE`
    or `RETURN`.
  - bicg, conv: the whole run.
  - gemm: up to the last predicate-true operation.
  - axpy: the published value.
- `scripts/plot_rtl_comparison.py` is the plotting script used for the paper.
- `reference/legacy_data.csv` is the paper's data file. `sad` is listed there
  but not plotted, because it deadlocks on the RTL.
