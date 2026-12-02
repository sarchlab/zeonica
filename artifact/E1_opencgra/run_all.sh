#!/usr/bin/env bash
# Reproduce Fig. 4 (Zeonica vs. OpenCGRA RTL).
#
#   figures/paper/     Fig. 4a and Fig. 4b as in the paper (Fig. 4b with the
#                      Zeonica times printed in the paper)
#   figures/measured/  the same Fig. 4a, and Fig. 4b with this machine's
#                      Zeonica times
# Both use the same aligned windows (config/windows_paper.json); Fig. 4a MAPE 7.39%.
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
"$PY" scripts/apply_windows.py --windows config/windows_paper.json \
      --events "$RUN/events.csv" --timing "$RUN/summary.csv" \
      --sim-time measured --out-dir results/measured || status=1

for variant in paper measured; do
  "$PY" scripts/plot_rtl_comparison.py --input "results/$variant/plot_input.csv" \
        --output-dir "figures/$variant"
done
exit $status
