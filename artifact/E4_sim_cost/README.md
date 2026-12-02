# E4: Simulation cost of the routed-CGRA model

Paper: Sec. IV-E, **Fig. 7a–c**. Fig. 7d is part of E2.

Host time of `Driver.Run()` for an N x N output-stationary GEMM:

- Fig. 7a, 7c: GEMM from 4x4 to 128x128 on a 128x128 fabric; time grows with
  the mapped work.
- Fig. 7b: a 4x4 GEMM on fabrics from 4x4 to 128x128; time stays flat.

## Run

```bash
./run_all.sh              # about 20 minutes
./run_all.sh --skip-run   # redraw from the shipped results
```

Requires Go 1.25 and Python 3 with `matplotlib` and `numpy`; the 128x128 GEMM
uses about 1.3 GB of memory. Expected output:

```
[PASS] cases_present: 20 rows
[PASS] correctness: all cases match the CPU-reference GEMM
[PASS] cycles_events: total cycles and events identical to the paper's sweep in every case
[PASS] paper_annotations: ...
[PASS] fig7ac_grows: ...
[PASS] fig7b_flat: ...
E4 checks: PASS
```

`run_all.sh` exits non-zero if a check fails. Host times depend on the
machine, so the checks gate on the shape of each panel: the time grows at
least 100x from N=4 to N=128, and max/min over the 7b fabrics is at most 2.0.
`WARMUP` (default 1) and `REPS` (default 3) set the runs per point.

## Output

| Path | Content |
|---|---|
| `figures/paper/` | Fig. 7a–c from the sweep plotted in the paper |
| `figures/measured/` | Fig. 7a–c from this machine's sweep |
| `results/zeonica_run/summary.csv` | per-point cycles, events, host time |
| `results/checks.json` | every check |

## Files

- `scripts/gen_inputs.py` generates the GEMM programs and fabric specs and
  checks them against the SHA-256 of the paper's inputs (`config/sweep.json`).
- `scripts/run_sweep.py` builds the runner `test/testbench/sim_cost_fixed128`
  from a snapshot of the repository's git HEAD and runs each point as its own
  process, with tracing off. Every run checks its output against a CPU GEMM.
- `scripts/plot_fig7.py` is the plotting script used for the paper.
- `scripts/check.py` runs the checks.
- `reference/paper_sweep_summary.csv` is the sweep plotted in the paper.
