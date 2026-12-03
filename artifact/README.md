# Zeonica: HPCA 2027 artifact

This branch is the entry point for the artifact evaluation of the HPCA 2027 paper
on Zeonica. It holds the Docker setup that runs every experiment; each experiment
lives on its own branch of https://github.com/sarchlab/zeonica, pinned to a commit.
A source snapshot of all five branches is archived at
https://doi.org/10.5281/zenodo.24769208.

## What the artifact reproduces

| Experiment | Paper | Branch | Pinned commit | Runtime | Key result |
|---|---|---|---|---|---|
| E1: routed-CGRA model vs. OpenCGRA RTL | Fig. 4 | `hpca27-ae/e1-opencgra` | `cc8c7f7` | about 2 min | Fig. 4a MAPE 7.39% |
| E2: output-stationary model vs. STONNE | Fig. 5, Fig. 7d | `hpca27-ae/e2-stonne` | `7b2a496` | about 15 min | Fig. 5 MAPE 3.80%; Zeonica/STONNE host-time ratio grows with N |
| E3: TT-style model vs. TT-Sim | Fig. 6, Table II | `hpca27-ae/e3-tenstorrent` | `7b37cc8` | under 1 min | MAPE 3.28%, max 9.15% |
| E4: simulation cost | Fig. 7a–c | `hpca27-ae/e4-simcost` | `a953e6a` | about 20 min | time grows with active work, stays flat with idle fabric |

Every experiment checks its results automatically and ends with `PASS` or `FAIL`.
Each one also checks that Zeonica's outputs match a CPU or reference-simulator
result.

## Quick start (Docker, recommended)

Pull the prebuilt image from Docker Hub and give it the short name used below:

```bash
docker pull n0thingnoob/zeonica-hpca27-ae:hpca27
docker tag n0thingnoob/zeonica-hpca27-ae:hpca27 zeonica-hpca27-ae
docker run --rm -v "$PWD/out:/out" zeonica-hpca27-ae
```

Or build the same image from this branch instead of pulling it:

```bash
git clone -b hpca27-ae/main https://github.com/sarchlab/zeonica.git zeonica-ae
cd zeonica-ae/artifact/docker
docker build -t zeonica-hpca27-ae .
```

- Pulling or building needs network access (the build clones the four
  experiment branches and STONNE, and downloads Go modules); the runs do not.
- `docker run` runs all four experiments, about 40 minutes in total, and its last
  line is `run_ae (all): PASS`.
- Results and figures are copied to `out/<experiment>/`.
- One experiment: `docker run --rm zeonica-hpca27-ae e1` (`e1` | `e2` | `e3` | `e4`).
- Redraw every figure from the shipped results without rerunning the simulators
  (under a minute): `docker run --rm zeonica-hpca27-ae all --skip-run`.

[`docker/README.md`](docker/README.md) lists the image contents, the options,
and a reference run.

## Without Docker

Clone an experiment branch (a full clone, not `--depth 1`) and follow its
`artifact/<experiment>/README.md`.
Each experiment is started with `./run_all.sh` in its artifact directory.

- Go 1.25 (tested with go1.25.3) and Python 3 with `matplotlib` and `numpy`.
- E1 and E2 need the `test/Zeonica_Testbench` submodule. It is declared with an
  SSH URL; without a GitHub SSH key, fetch it over HTTPS:

  ```bash
  git config --global url."https://github.com/".insteadOf "git@github.com:"
  git submodule update --init
  ```

- E2 also needs a C++ compiler and `make` to build STONNE
  (https://github.com/stonne-simulator/stonne at `22634b8b`), passed as `STONNE_DIR`.

## Hardware and software

- An x86-64 Linux machine. Simulations run one at a time; the Go runtime uses
  a few cores per simulation.
- Memory: 4 GB is enough. The largest run (E4, 128×128 GEMM) peaks at 1.3 GB
  resident.
- Disk: about 3.5 GB for the Docker image.
- Tested on a 128-core x86-64 host with Linux 5.15 and rootless Docker 29.1.2.

## Reference simulators and timing

- STONNE is built from source and rerun in E2.
- The OpenCGRA RTL (E1) and TT-Sim (E3) are not rerun. Their cycle counts ship as
  reference data in each experiment's `reference/` directory, and Zeonica is
  rerun and compared against them.
- Host times depend on the machine. The Fig. 7 checks gate on the trend in each
  panel; Fig. 4b's measured times are plotted, not checked. Every experiment
  also redraws the paper's figure from the paper's data (`figures/paper/`) next
  to the figure from the new measurements.
