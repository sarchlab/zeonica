#!/usr/bin/env bash
# Reproduce Fig. 4 (Zeonica vs. OpenCGRA RTL) in two variants that share one
# set of Zeonica traces and differ only in the aligned-window definition:
#
#   figures/paper/    published windows, MAPE 7.39%, published Fig. 4b times
#   figures/uniform/  one end-of-useful-work rule, MAPE 8.54%, measured times
#
# Usage: [ZEONICA_DIR=../..] [SOURCE=head|worktree] ./run_all.sh [--skip-run]
#   ZEONICA_DIR defaults to the repository that contains this artifact.
#   --skip-run reuses results/zeonica_run. The traces (*.json.log, about 80 MB)
#   are not committed; without them the committed events.csv is used.
set -euo pipefail
cd "$(dirname "$0")"

ZEONICA_DIR="${ZEONICA_DIR:-../..}"
RUN=results/zeonica_run
PY="${PYTHON:-python3}"

if [[ "${1:-}" != "--skip-run" ]]; then
  "$PY" scripts/run_zeonica.py --zeonica "$ZEONICA_DIR" --out "$RUN" \
        --warmup "${WARMUP:-1}" --reps "${REPS:-3}" --source "${SOURCE:-head}"
fi
if compgen -G "$RUN/kernels/*/*.json.log" > /dev/null; then
  "$PY" scripts/extract_events.py --run "$RUN"
else
  echo "No traces under $RUN/kernels; using the committed $RUN/events.csv."
fi

status=0
"$PY" scripts/apply_windows.py --windows config/windows_paper.json \
      --events "$RUN/events.csv" --timing "$RUN/summary.csv" \
      --sim-time published --out-dir results/paper || status=1
"$PY" scripts/apply_windows.py --windows config/windows_uniform.json \
      --events "$RUN/events.csv" --timing "$RUN/summary.csv" \
      --sim-time measured --out-dir results/uniform || status=1

for policy in paper uniform; do
  "$PY" scripts/plot_rtl_comparison.py --input "results/$policy/plot_input.csv" \
        --output-dir "figures/$policy"
done
exit $status
