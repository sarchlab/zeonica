#!/usr/bin/env python3
"""Generate the Fig. 7 sweep inputs and check them against the paper's inputs.

Programs: the output-stationary N x N GEMM in E-IR YAML. Every active PE
(x, y), 0 <= x, y < N, forwards A east and B north (except on the last column
and row), accumulates A*B into $2 with MUL_ADD at time step 0, and stores $2 to
address 0 at time step 1 (II = 2).

Architecture specs: the runner's 128 x 128 spec with rows/columns set to D.

Every generated file must match the SHA-256 recorded in config/sweep.json,
which is the hash of the file used for the paper's sweep.
"""

import argparse
import hashlib
import json
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent


def _op(opcode, srcs, dsts, t):
    out = [f'                - opcode: "{opcode}"',
           '                  id: 0',
           f'                  time_step: {t}',
           '                  invalid_iterations: 0',
           '                  src_operands:']
    for s in srcs:
        out += [f'                    - operand: "{s}"', '                      color: "RED"']
    if dsts:
        out.append('                  dst_operands:')
        for d in dsts:
            out += [f'                    - operand: "{d}"', '                      color: "RED"']
    return out


def gemm_program(n: int) -> str:
    lines = ['array_config:', f'  columns: {n}', f'  rows: {n}', '  compiled_ii: 2', '  cores:']
    core = 0
    for y in range(n):
        for x in range(n):
            lines += [f'    - column: {x}', f'      row: {y}', f'      core_id: "{core}"',
                      '      entries:', '        - entry_id: "entry0"', '          instructions:',
                      '            - index_per_ii: 0', '              operations:']
            if x < n - 1:
                lines += _op("DATA_MOV", ["WEST"], ["EAST"], 0)
            if y < n - 1:
                lines += _op("DATA_MOV", ["SOUTH"], ["NORTH"], 0)
            lines += _op("MUL_ADD", ["WEST", "SOUTH", "$2"], ["$2"], 0)
            lines += ['            - index_per_ii: 1', '              operations:']
            lines += _op("STORE", ["$2", "0"], [], 1)
            core += 1
    return "\n".join(lines) + "\n"


def arch_spec(base: str, d: int) -> str:
    old = "  rows: 128\n  columns: 128"
    if old not in base:
        sys.exit("base arch spec does not define a 128 x 128 CGRA")
    return base.replace(old, f"  rows: {d}\n  columns: {d}", 1)


def sha256(text: str) -> str:
    return hashlib.sha256(text.encode()).hexdigest()


def generate(base_arch: Path, out: Path) -> dict:
    cfg = json.loads((ROOT / "config" / "sweep.json").read_text())
    out.mkdir(parents=True, exist_ok=True)
    base = base_arch.read_text()
    bad = []
    sizes = sorted(set(cfg["workload"]["sizes"]) | {cfg["idle_fabric"]["problem_size"]})
    for n in sizes:
        text = gemm_program(n)
        (out / f"gemm_p{n}.yaml").write_text(text)
        if sha256(text) != cfg["program_sha256"][str(n)]:
            bad.append(f"gemm_p{n}.yaml")
    fabrics = sorted(set(cfg["idle_fabric"]["fabrics"]) | {cfg["workload"]["fabric"]})
    for d in fabrics:
        text = arch_spec(base, d)
        (out / f"arch_spec_d{d}.yaml").write_text(text)
        if sha256(text) != cfg["arch_spec_sha256"][str(d)]:
            bad.append(f"arch_spec_d{d}.yaml")
    if bad:
        sys.exit("generated inputs differ from the paper's inputs: " + ", ".join(bad))
    print(f"inputs: {len(sizes)} programs and {len(fabrics)} arch specs match the paper's inputs")
    return {"programs": sizes, "fabrics": fabrics, "identical_to_paper_inputs": True}


def main():
    ap = argparse.ArgumentParser(description=__doc__,
                                 formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--base-arch", type=Path,
                    default=ROOT.parent.parent / "test/testbench/sim_cost_fixed128/arch_spec.yaml")
    ap.add_argument("--out", type=Path, required=True)
    args = ap.parse_args()
    generate(args.base_arch, args.out)


if __name__ == "__main__":
    main()
