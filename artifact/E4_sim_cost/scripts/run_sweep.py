#!/usr/bin/env python3
"""Run the Fig. 7a-c simulation-cost sweeps on Zeonica.

The run happens in a clean source snapshot (git HEAD of the Zeonica checkout that
contains this artifact, without artifact/), so the working tree is never modified and
uncommitted edits never leak into the results.

Timing boundary: the host time of Driver.Run() inside the prebuilt runner
(test/testbench/sim_cost_fixed128), printed as run_elapsed_sec. Program loading and
model construction happen before the timer starts. Each case runs as its own process,
WARMUP unmeasured times and then REPS measured times; the median is reported. Cases run
one at a time.

Outputs (under --out):
  inputs/             generated programs and arch specs (checked against the paper's)
  reports/<case>/     Zeonica report of the last measured run
  runs.csv            one row per run (warm-up and measured)
  summary.csv         per-case median, in the schema of reference/paper_sweep_summary.csv
  provenance.json     commits, toolchain, host, settings
"""

import argparse
import csv
import json
import os
import platform
import re
import shutil
import statistics
import subprocess
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent
sys.path.insert(0, str(HERE))
import gen_inputs  # noqa: E402

ELAPSED_RE = re.compile(r"run_elapsed_sec=([0-9.]+)")
SUMMARY_FIELDS = ["experiment", "case", "die_size", "problem_size", "workload_tiles", "k_dim",
                  "run_elapsed_sec", "trace_timestamp_span_sec", "total_cycles", "total_events",
                  "mismatch_count"]


def sh(cmd, cwd=None):
    return subprocess.run(cmd, cwd=cwd, check=True, text=True, stdout=subprocess.PIPE,
                          stderr=subprocess.STDOUT).stdout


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
    prov = {"zeonica": git_info(zeonica), "source": source}
    subprocess.run(f"git -C '{zeonica}' archive HEAD -- . ':(exclude)artifact' | tar -x -C '{src}'",
                   shell=True, check=True)
    if source == "worktree":
        diff = sh(["git", "-C", str(zeonica), "diff", "--binary", "HEAD", "--", ".",
                   ":(exclude)artifact"])
        if diff.strip():
            subprocess.run(["git", "apply", "--whitespace=nowarn", "-"], input=diff, text=True,
                           cwd=src, check=True)
    elif prov["zeonica"]["dirty"]:
        print(f"WARNING: the checkout has uncommitted changes; the snapshot uses its HEAD "
              f"({prov['zeonica']['commit'][:10]}) only.")
    return prov


def build_runner(src: Path, binary: Path) -> None:
    binary.parent.mkdir(parents=True, exist_ok=True)
    env = {**os.environ, "GOFLAGS": "-buildvcs=false"}
    subprocess.run(["go", "build", "-o", str(binary), "./test/testbench/sim_cost_fixed128"],
                   cwd=src, env=env, check=True)


def run_once(binary: Path, run_dir: Path, case: str, program: Path, arch: Path, n: int) -> dict:
    if run_dir.exists():
        shutil.rmtree(run_dir)
    run_dir.mkdir(parents=True)
    env = {**os.environ,
           "ZEONICA_PROGRAM_YAML": str(program),
           "ZEONICA_ARCH_SPEC": str(arch),
           "ZEONICA_ACTIVE_SIZE": str(n),
           "ZEONICA_K_DIM": str(n),
           "ZEONICA_CASE_NAME": case}
    proc = subprocess.run([str(binary)], cwd=run_dir, env=env, text=True, capture_output=True)
    (run_dir / "stdout.log").write_text(proc.stdout + proc.stderr)
    if proc.returncode != 0:
        sys.exit(f"{case}: runner failed (exit {proc.returncode}), see {run_dir / 'stdout.log'}")
    m = ELAPSED_RE.search(proc.stdout)
    if m is None:
        sys.exit(f"{case}: no run_elapsed_sec in the runner output")
    report = json.loads((run_dir / f"{case}.report.json").read_text())
    return {"run_elapsed_sec": float(m.group(1)),
            "trace_timestamp_span_sec": report["wallClockDurationSec"],
            "total_cycles": report["totalCycles"],
            "total_events": report["totalEvents"],
            "mismatch_count": report["mismatchCount"]}


def main():
    ap = argparse.ArgumentParser(description=__doc__,
                                 formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--zeonica", type=Path, default=ROOT.parent.parent,
                    help="Zeonica git checkout (default: the repository containing this artifact)")
    ap.add_argument("--out", type=Path, default=ROOT / "results" / "zeonica_run")
    ap.add_argument("--warmup", type=int, default=1, help="unmeasured runs per case")
    ap.add_argument("--reps", type=int, default=3, help="measured runs per case")
    ap.add_argument("--source", choices=["head", "worktree"], default="head",
                    help="head: the checkout's git HEAD; worktree: HEAD plus uncommitted edits")
    args = ap.parse_args()
    if args.reps < 1:
        sys.exit("--reps must be at least 1")

    cfg = json.loads((ROOT / "config" / "sweep.json").read_text())
    out = args.out.resolve()
    out.mkdir(parents=True, exist_ok=True)
    src, binary, inputs = out / "src", out / "bin" / "sim_cost_runner", out / "inputs"

    prov = make_snapshot(args.zeonica.resolve(), src, args.source)
    prov["inputs"] = gen_inputs.generate(src / "test/testbench/sim_cost_fixed128/arch_spec.yaml",
                                         inputs)
    build_runner(src, binary)

    cases = []  # (experiments, case, fabric, n)
    wf = cfg["workload"]["fabric"]
    for n in cfg["workload"]["sizes"]:
        cases.append((["absolute_time", "workload_scaling"],
                      f"workload_scaling_d{wf}_p{n}_k{n}", wf, n))
    p = cfg["idle_fabric"]["problem_size"]
    for d in cfg["idle_fabric"]["fabrics"]:
        cases.append((["strong_scaling"], f"strong_scaling_d{d}_p{p}_k{p}", d, p))

    runs, summary = [], []
    for experiments, case, d, n in cases:
        measured = []
        for i in range(args.warmup + args.reps):
            r = run_once(binary, out / "reports" / case, case, inputs / f"gemm_p{n}.yaml",
                         inputs / f"arch_spec_d{d}.yaml", n)
            kind = "warmup" if i < args.warmup else "measured"
            runs.append({"case": case, "run": i, "kind": kind, **r})
            if kind == "measured":
                measured.append(r)
        last = measured[-1]
        if any((m["total_cycles"], m["total_events"]) != (last["total_cycles"], last["total_events"])
               for m in measured):
            sys.exit(f"{case}: cycles or events differ between runs")
        med = statistics.median(m["run_elapsed_sec"] for m in measured)
        row = {"case": case, "die_size": d, "problem_size": n, "workload_tiles": n * n, "k_dim": n,
               "run_elapsed_sec": med,
               "trace_timestamp_span_sec": statistics.median(
                   m["trace_timestamp_span_sec"] for m in measured),
               "total_cycles": last["total_cycles"], "total_events": last["total_events"],
               "mismatch_count": max(m["mismatch_count"] for m in measured)}
        for e in experiments:
            summary.append({"experiment": e, **row})
        print(f"{case}: median Driver.Run {med * 1000:.3f} ms over {args.reps} runs, "
              f"{row['total_cycles']} cycles, mismatches {row['mismatch_count']}", flush=True)

    with (out / "runs.csv").open("w", newline="") as f:
        w = csv.DictWriter(f, fieldnames=list(runs[0]))
        w.writeheader()
        w.writerows(runs)
    # Same row order as the paper's sweep summary.
    order = ["absolute_time", "workload_scaling", "strong_scaling"]
    summary.sort(key=lambda r: (r["experiment"] == "strong_scaling",
                                r["problem_size"] if r["experiment"] != "strong_scaling"
                                else r["die_size"], order.index(r["experiment"])))
    with (out / "summary.csv").open("w", newline="") as f:
        w = csv.DictWriter(f, fieldnames=SUMMARY_FIELDS)
        w.writeheader()
        w.writerows(summary)

    prov.update({
        "go": sh(["go", "version"]).strip().splitlines()[-1],
        "host": {"node": platform.node(), "machine": platform.machine(),
                 "platform": platform.platform(), "cpu_count": os.cpu_count()},
        "timing_boundary": "host time of Driver.Run() inside the prebuilt runner; one process "
                           "per run; median of the measured runs",
        "warmup": args.warmup, "reps": args.reps,
    })
    (out / "provenance.json").write_text(json.dumps(prov, indent=2) + "\n")


if __name__ == "__main__":
    main()
