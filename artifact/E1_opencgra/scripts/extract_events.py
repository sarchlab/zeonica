#!/usr/bin/env python3
"""Extract window end-point candidates from each kernel's Zeonica trace.

For every kernel in results/<run>/kernels/<name>/ this reads the JSONL trace
and the report, and writes events.csv with:

  total_cycles               report totalCycles (the whole run)
  last_true_any              last cycle with any predicate-true operation
  last_true_store_or_return  last cycle with a predicate-true STORE or RETURN*
                             (the end of useful work)
  last_true_store, last_true_return
  tail_after_useful_work     total_cycles - (last_true_store_or_return + 1)

Cycle stamps in the trace are float seconds of simulated time at 1 GHz, i.e.
cycle numbers; they are rounded to the nearest integer.
"""

import argparse
import csv
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
RETURNS = {"RETURN", "RETURN_VOID", "RETURN_VALUE"}


def scan(trace: Path) -> dict:
    last = {"any": None, "store": None, "ret": None}

    def bump(key, t):
        if last[key] is None or t > last[key]:
            last[key] = t

    with trace.open() as f:
        for line in f:
            if '"msg":"Inst"' not in line or '"Time"' not in line:
                continue
            e = json.loads(line)
            pred = e.get("Pred")
            if pred is None and "Result" in e:
                pred = str(e["Result"]).endswith("(true)")
            if not pred:
                continue
            t = round(float(e["Time"]))
            op = e.get("OpCode", "")
            bump("any", t)
            if op == "STORE":
                bump("store", t)
            elif op in RETURNS:
                bump("ret", t)
    return last


def main():
    ap = argparse.ArgumentParser(description=__doc__,
                                 formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--run", type=Path, default=ROOT / "results" / "zeonica_run")
    args = ap.parse_args()

    names = [k["name"] for k in json.loads((ROOT / "config" / "kernels.json").read_text())["kernels"]]
    rows = []
    for name in names:
        kd = args.run / "kernels" / name
        if not kd.exists():
            continue
        rep = json.loads((kd / f"{name}.report.json").read_text())
        last = scan(kd / f"{name}.json.log")
        ends = [v for v in (last["store"], last["ret"]) if v is not None]
        useful = max(ends) if ends else None
        total = rep["totalCycles"]
        rows.append({
            "kernel": name,
            "passed": rep["passed"],
            "total_cycles": total,
            "last_true_any": last["any"],
            "last_true_store_or_return": useful,
            "last_true_store": last["store"] if last["store"] is not None else "",
            "last_true_return": last["ret"] if last["ret"] is not None else "",
            "tail_after_useful_work": total - (useful + 1) if useful is not None else "",
        })
        print(f"{name:10s} total={total:6d} useful_end={useful} any_end={last['any']}")

    out = args.run / "events.csv"
    with open(out, "w", newline="") as f:
        w = csv.DictWriter(f, fieldnames=list(rows[0]))
        w.writeheader()
        w.writerows(rows)
    print(f"wrote {out}")


if __name__ == "__main__":
    main()
