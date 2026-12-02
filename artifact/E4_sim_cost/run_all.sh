#!/usr/bin/env bash
# Reproduce Fig. 7a-c (simulation cost of the routed-CGRA model).
#
#   figures/paper/     the paper's figure, drawn from reference/paper_sweep_summary.csv
#   figures/measured/  the same figure from this machine's rerun
#
# Usage: [WARMUP=1] [REPS=3] [SOURCE=head|worktree] ./run_all.sh [--skip-run]
#   Zeonica comes from the repository that contains this artifact (ZEONICA_DIR, default ../..).
#   --skip-run reuses results/zeonica_run/summary.csv and only checks and plots.
# A full run takes about 20 minutes with the defaults; N=128 alone is about 3 minutes per run.
set -euo pipefail
cd "$(dirname "$0")"

ZEONICA_DIR="${ZEONICA_DIR:-../..}"
RUN=results/zeonica_run
PY="${PYTHON:-python3}"

if [[ "${1:-}" != "--skip-run" ]]; then
  "$PY" scripts/run_sweep.py --zeonica "$ZEONICA_DIR" --out "$RUN" \
        --warmup "${WARMUP:-1}" --reps "${REPS:-3}" --source "${SOURCE:-head}"
fi

"$PY" scripts/plot_fig7.py --summary reference/paper_sweep_summary.csv --out-dir figures/paper
"$PY" scripts/plot_fig7.py --summary "$RUN/summary.csv" --out-dir figures/measured
"$PY" scripts/check.py --measured "$RUN/summary.csv"
