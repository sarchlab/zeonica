#!/usr/bin/env bash
# Entry point of the Zeonica HPCA'27 artifact image.
#
# Usage: run_ae [e1|e2|e3|e4|all] [--skip-run]
#   e1   Fig. 4 (Zeonica vs. OpenCGRA RTL), about 2 minutes
#   e2   Fig. 5 and Fig. 7d (Zeonica vs. STONNE), about 12 minutes
#   e3   Fig. 6 and Table II (Zeonica TT/Wormhole model vs. TT-Sim), under 1 minute
#   e4   Fig. 7a-c (simulation cost), about 20 minutes
#   all  all four (default), in the order e3, e1, e2, e4
# Extra arguments are passed to each experiment's run_all.sh (e.g. --skip-run).
# Environment variables of run_all.sh (WARMUP, REPS, JOBS, ...) are passed through.
# If /out is mounted, each experiment's results/ and figures/ are copied to /out/<exp>/.
set -uo pipefail

which="${1:-all}"
shift || true

E1_DIR=/ae/zeonica-e1/artifact/E1_opencgra
E2_DIR=/ae/zeonica-e2/artifact/E2_stonne
E3_DIR=/ae/zeonica-e3/artifact/E3_tenstorrent
E4_DIR=/ae/zeonica-e4/artifact/E4_sim_cost

run_one() {  # name dir [env...]
  local name=$1 dir=$2
  shift 2
  echo "=================== $name: $dir ==================="
  (cd "$dir" && env "$@" ./run_all.sh "${ARGS[@]}")
  local rc=$?
  if [[ -d /out ]]; then
    rm -rf "/out/$name"
    mkdir -p "/out/$name"
    cp -r "$dir/results" "$dir/figures" "/out/$name/"
    rm -rf "/out/$name/results/zeonica_run/src" "/out/$name/results/zeonica_run/bin" \
           "/out/$name/results/zeonica_run/inputs" \
           "/out/$name/results/zeonica_run/table2_src" "/out/$name/results/stonne_run/src"
  fi
  echo "=================== $name: exit $rc ==================="
  return $rc
}

ARGS=("$@")
status=0
case "$which" in
  e1)  run_one E1_opencgra "$E1_DIR" || status=1 ;;
  e2)  run_one E2_stonne "$E2_DIR" STONNE_DIR=/ae/stonne || status=1 ;;
  e3)  run_one E3_tenstorrent "$E3_DIR" || status=1 ;;
  e4)  run_one E4_sim_cost "$E4_DIR" || status=1 ;;
  all) run_one E3_tenstorrent "$E3_DIR" || status=1
       run_one E1_opencgra "$E1_DIR" || status=1
       run_one E2_stonne "$E2_DIR" STONNE_DIR=/ae/stonne || status=1
       run_one E4_sim_cost "$E4_DIR" || status=1 ;;
  *)   echo "usage: run_ae [e1|e2|e3|e4|all] [--skip-run]" >&2; exit 2 ;;
esac
if [[ $status -eq 0 ]]; then echo "run_ae ($which): PASS"; else echo "run_ae ($which): FAIL"; fi
exit $status
