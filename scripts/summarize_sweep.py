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
        with open(p) as f:
            d = json.load(f)
        key = (d["label"], d["concurrency"], d["num_accounts"], d["zipf"])
        groups[key].append((os.path.basename(p), d))

    print("| Label | c | Runs | TPS (mean ± sd, CV%) | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Balance OK |")
    print("|---|---:|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---|")
    exact_notes = []
    for key in sorted(groups.keys(), key=lambda k: (k[0], k[1])):
        label, c, naccts, zipf = key
        items = groups[key]
        runs = len(items)
        tps_m, tps_sd, tps_cv = stats([x[1]["tps"] for x in items])
        comp_m = sum(x[1]["completed"] for x in items) / runs
        rej_m = sum(x[1]["rejected"] for x in items) / runs
        fail_m = sum(x[1]["failed"] for x in items) / runs
        c40001_m = sum(x[1].get("conflict_40001", 0) for x in items) / runs
        rej_pct_vals = [
            (x[1]["rejected"] / (x[1]["completed"] + x[1]["rejected"]) * 100.0)
            if (x[1]["completed"] + x[1]["rejected"]) > 0
            else 0.0
            for x in items
        ]
        rp = sum(rej_pct_vals) / runs
        exact_notes.append(f"{label} c={c}: {rp:.4f}%")
        p50 = sum(x[1]["latency_p50_us"] for x in items) / runs / 1000.0
        p99 = sum(x[1]["latency_p99_us"] for x in items) / runs / 1000.0
        p999 = sum(x[1]["latency_p999_us"] for x in items) / runs / 1000.0
        ok = all(x[1]["balance_verified"] for x in items)
        tps_str = f"{tps_m:,.1f}" if runs == 1 else f"{tps_m:,.1f} ± {tps_sd:,.1f} ({tps_cv:.1f}%)"
        print(
            f"| `{label}` | {c} | {runs} | {tps_str} | {comp_m:,.0f} | {rej_m:,.0f} | {rp:.2f}% | "
            f"{fail_m:,.0f} | {c40001_m:,.0f} | {p50:.2f} | {p99:.2f} | {p999:.2f} | {'✅' if ok else '❌'} |"
        )
    print()
    print("> Note: Rejected % is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: " + ", ".join(exact_notes) + ").")


if __name__ == "__main__":
    main()
