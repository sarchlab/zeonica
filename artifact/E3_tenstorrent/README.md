# E3: Tenstorrent-style model vs. TT-Sim

Paper: Sec. IV-B, **Fig. 6** and **Table II**.

- Fig. 6: device-side cycles of ten held-out TT-Metalium kernels, Zeonica vs.
  TT-Sim. **MAPE 3.28%, max 9.15%** (3x3 multi-core matmul).
- Table II: the TT-Sim configuration of each kernel.

Zeonica is rebuilt and rerun with the frozen, calibrated profile
`config/tt_eir_freeze4.yaml`. TT-Sim is not rerun; its cycle counts and the
input and output tensor images of each kernel are reference data in
`reference/`.

## Run

```bash
./run_all.sh              # under 1 minute
./run_all.sh --skip-run   # re-evaluate and redraw from the shipped results
```

Requires Go 1.25, Python 3 with `matplotlib` and `numpy`, and a full git clone
of this branch (not a shallow clone or an exported archive). Expected output:

```
MAPE = 3.2802% (rounded 3.28%, paper 3.28%); max 9.15% (3x3 matmul)
...
run_all: PASS
```

`run_all.sh` exits non-zero if a check fails. `JOBS` (default 8) sets the
number of kernels run in parallel.

## Output

| Path | Content |
|---|---|
| `figures/fig6_tenstorrent.{pdf,png}` | Fig. 6 |
| `results/table2.csv` | Table II, plus each kernel's cycles and APE |
| `results/fig6_data.csv` | per-kernel TT-Sim and Zeonica cycles, APE |
| `results/summary.json` | every check |

## Files

- `scripts/check_freeze.py` checks that the profile and the model's source
  files equal the record taken before the held-out kernels were run
  (`config/pre_validation_freeze4.json`), and that each TT-Sim reference cycle
  count equals its recorded TT-Sim run.
- `scripts/run_zeonica.py` builds the model from a snapshot of the
  repository's git HEAD and runs the ten kernels on TT-Sim's input tensors.
  Each run compares its output tensor with TT-Sim's: bit for bit for matmul,
  bcast and eltwise, and within the gtest's tolerance for the SFPU kernels.
- `scripts/evaluate.py` computes the APEs and the MAPE, and checks that the
  rebuilt model reproduces the frozen run (`reference/freeze4/`) exactly.
- `scripts/make_table2.py` writes Table II; `scripts/plot_fig6.py` draws Fig. 6.

## Reference data

- `reference/ttsim_gtest_nodump/<kernel>/`: the TT-Sim runs that give the
  reference cycles (`result.json`, `stdout.log`).
- `reference/ttsim_gtest_dump/<kernel>/dump/`: the input and output tensor
  images, from a run with the tensor dump hook enabled.
- `reference/kernel_partition.json`: the split into calibration and held-out
  kernels.
- `reference/provenance/`: TT-Sim v1.8.4 (commit `d351ea79`) and tt-metal
  (commit `5922d48d`) versions and local patches, and the script that ran the
  gtests.
