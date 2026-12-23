#!/usr/bin/env python3
"""Aggregate pgwire-bench JSON outputs into Markdown tables with Rejected % and CV%."""

import glob
import json
import math
import os
import sys
from collections import defaultdict


def stats(vals):
    if not vals:
        return 0.0, 0.0, 0.0
    m = sum(vals) / len(vals)
    if len(vals) == 1:
        return m, 0.0, 0.0
    var = sum((v - m) ** 2 for v in vals) / (len(vals) - 1)
    sd = math.sqrt(var)
    cv = (sd / m * 100.0) if m > 0 else 0.0
    return m, sd, cv


def main():
    paths = []
    for arg in sys.argv[1:]:
        paths.extend(sorted(glob.glob(arg)))
    if not paths:
        print("usage: summarize_sweep.py <json-or-glob>...", file=sys.stderr)
        sys.exit(2)

    groups = defaultdict(list)
    for p in paths:
        with open(p, encoding="utf-8") as f:
            d = json.load(f)
        key = (
            d["label"],
            d["concurrency"],
            d["num_accounts"],
            d["zipf"],
            d.get("warmup_secs"),
            d.get("test_secs"),
        )
        groups[key].append((os.path.basename(p), d))

    print("| Label | c | Accounts | Zipf | Warmup/Test (s) | Runs | TPS (mean ± sd, CV%) | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Balance OK |")
    print("|---|---:|---:|---:|---|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---|")
    exact_notes = []
    for key in sorted(groups.keys(), key=lambda k: (k[0], k[1], k[2], k[3], k[4] or 0, k[5] or 0)):
        label, c, naccts, zipf, warmup_s, test_s = key
        items = groups[key]
        runs = len(items)
        tps_m, tps_sd, tps_cv = stats([x[1]["tps"] for x in items])
        total_comp = sum(x[1]["completed"] for x in items)
        total_rej = sum(x[1]["rejected"] for x in items)
        comp_m = total_comp / runs
        rej_m = total_rej / runs
        fail_m = sum(x[1]["failed"] for x in items) / runs
        c40001_vals = [
            x[1]["conflict_40001"]
            for x in items
            if "conflict_40001" in x[1] and x[1]["conflict_40001"] is not None
        ]
        if not c40001_vals:
            c40001_str = "N/A"
        else:
            c40001_total = sum(c40001_vals)
            c40001_m = c40001_total / len(c40001_vals)
            if c40001_total == 0:
                c40001_str = "0"
            elif c40001_m.is_integer():
                c40001_str = f"{c40001_m:,.0f}"
            else:
                c40001_str = f"{c40001_m:,.2f}"
            if len(c40001_vals) < runs:
                c40001_str = f"{c40001_str} ({len(c40001_vals)}/{runs})"
        denom = total_comp + total_rej
        rp = (total_rej / denom * 100.0) if denom > 0 else 0.0
        wt_str = f"{warmup_s if warmup_s is not None else '?'}/{test_s if test_s is not None else '?'}"
        exact_notes.append(f"{label} c={c} n={naccts} z={zipf} w/t={wt_str}s: {rp:.4f}%")
        p50 = sum(x[1]["latency_p50_us"] for x in items) / runs / 1000.0
        p99 = sum(x[1]["latency_p99_us"] for x in items) / runs / 1000.0
        p999 = sum(x[1]["latency_p999_us"] for x in items) / runs / 1000.0
        ok = all(x[1]["balance_verified"] for x in items)
        tps_str = f"{tps_m:,.1f}" if runs == 1 else f"{tps_m:,.1f} ± {tps_sd:,.1f} ({tps_cv:.1f}%)"
        print(
            f"| `{label}` | {c} | {naccts:,} | {zipf} | {wt_str} | {runs} | {tps_str} | {comp_m:,.0f} | {rej_m:,.0f} | {rp:.2f}% | "
            f"{fail_m:,.0f} | {c40001_str} | {p50:.2f} | {p99:.2f} | {p999:.2f} | {'✅' if ok else '❌'} |"
        )
    print()
    print("> Note: Rejected % is calculated as `sum(Rejected) / (sum(Completed) + sum(Rejected))` (rounded to two decimal places; exact values: " + ", ".join(exact_notes) + "). `40001` shows `N/A` when absent in legacy JSON, `(k/n)` when partially present, and two decimals for non-integer non-zero means.")


if __name__ == "__main__":
    main()
