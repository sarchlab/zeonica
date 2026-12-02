#!/usr/bin/env python3
"""Check a Fig. 7a-c rerun against the paper's sweep.

Gating checks (FAIL makes the script exit non-zero):
  correctness        every case produces the CPU-reference GEMM (mismatch_count 0)
  cycles_events      every case has the paper's total cycles and total events
  paper_annotations  the paper's sweep summary yields the numbers printed in Fig. 7
                     (3.5 ms at N=4, 1.81e5 ms at N=128, Fig. 7b min/median/max/CV)
  fig7ac_grows       measured time increases with N on the fixed 128x128 fabric, by at
                     least checks.workload_growth_min from the smallest to the largest N
  fig7b_flat         measured time on idle fabrics from 4x4 to 128x128 stays within
                     checks.idle_fabric_max_over_min (max/min)

INFO only: the measured times next to the paper's. Host times depend on the machine.
"""

import argparse
import csv
import json
import statistics
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent


def load(path: Path) -> dict:
    rows = {}
    with path.open(newline="") as f:
        for r in csv.DictReader(f):
            rows[(r["experiment"], r["case"])] = r
    return rows


def times_ms(rows: dict, experiment: str, key: str) -> list:
    sel = [r for (e, _), r in rows.items() if e == experiment]
    sel.sort(key=lambda r: float(r[key]))
    return [(int(float(r[key])), float(r["run_elapsed_sec"]) * 1000.0) for r in sel]


def fig7b_stats(points: list) -> dict:
    y = [t for _, t in points]
    return {"min": min(y), "median": statistics.median(y), "max": max(y),
            "cv_pct": statistics.stdev(y) / statistics.fmean(y) * 100.0}


def main():
    ap = argparse.ArgumentParser(description=__doc__,
                                 formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--measured", type=Path, default=ROOT / "results/zeonica_run/summary.csv")
    ap.add_argument("--reference", type=Path, default=ROOT / "reference/paper_sweep_summary.csv")
    ap.add_argument("--out", type=Path, default=ROOT / "results/checks.json")
    args = ap.parse_args()

    cfg = json.loads((ROOT / "config/sweep.json").read_text())
    ref, mea = load(args.reference), load(args.measured)
    checks = []

    def add(name, ok, detail, gating=True):
        checks.append({"check": name, "status": ("PASS" if ok else "FAIL") if gating else "INFO",
                       "detail": detail})

    missing = sorted(set(ref) - set(mea))
    add("cases_present", not missing, f"missing: {missing}" if missing else f"{len(mea)} rows")

    bad = [c for (_, c), r in mea.items() if int(float(r["mismatch_count"])) != 0]
    add("correctness", not bad, f"mismatches in {sorted(set(bad))}" if bad
        else "all cases match the CPU-reference GEMM")

    diff = []
    for k, r in ref.items():
        m = mea.get(k)
        if m is None:
            continue
        for f in ("total_cycles", "total_events"):
            if int(float(r[f])) != int(float(m[f])):
                diff.append(f"{k[1]} {f} {int(float(m[f]))} vs {int(float(r[f]))}")
    add("cycles_events", not diff, "; ".join(sorted(set(diff))) if diff
        else "total cycles and events identical to the paper's sweep in every case")

    p = cfg["paper"]
    ra = times_ms(ref, "absolute_time", "problem_size")
    rb = fig7b_stats(times_ms(ref, "strong_scaling", "die_size"))
    got = {"fig7a_n4_ms": round(ra[0][1], 1), "fig7a_n128_ms": round(ra[-1][1], -3),
           "fig7b_min_ms": round(rb["min"], 1), "fig7b_median_ms": round(rb["median"], 1),
           "fig7b_max_ms": round(rb["max"], 1), "fig7b_cv_pct": round(rb["cv_pct"], 1)}
    mism = {k: (got[k], v) for k, v in p.items() if abs(got[k] - v) > 1e-9}
    add("paper_annotations", not mism, f"differs: {mism}" if mism else
        "reference/paper_sweep_summary.csv reproduces the numbers printed in Fig. 7a-c: " +
        ", ".join(f"{k}={v}" for k, v in got.items()))

    ma = times_ms(mea, "workload_scaling", "problem_size")
    if ma:
        inc = all(b[1] > a[1] for a, b in zip(ma, ma[1:]))
        growth = ma[-1][1] / ma[0][1]
        add("fig7ac_grows", inc and growth >= cfg["checks"]["workload_growth_min"],
            f"N={ma[0][0]}: {ma[0][1]:.3f} ms -> N={ma[-1][0]}: {ma[-1][1]:.1f} ms "
            f"({growth:.0f}x, {'increasing' if inc else 'NOT increasing'} with N; "
            f"required >= {cfg['checks']['workload_growth_min']:.0f}x)")
    mb_pts = times_ms(mea, "strong_scaling", "die_size")
    if mb_pts:
        mb = fig7b_stats(mb_pts)
        spread = mb["max"] / mb["min"]
        limit = cfg["checks"]["idle_fabric_max_over_min"]
        add("fig7b_flat", spread <= limit,
            f"fabrics {mb_pts[0][0]}x{mb_pts[0][0]} to {mb_pts[-1][0]}x{mb_pts[-1][0]} "
            f"(1024x the tiles): {mb['min']:.2f} to {mb['max']:.2f} ms, max/min {spread:.2f} "
            f"(required <= {limit}); paper max/min {rb['max'] / rb['min']:.2f}")
        add("fig7_measured_vs_paper", True,
            f"N=4 {ma[0][1]:.2f} ms (paper {ra[0][1]:.2f}); N=128 {ma[-1][1] / 1000:.1f} s "
            f"(paper {ra[-1][1] / 1000:.1f} s); Fig. 7b median {mb['median']:.2f} ms "
            f"(paper {rb['median']:.2f}), CV {mb['cv_pct']:.1f}% (paper {rb['cv_pct']:.1f}%)",
            gating=False)

    args.out.parent.mkdir(parents=True, exist_ok=True)
    args.out.write_text(json.dumps(checks, indent=2) + "\n")
    for c in checks:
        print(f"[{c['status']}] {c['check']}: {c['detail']}")
    failed = [c for c in checks if c["status"] == "FAIL"]
    print("E4 checks: " + ("FAIL" if failed else "PASS"))
    sys.exit(1 if failed else 0)


if __name__ == "__main__":
    main()
