# E2: Output-stationary systolic model vs. STONNE

Paper: Sec. IV-B, **Fig. 5**, and Sec. IV-E, **Fig. 7d**.

- Fig. 5: cycles of an N x N output-stationary GEMM on an N x N array,
  N = 4 to 128, Zeonica vs. STONNE. **MAPE 3.80%.**
- Fig. 7d: Zeonica-to-STONNE host-time ratio; it grows with N.

Both Zeonica and STONNE are built from source and rerun.

## Run

```bash
STONNE_DIR=/path/to/stonne ./run_all.sh   # about 12 minutes
./run_all.sh --skip-run                   # redraw from the shipped results
```

Requires Go 1.25, Python 3 with `matplotlib` and `numpy`, g++ and make,
STONNE (https://github.com/stonne-simulator/stonne) at commit `22634b8b`, and
the `test/Zeonica_Testbench` submodule. Expected output:

```
PASS  fig5_zeonica_cycles: 4x4=15 8x8=31 16x16=63 32x32=127 64x64=255 128x128=511
PASS  fig5_stonne_cycles: 4x4=15 8x8=35 16x16=67 32x32=131 64x64=259 128x128=515
PASS  fig5_mape: MAPE = 3.7955% (paper 3.80%)
...
PASS  fig7d_ratio_grows_with_N: ...
E2 result: PASS
```

`run_all.sh` exits non-zero if a check fails. Lines marked `INFO` are
informational. `WARMUP` (default 1) and `REPS` (default 3) set the runs per
size; host times depend on the machine.

## Output

| Path | Content |
|---|---|
| `figures/paper/` | Fig. 5, and Fig. 7d from the host times in the paper |
| `figures/measured/` | Fig. 5, and Fig. 7d from this machine's host times |
| `results/comparison.csv` | per-size cycles, host times and ratios |
| `results/summary.json` | every check |

## Files

- `scripts/run_stonne.py` builds STONNE from a snapshot of `STONNE_DIR` and
  runs the commands in `config/sizes.json`; every run must print
  `Test passed correctly`.
- `scripts/run_zeonica.py` builds the `test/testbench/stonneGEMM*` testbenches
  from a snapshot of the repository's git HEAD and runs them with tracing off;
  every run checks its output against a CPU GEMM.
- `scripts/compare.py` computes the MAPE, the ratios and the checks. Fig. 7d
  times Zeonica by its report's `wallClockDurationSec` and STONNE by its
  process time.
- `scripts/plot_figures.py` calls the paper's plotting scripts
  (`plot_fig6_hpca.py` draws Fig. 5, `plot_host_time_ratio.py` draws Fig. 7d).
- `reference/legacy_data.csv` is the paper's data file.
