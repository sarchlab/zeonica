#!/usr/bin/env python3
"""Plot Fig. 7a-c from a sweep summary (reference/paper_sweep_summary.csv or a rerun).

Writes fig7abc (the three panels side by side, as in the paper) and one file per panel:
fig7a_absolute_wall_clock, fig7b_idle_fabric, fig7c_active_work (.pdf and .png).
The plotting code is the script that produced the paper's figure; only the
input and output paths are parameterized."""

from __future__ import annotations

import argparse
import csv
import statistics
from pathlib import Path

import matplotlib as mpl
import matplotlib.pyplot as plt
import numpy as np



GREEN = "#1D9E75"
AMBER = "#BA7517"
RED = "#E64B4B"
GRID = "#D2D2D2"
TEXT = "#333333"


def configure_style() -> None:
    mpl.rcParams.update(
        {
            "font.family": "DejaVu Serif",
            "mathtext.fontset": "dejavuserif",
            "font.size": 9.0,
            "axes.labelsize": 9.0,
            "xtick.labelsize": 8.0,
            "ytick.labelsize": 8.0,
            "legend.fontsize": 8.0,
            "axes.linewidth": 0.55,
            "grid.linewidth": 0.4,
            "grid.alpha": 0.65,
            "grid.color": GRID,
            "grid.linestyle": ":",
            "lines.linewidth": 1.35,
            "lines.markersize": 3.2,
            "xtick.major.width": 0.5,
            "ytick.major.width": 0.5,
            "xtick.major.size": 2.5,
            "ytick.major.size": 2.5,
            "xtick.direction": "out",
            "ytick.direction": "out",
            "savefig.dpi": 300,
            "savefig.bbox": "tight",
            "savefig.pad_inches": 0.025,
        }
    )


def read_rows(summary_csv: Path) -> list[dict[str, float | str]]:
    rows: list[dict[str, float | str]] = []
    with summary_csv.open(newline="", encoding="utf-8") as f:
        for row in csv.DictReader(f):
            converted: dict[str, float | str] = {}
            for key, value in row.items():
                if key in {"experiment", "case"}:
                    converted[key] = value
                else:
                    converted[key] = float(value)
            rows.append(converted)
    return rows


def subset(rows: list[dict[str, float | str]], experiment: str) -> list[dict[str, float | str]]:
    out = [row for row in rows if row["experiment"] == experiment]
    if experiment == "strong_scaling":
        return sorted(out, key=lambda row: float(row["die_size"]))
    return sorted(out, key=lambda row: float(row["problem_size"]))


def style_axis(ax: plt.Axes) -> None:
    ax.grid(True, which="major", axis="both")
    for spine in ax.spines.values():
        spine.set_visible(True)
        spine.set_linewidth(0.55)
        spine.set_color("#777777")
    ax.tick_params(colors="#555555", pad=1.8)


def annotate(ax: plt.Axes, x: float, y: float, text: str, dx: float = 0.0, dy: float = 0.0) -> None:
    ax.annotate(
        text,
        xy=(x, y),
        xytext=(dx, dy),
        textcoords="offset points",
        fontsize=8.0,
        color=TEXT,
        ha="left",
        va="bottom",
    )


def scientific_ms(value: float) -> str:
    exponent = int(np.floor(np.log10(value)))
    mantissa = value / 10**exponent
    return rf"${mantissa:.2f} \times 10^{{{exponent}}}$ ms"


def plot_absolute(
    ax: plt.Axes,
    rows: list[dict[str, float | str]],
    color: str,
    marker: str,
    *,
    annotate_start: bool = True,
) -> None:
    x = np.array([float(row["problem_size"]) for row in rows])
    y = np.array([float(row["run_elapsed_sec"]) for row in rows]) * 1000.0
    ax.plot(x, y, marker=marker, color=color)
    ax.fill_between(x, y, color=color, alpha=0.12)
    ax.set_xlabel("Problem size (N)", labelpad=2)
    ax.set_ylabel("Time (ms)", labelpad=2)
    ax.set_xlim(0, 134)
    ax.set_yscale("log")
    ax.set_ylim(min(y) * 0.65, max(y) * 1.8)
    if annotate_start:
        annotate(ax, x[0], y[0], f"N={x[0]:.0f}\n{y[0]:.1f} ms", dx=2, dy=4)
    annotate(ax, x[-1], y[-1], f"N={x[-1]:.0f}\n{scientific_ms(y[-1])}", dx=-82, dy=-18)
    style_axis(ax)


def plot_strong(ax: plt.Axes, rows: list[dict[str, float | str]]) -> None:
    x = np.array([float(row["die_size"]) for row in rows])
    y = np.array([float(row["run_elapsed_sec"]) for row in rows]) * 1000.0
    median_y = float(np.median(y))
    cv_pct = statistics.stdev(y) / float(np.mean(y)) * 100.0
    ax.plot(x, y, marker="s", color=AMBER, linestyle="--")
    ax.fill_between(x, y, color=AMBER, alpha=0.12)
    ax.axhline(median_y, color=AMBER, linestyle=":", linewidth=0.9, label="Median")
    ax.set_xlabel("CGRA array size (N)", labelpad=2)
    ax.set_ylabel("Time (ms)", labelpad=2)
    ax.set_xlim(0, 134)
    ax.set_yscale("log")
    ax.set_ylim(min(y) * 0.65, max(y) * 2.1)
    ax.set_yticks([2.0, 3.0, 4.0, 6.0, 8.0])
    ax.set_yticklabels(["2", "3", "4", "6", "8"])
    ax.text(
        0.97,
        0.955,
        "min={:.1f} ms\nmedian={:.1f} ms\nmax={:.1f} ms\nCV={:.1f}%".format(
            float(np.min(y)), median_y, float(np.max(y)), cv_pct
        ),
        transform=ax.transAxes,
        ha="right",
        va="top",
        fontsize=7.3,
        color=TEXT,
    )
    ax.text(0.03, 0.95, "Host execution\nlog scale", transform=ax.transAxes,
            ha="left", va="top", fontsize=7.2, color=TEXT)
    style_axis(ax)


def save_figure(fig: plt.Figure, base: Path) -> None:
    for suffix in (".pdf", ".png"):
        fig.savefig(base.with_suffix(suffix), metadata={"CreationDate": None} if suffix == ".pdf" else None)
    print(f"Saved: {base}.{{pdf,png}}")


def main() -> None:
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--summary", type=Path, required=True)
    ap.add_argument("--out-dir", type=Path, required=True)
    args = ap.parse_args()
    args.out_dir.mkdir(parents=True, exist_ok=True)

    configure_style()
    rows = read_rows(args.summary)
    absolute = subset(rows, "absolute_time")
    strong = subset(rows, "strong_scaling")
    workload = subset(rows, "workload_scaling")

    fig, axes = plt.subplots(1, 3, figsize=(7.08, 1.9), constrained_layout=True)
    plot_absolute(axes[0], absolute, GREEN, "o")
    plot_strong(axes[1], strong)
    plot_absolute(axes[2], workload, RED, "^", annotate_start=False)
    axes[2].lines[0].set_linestyle("-.")
    save_figure(fig, args.out_dir / "fig7abc")
    plt.close(fig)

    panels = [
        ("fig7a_absolute_wall_clock", absolute, GREEN, "o", True),
        ("fig7c_active_work", workload, RED, "^", False),
    ]
    for name, panel_rows, color, marker, start in panels:
        fig, ax = plt.subplots(figsize=(2.8, 1.65), constrained_layout=True)
        plot_absolute(ax, panel_rows, color, marker, annotate_start=start)
        if not start:
            ax.lines[0].set_linestyle("-.")
        save_figure(fig, args.out_dir / name)
        plt.close(fig)

    fig, ax = plt.subplots(figsize=(2.8, 1.65), constrained_layout=True)
    plot_strong(ax, strong)
    save_figure(fig, args.out_dir / "fig7b_idle_fabric")
    plt.close(fig)


if __name__ == "__main__":
    main()
