#!/usr/bin/env python3
"""Generate vertical Zeonica/OpenCGRA comparison bar charts from CSV."""

import argparse
import csv
from pathlib import Path
from typing import Optional

import matplotlib as mpl
import matplotlib.pyplot as plt
import matplotlib.ticker as mticker
import numpy as np

LEGEND_FONTSIZE = 10.0

# Match the reference comparison style while using installed serif fonts.
mpl.rcParams.update(
    {
        "font.family": "DejaVu Serif",
        "mathtext.fontset": "dejavuserif",
        "font.size": LEGEND_FONTSIZE,
        "axes.labelsize": LEGEND_FONTSIZE,
        "xtick.labelsize": LEGEND_FONTSIZE,
        "ytick.labelsize": LEGEND_FONTSIZE,
        "legend.fontsize": LEGEND_FONTSIZE,
        "figure.dpi": 300,
        "savefig.dpi": 300,
        "pdf.fonttype": 42,
        "axes.linewidth": 0.5,
        "grid.linewidth": 0.4,
        "grid.alpha": 0.5,
        "grid.color": "#cccccc",
        "grid.linestyle": ":",
        "lines.linewidth": 1.6,
        "lines.markersize": 5,
        "xtick.major.width": 0.5,
        "ytick.major.width": 0.5,
        "xtick.direction": "out",
        "ytick.direction": "out",
        "xtick.major.size": 3,
        "ytick.major.size": 3,
        "axes.spines.top": True,
        "axes.spines.right": True,
        "savefig.bbox": "tight",
        "savefig.pad_inches": 0.005,
    }
)

ZEONICA_COLOR = "#1D9E75"  # teal
OPENCGRA_COLOR = "#BA7517"  # amber
FIGSIZE_IN = (5.15, 1.55)
BAR_WIDTH = 0.19
GROUP_STEP = 0.90
SUMMARY_TEXT_Y = 0.94
SUMMARY_FONTSIZE = 10.0
AXES_ADJUST = {"left": 0.15, "right": 0.985, "bottom": 0.24, "top": 0.82}
LEGEND_Y = 1.35


SKIP_KERNELS = {"sad"}
KERNEL_ORDER = (
    "fir",
    "gemm",
    "gemv",
    "axpy",
    "bicg",
    "spmv",
    "relu",
    "conv",
    "histogram",
)
KERNEL_ORDER_INDEX = {kernel: index for index, kernel in enumerate(KERNEL_ORDER)}


def read_rows(csv_path: Path):
    rows = []
    with csv_path.open("r", newline="", encoding="utf-8") as f:
        reader = csv.DictReader(f)
        required = {
            "kernel",
            "zeonica_aligned cycle",
            "OpenCGRA_aligned cycle",
            "zeonica_sim_time_s",
            "opencgra_sim_time_s",
        }
        if not required.issubset(set(reader.fieldnames or [])):
            missing = sorted(required - set(reader.fieldnames or []))
            raise ValueError(f"Missing CSV columns: {', '.join(missing)}")
        for row in reader:
            kernel = (row.get("kernel") or "").strip()
            if not kernel:
                continue
            if kernel.lower() in SKIP_KERNELS:
                continue
            z_aligned = (row.get("zeonica_aligned cycle") or "").strip()
            o_aligned = (row.get("OpenCGRA_aligned cycle") or "").strip()
            if not z_aligned or not o_aligned or o_aligned.lower() == "deadlock":
                continue
            rows.append(
                {
                    "kernel": kernel,
                    "zeonica_cycle": float(z_aligned),
                    "opencgra_cycle": float(o_aligned),
                    "zeonica_sim_time_s": float(row["zeonica_sim_time_s"] or 0),
                    "opencgra_sim_time_s": float(row["opencgra_sim_time_s"] or 0),
                }
            )
    if not rows:
        raise ValueError("No data rows in CSV.")
    rows.sort(
        key=lambda r: (
            KERNEL_ORDER_INDEX.get(r["kernel"].strip().lower(), len(KERNEL_ORDER)),
            r["kernel"].strip().lower(),
        )
    )
    return rows


def style_axes(ax: mpl.axes.Axes, ylabel: str):
    ax.set_ylabel(ylabel, labelpad=4)
    ax.grid(True, which="major", axis="y")
    spine_color = "#888888"
    for side in ("bottom", "left", "top", "right"):
        sp = ax.spines[side]
        sp.set_visible(True)
        sp.set_color(spine_color)
        sp.set_linewidth(mpl.rcParams["axes.linewidth"])
    ax.tick_params(axis="x", which="major", bottom=True, top=False, colors="#555555")
    ax.tick_params(axis="y", which="major", left=True, right=False, colors="#555555")
    ax.yaxis.label.set_color("#444444")


def cycle_mape_percent(zeonica_cycles, opencgra_cycles) -> float:
    rel_errors = []
    for z, o in zip(zeonica_cycles, opencgra_cycles):
        if o == 0:
            continue
        rel_errors.append(abs(z - o) / o)
    if not rel_errors:
        return 0.0
    return (sum(rel_errors) / len(rel_errors)) * 100.0


def average_speedup_ratio(zeonica_times, opencgra_times) -> float:
    ratios = []
    for z, o in zip(zeonica_times, opencgra_times):
        if z == 0:
            continue
        ratios.append(o / z)
    if not ratios:
        return 0.0
    return sum(ratios) / len(ratios)


def draw_vertical_grouped(
    kernels,
    zeonica_vals,
    opencgra_vals,
    ylabel: str,
    out_base: Path,
    dpi: int = 300,
    summary_text: str = "",
    summary_y: Optional[float] = None,
    *,
    sim_time_log_scale: bool = False,
    cycle_log_scale: bool = False,
    cycles_div_1e3: bool = False,
):
    x = np.arange(len(kernels)) * GROUP_STEP
    width = BAR_WIDTH
    fig, ax = plt.subplots(1, 1, figsize=FIGSIZE_IN)

    z = np.asarray(zeonica_vals, dtype=float)
    o = np.asarray(opencgra_vals, dtype=float)
    if cycles_div_1e3:
        z = z / 1000.0
        o = o / 1000.0
        ylabel = r"Cycles ($\times 10^3$)"
    if sim_time_log_scale or cycle_log_scale:
        floor = 1e-12
        z = np.maximum(z, floor)
        o = np.maximum(o, floor)

    ax.bar(
        x - width / 2.0,
        z,
        width=width,
        color=ZEONICA_COLOR,
        edgecolor="none",
        label="Zeonica",
        zorder=3,
    )
    ax.bar(
        x + width / 2.0,
        o,
        width=width,
        color=OPENCGRA_COLOR,
        edgecolor="none",
        label="OpenCGRA",
        zorder=3,
    )

    style_axes(ax, ylabel=ylabel)
    ax.set_xticks(x)
    ax.set_xticklabels(kernels, rotation=20, ha="center")
    ax.tick_params(axis="x", which="major", pad=0.8)

    y_max = max(float(np.max(z)), float(np.max(o)))
    y_min = min(float(np.min(z)), float(np.min(o)))
    if sim_time_log_scale or cycle_log_scale:
        ax.set_yscale("log")
        lower_margin = 0.3 if sim_time_log_scale else 0.6
        ax.set_ylim(y_min * lower_margin, y_max * 1.55)
    elif cycles_div_1e3:
        if y_max > 20.0:
            major_step = 5.0
        elif y_max > 10.0:
            major_step = 2.0
        else:
            major_step = 0.5
        top = float(np.ceil(y_max * 1.15 / major_step) * major_step)
        ax.set_ylim(0.0, max(top, major_step))
        ax.yaxis.set_major_locator(mticker.MultipleLocator(major_step))
        ax.yaxis.set_minor_locator(mticker.NullLocator())
    else:
        ax.set_ylim(0, y_max * 1.02)

    ax.legend(
        loc="upper center",
        bbox_to_anchor=(0.5, LEGEND_Y),
        bbox_transform=ax.transAxes,
        ncol=2,
        frameon=False,
        handlelength=1.35,
        borderpad=0.4,
        labelspacing=0.2,
        handletextpad=0.4,
        columnspacing=1.0,
        fontsize=LEGEND_FONTSIZE,
    )

    # 固定布局，避免不同 y 轴刻度文本导致两张图的坐标区高度不一致
    fig.subplots_adjust(**AXES_ADJUST)

    if summary_text:
        y_summary = summary_y if summary_y is not None else SUMMARY_TEXT_Y
        ax.text(
            0.02,
            y_summary,
            summary_text,
            transform=ax.transAxes,
            ha="left",
            va="top",
            fontsize=SUMMARY_FONTSIZE,
            fontstyle="normal",
            color="#333333",
            zorder=10,
        )
    for ext in (".png", ".pdf"):
        out = out_base.with_suffix(ext)
        fig.savefig(out, dpi=dpi if ext == ".png" else None)
        print(f"Saved: {out}")
    plt.close(fig)


def main():
    parser = argparse.ArgumentParser(description="Generate RTL comparison bar charts.")
    parser.add_argument(
        "--input",
        type=Path,
        default=Path(__file__).with_name("data.csv"),
        help="Path to input CSV file.",
    )
    parser.add_argument(
        "--output-dir",
        type=Path,
        default=Path(__file__).parent,
        help="Directory to write output figures.",
    )
    parser.add_argument("--dpi", type=int, default=300, help="PNG export DPI.")
    args = parser.parse_args()

    rows = read_rows(args.input)
    kernels = [r["kernel"] for r in rows]
    zeonica_cycle = [r["zeonica_cycle"] for r in rows]
    opencgra_cycle = [r["opencgra_cycle"] for r in rows]
    zeonica_time = [r["zeonica_sim_time_s"] for r in rows]
    opencgra_time = [r["opencgra_sim_time_s"] for r in rows]
    cycle_mape = cycle_mape_percent(zeonica_cycle, opencgra_cycle)
    avg_speedup = average_speedup_ratio(zeonica_time, opencgra_time)

    args.output_dir.mkdir(parents=True, exist_ok=True)

    draw_vertical_grouped(
        kernels=kernels,
        zeonica_vals=zeonica_cycle,
        opencgra_vals=opencgra_cycle,
        ylabel="Cycles",
        out_base=args.output_dir / "rtl_cycle_comparison",
        dpi=args.dpi,
        summary_text=f"MAPE = {cycle_mape:.2f}%",
        cycle_log_scale=True,
    )

    draw_vertical_grouped(
        kernels=kernels,
        zeonica_vals=zeonica_time,
        opencgra_vals=opencgra_time,
        ylabel="Simulation time (s)",
        out_base=args.output_dir / "rtl_sim_time_comparison",
        dpi=args.dpi,
        sim_time_log_scale=True,
    )


if __name__ == "__main__":
    main()
