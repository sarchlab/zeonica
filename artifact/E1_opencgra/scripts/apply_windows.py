#!/usr/bin/env python3
"""Apply an aligned-window policy to the extracted trace events.

Inputs
  --events     results/<run>/events.csv            (from extract_events.py)
  --windows    config/windows_<policy>.json        (window definition per kernel)
  --timing     results/<run>/summary.csv           (measured Zeonica times)
  reference/opencgra_reference.csv                 (OpenCGRA RTL reference values)
  reference/published_zeonica.csv                  (values printed in the paper)

Window rules ("end" field)
  last_true_store_or_return   end of useful work (+offset, normally 1)
  last_true_any               last predicate-true operation (+offset)
  total_cycles                the whole Zeonica run (+offset, normally 0)
  legacy                      the published aligned value ("value"); the
                              trace-derived end-of-useful-work value is still
                              reported next to it

Outputs (under --out-dir)
  aligned.csv      per kernel: raw, rule, aligned cycles, source, reference, APE
  plot_input.csv   same column layout as the paper's data.csv, consumed
                   unchanged by scripts/plot_rtl_comparison.py
  summary.json     MAPE and the PASS/FAIL check against expected_mape_pct
"""

import argparse
import csv
import json
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
PLOT_COLUMNS = ["kernel", "zeonica_cycle", "zeonica_aligned cycle", "opencgra_cycle",
                "OpenCGRA_aligned cycle", "zeonica_sim_time_s", "opencgra_sim_time_s"]


def by_kernel(path: Path) -> dict:
    with path.open(newline="") as f:
        return {r["kernel"]: r for r in csv.DictReader(f)}


def resolve(rule: dict, ev: dict) -> tuple:
    end = rule["end"]
    if end == "legacy":
        return int(rule["value"]), "legacy"
    if end not in ev or ev[end] in ("", None):
        sys.exit(f"{ev['kernel']}: event '{end}' not available")
    return int(ev[end]) + int(rule.get("offset", 0)), "trace"


def main():
    ap = argparse.ArgumentParser(description=__doc__,
                                 formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--windows", type=Path, required=True)
    ap.add_argument("--events", type=Path, default=ROOT / "results" / "zeonica_run" / "events.csv")
    ap.add_argument("--timing", type=Path, default=ROOT / "results" / "zeonica_run" / "summary.csv")
    ap.add_argument("--sim-time", choices=["measured", "published"], default="measured",
                    help="Zeonica simulation time for Fig. 4b: this machine's median "
                         "(measured) or the value printed in the paper (published)")
    ap.add_argument("--out-dir", type=Path, required=True)
    args = ap.parse_args()

    win = json.loads(args.windows.read_text())
    events = by_kernel(args.events)
    timing = by_kernel(args.timing) if args.sim_time == "measured" else {}
    ref = by_kernel(ROOT / "reference" / "opencgra_reference.csv")
    pub = by_kernel(ROOT / "reference" / "published_zeonica.csv")
    order = [k["name"] for k in json.loads((ROOT / "config" / "kernels.json").read_text())["kernels"]]

    rows, plot_rows, apes = [], [], []
    for name in order:
        if name not in events:
            sys.exit(f"{name}: no events (run run_zeonica.py and extract_events.py first)")
        ev = events[name]
        if ev["passed"] != "True":
            sys.exit(f"{name}: Zeonica correctness check failed; refusing to report cycles")
        rule = win["kernels"].get(name, win["default"])
        aligned, source = resolve(rule, ev)
        useful = int(ev["last_true_store_or_return"]) + 1
        o_aligned = float(ref[name]["opencgra_aligned_cycles"])
        ape = abs(aligned - o_aligned) / o_aligned * 100.0
        apes.append(ape)
        rows.append({
            "kernel": name,
            "zeonica_raw_cycles": ev["total_cycles"],
            "window_rule": rule["end"] + (f"+{rule.get('offset', 0)}" if rule["end"] != "legacy" else ""),
            "zeonica_aligned_cycles": aligned,
            "source": source,
            "trace_end_of_useful_work": useful,
            "published_zeonica_aligned": pub[name]["zeonica_aligned_cycles"],
            "opencgra_aligned_cycles": ref[name]["opencgra_aligned_cycles"],
            "ape_pct": f"{ape:.4f}",
            "note": rule.get("note", ""),
        })
        z_time = (timing[name]["median_elapsed_s"] if args.sim_time == "measured"
                  else pub[name]["zeonica_sim_time_s"])
        plot_rows.append({
            "kernel": name,
            "zeonica_cycle": ev["total_cycles"],
            "zeonica_aligned cycle": aligned,
            "opencgra_cycle": ref[name]["opencgra_raw_cycles"],
            "OpenCGRA_aligned cycle": ref[name]["opencgra_aligned_cycles"],
            "zeonica_sim_time_s": z_time,
            "opencgra_sim_time_s": ref[name]["opencgra_sim_time_s"],
        })

    mape = sum(apes) / len(apes)
    expected = win.get("expected_mape_pct")
    ok = expected is None or abs(round(mape, 2) - expected) < 1e-9

    args.out_dir.mkdir(parents=True, exist_ok=True)
    for fname, data, cols in (("aligned.csv", rows, list(rows[0])),
                              ("plot_input.csv", plot_rows, PLOT_COLUMNS)):
        with open(args.out_dir / fname, "w", newline="") as f:
            w = csv.DictWriter(f, fieldnames=cols)
            w.writeheader()
            w.writerows(data)
    summary = {"policy": win["policy"], "kernels": len(apes), "mape_pct": mape,
               "mape_pct_rounded": round(mape, 2), "expected_mape_pct": expected,
               "check": "PASS" if ok else "FAIL", "sim_time": args.sim_time,
               "legacy_kernels": [r["kernel"] for r in rows if r["source"] == "legacy"]}
    (args.out_dir / "summary.json").write_text(json.dumps(summary, indent=2) + "\n")

    print(f"\npolicy: {win['policy']}")
    print(f"{'kernel':10s} {'raw':>6s} {'aligned':>8s} {'source':>7s} {'useful':>7s} {'OpenCGRA':>9s} {'APE%':>7s}")
    for r in rows:
        print(f"{r['kernel']:10s} {r['zeonica_raw_cycles']:>6s} {r['zeonica_aligned_cycles']:>8d} "
              f"{r['source']:>7s} {r['trace_end_of_useful_work']:>7d} {r['opencgra_aligned_cycles']:>9s} "
              f"{float(r['ape_pct']):>7.2f}")
    print(f"MAPE = {mape:.2f}%  (expected {expected}%)  {summary['check']}")
    if not ok:
        sys.exit(1)


if __name__ == "__main__":
    main()
