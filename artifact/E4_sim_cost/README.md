# E4: Simulation cost of the routed-CGRA model (Fig. 7a–c)

This experiment reproduces Fig. 7a–c: the host time Zeonica needs to simulate an
output-stationary N×N GEMM on the routed-CGRA model.

| Panel | Sweep | What it shows |
|---|---|---|
| 7a Absolute wall clock | GEMM and active region grow from 4×4 to 128×128 on a 128×128 fabric | time grows from milliseconds to minutes |
| 7b Idle fabric | fixed 4×4 GEMM on fabrics from 4×4 to 128×128 | time stays flat as idle tiles grow 1024× |
| 7c Active work | GEMM grows from 4×4 to 128×128 on a fixed 128×128 fabric | time grows with the mapped workload |

Fig. 7d (Zeonica/STONNE host-time ratio) is part of E2.

Two figures are produced:

| Directory | Data | Purpose |
|---|---|---|
| `figures/paper/` | `reference/paper_sweep_summary.csv`, the sweep behind the paper | the paper's figure, redrawn by the same plotting code |
| `figures/measured/` | `results/zeonica_run/summary.csv`, this machine's rerun | the same figure from fresh measurements |

## Requirements

- Go 1.25 (tested with go1.25.3, linux/amd64)
- Python 3 with `matplotlib` and `numpy`
- This branch (`hpca27-ae/e4-simcost` of https://github.com/sarchlab/zeonica).
  The GEMM runner is `test/testbench/sim_cost_fixed128`.

## Run

```bash
cd artifact/E4_sim_cost
./run_all.sh
```

A full run takes about 20 minutes with the defaults. The N=128 point takes about
3 minutes per run and N=96 about 70 s; all other points take seconds.

- `WARMUP` (default 1) and `REPS` (default 3): unmeasured and measured runs per
  point.
- `./run_all.sh --skip-run` reuses `results/zeonica_run/summary.csv` and only
  redraws the figures and reruns the checks.
- `SOURCE` (default `head`): `worktree` adds uncommitted edits to tracked files;
  meant only for development.

`run_all.sh` exits non-zero if any gating check fails, and its last line is
`E4 checks: PASS` or `E4 checks: FAIL`.

## What happens

1. **`scripts/run_sweep.py`** snapshots the repository's git HEAD (without
   `artifact/`), so the working tree is never used.
2. **`scripts/gen_inputs.py`** generates the GEMM programs (E-IR YAML) and the
   per-fabric architecture specs. Every generated file must match the SHA-256 of
   the file used for the paper's sweep (`config/sweep.json`); the run stops
   otherwise. The 128×128 program is 28 MB, so the programs are generated rather
   than committed.
3. `run_sweep.py` builds the runner once and runs every point as its own process,
   one point at a time: `WARMUP` unmeasured runs, then `REPS` measured runs. It
   records the median.
4. **`scripts/plot_fig7.py`** draws both figures. It is the script that drew the
   paper's figure, with only the input and output paths made parameters.
5. **`scripts/check.py`** runs the checks below and writes `results/checks.json`.

## Checks

| Check | Gating | Condition |
|---|---|---|
| `correctness` | yes | every point reproduces the CPU-reference GEMM |
| `cycles_events` | yes | total cycles and total events identical to the paper's sweep at every point |
| `paper_annotations` | yes | the paper's sweep yields the numbers printed in Fig. 7: 3.5 ms at N=4, 1.81×10⁵ ms at N=128, and for 7b min 3.0, median 3.3, max 4.7 ms, CV 19.4% |
| `fig7ac_grows` | yes | measured time increases with N, by at least 100× from N=4 to N=128 (paper: about 52,000×) |
| `fig7b_flat` | yes | measured max/min over the six fabric sizes is at most 2.0 (paper: 1.58) |
| `fig7_measured_vs_paper` | info | measured N=4, N=128 and 7b statistics next to the paper's |

Host times depend on the machine and its load, so only the shape of each panel is
gating. The cycle and event counts do not depend on the machine.

## Timing boundary

Each point reports the host time of `Driver.Run()` inside the runner
(`run_elapsed_sec`). Program loading, model construction, and the CPU reference
happen outside this window. Tracing is disabled (`enableTrace: false` in the
runner's arch spec). The report field `wallClockDurationSec` (the span of
simulation events) is kept in `summary.csv` as `trace_timestamp_span_sec` for
reference only.

## Reference data

`reference/paper_sweep_summary.csv` is the summary of the sweep plotted in the
paper (run on 2026-07-24). The plotting code reads it unchanged.

## Notes

- The GEMM inputs are deterministic (`ZEONICA_RAND_SEED`, default 12345), and the
  runner checks every output element against a CPU reference.
