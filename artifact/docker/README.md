# Zeonica HPCA'27 artifact: Docker image

This image runs the paper's four experiments. Each experiment lives on its own branch of
https://github.com/sarchlab/zeonica, pinned to a commit:

| Experiment | Paper | Branch | Pinned commit | Runtime |
|---|---|---|---|---|
| E1: Zeonica vs. OpenCGRA RTL | Fig. 4 | `hpca27-ae/e1-opencgra` | `cc8c7f7` | about 2 min |
| E2: Zeonica vs. STONNE | Fig. 5, Fig. 7d | `hpca27-ae/e2-stonne` | `7b2a496` | about 15 min |
| E3: Zeonica TT/Wormhole model vs. TT-Sim | Fig. 6, Table II | `hpca27-ae/e3-tenstorrent` | `7b37cc8` | under 1 min |
| E4: simulation cost | Fig. 7a–c | `hpca27-ae/e4-simcost` | `a953e6a` | about 20 min |

The experiment instructions are in each branch's `artifact/<experiment>/README.md`.

## What the image contains

- Ubuntu 22.04 with g++ 11.4, GNU make and Python 3.10, plus matplotlib 3.10.8
  and numpy 2.2.6.
- Go 1.25.3, with `GOTOOLCHAIN=local` set.
- `/ae/zeonica-e1` and `/ae/zeonica-e2`: the E1 and E2 branches, each with the
  `test/Zeonica_Testbench` submodule initialized.
- `/ae/zeonica-e3` and `/ae/zeonica-e4`: the E3 and E4 branches.
- `/ae/stonne`: STONNE at `22634b8b`, unmodified.
- All Go modules the four trees need. The experiments therefore run without
  network access; the image was tested with `--network none`.

TT-Sim and the OpenCGRA RTL are not in the image. Reference simulators are not
rerun; their values ship as reference data in each experiment's `reference/`.

## Pull or build

The image is on Docker Hub:

```bash
docker pull n0thingnoob/zeonica-hpca27-ae:hpca27
docker tag n0thingnoob/zeonica-hpca27-ae:hpca27 zeonica-hpca27-ae
```

To build it instead, from this directory (`artifact/docker` of the `hpca27-ae/main` branch):

```bash
docker build -t zeonica-hpca27-ae .
```

The build needs network access to clone the three repositories and download
the Go modules. The image is about 3.5 GB.

## Run

```bash
docker run --rm zeonica-hpca27-ae            # all four: E3, E1, E2, E4
docker run --rm zeonica-hpca27-ae e3         # one experiment: e1 | e2 | e3 | e4 | all
docker run --rm -v "$PWD/out:/out" zeonica-hpca27-ae
```

- With `/out` mounted, each experiment's `results/` and `figures/` are copied
  to `out/<experiment>/`, for example `out/E1_opencgra/`. Build products are
  left out.
- Extra arguments go to each experiment's `run_all.sh`. For example,
  `docker run --rm zeonica-hpca27-ae e2 --skip-run` redraws the figures from
  the results that ship with the branch, without rerunning the simulators. The
  whole set takes under a minute this way.
- Environment variables reach `run_all.sh` with `-e`, for example
  `-e WARMUP=0 -e REPS=1` for faster E1, E2 and E4 runs with fewer timing
  repetitions.

The last line is `run_ae (<exp>): PASS` when every gating check passes, and
the container then exits 0.

## Expected results

- **E1:** Fig. 4a MAPE 7.39%. Fig. 4b: Zeonica takes seconds or less per kernel against
  minutes for the RTL reference.
- **E3:** MAPE 3.2802% over the 10 held-out kernels, max APE 9.15% (3x3 matmul).
  Cycles and output data are identical to the frozen model.
- **E2:** Fig. 5 cycles identical to the paper, MAPE 3.7955%. In Fig. 7d the
  Zeonica/STONNE host-time ratio grows with N.
- **E4:** cycles and events identical to the paper's sweep. Fig. 7a/7c time grows
  with N, from milliseconds to about three minutes; Fig. 7b stays flat as the
  idle fabric grows.

Host times depend on the machine. For Fig. 7 only the shape is checked, and
Fig. 4b's measured times are plotted, not checked.

## Reference run

Built and run on 2026-12-02 on a 128-core x86-64 host (Linux 5.15) with
rootless Docker 29.1.2, using `--network none`. `run_ae all` took 38 min 34 s
and ended with `run_ae (all): PASS`.

| Experiment | Result |
|---|---|
| E3 | MAPE 3.2802%, freeze check PASS |
| E1 | Fig. 4a MAPE 7.39%, PASS |
| E2 | Fig. 5 MAPE 3.7955%; Fig. 7d ratio 0.44x to 26.00x, growing with N |
| E4 | cycles and events identical; N=4 4.74 ms, N=128 191.1 s; Fig. 7b max/min 1.49 |

In E2 the STONNE statistics files built inside the image are byte-identical to
the historical sweep (INFO check), so the container's g++ 11.4 build matches.
