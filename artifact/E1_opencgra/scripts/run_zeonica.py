#!/usr/bin/env python3
"""Build and run the nine Fig. 4 kernels on Zeonica and collect reports/traces.

The run happens in a clean source snapshot (git HEAD of the Zeonica checkout that
contains this artifact, without artifact/, plus its Zeonica_Testbench submodule), so the
working tree is never modified and uncommitted edits never leak into the results.

Outputs (under --out):
  kernels/<name>/<name>.report.json   Zeonica report of the last measured run
  kernels/<name>/<name>.json.log      Zeonica JSONL trace of the last measured run
  runs.csv                            one row per run (warm-up and measured)
  summary.csv                         per-kernel cycles, correctness, median time
  provenance.json                     commits, toolchain, host, commands
"""

import argparse
import csv
import json
import os
import platform
import shutil
import statistics
import subprocess
import sys
import time
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent


def sh(cmd, cwd=None, env=None, capture=True):
    return subprocess.run(
        cmd, cwd=cwd, env=env, check=True, text=True,
        stdout=subprocess.PIPE if capture else None,
        stderr=subprocess.STDOUT if capture else None,
    ).stdout


def git_info(repo: Path) -> dict:
    return {
        "path": str(repo),
        "commit": sh(["git", "-C", str(repo), "rev-parse", "HEAD"]).strip(),
        # artifact/ holds this experiment's own results, which a rerun rewrites;
        # it is not part of the snapshot, so it does not count as dirty.
        "dirty": bool(sh(["git", "-C", str(repo), "status", "--porcelain",
                          "--untracked-files=no", "--", ".", ":(exclude)artifact"]).strip()),
    }


def make_snapshot(zeonica: Path, src: Path, source: str) -> dict:
    if src.exists():
        shutil.rmtree(src)
    src.mkdir(parents=True)
    prov = {"zeonica": git_info(zeonica)}
    subprocess.run(f"git -C '{zeonica}' archive HEAD -- . ':(exclude)artifact' | tar -x -C '{src}'",
                   shell=True, check=True)
    prov["source"] = source
    if source == "worktree":
        # HEAD plus uncommitted edits to tracked files (untracked files ignored).
        diff = sh(["git", "-C", str(zeonica), "diff", "--binary", "HEAD"])
        if diff.strip():
            subprocess.run(["git", "apply", "--whitespace=nowarn", "-"], input=diff,
                           text=True, cwd=src, check=True)
        prov["worktree_diff_files"] = sh(["git", "-C", str(zeonica), "diff", "--name-only",
                                          "HEAD"]).split()
    sub = zeonica / "test" / "Zeonica_Testbench"
    if (sub / ".git").exists():
        prov["zeonica_testbench"] = git_info(sub)
        dst = src / "test" / "Zeonica_Testbench"
        dst.mkdir(parents=True, exist_ok=True)
        subprocess.run(f"git -C '{sub}' archive HEAD | tar -x -C '{dst}'",
                       shell=True, check=True)
    else:
        sys.exit(f"missing submodule checkout: {sub} (run git submodule update --init)")
    (src / "test" / "testbench" / "trace").mkdir(parents=True, exist_ok=True)
    for name, info in prov.items():
        if source == "head" and isinstance(info, dict) and info.get("dirty"):
            print(f"WARNING: {name} checkout has uncommitted changes; "
                  f"the snapshot uses its HEAD ({info['commit'][:10]}) only.")
    return prov


def read_report(path: Path) -> dict:
    d = json.loads(path.read_text())
    return {
        "total_cycles": d["totalCycles"],
        "passed": d["passed"],
        "mismatch_count": d.get("mismatchCount", ""),
        "report_event_span_s": d.get("wallClockDurationSec", ""),
    }


def main():
    ap = argparse.ArgumentParser(description=__doc__,
                                 formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--zeonica", type=Path, default=ROOT.parent.parent,
                    help="Zeonica git checkout (default: the repository containing this artifact)")
    ap.add_argument("--out", type=Path, default=ROOT / "results" / "zeonica_run")
    ap.add_argument("--warmup", type=int, default=1, help="unmeasured runs per kernel")
    ap.add_argument("--reps", type=int, default=3, help="measured runs per kernel")
    ap.add_argument("--kernels", nargs="*", help="subset of kernel names")
    ap.add_argument("--source", choices=["head", "worktree"], default="head",
                    help="snapshot the checkout's HEAD (default) or HEAD plus uncommitted "
                         "edits to tracked files")
    args = ap.parse_args()

    cfg = json.loads((ROOT / "config" / "kernels.json").read_text())["kernels"]
    if args.kernels:
        cfg = [k for k in cfg if k["name"] in set(args.kernels)]

    out = args.out.resolve()
    src, binp, kdir = out / "src", out / "bin", out / "kernels"
    for d in (binp, kdir):
        d.mkdir(parents=True, exist_ok=True)

    prov = make_snapshot(args.zeonica.resolve(), src, args.source)
    prov["go"] = sh(["go", "version"]).strip()
    prov["host"] = {"node": platform.node(), "machine": platform.machine(),
                    "platform": platform.platform(), "cpu_count": os.cpu_count()}
    prov["timing_boundary"] = ("external monotonic elapsed time around the prebuilt "
                               "kernel binary process; tracing on (as configured by the "
                               "arch spec, needed for the aligned-window extraction)")
    prov["warmup"], prov["reps"] = args.warmup, args.reps

    for k in cfg:
        print(f"[build] {k['name']}", flush=True)
        # The snapshot is not a git checkout; commits are recorded in provenance.json.
        sh(["go", "build", "-buildvcs=false", "-o", str(binp / k["name"]), k["pkg"]], cwd=src)

    runs, summary = [], []
    for k in cfg:
        name = k["name"]
        env = dict(os.environ, **k["env"])
        cwd = src / k["cwd"]
        report, trace = src / k["report"], src / k["trace"]
        times = []
        for i in range(args.warmup + args.reps):
            for f in (report, trace):
                if f.exists():
                    f.unlink()
            t0 = time.monotonic()
            proc = subprocess.run([str(binp / name)], cwd=cwd, env=env, text=True,
                                  stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
            elapsed = time.monotonic() - t0
            (kdir / name).mkdir(exist_ok=True)
            (kdir / name / "stdout.log").write_text(proc.stdout)
            if proc.returncode != 0 or not report.exists():
                sys.exit(f"{name}: run failed (exit {proc.returncode}); see {kdir / name / 'stdout.log'}")
            rep = read_report(report)
            measured = i >= args.warmup
            runs.append({"kernel": name, "run": i, "measured": measured,
                         "elapsed_s": f"{elapsed:.6f}", **rep})
            if measured:
                times.append(elapsed)
            print(f"[run] {name} #{i} {'measured' if measured else 'warm-up'} "
                  f"cycles={rep['total_cycles']} passed={rep['passed']} {elapsed:.3f}s", flush=True)
        shutil.copy2(report, kdir / name / f"{name}.report.json")
        shutil.move(str(trace), kdir / name / f"{name}.json.log")
        summary.append({"kernel": name, **rep,
                        "median_elapsed_s": f"{statistics.median(times):.6f}",
                        "min_elapsed_s": f"{min(times):.6f}",
                        "max_elapsed_s": f"{max(times):.6f}"})

    for fname, rows in (("runs.csv", runs), ("summary.csv", summary)):
        with open(out / fname, "w", newline="") as f:
            w = csv.DictWriter(f, fieldnames=list(rows[0]))
            w.writeheader()
            w.writerows(rows)
    (out / "provenance.json").write_text(json.dumps(prov, indent=2) + "\n")

    bad = [r["kernel"] for r in summary if not r["passed"]]
    print(f"wrote {out}/summary.csv")
    if bad:
        sys.exit(f"correctness check failed for: {', '.join(bad)}")


if __name__ == "__main__":
    main()
