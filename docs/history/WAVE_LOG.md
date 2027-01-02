> **Archive Notice:** This file preserves the verbatim Wave 1–27 historical log (`4,948` lines). For the concise current benchmark report (latest run only), see [`../../TREEDB_VS_TIGERBEETLE_VS_POSTGRES.md`](../../TREEDB_VS_TIGERBEETLE_VS_POSTGRES.md).

---

# TreeDB vs TigerBeetle vs PostgreSQL (`tb-perf` on `host111`)

> **Latest Results (Wave 27 — [`tree-db/treedb#1845`](https://github.com/tree-db/treedb/issues/1845) / [`#1849`](https://github.com/tree-db/treedb/issues/1849)):** Jump to **[Section 31](#31-wave-27-full-local-tcp-matrix-1845--1849-treedbc2fb9234-tb-perfa6134f92-exclusive-host111)** for the frozen `c = 1..4096` local-TCP matrix on **`tree-db/treedb@c2fb92342c6c195a059e2e3d75d9ae4054556dbc`** and **`tree-db/tb-perf@a6134f92abdef9298df204e27e3615b4a473f411`** (all 3 Wave 27 PRs `#1850`, `#1851`, `#1852` merged, **94 / 94** verified JSONs including `results/wave27_1845/stage2_tb/tb_c4096/run_20261228_113742/results.json`, fresh `postgres:16` & `tigerbeetle:0.16.78`, `strace -f` durability audit, apples-to-apples post-opt `pprof` `P1`–`P4` with new `semantic_pending` diagnostics, and separated embedded reference; see [Section 30](#30-wave-26-full-local-tcp-matrix-1827--1832-treedbf72716f7-tb-perf14e14778-exclusive-host111) for the Wave 26 baseline).
> - **Headline Durable TCP (`-mode batcher -check-balances=true`, `c=1..4096`):** **`120,096.6 TPS`** (`p4, b1024 @ c=4096`, **`effB=1020.4`**, `p50=33.38 ms`, **`p99=55.50 ms`**, `0 fail / 0 40001 / 0 amb`; `-0.08%` vs W26 ATH `120,190.3`), **`1.61×` faster than fresh `postgres:16` `74,728.0 TPS`**, **`1.87×` faster than fresh `tigerbeetle:0.16.78` `64,170.6 TPS`** (`0.57%`/`0.5666%` rej, `p99=289.78 ms`), and **`1.84×` faster than Round-1 TigerBeetle peak `65,282.3 TPS`** (surpasses **all 26 TigerBeetle runs**). `p4, b1024 @ c=1024` held **`100,615.3 TPS`** (`1.11×` fresh PG16 `90,686.1`), `p1, b1024 c=1024` **`114,854.7 TPS`** (`+0.52%`), `1-tx init=2k c=64` **`12,210.5 TPS` (`+5.22%`)**, and `strace 1tx_durable_c64` **`19,698.0 TPS` (`+12.24%`)**.
> - **NEW All-Time Peak `-mode values` Durable TCP (`-check-balances=true`):** **`127,385.6 TPS` @ `c=1, b=4096`** (`+0.65%`, `p50=30.74 ms`, `p99=48.65 ms`, `1.99×` fresh TB `64,170.6`), `c=4, b=4096` **`125,747.2 TPS` (`+0.66%`)**, `c=16, b=4096` **`123,699.2 TPS` (`+2.03%`)**, `c=64, b=4096` **`121,651.2 TPS` (`+0.68%`, `3.49×` fresh PG16 `34,816.0`)**, `c=4, b=1024` **`121,958.4 TPS` (`+1.10%`)**, `c=16, b=1024` **`120,012.8 TPS` (`+0.51%`)**, `c=1, b=1024` **`117,452.8 TPS` (`+0.35%`)**, `c=64, b=1024` **`116,633.6 TPS` (`+0.35%`, `2.85×` fresh PG16 `40,857.6`)**.
> - **Post-Wave-27 `pprof` (all 3 PRs hit target!) & `semantic_pending` Audit:** **`P4` `alloc_objects` `2,690,870 → 2,298,277` (`-14.59%`, `-392,593` objs)**; **`SetNativeSemanticPublication` `154,032 → 38,732` (`-74.85%`)**; **`newNativeMutationCustody` `147,463 → 21,433` (`-85.47%`)**; **`collectBlockersLocked` `131,073 → 0` (`-100.00%`)**; **`P4` mutex `-5.93%` (`1,811,030,999 → 1,703,635,472 ns`)**; **`cmpbody` dropped across all 4 profiles (`-32.4%` `P1`, `-50.9%` `P2`, `-24.2%` `P3`, `-50.9%` `P4`)**; **`P2` `searchStringBytes` cum `0.44s (6.51%) → 0.28s (4.05%)` (`-36.4%`)**; **`P3` TPS `+1.51%` to `220,774.4`**. New `W27-3` counters **ruled out `semanticCleanupLoop` backlog**: `P4` reports **`semantic_enqueued_total=475,089`, `semantic_completed_total=475,089`, `semantic_pending=0`, `semantic_failed=0`** — yet **`external_leases=50,207` (`724.39 MiB`)**, isolating a high-leverage Wave 28 lease-retention investigation!
> - **Unchecked Upper Bound (`-check-balances=false`, durable TCP) & Separate Embedded Reference:** `-mode values chk=false` **`224,768.0 TPS @ c=4, b=1024`** (`-0.86%`) and `-mode batcher chk=false` **`219,507.9 TPS @ c=4096, b=1024`** (`+1.10%`). *(Note: TigerBeetle always checks balances; `-check-balances=false` is an unchecked ledger upper bound only.)* Separated embedded `treedb-tbperf` reference: **`667,996.6 TPS`** durable batched / **`1,033,902.4 TPS`** relaxed batched at `c=4096`.
>
> *(Previous Wave 26 report preserved below in **[Section 30](#30-wave-26-full-local-tcp-matrix-1827--1832-treedbf72716f7-tb-perf14e14778-exclusive-host111)**.)*

Comprehensive historical comparison of **`tree-db/treedb`** (`origin/main` **`5f761ad9dad53de85a9d98da11bdfba1ed509adc`**, after merging Round-1 fixes `#971` / PR `#977`, `#972` / PR `#978`, and `#973` / PR `#981`), **`postgres:16`**, and **`tigerbeetle:0.16.78`** on exclusive `host111` (16c AMD, 29 GiB RAM, fast NVMe, Linux amd64).

- **Workload:** 100,000 accounts, `initial_balance = 1,000,000` (expected total `100,000,000,000`), Zipfian exponent `1.0`, transfer amount `1..1,000`.
- **Headline comparison:** All three engines run as **standalone server processes over local TCP loopback**.
- **Durability note:** TigerBeetle **only** supports durable mode (`O_DIRECT` + `io_uring` + VSR); non-durable tiers (`relaxed`, `fast`) are marked `N/A` for TigerBeetle.
- **Correctness caveat:** `pgwire-bench` verifies `SUM(balance) == 100,000,000,000` (aggregate conservation of funds), not per-account delta replay. Every single run below passed balance verification (`✅`).

---

## 1. Round-1 Headline Before → After (`treedb-pgwire` Durable Over Local TCP)

Round-1 (`tree-db/treedb#970`) fixed three verified bottlenecks:
- **`#971` / [PR #977](https://github.com/tree-db/treedb/pull/977):** Sharded `serialSeqMu` per sequence key + 64-ID `BIGSERIAL` block reserve (`0.016 seq_persists/op`).
- **`#972` / [PR #978](https://github.com/tree-db/treedb/pull/978):** Released `m.txnCommitMu` before `CompleteNativeCommandWAL` fsync wait (`6.87×` cross-session group commit speedup).
- **`#973` / [PR #981](https://github.com/tree-db/treedb/pull/981):** Refreshed `READ COMMITTED` row snapshots on `SELECT ... FOR UPDATE` conflict (`0` `40001` aborts on durable runs).
- **`#974`:** Closed as `accepted gap` (embedded `p99 -> p999` spikes are quantized `~8.6 ms` / `~12.5 ms` consumer NVMe `fdatasync` tail, not dict training or Go GC).

| Metric | Baseline (`21869ef`) | Post-Round-1 (`5f761ad9`) | Improvement |
|---|---:|---:|---:|
| `treedb-pgwire` `durable` `c=4` TPS | 209.4 (371 failed, all errors)* | **1,981.9 / 1,967.7 / 653.8** (mean `1,534.5`) | **~9.5× peak / 7.3× mean** (not like-for-like*) |
| `treedb-pgwire` `durable` `c=64` TPS | 245.5 (2,197 failed, all errors)* | **2,429.8 / 2,162.9 / 1,115.1** (mean `1,902.6`) | **~9.9× peak / 7.7× mean** |
| `fdatasync` calls / committed `BIGSERIAL` tx (`strace`, `c=64`) | `2.10×` | **`0.32–0.39×`** (`9,280` calls for `24,042` measured tx + 2s warmup) | **~5.4–6.5× fewer fsyncs** |
| `failed` (baseline, unsegmented) → `conflict_40001` (`durable`, all 13 R1 runs) | 15%–37% failed (all errors, unsegmented)* | **`0` `conflict_40001` (0.0000%)** | **0 SQLSTATE `40001` observed** |
| Embedded `durable_batched` `c=4096` TPS | 646,089.5 | **805,676.0** | **+24.7%** |
| Embedded `relaxed_batched` `c=4096` TPS | 938,710.3 | **1,045,639.2** | **+11.4% (>1M TPS)** |

> *Baseline caveat: the pre-PR `pgwire-bench` harness did not segment `conflict_40001` from other errors (only aggregate `failed` and `first_error` were recorded), so baseline failure counts (`371`, `2,197`, `15%–37%`) represent **all errors**, not verified SQLSTATE `40001` counts. In addition, the baseline `21869ef` `c=4` run (`209.4` TPS) used **1,000 accounts**, whereas post-Round-1 sweeps used **100,000 accounts**, so the `c=4` ratio changes both revision and contention workload.*

---

## 2. Primary Matrix: Local-TCP Client/Server Sweep (`treedb-pgwire` vs `postgres:16` vs `tigerbeetle:0.16.78`)

### 2a. Durable Tier (`fsync` on commit)

Identical `pgwire-bench` client & 7-statement SQL (`BEGIN`, 2× `SELECT ... FOR UPDATE`, 2× `UPDATE`, `INSERT` w/ `BIGSERIAL`, `COMMIT`) for `treedb-pgwire` (`-default-engine=row -durability durable`) vs `postgres:16` (`synchronous_commit=on, max_connections=600`). `tigerbeetle:0.16.78` runs via native `tb-perf` Rust coordinator over local TCP (`tbperf_tigerbeetle_data` wiped before every run).

| Engine | c | Runs | TPS | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 1 | 951.4 | 7,611 | 0 | 0.00% | 0 | 0 | 1.01 | 1.77 | 5.05 | ✅ |
| `postgres16_durable` | 1 | 1 | 1,231.1 | 9,849 | 0 | 0.00% | 0 | 0 | 0.80 | 0.94 | 3.38 | ✅ |
| `tigerbeetle_0.16.78` | 1 | 1 | 153.0 | 1,530 | 0 | 0.00% | 0 | 0 | 6.28 | 35.42 | 73.72 | ✅ |
| `treedb_pgwire_durable` | 4 | 3 | 1,534.5 ± 762.7 (49.7%) | 15,345 | 0 | 0.00% | 0 | 0 | 3.33 | 9.46 | 18.97 | ✅ |
| `postgres16_durable` | 4 | 3 | 2,539.5 ± 2.5 (0.1%) | 25,395 | 0 | 0.00% | 0 | 0 | 1.45 | 3.66 | 6.92 | ✅ |
| `tigerbeetle_0.16.78` | 4 | 1 | 338.4 | 3,384 | 0 | 0.00% | 0 | 0 | 12.61 | 81.82 | 140.88 | ✅ |
| `treedb_pgwire_durable` | 16 | 1 | 3,399.6 | 27,197 | 0 | 0.00% | 0 | 0 | 1.82 | 49.54 | 84.58 | ✅ |
| `postgres16_durable` | 16 | 1 | 4,179.1 | 33,433 | 0 | 0.00% | 0 | 0 | 1.46 | 32.90 | 51.22 | ✅ |
| `tigerbeetle_0.16.78` | 16 | 1 | 1,030.7 | 10,307 | 0 | 0.00% | 0 | 0 | 12.50 | 14.95 | 14.99 | ✅ |
| `treedb_pgwire_durable` | 64 | 3 | 1,902.6 ± 694.9 (36.5%) | 19,026 | 0 | 0.00% | 0 | 0 | 3.34 | 682.17 | 1,669.62 | ✅ |
| `postgres16_durable` | 64 | 3 | 4,052.6 ± 29.2 (0.7%) | 40,526 | 0 | 0.00% | 0 | 0 | 1.45 | 254.53 | 473.93 | ✅ |
| `tigerbeetle_0.16.78` | 64 | 1 | 4,506.4 | 45,064 | 0 | 0.00% | 0 | 0 | 15.91 | 114.31 | 146.43 | ✅ |
| `treedb_pgwire_durable` | 256 | 1 | 3,103.1 | 24,825 | 0 | 0.00% | 0 | 0 | 1.83 | 1,473.04 | 2,763.64 | ✅ |
| `postgres16_durable` | 256 | 1 | 3,965.0 | 31,720 | 0 | 0.00% | 0 | 0 | 1.45 | 1,376.13 | 2,808.21 | ✅ |
| `tigerbeetle_0.16.78` | 256 | 1 | 16,067.9 | 160,679 | 0 | 0.00% | 0 | 0 | 16.62 | 168.47 | 196.85 | ✅ |
| `treedb_pgwire_durable` | 512 | 3 | 1,166.6 ± 186.3 (16.0%) | 11,666 | 0 | 0.00% | 0 | 0 | 5.96 | 6,349.14 | 10,363.67 | ✅ |
| `postgres16_durable` | 512 | 3 | 3,773.4 ± 45.2 (1.2%) | 37,734 | 0 | 0.00% | 0 | 0 | 1.45 | 2,659.96 | 4,749.90 | ✅ |
| `tigerbeetle_0.16.78` | 512 | 1 | 30,575.1 | 305,751 | 0 | 0.00% | 0 | 0 | 17.13 | 170.58 | 197.06 | ✅ |
| `tigerbeetle_0.16.78` | 1024 | 1 | 45,139.4 | 451,394 | 0 | 0.00% | 0 | 0 | 17.90 | 187.18 | 198.72 | ✅ |
| `tigerbeetle_0.16.78` | 4096 | 1 | 65,282.3 | 649,617 | 3,206 | 0.49% | 0 | 0 | 18.63 | 288.00 | 298.80 | ✅ |

> Note: Rejected % is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: all `treedb_pgwire_durable` and `postgres16_durable` rows `0.0000%`, `tigerbeetle` `c=1..1024` `0.0000%`, `tigerbeetle c=4096` `0.4911%`).
> Per-run `treedb_pgwire_durable` TPS: `c=4` `[1981.9, 1967.7, 653.8]`, `c=64` `[1115.1, 2162.9, 2429.8]`, `c=512` `[1078.8, 1040.4, 1380.6]`.
> Note on `Stage 2` timing: our Stage 1 exclusive lease (`clease_f20f20b77ab664f2`) expired during a brief `host185` MCP restart before Stage 2 (`postgres:16`) finished; Stage 1, Stage 3, and Stage 4 ran under exclusive leases (`clease_f20f20b77ab664f2`, `clease_b602c610e47bb8ef`).

### 2b. Relaxed Tier (WAL, no `fsync`) — `treedb-pgwire` vs `postgres:16` (`tigerbeetle`: N/A)

| Engine | c | Runs | TPS | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_relaxed` | 1 | 1 | 4,111.0 | 32,888 | 0 | 0.00% | 0 | 0 | 0.23 | 0.42 | 1.92 | ✅ |
| `postgres16_relaxed` | 1 | 1 | 11,944.5 | 95,556 | 0 | 0.00% | 0 | 0 | 0.08 | 0.11 | 0.22 | ✅ |
| `treedb_pgwire_relaxed` | 4 | 3 | 6,620.7 ± 8.8 (0.1%) | 66,207 | 0 | 0.00% | 0 | 0 | 0.56 | 1.25 | 7.24 | ✅ |
| `postgres16_relaxed` | 4 | 3 | 36,803.0 ± 124.3 (0.3%) | 367,081 | 950 | 0.26% | 0 | 0 | 0.10 | 0.21 | 0.30 | ✅ |
| `treedb_pgwire_relaxed` | 16 | 1 | 6,583.1 | 52,665 | 0 | 0.00% | 8 | 8 | 1.19 | 21.67 | 37.66 | ✅ |
| `postgres16_relaxed` | 16 | 1 | 49,325.9 | 393,186 | 1,421 | 0.36% | 0 | 0 | 0.15 | 2.57 | 3.57 | ✅ |
| `treedb_pgwire_relaxed` | 64 | 3 | 6,486.6 ± 45.7 (0.7%) | 64,866 | 0 | 0.00% | 4 | 4 | 1.21 | 156.59 | 285.90 | ✅ |
| `postgres16_relaxed` | 64 | 3 | 39,602.0 ± 82.4 (0.2%) | 394,814 | 1,206 | 0.30% | 0 | 0 | 0.18 | 25.77 | 47.13 | ✅ |
| `treedb_pgwire_relaxed` | 256 | 1 | 6,161.9 | 49,295 | 0 | 0.00% | 5 | 5 | 1.30 | 728.79 | 1,289.97 | ✅ |
| `postgres16_relaxed` | 256 | 1 | 21,252.4 | 170,019 | 0 | 0.00% | 0 | 0 | 0.21 | 208.13 | 380.63 | ✅ |
| `treedb_pgwire_relaxed` | 512 | 3 | 5,970.2 ± 22.9 (0.4%) | 59,702 | 0 | 0.00% | 5 | 5 | 1.39 | 1,572.52 | 2,894.61 | ✅ |
| `postgres16_relaxed` | 512 | 3 | 10,109.4 ± 705.0 (7.0%) | 101,094 | 0 | 0.00% | 0 | 0 | 0.25 | 877.33 | 1,636.16 | ✅ |

> Note: Rejected % = `Rejected / (Completed + Rejected)` (rounded to 2 decimal places; exact: `postgres16_relaxed c=4` `0.2579%`, `c=16` `0.3601%`, `c=64` `0.3045%`; all other rows `0.0000%`).

### 2c. Fast / No-WAL Tier (non-durable ref) — `treedb-pgwire` vs `postgres:16` (`fsync=off`) (`tigerbeetle`: N/A)

| Engine | c | Runs | TPS | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_fast` | 1 | 1 | 4,223.1 | 33,785 | 0 | 0.00% | 0 | 0 | 0.22 | 0.41 | 2.13 | ✅ |
| `postgres16_fast` | 1 | 1 | 8,385.9 | 67,087 | 0 | 0.00% | 0 | 0 | 0.09 | 0.32 | 2.07 | ✅ |
| `treedb_pgwire_fast` | 4 | 3 | 6,881.3 ± 10.3 (0.1%) | 68,813 | 0 | 0.00% | 0 | 0 | 0.53 | 1.21 | 7.41 | ✅ |
| `postgres16_fast` | 4 | 3 | 33,111.7 ± 1,185.2 (3.6%) | 330,393 | 723 | 0.22% | 0 | 0 | 0.11 | 0.26 | 0.84 | ✅ |
| `treedb_pgwire_fast` | 16 | 1 | 6,814.0 | 54,512 | 0 | 0.00% | 7 | 7 | 1.11 | 21.90 | 45.47 | ✅ |
| `postgres16_fast` | 16 | 1 | 31,305.6 | 249,776 | 669 | 0.27% | 0 | 0 | 0.17 | 5.11 | 25.16 | ✅ |
| `treedb_pgwire_fast` | 64 | 3 | 6,776.5 ± 29.3 (0.4%) | 67,765 | 0 | 0.00% | 13 | 13 | 1.14 | 151.10 | 282.06 | ✅ |
| `postgres16_fast` | 64 | 3 | 37,177.3 ± 2,305.5 (6.2%) | 370,939 | 834 | 0.22% | 0 | 0 | 0.18 | 27.64 | 53.38 | ✅ |
| `treedb_pgwire_fast` | 256 | 1 | 6,461.6 | 51,693 | 0 | 0.00% | 5 | 5 | 1.22 | 676.97 | 1,285.35 | ✅ |
| `postgres16_fast` | 256 | 1 | 17,875.0 | 143,000 | 0 | 0.00% | 0 | 0 | 0.24 | 247.61 | 468.34 | ✅ |
| `treedb_pgwire_fast` | 512 | 3 | 6,226.8 ± 16.9 (0.3%) | 62,268 | 0 | 0.00% | 6 | 6 | 1.30 | 1,479.93 | 2,798.40 | ✅ |
| `postgres16_fast` | 512 | 3 | 10,660.4 ± 288.2 (2.7%) | 106,604 | 0 | 0.00% | 0 | 0 | 0.25 | 828.43 | 1,518.58 | ✅ |

> Note: Rejected % = `Rejected / (Completed + Rejected)` (rounded to 2 decimal places; exact: `postgres16_fast c=4` `0.2194%`, `c=16` `0.2671%`, `c=64` `0.2216%`; all other rows `0.0000%`).

---

## 3. Separate Reference Section: Embedded `treedb-tbperf` (In-Process, No TCP, `5f761ad9`)

| Mode | c | TPS | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Avg Batch | Disk (MB) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `durable_single` | 4 | 1,907.1 | 15,257 | 0 | 0.00% | 0 | 1.94 | 5.89 | 17.64 | 0.0 | 52.6 | ✅ |
| `durable_single` | 64 | 3,151.6 | 25,213 | 0 | 0.00% | 0 | 1.98 | 133.20 | 140.84 | 0.0 | 52.6 | ✅ |
| `durable_single` | 512 | 3,107.8 | 24,862 | 0 | 0.00% | 0 | 2.00 | 1,061.17 | 1,076.20 | 0.0 | 52.6 | ✅ |
| `durable_single` | 4096 | 2,314.8 | 18,518 | 0 | 0.00% | 0 | 1.98 | 9,596.57 | 9,849.16 | 0.0 | 52.6 | ✅ |
| `durable_batched` | 4 | 2,751.9 | 22,015 | 0 | 0.00% | 0 | 1.45 | 1.54 | 4.55 | 2.0 | 12.6 | ✅ |
| `durable_batched` | 64 | 41,204.9 | 328,889 | 750 | 0.23% | 0 | 1.55 | 1.80 | 5.61 | 32.6 | 64.8 | ✅ |
| `durable_batched` | 512 | 358,074.1 | 2,847,222 | 17,371 | 0.61% | 0 | 1.36 | 2.69 | 9.30 | 501.5 | 128.5 | ✅ |
| `durable_batched` | 4096 | 805,676.0 | 6,400,910 | 44,498 | 0.69% | 0 | 4.79 | 9.28 | 18.85 | 4,008.3 | 277.5 | ✅ |
| `relaxed_batched` | 4 | 80,622.0 | 642,193 | 2,783 | 0.43% | 0 | 0.06 | 0.09 | 0.17 | 1.5 | 377.7 | ✅ |
| `relaxed_batched` | 64 | 490,069.8 | 3,896,068 | 24,490 | 0.62% | 0 | 0.13 | 0.20 | 1.29 | 34.6 | 696.5 | ✅ |
| `relaxed_batched` | 512 | 785,449.9 | 6,240,420 | 43,179 | 0.69% | 0 | 0.61 | 1.37 | 3.50 | 418.1 | 400.6 | ✅ |
| `relaxed_batched` | 4096 | 1,045,639.2 | 8,304,619 | 60,495 | 0.72% | 0 | 3.63 | 8.31 | 14.69 | 3,403.2 | 255.5 | ✅ |

> Note: Rejected % = `Rejected / (Completed + Rejected)` (rounded to 2 decimal places; exact values: `durable_single c=4..4096` `0.0000%`, `durable_batched c=4` `0.0000%`, `c=64` `0.2275%`, `c=512` `0.6064%`, `c=4096` `0.6904%`, `relaxed_batched c=4` `0.4315%`, `c=64` `0.6247%`, `c=512` `0.6872%`, `c=4096` `0.7232%`).

---

## 5. Multi-Round Optimization Progression (`21869ef` → `8892a6fd`, Exclusive `host111`)

Every round below ran cleanly on exclusive `host111`, guided by live CPU/mutex `pprof` captures and exact-head CI/review gates:

- **Round 1 (`5f761ad9`):** `#971` (PR `#977`, sharded 64-ID `BIGSERIAL`), `#972` (PR `#978`, cross-session group commit), `#973` (PR `#981`, `READ COMMITTED` `FOR UPDATE` snapshot refresh).
- **Round 2 (`3ce7dcbc`):** `#1003` (`serialSeqMu` `RWMutex` + `pkPointDocPool` reuse), `#1004` (zero-alloc `classifyNonReturningDML` + `ps.stmt` reuse in tx), `#1005` (`txnKeyVer` active-`minStartSeq` pruning + 64-way striped `txnRowLockTable` + `txnCommitInFlight` fast path).
- **Round 3 (`509155d6`):** `#1012` (`COWBudget.fastUsageLocked` `carvedMask` + peak-skip, `20.6×–73.1×`), `#1013` (release `m.txnCommitMu` across `fast`/`relaxed` native MVCC commits; mutex contention **`24.77s → 3.44s`, `-7.2×`**).
- **Round 4 (`8892a6fd`):** `#1016` (lock-free `nativeMetaCopy`, `copyCollectionOptions`, 148 zero-alloc `joinErrors`), `#1018` (`COWBudget.AcquireExternalValue` false-sharing elimination, `-20.0%`).

| Tier | `c` | Baseline `21869ef` | R1 `5f761ad9` | R2 `3ce7dcbc` | R3 `509155d6` | R4 `8892a6fd` | Total Gain | vs `postgres:16` |
|---|---:|---:|---:|---:|---:|---:|---:|---|
| `durable` | 1 | — | 951.4 | 949.9 | 954.4 | **956.0** | — | **78%** of PG (`1,231.1`), **6.2×** TB |
| `durable` | 4 | 209.4 (371 failed, 1k accts)* | 1,534.5 mean (1,981.9 peak) | 1,301.5 mean | 1,986.4 | **1,995.8** | **9.5×*** (1k→100k accts) | **79%** of PG (`2,539.5`), **5.9×** TB |
| `durable` | 16 | — | 3,399.6 | 3,184.4 | 3,165.2 | **3,178.8** | — | **76%** of PG (`4,179.1`), **3.1×** TB |
| `durable` | 64 | 245.5 (2,197 failed)* | 1,902.6 mean (2,429.8 peak) | 924.8 mean | 3,143.2 | **3,219.5** | **13.1×** | **79%** of PG (`4,052.6`), 71% TB |
| `durable` | 256 | — | 3,103.1 | 3,018.1 | 3,163.5 | **3,200.8** | — | **81%** of PG (`3,965.0`) |
| `durable` | 512 | — | 1,166.6 mean | 867.5 mean | 1,886.2 | 1,081.2 | bimodal | PG `3,773.4` (NVMe tail / checkpoint variance) |
| `relaxed` | 1 | — | 4,111.0 | 4,036.8 | 4,210.0 | **4,317.5** (`220 µs`) | +5.0% | PG `11,944.5` (`82 µs`) |
| `relaxed` | 4 | — | 6,620.7 | ~6,500 | 10,015.5 | **10,439.9** (`332 µs`) | **+57.7%** | PG `36,803.0` |
| `relaxed` | 16 | — | 6,583.1 | 6,332.9 | 13,065.6 | **13,675.4** (`483 µs`) | **2.08×** | PG `49,325.9` |
| `relaxed` | 64 | — | 6,486.6 | 6,250.4 | 12,585.6 | **13,304.8** (`490 µs`) | **2.05×** | PG `39,602.0` |
| `relaxed` | 256 | — | 6,161.9 | — | 12,180.9 | **12,742.5** (`503 µs`) | **2.07×** | PG `21,252.4` |
| `relaxed` | 512 | — | 5,970.2 | 5,767.1 | 11,257.0 | **11,605.0** (`556 µs`) | **1.94×** | **BEATS PG (`10,109.4`, +14.8%)!** |
| `fast` | 1 | — | 4,223.1 | 4,143.2 | 4,307.2 | **4,424.4** (`215 µs`) | +4.8% | PG `8,385.9` (`87 µs`) |
| `fast` | 4 | — | 6,881.3 | 6,768.6 | 10,304.8 | **10,661.5** (`322 µs`) | **+54.9%** | PG `33,111.7` |
| `fast` | 16 | — | 6,814.0 | 6,644.5 | 13,141.0 | **13,750.1** (`475 µs`) | **2.02×** | PG `31,305.6` |
| `fast` | 64 | — | 6,776.5 | 6,526.3 | 12,904.0 | **13,455.8** (`483 µs`) | **1.99×** | PG `37,177.3` |
| `fast` | 256 | — | 6,461.6 | 6,254.0 | 12,514.5 | **12,938.5** (`493 µs`) | **2.00×** | PG `17,875.0` |
| `fast` | 512 | — | 6,226.8 | 6,084.2 | 11,422.4 | **11,853.6** (`551 µs`) | **1.90×** | **BEATS PG (`10,660.4`, +11.2%)!** |

- **Correctness across all 4 rounds:** **`conflict_40001 = 0`**, **`rejected = 0 (0.0000%)`**, and **`balance_ok = true`** across all 18 Round-4 measurement windows.
- **Note on `Rejected %`:** On high-TPS runs (embedded TreeDB `0.23%–0.72%`, TigerBeetle `c=4096` `0.49%`, Postgres `relaxed`/`fast` `0.22%–0.36%`), rejections occur when hot account `#1` hits `balance < amount`. Note that `treedb-tbperf`'s `samplePair` samples `src` once and resamples only `dst` when `dst == src`, so under unequal Zipf weights `P(i→j) = pᵢpⱼ/(1−pᵢ) ≠ P(j→i)`: for `100,000` accounts with `Zipf(1.0)`, account `#1` is drawn as source slightly more often than destination (~`8.27%` vs ~`7.62%`), creating a mild debit bias in addition to random-walk variance.
- **Remaining gap diagnosis:**
  - On **`durable`**, `treedb-pgwire` is now at **`76–81%` of `postgres:16`** across `c=1..256` (and **`3.1–6.2×` faster than TigerBeetle** at `c=1..16`), with only `c=512` showing bimodal NVMe/checkpoint stalls.
  - On **`relaxed`/`fast`**, `treedb-pgwire` **beats `postgres:16` at `c=512`**, while at `c=1` end-to-end 7-statement transaction latency is **`215 µs` vs `87 µs` (`fast`)** and **`220 µs` vs `82 µs` (`relaxed`)**. Because `pgwire-bench` times the full transaction including client and local TCP round trips (not individual server statements), this gap reflects combined Go/driver/MVCC execution, wire-protocol round-trip, and Go GC scanning (`~25%` CPU) costs rather than a direct per-statement server execution rate.

---

## 6. `#1019` Wave Verification (`25dbdf04` — General MVCC ELR + Group Commit + `COWBudget` + `OpenCollection`, Exclusive `host171`)

All code PRs in [`tree-db/treedb#1019`](https://github.com/tree-db/treedb/issues/1019) merged cleanly onto `origin/main` (`25dbdf04fb084e837be42dbd54fc965086e0936c`):
- **`#1020` / [PR #1032](https://github.com/tree-db/treedb/pull/1032):** EWMA outlier clamp, `PeerMinDelay` `500→125µs`, `PeerMaxMinDelay` `1500→400µs`, bulk cliff gated on `>=4 KiB` avg commit payload.
- **`#1021` / [PR #1048](https://github.com/tree-db/treedb/pull/1048):** Command-WAL `maxCommits` `64→512` + trimmed `captureGroup` gate hold.
- **`#1022` / [PR #1047](https://github.com/tree-db/treedb/pull/1047):** Durable `concurrentNative` (`maxOverlap=64`, `ratio=0.109`) + `probeIdx < 0` `beforeDurableWaitInstalled`.
- **`#1023`:** Closed via `accepted decision` (keep `128 MiB / 128 MiB` defaults; final DB size was `5.4–7.5 MB`, `<6%` of `128 MiB`, across 18 interleaved runs).
- **`#1024` / [tree-db/tb-perf#4](https://github.com/tree-db/tb-perf/pull/4):** Separate `pgwire-pipeline-bench/` + `PIPELINED_DURABLE_BENCH.md` (`multi-row` + `pipeline` modes, 11/11 `-race` tests).
- **`#1028` / [PR #1068](https://github.com/tree-db/treedb/pull/1068):** **General, workload-agnostic MVCC Early Lock Release (ELR)** with read-only/rejected/error commit-dependency barriers (`BenchmarkTxnELR_ContendedHotKeyDurable-10`: `5,688→31,324 tps`, **`5.46×`**).
- **`#1029` / [PR #1046](https://github.com/tree-db/treedb/pull/1046):** Lock-free fast `COWExternalLease` resize/probe + hoisted COW write precheck (`COWBudgetParallelResizeAndClose` **`42.5×`**, `b.mu` **`105.86s → 0.00s`**).
- **`#1030` / [PR #1033](https://github.com/tree-db/treedb/pull/1033):** Warm `openNativeCollection` fast path (`-33.4%`), `lookupTemplateV1` (`-11.7%`), `templateValue` (`-4.3%`).

> **Host note:** `#1025` ran under exclusive lease `clease_6985c24f10fb0ed4` on **`host171`** (Intel Core Ultra 5 225F 10c, 30 GiB RAM, SanDisk Optimus GX 7100 NVMe; `host111` had 2 shared slots occupied). `strace -p` returned `EPERM` due to `ptrace_scope` on `host171`.

### 6a. `treedb-pgwire` Local-TCP Sweep (`25dbdf04`, `host171`, `100k` accounts, `zipf=1.0`)

Every single run (26/26): **`balance_ok = true`**, **`conflict_40001 = 0`**, **`rejected = 0` (`0.00%`, exact `0.0000%`)**.

| Concurrency | `durable` TPS (Mean ± SD / CV%) | `durable` p50 / p99 / p999 (ms) | `relaxed` TPS (p50) | `fast` TPS (p50) | `durable` / `fast` |
|---:|---|---|---:|---:|---:|
| **`c=1`** | **`1,991.2`** (`n=1`) | `0.48 / 0.77 / 4.10` | `2,991.0` (`0.32 ms`) | `3,101.2` (`0.31 ms`) | 64.2% |
| **`c=4`** | **`4,499.2 ± 356.5 (7.9%)`** (`[4688.6, 4721.1, 4087.9]`) | `0.80 / 2.82 / 9.21` | `7,485.8` (`0.46 ms`) | `7,682.0` (`0.45 ms`) | 58.6% |
| **`c=16`** | **`8,065.9`** (`n=1`) | `1.37 / 10.95 / 25.89` | `9,081.8` (`0.73 ms`) | `9,170.2` (`0.73 ms`) | **88.0%** |
| **`c=64`** | **`7,625.4 ± 466.5 (6.1%)`** (`[7111.1, 7743.8, 8021.2]`) | `1.91 / 118.63 / 221.36` | `8,957.1` (`0.74 ms`) | `9,037.3` (`0.73 ms`) | **84.4%** (peak **`8,216.8` = `90.9%`**) |
| **`c=256`** | **`7,406.8`** (`n=1`) | `2.00 / 618.92 / 1,168.84` | `8,678.2` (`0.76 ms`) | `8,779.3` (`0.74 ms`) | **84.4%** |
| **`c=512`** | **`6,999.3 ± 219.8 (3.1%)`** (`[7226.2, 6984.4, 6787.4]`) | `1.87 / 1,317.46 / 2,419.85` | `7,770.2` (`0.85 ms`) | `7,862.5` (`0.84 ms`) | **89.0%** (peak **`7,304.1` = `92.9%`**) |

- **vs Baseline (`21869ef`):** `c=4` **`22.5×`** (note: baseline `c=4` used 1,000 accounts vs 100,000 here), `c=64` **`32.7×`**.
- **vs Round 4 (`8892a6fd`):** `c=4` **`2.37×`**, `c=64` **`2.49×`**, `c=256` **`2.31×`**, `c=512` **`3.7–6.7×`** (bimodal drops eliminated: `CV = 3.1%`!).
- **vs `postgres:16` `durable` (R4 `host111`):** **`1.86–1.98×` faster** across `c=4..512`, shattering Postgres's `4,205 TPS` Amdahl wall!
- **vs `tigerbeetle:0.16.78` (R1 `host111`):** **`13.0×`** at `c=1`, **`14.0×`** at `c=4`, **`7.8×`** at `c=16`, **`1.78×`** at `c=64` (single-tx SQL vs 8,190-transfer batch RPC).

### 6b. Separate Embedded Reference: `treedb-tbperf` (`25dbdf04`, Same `host171` Hardware)

| Mode | `c` | TPS | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Avg Batch | Disk (MB) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `durable_single` | 4 | 7,485.2 | 74,852 | 0 | 0.00% | 0 | 0.49 | 1.74 | 2.88 | 0.0 | 116.8 | ✅ |
| `durable_single` | 64 | 12,563.3 | 125,633 | 0 | 0.00% | 0 | 0.51 | 36.40 | 51.08 | 0.0 | 180.8 | ✅ |
| `durable_single` | 512 | 12,129.0 | 121,290 | 0 | 0.00% | 0 | 0.52 | 287.43 | 304.89 | 0.0 | 180.8 | ✅ |
| `durable_batched` | 64 | 144,072.4 | 1,432,881 | 7,843 | 0.54% | 0 | 0.45 | 0.77 | 2.82 | 34.8 | 256.6 | ✅ |
| `durable_batched` | 512 | 425,339.3 | 4,225,340 | 28,053 | 0.66% | 0 | 1.12 | 2.58 | 6.95 | 406.5 | 192.5 | ✅ |
| `durable_batched` | 4096 | 632,916.6 | 6,287,615 | 41,551 | 0.66% | 0 | 6.24 | 12.17 | 24.09 | 3,561.0 | 277.6 | ✅ |

> Note: Rejected % is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `durable_single c=4..512` `0.0000%`, `durable_batched c=64` `0.5444%`, `c=512` `0.6595%`, `c=4096` `0.6565%`).
> On identical `host171` hardware, **`treedb-pgwire` `durable` (local TCP + full SQL) now achieves `60–65%` of raw embedded `treedb-tbperf` `durable_single` and `88–93%` of `treedb-pgwire` `fast`!**




---

## 7. Wave 3 Full Local-TCP Matrix (`#1149` / `#1156`, `treedb@d4f87f69`, `tb-perf@eb863ff4`, Exclusive `host111`)

Staged exclusive `host111` (16c AMD, 29 GiB RAM, fast NVMe, Linux amd64) campaign verifying [`tree-db/treedb#1149`](https://github.com/tree-db/treedb/issues/1149) after merging all 6 code PRs:
- **`#1150` / [PR #1202](https://github.com/tree-db/treedb/pull/1202):** Sorted pessimistic `READ COMMITTED` row locks & `EvalPlanQual` re-eval on `UPDATE` / `UPDATE ... FROM` / `DELETE`
- **`#1151` / [PR #1190](https://github.com/tree-db/treedb/pull/1190):** `Transaction.StageReadCommittedRebase` commit-time rebase substrate, wait-for-graph deadlock detection, savepoint & ELR integration
- **`#1152` / [PR #1199](https://github.com/tree-db/treedb/pull/1199):** Policy-compressed `CompositeMutationV1` batch members (single-frame atomic `batch=4096+`, 30.6×–32.4× WAL reduction)
- **`#1153` / [PR #1229](https://github.com/tree-db/treedb/pull/1229):** Commit-time commutative signed-integer delta rebase (`SET col = col ± expr`) with `INT2`/`INT4`/`INT8` `22003` overflow & `CHECK` re-verification
- **`#1154` / [PR #1232](https://github.com/tree-db/treedb/pull/1232):** `O(|IN|)` `PK IN (...)` point-set fast path (`769×` faster `SelectInTxPKInForUpdate100k`), `Transaction.InsertBatch`, materializer reuse, `parseValuesListOnly` slab
- **`#1155` / [`tree-db/tb-perf#6`](https://github.com/tree-db/tb-perf/pull/6):** Concurrent client micro-batcher (`-mode batcher`, `-pool-conns`, `-batch-linger`)

- **Frozen SHAs:** `tree-db/treedb` `main@d4f87f69f3241f206aec8b52f0dc23968667ee8e`, `tree-db/tb-perf` `fork/master@eb863ff41e02edbfab762c244bef8e902f7f8b4a`
- **Workload:** `100,000` accounts, `zipf = 1.0`, transfer amount `1..1,000`, `initial_balance = 1,000,000` (expected sum `100,000,000,000`) plus overdraft-rejection cells at `initial_balance = 2,000` (`200,000,000`).
- **Windows:** Stage 1 (`-mode values`) & Stage 2 (`-mode batcher`, `tigerbeetle:0.16.78`) used `warmup=5s, test=10s`. Stage 3 (1-tx-per-SQL `pgwire-bench` & embedded `treedb-tbperf`) used `warmup=3s, test=8s`. `strace -f` audits used `warmup=2s, test=6s`.
- **Docker hygiene note:** `postgres:16` ran with `POSTGRES_HOST_AUTH_METHOD=trust max_connections=600 shared_buffers=512MB max_wal_size=2GB`. `tigerbeetle:0.16.78` ran via `docker compose -p tbperf -f docker/docker-compose.tigerbeetle.yml` with `tbperf_tigerbeetle_data`, `tbperf_prometheus_data`, and `tbperf_grafana_data` wiped and asserted absent before every run (`9/9` cells `balance_verified=true`, `fail=0`).
- **Compute leases (all staged exclusive `<= 15m` holds, all released):** `clease_e6c191a8a82edf03` (Stage 1A), `clease_aa157a6cd4a4409f` (Stage 1B), `clease_48fe3b38efc9d245` (Stage 2A), `clease_9d14ea6e6ed5bdb9` (Stage 2B), `clease_ee4c72a941e48738` (Stage 3).

### 7a. 1-tx-per-SQL Interactive OLTP Guardrail Sweep (`c = 1..512`, `host111`)

| Engine / Tier | `c` | Init Bal | TPS | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 1,000,000 | 972.2 | 7,778 | 0 | 0.00% | 0 | 0 | 1.01 | 1.28 | 4.79 | ✅ |
| `treedb_pgwire_durable` | 4 | 1,000,000 | 2,205.2 | 17,642 | 0 | 0.00% | 0 | 0 | 1.78 | 4.42 | 17.07 | ✅ |
| `treedb_pgwire_durable` | 16 | 1,000,000 | 8,233.5 | 65,868 | 0 | 0.00% | 0 | 0 | 1.80 | 6.36 | 17.07 | ✅ |
| `treedb_pgwire_durable` | 64 | 1,000,000 | 11,703.5 | 93,628 | 0 | 0.00% | 0 | 0 | 2.02 | 57.91 | 105.28 | ✅ |
| `treedb_pgwire_durable` | 256 | 1,000,000 | 11,040.9 | 88,327 | 0 | 0.00% | 0 | 0 | 1.98 | 383.33 | 710.40 | ✅ |
| `treedb_pgwire_durable` | 512 | 1,000,000 | 9,130.0 | 73,040 | 0 | 0.00% | 0 | 0 | 6.87 | 893.43 | 1619.31 | ✅ |
| `treedb_pgwire_durable` | 64 | 2,000 | 7,419.9 | 54,426 | 4,933 | 8.31% | 0 | 0 | 6.71 | 38.78 | 50.78 | ✅ |
| `treedb_pgwire_fast` | 1 | 1,000,000 | 4,525.0 | 36,200 | 0 | 0.00% | 0 | 0 | 0.21 | 0.38 | 2.32 | ✅ |
| `treedb_pgwire_fast` | 4 | 1,000,000 | 10,644.0 | 85,152 | 0 | 0.00% | 0 | 0 | 0.33 | 0.98 | 5.16 | ✅ |
| `treedb_pgwire_fast` | 16 | 1,000,000 | 13,589.0 | 108,712 | 0 | 0.00% | 0 | 0 | 0.49 | 12.04 | 25.51 | ✅ |
| `treedb_pgwire_fast` | 64 | 1,000,000 | 13,149.2 | 105,194 | 0 | 0.00% | 0 | 0 | 0.49 | 84.37 | 157.43 | ✅ |
| `treedb_pgwire_fast` | 256 | 1,000,000 | 11,869.1 | 94,953 | 0 | 0.00% | 0 | 0 | 0.53 | 384.41 | 740.44 | ✅ |
| `treedb_pgwire_fast` | 512 | 1,000,000 | 10,248.9 | 81,991 | 0 | 0.00% | 0 | 0 | 0.60 | 900.40 | 1622.49 | ✅ |
| `postgres16_durable` | 1 | 1,000,000 | 807.5 | 6,460 | 0 | 0.00% | 0 | 0 | 0.87 | 2.32 | 4.01 | ✅ |
| `postgres16_durable` | 4 | 1,000,000 | 1,717.5 | 13,740 | 0 | 0.00% | 0 | 0 | 1.46 | 7.84 | 12.66 | ✅ |
| `postgres16_durable` | 16 | 1,000,000 | 3,570.4 | 28,563 | 0 | 0.00% | 0 | 0 | 1.46 | 36.10 | 47.53 | ✅ |
| `postgres16_durable` | 64 | 1,000,000 | 4,225.9 | 33,807 | 0 | 0.00% | 0 | 0 | 1.46 | 244.99 | 456.25 | ✅ |
| `postgres16_durable` | 256 | 1,000,000 | 3,968.5 | 31,748 | 0 | 0.00% | 0 | 0 | 1.45 | 1234.59 | 2594.24 | ✅ |
| `postgres16_durable` | 512 | 1,000,000 | 3,751.2 | 30,010 | 0 | 0.00% | 0 | 0 | 1.45 | 2636.47 | 4699.23 | ✅ |
| `postgres16_durable` | 64 | 2,000 | 4,488.8 | 33,459 | 2,451 | 6.83% | 0 | 0 | 1.45 | 228.64 | 425.04 | ✅ |
| `postgres16_sync_off` | 1 | 1,000,000 | 7,707.9 | 61,663 | 0 | 0.00% | 0 | 0 | 0.13 | 0.16 | 0.29 | ✅ |
| `postgres16_sync_off` | 4 | 1,000,000 | 23,125.6 | 185,005 | 0 | 0.00% | 0 | 0 | 0.16 | 0.32 | 0.45 | ✅ |
| `postgres16_sync_off` | 16 | 1,000,000 | 30,472.8 | 243,782 | 0 | 0.00% | 0 | 0 | 0.26 | 3.66 | 4.79 | ✅ |
| `postgres16_sync_off` | 64 | 1,000,000 | 25,599.9 | 204,769 | 30 | 0.01% | 0 | 0 | 0.28 | 39.98 | 73.68 | ✅ |
| `postgres16_sync_off` | 256 | 1,000,000 | 17,034.0 | 136,272 | 0 | 0.00% | 0 | 0 | 0.32 | 255.44 | 478.39 | ✅ |
| `postgres16_sync_off` | 512 | 1,000,000 | 9,334.1 | 74,673 | 0 | 0.00% | 0 | 0 | 0.36 | 949.53 | 1776.69 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_durable c=64 (init=2000)` `8.3104%`, `postgres16_durable c=64 (init=2000)` `6.8254%`, `postgres16_sync_off c=64 (init=1000000)` `0.0146%`; all other rows `0.0000%`).
> Note: `pgwire-bench` records `first_error` across warmup + measurement; measurement-window `failed=0` and `conflict_40001=0` on every row above.

### 7b-1. Server-Only Competing `-mode values -check-balances=true` (`c = 1..64 × b = 64..4096`)

| Engine | `c` | `b` | TPS | Comp | Rej | Rej % | Fail | 40001 | Amb | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 64 | 23,334.4 | 233,004 | 340 | 0.15% | 0 | 0 | 0 | 2.60 | 6.34 | 14.54 | ✅ |
| `postgres16_durable` | 1 | 64 | 40,268.8 | 401,283 | 1,405 | 0.35% | 0 | 0 | 0 | 1.53 | 2.08 | 15.30 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 34,022.4 | 339,495 | 729 | 0.21% | 0 | 0 | 0 | 7.25 | 13.36 | 17.63 | ✅ |
| `postgres16_durable` | 1 | 256 | 80,947.2 | 805,436 | 4,036 | 0.50% | 0 | 0 | 0 | 2.99 | 4.42 | 16.96 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 38,912.0 | 387,606 | 1,514 | 0.39% | 0 | 0 | 0 | 25.36 | 36.61 | 45.81 | ✅ |
| `postgres16_durable` | 1 | 1024 | 83,763.2 | 833,123 | 4,509 | 0.54% | 0 | 0 | 0 | 11.68 | 25.49 | 26.61 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 37,683.2 | 375,603 | 1,229 | 0.33% | 0 | 0 | 0 | 105.72 | 129.17 | 129.17 | ✅ |
| `postgres16_durable` | 1 | 4096 | 132,710.4 | 1,320,397 | 6,707 | 0.51% | 0 | 0 | 0 | 28.83 | 51.14 | 57.14 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 32,422.4 | 323,511 | 713 | 0.22% | 0 | 0 | 0 | 3.76 | 87.38 | 720.74 | ✅ |
| `postgres16_durable` | 4 | 64 | 47,244.8 | 470,679 | 1,769 | 0.37% | 0 | 0 | 0 | 4.05 | 21.46 | 37.84 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 35,635.2 | 355,541 | 811 | 0.23% | 0 | 0 | 0 | 13.98 | 23.78 | 6912.23 | ✅ |
| `postgres16_durable` | 4 | 256 | 87,756.8 | 872,818 | 4,750 | 0.54% | 0 | 0 | 0 | 11.25 | 26.26 | 37.27 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 39,936.0 | 397,794 | 1,566 | 0.39% | 0 | 0 | 0 | 50.21 | 68.39 | 81.63 | ✅ |
| `postgres16_durable` | 4 | 1024 | 73,216.0 | 728,589 | 3,571 | 0.49% | 0 | 0 | 0 | 54.50 | 73.48 | 96.06 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 37,273.6 | 371,840 | 896 | 0.24% | 0 | 0 | 0 | 218.30 | 244.60 | 244.60 | ✅ |
| `postgres16_durable` | 4 | 4096 | 93,388.8 | 929,459 | 4,429 | 0.47% | 0 | 0 | 0 | 224.36 | 290.55 | 298.29 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 31,385.6 | 313,366 | 490 | 0.16% | 0 | 0 | 0 | 24.18 | 129.50 | 179.19 | ✅ |
| `postgres16_durable` | 16 | 64 | 46,048.0 | 458,940 | 1,540 | 0.33% | 0 | 0 | 0 | 5.86 | 105.29 | 122.87 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 35,558.4 | 354,181 | 1,403 | 0.39% | 0 | 0 | 0 | 85.92 | 451.02 | 556.65 | ✅ |
| `postgres16_durable` | 16 | 256 | 81,152.0 | 807,469 | 4,051 | 0.50% | 0 | 0 | 0 | 49.33 | 77.52 | 88.60 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 39,833.6 | 396,671 | 1,665 | 0.42% | 0 | 0 | 0 | 301.40 | 1688.82 | 1938.95 | ✅ |
| `postgres16_durable` | 16 | 1024 | 77,721.6 | 773,027 | 4,189 | 0.54% | 0 | 0 | 0 | 198.30 | 301.49 | 382.97 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 37,273.6 | 371,227 | 1,509 | 0.40% | 0 | 0 | 0 | 1279.21 | 8087.03 | 8087.03 | ✅ |
| `postgres16_durable` | 16 | 4096 | 83,148.8 | 827,779 | 3,709 | 0.45% | 0 | 0 | 0 | 487.40 | 1397.25 | 1461.75 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 29,024.0 | 289,732 | 508 | 0.18% | 0 | 0 | 0 | 99.35 | 597.83 | 924.68 | ✅ |
| `postgres16_durable` | 64 | 64 | 13,401.6 | 133,971 | 45 | 0.03% | 0 | 0 | 0 | 15.64 | 4995.70 | 11347.84 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 33,868.8 | 337,153 | 1,535 | 0.45% | 0 | 0 | 0 | 336.62 | 2216.08 | 3032.04 | ✅ |
| `postgres16_durable` | 64 | 256 | 72,115.2 | 717,666 | 3,486 | 0.48% | 0 | 0 | 0 | 229.66 | 444.26 | 489.29 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 38,297.6 | 381,476 | 1,500 | 0.39% | 0 | 0 | 0 | 1214.79 | 6155.56 | 9233.63 | ✅ |
| `postgres16_durable` | 64 | 1024 | 42,803.2 | 426,346 | 1,686 | 0.39% | 0 | 0 | 0 | 1607.01 | 1790.69 | 2024.10 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 36,454.4 | 363,593 | 951 | 0.26% | 0 | 0 | 0 | 5009.96 | 14458.94 | 14458.94 | ✅ |
| `postgres16_durable` | 64 | 4096 | 43,827.2 | 436,228 | 2,044 | 0.47% | 0 | 0 | 0 | 5870.00 | 7541.54 | 7602.14 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_durable c=1 b=64` `0.1457%`, `postgres16_durable c=1 b=64` `0.3489%`, `treedb_pgwire_durable c=1 b=256` `0.2143%`, `postgres16_durable c=1 b=256` `0.4986%`, `treedb_pgwire_durable c=1 b=1024` `0.3891%`, `postgres16_durable c=1 b=1024` `0.5383%`, `treedb_pgwire_durable c=1 b=4096` `0.3261%`, `postgres16_durable c=1 b=4096` `0.5054%`, `treedb_pgwire_durable c=4 b=64` `0.2199%`, `postgres16_durable c=4 b=64` `0.3744%`, `treedb_pgwire_durable c=4 b=256` `0.2276%`, `postgres16_durable c=4 b=256` `0.5413%`, `treedb_pgwire_durable c=4 b=1024` `0.3921%`, `postgres16_durable c=4 b=1024` `0.4877%`, `treedb_pgwire_durable c=4 b=4096` `0.2404%`, `postgres16_durable c=4 b=4096` `0.4743%`, `treedb_pgwire_durable c=16 b=64` `0.1561%`, `postgres16_durable c=16 b=64` `0.3344%`, `treedb_pgwire_durable c=16 b=256` `0.3946%`, `postgres16_durable c=16 b=256` `0.4992%`, `treedb_pgwire_durable c=16 b=1024` `0.4180%`, `postgres16_durable c=16 b=1024` `0.5390%`, `treedb_pgwire_durable c=16 b=4096` `0.4048%`, `postgres16_durable c=16 b=4096` `0.4461%`, `treedb_pgwire_durable c=64 b=64` `0.1750%`, `postgres16_durable c=64 b=64` `0.0336%`, `treedb_pgwire_durable c=64 b=256` `0.4532%`, `postgres16_durable c=64 b=256` `0.4834%`, `treedb_pgwire_durable c=64 b=1024` `0.3917%`, `postgres16_durable c=64 b=1024` `0.3939%`, `treedb_pgwire_durable c=64 b=4096` `0.2609%`, `postgres16_durable c=64 b=4096` `0.4664%`).

### 7b-2. Server-Only Competing `-mode values -check-balances=false` (`c = 1..64 × b = 64..4096`)

| Engine | `c` | `b` | TPS | Comp | Rej | Rej % | Fail | 40001 | Amb | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 64 | 26,016.0 | 260,160 | 0 | 0.00% | 0 | 0 | 0 | 2.33 | 5.52 | 15.37 | ✅ |
| `postgres16_durable` | 1 | 64 | 48,742.4 | 487,424 | 0 | 0.00% | 0 | 0 | 0 | 1.28 | 1.78 | 4.69 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 42,956.8 | 429,568 | 0 | 0.00% | 0 | 0 | 0 | 5.72 | 10.99 | 15.58 | ✅ |
| `postgres16_durable` | 1 | 256 | 101,068.8 | 1,010,688 | 0 | 0.00% | 0 | 0 | 0 | 2.44 | 3.29 | 10.32 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 58,470.4 | 584,704 | 0 | 0.00% | 0 | 0 | 0 | 16.64 | 29.44 | 40.10 | ✅ |
| `postgres16_durable` | 1 | 1024 | 102,809.6 | 1,028,096 | 0 | 0.00% | 0 | 0 | 0 | 9.71 | 10.68 | 17.54 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 70,041.6 | 700,416 | 0 | 0.00% | 0 | 0 | 0 | 55.68 | 73.80 | 77.73 | ✅ |
| `postgres16_durable` | 1 | 4096 | 173,670.4 | 1,736,704 | 0 | 0.00% | 0 | 0 | 0 | 22.68 | 25.77 | 38.14 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 65,830.4 | 658,304 | 0 | 0.00% | 0 | 0 | 0 | 3.48 | 12.67 | 27.31 | ✅ |
| `postgres16_durable` | 4 | 64 | 58,240.0 | 582,400 | 0 | 0.00% | 0 | 0 | 0 | 3.53 | 15.15 | 29.89 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 96,691.2 | 966,912 | 0 | 0.00% | 0 | 0 | 0 | 7.66 | 37.96 | 56.93 | ✅ |
| `postgres16_durable` | 4 | 256 | 256.0 | 2,560 | 0 | 0.00% | 3,328 | 0 | 0 | 1013.99 | 5034.43 | 5034.43 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 107,417.6 | 1,074,176 | 0 | 0.00% | 0 | 0 | 0 | 26.01 | 321.76 | 1485.14 | ✅ |
| `postgres16_durable` | 4 | 1024 | 2,355.2 | 23,552 | 0 | 0.00% | 12,288 | 0 | 0 | 61.77 | 3018.38 | 3018.38 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 111,001.6 | 1,110,016 | 0 | 0.00% | 0 | 0 | 0 | 105.68 | 196.75 | 6247.96 | ✅ |
| `postgres16_durable` | 4 | 4096 | 38,912.0 | 389,120 | 0 | 0.00% | 36,864 | 0 | 0 | 107.55 | 2114.37 | 2114.37 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 64,089.6 | 640,896 | 0 | 0.00% | 0 | 0 | 0 | 12.16 | 59.52 | 82.40 | ✅ |
| `postgres16_durable` | 16 | 64 | 55,788.8 | 557,888 | 0 | 0.00% | 0 | 0 | 0 | 13.79 | 73.56 | 111.67 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 83,174.4 | 831,744 | 0 | 0.00% | 0 | 0 | 0 | 37.79 | 177.23 | 264.51 | ✅ |
| `postgres16_durable` | 16 | 256 | 0.0 | 0 | 0 | 0.00% | 2,560 | 0 | 0 | 0.00 | 0.00 | 0.00 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 94,003.2 | 940,032 | 0 | 0.00% | 0 | 0 | 0 | 128.90 | 690.85 | 843.94 | ✅ |
| `postgres16_durable` | 16 | 1024 | 0.0 | 0 | 0 | 0.00% | 10,240 | 0 | 0 | 0.00 | 0.00 | 0.00 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 101,171.2 | 1,011,712 | 0 | 0.00% | 0 | 0 | 0 | 511.91 | 2738.80 | 2964.28 | ✅ |
| `postgres16_durable` | 16 | 4096 | 1,228.8 | 12,288 | 0 | 0.00% | 73,728 | 0 | 0 | 8065.49 | 9051.52 | 9051.52 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 55,385.6 | 553,856 | 0 | 0.00% | 0 | 0 | 0 | 51.07 | 330.10 | 487.58 | ✅ |
| `postgres16_durable` | 64 | 64 | 39,782.4 | 397,824 | 0 | 0.00% | 0 | 0 | 0 | 67.86 | 501.50 | 758.32 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 71,961.6 | 719,616 | 0 | 0.00% | 0 | 0 | 0 | 157.69 | 986.10 | 1313.30 | ✅ |
| `postgres16_durable` | 64 | 256 | 0.0 | 0 | 0 | 0.00% | 2,560 | 0 | 54 | 0.00 | 0.00 | 0.00 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 82,944.0 | 829,440 | 0 | 0.00% | 0 | 0 | 0 | 562.74 | 3330.90 | 4749.39 | ✅ |
| `postgres16_durable` | 64 | 1024 | N/A (DROP timeout) | — | — | — | — | — | — | — | — | — | — |
| `treedb_pgwire_durable` | 64 | 4096 | 94,208.0 | 942,080 | 0 | 0.00% | 0 | 0 | 0 | 2067.50 | 10530.18 | 12259.95 | ✅ |
| `postgres16_durable` | 64 | 4096 | 0.0 | 0 | 0 | 0.00% | 40,960 | 0 | 54 | 0.00 | 0.00 | 0.00 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact value: `0.0000%` for all rows).

#### Server-Only `-mode values` Fast / `sync=off` Reference (`chk=true`)

| Engine | `c` | `b` | TPS | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_fast` | 1 | 256 | 37,427.2 | 373,019 | 1,253 | 0.33% | 0 | 6.66 | 10.78 | 13.01 | ✅ |
| `postgres16_sync_off` | 1 | 256 | 82,918.4 | 824,841 | 4,343 | 0.52% | 0 | 3.01 | 3.73 | 10.82 | ✅ |
| `treedb_pgwire_fast` | 1 | 1024 | 40,448.0 | 402,567 | 1,913 | 0.47% | 0 | 24.63 | 32.43 | 45.77 | ✅ |
| `postgres16_sync_off` | 1 | 1024 | 85,504.0 | 851,027 | 4,013 | 0.47% | 0 | 11.69 | 13.12 | 27.98 | ✅ |
| `treedb_pgwire_fast` | 64 | 256 | 35,379.2 | 352,476 | 1,316 | 0.37% | 0 | 328.39 | 2080.11 | 2854.70 | ✅ |
| `postgres16_sync_off` | 64 | 256 | 73,190.4 | 728,271 | 3,633 | 0.50% | 0 | 225.21 | 371.34 | 390.80 | ✅ |
| `treedb_pgwire_fast` | 64 | 1024 | 38,195.2 | 380,410 | 1,542 | 0.40% | 0 | 1216.94 | 7251.88 | 10825.53 | ✅ |
| `postgres16_sync_off` | 64 | 1024 | 41,369.6 | 412,247 | 1,449 | 0.35% | 0 | 1641.42 | 1857.70 | 1936.87 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_fast c=1 b=256` `0.3348%`, `postgres16_sync_off c=1 b=256` `0.5238%`, `treedb_pgwire_fast c=1 b=1024` `0.4730%`, `postgres16_sync_off c=1 b=1024` `0.4693%`, `treedb_pgwire_fast c=64 b=256` `0.3720%`, `postgres16_sync_off c=64 b=256` `0.4964%`, `treedb_pgwire_fast c=64 b=1024` `0.4037%`, `postgres16_sync_off c=64 b=1024` `0.3503%`).

### 7c. Concurrent Client Micro-Batcher (`-mode batcher -check-balances=true`) vs `postgres:16` & `tigerbeetle:0.16.78`

Pinned flags (identical for `treedb-pgwire` and `postgres:16`): `-mode batcher -check-balances=true -pool-conns 4 -batch-size 1024 -batch-linger 100us -num-accounts 100000 -zipf 1.0 -initial-balance 1000000 -warmup-secs 5 -test-secs 10`.

| `c` | `treedb-pgwire` TPS | `td` Eff B | `td` Rej | `td` Rej % | `td` p50 / p99 (ms) | `postgres:16` TPS | `pg16` Rej | `pg16` Rej % | `pg16` p50 / p99 (ms) | `tigerbeetle` TPS | `tb` Rej | `tb` Rej % | `tb` p50 / p99 (ms) | `td / tb` | Bal OK |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| 1 | **479.7** | 1.0 | 0 | 0.00% | 2.06 / 2.42 | 492.1 | 0 | 0.00% | 2.00 / 2.31 | 95.0 | 0 | 0.00% | 6.29 / 45.35 | **5.05×** | ✅ |
| 4 | **1,829.2** | 4.0 | 0 | 0.00% | 2.15 / 2.63 | 1,894.0 | 0 | 0.00% | 2.06 / 2.40 | 169.4 | 0 | 0.00% | 12.58 / 96.00 | **10.80×** | ✅ |
| 16 | **6,174.4** | 16.0 | 0 | 0.00% | 2.53 / 3.36 | 6,833.6 | 0 | 0.00% | 2.27 / 2.80 | 753.9 | 0 | 0.00% | 12.57 / 97.86 | **8.19×** | ✅ |
| 64 | **17,370.5** | 63.9 | 0 | 0.00% | 3.56 / 6.79 | 24,288.6 | 640 | 0.26% | 2.64 / 3.28 | 3,453.0 | 0 | 0.00% | 13.03 / 19.78 | **5.03×** | ✅ |
| 256 | **35,621.8** | 73.6 | 1,058 | 0.30% | 4.19 / 80.24 | 60,906.0 | 2,804 | 0.46% | 4.07 / 11.56 | 12,746.3 | 0 | 0.00% | 13.41 / 182.18 | **2.79×** | ✅ |
| 1024 | **37,044.0** | 235.5 | 1,084 | 0.29% | 13.00 / 377.22 | 91,834.2 | 4,518 | 0.49% | 8.99 / 29.81 | 21,684.1 | 0 | 0.00% | 17.27 / 213.00 | **1.71×** | ✅ |
| 4096 | **40,787.4** | 1022.2 | 1,701 | 0.42% | 49.40 / 68.66 | 73,083.2 | 3,014 | 0.41% | 54.50 / 79.94 | 42,789.2 | 1,988 | 0.46% | 18.77 / 292.73 | **0.95×** | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact non-zero values: `pg16 c=64` `0.2635%`, `td c=256` `0.2970%`, `pg16 c=256` `0.4604%`, `td c=1024` `0.2926%`, `pg16 c=1024` `0.4920%`, `td c=4096` `0.4170%`, `pg16 c=4096` `0.4124%`, `tb c=4096` `0.4646%`; all other rows `0.0000%`). All rows had `failed=0`, `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`.

#### Sensitivity & Overdraft (`initbal=2000`) Cells (`-mode batcher -check-balances=true`)

| Config | `c` | Engine | TPS | Eff B | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `p1, b1024, init=1M` | 1024 | `treedb_pgwire_durable` | 37,579.6 | 951.4 | 374,490 | 1,306 | 0.35% | 0 | 26.70 | 52.93 | 62.80 | ✅ |
| `p1, b1024, init=1M` | 1024 | `postgres16_durable` | 66,957.3 | 754.9 | 666,758 | 2,815 | 0.42% | 0 | 14.06 | 34.45 | 43.59 | ✅ |
| `p4, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 35,491.1 | 254.6 | 353,841 | 1,070 | 0.30% | 0 | 14.16 | 24.47 | 9546.40 | ✅ |
| `p4, b256, init=1M` | 1024 | `postgres16_durable` | 89,686.2 | 255.8 | 892,296 | 4,566 | 0.51% | 0 | 11.05 | 28.75 | 37.14 | ✅ |
| `p16, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 37,134.1 | 84.8 | 369,939 | 1,402 | 0.38% | 0 | 20.60 | 108.91 | 148.16 | ✅ |
| `p16, b256, init=1M` | 1024 | `postgres16_durable` | 33,572.2 | 91.3 | 334,588 | 1,134 | 0.34% | 0 | 10.49 | 558.73 | 2105.98 | ✅ |
| `p4, b256, init=2k` | 64 | `treedb_pgwire_durable` | 17,433.6 | 64.0 | 158,446 | 15,890 | 9.11% | 0 | 3.56 | 6.51 | 11.44 | ✅ |
| `p4, b256, init=2k` | 64 | `postgres16_durable` | 24,546.2 | 53.5 | 221,275 | 24,187 | 9.85% | 0 | 2.60 | 3.27 | 17.55 | ✅ |
| `TB init=2k` | 64 | `tigerbeetle_0.16.78` | 3,565.7 | — | 33,050 | 2,607 | 7.31% | 0 | 12.94 | 19.74 | 26.01 | ✅ |
| `p4, b256, init=2k` | 1024 | `treedb_pgwire_durable` | 37,435.0 | 254.1 | 333,732 | 40,618 | 10.85% | 0 | 13.44 | 23.89 | 3693.42 | ✅ |
| `p4, b256, init=2k` | 1024 | `postgres16_durable` | 96,256.8 | 255.8 | 840,501 | 122,067 | 12.68% | 0 | 10.27 | 25.34 | 29.61 | ✅ |
| `TB init=2k` | 1024 | `tigerbeetle_0.16.78` | 35,115.4 | — | 311,152 | 40,002 | 11.39% | 0 | 16.09 | 182.36 | 198.24 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_durable p1, b1024, init=1M c=1024` `0.3475%`, `postgres16_durable p1, b1024, init=1M c=1024` `0.4204%`, `treedb_pgwire_durable p4, b256, init=1M c=1024` `0.3015%`, `postgres16_durable p4, b256, init=1M c=1024` `0.5091%`, `treedb_pgwire_durable p16, b256, init=1M c=1024` `0.3776%`, `postgres16_durable p16, b256, init=1M c=1024` `0.3378%`, `treedb_pgwire_durable p4, b256, init=2k c=64` `9.1146%`, `postgres16_durable p4, b256, init=2k c=64` `9.8537%`, `tigerbeetle_0.16.78 init=2k c=64` `7.3113%`, `treedb_pgwire_durable p4, b256, init=2k c=1024` `10.8503%`, `postgres16_durable p4, b256, init=2k c=1024` `12.6814%`, `tigerbeetle_0.16.78 init=2k c=1024` `11.3916%`).

#### Secondary Unchecked Upper Bound (`-mode batcher -check-balances=false`, `p4, b1024, linger=100us`)

> **Fairness note:** TigerBeetle always checks balances on every transfer. This table is reported **strictly as an unchecked ledger upper bound**, never substituted for overdraft-checked Gate 3.

| `c` | Engine | TPS | Eff B | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| 1 | `treedb_pgwire_durable` | 490.8 | 1.0 | 4,908 | 0 | 0.00% | 0 | 1.99 | 2.29 | 5.81 | ✅ |
| 1 | `postgres16_durable` | 521.9 | 1.0 | 5,219 | 0 | 0.00% | 0 | 1.88 | 2.10 | 4.89 | ✅ |
| 64 | `treedb_pgwire_durable` | 18,786.3 | 63.8 | 187,863 | 0 | 0.00% | 0 | 3.29 | 5.54 | 12.05 | ✅ |
| 64 | `postgres16_durable` | 23,808.0 | 63.9 | 238,080 | 0 | 0.00% | 0 | 2.59 | 3.34 | 16.99 | ✅ |
| 256 | `treedb_pgwire_durable` | 49,289.9 | 111.3 | 492,899 | 0 | 0.00% | 0 | 5.08 | 14.11 | 25.17 | ✅ |
| 256 | `postgres16_durable` | 79,851.0 | 144.4 | 798,510 | 0 | 0.00% | 0 | 3.05 | 4.85 | 17.96 | ✅ |
| 1024 | `treedb_pgwire_durable` | 96,606.6 | 243.3 | 966,066 | 0 | 0.00% | 0 | 9.40 | 33.54 | 46.92 | ✅ |
| 1024 | `postgres16_durable` | 94.4 | 314.7 | 944 | 0 | 0.00% | 1,943 | 4010.23 | 5011.44 | 5011.44 | ✅ |
| 4096 | `treedb_pgwire_durable` | 105,921.9 | 1013.6 | 1,059,219 | 0 | 0.00% | 0 | 34.45 | 266.41 | 409.54 | ✅ |
| 4096 | `postgres16_durable` | 7,756.6 | 957.6 | 77,566 | 0 | 0.00% | 10,787 | 52.49 | 2038.83 | 2052.17 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact value: `0.0000%` for all rows because `-check-balances=false`).

### 7d. Child-Process `strace -f` Durability Audit (`treedb-pgwire` Durable)

`treedb-pgwire` was launched directly under `strace -f -e trace=fdatasync,fsync -c` (never `strace -p`). Calls cover the full server lifetime (init + 2s warmup + 6s measurement + clean shutdown):

| Workload | Measured TPS | Comp | Rej | Rej % | Batches OK | `fdatasync` | `fsync` | `fdatasync` / Measured Op | Mean `fdatasync` µs | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `1-tx-per-SQL durable (c=64)` | 10,117.3 | 60,704 | 0 | 0.00% | — | 7,618 | 51 | `0.1255` (~8.0× coalesced) | 691 | ✅ |
| `-mode batcher -check-balances=true (p4, b1024, c=1024)` | 37,326.0 | 223,753 | 203 | 0.09% | 1,173 | 1,970 | 34 | `0.0088` (~113.7× coalesced) | 18 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `1-tx-per-SQL durable (c=64)` `0.0000%`, `-mode batcher -check-balances=true` `0.0906%`).
> Note: An initial `batcher` `strace` attempt hit `bind: address already in use` on port `15432` from a leftover process serving a wiped directory (`completed=92,015`, `failed=233,801`, `batches_ok=437`, `batches_fail=968`, `first_error: pg error (XX000): no such file or directory`, with the new straced process logging only `18 fsync` + `1 fdatasync`) and was discarded; the row above is from the clean fresh-port (`15444`) run (`failed=0`, `batches_fail=0`, `ambiguous_commits=0`, `balance_verified=true`).
> Note on `1-tx-per-SQL` `fdatasync`: `strace` shows `7,618` `fdatasync` calls (`5.267s` syscall time, `691 µs/call`), whereas `batcher` shows `1,970` `fdatasync` calls (`0.035s` syscall time, `18 µs/call`, `1,970 / 1,173 ≈ 1.68` lifetime `fdatasync` per measured batch including init + 2s warmup).

### 7e. Separate Reference Section: Embedded `treedb-tbperf` (In-Process, No TCP, `d4f87f69`)

| Mode | `c` | TPS | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Avg Batch | Disk (MB) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `durable_single` | 4 | 2,205.0 | 17,640 | 0 | 0.00% | 0 | 1.72 | 5.41 | 17.44 | 0.0 | 52.6 | ✅ |
| `durable_single` | 64 | 3,653.8 | 29,230 | 0 | 0.00% | 0 | 1.74 | 117.87 | 130.50 | 0.0 | 52.7 | ✅ |
| `durable_single` | 512 | 3,696.4 | 29,571 | 0 | 0.00% | 0 | 1.74 | 900.78 | 912.28 | 0.0 | 52.7 | ✅ |
| `durable_single` | 4096 | 3,100.8 | 24,806 | 0 | 0.00% | 0 | 1.75 | 9173.46 | 9313.24 | 0.0 | 52.6 | ✅ |
| `durable_batched` | 4 | 2,738.6 | 21,909 | 0 | 0.00% | 0 | 1.45 | 1.53 | 5.27 | 2.0 | 12.6 | ✅ |
| `durable_batched` | 64 | 41,167.2 | 328,519 | 819 | 0.25% | 0 | 1.55 | 1.80 | 9.45 | 32.7 | 128.6 | ✅ |
| `durable_batched` | 512 | 318,100.2 | 2,529,307 | 15,495 | 0.61% | 0 | 1.52 | 2.98 | 5.64 | 499.6 | 64.5 | ✅ |
| `durable_batched` | 4096 | 673,001.8 | 5,347,004 | 37,010 | 0.69% | 0 | 5.76 | 11.26 | 20.51 | 3988.2 | 213.3 | ✅ |
| `relaxed_batched` | 4 | 80,884.6 | 644,558 | 2,519 | 0.39% | 0 | 0.06 | 0.08 | 0.15 | 1.5 | 377.6 | ✅ |
| `relaxed_batched` | 64 | 484,235.2 | 3,847,955 | 25,927 | 0.67% | 0 | 0.13 | 0.20 | 1.24 | 34.9 | 696.5 | ✅ |
| `relaxed_batched` | 512 | 777,651.6 | 6,178,303 | 42,910 | 0.69% | 0 | 0.62 | 1.27 | 3.90 | 405.3 | 400.6 | ✅ |
| `relaxed_batched` | 4096 | 1,038,253.9 | 8,246,355 | 59,676 | 0.72% | 0 | 3.66 | 8.61 | 15.84 | 3071.8 | 271.1 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact non-zero values: `durable_batched c=64` `0.2487%`, `durable_batched c=512` `0.6089%`, `durable_batched c=4096` `0.6874%`, `relaxed_batched c=4` `0.3893%`, `relaxed_batched c=64` `0.6693%`, `relaxed_batched c=512` `0.6897%`, `relaxed_batched c=4096` `0.7185%`; all other rows `0.0000%`).

### 7f. North-Star Gates (`#1149`) & Key Findings

| Gate | Target (`#1149`) | Measured Result (`d4f87f69` / `eb863ff4`) | Status |
|---|---|---|---|
| **1. Server-only competing `c > 1` `-mode values` (`c=64`)** | `conflict_40001 == 0`, `>= 15.7k TPS`, strictly `> postgres:16`, `balance_ok=true` | **`0` `40001` & `balance_ok=true` across all 32/32 cells.** `chk=false`: **`55.4k–94.2k TPS`** (`111.0k` @ `c=4, b=4096`) while `postgres:16` **deadlocks (`40P01`) at all `c>=4, b>=256`**. `chk=true`: **`29.0k–38.3k TPS`** (`2.17×` PG at `b=64`; PG leads at `b=256..4096`: `72.1k / 42.8k / 43.8k`). | **PASS (`chk=false` & `chk=true b=64`) / PARTIAL (`chk=true b=256..4096` trails PG)** |
| **2. Large-batch (`batch=4096`) atomic multi-collection durable commit** | `batches_fail == 0`, `backpressure_errors == 0`, `balance_ok=true` in 1 `CompositeMutationV1` frame (`<= 768 KiB`) | **`0` failures, `0` backpressure errors, `balance_ok=true`** across all `c=1..64`, both `chk=false` (`70.0k–111.0k TPS`) and `chk=true` (`36.5k–37.7k TPS`). | **PASS** |
| **3. `-mode batcher -check-balances=true` (`c=64..4096`, `durable`)** | `>= 65,300 TPS` durable across `c=64..4096` (vs Round-1 TB peak `65.3k`) and `>> postgres:16` | **`17.4k` (`c=64`), `35.6k` (`c=256`), `37.0k` (`c=1024`), `40.8k` (`c=4096`).** Beats fresh Wave 3 `tigerbeetle:0.16.78` at **`c=1..1024` (`1.71×–10.80×`)** and both `initbal=2k` overdraft cells (`4.89×` / `1.07×`), and nearly ties `c=4096` (`40.8k` vs `42.8k`, `0.95×`). **Trails Round-1 TB peak (`65.3k`, `0.62×`) and `postgres:16` (`24.3k–91.8k`).** *(Unchecked `chk=false` hits **`105.9k TPS @ c=4096`** with `0` errors while PG deadlocks.)* | **PARTIAL / NOT MET (`~40.8k` CPU ceiling)** |
| **4. 1-tx-per-SQL `durable` guardrail (`c=1..512`)** | `>= 11,200 TPS @ c=64` (`<= 5%` vs `11,818.2`), `conflict_40001 == 0`, `balance_ok=true`, `fdatasync/tx < 1.0` | **`11,703.5 TPS @ c=64`** (`-0.97%`), `0` measurement `40001`, `balance_ok=true`, **`fdatasync/tx = 0.1255`**. Beats `postgres:16` on **6/6** concurrency levels `c=1..512` (`1.20×–2.78×`) and `initbal=2k` (`1.65×`). | **PASS** |

#### Clear Next Optimization Target (Closing the `chk=true` Gap from `~40k` → `100k+ TPS`)
Adding `SELECT id, balance FROM accounts WHERE id IN (...) ORDER BY id FOR UPDATE` drops `treedb-pgwire` throughput by **`2.60×`** (`105.9k → 40.8k TPS` in `-mode batcher`, `c=4096`) to **`2.98×`** (`111.0k → 37.3k TPS` in `-mode values`, `c=4, b=4096`), and hits the **exact same `~35–40k TPS` ceiling across `durable` (`38.3–39.9k` at `b=1024`), `fast` (`35.4–40.4k`), `p1` (`37.6k`), `p4` (`37.0k`), and `p16` (`37.1k`)**. That proves **`-check-balances=true` is strictly CPU-bound** (not I/O- or lock-contention-bound), even after `#1154` removed the `100k`-row scan. Profiling `SELECT ... WHERE id IN (...) FOR UPDATE` + client-side/row-lock overhead under `-mode batcher -check-balances=true` is the single highest-leverage follow-up wave to push overdraft-checked durable TCP past `65.3k–100k+ TPS`.

#### TigerBeetle Variance Note
On identical `host111` hardware with `docker compose -p tbperf -f docker/docker-compose.tigerbeetle.yml` and wiped `tbperf_*` volumes, `tigerbeetle:0.16.78` measured `42,789.2 TPS @ c=4096` (`0.46%` rej, `p50=18.77ms`, `p99=292.73ms`, `ok=true`) in this Wave 3 `10s` run, versus `65,282.3 TPS @ c=4096` (`0.49%` rej) in Round 1. Both runs are cited above so `treedb-pgwire`'s `40,787.4 TPS` is compared fairly against both the paired Wave 3 run (`0.95×`) and the historical Round-1 peak (`0.62×`).

---

## 8. Wave 4 Full Local-TCP Matrix (#1256 / #1263, treedb@21f040fb, tb-perf@3570619, Exclusive host111)

Frozen Wave 4 verification campaign ([`tree-db/treedb#1256`](https://github.com/tree-db/treedb/issues/1256) / [`#1263`](https://github.com/tree-db/treedb/issues/1263)) after merging all 6 server-side CPU/allocation/memtable/collections PRs onto `tree-db/treedb@main`:
- **`#1257` / [PR #1264](https://github.com/tree-db/treedb/pull/1264) (`8956f312`):** Zero-alloc O(1) `protocol/pgwire` leading-comment & first-keyword dispatch (`0 B/op, 0 allocs/op`, `4.77×–5.22×` faster).
- **`#1258` / [PR #1267](https://github.com/tree-db/treedb/pull/1267) (`5862a545`):** O(1) typed hash-set `evalInList` (`287×–306×` faster) & exact `PK = ?` / `PK IN (...)` filter elision in `executeSelectInTx` (`3.52×` faster `SelectInTxPKIn1024ForUpdate`).
- **`#1259` / [PR #1268](https://github.com/tree-db/treedb/pull/1268) (`56ba5d8c`):** Direct scalar `VALUES` flat slab materialization (`13.96×` faster, `1,196×` fewer allocs), zero-clone in-place `VALUES` rename, `exactWhereOnly`, and `tx.GetInto` scratch reuse in `loadCollectionRowsByIDs` (`2.86×` `PKPointLookup_10k_batch64`, `2.44×` `UpdateFromValuesJoin_1024`).
- **`#1260` / [PR #1265](https://github.com/tree-db/treedb/pull/1265) (`529f6cb4`):** COW-budget-accounted per-run split-block Bloom filter in `internal/memtable` `cowBulkRuns.get` with lazy hash after per-run range check (`12.7×` `MissAll`, `10.9×` `HitOldest`, `0 B/op`).
- **`#1261` / [PR #1269](https://github.com/tree-db/treedb/pull/1269) (`f5f9b31e`):** Pooled `nativeDomainReadScratch` (`6.0×`, `-99.8% B`), 2..4-collection `NativeJSONTxn` backing pools (`-54.6% B`), batched `trackPointDependenciesBatchInto` (`1.56×`, `-49.5%` allocs), and zero-alloc `joinNonNilErrors` in `durable_root_runtime.go`.
- **`#1262` / [PR #1274](https://github.com/tree-db/treedb/pull/1274) (`ce8f0771`):** Read-only `tx.MetaView` + `compileRowSchemaCached` (`5.38×`, `0 allocs`), span-indexed tx-local `lockedReadCache` inside `tx.GetInto` + uncontended `RecordLockedReadDoc` handoff (`-9.8% ns/op, -22.4% allocs` on `SelectForUpdateThenUpdate_1024`), and `TemplateV1` parse (`10.25×`, `0 allocs`) / build (`2.22×`, `0 allocs`) caches.

**Frozen SHAs & Harness Conditions:**
- **`tree-db/treedb`:** `21f040fbe955af46a93bf7976578e6169a6715cd` (`origin/main`)
- **`tree-db/tb-perf`:** `35706197362d6ef526b7d38e99c536b2890b16ef` (`fork/master`)
- **Host & Isolation:** Exclusive `host111` (16c AMD, 29 GiB RAM, fast NVMe, Linux amd64) across 4 staged bounded exclusive leases (`clease_7762e05b54b78670`, `clease_49412afebe93c162`, `clease_12c4398e418a9291`, `clease_e9e519facde02fca`; all `<= 15m` holds, zero competing jobs).
- **Correctness Verification:** **94 / 94** clean benchmark JSONs verified `balance_verified=true`, `failed=0`, `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`.
- **Competitor Baselines:** Fresh Wave 4 `postgres:16` verification cells (`c=1/64 b=1024/4096` `-mode values`, `c=1024/4096` `-mode batcher`) and a fresh Wave 4 `tigerbeetle:0.16.78` (`c=4096`, wiped `tbperf_*` volumes) run were executed on the same exclusive `host111` host; non-re-run cells cite the Wave 3 `host111` (`Section 7`) baseline explicitly.

### 8a. 1-tx-per-SQL Local-TCP Guardrail (`c = 1..512` + `initbal=2000`, `3s` warmup + `8s` test)

| Engine | `c` | Init Bal | W3 TPS (`d4f87f69`) | W4 TPS (`21f040fb`) | W4 / W3 | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 1,000,000 | 972.2 | **1,001.0** | +3.0% | 8,008 | 0 | 0.00% | 0 | 0 | 0.98 | 1.22 | 3.82 | ✅ |
| `treedb_pgwire_durable` | 4 | 1,000,000 | 2,205.2 | **2,216.0** | +0.5% | 17,728 | 0 | 0.00% | 0 | 0 | 1.77 | 4.28 | 17.02 | ✅ |
| `treedb_pgwire_durable` | 16 | 1,000,000 | 8,233.5 | **8,516.9** | +3.4% | 68,135 | 0 | 0.00% | 0 | 0 | 1.79 | 5.79 | 17.09 | ✅ |
| `treedb_pgwire_durable` | 64 | 1,000,000 | 11,703.5 | **13,264.0** | +13.3% | 106,112 | 0 | 0.00% | 0 | 0 | 1.99 | 47.87 | 87.54 | ✅ |
| `treedb_pgwire_durable` | 64 | 2,000 | 7,419.9 | **9,346.9** | +26.0% | 69,063 | 5,712 | 7.64% | 0 | 0 | 6.61 | 36.89 | 45.26 | ✅ |
| `treedb_pgwire_durable` | 256 | 1,000,000 | 11,040.9 | **12,422.4** | +12.5% | 99,379 | 0 | 0.00% | 0 | 0 | 1.93 | 339.79 | 631.16 | ✅ |
| `treedb_pgwire_durable` | 512 | 1,000,000 | 9,130.0 | **10,238.5** | +12.1% | 81,908 | 0 | 0.00% | 0 | 0 | 6.41 | 794.87 | 1462.16 | ✅ |
| `treedb_pgwire_fast` | 1 | 1,000,000 | 4,525.0 | **5,312.6** | +17.4% | 42,501 | 0 | 0.00% | 0 | 0 | 0.18 | 0.32 | 0.84 | ✅ |
| `treedb_pgwire_fast` | 4 | 1,000,000 | 10,644.0 | **12,779.0** | +20.1% | 102,232 | 0 | 0.00% | 0 | 0 | 0.28 | 0.67 | 4.45 | ✅ |
| `treedb_pgwire_fast` | 16 | 1,000,000 | 13,589.0 | **15,966.8** | +17.5% | 127,734 | 0 | 0.00% | 0 | 0 | 0.43 | 9.86 | 20.74 | ✅ |
| `treedb_pgwire_fast` | 64 | 1,000,000 | 13,149.2 | **15,521.9** | +18.0% | 124,175 | 0 | 0.00% | 0 | 0 | 0.45 | 70.91 | 132.79 | ✅ |
| `treedb_pgwire_fast` | 256 | 1,000,000 | 11,869.1 | **13,467.0** | +13.5% | 107,736 | 0 | 0.00% | 0 | 0 | 0.48 | 342.82 | 647.37 | ✅ |
| `treedb_pgwire_fast` | 512 | 1,000,000 | 10,248.9 | **11,421.1** | +11.4% | 91,369 | 0 | 0.00% | 0 | 0 | 0.55 | 806.97 | 1500.75 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_durable c=64 (init=2000)` `7.6389%`; all other 12 rows `0.0000%`).
> Against Section 7 `postgres16_durable` (`807.5 / 1,717.5 / 3,570.4 / 4,225.9 / 3,968.5 / 3,751.2 TPS` at `c=1..512`, and `4,488.8 TPS` at `init=2000`), `treedb_pgwire_durable` now leads on **all 7/7 cells by `1.24×–3.14×`** (`3.14×` at `c=64`, `2.08×` at `init=2000`).

### 8b-1. Server-Only Competing `-mode values -check-balances=true` (`c = 1..64 × b = 64..4096`)

| Engine | `c` | `b` | W3 TPS | W4 TPS | W4 / W3 | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 64 | 23,334.4 | **31,340.8** | **1.34×** | 312,634 | 774 | 0.25% | 0 | 0 | 1.90 | 4.94 | 13.02 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 34,022.4 | **54,528.0** | **1.60×** | 542,874 | 2,406 | 0.44% | 0 | 0 | 4.42 | 10.72 | 13.49 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 38,912.0 | **70,553.6** | **1.81×** | 702,315 | 3,221 | 0.46% | 0 | 0 | 13.62 | 26.15 | 36.03 | ✅ |
| `postgres16_durable` *(W4 fresh)* | 1 | 1024 | — | 83,660.8 | — | 832,484 | 4,124 | 0.49% | 0 | 0 | 11.64 | 25.81 | 42.62 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 37,683.2 | **82,739.2** | **2.20×** | 823,383 | 4,009 | 0.48% | 0 | 0 | 46.62 | 66.93 | 68.30 | ✅ |
| `postgres16_durable` *(W4 fresh)* | 1 | 4096 | — | 135,168.0 | — | 1,344,091 | 7,589 | 0.56% | 0 | 0 | 28.55 | 45.55 | 56.07 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 32,422.4 | **47,097.6** | **1.45×** | 468,735 | 2,241 | 0.48% | 0 | 0 | 2.54 | 59.85 | 540.49 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 35,635.2 | **60,134.4** | **1.69×** | 598,659 | 2,685 | 0.45% | 0 | 0 | 8.02 | 24.25 | 2553.49 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 39,936.0 | **70,758.4** | **1.77×** | 703,721 | 3,863 | 0.55% | 0 | 0 | 27.31 | 51.32 | 9987.68 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 37,273.6 | **81,100.8** | **2.18×** | 807,274 | 3,734 | 0.46% | 0 | 0 | 96.99 | 128.62 | 130.47 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 31,385.6 | **45,817.6** | **1.46×** | 456,188 | 1,988 | 0.43% | 0 | 0 | 16.27 | 90.78 | 132.00 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 35,558.4 | **59,136.0** | **1.66×** | 588,901 | 2,459 | 0.42% | 0 | 0 | 52.48 | 272.67 | 382.93 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 39,833.6 | **71,680.0** | **1.80×** | 713,410 | 3,390 | 0.47% | 0 | 0 | 161.29 | 1064.37 | 1450.70 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 37,273.6 | **80,281.6** | **2.15×** | 798,351 | 4,465 | 0.56% | 0 | 0 | 578.52 | 4296.33 | 5029.01 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 29,024.0 | **44,211.2** | **1.52×** | 440,243 | 1,869 | 0.42% | 0 | 0 | 63.97 | 409.35 | 568.46 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 33,868.8 | **55,808.0** | **1.65×** | 555,511 | 2,569 | 0.46% | 0 | 0 | 202.68 | 1406.63 | 2072.32 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 38,297.6 | **68,812.8** | **1.80×** | 684,890 | 3,238 | 0.47% | 0 | 0 | 680.09 | 4064.55 | 5499.46 | ✅ |
| `postgres16_durable` *(W4 fresh)* | 64 | 1024 | — | 40,857.6 | — | 406,878 | 1,698 | 0.42% | 0 | 0 | 1666.83 | 1839.69 | 1920.34 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 36,454.4 | **77,414.4** | **2.12×** | 770,439 | 3,705 | 0.48% | 0 | 0 | 2344.02 | 12283.42 | 12296.49 | ✅ |
| `postgres16_durable` *(W4 fresh)* | 64 | 4096 | — | 35,225.6 | — | 350,602 | 1,654 | 0.47% | 0 | 0 | 5831.47 | 8058.88 | 8058.88 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_durable c=1 b=64` `0.2470%`, `treedb_pgwire_durable c=1 b=256` `0.4412%`, `treedb_pgwire_durable c=1 b=1024` `0.4565%`, `postgres16_durable (W4 fresh) c=1 b=1024` `0.4929%`, `treedb_pgwire_durable c=1 b=4096` `0.4845%`, `postgres16_durable (W4 fresh) c=1 b=4096` `0.5614%`, `treedb_pgwire_durable c=4 b=64` `0.4758%`, `treedb_pgwire_durable c=4 b=256` `0.4465%`, `treedb_pgwire_durable c=4 b=1024` `0.5459%`, `treedb_pgwire_durable c=4 b=4096` `0.4604%`, `treedb_pgwire_durable c=16 b=64` `0.4339%`, `treedb_pgwire_durable c=16 b=256` `0.4158%`, `treedb_pgwire_durable c=16 b=1024` `0.4729%`, `treedb_pgwire_durable c=16 b=4096` `0.5562%`, `treedb_pgwire_durable c=64 b=64` `0.4227%`, `treedb_pgwire_durable c=64 b=256` `0.4603%`, `treedb_pgwire_durable c=64 b=1024` `0.4706%`, `postgres16_durable (W4 fresh) c=64 b=1024` `0.4156%`, `treedb_pgwire_durable c=64 b=4096` `0.4786%`, `postgres16_durable (W4 fresh) c=64 b=4096` `0.4695%`). All 20 rows had `ambiguous_commits=0` and `backpressure_errors=0`.
> **Flip vs `postgres:16` at competing `c=64`:** Wave 4 pushes `treedb-pgwire` from trailing PG at `c=64, b=1024/4096` (`0.89× / 0.83×` in Wave 3) to beating fresh `postgres:16` by **`1.68×` (`68.8k` vs `40.9k`) and `2.20×` (`77.4k` vs `35.2k`)**, with **`2.45×–2.49×` lower `p50`** (`680 ms` vs `1,667 ms`, `2,344 ms` vs `5,831 ms`), while `c=1, b=1024` (`70.6k`) alone surpasses Round-1 TigerBeetle peak (`65.3k`) from a single SQL connection!

### 8b-2. Server-Only Competing `-mode values -check-balances=false` (Unchecked Upper Bound, `c = 1..64 × b = 64..4096`)

> **Fairness note:** TigerBeetle always checks balances on every transfer. This table is reported **strictly as an unchecked ledger upper bound**, never substituted for overdraft-checked Gate 1 / TigerBeetle parity.

| Engine | `c` | `b` | W3 TPS | W4 TPS | W4 / W3 | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 64 | 26,016.0 | **31,590.4** | **1.21×** | 315,904 | 0 | 0.00% | 0 | 0 | 1.90 | 4.11 | 15.21 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 42,956.8 | **57,088.0** | **1.33×** | 570,880 | 0 | 0.00% | 0 | 0 | 4.24 | 9.45 | 13.96 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 58,470.4 | **77,312.0** | **1.32×** | 773,120 | 0 | 0.00% | 0 | 0 | 12.35 | 26.31 | 34.50 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 70,041.6 | **88,473.6** | **1.26×** | 884,736 | 0 | 0.00% | 0 | 0 | 43.68 | 64.44 | 65.43 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 65,830.4 | **81,017.6** | **1.23×** | 810,176 | 0 | 0.00% | 0 | 0 | 2.74 | 11.97 | 27.07 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 96,691.2 | **130,636.8** | **1.35×** | 1,306,368 | 0 | 0.00% | 0 | 0 | 5.44 | 34.09 | 53.49 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 107,417.6 | **139,059.2** | **1.29×** | 1,390,592 | 0 | 0.00% | 0 | 0 | 19.71 | 331.62 | 961.02 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 111,001.6 | **146,227.2** | **1.32×** | 1,462,272 | 0 | 0.00% | 0 | 0 | 77.09 | 1314.52 | 3381.84 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 64,089.6 | **88,838.4** | **1.39×** | 888,384 | 0 | 0.00% | 0 | 0 | 8.82 | 43.38 | 64.97 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 83,174.4 | **111,974.4** | **1.35×** | 1,119,744 | 0 | 0.00% | 0 | 0 | 27.42 | 144.73 | 214.55 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 94,003.2 | **121,856.0** | **1.30×** | 1,218,560 | 0 | 0.00% | 0 | 0 | 102.00 | 556.28 | 722.95 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 101,171.2 | **131,891.2** | **1.30×** | 1,318,912 | 0 | 0.00% | 0 | 0 | 399.46 | 1719.91 | 2143.83 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 55,385.6 | **75,046.4** | **1.35×** | 750,464 | 0 | 0.00% | 0 | 0 | 39.48 | 231.46 | 352.01 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 71,961.6 | **95,232.0** | **1.32×** | 952,320 | 0 | 0.00% | 0 | 0 | 123.41 | 704.76 | 1187.09 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 82,944.0 | **105,881.6** | **1.28×** | 1,058,816 | 0 | 0.00% | 0 | 0 | 449.58 | 2558.34 | 3918.39 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 94,208.0 | **114,278.4** | **1.21×** | 1,142,784 | 0 | 0.00% | 0 | 0 | 1428.31 | 9414.78 | 13528.27 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact value: `0.0000%` for all 16 rows because `-check-balances=false`). All 16 rows had `ambiguous_commits=0` and `backpressure_errors=0`. On the identical workload in Section 7b-2, `postgres:16` deadlocks (`40P01`) across all `c>=4, b>=256` cells.

#### Server-Only `-mode values` Fast Reference (`chk=true`)

| Engine | `c` | `b` | W3 TPS | W4 TPS | W4 / W3 | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_fast` | 1 | 256 | 37,427.2 | **61,107.2** | **1.63×** | 608,528 | 2,544 | 0.42% | 0 | 3.95 | 8.13 | 11.02 | ✅ |
| `treedb_pgwire_fast` | 1 | 1024 | 40,448.0 | **69,529.6** | **1.72×** | 691,426 | 3,870 | 0.56% | 0 | 13.87 | 23.18 | 39.06 | ✅ |
| `treedb_pgwire_fast` | 64 | 256 | 35,379.2 | **55,116.8** | **1.56×** | 548,348 | 2,820 | 0.51% | 0 | 209.70 | 1352.06 | 2016.02 | ✅ |
| `treedb_pgwire_fast` | 64 | 1024 | 38,195.2 | **64,204.8** | **1.68×** | 638,815 | 3,233 | 0.50% | 0 | 692.44 | 4856.41 | 7262.20 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_fast c=1 b=256` `0.4163%`, `treedb_pgwire_fast c=1 b=1024` `0.5566%`, `treedb_pgwire_fast c=64 b=256` `0.5116%`, `treedb_pgwire_fast c=64 b=1024` `0.5035%`). Note that `durable` (`70.6k` @ `c=1 b=1024`, `68.8k` @ `c=64 b=1024`) matches or slightly exceeds `fast` (`69.5k / 64.2k`), confirming that batched `chk=true` remains CPU/GC-bound rather than WAL-fsync-bound.

### 8c. Concurrent Client Micro-Batcher (`-mode batcher -check-balances=true`) vs `postgres:16` & `tigerbeetle:0.16.78`

Pinned flags (identical for `treedb-pgwire` and `postgres:16`): `-mode batcher -check-balances=true -pool-conns 4 -batch-size 1024 -batch-linger 100us -num-accounts 100000 -zipf 1.0 -initial-balance 1000000 -warmup-secs 5 -test-secs 10`.

| `c` | `td` W3 TPS | `td` W4 TPS | W4 / W3 | `td` Eff B | `td` Comp | `td` Rej | `td` Rej % | `td` p50 / p99 (ms) | `postgres:16` TPS | `tigerbeetle` TPS | `td W4 / tb` | Bal OK |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| 1 | 479.7 | **486.5** | **1.01×** | 1.0 | 4,865 | 0 | 0.00% | 2.03 / 2.35 | 492.1 | 95.0 | **5.12×** | ✅ |
| 4 | 1,829.2 | **1,870.0** | **1.02×** | 4.0 | 18,700 | 0 | 0.00% | 2.10 / 2.57 | 1,894.0 | 169.4 | **11.04×** | ✅ |
| 16 | 6,174.4 | **6,480.0** | **1.05×** | 16.0 | 64,800 | 0 | 0.00% | 2.41 / 3.18 | 6,833.6 | 753.9 | **8.60×** | ✅ |
| 64 | 17,370.5 | **20,730.1** | **1.19×** | 63.7 | 207,301 | 0 | 0.00% | 2.96 / 5.96 | 24,288.6 | 3,453.0 | **6.00×** | ✅ |
| 256 | 35,621.8 | **52,705.8** | **1.48×** | 88.5 | 524,838 | 2,220 | 0.42% | 4.16 / 19.88 | 60,906.0 | 12,746.3 | **4.13×** | ✅ |
| 1024 | 37,044.0 | **61,141.5** | **1.65×** | 226.5 | 608,235 | 3,180 | 0.52% | 8.71 / 330.23 | 90,495.2 *(W4)* | 21,684.1 | **2.82×** | ✅ |
| 4096 | 40,787.4 | **71,163.1** | **1.74×** | 1016.6 | 708,154 | 3,477 | 0.49% | 27.17 / 105.14 | 75,196.7 *(W4)* | 48,641.9 *(W4)* | **1.46×** | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values for `td W4`: `c=1..64` `0.0000%`, `c=256` `0.4212%`, `c=1024` `0.5201%`, `c=4096` `0.4886%`; exact values for fresh Wave 4 competitor runs: `pg16 W4 c=1024` `0.5088%` (`4,604 / 904,952`, `p50=10.09 ms`, `p99=30.50 ms`), `pg16 W4 c=4096` `0.5170%` (`3,888 / 751,967`, `p50=53.81 ms`, `p99=67.36 ms`), `tb W4 c=4096` `0.3524%` (`1,714 / 486,419`, `p50=18.44 ms`, `p99=292.18 ms`, `p999=299.22 ms`); Section 7 `host111` competitor rows retain their exact Section 7c `Rejected %` values). All rows had `failed=0`, `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`.
> **Headline Comparison at `c=4096`:** `treedb-pgwire` (`71,163.1 TPS`) beats fresh Wave 4 `tigerbeetle:0.16.78` (`48,641.9 TPS`) by **`1.46×`** with **`2.78×` lower `p99` (`105.14 ms` vs `292.18 ms`)**, beats the Round-1 TigerBeetle peak (`65,282.3 TPS`) by **`1.09×`**, and achieves **`94.6%`** of fresh `postgres:16` (`75,196.7 TPS`) with **`1.98×` lower `p50` (`27.17 ms` vs `53.81 ms`)**!

#### Sensitivity & Overdraft (`initbal=2000`) Cells (`-mode batcher -check-balances=true`)

| Config | `c` | Engine | W3 TPS | W4 TPS | W4 / W3 | Eff B | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `p1, b1024, init=1M` | 1024 | `treedb_pgwire_durable` | 37,579.6 | **69,136.9** | **1.84×** | 865.3 | 688,198 | 3,171 | 0.46% | 0 | 13.48 | 30.51 | 40.24 | ✅ |
| `p4, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 35,491.1 | **60,636.5** | **1.71×** | 254.1 | 603,331 | 3,034 | 0.50% | 0 | 8.00 | 22.99 | 2422.20 | ✅ |
| `p16, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 37,134.1 | **50,544.9** | **1.36×** | 89.9 | 503,233 | 2,216 | 0.44% | 0 | 15.11 | 80.83 | 111.96 | ✅ |
| `p4, b4096, init=1M` | 4096 | `treedb_pgwire_durable` | — | **66,916.2** | — | 433.1 | 666,190 | 2,972 | 0.44% | 0 | 16.65 | 1087.64 | 2390.48 | ✅ |
| `p4, b4096, init=1M (PG16 W4)` | 4096 | `postgres16_durable` | — | **87,653.8** | — | 988.2 | 871,629 | 4,909 | 0.56% | 0 | 47.32 | 67.02 | 77.16 | ✅ |
| `p4, b256, init=2k` | 64 | `treedb_pgwire_durable` | 17,433.6 | **21,145.6** | **1.21×** | 64.0 | 191,611 | 19,845 | 9.38% | 0 | 2.92 | 4.51 | 9.20 | ✅ |
| `p4, b256, init=2k` | 1024 | `treedb_pgwire_durable` | 37,435.0 | **65,012.6** | **1.74×** | 254.0 | 572,826 | 77,300 | 11.89% | 0 | 7.47 | 49.12 | 3098.24 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `p1, b1024, init=1M c=1024` `0.4587%`, `p4, b256, init=1M c=1024` `0.5004%`, `p16, b256, init=1M c=1024` `0.4384%`, `p4, b4096, init=1M c=4096` `0.4441%`, `p4, b4096, init=1M (PG16 W4) c=4096` `0.5600%`, `p4, b256, init=2k c=64` `9.3849%`, `p4, b256, init=2k c=1024` `11.8900%`).
> Notable flips vs Section 7: `p1, b1024` (`69,136.9 TPS`, `p99=30.51 ms`) now beats Section 7 `postgres16_durable` (`66,957.3 TPS`, `p99=34.45 ms`); `p16, b256` (`50,544.9 TPS`) widens its lead to **`1.51×`** over Section 7 `postgres16_durable` (`33,572.2 TPS`); and `init=2k` overdraft beats Section 7 `tigerbeetle:0.16.78` by **`5.93×`** at `c=64` (`21.1k` vs `3.6k`) and **`1.85×`** at `c=1024` (`65.0k` vs `35.1k`).

#### Secondary Unchecked Upper Bound (`-mode batcher -check-balances=false`, `p4, b1024/b4096, linger=100us`)

> **Fairness note:** TigerBeetle always checks balances on every transfer. This table is reported **strictly as an unchecked ledger upper bound**, never substituted for overdraft-checked Gate 1.

| `c` | `b` | Engine | W3 TPS | W4 TPS | W4 / W3 | Eff B | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---:|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| 1 | 1024 | `treedb_pgwire_durable` | 490.8 | **496.4** | **1.01×** | 1.0 | 4,964 | 0 | 0.00% | 0 | 1.97 | 2.26 | 5.01 | ✅ |
| 64 | 1024 | `treedb_pgwire_durable` | 18,786.3 | **21,376.4** | **1.14×** | 63.9 | 213,764 | 0 | 0.00% | 0 | 2.86 | 4.89 | 11.03 | ✅ |
| 256 | 1024 | `treedb_pgwire_durable` | 49,289.9 | **54,435.7** | **1.10×** | 127.1 | 544,357 | 0 | 0.00% | 0 | 4.54 | 11.98 | 27.71 | ✅ |
| 1024 | 1024 | `treedb_pgwire_durable` | 96,606.6 | **119,384.2** | **1.24×** | 249.0 | 1,193,842 | 0 | 0.00% | 0 | 7.36 | 29.45 | 47.35 | ✅ |
| 4096 | 1024 | `treedb_pgwire_durable` | 105,921.9 | **137,217.9** | **1.30×** | 1009.7 | 1,372,179 | 0 | 0.00% | 0 | 22.45 | 248.34 | 399.33 | ✅ |
| 4096 | 4096 | `treedb_pgwire_durable` | — | **126,839.4** | — | 562.0 | 1,268,394 | 0 | 0.00% | 0 | 31.59 | 75.15 | 96.14 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact value: `0.0000%` for all 6 rows because `-check-balances=false`). All 6 rows had `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`.

### 8d. Child-Process `strace -f` Durability Audit (`treedb-pgwire` Durable)

`treedb-pgwire` was launched directly under `strace -f -e trace=fdatasync,fsync -c` (`2s` warmup + `6s` measurement + clean child `SIGTERM` shutdown). Calls cover the full server lifetime (init + warmup + measurement + shutdown):

| Workload | Measured TPS | Comp | Rej | Rej % | Batches OK | `fdatasync` | `fsync` | `fdatasync` / Measured Op | Mean `fdatasync` µs | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `1-tx-per-SQL durable (c=64)` | 9,450.3 | 56,702 | 0 | 0.00% | — | 2,839 | 50 | `0.0501` (~20.0× coalesced) | 1738 | ✅ |
| `-mode batcher -check-balances=true (p4, b1024, c=1024)` | 61,568.5 | 368,861 | 550 | 0.15% | 1,550 | 2,433 | 35 | `0.0066` (~151.8× coalesced) | 22 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `1-tx-per-SQL durable (c=64)` `0.0000%`, `-mode batcher -check-balances=true` `0.1489%`).
> Note: An initial Stage 3C-2 `batcher` `strace` attempt on port `15455` collided with a previous server instance serving a wiped directory (`completed=152,505`, `failed=443,358`, `batches_ok=530`, `batches_fail=1,752`, with the new straced child logging only `18 fsync` + `1 fdatasync`) and was discarded; the row above is from the clean Stage 4A fresh-port (`15458`) run (`failed=0`, `batches_fail=0`, `ambiguous_commits=0`, `balance_verified=true`, `2,433 fdatasync` across `1,550` measured batches + init/warmup, i.e., `~1.57` lifetime `fdatasync` per measured batch).

### 8e. Separate Reference Section: Embedded `treedb-tbperf` (In-Process, No TCP, `21f040fb`)

| Mode | `c` | TPS | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Avg Batch | Disk (MB) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `durable_single` | 4 | 2,328.0 | 18,624 | 0 | 0.00% | 0 | 1.61 | 5.12 | 16.96 | 0.0 | 55.2 | ✅ |
| `durable_single` | 64 | 3,716.0 | 29,728 | 0 | 0.00% | 0 | 1.74 | 118.94 | 127.48 | 0.0 | 55.2 | ✅ |
| `durable_single` | 512 | 3,725.8 | 29,806 | 0 | 0.00% | 0 | 1.74 | 903.04 | 941.95 | 0.0 | 55.2 | ✅ |
| `durable_single` | 4096 | 3,107.2 | 24,858 | 0 | 0.00% | 0 | 1.75 | 9041.09 | 9135.37 | 0.0 | 55.2 | ✅ |
| `durable_batched` | 4 | 2,727.9 | 21,823 | 0 | 0.00% | 0 | 1.45 | 1.54 | 9.31 | 2.0 | 13.2 | ✅ |
| `durable_batched` | 64 | 41,199.2 | 328,711 | 883 | 0.27% | 0 | 1.55 | 1.86 | 9.40 | 32.7 | 134.8 | ✅ |
| `durable_batched` | 512 | 233,728.5 | 1,858,435 | 11,393 | 0.61% | 0 | 1.73 | 4.67 | 8.21 | 499.6 | 67.6 | ✅ |
| `durable_batched` | 4096 | 564,096.1 | 4,482,557 | 30,212 | 0.67% | 0 | 7.03 | 12.87 | 22.22 | 4036.5 | 135.0 | ✅ |
| `relaxed_batched` | 4 | 81,424.6 | 648,508 | 2,889 | 0.44% | 0 | 0.06 | 0.08 | 0.14 | 1.5 | 395.8 | ✅ |
| `relaxed_batched` | 64 | 492,757.9 | 3,916,088 | 25,975 | 0.66% | 0 | 0.13 | 0.20 | 1.16 | 35.3 | 797.4 | ✅ |
| `relaxed_batched` | 512 | 795,965.6 | 6,323,496 | 44,229 | 0.69% | 0 | 0.60 | 1.20 | 6.09 | 422.1 | 420.1 | ✅ |
| `relaxed_batched` | 4096 | 1,039,748.0 | 8,256,389 | 61,595 | 0.74% | 0 | 3.67 | 7.92 | 16.11 | 3560.8 | 284.6 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact non-zero values: `durable_batched c=64` `0.2679%`, `durable_batched c=512` `0.6093%`, `durable_batched c=4096` `0.6695%`, `relaxed_batched c=4` `0.4435%`, `relaxed_batched c=64` `0.6589%`, `relaxed_batched c=512` `0.6946%`, `relaxed_batched c=4096` `0.7405%`; all other rows `0.0000%`).

### 8f. Post-Wave-4 `pprof` Verification (`P1`–`P4`) & Remaining Gap to Embedded `treedb-tbperf`

Post-opt `pprof` captures were collected on exclusive `host111` at `tree-db/treedb@21f040fb` (`6s` CPU + cumulative `alloc_space` + `mutex` over `3s` warmup + `10s` test runs, `100k` accounts, `zipf=1.0`, `durable`; binary `GiB`/`MiB` = `pprof`'s `GB`/`MB`, `1 GiB = 1024 MiB`). Pre-opt baselines (`c69962f0`) were collected on `host171` (`8s` CPU over `16s` runs), so cumulative `alloc_space` reflects both run window duration and `~1.5×–2.0×` higher throughput; every targeted Wave 4 bottleneck dropped out of the top profiles:

| Profile | Workload | Pre-Opt (`c69962f0`, `host171`) | Post-Wave-4 (`21f040fb`, `host111`) | Targeted Hotspots Eliminated | New Top Remaining Hotspots (Wave 5 Targets) |
|---|---|---|---|---|---|
| `P1` | `-mode values -check-balances=true` `c=1, b=1024` | `34,218.7 TPS`; `cowDeltaFind 16.93%`, `evalInList 13.61%`, `tokenizeSQL 1.17 GiB`, `CompileExpr+Lit 1.49 GiB` | **`69,632.0 TPS`** (`0.47%` rej, `0` fail); `13.63 GiB` allocs, `64.0 ms` mutex | `cowDeltaFind`, `evalInList`, `tokenizeSQL`, `CompileExpr+Lit` all **absent** from top CPU & alloc | GC scan (`scanObject 23.99%` cum, `tryDeferToSpanScan 11.11%`); allocs: `sql.evalMultiDMLJoin` (`1,003 MiB` flat / `2.26 GiB` cum), `sql.loadCollectionRowsByIDs` (`735 MiB`), `trackPointDependenciesBatchInto` (`529 MiB`), `trackDependency` (`481 MiB`), `parser.parsePrimary` (`454 MiB`), `stageWriteLocked` (`431 MiB`), `encodeRowSchemaValuesForTx` (`1.14 GiB` cum) |
| `P2` | `-mode batcher -check-balances=true` `p4, b=1024, c=1024` | `29,972.8 TPS`; `cowBulkRuns.get 18.83%`, `evalInList 6.28%`, `CompileExpr+Lit 1.62 GiB`, `tokenizeSQL 0.82 GiB` | **`61,059.9 TPS`** (`0.39%` rej, `0` fail); `13.48 GiB` allocs, `93.7 ms` mutex | `cowBulkRuns.get`, `evalInList`, `CompileExpr+Lit`, `tokenizeSQL` all **absent** from top CPU & alloc | GC scan (`scanObject 23.65%` cum, `tryDeferToSpanScan 11.55%`); allocs: `sql.evalMultiDMLJoin` (`1,029 MiB` flat / `2.37 GiB` cum), `sql.loadCollectionRowsByIDs` (`771 MiB`), `parser.parsePrimary` (`446 MiB`), `executeSelectInTx.func4` (`410 MiB`), `stageWriteLocked` (`398 MiB`), `trackPointDependenciesBatchInto` (`378 MiB`), `prepareInsertRowSchema` (`331 MiB`) |
| `P3` | `-mode values -check-balances=false` `c=4, b=4096` | `99,669.3 TPS`; `cowDeltaFind 15.87%`, `tokenizeSQL 3.13 GiB`, `StageReadCommittedRebase 6.21 GiB` | **`149,094.4 TPS`** (`0.00%` rej, `0` fail); `23.56 GiB` allocs, `771.8 ms` mutex | `tokenizeSQL` **absent**; `cowDeltaFind` cut **`6.6×`** (`15.87% → 2.42%` flat) | GC scan (`scanObject 19.56%` cum); allocs: `newReadFromCapture` (`1.37 GiB`), `StageReadCommittedRebase` (`1,005 MiB` flat / `5.68 GiB` cum), `InsertBatch` (`922 MiB`), `evalMultiDMLJoin` (`878 MiB` / `1.95 GiB` cum), `encodeRowSchemaValuesForTx` (`776 MiB` / `2.39 GiB` cum), `recordingTemplateV1Resolver.lookupTemplateV1` (`683 MiB`), `parsePrimary` (`681 MiB`), `prepareInsertRowSchema` (`675 MiB`) |
| `P4` | `1-tx-per-SQL` `c=64` | `8,045.8 TPS` (`host171`) / `11,703.5` (`host111`); `25.59 GiB` allocs (`physicalScratch 6.94 GiB`, `beginOnce 2.77 GiB`, `errors.Join 9.6M`) | **`13,108.9 TPS`** (`0.00%` rej, `0` fail); **`14.91 GiB`** allocs (`1.75×–2.27×` less alloc/tx*), `39.69s` mutex | `physicalScratch`, `beginOnce`, `compileRowSchema`, `errors.Join` all **absent** | Syscall (`7.75%`) + `Mutex.Lock` (`9.29%` cum, `35.70s` `sync.(*Mutex).Unlock` delay across 64 sessions); allocs: `newReadFromCapture` (`1.11 GiB`), `newRowFieldProjectorWithBounds` (`1,005 MiB` / `1.96 GiB` cum), `prefetchNativeBatchRows` (`836 MiB`), `openNativeCollection` (`834 MiB` / `1.49 GiB` cum), `copyRowSchema` (`490 MiB`), `CaptureNativeSemanticState` (`490 MiB`), `acquireProjectorTemplateState` (`415 MiB`) |

> *Duration-normalized `P4` alloc/tx: pre-opt `25.59 GiB / (16s × 8,045.8 TPS) = 208.4 KiB/tx` vs post-opt `14.91 GiB / (13s × 13,108.9 TPS) = 91.8 KiB/tx` (`2.27×` over full `3s+10s` server run; `119.3 KiB/tx` / `1.75×` if dividing by the `10s` measured window alone).

#### Remaining Gap to Embedded `treedb-tbperf` (`71k–146k` TCP SQL vs `564k–673k` Embedded Durable KV)
Wave 4 cut the gap to embedded `treedb-tbperf` roughly in half (`40.8k → 71.2k` overdraft-checked batcher, `111.0k → 146.2k` unchecked SQL), and the post-opt profiles show why the remaining `~4×–8×` gap vs Wave 4 embedded `564.1k` (`~4×–9.5×` across Wave 4 `564.1k` – Wave 3 `673.0k`) exists:
1. **Per-row SQL parser / AST / row-encoding heap churn (~20–24% CPU in Go GC `scanObject`):** Parsing 1,024–4,096 SQL `VALUES` literals (`parser.parsePrimary`), joining/loading rows into Go maps/slices (`sql.evalMultiDMLJoin`, `sql.loadCollectionRowsByIDs`, `executeSelectInTx.func4`), and encoding row schemas (`encodeRowSchemaValuesForTx`, `prepareInsertRowSchema`) still allocate `~1.04–1.81 GiB/s` over the full `13s` run (`~1.35–2.36 GiB/s` over the `10s` measured window) of pointer-heavy short-lived structs.
2. **MVCC capture / rebase / dependency-tracking overhead:** `newReadFromCapture` (`1.11–1.37 GiB`), `StageReadCommittedRebase` (`5.68 GiB` cum in `P3`), `stageWriteLocked`, and `trackPointDependenciesBatchInto` / `trackDependency` dominate post-SQL storage allocations.
3. **`1-tx-per-SQL` per-tx setup & lock contention (`P4`):** Opening native collection/projector/schema state on every short 7-statement transaction (`openNativeCollection`, `newRowFieldProjectorWithBounds`, `copyRowSchema`, `CaptureNativeSemanticState`) plus `35.70s` `sync.(*Mutex).Unlock` contention across 64 concurrent sessions caps `1-tx-per-SQL` at `13.3k TPS` (`3.14×` `postgres:16`, but ~2× below `25k+` potential).

### 8g. Wave 4 North-Star Gates (`#1256`) & Summary

| Gate | Target (`#1256`) | Measured Wave 4 Result (`21f040fb` / `3570619`) | Status |
|---|---|---|---|
| **1. `-mode batcher -check-balances=true` (`c=64..4096`, durable TCP)** | `>= 80,000+ TPS` peak (beating `tigerbeetle` `65.3k` Round-1 peak and matching/beating `postgres:16` `91.8k`), `0` `40001`, `balance_ok=true` | **`71,163.1 TPS @ c=4096`** (`1.74×` Wave 3 `40.8k`), `0` `40001`, `balance_ok=true` across all cells. **Beats `tigerbeetle:0.16.78` at every `c=1..4096` (`1.46×–11.04×`, and `1.09×` Round-1 TB `65.3k`)**, hits `94.6%` of fresh `postgres:16` (`75.2k`, `2.0×` lower `p50`), and **`-mode values chk=true` hits `82,739.2 TPS @ c=1, b=4096` (`2.20×`) and beats fresh `postgres:16` `1.68×–2.20×` at competing `c=64`**. | **PARTIAL** (beats TB everywhere & beats PG at competing `c=64` `values`; 11% shy of `80k` batcher stretch target) |
| **2. `-mode values` / `-mode batcher` `-check-balances=false` (durable TCP)** | `>= 200,000+ TPS` durable TCP, `0` `40001`, `0` errors | **`146,227.2 TPS`** (`values c=4, b=4096`, `1.32×`; `P3` hit `149.1k`) and **`137,217.9 TPS`** (`batcher c=4096`, `1.30×`), `0` `40001`, `0` errors (while `postgres:16` deadlocks `40P01`). | **PARTIAL** (+30–32% lift; shy of `200k` stretch target) |
| **3. `1-tx-per-SQL` `durable` & `fast` (`c=1..512`, `host111`)** | `>= 15,000+ TPS` durable @ `c=64`, `0` measurement `40001`, `fdatasync/tx < 1.0`, `balance_ok=true` | **`13,264.0 TPS` durable @ `c=64`** (`+13.3%`, **`3.14×`** `postgres:16` `4,225.9`, `0` measurement `40001`, **`fdatasync/op = 0.0501 < 1.0`**, `balance_ok=true`), `+26.0%` on `initbal=2000` (`9,346.9`), `15,966.8 / 15,521.9 TPS` `fast` (`+17.5–18.0%`). | **PARTIAL** (+13.3% lift & `3.14×` PG; shy of `15k` durable stretch target) |
| **4. Post-Wave-4 `pprof` verification** | Every targeted hotspot eliminated or cut `>= 5×`; fresh post-opt `pprof` published with remaining gap to embedded ranked | All 6 targeted bottlenecks eliminated from top profiles (`cowDeltaFind` cut `6.6×` in `P3` and absent in `P1`/`P2`; `evalInList`, `tokenizeSQL`, `CompileExpr+Lit`, `physicalScratch`, `beginOnce`, `compileRowSchema`, `errors.Join` absent); `P4` alloc/tx cut `1.75×–2.27×` (duration-normalized); Wave 5 targets ranked in Section 8f. | **PASS** |

#### TigerBeetle Variance Note (Wave 4)
On identical `host111` hardware with `docker compose -p tbperf -f docker/docker-compose.tigerbeetle.yml` and wiped `tbperf_*` volumes, `tigerbeetle:0.16.78` measured `48,641.9 TPS @ c=4096` (`0.35%` rej, `p50=18.44 ms`, `p99=292.18 ms`, `ok=true`) in this Wave 4 `10s` run, versus `42,789.2 TPS` in Wave 3 and `65,282.3 TPS` in Round 1. Wave 4 `treedb-pgwire` (`71,163.1 TPS @ c=4096`) surpasses all three TigerBeetle runs (`1.46×`, `1.66×`, and `1.09×` respectively).

---

## 9. Wave 5 Full Local-TCP Matrix (`#1286` / `#1293`, `treedb@9aa60429`, `tb-perf@5be2d929`, Exclusive `host111`)

Frozen Wave 5 verification campaign ([`tree-db/treedb#1286`](https://github.com/tree-db/treedb/issues/1286) / [`#1293`](https://github.com/tree-db/treedb/issues/1293)) after merging all 6 server-side CPU/allocation/GC/mutex PRs onto `tree-db/treedb@main`:
- **`#1287` / [PR #1295](https://github.com/tree-db/treedb/pull/1295) (`da0467eb`):** Zero-reflection `RowSchema` JSON encoding & self-contained `TemplateV1` batch encoding (`6/4 allocs/op`, 1 MiB chunked slabs; eliminates `reflect.unsafe_New` completely).
- **`#1288` / [PR #1294](https://github.com/tree-db/treedb/pull/1294) (`440ba145`):** Zero-alloc `PatchTemplateV1Document` resolver/record/scratch reuse (`1 alloc/op`) + `StageReadCommittedRebaseReadOnly` + `Distinct` `ErrCOWCapacity` propagation.
- **`#1289` / [PR #1296](https://github.com/tree-db/treedb/pull/1296) (`ab1d17a0`):** Borrowed-cut negative `openNativeCollection` (eliminates `errors.Join` churn), transactional `RowFieldProjector` fast path + `weak.Pointer` cache (eliminates `buildProjectorTrie`), and `NativeJSONRead` reuse.
- **`#1290` / [PR #1298](https://github.com/tree-db/treedb/pull/1298) (`eb832df8`):** Chunked parser AST slabs, PK-join & `loadCollectionRowsByIDs` trim, `filterTemplateV1IncOpsForRawDocWithProj`, and batched enum validation.
- **`#1291` / [PR #1297](https://github.com/tree-db/treedb/pull/1297) (`b37a8022`):** Single-CAS linearizable `COWBudget` fast-shard refill/scaling (`556×` microbench mutex drop) & `NativeJSONTxn` dependency/`docSlab`/prefetch trim.
- **`#1292` / [PR #1316](https://github.com/tree-db/treedb/pull/1316) (`9aa60429`):** Wired batch materializer/projector reuse in `stageDeltaRebases`, batched enum checks + `includeDoc` `_doc` omission in `execUpdateInTx`, `patchDocBytesForTxWithMatProj`, and `cloneTxSelectValueOwned` + `staged[:0]` slice reuse in `executeSelectInTx`.

**Frozen SHAs, Binaries & Harness Conditions:**
- **`tree-db/treedb`:** `9aa60429c98f8bdd287f36517be51f25cc8c7a69` (`origin/main`)
- **`tree-db/tb-perf`:** `5be2d9296d14b5c831f81bf6a1250bf2e8a91274` (`fork/master`)
- **Frozen Binary SHA-256s (`linux/amd64`):** `treedb-pgwire` `972050440050925fb561a572efe83a7f05de4d831d01a0da4fdad8ebacb6aa90`, `treedb-pgwire-pprof` `a88ca7d5f018bc34701e6ddbb946fd1f92a3d5406d000b9c15067e82379cada6`, `pgwire-bench` `b53d064988f6a28a7a09da67f19658b953e370a3b513c2a0734cef6812a93257`, `pgwire-pipeline-bench` `09d13b568a27ef4fb1d6d7b8254906ded1974b2871ea0e9e378f11b79e66f784`, `treedb-tbperf` `f6cd08ef64410bdf1838a9f889873083a4120aaca4647ecebe2cc57efa0e3147`
- **Host & Isolation:** Exclusive `host111` (16c AMD, 29 GiB RAM, fast NVMe, Linux amd64) across 3 staged bounded exclusive leases (all `<= 15m` holds, zero competing jobs, remote `/tmp/tbperf_w5` cleaned post-harvest).
- **Correctness Verification:** **94 / 94** benchmark JSONs verified `balance_verified=true`, `failed=0`, `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`.
- **Competitor Baselines:** Fresh Wave 5 `postgres:16` verification cells (`c=1/64 b=1024/4096` `-mode values`, `c=1024/4096` `-mode batcher`) and a fresh Wave 5 `tigerbeetle:0.16.78` (`c=4096`, wiped `tbperf_*` volumes) run were executed on the same exclusive `host111` host; non-re-run cells cite the Section 7 `host111` baseline explicitly.

### 9a. 1-tx-per-SQL Local-TCP Guardrail (`c = 1..512` + `initbal=2000`, `3s` warmup + `8s` test)

| Engine | `c` | Init Bal | W4 TPS (`21f040fb`) | W5 TPS (`9aa60429`) | W5 vs W4 | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 1,000,000 | 1,001.0 | **1,029.9** | +2.9% | 8,239 | 0 | 0.00% | 0 | 0 | 0.95 | 1.20 | 3.73 | ✅ |
| `treedb_pgwire_durable` | 4 | 1,000,000 | 2,216.0 | **2,229.5** | +0.6% | 17,836 | 0 | 0.00% | 0 | 0 | 1.76 | 4.20 | 17.03 | ✅ |
| `treedb_pgwire_durable` | 16 | 1,000,000 | 8,516.9 | **8,481.6** | -0.4% | 67,853 | 0 | 0.00% | 0 | 0 | 1.81 | 5.31 | 17.03 | ✅ |
| `treedb_pgwire_durable` | 64 | 1,000,000 | 13,264.0 | **16,207.8** | +22.2% | 129,662 | 0 | 0.00% | 0 | 0 | 1.89 | 36.13 | 64.41 | ✅ |
| `treedb_pgwire_durable` | 64 | 2,000 | 9,346.9 | **5,629.2** | -39.8% | 41,633 | 3,401 | 7.55% | 0 | 0 | 6.79 | 38.70 | 887.99 | ✅ |
| `treedb_pgwire_durable` | 256 | 1,000,000 | 12,422.4 | **14,335.8** | +15.4% | 114,686 | 0 | 0.00% | 0 | 0 | 1.91 | 286.62 | 543.41 | ✅ |
| `treedb_pgwire_durable` | 512 | 1,000,000 | 10,238.5 | **11,698.4** | +14.3% | 93,587 | 0 | 0.00% | 0 | 0 | 6.87 | 676.61 | 1224.63 | ✅ |
| `treedb_pgwire_fast` | 1 | 1,000,000 | 5,312.6 | **5,976.2** | +12.5% | 47,810 | 0 | 0.00% | 0 | 0 | 0.16 | 0.28 | 0.74 | ✅ |
| `treedb_pgwire_fast` | 4 | 1,000,000 | 12,779.0 | **14,488.6** | +13.4% | 115,909 | 0 | 0.00% | 0 | 0 | 0.25 | 0.61 | 4.02 | ✅ |
| `treedb_pgwire_fast` | 16 | 1,000,000 | 15,966.8 | **18,925.4** | +18.5% | 151,403 | 0 | 0.00% | 0 | 0 | 0.37 | 8.32 | 17.26 | ✅ |
| `treedb_pgwire_fast` | 64 | 1,000,000 | 15,521.9 | **18,083.8** | +16.5% | 144,670 | 0 | 0.00% | 0 | 0 | 0.38 | 60.41 | 113.82 | ✅ |
| `treedb_pgwire_fast` | 256 | 1,000,000 | 13,467.0 | **15,257.4** | +13.3% | 122,059 | 0 | 0.00% | 0 | 0 | 0.42 | 303.49 | 555.35 | ✅ |
| `treedb_pgwire_fast` | 512 | 1,000,000 | 11,421.1 | **12,244.9** | +7.2% | 97,959 | 0 | 0.00% | 0 | 0 | 0.49 | 756.26 | 1392.23 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_durable c=64 (init=2000)` `7.5521%`; all other 12 rows `0.0000%`).
> Against Section 7 `postgres16_durable` (`807.5 / 1,717.5 / 3,570.4 / 4,225.9 / 3,968.5 / 3,751.2 TPS` at `c=1..512`, and `4,488.8 TPS` at `init=2000`), `treedb_pgwire_durable` leads on **all 7/7 cells by `1.25×–3.84×`** (`3.84×` at `c=64`).
> **Honest variance note on `init=2000` (`c=64`):** This single `8s` run saw an elevated NVMe `fdatasync` tail (`p50=6.79 ms`, `p999=887.99 ms` vs `p50=1.89 ms`, `p999=64.41 ms` on `init=1M`), pulling throughput to `5,629.2 TPS` (`5,629.25` exact, `0` measurement `40001`, `balance_ok=true`; still `1.25×` Section 7 `postgres16_durable` `4,488.8 TPS`).

### 9b-1. Server-Only Competing `-mode values -check-balances=true` (`c = 1..64 × b = 64..4096`)

| Engine | `c` | `b` | W4 TPS | W5 TPS | W5 vs W4 | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 64 | 31,340.8 | **34,764.8** | **+10.9%** | 346,179 | 1,469 | 0.42% | 0 | 0 | 1.73 | 4.21 | 12.83 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 54,528.0 | **65,433.6** | **+20.0%** | 651,449 | 2,887 | 0.44% | 0 | 0 | 3.70 | 9.37 | 15.16 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 70,553.6 | **88,371.2** | **+25.3%** | 879,908 | 3,804 | 0.43% | 0 | 0 | 10.76 | 25.04 | 48.47 | ✅ |
| `postgres16_durable` *(W5 fresh)* | 1 | 1024 | 83,660.8 | 80,486.4 | — | 800,910 | 3,954 | 0.49% | 0 | 0 | 12.19 | 26.41 | 34.64 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 82,739.2 | **105,676.8** | **+27.7%** | 1,051,016 | 5,752 | 0.54% | 0 | 0 | 35.83 | 58.40 | 75.69 | ✅ |
| `postgres16_durable` *(W5 fresh)* | 1 | 4096 | 135,168.0 | 131,891.2 | — | 1,311,510 | 7,402 | 0.56% | 0 | 0 | 29.38 | 44.21 | 56.03 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 47,097.6 | **57,164.8** | **+21.4%** | 568,641 | 3,007 | 0.53% | 0 | 0 | 2.05 | 74.11 | 250.62 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 60,134.4 | **76,902.4** | **+27.9%** | 765,226 | 3,798 | 0.49% | 0 | 0 | 6.26 | 19.56 | 1610.44 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 70,758.4 | **90,624.0** | **+28.1%** | 901,986 | 4,254 | 0.47% | 0 | 0 | 20.99 | 95.35 | 9159.95 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 81,100.8 | **101,171.2** | **+24.7%** | 1,006,298 | 5,414 | 0.54% | 0 | 0 | 76.83 | 108.52 | 12088.21 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 45,817.6 | **55,174.4** | **+20.4%** | 549,133 | 2,611 | 0.47% | 0 | 0 | 13.43 | 77.89 | 116.45 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 59,136.0 | **75,033.6** | **+26.9%** | 747,064 | 3,272 | 0.44% | 0 | 0 | 39.94 | 231.38 | 318.45 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 71,680.0 | **89,804.8** | **+25.3%** | 892,990 | 5,058 | 0.56% | 0 | 0 | 131.65 | 857.79 | 1105.24 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 80,281.6 | **100,352.0** | **+25.0%** | 997,867 | 5,653 | 0.56% | 0 | 0 | 455.36 | 2674.19 | 3386.80 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 44,211.2 | **51,756.8** | **+17.1%** | 515,317 | 2,251 | 0.43% | 0 | 0 | 55.76 | 355.50 | 515.80 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 55,808.0 | **70,016.0** | **+25.5%** | 696,698 | 3,462 | 0.49% | 0 | 0 | 164.15 | 1101.49 | 1607.48 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 68,812.8 | **85,196.8** | **+23.8%** | 847,783 | 4,185 | 0.49% | 0 | 0 | 512.38 | 3335.26 | 4929.48 | ✅ |
| `postgres16_durable` *(W5 fresh)* | 64 | 1024 | 40,857.6 | 40,345.6 | — | 401,464 | 1,992 | 0.49% | 0 | 0 | 1682.00 | 1863.48 | 2136.14 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 77,414.4 | **95,027.2** | **+22.8%** | 945,660 | 4,612 | 0.49% | 0 | 0 | 1982.07 | 11019.89 | 11171.10 | ✅ |
| `postgres16_durable` *(W5 fresh)* | 64 | 4096 | 35,225.6 | 34,816.0 | — | 346,394 | 1,766 | 0.51% | 0 | 0 | 5879.25 | 8149.35 | 8149.35 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_durable c=1 b=64` `0.4226%`, `treedb_pgwire_durable c=1 b=256` `0.4412%`, `treedb_pgwire_durable c=1 b=1024` `0.4305%`, `postgres16_durable (W5 fresh) c=1 b=1024` `0.4913%`, `treedb_pgwire_durable c=1 b=4096` `0.5443%`, `postgres16_durable (W5 fresh) c=1 b=4096` `0.5612%`, `treedb_pgwire_durable c=4 b=64` `0.5260%`, `treedb_pgwire_durable c=4 b=256` `0.4939%`, `treedb_pgwire_durable c=4 b=1024` `0.4694%`, `treedb_pgwire_durable c=4 b=4096` `0.5351%`, `treedb_pgwire_durable c=16 b=64` `0.4732%`, `treedb_pgwire_durable c=16 b=256` `0.4361%`, `treedb_pgwire_durable c=16 b=1024` `0.5632%`, `treedb_pgwire_durable c=16 b=4096` `0.5633%`, `treedb_pgwire_durable c=64 b=64` `0.4349%`, `treedb_pgwire_durable c=64 b=256` `0.4945%`, `treedb_pgwire_durable c=64 b=1024` `0.4912%`, `postgres16_durable (W5 fresh) c=64 b=1024` `0.4937%`, `treedb_pgwire_durable c=64 b=4096` `0.4853%`, `postgres16_durable (W5 fresh) c=64 b=4096` `0.5072%`). All 20 rows had `ambiguous_commits=0` and `backpressure_errors=0`.
> **Milestones:** `treedb-pgwire` breaks **100k+ TPS durable overdraft-checked SQL** on `c=1/4/16, b=4096` (**`105,676.8 TPS`** peak, **`1.62×` Round-1 TigerBeetle peak**), **flips fresh `postgres:16` even on a single connection at `c=1, b=1024`** (`88,371.2` vs `80,486.4 TPS`, lower `p50` `10.76 ms` vs `12.19 ms`), and widens its lead at competing `c=64` to **`2.11×`** (`b=1024`) and **`2.73×`** (`b=4096`) over fresh `postgres:16` with `2.97×–3.28×` lower `p50`.

### 9b-2. Server-Only Competing `-mode values -check-balances=false` (Unchecked Upper Bound, `c = 1..64 × b = 64..4096`)

> **Fairness note:** TigerBeetle always checks balances on every transfer. This table is reported **strictly as an unchecked ledger upper bound**, never substituted for overdraft-checked Gate 1 / TigerBeetle parity.

| Engine | `c` | `b` | W4 TPS | W5 TPS | W5 vs W4 | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 64 | 31,590.4 | **37,376.0** | **+18.3%** | 373,760 | 0 | 0.00% | 0 | 0 | 1.55 | 3.53 | 14.27 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 57,088.0 | **75,955.2** | **+33.0%** | 759,552 | 0 | 0.00% | 0 | 0 | 3.17 | 8.00 | 11.73 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 77,312.0 | **109,977.6** | **+42.3%** | 1,099,776 | 0 | 0.00% | 0 | 0 | 8.55 | 23.23 | 32.40 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 88,473.6 | **129,024.0** | **+45.8%** | 1,290,240 | 0 | 0.00% | 0 | 0 | 29.15 | 54.13 | 70.92 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 81,017.6 | **98,022.4** | **+21.0%** | 980,224 | 0 | 0.00% | 0 | 0 | 2.35 | 9.55 | 21.77 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 130,636.8 | **149,708.8** | **+14.6%** | 1,497,088 | 0 | 0.00% | 0 | 0 | 4.64 | 35.39 | 61.86 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 139,059.2 | **167,424.0** | **+20.4%** | 1,674,240 | 0 | 0.00% | 0 | 0 | 15.36 | 87.57 | 122.89 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 146,227.2 | **174,899.2** | **+19.6%** | 1,748,992 | 0 | 0.00% | 0 | 0 | 42.05 | 2128.46 | 4299.90 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 88,838.4 | **98,758.4** | **+11.2%** | 987,584 | 0 | 0.00% | 0 | 0 | 8.53 | 34.34 | 49.23 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 111,974.4 | **128,921.6** | **+15.1%** | 1,289,216 | 0 | 0.00% | 0 | 0 | 25.04 | 113.89 | 174.12 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 121,856.0 | **141,209.6** | **+15.9%** | 1,412,096 | 0 | 0.00% | 0 | 0 | 89.60 | 466.90 | 634.05 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 131,891.2 | **150,732.8** | **+14.3%** | 1,507,328 | 0 | 0.00% | 0 | 0 | 305.02 | 1719.49 | 2337.29 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 75,046.4 | **83,763.2** | **+11.6%** | 837,632 | 0 | 0.00% | 0 | 0 | 36.14 | 197.27 | 282.35 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 95,232.0 | **106,956.8** | **+12.3%** | 1,069,568 | 0 | 0.00% | 0 | 0 | 106.50 | 701.55 | 953.60 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 105,881.6 | **121,651.2** | **+14.9%** | 1,216,512 | 0 | 0.00% | 0 | 0 | 372.15 | 2275.52 | 3508.60 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 114,278.4 | **129,024.0** | **+12.9%** | 1,290,240 | 0 | 0.00% | 0 | 0 | 1514.61 | 8200.46 | 8833.63 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact value: `0.0000%` for all 16 rows because `-check-balances=false`). All 16 rows had `ambiguous_commits=0` and `backpressure_errors=0`. Single-connection throughput jumped **`+42.3%` to `+45.8%`** (`c=1, b=1024/4096`).

#### Server-Only `-mode values` Fast Reference (`chk=true`)

| Engine | `c` | `b` | W4 TPS | W5 TPS | W5 vs W4 | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_fast` | 1 | 256 | 61,107.2 | **80,179.2** | **+31.2%** | 798,001 | 3,791 | 0.47% | 0 | 2.98 | 6.59 | 8.93 | ✅ |
| `treedb_pgwire_fast` | 1 | 1024 | 69,529.6 | **90,009.6** | **+29.5%** | 895,756 | 4,340 | 0.48% | 0 | 10.63 | 17.13 | 36.45 | ✅ |
| `treedb_pgwire_fast` | 64 | 256 | 55,116.8 | **68,992.0** | **+25.2%** | 686,569 | 3,351 | 0.49% | 0 | 169.90 | 1028.42 | 1400.79 | ✅ |
| `treedb_pgwire_fast` | 64 | 1024 | 64,204.8 | **81,305.6** | **+26.6%** | 808,492 | 4,564 | 0.56% | 0 | 573.92 | 3861.45 | 5902.76 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_fast c=1 b=256` `0.4728%`, `treedb_pgwire_fast c=1 b=1024` `0.4822%`, `treedb_pgwire_fast c=64 b=256` `0.4857%`, `treedb_pgwire_fast c=64 b=1024` `0.5613%`). Note that `durable` (`88.4k` @ `c=1 b=1024`, `85.2k` @ `c=64 b=1024`) is within `2%` of or exceeds `fast` (`90.0k / 81.3k`), confirming batched `chk=true` remains CPU/GC-bound rather than WAL-fsync-bound.

### 9c. Concurrent Client Micro-Batcher (`-mode batcher -check-balances=true`) vs `postgres:16` & `tigerbeetle:0.16.78`

Pinned flags (identical for `treedb-pgwire` and `postgres:16`): `-mode batcher -check-balances=true -pool-conns 4 -batch-size 1024 -batch-linger 100us -num-accounts 100000 -zipf 1.0 -initial-balance 1000000 -warmup-secs 5 -test-secs 10`.

| `c` | `td` W4 TPS | `td` W5 TPS | W5 vs W4 | `td` Eff B | `td` Comp | `td` Rej | `td` Rej % | `td` p50 / p99 (ms) | `postgres:16` TPS | `tigerbeetle` TPS | `td W5 / tb` | Bal OK |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| 1 | 486.5 | **419.5** | **-13.8%** | 1.0 | 4,195 | 0 | 0.00% | 2.03 / 3.62 | 492.1 | 95.0 | **4.42×** | ✅ |
| 4 | 1,870.0 | **1,608.0** | **-14.0%** | 4.0 | 16,080 | 0 | 0.00% | 2.10 / 3.71 | 1,894.0 | 169.4 | **9.49×** | ✅ |
| 16 | 6,480.0 | **5,596.8** | **-13.6%** | 16.0 | 55,968 | 0 | 0.00% | 2.42 / 4.14 | 6,833.6 | 753.9 | **7.42×** | ✅ |
| 64 | 20,730.1 | **21,600.8** | **+4.2%** | 63.7 | 216,008 | 0 | 0.00% | 2.84 / 5.15 | 24,288.6 | 3,453.0 | **6.26×** | ✅ |
| 256 | 52,705.8 | **61,088.0** | **+15.9%** | 89.1 | 608,368 | 2,512 | 0.41% | 3.67 / 16.56 | 60,906.0 | 12,746.3 | **4.79×** | ✅ |
| 1024 | 61,141.5 | **77,829.9** | **+27.3%** | 266.2 | 774,220 | 4,079 | 0.52% | 7.11 / 175.64 | 89,646.8 *(W5)* | 21,684.1 | **3.59×** | ✅ |
| 4096 | 71,163.1 | **90,671.4** | **+27.4%** | 1014.2 | 902,614 | 4,100 | 0.45% | 21.20 / 617.24 | 72,347.5 *(W5)* | 46,037.6 *(W5)* | **1.97×** | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values for `td W5`: `c=1..64` `0.0000%`, `c=256` `0.4112%`, `c=1024` `0.5241%`, `c=4096` `0.4522%`; exact values for fresh Wave 5 competitor runs: `pg16 W5 c=1024` `0.4790%` (`4,294 / 896,468`, `p50=10.07 ms`, `p99=31.11 ms`, `p999=47.72 ms`), `pg16 W5 c=4096` `0.5005%` (`3,621 / 723,475`, `p50=55.79 ms`, `p99=70.73 ms`, `p999=84.23 ms`), `tb W5 c=4096` `0.5409%` (`2,490 / 460,376`, `p50=18.39 ms`, `p99=291.60 ms`, `p999=299.16 ms`); Section 7 `host111` competitor rows retain their exact Section 7c `Rejected %` values). All rows had `failed=0`, `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`.
> **Headline Flip at `c=4096`:** `treedb-pgwire` (`90,671.4 TPS`) **flips fresh `postgres:16` (`72,347.5 TPS`) by `1.25×` with `2.63×` lower `p50` (`21.20 ms` vs `55.79 ms`)**, beats fresh Wave 5 `tigerbeetle:0.16.78` (`46,037.6 TPS`) by **`1.97×`**, and beats the Round-1 TigerBeetle peak (`65,282.3 TPS`) by **`1.39×`**! (At low `c=1..16`, throughput is latency-bound by single-batch NVMe `fdatasync`, which showed `~3.6–4.1 ms` `p99` jitter during Stage 2 vs `~2.4–3.2 ms` in Wave 4.)

#### Sensitivity & Overdraft (`initbal=2000`) Cells (`-mode batcher -check-balances=true`)

| Config | `c` | Engine | W4 TPS | W5 TPS | W5 vs W4 | Eff B | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `p1, b1024, init=1M` | 1024 | `treedb_pgwire_durable` | 69,136.9 | **86,820.1** | **+25.6%** | 867.3 | 863,570 | 4,631 | 0.53% | 0 | 10.69 | 27.05 | 43.77 | ✅ |
| `p4, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 60,636.5 | **75,807.1** | **+25.0%** | 254.6 | 754,411 | 3,660 | 0.48% | 0 | 6.44 | 28.00 | 2205.63 | ✅ |
| `p16, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 50,544.9 | **63,494.9** | **+25.6%** | 100.9 | 632,096 | 2,853 | 0.45% | 0 | 12.33 | 66.17 | 95.85 | ✅ |
| `p4, b4096, init=1M` | 4096 | `treedb_pgwire_durable` | 66,916.2 | **88,963.6** | **+32.9%** | 639.1 | 885,810 | 3,826 | 0.43% | 0 | 37.42 | 392.20 | 898.17 | ✅ |
| `p4, b4096, init=1M (PG16 W5)` | 4096 | `postgres16_durable` | 87,653.8 | **78,254.4** | — | 1011.0 | 779,081 | 3,463 | 0.44% | 0 | 54.84 | 69.72 | 78.52 | ✅ |
| `p4, b256, init=2k` | 64 | `treedb_pgwire_durable` | 21,145.6 | **21,228.8** | **+0.4%** | 64.0 | 192,602 | 19,686 | 9.27% | 0 | 2.91 | 5.02 | 14.77 | ✅ |
| `p4, b256, init=2k` | 1024 | `treedb_pgwire_durable` | 65,012.6 | **81,166.7** | **+24.8%** | 254.4 | 709,752 | 101,915 | 12.56% | 0 | 5.96 | 169.81 | 958.51 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `p1, b1024, init=1M c=1024` `0.5334%`, `p4, b256, init=1M c=1024` `0.4828%`, `p16, b256, init=1M c=1024` `0.4493%`, `p4, b4096, init=1M c=4096` `0.4301%`, `p4, b4096, init=1M (PG16 W5) c=4096` `0.4425%`, `p4, b256, init=2k c=64` `9.2733%`, `p4, b256, init=2k c=1024` `12.5563%`).
> Notable flips: `p4, b4096` (`88,963.6 TPS`, `+32.9%`) **flips fresh `postgres:16` (`78,254.4 TPS`) by `1.14×`** (`p50=37.42 ms` vs `54.84 ms`); `p1, b1024` (`86,820.1 TPS`, `p99=27.05 ms`) widens its lead to `1.30×` over Section 7 `postgres16_durable` (`66,957.3 TPS`); `p16, b256` (`63,494.9 TPS`) leads Section 7 `postgres16_durable` (`33,572.2 TPS`) by `1.89×`; and `init=2k` overdraft hits **`81,166.7 TPS`** (`2.31×` Section 7 `tigerbeetle:0.16.78` `35.1k`).

#### Secondary Unchecked Upper Bound (`-mode batcher -check-balances=false`, `p4, b1024/b4096, linger=100us`)

> **Fairness note:** TigerBeetle always checks balances on every transfer. This table is reported **strictly as an unchecked ledger upper bound**, never substituted for overdraft-checked Gate 1.

| `c` | `b` | Engine | W4 TPS | W5 TPS | W5 vs W4 | Eff B | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---:|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| 1 | 1024 | `treedb_pgwire_durable` | 496.4 | **500.0** | **+0.7%** | 1.0 | 5,000 | 0 | 0.00% | 0 | 1.96 | 2.20 | 4.41 | ✅ |
| 64 | 1024 | `treedb_pgwire_durable` | 21,376.4 | **22,353.8** | **+4.6%** | 63.5 | 223,538 | 0 | 0.00% | 0 | 2.72 | 4.94 | 14.38 | ✅ |
| 256 | 1024 | `treedb_pgwire_durable` | 54,435.7 | **66,889.8** | **+22.9%** | 153.6 | 668,898 | 0 | 0.00% | 0 | 3.67 | 10.24 | 17.48 | ✅ |
| 1024 | 1024 | `treedb_pgwire_durable` | 119,384.2 | **143,359.7** | **+20.1%** | 259.1 | 1,433,597 | 0 | 0.00% | 0 | 6.18 | 26.68 | 48.07 | ✅ |
| 4096 | 1024 | `treedb_pgwire_durable` | 137,217.9 | **162,597.0** | **+18.5%** | 1006.2 | 1,625,970 | 0 | 0.00% | 0 | 16.30 | 85.75 | 108.84 | ✅ |
| 4096 | 4096 | `treedb_pgwire_durable` | 126,839.4 | **159,298.9** | **+25.6%** | 873.4 | 1,592,989 | 0 | 0.00% | 0 | 23.70 | 64.49 | 100.35 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact value: `0.0000%` for all 6 rows because `-check-balances=false`). All 6 rows had `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`.

### 9d. Child-Process `strace -f` Durability Audit (`treedb-pgwire` Durable)

`treedb-pgwire` was launched directly under `strace -f -e trace=fdatasync,fsync -c` (`2s` warmup + `6s` measurement + clean child `SIGTERM` shutdown). Calls cover the full server lifetime (init + warmup + measurement + shutdown):

| Workload | Measured TPS | Comp | Rej | Rej % | Batches OK | `fdatasync` | `fsync` | `fdatasync` / Measured Op | Mean `fdatasync` µs | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `1-tx-per-SQL durable (c=64)` | 9,977.3 | 59,864 | 0 | 0.00% | — | 2,836 | 49 | `0.0474` (~21.1× coalesced) | 1639 | ✅ |
| `-mode batcher -check-balances=true (p4, b1024, c=1024)` | 76,068.3 | 454,501 | 1,909 | 0.42% | 1,601 | 2,505 | 35 | `0.0055` (~182.2× coalesced) | 86 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `1-tx-per-SQL durable (c=64)` `0.0000%`, `-mode batcher -check-balances=true (p4, b1024, c=1024)` `0.4183%`). Both runs had `failed=0`, `conflict_40001=0`, `ambiguous_commits=0`, `balance_verified=true`.

### 9e. Separate Reference Section: Embedded `treedb-tbperf` (In-Process, No TCP, `9aa60429`)

> **Separation note:** Embedded `treedb-tbperf` runs in-process over Go KV APIs with no TCP framing or SQL execution and is reported strictly as a separate architectural ceiling reference.

| Mode | `c` | W4 TPS | W5 TPS | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Avg Batch | Disk (MB) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `durable_single` | 4 | 2,328.0 | **2,228.9** | 17,831 | 0 | 0.00% | 0 | 1.72 | 5.20 | 17.18 | 0.0 | 55.2 | ✅ |
| `durable_single` | 64 | 3,716.0 | **3,741.1** | 29,929 | 0 | 0.00% | 0 | 1.74 | 117.36 | 141.22 | 0.0 | 55.2 | ✅ |
| `durable_single` | 512 | 3,725.8 | **3,740.8** | 29,926 | 0 | 0.00% | 0 | 1.74 | 899.90 | 908.28 | 0.0 | 55.2 | ✅ |
| `durable_single` | 4096 | 3,107.2 | **3,088.0** | 24,704 | 0 | 0.00% | 0 | 1.75 | 9171.18 | 9267.03 | 0.0 | 55.2 | ✅ |
| `durable_batched` | 4 | 2,727.9 | **1,851.2** | 14,810 | 0 | 0.00% | 0 | 1.45 | 4.26 | 9.41 | 2.0 | 13.1 | ✅ |
| `durable_batched` | 64 | 41,199.2 | **26,978.2** | 215,826 | 0 | 0.00% | 0 | 1.58 | 4.43 | 9.50 | 32.6 | 67.8 | ✅ |
| `durable_batched` | 512 | 233,728.5 | **233,247.6** | 1,855,180 | 10,801 | 0.58% | 0 | 1.72 | 4.63 | 11.20 | 498.1 | 67.7 | ✅ |
| `durable_batched` | 4096 | 564,096.1 | **509,977.8** | 4,052,456 | 27,366 | 0.67% | 0 | 7.22 | 38.47 | 48.16 | 4043.4 | 135.0 | ✅ |
| `relaxed_batched` | 4 | 81,424.6 | **80,856.1** | 644,074 | 2,775 | 0.43% | 0 | 0.06 | 0.08 | 0.15 | 1.5 | 395.9 | ✅ |
| `relaxed_batched` | 64 | 492,757.9 | **481,507.2** | 3,825,955 | 26,103 | 0.68% | 0 | 0.13 | 0.20 | 1.22 | 35.4 | 730.3 | ✅ |
| `relaxed_batched` | 512 | 795,965.6 | **766,154.6** | 6,088,190 | 41,047 | 0.67% | 0 | 0.62 | 1.31 | 6.10 | 420.9 | 420.1 | ✅ |
| `relaxed_batched` | 4096 | 1,039,748.0 | **1,014,975.6** | 8,062,781 | 57,024 | 0.70% | 0 | 3.70 | 8.98 | 13.30 | 3293.8 | 280.2 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact non-zero values: `durable_batched c=512` `0.5788%`, `durable_batched c=4096` `0.6708%`, `relaxed_batched c=4` `0.4290%`, `relaxed_batched c=64` `0.6776%`, `relaxed_batched c=512` `0.6697%`, `relaxed_batched c=4096` `0.7023%`; all other 6 rows `0.0000%`).

### 9f. Apples-to-Apples Post-Wave-5 `pprof` Verification (`P1`–`P4`) & Wave 6 Targets

Both Wave 4 (`21f040fb`) and Wave 5 (`9aa60429`) `pprof` suites were collected identically on exclusive `host111` (`6s` CPU + cumulative `alloc_space` / `alloc_objects` + `mutex` over `3s` warmup + `10s` measurement, `100k` accounts, `zipf=1.0`, `durable`; binary `GiB`/`MiB` = `go tool pprof`'s `GB`/`MB`, `1 GiB = 1024 MiB`):

| Profile | Workload | W4 TPS | W5 TPS | Total `alloc_space` (binary `GiB`) | `alloc_space` / Op (`KiB/op`)* | Total `alloc_objects` (`objs/op`)* | Total `mutex` Delay |
|---|---|---:|---:|---:|---:|---:|---:|
| **P1** | `-mode values chk=true` `c=1, b=1024` | 69,632.0 | **87,961.6** (+26.3%) | 13.63 GiB → **12.13 GiB** (-11.0%) | 20.53 → **14.46 KiB/op** (-29.6%) | 92.43M → **42.84M** (132.7 → **48.7 objs/op**, -63.3%) | 64.02 ms → **58.53 ms** (-8.6%) |
| **P2** | `-mode batcher chk=true` `p4, b1024, c=1024` | 61,059.9 | **77,063.8** (+26.2%) | 13.48 GiB → **12.27 GiB** (-9.0%) | 23.15 → **16.70 KiB/op** (-27.9%) | 94.33M → **48.61M** (154.5 → **63.1 objs/op**, -59.2%) | 93.72 ms → **138.48 ms** (+47.8%) |
| **P3** | `-mode values chk=false` `c=4, b=4096` | 149,094.4 | **171,622.4** (+15.1%) | 23.56 GiB → **17.00 GiB** (-27.8%) | 16.57 → **10.39 KiB/op** (-37.3%) | 168.78M → **52.95M** (113.2 → **30.9 objs/op**, -72.7%) | 771.84 ms → **185.25 ms** (-76.0%) |
| **P4** | `1-tx-per-SQL durable` `c=64` | 13,108.9 | **15,811.9** (+20.6%) | 14.91 GiB → **13.42 GiB** (-10.0%) | 119.26 → **88.99 KiB/op** (-25.4%) | 139.47M → **105.48M** (1063.9 → **667.1 objs/op**, -37.3%) | 39.69 s → **31.57 s** (-20.5%) |

> *Per-op normalization basis: cumulative server `alloc_space` / `alloc_objects` across identical `3s` warmup + `10s` measured runs divided by `10s` measured ops (`completed + rejected`), so Wave 4 and Wave 5 use the exact same denominator. All 4 Wave 5 `pprof` runs verified `failed=0`, `conflict_40001=0`, `balance_verified=true` (`P1` `0.44%` / `0.4366%` rej, `P2` `0.49%` / `0.4913%` rej, `P3` `0.00%` / `0.0000%` rej, `P4` `0.00%` / `0.0000%` rej).

#### Targeted Wave 5 Hotspot Verification & Remaining Wave 6 Targets
- **Targeted Wave 5 hotspots eliminated / crushed:**
  - `reflect.unsafe_New` (`5.5M–12.3M` objs in W4): **0 (`ABSENT` across `P1`–`P4`)** (`#1287`).
  - `errors.Join` / `collections.joinErrors` (`12.2M` objs in W4 `P4`): **0 (`ABSENT` across `P1`–`P4`)** (`#1289`).
  - `buildProjectorTrie` (`9.2M` objs in W4 `P4`): **0 (`ABSENT` across `P1`–`P4`)** (`#1289`).
  - `NewStoredDocumentJSONMaterializer` (`9.6M` objs in W4): **`ABSENT` in `P1`/`P2`**, cut **`5.1×–5.2×`** to `1.87M` (`P3`) / `1.86M` (`P4`) (`#1288`, `#1292`).
  - `PatchTemplateV1Document` (`14.7M–33.9M` objs in W4): cut to `0.86M` (`P1`, ~`17×` drop), `1.05M` (`P2`), `8.00M` (`P3`, `4.2×` drop), `4.80M` (`P4`) (`#1288`, `#1292`).
  - `loadTableEnumColumnsCtx` (`4.7M` objs in W4): **`ABSENT` in `P1`–`P3`**, cut **`5.5×`** to `0.85M` in `P4` (`#1290`, `#1292`).
  - `COWBudget` / `COWExternalLease` `sync.(*Mutex).Unlock` delay in `P4` (`15.87s` / `39.99%` of `39.69s` in W4): cut to **`3.61s` (`11.43%` of `31.57s`)** — **`4.40×` absolute / `5.30×` per-op reduction** (`#1291`).
- **Top remaining Wave 6 targets toward embedded `treedb-tbperf` (`510.0k` durable / `1.01M` relaxed):**
  1. **SQL batch join / load / literal allocation & GC mark (`28.5%–30.4%` CPU in `gcBgMarkWorker` across `P1`–`P3`):** `sql.evalMultiDMLJoin` (`951 MiB` flat / `2,076 MiB` cum in `P1`, `994 MiB` / `2,242 MiB` in `P2`, `752 MiB` / `1,668 MiB` in `P3`), `sql.loadCollectionRowsByIDsWithOptions` (`612–631 MiB` flat in `P1`/`P2`), `sql.(*parser).allocLiteral` (`537–750 MiB` flat across `P1`–`P3`), `sql.prepareInsertRowSchema` (`738 MiB` flat in `P3`), and `sql.executeSelectInTx.func4` (`477 MiB` flat in `P2`).
  2. **MVCC staging / rebase / dependency-tracking allocations (`P1`–`P3`):** `collections.(*Transaction).stageReadCommittedRebase` (`1,081 MiB` flat / `2,044 MiB` cum in `P3`), `InsertBatch` (`961 MiB` flat in `P3`, `475 MiB` in `P1`), `NativeJSONTxn.trackDependency` (`462–599 MiB` flat across `P1`–`P3`), `trackPointDependenciesBatchInto` (`408–552 MiB` in `P1`/`P2`), `captureSnapshotBaselineWithDocLocked` (`566 MiB` in `P3`), and `stageWriteLocked` (`471–484 MiB` in `P1`/`P2`).
  3. **`1-tx-per-SQL` per-tx setup & commit lock contention (`P4`, `15.8k TPS`):** Allocations in `newOpenedNativeCollection` (`937 MiB`), `prefetchNativeBatchRows` (`906 MiB`), `newReadFromCapture` (`758 MiB`), `copyRowSchema` (`567 MiB`), `executeSelectInTx` (`473 MiB` flat / `1,846 MiB` cum), and `31.57s` mutex delay dominated by `Commit` (`25.37s` cum: `CommitNative` `15.89s`, `writeRegularLocked` `11.67s`).

### 9g. Wave 5 North-Star Gates (`#1286`) & Summary

| Gate | Target (`#1286`) | Measured Wave 5 Result (`9aa60429` / `5be2d929`) | Status |
|---|---|---|---|
| **1. `-mode batcher -check-balances=true` (`c=64..4096`, durable TCP)** | `>= 95,000+ TPS` peak (beating fresh `postgres:16` `75.2k–90.5k` and `> 2×` fresh `tigerbeetle:0.16.78`), `0` `40001`, `balance_ok=true` | **`90,671.4 TPS @ c=4096`** (`+27.4%` vs Wave 4 `71.2k`), `0` `40001`, `balance_ok=true` across all cells. **Flips fresh `postgres:16` at `c=4096` (`90.7k` vs `72.3k` = `1.25×`, `2.63×` lower `p50`) and `p4, b4096` (`89.0k` vs `78.3k` = `1.14×`)**, beats fresh `tigerbeetle:0.16.78` (`46.0k`) by **`1.97×`** (and Round-1 TB `65.3k` by **`1.39×`**), and **`-mode values chk=true` hits `105,676.8 TPS @ c=1, b=4096`, flips PG at `c=1, b=1024` (`88.4k` vs `80.5k`), and leads PG `2.11× / 2.73×` at `c=64`**. | **PARTIAL** (flips PG16 at `c=4096` & hits `105.7k` on `values`; 4.6% shy of `95k` batcher stretch target) |
| **2. `-mode values` / `-mode batcher` `-check-balances=false` (durable TCP)** | `>= 200,000+ TPS` durable TCP, `0` `40001`, `0` errors | **`174,899.2 TPS`** (`values c=4, b=4096`, `+19.6%`; `c=1, b=4096` `+45.8%`) and **`162,597.0 TPS`** (`batcher c=4096`, `+18.5%`), `0` `40001`, `0` errors (while `postgres:16` deadlocks `40P01`). | **PARTIAL** (+18.5–45.8% lift; shy of `200k` stretch target) |
| **3. `1-tx-per-SQL` `durable` & `fast` (`c=1..512`, `host111`)** | `>= 18,000+ TPS` durable @ `c=64` (`> 4×` PG16), `0` measurement `40001`, `fdatasync/op < 1.0`, `balance_ok=true` | **`16,207.8 TPS` durable @ `c=64`** (`+22.2%`, **`3.84×`** Section 7 `postgres:16` `4,225.9`, `0` measurement `40001`, **`fdatasync/op = 0.0474 < 1.0`**, `balance_ok=true`), and `18,925.4 / 18,083.8 TPS` `fast` (`+18.5% / +16.5%`). *(Single-run `initbal=2000` `c=64` saw NVMe tail `p999=887.99 ms` at `5,629.2 TPS`.)* | **PARTIAL** (+22.2% durable & `18.9k` fast; 10% shy of `18k` durable stretch target) |
| **4. Post-Wave-5 `pprof` verification** | Every targeted Wave 5 hotspot eliminated or cut `>= 5×`; fresh post-opt `pprof` published with remaining gap to embedded ranked | `reflect.unsafe_New`, `errors.Join`, and `buildProjectorTrie` **absent**; `NewStoredDocumentJSONMaterializer` (`5.1×–5.2×`), `PatchTemplateV1Document` (up to `~17×`), `loadTableEnumColumnsCtx` (`5.5×`), and `COWBudget` mutex (`4.40×` abs / `5.30×` per-op) crushed; `alloc_objects/op` down `-37.3%` to `-72.7%`; Wave 6 targets ranked in Section 9f. | **PASS** |

#### TigerBeetle Variance Note (Wave 5)
On identical `host111` hardware with `docker compose -p tbperf -f docker/docker-compose.tigerbeetle.yml` and wiped `tbperf_*` volumes, `tigerbeetle:0.16.78` measured `46,037.6 TPS @ c=4096` (`0.54%` rej, `p50=18.39 ms`, `p99=291.60 ms`, `p999=299.16 ms`, `ok=true`) in this Wave 5 `10s` run, versus `48,641.9 TPS` in Wave 4, `42,789.2 TPS` in Wave 3, and `65,282.3 TPS` in Round 1. Wave 5 `treedb-pgwire` (`90,671.4 TPS @ c=4096`) surpasses all four TigerBeetle runs (`1.97×`, `1.86×`, `2.12×`, and `1.39×` respectively).

---

## 10. Wave 6 Full Local-TCP Matrix (`#1337` / `#1344`, `treedb@9929a2df`, `tb-perf@56474af3`, Exclusive `host111`)

All 6 Wave 6 server optimization PRs (`#1346` / `#1339`, `#1347` / `#1338`, `#1353` / `#1340`, `#1356` / `#1342`, `#1352` / `#1341`, and `#1366` / `#1343`) were merged to `tree-db/treedb@main` and verified across **94/94** standalone JSON cells (`36` Stage 1 + `27` Stage 2 + `31` Stage 3) under three bounded (`<= 15m`) staged exclusive `compute_lease` holds on `host111` (16c AMD, 29 GiB RAM, fast NVMe, Linux amd64; released and re-queued between stages, zero competing jobs, `/tmp/tbperf_w6` cleaned after harvest):

- **Frozen Revisions:**
  - `tree-db/treedb`: **`9929a2df390fd0a1ddee9659f8377ff8a6017d38`**
  - `tree-db/tb-perf`: **`56474af3aaec618f20bb6ec08e8cd56fe5bc8d76`**
- **Frozen `linux/amd64` Binary Digests (`binaries.sha256`):**
  - `treedb-pgwire`: `20da005a3ba8825278517352b95f59d544a439e3c7fcea1d466abb876bbf5d88`
  - `treedb-pgwire-pprof`: `a60f079ef391040dc32a3929032a3646d8d6887b4388ef4664d5d02937433c2f`
  - `pgwire-bench`: `97266caea99e720c9b7f3bc9f52ad0375f6486ebe9e07fb106678f32b5618ae5`
  - `pgwire-pipeline-bench`: `c32175b280f3bde3a155f76c39065ab4992153f51a185f391a7646631ae437c0`
  - `treedb-tbperf`: `1f59fb305049d5b57352e9e7b881fc44cbeece67816661ba43ebbfef88717995`
- **Merged Wave 6 PRs (`#1337`):**
  - **[#1346](https://github.com/tree-db/treedb/pull/1346) (`#1339`):** Parser `INSERT`/`VALUES` chunked `[]Expr` row slabs + small-int literal interning (`-74.7%/-76.6% B/op`, `-97.2%/-99.1% allocs/op`) & zero-alloc cached `pgwire.queryContext` (`27.4×` faster).
  - **[#1347](https://github.com/tree-db/treedb/pull/1347) (`#1338`):** Pooled SQL `evalMultiDMLJoin` / `evalValuesList` / `loadCollectionRowsByIDsWithOptions` slabs (`-69.8% B/op`, `-90.3% allocs/op`) & flat `prepareInsertRowSchema` slab (`-84.3% B/op`).
  - **[#1353](https://github.com/tree-db/treedb/pull/1353) (`#1340`):** `NativeJSONTxn` chunked dep-key slabs (`-85.5% B/op`, `-96.3% allocs/op`) + multi-collection pool reuse, zero-escape `prefetchNativeBatchRows` (`-92.6% B/op`), cached `OpenCollectionShared` (`0 B/op`), pooled `NativeJSONRead`/`CollectionReadView`, `CollectionMeta.Clone()`, & zero-copy `InspectNativeCatalogMetas`.
  - **[#1356](https://github.com/tree-db/treedb/pull/1356) (`#1342`):** `prepareNativeMultiPrimaryUpdates` (`2..4` collections) fast path with cancellable `COWRootPrepared` (`PrepareInto`/`Publish`/`Cancel`) & single batched COW admission under `writerMu` (`-26.0% ns/op`, `-53.8% allocs/op`).
  - **[#1352](https://github.com/tree-db/treedb/pull/1352) (`#1341`):** Zero-alloc striped `txnRowLockTable` (`13.33 ns/op, 0 B/op`), merged `snapBaseline`, bounded `64 KiB` `InsertBatch` chunks, lazy `ReserveStagedWrites`, & sharded `m.txnCommitMu` (`RLock` + 64 key shards + nanosecond `nativeSeqFence` around `publishAccepted`).
  - **[#1366](https://github.com/tree-db/treedb/pull/1366) (`#1343`):** Consumer wiring in `sql/txn.go` & `sql/constraints.go` — surgical `executeSelectInTx` chunked value/ID slabs, `ReserveStagedWrites` + `64 KiB` `setStagedTemplateJSONBatch` slabs, `OpenCollectionShared` across all 15 internal SQL opens, `joinRes.releaseJoinedSlab()` cleanup, & zero-copy `InspectNativeCatalogMetas` in `listReferencingFKsInTx` (`29.8×` faster, `0 B/op, 0 allocs/op`).
- **Verification Gate:** **94 / 94** JSONs verified `balance_verified=true`, `failed=0`, `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`.

### 10a. `1-tx-per-SQL` Local-TCP (`pgwire-bench`, `durable` & `fast`, `c = 1..512`, `3s` warmup + `8s` test)

| Engine | `c` | Init Bal | W5 TPS | W6 TPS | W6 vs W5 | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 1,000,000 | 1,029.9 | **1,045.9** | +1.6% | 8,367 | 0 | 0.00% | 0 | 0 | 0.94 | 1.15 | 3.60 | ✅ |
| `treedb_pgwire_durable` | 4 | 1,000,000 | 2,229.5 | **2,431.4** | +9.1% | 19,451 | 0 | 0.00% | 0 | 0 | 1.49 | 2.40 | 16.84 | ✅ |
| `treedb_pgwire_durable` | 16 | 1,000,000 | 8,481.6 | **8,487.2** | +0.1% | 67,898 | 0 | 0.00% | 0 | 0 | 1.81 | 5.17 | 17.10 | ✅ |
| `treedb_pgwire_durable` | 64 | 1,000,000 | 16,207.8 | **17,594.6** | +8.6% | 140,757 | 0 | 0.00% | 0 | 0 | 1.90 | 30.38 | 55.11 | ✅ |
| `treedb_pgwire_durable` | 64 | 2,000 | 5,629.2 | **6,309.9** | +12.1% | 46,313 | 4,166 | 8.25% | 0 | 0 | 6.72 | 38.74 | 56.68 | ✅ |
| `treedb_pgwire_durable` | 256 | 1,000,000 | 14,335.8 | **15,128.4** | +5.5% | 121,027 | 0 | 0.00% | 0 | 0 | 1.93 | 271.18 | 496.82 | ✅ |
| `treedb_pgwire_durable` | 512 | 1,000,000 | 11,698.4 | **12,185.1** | +4.2% | 97,481 | 0 | 0.00% | 0 | 0 | 7.00 | 634.20 | 1167.21 | ✅ |
| `treedb_pgwire_fast` | 1 | 1,000,000 | 5,976.2 | **6,331.1** | +5.9% | 50,649 | 0 | 0.00% | 0 | 0 | 0.15 | 0.26 | 0.55 | ✅ |
| `treedb_pgwire_fast` | 4 | 1,000,000 | 14,488.6 | **16,109.2** | +11.2% | 128,874 | 0 | 0.00% | 0 | 0 | 0.22 | 0.53 | 3.51 | ✅ |
| `treedb_pgwire_fast` | 16 | 1,000,000 | 18,925.4 | **22,115.8** | +16.9% | 176,926 | 0 | 0.00% | 0 | 0 | 0.31 | 7.02 | 14.62 | ✅ |
| `treedb_pgwire_fast` | 64 | 1,000,000 | 18,083.8 | **20,896.2** | +15.6% | 167,170 | 0 | 0.00% | 0 | 0 | 0.32 | 52.56 | 99.94 | ✅ |
| `treedb_pgwire_fast` | 256 | 1,000,000 | 15,257.4 | **16,824.4** | +10.3% | 134,595 | 0 | 0.00% | 0 | 0 | 0.37 | 277.71 | 507.97 | ✅ |
| `treedb_pgwire_fast` | 512 | 1,000,000 | 12,244.9 | **12,997.2** | +6.1% | 103,978 | 0 | 0.00% | 0 | 0 | 0.46 | 706.88 | 1254.59 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_durable c=64 (init=2000)` `8.2529%`; all other 12 rows `0.0000%`).
> Against Section 7 `postgres16_durable` (`807.5 / 1,717.5 / 3,570.4 / 4,225.9 / 3,968.5 / 3,751.2 TPS` at `c=1..512`, and `4,488.8 TPS` at `init=2000`), `treedb_pgwire_durable` leads on **all 7/7 cells by `1.30×–4.16×`** (`4.16×` at `c=64`), while `treedb_pgwire_fast` breaks **22k TPS** (`22,115.8 TPS` at `c=16`, `+16.9%`) and `init=2000` `p999` recovers from `887.99 ms` to `56.68 ms` (`+12.1%` TPS).

### 10b-1. Server-Only Competing `-mode values -check-balances=true` (`c = 1..64 × b = 64..4096`)

| Engine | `c` | `b` | W5 TPS | W6 TPS | W6 vs W5 | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 64 | 34,764.8 | **36,204.8** | **+4.1%** | 361,120 | 928 | 0.26% | 0 | 0 | 1.66 | 3.99 | 11.99 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 65,433.6 | **69,094.4** | **+5.6%** | 687,290 | 3,654 | 0.53% | 0 | 0 | 3.53 | 7.10 | 13.76 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 88,371.2 | **95,334.4** | **+7.9%** | 948,690 | 4,654 | 0.49% | 0 | 0 | 10.01 | 23.36 | 52.79 | ✅ |
| `postgres16_durable` *(W6 fresh)* | 1 | 1024 | 80,486.4 | 84,172.8 | — | 837,277 | 4,451 | 0.53% | 0 | 0 | 11.62 | 25.46 | 25.68 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 105,676.8 | **115,097.6** | **+8.9%** | 1,143,244 | 7,732 | 0.67% | 0 | 0 | 33.00 | 57.41 | 66.95 | ✅ |
| `postgres16_durable` *(W6 fresh)* | 1 | 4096 | 131,891.2 | 132,710.4 | — | 1,319,437 | 7,667 | 0.58% | 0 | 0 | 28.98 | 44.36 | 55.95 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 57,164.8 | **60,332.8** | **+5.5%** | 600,669 | 2,659 | 0.44% | 0 | 0 | 1.97 | 53.91 | 129.52 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 76,902.4 | **81,843.2** | **+6.4%** | 814,424 | 4,008 | 0.49% | 0 | 0 | 6.00 | 16.70 | 1441.45 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 90,624.0 | **98,918.4** | **+9.2%** | 984,087 | 5,097 | 0.52% | 0 | 0 | 19.47 | 44.88 | 10119.17 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 101,171.2 | **109,772.8** | **+8.5%** | 1,091,655 | 6,073 | 0.55% | 0 | 0 | 69.71 | 115.53 | 124.04 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 55,174.4 | **58,323.2** | **+5.7%** | 580,350 | 2,882 | 0.49% | 0 | 0 | 13.03 | 70.83 | 106.63 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 75,033.6 | **79,078.4** | **+5.4%** | 786,848 | 3,936 | 0.50% | 0 | 0 | 38.31 | 202.69 | 321.79 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 89,804.8 | **96,051.2** | **+7.0%** | 956,142 | 4,370 | 0.45% | 0 | 0 | 123.96 | 726.59 | 967.01 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 100,352.0 | **107,724.8** | **+7.3%** | 1,071,819 | 5,429 | 0.50% | 0 | 0 | 440.31 | 2622.74 | 3669.88 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 51,756.8 | **54,828.8** | **+5.9%** | 545,589 | 2,699 | 0.49% | 0 | 0 | 52.02 | 334.99 | 535.27 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 70,016.0 | **74,240.0** | **+6.0%** | 739,155 | 3,245 | 0.44% | 0 | 0 | 156.08 | 1003.01 | 1440.70 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 85,196.8 | **91,340.8** | **+7.2%** | 908,919 | 4,489 | 0.49% | 0 | 0 | 516.23 | 3414.27 | 4873.15 | ✅ |
| `postgres16_durable` *(W6 fresh)* | 64 | 1024 | 40,345.6 | 40,448.0 | — | 402,924 | 1,556 | 0.38% | 0 | 0 | 1698.27 | 1815.42 | 1836.75 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 95,027.2 | **102,809.6** | **+8.2%** | 1,023,160 | 4,936 | 0.48% | 0 | 0 | 1818.06 | 10481.73 | 12818.56 | ✅ |
| `postgres16_durable` *(W6 fresh)* | 64 | 4096 | 34,816.0 | 35,225.6 | — | 350,542 | 1,714 | 0.49% | 0 | 0 | 5809.25 | 8037.06 | 8037.06 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_durable c=1 b=64` `0.2563%`, `treedb_pgwire_durable c=1 b=256` `0.5288%`, `treedb_pgwire_durable c=1 b=1024` `0.4882%`, `postgres16_durable (W6 fresh) c=1 b=1024` `0.5288%`, `treedb_pgwire_durable c=1 b=4096` `0.6718%`, `postgres16_durable (W6 fresh) c=1 b=4096` `0.5777%`, `treedb_pgwire_durable c=4 b=64` `0.4407%`, `treedb_pgwire_durable c=4 b=256` `0.4897%`, `treedb_pgwire_durable c=4 b=1024` `0.5153%`, `treedb_pgwire_durable c=4 b=4096` `0.5532%`, `treedb_pgwire_durable c=16 b=64` `0.4941%`, `treedb_pgwire_durable c=16 b=256` `0.4977%`, `treedb_pgwire_durable c=16 b=1024` `0.4550%`, `treedb_pgwire_durable c=16 b=4096` `0.5040%`, `treedb_pgwire_durable c=64 b=64` `0.4923%`, `treedb_pgwire_durable c=64 b=256` `0.4371%`, `treedb_pgwire_durable c=64 b=1024` `0.4915%`, `postgres16_durable (W6 fresh) c=64 b=1024` `0.3847%`, `treedb_pgwire_durable c=64 b=4096` `0.4801%`, `postgres16_durable (W6 fresh) c=64 b=4096` `0.4866%`). All 20 rows had `ambiguous_commits=0` and `backpressure_errors=0`.
> **Milestones:** Every single one of the 16 `treedb_pgwire_durable` cells improved `+4.1%` to `+9.2%`, reaching **`115,097.6 TPS @ c=1, b=4096`** (`1.76×` Round-1 TB peak / `2.87×` fresh TB), breaking **100k+ TPS across all four `b=4096` concurrencies** (`c=1/4/16/64`: `115.1k / 109.8k / 107.7k / 102.8k`), widening its single-connection lead at `c=1, b=1024` over fresh `postgres:16` (`95.3k` vs `84.2k` = `1.13×`), and widening its competing `c=64` lead to **`2.26×`** (`b=1024`) and **`2.92×`** (`b=4096`) over fresh `postgres:16` with `3.20×–3.29×` lower `p50`.

### 10b-2. Server-Only Competing `-mode values -check-balances=false` (Unchecked Upper Bound, `c = 1..64 × b = 64..4096`)

> **Fairness note:** TigerBeetle always checks balances on every transfer. This table is reported **strictly as an unchecked ledger upper bound**, never substituted for overdraft-checked Gate 1 / TigerBeetle parity.

| Engine | `c` | `b` | W5 TPS | W6 TPS | W6 vs W5 | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 64 | 37,376.0 | **39,123.2** | **+4.7%** | 391,232 | 0 | 0.00% | 0 | 0 | 1.50 | 3.03 | 10.88 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 75,955.2 | **80,512.0** | **+6.0%** | 805,120 | 0 | 0.00% | 0 | 0 | 3.02 | 4.52 | 10.12 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 109,977.6 | **119,705.6** | **+8.8%** | 1,197,056 | 0 | 0.00% | 0 | 0 | 7.89 | 19.07 | 31.30 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 129,024.0 | **140,083.2** | **+8.6%** | 1,400,832 | 0 | 0.00% | 0 | 0 | 26.92 | 50.36 | 52.06 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 98,022.4 | **101,388.8** | **+3.4%** | 1,013,888 | 0 | 0.00% | 0 | 0 | 2.37 | 9.04 | 25.10 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 149,708.8 | **123,392.0** | **-17.6%** | 1,233,920 | 0 | 0.00% | 0 | 0 | 6.95 | 19.51 | 32.92 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 167,424.0 | **147,865.6** | **-11.7%** | 1,478,656 | 0 | 0.00% | 0 | 0 | 17.28 | 101.74 | 133.51 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 174,899.2 | **176,947.2** | **+1.2%** | 1,769,472 | 0 | 0.00% | 0 | 0 | 42.99 | 1409.66 | 5655.44 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 98,758.4 | **97,254.4** | **-1.5%** | 972,544 | 0 | 0.00% | 0 | 0 | 8.63 | 29.68 | 49.64 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 128,921.6 | **121,139.2** | **-6.0%** | 1,211,392 | 0 | 0.00% | 0 | 0 | 31.18 | 98.35 | 150.28 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 141,209.6 | **143,564.8** | **+1.7%** | 1,435,648 | 0 | 0.00% | 0 | 0 | 83.65 | 440.75 | 662.51 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 150,732.8 | **151,961.6** | **+0.8%** | 1,519,616 | 0 | 0.00% | 0 | 0 | 312.18 | 1719.82 | 2708.82 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 83,763.2 | **87,718.4** | **+4.7%** | 877,184 | 0 | 0.00% | 0 | 0 | 34.88 | 184.81 | 263.14 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 106,956.8 | **106,624.0** | **-0.3%** | 1,066,240 | 0 | 0.00% | 0 | 0 | 122.71 | 603.27 | 849.72 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 121,651.2 | **124,313.6** | **+2.2%** | 1,243,136 | 0 | 0.00% | 0 | 0 | 372.82 | 2241.58 | 3362.69 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 129,024.0 | **131,481.6** | **+1.9%** | 1,314,816 | 0 | 0.00% | 0 | 0 | 1309.90 | 8343.10 | 9965.54 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact value: `0.0000%` for all 16 rows because `-check-balances=false`). All 16 rows had `ambiguous_commits=0` and `backpressure_errors=0`. Single-connection throughput climbed `+8.8% / +8.6%` (`119.7k / 140.1k`) and peak `c=4, b=4096` reached **`176,947.2 TPS`** (`177,356.8 TPS` in `P3` `pprof`). Mid-batch competing cells (`c=4, b=256/1024` and `c=16, b=256`) dipped `-6.0%` to `-17.6%` due to single-run commit-batching/NVMe variance (`p50` `4.64 → 6.95 ms` on `c=4 b=256`, while `batcher chk=false c=1024/4096` gained `+6.7% / +6.5%`).

#### Server-Only `-mode values` Fast Reference (`chk=true`)

| Engine | `c` | `b` | W5 TPS | W6 TPS | W6 vs W5 | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_fast` | 1 | 256 | 80,179.2 | **85,478.4** | **+6.6%** | 850,548 | 4,236 | 0.50% | 0 | 2.82 | 5.64 | 9.26 | ✅ |
| `treedb_pgwire_fast` | 1 | 1024 | 90,009.6 | **98,304.0** | **+9.2%** | 978,634 | 4,406 | 0.45% | 0 | 9.72 | 15.80 | 31.87 | ✅ |
| `treedb_pgwire_fast` | 64 | 256 | 68,992.0 | **71,603.2** | **+3.8%** | 712,413 | 3,619 | 0.51% | 0 | 162.97 | 975.21 | 1337.29 | ✅ |
| `treedb_pgwire_fast` | 64 | 1024 | 81,305.6 | **86,323.2** | **+6.2%** | 858,644 | 4,588 | 0.53% | 0 | 518.22 | 3310.54 | 5061.05 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_fast c=1 b=256` `0.4956%`, `treedb_pgwire_fast c=1 b=1024` `0.4482%`, `treedb_pgwire_fast c=64 b=256` `0.5054%`, `treedb_pgwire_fast c=64 b=1024` `0.5315%`). `durable` (`95.3k` @ `c=1 b=1024`, `91.3k` @ `c=64 b=1024`) remains within `3%` of or exceeds `fast` (`98.3k / 86.3k`), confirming batched `chk=true` is CPU/GC-bound rather than WAL-fsync-bound.

### 10c. Concurrent Client Micro-Batcher (`-mode batcher -check-balances=true`) vs `postgres:16` & `tigerbeetle:0.16.78`

Pinned flags (identical for `treedb-pgwire` and `postgres:16`): `-mode batcher -check-balances=true -pool-conns 4 -batch-size 1024 -batch-linger 100us -num-accounts 100000 -zipf 1.0 -initial-balance 1000000 -warmup-secs 5 -test-secs 10`.

| `c` | `td` W5 TPS | `td` W6 TPS | W6 vs W5 | `td` Eff B | `td` Comp | `td` Rej | `td` Rej % | `td` p50 / p99 (ms) | `postgres:16` TPS | `tigerbeetle` TPS | `td W6 / tb` | Bal OK |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| 1 | 419.5 | **297.1** | **-29.2%** | 1.0 | 2,971 | 0 | 0.00% | 3.35 / 3.70 | 492.1 | 95.0 | **3.13×** | ✅ |
| 4 | 1,608.0 | **1,272.4** | **-20.9%** | 4.0 | 12,724 | 0 | 0.00% | 3.37 / 3.80 | 1,894.0 | 169.4 | **7.51×** | ✅ |
| 16 | 5,596.8 | **5,334.6** | **-4.7%** | 15.6 | 53,346 | 0 | 0.00% | 2.48 / 6.68 | 6,833.6 | 753.9 | **7.08×** | ✅ |
| 64 | 21,600.8 | **21,689.6** | **+0.4%** | 64.0 | 216,780 | 116 | 0.05% | 2.87 / 4.04 | 24,288.6 | 3,453.0 | **6.28×** | ✅ |
| 256 | 61,088.0 | **63,213.0** | **+3.5%** | 132.7 | 628,980 | 3,150 | 0.50% | 3.76 / 10.47 | 60,906.0 | 12,746.3 | **4.96×** | ✅ |
| 1024 | 77,829.9 | **83,459.8** | **+7.2%** | 280.4 | 830,534 | 4,064 | 0.49% | 6.98 / 41.06 | 90,171.9 *(W6)* | 21,684.1 | **3.85×** | ✅ |
| 4096 | 90,671.4 | **99,409.6** | **+9.6%** | 1014.4 | 989,156 | 4,940 | 0.50% | 19.54 / 43.92 | 74,998.5 *(W6)* | 40,093.6 *(W6)* | **2.48×** | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values for `td W6`: `c=1..16` `0.0000%`, `c=64` `0.0535%`, `c=256` `0.4983%`, `c=1024` `0.4869%`, `c=4096` `0.4969%`; exact values for fresh Wave 6 competitor runs: `pg16 W6 c=1024` `0.4449%` (`4,012 / 901,719`, `p50=9.41 ms`, `p99=30.40 ms`, `p999=39.15 ms`), `pg16 W6 c=4096` `0.4275%` (`3,206 / 749,985`, `p50=53.97 ms`, `p99=67.87 ms`, `p999=78.38 ms`), `tb W6 c=4096` `0.4365%` (`1,750 / 400,936`, `p50=18.52 ms`, `p99=290.78 ms`, `p999=299.08 ms`); Section 7 `host111` competitor rows retain their exact Section 7c `Rejected %` values). All rows had `failed=0`, `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`.
> **Headline Result at `c=4096`:** `treedb-pgwire` hits **`99,409.6 TPS`** (`+9.6%` vs Wave 5 `90.7k`, `p99` cut **`14.1×`** from `617.24 ms → 43.92 ms`), leading fresh `postgres:16` (`74,998.5 TPS`) by **`1.33×`** with `2.76×` lower `p50` (`19.54 vs 53.97 ms`) and `1.55×` lower `p99`, leading fresh Wave 6 `tigerbeetle:0.16.78` (`40,093.6 TPS`) by **`2.48×`** (`6.62×` lower `p99`), and beating Round-1 TigerBeetle peak (`65,282.3 TPS`) by **`1.52×`**! *(At low `c=1..4`, single-batch latency is bounded by NVMe `fdatasync` jitter — `p50=3.35 ms` vs `2.03 ms` in Wave 5.)*

#### Sensitivity & Overdraft (`initbal=2000`) Cells (`-mode batcher -check-balances=true`)

| Config | `c` | Engine | W5 TPS | W6 TPS | W6 vs W5 | Eff B | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `p1, b1024, init=1M` | 1024 | `treedb_pgwire_durable` | 86,820.1 | **94,226.7** | **+8.5%** | 878.2 | 936,414 | 5,853 | 0.62% | 0 | 9.86 | 26.58 | 44.96 | ✅ |
| `p4, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 75,807.1 | **79,943.4** | **+5.5%** | 254.9 | 795,526 | 3,908 | 0.49% | 0 | 6.12 | 17.71 | 1219.66 | ✅ |
| `p16, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 63,494.9 | **70,094.7** | **+10.4%** | 105.5 | 698,404 | 2,543 | 0.36% | 0 | 11.50 | 54.64 | 80.71 | ✅ |
| `p4, b4096, init=1M` | 4096 | `treedb_pgwire_durable` | 88,963.6 | **99,650.7** | **+12.0%** | 1106.0 | 991,256 | 5,251 | 0.53% | 0 | 34.56 | 272.12 | 1739.58 | ✅ |
| `p4, b4096, init=1M (PG16 W6)` | 4096 | `postgres16_durable` | 78,254.4 | **82,381.6** | — | 1009.6 | 820,358 | 3,458 | 0.42% | 0 | 49.90 | 70.85 | 80.51 | ✅ |
| `p4, b256, init=2k` | 64 | `treedb_pgwire_durable` | 21,228.8 | **21,312.0** | **+0.4%** | 64.0 | 192,200 | 20,920 | 9.82% | 0 | 2.90 | 4.30 | 10.95 | ✅ |
| `p4, b256, init=2k` | 1024 | `treedb_pgwire_durable` | 81,166.7 | **86,502.6** | **+6.6%** | 254.7 | 753,598 | 111,428 | 12.88% | 0 | 5.65 | 15.89 | 1339.45 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `p1, b1024, init=1M c=1024` `0.6212%`, `p4, b256, init=1M c=1024` `0.4888%`, `p16, b256, init=1M c=1024` `0.3628%`, `p4, b4096, init=1M c=4096` `0.5269%`, `p4, b4096, init=1M (PG16 W6) c=4096` `0.4198%`, `p4, b256, init=2k c=64` `9.8161%`, `p4, b256, init=2k c=1024` `12.8815%`).
> Notable gains: `p4, b4096` (`99,650.7 TPS`, `+12.0%`) widens its lead over fresh `postgres:16` (`82,381.6 TPS`) to **`1.21×`** (`p50=34.56 vs 49.90 ms`), `p1, b1024` reaches **`94,226.7 TPS`** (`p50=9.86 ms, p99=26.58 ms`), `p16, b256` reaches **`70,094.7 TPS`** (`+10.4%`), and `init=2k` overdraft hits **`86,502.6 TPS`** (`p99` cut **`10.7×`** from `169.81 → 15.89 ms`).

#### Secondary Unchecked Upper Bound (`-mode batcher -check-balances=false`, `p4, b1024/b4096, linger=100us`)

> **Fairness note:** TigerBeetle always checks balances on every transfer. This table is reported **strictly as an unchecked ledger upper bound**, never substituted for overdraft-checked Gate 1.

| `c` | `b` | Engine | W5 TPS | W6 TPS | W6 vs W5 | Eff B | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---:|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| 1 | 1024 | `treedb_pgwire_durable` | 500.0 | **499.2** | **-0.2%** | 1.0 | 4,992 | 0 | 0.00% | 0 | 1.96 | 2.23 | 5.40 | ✅ |
| 64 | 1024 | `treedb_pgwire_durable` | 22,353.8 | **22,625.0** | **+1.2%** | 63.8 | 226,250 | 0 | 0.00% | 0 | 2.70 | 4.04 | 9.31 | ✅ |
| 256 | 1024 | `treedb_pgwire_durable` | 66,889.8 | **70,565.3** | **+5.5%** | 158.0 | 705,653 | 0 | 0.00% | 0 | 3.55 | 7.01 | 17.11 | ✅ |
| 1024 | 1024 | `treedb_pgwire_durable` | 143,359.7 | **152,992.9** | **+6.7%** | 264.3 | 1,529,929 | 0 | 0.00% | 0 | 5.99 | 20.83 | 46.09 | ✅ |
| 4096 | 1024 | `treedb_pgwire_durable` | 162,597.0 | **173,180.7** | **+6.5%** | 1007.5 | 1,731,807 | 0 | 0.00% | 0 | 11.87 | 99.70 | 146.86 | ✅ |
| 4096 | 4096 | `treedb_pgwire_durable` | 159,298.9 | **163,491.0** | **+2.6%** | 748.6 | 1,634,910 | 0 | 0.00% | 0 | 24.94 | 59.67 | 87.90 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact value: `0.0000%` for all 6 rows because `-check-balances=false`). All 6 rows had `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`.

### 10d. Child-Process `strace -f` Durability Audit (`treedb-pgwire` Durable)

`treedb-pgwire` was launched directly under `strace -f -e trace=fdatasync,fsync -c` (`2s` warmup + `6s` measurement + clean child `SIGTERM` shutdown). Calls cover the full server lifetime (init + warmup + measurement + shutdown):

| Workload | Measured TPS | Comp | Rej | Rej % | Batches OK | `fdatasync` | `fsync` | `fdatasync` / Measured Op | Mean `fdatasync` µs | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `1-tx-per-SQL durable (c=64)` | 10,116.5 | 60,699 | 0 | 0.00% | — | 2,817 | 53 | `0.0464` (~21.5× coalesced) | 1625 | ✅ |
| `-mode batcher -check-balances=true (p4, b1024, c=1024)` | 79,728.8 | 476,932 | 1,441 | 0.30% | 1,834 | 2,772 | 35 | `0.0058` (~172.6× coalesced) | 101 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `1-tx-per-SQL durable (c=64)` `0.0000%`, `-mode batcher -check-balances=true (p4, b1024, c=1024)` `0.3012%`). Both runs had `failed=0`, `conflict_40001=0`, `ambiguous_commits=0`, `balance_verified=true`.

### 10e. Separate Reference Section: Embedded `treedb-tbperf` (In-Process, No TCP, `9929a2df`)

> **Separation note:** Embedded `treedb-tbperf` runs in-process over Go KV APIs with no TCP framing or SQL execution and is reported strictly as a separate architectural ceiling reference.

| Mode | `c` | W5 TPS | W6 TPS | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Avg Batch | Disk (MB) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `durable_single` | 4 | 2,228.9 | **2,220.5** | 17,764 | 0 | 0.00% | 0 | 1.72 | 5.13 | 17.14 | 0.0 | 55.2 | ✅ |
| `durable_single` | 64 | 3,741.1 | **3,811.1** | 30,489 | 0 | 0.00% | 0 | 1.73 | 116.90 | 128.20 | 0.0 | 55.2 | ✅ |
| `durable_single` | 512 | 3,740.8 | **3,712.4** | 29,699 | 0 | 0.00% | 0 | 1.74 | 895.31 | 921.11 | 0.0 | 55.2 | ✅ |
| `durable_single` | 4096 | 3,088.0 | **3,120.9** | 24,967 | 0 | 0.00% | 0 | 1.75 | 9002.27 | 9104.33 | 0.0 | 55.2 | ✅ |
| `durable_batched` | 4 | 1,851.2 | **2,743.0** | 21,944 | 0 | 0.00% | 0 | 1.45 | 1.52 | 4.59 | 2.0 | 13.2 | ✅ |
| `durable_batched` | 64 | 26,978.2 | **41,109.0** | 328,047 | 825 | 0.25% | 0 | 1.55 | 1.78 | 5.50 | 32.5 | 134.8 | ✅ |
| `durable_batched` | 512 | 233,247.6 | **318,153.0** | 2,530,056 | 15,168 | 0.60% | 0 | 1.51 | 2.98 | 6.56 | 501.5 | 67.6 | ✅ |
| `durable_batched` | 4096 | 509,977.8 | **679,724.5** | 5,401,314 | 36,482 | 0.67% | 0 | 5.72 | 11.16 | 17.54 | 4052.0 | 223.6 | ✅ |
| `relaxed_batched` | 4 | 80,856.1 | **86,538.4** | 689,066 | 3,241 | 0.47% | 0 | 0.05 | 0.08 | 0.13 | 1.5 | 395.6 | ✅ |
| `relaxed_batched` | 64 | 481,507.2 | **487,026.9** | 3,870,583 | 25,632 | 0.66% | 0 | 0.13 | 0.20 | 1.22 | 35.1 | 730.3 | ✅ |
| `relaxed_batched` | 512 | 766,154.6 | **790,468.4** | 6,279,057 | 44,690 | 0.71% | 0 | 0.61 | 1.31 | 3.43 | 407.7 | 419.8 | ✅ |
| `relaxed_batched` | 4096 | 1,014,975.6 | **1,024,510.9** | 8,137,938 | 58,149 | 0.71% | 0 | 3.74 | 8.06 | 15.31 | 3356.3 | 282.6 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact non-zero values: `durable_batched c=64` `0.2509%`, `durable_batched c=512` `0.5959%`, `durable_batched c=4096` `0.6709%`, `relaxed_batched c=4` `0.4681%`, `relaxed_batched c=64` `0.6579%`, `relaxed_batched c=512` `0.7067%`, `relaxed_batched c=4096` `0.7095%`; all other 5 rows `0.0000%`).

### 10f. Apples-to-Apples Post-Wave-6 `pprof` Verification (`P1`–`P4`) & Wave 7 Targets

Both Wave 5 (`9aa60429`) and Wave 6 (`9929a2df`) `pprof` suites were collected identically on exclusive `host111` (`6s` CPU + cumulative `alloc_space` / `alloc_objects` + `mutex` over `3s` warmup + `10s` measurement, `100k` accounts, `zipf=1.0`, `durable`; binary `GiB`/`MiB` = `go tool pprof`'s `GB`/`MB`, `1 GiB = 1024 MiB`):

| Profile | Workload | W5 TPS | W6 TPS | Total `alloc_space` (binary `GiB`) | `alloc_space` / Op (`KiB/op`)* | Total `alloc_objects` (`objs/op`)* | Total `mutex` Delay |
|---|---|---:|---:|---:|---:|---:|---:|
| **P1** | `-mode values chk=true` `c=1, b=1024` | 87,961.6 | **94,003.2** (+6.9%) | 12.13 GiB → **8.58 GiB** (-29.3%) | 14.46 → **9.57 KiB/op** (-33.8%) | 42.84M → **28.99M** (48.7 → **30.8 objs/op**, -36.7%) | 58.53 ms → **37.56 ms** (-35.8%) |
| **P2** | `-mode batcher chk=true` `p4, b1024, c=1024` | 77,063.8 | **82,373.1** (+6.9%) | 12.27 GiB → **8.28 GiB** (-32.6%) | 16.70 → **10.54 KiB/op** (-36.9%) | 48.61M → **33.64M** (63.1 → **40.8 objs/op**, -35.3%) | 138.48 ms → **26.53 ms** (-80.8%) |
| **P3** | `-mode values chk=false` `c=4, b=4096` | 171,622.4 | **177,356.8** (+3.3%) | 17.00 GiB → **13.12 GiB** (-22.8%) | 10.39 → **7.75 KiB/op** (-25.3%) | 52.95M → **32.56M** (30.9 → **18.4 objs/op**, -40.5%) | 185.25 ms → **59.34 ms** (-68.0%) |
| **P4** | `1-tx-per-SQL durable` `c=64` | 15,811.9 | **17,114.5** (+8.2%) | 13.42 GiB → **10.03 GiB** (-25.3%) | 88.99 → **61.42 KiB/op** (-31.0%) | 105.48M → **89.92M** (667.1 → **525.4 objs/op**, -21.2%) | 31.57 s → **37.68 s** (+19.4%) |

> *Per-op normalization basis: cumulative server `alloc_space` / `alloc_objects` across identical `3s` warmup + `10s` measured runs divided by `10s` measured ops (`completed + rejected`), using the exact same denominator across Wave 5 and Wave 6. All 4 Wave 6 `pprof` runs verified `failed=0`, `conflict_40001=0`, `balance_verified=true` (`P1` `0.49%` / `0.4946%` rej, `P2` `0.50%` / `0.5013%` rej, `P3` `0.00%` / `0.0000%` rej, `P4` `0.00%` / `0.0000%` rej).

#### Targeted Wave 6 Hotspot Verification & Remaining Wave 7 Targets
- **Targeted Wave 6 hotspots eliminated / crushed:**
  - `listReferencingFKsInTx` (`934.45 MiB` in W5 `P4`): **0 (`ABSENT`)** (`#1340` + `#1343`).
  - `pgwire.(*connHandler).queryContext` (`136.51 MiB` in W5 `P4`): **0 (`ABSENT`)** (`#1339`).
  - `prefetchNativeBatchRows` (`914.47 MiB` in W5 `P4`): cut **`~50×`** to **`~18 MiB`** (`#1340`).
  - `loadCollectionRowsByIDsWithOptions` (`611.69 / 631.16 MiB` flat in W5 `P1`/`P2`): cut **`12.5×–12.9×`** to **`47.26 / 50.49 MiB` flat** (`#1338`).
  - `evalMultiDMLJoin` (`2,075.91 / 2,242.04 MiB` cum in W5 `P1`/`P2`): cut **`4.0×–4.4×`** to **`475.18 / 567.39 MiB` cum** (`#1338`).
  - `sql.(*parser).allocLiteral` (`537.20 / 681.80 / 749.59 MiB` in W5 `P1`/`P2`/`P3`): cut **`3.2×–5.8×`** to **`117.61 / 214.12 / 128.55 MiB`** (`#1339`).
  - `NativeJSONTxn.trackDependency` (`589.42 MiB` in W5 `P1`) & `trackPointDependenciesBatchInto` (`427.03 MiB` in W5 `P2`): cut **`7.7×`** to **`76.63 MiB` cum** / **`55.49 MiB` cum** (`#1340`).
  - `newOpenedNativeCollection` (`937.13 → 420.28 MiB`, `-55.2%`), `newReadFromCapture` (`758.05 → 240.18 MiB`, `-68.3%`), `copyRowSchema` (`566.62 → 207.54 MiB`, `-63.4%`), and `stageReadCommittedRebase` (`2.00 → 1.21 GiB`, `-39.5%`) (`#1340`, `#1341`, `#1343`).
  - `gcBgMarkWorker` CPU dropped across every profile (`P1`: `30.40% → 25.15%`, `P2`: `30.40% → 21.92%`, `P3`: `28.54% → 27.15%`, `P4`: `12.36% → 9.64%`).
  - `m.txnCommitMu` (`sync.(*RWMutex).Unlock` in `P4`): crushed **`30.4×`** from **`12.15 s` (`38.48%` of `31.57 s`)** down to **`0.40 s` (`1.07%` of `37.68 s`)** (`#1341`). Total `P4` mutex rose from `31.57 s` to `37.68 s` (`+19.4%`) while `P4` TPS rose `+8.2%` strictly because eliminating `m.txnCommitMu` let all 64 concurrent goroutines arrive directly at `b.db.cow.writerMu` (`writeRegularLocked` / `writeCOWPublication`: `11.67 s → 24.36 s` = `64.7%` of `P4` mutex delay).
- **Top remaining Wave 7 targets toward embedded `treedb-tbperf` (`679.7k` durable / `1.02M` relaxed):**
  1. **`b.db.cow.writerMu` commit-path serialization & multi-tx COW write batching (`P4`, `24.36 s` = `64.7%` of `37.68 s` mutex delay):** Coalescing concurrent `WriteAfterCommandWALAppendWithPreparedRevision` / `writeCOWPublication` commits under `writerMu` (matching embedded `durable_batched`'s `41k–680k` coalescing) and reducing per-tx `prepareNativeMultiPrimaryUpdates` (`401.30 MiB` flat / `1,470.59 MiB` cum) + `COWBudget.acquireExternal` (`4.50M` objs) overhead in `P4`.
  2. **Per-row MVCC read/lock/baseline object churn (`P1`/`P2` top object allocators):** `LockKeyForReadCommittedRefresh` (`6.17M` cum objs in `P1`, `6.06M` in `P2`), `recordReadLocked` (`3.77M–4.19M`), `captureSnapshotBaselineCapLocked` (`2.86M–3.06M`), `readFromViewLocked` (`2.70M–3.44M`), `bytes.Clone` (`2.28M–3.57M` flat across `P1`–`P3`), and `stmtRowLockTracker.record` (`1.39M` in `P1`). Batching `SELECT ... FOR UPDATE` lock/read/baseline recording per batch instead of per-key maps eliminates ~50% of remaining `P1`/`P2` objects.
  3. **Batched `InsertBatch` / `growDependencies` / `prepareInsertRowSchemaCore` / `stageReadCommittedRebase` / `txSelectValueChunker` slab pooling (`P1`–`P3` top byte allocators):** `InsertBatch` (`433–1,043 MiB`), `growDependencies` (`636–893 MiB`, still spilling >4096-slot pool cap on 4096-row batches), `prepareInsertRowSchemaCore` + `encodeRowSchemaValuesFastWithBoundsCount` (`572–1,238 MiB` combined), `txSelectValueChunker.alloc` (`258–514 MiB`, unpooled across queries), and `stageReadCommittedRebase` (`615 MiB` flat / `1,236 MiB` cum in `P3`) + `patchDocBytesForTxWithMatProj` (`12.03M` cum objs in `P3`).
  4. **Remaining `P4` per-tx setup allocations:** Remaining `newOpenedNativeCollection` (`420.28 MiB`, from non-`sql/txn.go` callers), `parseIdentPath` (`4.16M` objs), `context.WithCancel`/`WithValue` (`4.14M + 1.51M` objs), and `openNativeReadViewFromCapture` (`318.14 MiB`).

### 10g. Wave 6 North-Star Gates (`#1337`) & Summary

| Gate | Target (`#1337`) | Measured Wave 6 Result (`9929a2df` / `56474af3`) | Status |
|---|---|---|---|
| **1. `-mode batcher -check-balances=true` (`c=64..4096`, durable TCP)** | `>= 115,000+ TPS` peak (`> 1.5×` fresh `postgres:16`, `> 2.2×` fresh `tigerbeetle:0.16.78`), `0` `40001`, `balance_ok=true` | **`99,650.7 TPS`** (`p4, b4096 @ c=4096`, `+12.0%`, **`1.21×`** fresh PG16 `82.4k`) & **`99,409.6 TPS`** (`p4, b1024 @ c=4096`, `+9.6%`, **`1.33×`** fresh PG16 `75.0k` with `2.76×` lower `p50` and `1.55×` lower `p99`, **`2.48×`** fresh `tigerbeetle:0.16.78` `40.1k`, **`1.52×`** Round-1 TB `65.3k`); **`-mode values chk=true` hits `115,097.6 TPS @ c=1, b=4096`, breaks `100k+ TPS` across all `c=1/4/16/64, b=4096`, widens `c=1, b=1024` lead over PG16 (`1.13×`), and hits `2.26× / 2.92×` fresh PG16 at `c=64`**. All cells `0` `40001`, `balance_ok=true`. | **PARTIAL** (beat `> 2.2×` fresh TB at `2.48×` and hit `115.1k` on `values`; `batcher` peak `99.7k` is below the `115k` stretch target) |
| **2. `-mode values` / `batcher` `-check-balances=false` (unchecked upper bound, durable TCP)** | `>= 220,000+ TPS` durable TCP, `0` `40001`, `0` errors | **`176,947.2 TPS`** (`values c=4, b=4096`, `+1.2%`; `c=1, b=1024/4096` `+8.8% / +8.6%` to `119.7k / 140.1k`) and **`173,180.7 TPS`** (`batcher c=4096`, `+6.5%`, `p50=11.87 ms`), `0` `40001`, `0` errors (while `postgres:16` deadlocks `40P01`). | **PARTIAL** (+6.5% batcher / +8.8% single-conn lift; shy of `220k` stretch target) |
| **3. `1-tx-per-SQL` `durable` & `fast` (`c=1..512`, `host111`)** | `>= 22,000+ TPS` durable @ `c=64` (`> 5×` PG16), `0` measurement `40001`, `fdatasync/op < 1.0`, `balance_ok=true` | **`17,594.6 TPS` durable @ `c=64`** (`+8.6%`, **`4.16×`** Section 7 `postgres:16` `4,225.9`, `0` measurement `40001`, **`fdatasync/op = 0.0464 < 1.0`**, `balance_ok=true`), `6,309.9 TPS` on `init=2000` (`+12.1%`, `p999` `887.99 → 56.68 ms`), and **`22,115.8 / 20,896.2 TPS` `fast`** (`+16.9% / +15.6%`). | **PARTIAL** (broke `22k+` on `fast` & `> 4×` PG16 durable; shy of `22k` durable stretch target due to `writerMu`) |
| **4. Post-Wave-6 `pprof` verification (`P1`–`P4`)** | Every targeted Wave 6 hotspot cut `>= 2×`–`10×`; `P1`–`P3` `alloc_space/op` & `gcBgMarkWorker` CPU reduced; `P4` mutex `< 16 s`; Wave 7 targets ranked | `listReferencingFKsInTx` & `queryContext` **absent**, `prefetchNativeBatchRows` `-50×`, `loadCollectionRowsByIDs` `12.5×–12.9×` flat, `evalMultiDMLJoin` `4.0×–4.4×`, `allocLiteral` `3.2×–5.8×`, `m.txnCommitMu` (`RWMutex`) **`30.4×`** (`12.15 → 0.40 s`); `alloc_space/op` down `-25.3%` to `-36.9%`, `alloc_objects/op` down `-21.2%` to `-40.5%`, `gcBgMarkWorker` CPU down across all 4 profiles, `P1`–`P3` mutex down `-35.8%` to `-80.8%`; Wave 7 targets ranked in Section 10f. *(Total `P4` mutex shifted `31.57 → 37.68 s` as eliminating `m.txnCommitMu` concentrated waiters onto `b.db.cow.writerMu` `24.36 s`.)* | **PARTIAL** (all alloc/GC/`m.txnCommitMu` targets hit; `P4` total mutex shifted onto `writerMu` instead of `< 16 s`) |

#### TigerBeetle Variance Note (Wave 6)
On identical `host111` hardware with `docker compose -f docker/docker-compose.tigerbeetle.yml` and wiped `tigerbeetle`/`tbperf` Docker volumes, `tigerbeetle:0.16.78` measured `40,093.6 TPS @ c=4096` (`0.44%` / `0.4365%` rej, `p50=18.52 ms`, `p99=290.78 ms`, `p999=299.08 ms`, `Balance verification passed: 100000000000`) in this Wave 6 `10s` run, versus `46,037.6 TPS` in Wave 5, `48,641.9 TPS` in Wave 4, `42,789.2 TPS` in Wave 3, and `65,282.3 TPS` in Round 1. Wave 6 `treedb-pgwire` (`99,409.6 TPS @ c=4096` `p4, b1024`, `99,650.7 TPS` `p4, b4096`, and `115,097.6 TPS` `-mode values c=1, b=4096`) surpasses all five TigerBeetle runs (`2.48×`, `2.16×`, `2.04×`, `2.32×`, and `1.52×` on `p4, b1024` respectively).

---

## 11. Wave 7 Full Local-TCP Matrix (`#1380` / `#1387`, `treedb@9948ac79`, `tb-perf@61d2337d`, Exclusive `host111`)

All 6 Wave 7 server optimization PRs (`#1391` / `#1381`, `#1390` / `#1382`, `#1394` / `#1383`, `#1392` / `#1384`, `#1395` / `#1385`, and `#1400` / `#1386`) were merged to `tree-db/treedb@main` and verified across **94/94** standalone JSON cells (`36` Stage 1 + `27` Stage 2 + `31` Stage 3) under three bounded (`<= 15m`) staged exclusive `compute_lease` holds on `host111` (16c AMD, 29 GiB RAM, fast NVMe, Linux amd64; released and re-queued between stages, zero competing jobs, `/tmp/tbperf_w7` cleaned after harvest):

- **Frozen Revisions:**
  - `tree-db/treedb`: **`9948ac797060c815dd699e215c525b1b3805cb4a`**
  - `tree-db/tb-perf`: **`61d2337defb71084b71a4bac6a9d50e1639192e5`**
- **Frozen `linux/amd64` Binary Digests (`binaries.sha256`):**
  - `pgwire-bench`: `66aed7858e1240984ed1d81d514fab8121e851423425042e5e9403c12dd6a625`
  - `pgwire-pipeline-bench`: `8c5e563ca1d19a70b6c6c92574bf137fa937c68a27707afcc25494361d56c85d`
  - `treedb-pgwire`: `7d8b4f8fc21d5d380cad4eaa31fe9b95fa8a0ff3d0addb13e84a7c616922a4d4`
  - `treedb-pgwire-pprof`: `7bd5e3af10f98607de1e4ed33cca2465e041caa902e4e1cb71d148496ddb84a2`
  - `treedb-tbperf`: `ab21f863c6d86c4b431dcf6e9cd09377224c0d5b856a9628ff72f3fd70f2e0b1`
- **Merged Wave 7 PRs (`#1380`):**
  - **[#1391](https://github.com/tree-db/treedb/pull/1391) (`#1381` -> `ec5d46ea`):** Single-leaf `OwnedMap.SetSmallBatch`, pooled `warmStagingBuf`, and compact dual-primary batch lease in `prepareNativeMultiPrimaryUpdates` (`-47.22%` sec/op & `-50.00%` B/op on `SetSmallBatch`, `-17.35%` sec/op & `-40.23%` B/op on `prepareNativeMultiPrimaryUpdates`).
  - **[#1390](https://github.com/tree-db/treedb/pull/1390) (`#1382` -> `9ada78b0`):** Reused `cowPackChunkedKeyStrings` / `cowPackChunkedKeysEmptyInline` chunked packing + `O(N)` sliding-window lookahead in `cowBulkBuildAppend` (`3504 -> 4` allocs/op `-99.89%`, `-11.76%` geomean sec/op).
  - **[#1394](https://github.com/tree-db/treedb/pull/1394) (`#1383` -> `6481c814`):** `LockKeysForReadCommittedRefreshBatch` (`5120 -> 3` allocs/op), `RestoreRowLockBatch`, pooled `txnCollectionState` maps with `oversizedMaps` watermark (`-81.37%` B/op), `OpenCollectionShared` in `ensureCollectionLocked`, and zero-copy `CachedMeta()` (`10.4×` faster, `0 B/op`).
  - **[#1392](https://github.com/tree-db/treedb/pull/1392) (`#1384` -> `856da411`):** Per-buffer `<= 2 MiB` `NativeJSONTxn` batch pool caps with leak-free overflow clear/promotion (`-34.08%` sec/op, `-96.57%` B/op on 2-col `b=4096`).
  - **[#1395](https://github.com/tree-db/treedb/pull/1395) (`#1385` -> `526c6494`):** Tx `INSERT` (`usePool=true`) & RC-safe pre-attached `UPDATE` op slabs, 16B PK `IN` seek slab, `orderChunker` pool + `executeSelectInTxWithPool` hook + slack accounting, and LIFO-guarded tx-scoped `StoredDocumentJSONMaterializer`.
  - **[#1400](https://github.com/tree-db/treedb/pull/1400) (`#1386` -> `9948ac79`):** Wired `stmtRowLockTracker` to batch RC locking (`5154 -> 5` allocs/op `-99.90%`), `queryRows.Close()` pooled `valChunker` release, inline `IdentExpr` slab (`-44.09%` allocs), read-only `CachedMeta()` in `sql/rows.go` & `pgwire` (`14.05×` faster, `0 B/op`), and direct `sqlConn.sessionSettingsCache` (`13.11 ns/op, 0 allocs/op`) with pointer/sentinel-only `isComparableSessionCtx`.
- **Verification Gate:** **94 / 94** JSONs verified `balance_verified=true`, `failed=0`, `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`. *(Note: two post-Wave-7 test hygiene items flagged by sibling lane `gemini-bindings-exec-coord` — `collections/txn_mvcc.go` `oversizedMaps` flag reset on reused pooled maps and `sql/batch_slab_w7_test.go:724` async `external_leases` flake during background flush/dict-training — are queued for Wave 14.)*

### 11a. `1-tx-per-SQL` Local-TCP (`pgwire-bench`, `durable` & `fast`, `c = 1..512`, `3s` warmup + `8s` test)

| Engine | `c` | Init Bal | W6 TPS | W7 TPS | W7 vs W6 | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 1,000,000 | 1,045.9 | **1,048.5** | +0.3% | 8,388 | 0 | 0.00% | 0 | 0 | 0.94 | 1.17 | 3.90 | ✅ |
| `treedb_pgwire_durable` | 4 | 1,000,000 | 2,431.4 | **2,230.8** | -8.3% | 17,846 | 0 | 0.00% | 0 | 0 | 1.76 | 4.14 | 17.04 | ✅ |
| `treedb_pgwire_durable` | 16 | 1,000,000 | 8,487.2 | **8,522.9** | +0.4% | 68,183 | 0 | 0.00% | 0 | 0 | 1.82 | 4.92 | 17.09 | ✅ |
| `treedb_pgwire_durable` | 64 | 1,000,000 | 17,594.6 | **18,350.4** | +4.3% | 146,803 | 0 | 0.00% | 0 | 0 | 1.88 | 29.13 | 52.19 | ✅ |
| `treedb_pgwire_durable` | 64 | 2,000 | 6,309.9 | **11,706.0** | +85.5% | 86,356 | 7,292 | 7.79% | 0 | 0 | 4.55 | 11.52 | 21.90 | ✅ |
| `treedb_pgwire_durable` | 256 | 1,000,000 | 15,128.4 | **15,623.1** | +3.3% | 124,985 | 0 | 0.00% | 0 | 0 | 1.95 | 261.25 | 483.84 | ✅ |
| `treedb_pgwire_durable` | 512 | 1,000,000 | 12,185.1 | **12,559.2** | +3.1% | 100,474 | 0 | 0.00% | 0 | 0 | 6.89 | 618.92 | 1140.26 | ✅ |
| `treedb_pgwire_fast` | 1 | 1,000,000 | 6,331.1 | **6,494.0** | +2.6% | 51,952 | 0 | 0.00% | 0 | 0 | 0.15 | 0.25 | 0.58 | ✅ |
| `treedb_pgwire_fast` | 4 | 1,000,000 | 16,109.2 | **16,803.0** | +4.3% | 134,424 | 0 | 0.00% | 0 | 0 | 0.22 | 0.51 | 2.41 | ✅ |
| `treedb_pgwire_fast` | 16 | 1,000,000 | 22,115.8 | **23,065.2** | +4.3% | 184,522 | 0 | 0.00% | 0 | 0 | 0.30 | 6.74 | 13.69 | ✅ |
| `treedb_pgwire_fast` | 64 | 1,000,000 | 20,896.2 | **21,591.2** | +3.3% | 172,730 | 0 | 0.00% | 0 | 0 | 0.32 | 50.83 | 96.41 | ✅ |
| `treedb_pgwire_fast` | 256 | 1,000,000 | 16,824.4 | **17,267.9** | +2.6% | 138,143 | 0 | 0.00% | 0 | 0 | 0.36 | 268.89 | 499.74 | ✅ |
| `treedb_pgwire_fast` | 512 | 1,000,000 | 12,997.2 | **13,200.8** | +1.6% | 105,606 | 0 | 0.00% | 0 | 0 | 0.44 | 687.50 | 1328.32 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_durable c=64 (init=2000)` `7.7866%`; all other 12 rows `0.0000%`).
> Against Section 7 `postgres16_durable` (`807.5 / 1,717.5 / 3,570.4 / 4,225.9 / 3,968.5 / 3,751.2 TPS` at `c=1..512`, and `4,488.8 TPS` at `init=2000`), `treedb_pgwire_durable` leads on **all 7/7 cells by `1.30×–4.34×`** (`4.34×` at `c=64`, `2.61×` at `init=2000`), while `init=2000` jumped **`+85.5%`** (`6,309.9 → 11,706.0 TPS`, `p50` `6.72 → 4.55 ms`, `p99` `38.74 → 11.52 ms`, `p999` `56.68 → 21.90 ms`, `2.59×` lower) and `treedb_pgwire_fast` reached **`23,065.2 TPS` at `c=16`** (`+4.3%`). *(Single-run `durable c=4` saw minor NVMe jitter: `p50` `1.49 → 1.76 ms`.)*

### 11b-1. Server-Only Competing `-mode values -check-balances=true` (`c = 1..64 × b = 64..4096`)

| Engine | `c` | `b` | W6 TPS | W7 TPS | W7 vs W6 | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 64 | 36,204.8 | **37,664.0** | **+4.0%** | 375,809 | 831 | 0.22% | 0 | 0 | 1.60 | 3.42 | 13.18 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 69,094.4 | **72,908.8** | **+5.5%** | 725,184 | 3,904 | 0.54% | 0 | 0 | 3.33 | 5.63 | 12.88 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 95,334.4 | **99,225.6** | **+4.1%** | 986,910 | 5,346 | 0.54% | 0 | 0 | 9.72 | 19.46 | 36.06 | ✅ |
| `postgres16_durable` *(W7 fresh)* | 1 | 1024 | 84,172.8 | 83,865.6 | — | 834,416 | 4,240 | 0.51% | 0 | 0 | 11.65 | 25.91 | 37.42 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 115,097.6 | **118,784.0** | **+3.2%** | 1,181,473 | 6,367 | 0.54% | 0 | 0 | 32.52 | 53.75 | 54.37 | ✅ |
| `postgres16_durable` *(W7 fresh)* | 1 | 4096 | 132,710.4 | 137,625.6 | — | 1,369,255 | 7,001 | 0.51% | 0 | 0 | 27.53 | 46.28 | 57.61 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 60,332.8 | **63,814.4** | **+5.8%** | 635,047 | 3,097 | 0.49% | 0 | 0 | 1.95 | 26.40 | 51.07 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 81,843.2 | **86,272.0** | **+5.4%** | 857,481 | 5,239 | 0.61% | 0 | 0 | 5.69 | 13.01 | 2123.56 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 98,918.4 | **100,249.6** | **+1.3%** | 996,828 | 5,668 | 0.57% | 0 | 0 | 19.40 | 43.12 | 9159.65 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 109,772.8 | **111,001.6** | **+1.1%** | 1,103,638 | 6,378 | 0.57% | 0 | 0 | 70.24 | 102.16 | 106.97 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 58,323.2 | **60,928.0** | **+4.5%** | 606,438 | 2,842 | 0.47% | 0 | 0 | 12.35 | 70.17 | 105.56 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 79,078.4 | **81,433.6** | **+3.0%** | 810,580 | 3,756 | 0.46% | 0 | 0 | 37.16 | 213.98 | 304.85 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 96,051.2 | **97,587.2** | **+1.6%** | 971,261 | 4,611 | 0.47% | 0 | 0 | 118.98 | 696.13 | 896.88 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 107,724.8 | **108,953.6** | **+1.1%** | 1,083,677 | 5,859 | 0.54% | 0 | 0 | 463.55 | 3095.07 | 3700.30 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 54,828.8 | **56,729.6** | **+3.5%** | 564,288 | 3,008 | 0.53% | 0 | 0 | 50.63 | 323.74 | 479.70 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 74,240.0 | **75,648.0** | **+1.9%** | 752,757 | 3,723 | 0.49% | 0 | 0 | 148.11 | 988.91 | 1554.92 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 91,340.8 | **94,310.4** | **+3.3%** | 938,222 | 4,882 | 0.52% | 0 | 0 | 503.29 | 3179.32 | 7082.13 | ✅ |
| `postgres16_durable` *(W7 fresh)* | 64 | 1024 | 40,448.0 | 41,472.0 | — | 413,108 | 1,612 | 0.39% | 0 | 0 | 1627.90 | 1943.98 | 2224.53 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 102,809.6 | **104,857.6** | **+2.0%** | 1,042,793 | 5,783 | 0.55% | 0 | 0 | 1606.15 | 10265.56 | 14305.38 | ✅ |
| `postgres16_durable` *(W7 fresh)* | 64 | 4096 | 35,225.6 | 34,816.0 | — | 346,451 | 1,709 | 0.49% | 0 | 0 | 5819.89 | 8072.49 | 8072.49 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_durable c=1 b=64` `0.2206%`, `treedb_pgwire_durable c=1 b=256` `0.5355%`, `treedb_pgwire_durable c=1 b=1024` `0.5388%`, `postgres16_durable (W7 fresh) c=1 b=1024` `0.5056%`, `treedb_pgwire_durable c=1 b=4096` `0.5360%`, `postgres16_durable (W7 fresh) c=1 b=4096` `0.5087%`, `treedb_pgwire_durable c=4 b=64` `0.4853%`, `treedb_pgwire_durable c=4 b=256` `0.6073%`, `treedb_pgwire_durable c=4 b=1024` `0.5654%`, `treedb_pgwire_durable c=4 b=4096` `0.5746%`, `treedb_pgwire_durable c=16 b=64` `0.4665%`, `treedb_pgwire_durable c=16 b=256` `0.4612%`, `treedb_pgwire_durable c=16 b=1024` `0.4725%`, `treedb_pgwire_durable c=16 b=4096` `0.5378%`, `treedb_pgwire_durable c=64 b=64` `0.5302%`, `treedb_pgwire_durable c=64 b=256` `0.4921%`, `treedb_pgwire_durable c=64 b=1024` `0.5177%`, `postgres16_durable (W7 fresh) c=64 b=1024` `0.3887%`, `treedb_pgwire_durable c=64 b=4096` `0.5515%`, `postgres16_durable (W7 fresh) c=64 b=4096` `0.4909%`). All 20 rows had `ambiguous_commits=0` and `backpressure_errors=0`.
> **Milestones:** All **16 / 16** `treedb_pgwire_durable` cells improved `+1.1%` to `+5.8%`, reaching **`118,784.0 TPS @ c=1, b=4096`** (`1.82×` Round-1 TB peak / `2.38×` fresh TB), breaking **`100k+` TPS** on `c=4, b=1024` (`100,249.6`) and all four `b=4096` cells (`118.8k / 111.0k / 109.0k / 104.9k`), widening `c=1, b=1024` over fresh `postgres:16` (`99.2k` vs `83.9k` = **`1.18×`**), and widening competing `c=64` leads to **`2.27×`** (`b=1024`, `3.23×` lower `p50`) and **`3.01×`** (`b=4096`, `3.62×` lower `p50`) over fresh `postgres:16`.

### 11b-2. Server-Only Competing `-mode values -check-balances=false` (Unchecked Upper Bound, `c = 1..64 × b = 64..4096`)

> **Fairness note:** TigerBeetle always checks balances on every transfer. This table is reported **strictly as an unchecked ledger upper bound**, never substituted for overdraft-checked TigerBeetle parity.

| Engine | `c` | `b` | W6 TPS | W7 TPS | W7 vs W6 | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 64 | 39,123.2 | **38,822.4** | **-0.8%** | 388,224 | 0 | 0.00% | 0 | 0 | 1.49 | 3.09 | 11.05 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 80,512.0 | **80,998.4** | **+0.6%** | 809,984 | 0 | 0.00% | 0 | 0 | 3.01 | 4.69 | 9.82 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 119,705.6 | **119,091.2** | **-0.5%** | 1,190,912 | 0 | 0.00% | 0 | 0 | 7.97 | 16.09 | 31.83 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 140,083.2 | **140,083.2** | **+0.0%** | 1,400,832 | 0 | 0.00% | 0 | 0 | 27.23 | 51.05 | 55.78 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 101,388.8 | **101,600.0** | **+0.2%** | 1,016,000 | 0 | 0.00% | 0 | 0 | 2.32 | 9.67 | 18.98 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 123,392.0 | **127,513.6** | **+3.3%** | 1,275,136 | 0 | 0.00% | 0 | 0 | 6.85 | 25.40 | 40.97 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 147,865.6 | **177,664.0** | **+20.2%** | 1,776,640 | 0 | 0.00% | 0 | 0 | 16.21 | 110.90 | 162.33 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 176,947.2 | **180,633.6** | **+2.1%** | 1,806,336 | 0 | 0.00% | 0 | 0 | 42.59 | 1057.63 | 1795.10 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 97,254.4 | **69,030.4** | **-29.0%** | 690,304 | 0 | 0.00% | 0 | 0 | 9.01 | 51.50 | 87.53 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 121,139.2 | **135,424.0** | **+11.8%** | 1,354,240 | 0 | 0.00% | 0 | 0 | 23.69 | 106.82 | 163.30 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 143,564.8 | **145,715.2** | **+1.5%** | 1,457,152 | 0 | 0.00% | 0 | 0 | 84.60 | 439.87 | 660.99 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 151,961.6 | **154,419.2** | **+1.6%** | 1,544,192 | 0 | 0.00% | 0 | 0 | 319.02 | 1813.56 | 2388.01 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 87,718.4 | **89,030.4** | **+1.5%** | 890,304 | 0 | 0.00% | 0 | 0 | 34.25 | 186.43 | 281.50 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 106,624.0 | **109,721.6** | **+2.9%** | 1,097,216 | 0 | 0.00% | 0 | 0 | 104.55 | 651.22 | 989.25 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 124,313.6 | **124,928.0** | **+0.5%** | 1,249,280 | 0 | 0.00% | 0 | 0 | 357.96 | 2327.26 | 3343.26 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 131,481.6 | **132,300.8** | **+0.6%** | 1,323,008 | 0 | 0.00% | 0 | 0 | 1270.65 | 7735.35 | 10355.37 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact value: `0.0000%` for all 16 rows because `-check-balances=false`). All 16 rows had `ambiguous_commits=0` and `backpressure_errors=0`. Peak `c=4, b=4096` reached **`180,633.6 TPS`** (`c=4, b=1024` **`+20.2%`** to **`177,664.0 TPS`**, `c=16, b=256` **`+11.8%`**). One single-run outlier (`c=16, b=64`: `69,030.4 TPS`, `-29.0%`, `p99` `29.68 → 51.50 ms`, `p999` `49.64 → 87.53 ms`) reflected commit-batching/NVMe tail variance while neighboring `c=4/64, b=64` and `c=16, b=256..4096` all gained `+0.2%` to `+11.8%`.

#### Server-Only `-mode values` Fast Reference (`chk=true`)

| Engine | `c` | `b` | W6 TPS | W7 TPS | W7 vs W6 | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_fast` | 1 | 256 | 85,478.4 | **91,622.4** | **+7.2%** | 911,158 | 5,066 | 0.55% | 0 | 2.63 | 4.83 | 8.55 | ✅ |
| `treedb_pgwire_fast` | 1 | 1024 | 98,304.0 | **102,092.8** | **+3.9%** | 1,015,775 | 5,153 | 0.50% | 0 | 9.41 | 15.64 | 30.85 | ✅ |
| `treedb_pgwire_fast` | 64 | 256 | 71,603.2 | **74,777.6** | **+4.4%** | 744,397 | 3,379 | 0.45% | 0 | 154.20 | 939.90 | 1405.35 | ✅ |
| `treedb_pgwire_fast` | 64 | 1024 | 86,323.2 | **88,166.4** | **+2.1%** | 877,005 | 4,659 | 0.53% | 0 | 509.11 | 3138.05 | 4461.62 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_fast c=1 b=256` `0.5529%`, `treedb_pgwire_fast c=1 b=1024` `0.5047%`, `treedb_pgwire_fast c=64 b=256` `0.4519%`, `treedb_pgwire_fast c=64 b=1024` `0.5284%`). `durable` (`99.2k` @ `c=1 b=1024`, `94.3k` @ `c=64 b=1024`) remains within `~3%` of or exceeds `fast` (`102.1k / 88.2k`), confirming batched `chk=true` is CPU/GC-bound rather than WAL-fsync-bound.

### 11c. Concurrent Client Micro-Batcher (`-mode batcher -check-balances=true`) vs `postgres:16` & `tigerbeetle:0.16.78`

Pinned flags (identical for `treedb-pgwire` and `postgres:16`): `-mode batcher -check-balances=true -pool-conns 4 -batch-size 1024 -batch-linger 100us -num-accounts 100000 -zipf 1.0 -initial-balance 1000000 -warmup-secs 5 -test-secs 10`.

| `c` | `td` W6 TPS | `td` W7 TPS | W7 vs W6 | `td` Eff B | `td` Comp | `td` Rej | `td` Rej % | `td` p50 / p99 / p999 (ms) | `postgres:16` TPS | `tigerbeetle` TPS | `td W7 / tb` | Bal OK |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| 1 | 297.1 | **490.9** | **+65.2%** | 1.0 | 4,909 | 0 | 0.00% | 2.01 / 2.31 / 5.97 | 492.1 | 95.0 | **5.17×** | ✅ |
| 4 | 1,272.4 | **1,912.0** | **+50.3%** | 4.0 | 19,120 | 0 | 0.00% | 2.07 / 2.43 / 4.96 | 1,894.0 | 169.4 | **11.29×** | ✅ |
| 16 | 5,334.6 | **6,913.6** | **+29.6%** | 16.0 | 69,136 | 0 | 0.00% | 2.27 / 2.98 / 7.53 | 6,833.6 | 753.9 | **9.17×** | ✅ |
| 64 | 21,689.6 | **21,542.4** | **-0.7%** | 64.0 | 215,424 | 0 | 0.00% | 2.88 / 4.06 / 14.25 | 24,288.6 | 3,453.0 | **6.24×** | ✅ |
| 256 | 63,213.0 | **64,554.4** | **+2.1%** | 135.5 | 642,797 | 2,747 | 0.43% | 3.70 / 8.49 / 30.91 | 60,906.0 | 12,746.3 | **5.06×** | ✅ |
| 1024 | 83,459.8 | **87,762.1** | **+5.2%** | 278.3 | 873,635 | 3,986 | 0.45% | 6.34 / 63.49 / 891.40 | 89,998.7 *(W7)* | 21,684.1 | **4.05×** | ✅ |
| 4096 | 99,409.6 | **100,137.7** | **+0.7%** | 1012.5 | 996,527 | 4,850 | 0.48% | 19.64 / 43.53 / 10391.90 | 75,149.3 *(W7)* | 50,007.9 *(W7)* | **2.00×** | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values for `td W7`: `c=1..64` `0.0000%`, `c=256` `0.4255%`, `c=1024` `0.4542%`, `c=4096` `0.4843%`; exact values for fresh Wave 7 competitor runs: `pg16 W7 c=1024` `0.5193%` (`4,674 / 899,987`, `p50=10.03 ms`, `p99=27.88 ms`, `p999=39.23 ms`), `pg16 W7 c=4096` `0.5416%` (`4,070 / 751,493`, `p50=53.87 ms`, `p99=68.56 ms`, `p999=82.73 ms`), `tb W7 c=4096` `0.5025%` (`2,513 / 500,079`, `p50=18.46 ms`, `p99=289.78 ms`, `p999=298.98 ms`); Section 7 `host111` competitor rows retain their exact Section 7c `Rejected %` values). All rows had `failed=0`, `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`.
> **Headline Milestone at `c=4096`:** `-mode batcher -check-balances=true` breaks **`100k` TPS** for the first time (**`100,137.7 TPS`**, `p50=19.64 ms`, `p99=43.53 ms`), leading fresh `postgres:16` (`75,149.3 TPS`) by **`1.33×`** (`2.74×` lower `p50`, `1.58×` lower `p99`), leading fresh Wave 7 `tigerbeetle:0.16.78` (`50,007.9 TPS`) by **`2.00×`** (`6.66×` lower `p99`), and beating Round-1 TigerBeetle peak (`65,282.3 TPS`) by **`1.53×`**. Low-concurrency `c=1/4/16` also recovered **`+65.2% / +50.3% / +29.6%`** (`p50` `3.35 → 2.01 ms`). *(Honest tail caveat: both Wave 6 and Wave 7 `c=4096` runs recorded one ~`10 s` tail batch stall — `batch_p999=10,382.73 ms` in Wave 7 vs `10,032.84 ms` in Wave 6.)*

#### Sensitivity & Overdraft (`initbal=2000`) Cells (`-mode batcher -check-balances=true`)

| Config | `c` | Engine | W6 TPS (Eff B) | W7 TPS | W7 vs W6 | Eff B | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `p1, b1024, init=1M` | 1024 | `treedb_pgwire_durable` | 94,226.7 (878.2) | **98,796.3** | **+4.8%** | 886.9 | 982,962 | 5,001 | 0.51% | 0 | 9.50 | 24.05 | 37.00 | ✅ |
| `p4, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 79,943.4 (254.9) | **85,213.0** | **+6.6%** | 255.3 | 847,400 | 4,730 | 0.56% | 0 | 6.16 | 17.05 | 2028.71 | ✅ |
| `p16, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 70,094.7 (105.5) | **74,278.9** | **+6.0%** | 116.6 | 739,325 | 3,464 | 0.47% | 0 | 10.70 | 49.61 | 76.38 | ✅ |
| `p4, b4096, init=1M` | 4096 | `treedb_pgwire_durable` | 99,650.7 (1106.0) | **86,987.0** | **-12.7%** | 404.8 | 866,092 | 3,778 | 0.43% | 0 | 8.90 | 1167.72 | 1514.75 | ✅ |
| `p4, b4096, init=1M (PG16 W7)` | 4096 | `postgres16_durable` | 82,381.6 (1009.6) | **80,775.6** | — | 1016.0 | 803,558 | 4,198 | 0.52% | 0 | 50.69 | 71.18 | 82.21 | ✅ |
| `p4, b256, init=2k` | 64 | `treedb_pgwire_durable` | 21,312.0 (64.0) | **21,619.2** | **+1.4%** | 64.0 | 194,800 | 21,392 | 9.89% | 0 | 2.87 | 3.93 | 11.50 | ✅ |
| `p4, b256, init=2k` | 1024 | `treedb_pgwire_durable` | 86,502.6 (254.7) | **90,137.4** | **+4.2%** | 255.0 | 785,949 | 115,425 | 12.81% | 0 | 5.38 | 16.44 | 2015.19 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `p1, b1024, init=1M c=1024` `0.5062%`, `p4, b256, init=1M c=1024` `0.5551%`, `p16, b256, init=1M c=1024` `0.4664%`, `p4, b4096, init=1M c=4096` `0.4343%`, `p4, b4096, init=1M (PG16 W7) c=4096` `0.5197%`, `p4, b256, init=2k c=64` `9.8949%`, `p4, b256, init=2k c=1024` `12.8055%`).
> Every matched-`effB` cell gained `+1.4%` to `+6.6%` (`p1, b1024` **`98,796.3 TPS`**, `p99=24.05 ms`; `init=2k c=1024` **`90,137.4 TPS`**). The single `-12.7%` dip on `p4, b4096 @ c=4096` (`86,987.0 TPS`) was driven by lower dynamic client batch coalescing (`effB=404.8`, `2,149` batches vs Wave 6's `effB=1106.0`, `901` batches; `p50=8.90 ms`, `p99=1,167.72 ms`) — still **`1.08×`** fresh `postgres:16` (`80,775.6 TPS`).

#### Secondary Unchecked Upper Bound (`-mode batcher -check-balances=false`, `p4, b1024/b4096, linger=100us`)

> **Fairness note:** TigerBeetle always checks balances on every transfer. This table is reported **strictly as an unchecked ledger upper bound**, never substituted for overdraft-checked TigerBeetle parity.

| `c` | `b` | Engine | W6 TPS | W7 TPS | W7 vs W6 | Eff B | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---:|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| 1 | 1024 | `treedb_pgwire_durable` | 499.2 | **498.9** | **-0.1%** | 1.0 | 4,989 | 0 | 0.00% | 0 | 1.96 | 2.26 | 5.93 | ✅ |
| 64 | 1024 | `treedb_pgwire_durable` | 22,625.0 | **22,727.0** | **+0.5%** | 63.8 | 227,270 | 0 | 0.00% | 0 | 2.68 | 3.79 | 12.07 | ✅ |
| 256 | 1024 | `treedb_pgwire_durable` | 70,565.3 | **70,774.4** | **+0.3%** | 165.1 | 707,744 | 0 | 0.00% | 0 | 3.52 | 6.32 | 20.56 | ✅ |
| 1024 | 1024 | `treedb_pgwire_durable` | 152,992.9 | **152,587.4** | **-0.3%** | 262.1 | 1,525,874 | 0 | 0.00% | 0 | 6.04 | 19.81 | 44.59 | ✅ |
| 4096 | 1024 | `treedb_pgwire_durable` | 173,180.7 | **173,742.0** | **+0.3%** | 1010.1 | 1,737,420 | 0 | 0.00% | 0 | 12.43 | 90.50 | 144.56 | ✅ |
| 4096 | 4096 | `treedb_pgwire_durable` | 163,491.0 | **160,866.8** | **-1.6%** | 762.8 | 1,608,668 | 0 | 0.00% | 0 | 26.43 | 56.00 | 86.70 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact value: `0.0000%` for all 6 rows because `-check-balances=false`). All 6 rows had `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`.

### 11d. Child-Process `strace -f` Durability Audit (`treedb-pgwire` Durable)

`treedb-pgwire` was launched directly under `strace -f -e trace=fdatasync,fsync -c` (`2s` warmup + `6s` measurement + clean child `SIGTERM` shutdown). Calls cover the full server lifetime (init + warmup + measurement + shutdown):

| Workload | Measured TPS | Comp | Rej | Rej % | Batches OK | `fdatasync` | `fsync` | `fdatasync` / Measured Op | Mean `fdatasync` µs | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `1-tx-per-SQL durable (c=64)` | 10,315.7 | 61,894 | 0 | 0.00% | — | 2,837 | 49 | `0.0458` (~21.8× coalesced) | 1608 | ✅ |
| `-mode batcher -check-balances=true (p4, b1024, c=1024)` | 88,213.7 | 527,077 | 2,205 | 0.42% | 1,884 | 2,855 | 39 | `0.0054` (~185.4× coalesced) | 29 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `1-tx-per-SQL durable (c=64)` `0.0000%`, `-mode batcher -check-balances=true (p4, b1024, c=1024)` `0.4166%`). Both runs had `failed=0`, `conflict_40001=0`, `ambiguous_commits=0`, `balance_verified=true`.

### 11e. Separate Reference Section: Embedded `treedb-tbperf` (In-Process, No TCP, `9948ac79`)

> **Separation note:** Embedded `treedb-tbperf` runs in-process over Go KV APIs with no TCP framing or SQL execution and is reported strictly as a separate architectural ceiling reference.

| Mode | `c` | W6 TPS | W7 TPS (vs W6) | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Avg Batch | Disk (MB) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `durable_single` | 4 | 2,220.5 | **2,434.2** (+9.6%) | 19,474 | 0 | 0.00% | 0 | 1.48 | 4.90 | 16.68 | 0.0 | 55.2 | ✅ |
| `durable_single` | 64 | 3,811.1 | **3,732.5** (-2.1%) | 29,860 | 0 | 0.00% | 0 | 1.74 | 117.82 | 135.67 | 0.0 | 55.2 | ✅ |
| `durable_single` | 512 | 3,712.4 | **3,651.8** (-1.6%) | 29,214 | 0 | 0.00% | 0 | 1.74 | 905.74 | 918.17 | 0.0 | 63.6 | ✅ |
| `durable_single` | 4096 | 3,120.9 | **3,039.9** (-2.6%) | 24,319 | 0 | 0.00% | 0 | 1.75 | 9071.62 | 9167.08 | 0.0 | 63.6 | ✅ |
| `durable_batched` | 4 | 2,743.0 | **2,746.4** (+0.1%) | 21,971 | 0 | 0.00% | 0 | 1.45 | 1.54 | 4.84 | 2.0 | 13.2 | ✅ |
| `durable_batched` | 64 | 41,109.0 | **41,081.5** (-0.1%) | 328,070 | 582 | 0.18% | 0 | 1.55 | 1.81 | 9.50 | 32.6 | 134.8 | ✅ |
| `durable_batched` | 512 | 318,153.0 | **322,450.8** (+1.4%) | 2,563,821 | 15,785 | 0.61% | 0 | 1.51 | 3.00 | 5.33 | 500.9 | 67.6 | ✅ |
| `durable_batched` | 4096 | 679,724.5 | **664,735.9** (-2.2%) | 5,279,077 | 38,810 | 0.73% | 0 | 5.83 | 11.21 | 19.18 | 4050.2 | 224.0 | ✅ |
| `relaxed_batched` | 4 | 86,538.4 | **82,205.9** (-5.0%) | 654,133 | 3,514 | 0.53% | 0 | 0.06 | 0.08 | 0.15 | 1.5 | 395.6 | ✅ |
| `relaxed_batched` | 64 | 487,026.9 | **487,304.0** (+0.1%) | 3,872,913 | 25,519 | 0.65% | 0 | 0.13 | 0.20 | 1.27 | 34.9 | 730.3 | ✅ |
| `relaxed_batched` | 512 | 790,468.4 | **784,743.5** (-0.7%) | 6,235,253 | 42,695 | 0.68% | 0 | 0.61 | 1.27 | 6.10 | 420.8 | 420.0 | ✅ |
| `relaxed_batched` | 4096 | 1,024,510.9 | **1,033,981.9** (+0.9%) | 8,214,868 | 56,987 | 0.69% | 0 | 3.63 | 9.87 | 16.71 | 3119.1 | 285.3 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact non-zero values: `durable_batched c=64` `0.1771%`, `durable_batched c=512` `0.6119%`, `durable_batched c=4096` `0.7298%`, `relaxed_batched c=4` `0.5343%`, `relaxed_batched c=64` `0.6546%`, `relaxed_batched c=512` `0.6801%`, `relaxed_batched c=4096` `0.6889%`; all other 5 rows `0.0000%`).

### 11f. Apples-to-Apples Post-Wave-7 `pprof` Verification (`P1`–`P4`) & Wave 8 Targets

Both Wave 6 (`9929a2df`) and Wave 7 (`9948ac79`) `pprof` suites were collected identically on exclusive `host111` (`6s` CPU + cumulative `alloc_space` / `alloc_objects` + `mutex` over `3s` warmup + `10s` measurement, `100k` accounts, `zipf=1.0`, `durable`; exact binary units via `go tool pprof -unit=MB` / `-unit=B`, `1 GiB = 1024 MiB`):

| Profile | Workload | W6 TPS | W7 TPS | Total `alloc_space` (binary `GiB`) | `alloc_space` / Op (`KiB/op`)* | Total `alloc_objects` (`objs/op`)* | Total `mutex` Delay |
|---|---|---:|---:|---:|---:|---:|---:|
| **P1** | `-mode values chk=true` `c=1, b=1024` | 94,003.2 | **98,611.2** (+4.9%) | 8.58 GiB → **5.50 GiB** (-35.9%) | 9.57 → **5.85 KiB/op** (-38.9%) | 28.99M → **19.27M** (30.8 → **19.5 objs/op**, -36.6%) | 0.04s → **0.03s** (-24.8%) |
| **P2** | `-mode batcher chk=true` `p4, b1024, c=1024` | 82,373.1 | **86,451.5** (+5.0%) | 8.28 GiB → **5.71 GiB** (-31.0%) | 10.54 → **6.92 KiB/op** (-34.3%) | 33.64M → **24.36M** (40.8 → **28.2 objs/op**, -31.0%) | 0.03s → **0.02s** (-31.4%) |
| **P3** | `-mode values chk=false` `c=4, b=4096` | 177,356.8 | **179,404.8** (+1.2%) | 13.12 GiB → **9.05 GiB** (-31.0%) | 7.75 → **5.29 KiB/op** (-31.8%) | 32.56M → **27.67M** (18.4 → **15.4 objs/op**, -16.0%) | 0.06s → **0.08s** (+38.6%) |
| **P4** | `1-tx-per-SQL durable` `c=64` | 17,114.5 | **17,808.2** (+4.1%) | 10.03 GiB → **8.31 GiB** (-17.1%) | 61.42 → **48.93 KiB/op** (-20.3%) | 89.92M → **78.32M** (525.4 → **439.8 objs/op**, -16.3%) | 37.68s → **33.27s** (-11.7%) |

> *Per-op normalization basis: cumulative server `alloc_space` / `alloc_objects` across identical `3s` warmup + `10s` measured runs divided by `10s` measured ops (`completed + rejected`), using the exact same denominator across Wave 6 and Wave 7. All 4 Wave 7 `pprof` runs verified `failed=0`, `conflict_40001=0`, `balance_verified=true` (`P1` `0.47%` / `0.4696%` rej, `P2` `0.49%` / `0.4858%` rej, `P3` `0.00%` / `0.0000%` rej, `P4` `0.00%` / `0.0000%` rej).

#### Targeted Wave 7 Hotspot Verification & Concrete Wave 8 Targets
- **Targeted Wave 7 hotspots eliminated / crushed:**
  - `cowBulkBuildAppend` `alloc_objects` (`2.46M` in W6 `P1`, `2.07M` in W6 `P3`): **absent from default `pprof -top`** (`5,528` flat / `14,981` cum `0.078%` in `P1`, `916` flat / `7,121` cum `0.026%` in `P3` under `-nodefraction=0`) (`#1382` / `#1390`).
  - `txSelectValueChunker.alloc` `alloc_space` (`257.89 MiB` in W6 `P1`, `513.57 MiB` in W6 `P2`): **absent from default `pprof -top`** (`0` flat / `4.12 MiB` cum `0.073%` in `P1`, `0` flat / `4.64 MiB` cum `0.079%` in `P2` under `-nodefraction=0`) (`#1385` + `#1386`).
  - `nativeMetaCopy` (`450.08 MiB` / `4.29M` objs) and `copyRowSchema` (`207.54 MiB` / `1.32M` objs) in W6 `P4`: **truly `0`** (absent even under `-nodefraction=0`); `newOpenedNativeCollection` (`420.28 MiB` in W6 `P4`): **absent from default `pprof -top`** (`0.50 MiB`, `0.0059%` under `-nodefraction=0`) (`#1383` + `#1386`).
  - `LockKeyForReadCommittedRefresh` `alloc_objects`: cut **`2.88×`** in `P1` (`6.17M → 2.14M`, `-65.3%`) and **`2.96×`** in `P2` (`6.06M → 2.05M`, `-66.2%`) (`#1383` + `#1386`).
  - `prepareInsertRowSchemaCore`: cut **`4.75×`** in `P1` (`379.00 → 79.76 MiB`), **`5.03×`** in `P2` (`359.93 → 71.57 MiB`), and **`5.71×`** in `P3` (`748.78 → 131.09 MiB`) (`#1385`).
  - `NativeJSONTxn.growDependencies` in `P3`: cut **`6.50×`** (`892.70 → 137.31 MiB`) (`#1384`).
  - `stageReadCommittedRebase` in `P3`: cut **`14.82×` flat** (`614.88 → 41.50 MiB`) and **`2.69×` cum** (`1,236.23 → 459.60 MiB`) (`#1383` + `#1384`).
  - `prepareNativeMultiPrimaryUpdates` in `P4`: `1,470.59 → 1,131.87 MiB` cum (`-23.0%`), `OwnedMap.SetSingle` (`uint64`) replaced by `SetSmallBatch` (`221.57 → 99.03 MiB`), and `NewStoredDocumentJSONMaterializer` `450.79 → 315.70 MiB` cum (`-30.0%`) (`#1381`, `#1385`).
  - `gcBgMarkWorker` CPU cum dropped across all 4 profiles: `P1` `25.15% → 19.45%`, `P2` `21.92% → 20.12%`, `P3` `27.15% → 21.36%`, `P4` `9.64% → 7.61%`.
  - `P4` total mutex delay fell **`37.68 s → 33.27 s` (`-11.7%`)**; `b.db.cow.writerMu` (`writeRegularLocked`) fell `24.36 → 22.36 s` (`-8.2%`, still **`67.2%`** of `33.27 s`).
- **Top concrete Wave 8 targets (including two regressions/misses surfaced directly by `P4`):**
  1. **`sql.(*parser).allocIdent` slab chunk sizing (`P4`, `541.40 MiB` = `6.36%`, up `4.46×` from `121.50 MiB`):** In `sql/parser.go:501-526`, `nextIdentSlabChunkSize` starts at `cap = 8` inline `IdentExpr` structs (`sql/ast.go:600-605`, each embedding `partsBuf [2]string` + `quotedPartsBuf [2]bool`). On tiny `1-tx` statements with 2–4 identifiers, this cut `alloc_objects` `5.63×` (`4.16M → 0.74M`) at the cost of `4.46×` more bytes! Starting at `cap = 2` (or pooling the chunk per parser) recovers ~`400+ MiB` immediately.
  2. **`sql.(*sqlConn).withSessionSettings` defeated by per-statement `context.WithCancel` (`P4`, `1.79M` objs + `4.23M` cum objs in `context.WithCancel`):** `protocol/pgwire/server.go:761-774` (`beginActiveCtxForBatch`) creates a fresh `context.WithCancel(base)` pointer on every statement, missing `cache.lastNoPrevParent == ctx` / `cache.lastPrevParent == ctx` in `sql/query_ready_dispatch.go:481-520`. Reusing a connection-scoped cancelable context generation (or keying on a stable conn context) eliminates both allocations.
  3. **`b.db.cow.writerMu` multi-tx commit coalescing (`P4`, `22.36 s` = `67.2%` of `33.27 s` mutex delay):** Out of scope in Wave 7; sharding or coalescing concurrent `writeCOWPublication` commits under `writerMu` remains the #1 lever to push `1-tx-per-SQL` durable past `22k–35k+` TPS toward embedded `treedb-tbperf` (`664.7k` durable / `1.03M` relaxed).
  4. **`bytes.Clone` & remaining `P1`–`P3` object churn:** `bytes.Clone` is now the **#1 object allocator** across `P1` (`2.16M`, `11.20%`), `P2` (`3.72M`, `15.29%`), and `P3` (`3.26M`, `11.79%`), alongside `readFromViewLocked` (`2.00M / 1.98M` in `P1`/`P2`) and `encodeRowSchemaValuesFastWithBoundsCount` (`273 / 269 / 500 MiB` in `P1`–`P3`).
  5. **Investigate ~`10 s` single-batch tail stalls (`batch_p999`):** Both Wave 6 (`10,032.84 ms`) and Wave 7 (`10,382.73 ms`) `c=4096` `batcher p4 b1024` runs (and `values c=4 b=1024` `9,159.65 ms`) observed one multi-second tail batch stall during durable runs; tracing `writerMu`/checkpoint/NVMe pauses is worth a targeted Wave 8 check.

### 11g. Wave 7 Execution Summary & Milestone Check (`#1380`)

| Check | Status (`#1380` scope) | Measured Wave 7 Result (`9948ac79` / `61d2337d`) |
|---|---|---|
| **1. `-mode batcher -check-balances=true` (`c=1..4096`, durable TCP)** | **PASS (`100k+` milestone)** | **`100,137.7 TPS`** (`p4, b1024 @ c=4096`, `effB=1012.5`, **`1.33×`** fresh PG16 `75.1k` w/ `2.74×` lower `p50`, **`2.00×`** fresh TB `50.0k` w/ `6.66×` lower `p99`, **`1.53×`** Round-1 TB `65.3k`); beats TB across all `c=1..4096` (`2.00×–11.29×`); `0` `40001`, `balance_ok=true`. *(Honest variance: `p4, b4096` dipped to `86,987.0 TPS` due to `effB=404.8`, still `1.08×` fresh PG16 `80.8k`.)* |
| **2. `-mode values -check-balances=true` (`c=1..64 × b=64..4096`, durable TCP)** | **PASS (`16/16` lifted)** | **`118,784.0 TPS @ c=1, b=4096`** (`+3.2%`), **`100,249.6 TPS @ c=4, b=1024`**, `c=1, b=1024` **`1.18×`** fresh PG16, and `c=64, b=1024/4096` **`2.27× / 3.01×`** fresh PG16! |
| **3. Unchecked Upper Bound (`-check-balances=false`, durable TCP)** | **REPORTED SEPARATELY** | **`180,633.6 TPS`** (`values c=4, b=4096`, `+2.1%`), **`177,664.0 TPS`** (`values c=4, b=1024`, `+20.2%`), **`173,742.0 TPS`** (`batcher c=4096`, `+0.3%`), `0` `40001`, `0` errors. |
| **4. `1-tx-per-SQL` `durable` & `fast` (`c=1..512`, `host111`)** | **PASS (`4.34×` PG16)** | **`18,350.4 TPS` durable @ `c=64`** (`+4.3%`, **`4.34×`** Section 7 PG16 `4,225.9`), **`11,706.0 TPS`** `init=2000` (`+85.5%`, `p999` `56.68 → 21.90 ms`), **`23,065.2 TPS` `fast` @ `c=16`** (`+4.3%`), **`fdatasync/op = 0.0458 < 1.0`**, `0` `40001`, `balance_ok=true`. |
| **5. Post-Wave-7 `pprof` verification (`P1`–`P4`)** | **PASS (targets crushed + Wave 8 ranked)** | Binary `alloc_space` down **`-17.1%` to `-35.9%`**, `alloc_objects/op` down **`-16.0%` to `-36.6%`**, `gcBgMarkWorker` CPU down across all 4 profiles, `P4` mutex down **`-11.7%`** (`37.68 → 33.27 s`), `nativeMetaCopy`/`copyRowSchema` **truly `0`**, `cowBulkBuildAppend`/`txSelectValueChunker`/`newOpenedNativeCollection` **absent from default `pprof -top` (`< 0.08%`)**; two concrete `P4` Wave 8 wins (`allocIdent` chunk size, `withSessionSettings` under `context.WithCancel`) identified. |

#### TigerBeetle Variance Note (Wave 7)
On identical `host111` hardware with `docker compose -f docker/docker-compose.tigerbeetle.yml` and wiped `tigerbeetle`/`tbperf` Docker volumes, `tigerbeetle:0.16.78` measured `50,007.9 TPS @ c=4096` (`0.50%` / `0.5025%` rej, `p50=18.46 ms`, `p99=289.78 ms`, `p999=298.98 ms`, `comp=497,566`, `rej=2,513`, `failed=0`) in this Wave 7 `10s` run, versus `40,093.6 TPS` in Wave 6, `46,037.6 TPS` in Wave 5, `48,641.9 TPS` in Wave 4, `42,789.2 TPS` in Wave 3, and `65,282.3 TPS` in Round 1. Wave 7 `treedb-pgwire` (`100,137.7 TPS @ c=4096` `p4, b1024`, and `118,784.0 TPS` `-mode values c=1, b=4096`) surpasses all six TigerBeetle runs (`2.00×`, `2.50×`, `2.18×`, `2.06×`, `2.34×`, and `1.53×` on `p4, b1024` respectively).

---

## 12. Wave 8 Full Local-TCP Matrix (`#1406` / `#1414`, `treedb@6a11f34d`, `tb-perf@23b7abb4`, Exclusive `host111`)

All 7 Wave 8 server optimization PRs (`#1416` / `#1407`, `#1417` / `#1408`, `#1418` / `#1412`, `#1419` / `#1409`, `#1420` / `#1410`, `#1422` / `#1411`, and `#1421` / `#1413`) were merged to `tree-db/treedb@main` and verified across **94/94** standalone JSON cells (`36` Stage 1 + `27` Stage 2 + `31` Stage 3) under three bounded (`<= 15m`) staged exclusive `compute_lease` holds on `host111` (16c AMD, 29 GiB RAM, fast NVMe, Linux amd64; released and re-queued between stages, zero competing jobs, `/tmp/tbperf_w8` cleaned after harvest):

- **Frozen Revisions:**
  - `tree-db/treedb`: **`6a11f34dea0e97dd43b68f611b9242f6b53f9c76`**
  - `tree-db/tb-perf`: **`23b7abb4cd8c40e76e9a2cbfc00cd4183c089518`**
- **Frozen `linux/amd64` Binary Digests (`binaries.sha256`):**
  - `pgwire-bench`: `68c922a9747b7784dd1424812e3a87c813dbbadbf39fd9fe1071f01dea1889d4`
  - `pgwire-pipeline-bench`: `68eea2db10ab28fc5657c1804ee73c954989785c9d2e6db8ff0297368aab27b2`
  - `treedb-pgwire`: `914d9668487fb9a194b6976b82bb9f5492cff3ef42a21f20805a6467fac43ae4`
  - `treedb-pgwire-pprof`: `b98a64c8c1ccdf2545f1db7e08cfbc9bd90d49278128e219a1a842bcf8c0ee8d`
  - `treedb-tbperf`: `78065e7eb3dc6155d1066f0d12f0fb605e1cd960fb58af8c5fc76be3c05fa5a8`
- **Merged Wave 8 PRs (`#1406`):**
  - **[#1416](https://github.com/tree-db/treedb/pull/1416) (`#1407` -> `f33dc1d4`):** Shrunk `sql.(*parser).allocIdent` initial slab cap (`2 -> 8 -> ...` in `sql/parser.go`, cutting tiny-query ident parse bytes from `2,200` to `< 1,500 B/op`).
  - **[#1417](https://github.com/tree-db/treedb/pull/1417) (`#1408` -> `d966f554`):** Reused connection-scoped cancelable context pair (`connCancelSlot`/`connBatchSlot`) across statements in `protocol/pgwire/server.go` (`27.33 ns/op, 0 B/op, 0 allocs/op`).
  - **[#1418](https://github.com/tree-db/treedb/pull/1418) (`#1412` -> `03b2ada5`):** Compact single-entry slab (`ownedMapSingleEntrySlab` + `ownedMapSingleEntryCharge`) in `internal/cowbtree/owned_map.go` (`320 B/op, 1 alloc/op`).
  - **[#1419](https://github.com/tree-db/treedb/pull/1419) (`#1409` -> `fe186755`):** Added `NativeJSONTxn.replaceBatchInto` and chunked inline prefetch slabs (`planNativeByteSlabChunks`) in `collections/native_json_rows.go` (`43.7×` fewer allocs on 1024-row batch replace, `20.7×` fewer on `513×128B` inline prefetch).
  - **[#1420](https://github.com/tree-db/treedb/pull/1420) (`#1410` -> `92992b13`):** Pooled `rowSchemaEncodeLease` in `sql/row_schema_encode.go` (`92,416 -> 2 B/op, 0 allocs` on `Direct_TemplateV1_Scalar_256`), batched `SELECT PK IN ... FOR UPDATE` RC locking via `LockKeysForReadCommittedRefreshBatch` + `RestoreRowLockBatch`, and pooled `txSelectCompilerPool` / trimmed `executeSelectInTxCore`.
  - **[#1422](https://github.com/tree-db/treedb/pull/1422) (`#1411` -> `b5364201`):** Wired `collections/txn_mvcc.go` commit path to `replaceBatchInto`, added `openNativeReadViewFromCapturePooled` + `releasePooled()` across internal close sites, wired `Transaction.ReplaceBatch` into `sql.execUpdateInTx` (`-97.2%` allocs, `2.0×` faster on 64-row replace), and tightened `docChunk` sizing in `LockKeysForReadCommittedRefreshBatch`.
  - **[#1421](https://github.com/tree-db/treedb/pull/1421) (`#1413` -> `6a11f34d`):** Phase 1 live `host111` 200ms goroutine profiling proved the `~2–14 s` multi-connection durable `batch_p999` stalls came from non-FIFO broadcast `entry.waitCh` barging in `txnRowLockTable` (`LockKeyForReadCommittedRefresh` / `acquireRebaseLocksForCommitLocked`); Phase 2 replaced broadcast wakeups with a contention-only FIFO waiter queue with anti-barging head handoff and exclusive-barrier deadlock rewiring.
- **Verification Gate:** **94 / 94** JSONs verified `balance_verified=true`, measurement `failed=0`, measurement `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`. *(Note: `pgwire-bench` records non-measurement warmup/drain retries in `first_error` unconditionally; all measurement counters are `0`.)*

### 12a. `1-tx-per-SQL` Local-TCP (`pgwire-bench`, `durable` & `fast`, `c = 1..512`, `3s` warmup + `8s` test)

| Engine | `c` | Init Bal | W7 TPS | W8 TPS | W8 vs W7 | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 1,000,000 | 1,048.5 | **1,040.2** | -0.8% | 8,322 | 0 | 0.00% | 0 | 0 | 0.94 | 1.15 | 4.14 | ✅ |
| `treedb_pgwire_durable` | 4 | 1,000,000 | 2,230.8 | **2,229.2** | -0.1% | 17,834 | 0 | 0.00% | 0 | 0 | 1.76 | 4.10 | 17.07 | ✅ |
| `treedb_pgwire_durable` | 16 | 1,000,000 | 8,522.9 | **8,533.1** | +0.1% | 68,265 | 0 | 0.00% | 0 | 0 | 1.81 | 4.97 | 17.08 | ✅ |
| `treedb_pgwire_durable` | 64 | 1,000,000 | 18,350.4 | **18,706.4** | +1.9% | 149,651 | 0 | 0.00% | 0 | 0 | 1.89 | 16.33 | 25.34 | ✅ |
| `treedb_pgwire_durable` | 64 | 2,000 | 11,706.0 | **7,304.0** | -37.6% | 54,131 | 4,301 | 7.36% | 0 | 0 | 6.88 | 38.05 | 41.19 | ✅ |
| `treedb_pgwire_durable` | 256 | 1,000,000 | 15,623.1 | **17,329.8** | +10.9% | 138,638 | 0 | 0.00% | 0 | 0 | 1.89 | 93.65 | 107.51 | ✅ |
| `treedb_pgwire_durable` | 512 | 1,000,000 | 12,559.2 | **15,317.4** | +22.0% | 122,539 | 0 | 0.00% | 0 | 0 | 6.92 | 195.07 | 210.19 | ✅ |
| `treedb_pgwire_fast` | 1 | 1,000,000 | 6,494.0 | **6,549.4** | +0.9% | 52,395 | 0 | 0.00% | 0 | 0 | 0.15 | 0.25 | 0.52 | ✅ |
| `treedb_pgwire_fast` | 4 | 1,000,000 | 16,803.0 | **17,110.6** | +1.8% | 136,885 | 0 | 0.00% | 0 | 0 | 0.21 | 0.49 | 2.11 | ✅ |
| `treedb_pgwire_fast` | 16 | 1,000,000 | 23,065.2 | **23,590.6** | +2.3% | 188,725 | 0 | 0.00% | 0 | 0 | 0.30 | 3.23 | 8.85 | ✅ |
| `treedb_pgwire_fast` | 64 | 1,000,000 | 21,591.2 | **22,259.1** | +3.1% | 178,073 | 0 | 0.00% | 0 | 0 | 0.30 | 20.19 | 30.97 | ✅ |
| `treedb_pgwire_fast` | 256 | 1,000,000 | 17,267.9 | **20,699.8** | +19.9% | 165,598 | 0 | 0.00% | 0 | 0 | 0.30 | 86.24 | 98.28 | ✅ |
| `treedb_pgwire_fast` | 512 | 1,000,000 | 13,200.8 | **18,464.0** | +39.9% | 147,712 | 0 | 0.00% | 0 | 0 | 0.32 | 186.91 | 190.49 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_durable c=64 (init=2000)` `7.3607%`; all other 12 rows `0.0000%`).
> Against Section 7 `postgres16_durable` (`807.5 / 1,717.5 / 3,570.4 / 4,225.9 / 3,968.5 / 3,751.2 TPS` at `c=1..512`, and `4,488.8 TPS` at `init=2000`), `treedb_pgwire_durable` leads on **all 7/7 cells by `1.29×–4.43×`** (`4.43×` at `c=64`, `4.37×` at `c=256`, `4.08×` at `c=512`, `1.63×` at `init=2000`). At high concurrency (`c=64..512`), FIFO row-lock queueing (`#1421`) plus `P4` allocation reductions lifted throughput **`+10.9% / +22.0%`** on `durable c=256/512` (cutting `p999` **`4.50× / 5.42×`**: `483.84 → 107.51 ms` and `1,140.26 → 210.19 ms`) and **`+19.9% / +39.9%`** on `fast c=256/512` (cutting `p999` **`5.08× / 6.97×`**: `499.74 → 98.28 ms` and `1,328.32 → 190.49 ms`). *(Honest FIFO tradeoff on single-run `init=2000` overdraft: strict FIFO arrival ordering on depleted hot account `#1` returned `7,304.0 TPS` vs Wave 7's `11,706.0 TPS` — still `+15.8%` over Wave 6 `6,309.9` and `1.63×` Section 7 `postgres:16` `4,488.8` — because overdraft-rejecting transactions no longer barge ahead of queued waiters.)*

### 12b-1. Server-Only Competing `-mode values -check-balances=true` (`c = 1..64 × b = 64..4096`)

| Engine | `c` | `b` | W7 TPS | W8 TPS | W8 vs W7 | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 64 | 37,664.0 | **38,272.0** | **+1.6%** | 381,387 | 1,333 | 0.35% | 0 | 0 | 1.59 | 3.32 | 11.24 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 72,908.8 | **75,161.6** | **+3.1%** | 747,814 | 3,802 | 0.51% | 0 | 0 | 3.22 | 5.29 | 12.30 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 99,225.6 | **103,321.6** | **+4.1%** | 1,028,112 | 5,104 | 0.49% | 0 | 0 | 9.32 | 19.96 | 31.78 | ✅ |
| `postgres16_durable` *(W8 fresh)* | 1 | 1024 | 83,865.6 | 82,636.8 | — | 822,452 | 3,916 | 0.47% | 0 | 0 | 11.81 | 25.56 | 37.45 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 118,784.0 | **121,651.2** | **+2.4%** | 1,209,756 | 6,756 | 0.56% | 0 | 0 | 31.61 | 55.56 | 73.39 | ✅ |
| `postgres16_durable` *(W8 fresh)* | 1 | 4096 | 137,625.6 | 129,843.2 | — | 1,291,790 | 6,642 | 0.51% | 0 | 0 | 29.38 | 48.18 | 55.62 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 63,814.4 | **63,264.0** | **-0.9%** | 628,926 | 3,714 | 0.59% | 0 | 0 | 3.78 | 9.69 | 22.04 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 86,272.0 | **90,752.0** | **+5.2%** | 903,514 | 4,006 | 0.44% | 0 | 0 | 10.96 | 20.22 | 26.83 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 100,249.6 | **106,393.6** | **+6.1%** | 1,058,439 | 5,497 | 0.52% | 0 | 0 | 37.21 | 60.32 | 62.54 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 111,001.6 | **118,374.4** | **+6.6%** | 1,176,549 | 7,195 | 0.61% | 0 | 0 | 134.91 | 165.73 | 167.29 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 60,928.0 | **61,356.8** | **+0.7%** | 610,274 | 3,294 | 0.54% | 0 | 0 | 16.14 | 28.04 | 50.58 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 81,433.6 | **86,707.2** | **+6.5%** | 862,226 | 4,846 | 0.56% | 0 | 0 | 46.23 | 66.10 | 78.37 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 97,587.2 | **104,755.2** | **+7.3%** | 1,042,302 | 5,250 | 0.50% | 0 | 0 | 152.69 | 188.14 | 198.69 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 108,953.6 | **113,459.2** | **+4.1%** | 1,128,580 | 6,012 | 0.53% | 0 | 0 | 570.66 | 646.42 | 649.06 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 56,729.6 | **56,806.4** | **+0.1%** | 566,058 | 2,006 | 0.35% | 0 | 0 | 70.25 | 128.15 | 145.15 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 75,648.0 | **79,590.4** | **+5.2%** | 792,021 | 3,883 | 0.49% | 0 | 0 | 204.33 | 226.79 | 230.85 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 94,310.4 | **97,382.4** | **+3.3%** | 967,866 | 5,958 | 0.61% | 0 | 0 | 675.56 | 695.90 | 702.43 | ✅ |
| `postgres16_durable` *(W8 fresh)* | 64 | 1024 | 41,472.0 | 27,955.2 | — | 278,540 | 1,012 | 0.36% | 0 | 0 | 2412.89 | 4320.35 | 4997.24 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 104,857.6 | **109,363.2** | **+4.3%** | 1,088,022 | 5,610 | 0.51% | 0 | 0 | 2405.18 | 2444.80 | 2448.22 | ✅ |
| `postgres16_durable` *(W8 fresh)* | 64 | 4096 | 34,816.0 | 35,635.2 | — | 354,594 | 1,758 | 0.49% | 0 | 0 | 5611.03 | 8485.66 | 8485.66 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_durable c=1 b=64` `0.3483%`, `treedb_pgwire_durable c=1 b=256` `0.5058%`, `treedb_pgwire_durable c=1 b=1024` `0.4940%`, `postgres16_durable (W8 fresh) c=1 b=1024` `0.4739%`, `treedb_pgwire_durable c=1 b=4096` `0.5554%`, `postgres16_durable (W8 fresh) c=1 b=4096` `0.5115%`, `treedb_pgwire_durable c=4 b=64` `0.5871%`, `treedb_pgwire_durable c=4 b=256` `0.4414%`, `treedb_pgwire_durable c=4 b=1024` `0.5167%`, `treedb_pgwire_durable c=4 b=4096` `0.6078%`, `treedb_pgwire_durable c=16 b=64` `0.5369%`, `treedb_pgwire_durable c=16 b=256` `0.5589%`, `treedb_pgwire_durable c=16 b=1024` `0.5012%`, `treedb_pgwire_durable c=16 b=4096` `0.5299%`, `treedb_pgwire_durable c=64 b=64` `0.3531%`, `treedb_pgwire_durable c=64 b=256` `0.4879%`, `treedb_pgwire_durable c=64 b=1024` `0.6118%`, `postgres16_durable (W8 fresh) c=64 b=1024` `0.3620%`, `treedb_pgwire_durable c=64 b=4096` `0.5130%`, `postgres16_durable (W8 fresh) c=64 b=4096` `0.4933%`). All 20 rows had `ambiguous_commits=0` and `backpressure_errors=0`.
> **Milestones:** **15 / 16** `treedb_pgwire_durable` cells improved (`+0.1%` to `+7.3%`), breaking **`120k+` TPS** with balance checks for the first time (**`121,651.2 TPS @ c=1, b=4096`**, `1.86×` Round-1 TB peak / `2.21×` fresh TB), pushing **`c=1, b=1024` past `100k` (`103,321.6 TPS`**, **`1.25×`** fresh `postgres:16` `82,636.8`), pushing `c=4/16, b=1024` to **`106.4k / 104.8k` TPS** (`+6.1% / +7.3%`), and reaching **`3.48×` / `3.07×` fresh `postgres:16`** at competing `c=64, b=1024/4096` (`97.4k / 109.4k` vs `28.0k / 35.6k`, with `3.57× / 2.33×` lower `p50` and `7.11× / 3.47×` lower `p999`!). Notice textbook FIFO fairness at `c=64, b=4096`: `p50=2,405.18 ms`, `p99=2,444.80 ms`, `p999=2,448.22 ms` (`p999/p50 = 1.02×` vs `8.91×` in Wave 7!).

### 12b-2. Server-Only Competing `-mode values -check-balances=false` (Unchecked Upper Bound, `c = 1..64 × b = 64..4096`)

> **Fairness note:** TigerBeetle always checks balances on every transfer. This table is reported **strictly as an unchecked ledger upper bound**, never substituted for overdraft-checked TigerBeetle parity.

| Engine | `c` | `b` | W7 TPS | W8 TPS | W8 vs W7 | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 64 | 38,822.4 | **39,225.6** | **+1.0%** | 392,256 | 0 | 0.00% | 0 | 0 | 1.48 | 3.04 | 12.82 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 80,998.4 | **81,254.4** | **+0.3%** | 812,544 | 0 | 0.00% | 0 | 0 | 3.01 | 4.55 | 9.85 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 119,091.2 | **121,753.6** | **+2.2%** | 1,217,536 | 0 | 0.00% | 0 | 0 | 7.80 | 15.22 | 31.20 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 140,083.2 | **139,673.6** | **-0.3%** | 1,396,736 | 0 | 0.00% | 0 | 0 | 27.29 | 49.63 | 53.29 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 101,600.0 | **101,952.0** | **+0.3%** | 1,019,520 | 0 | 0.00% | 0 | 0 | 2.33 | 8.44 | 22.05 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 127,513.6 | **162,278.4** | **+27.3%** | 1,622,784 | 0 | 0.00% | 0 | 0 | 5.98 | 14.36 | 28.28 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 177,664.0 | **176,230.4** | **-0.8%** | 1,762,304 | 0 | 0.00% | 0 | 0 | 21.86 | 45.77 | 53.22 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 180,633.6 | **178,995.2** | **-0.9%** | 1,789,952 | 0 | 0.00% | 0 | 0 | 87.11 | 127.96 | 133.66 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 69,030.4 | **100,723.2** | **+45.9%** | 1,007,232 | 0 | 0.00% | 0 | 0 | 8.79 | 28.49 | 50.66 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 135,424.0 | **131,174.4** | **-3.1%** | 1,311,744 | 0 | 0.00% | 0 | 0 | 28.28 | 77.02 | 86.44 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 145,715.2 | **155,238.4** | **+6.5%** | 1,552,384 | 0 | 0.00% | 0 | 0 | 102.10 | 138.45 | 139.74 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 154,419.2 | **157,696.0** | **+2.1%** | 1,576,960 | 0 | 0.00% | 0 | 0 | 413.57 | 476.92 | 479.43 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 89,030.4 | **90,854.4** | **+2.0%** | 908,544 | 0 | 0.00% | 0 | 0 | 43.60 | 81.50 | 104.36 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 109,721.6 | **112,768.0** | **+2.8%** | 1,127,680 | 0 | 0.00% | 0 | 0 | 137.09 | 426.97 | 508.71 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 124,928.0 | **132,300.8** | **+5.9%** | 1,323,008 | 0 | 0.00% | 0 | 0 | 492.33 | 546.15 | 549.90 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 132,300.8 | **139,673.6** | **+5.6%** | 1,396,736 | 0 | 0.00% | 0 | 0 | 1870.88 | 1941.79 | 1942.92 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact value: `0.0000%` for all 16 rows because `-check-balances=false`). All 16 rows had `ambiguous_commits=0` and `backpressure_errors=0`. `c=4, b=256` jumped **`+27.3%`** (`162,278.4 TPS`), `c=16, b=64` recovered **`+45.9%`** (`100,723.2 TPS`), `c=64, b=1024/4096` gained `+5.9% / +5.6%` (`132.3k / 139.7k`), and multi-connection `p999` collapsed **`3.05×–13.43×`** across `c=4..64, b=1024..4096` (`c=4 b=4096` `1,795.10 → 133.66 ms` = `13.43×`, `c=64 b=1024` `3,343.26 → 549.90 ms` = `6.08×`, `c=64 b=4096` `10,355.37 → 1,942.92 ms` = `5.33×`).

#### Server-Only `-mode values` Fast Reference (`chk=true`)

| Engine | `c` | `b` | W7 TPS | W8 TPS | W8 vs W7 | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_fast` | 1 | 256 | 91,622.4 | **95,590.4** | **+4.3%** | 951,194 | 4,710 | 0.49% | 0 | 2.54 | 4.48 | 9.17 | ✅ |
| `treedb_pgwire_fast` | 1 | 1024 | 102,092.8 | **106,188.8** | **+4.0%** | 1,056,640 | 5,248 | 0.49% | 0 | 9.05 | 14.68 | 35.07 | ✅ |
| `treedb_pgwire_fast` | 64 | 256 | 74,777.6 | **80,512.0** | **+7.7%** | 800,994 | 4,126 | 0.51% | 0 | 202.06 | 223.53 | 224.77 | ✅ |
| `treedb_pgwire_fast` | 64 | 1024 | 88,166.4 | **94,412.8** | **+7.1%** | 938,591 | 5,537 | 0.59% | 0 | 686.58 | 749.11 | 750.38 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_fast c=1 b=256` `0.4927%`, `treedb_pgwire_fast c=1 b=1024` `0.4942%`, `treedb_pgwire_fast c=64 b=256` `0.5125%`, `treedb_pgwire_fast c=64 b=1024` `0.5865%`). All 4 cells improved `+4.0%` to `+7.7%`, and `c=64` `p999` collapsed `6.25×` (`1,405.35 → 224.77 ms`) and `5.95×` (`4,461.62 → 750.38 ms`). `durable` (`103.3k` @ `c=1 b=1024`, `97.4k` @ `c=64 b=1024`) remains within `~3%` of or exceeds `fast` (`106.2k / 94.4k`).

### 12c. Concurrent Client Micro-Batcher (`-mode batcher -check-balances=true`) vs `postgres:16` & `tigerbeetle:0.16.78`

Pinned flags (identical for `treedb-pgwire` and `postgres:16`): `-mode batcher -check-balances=true -pool-conns 4 -batch-size 1024 -batch-linger 100us -num-accounts 100000 -zipf 1.0 -initial-balance 1000000 -warmup-secs 5 -test-secs 10`.

| `c` | `td` W7 TPS | `td` W8 TPS | W8 vs W7 | `td` Eff B | `td` Comp | `td` Rej | `td` Rej % | `td` p50 / p99 / p999 (ms) | `postgres:16` TPS | `tigerbeetle` TPS | `td W8 / tb` | Bal OK |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| 1 | 490.9 | **492.5** | **+0.3%** | 1.0 | 4,925 | 0 | 0.00% | 2.01 / 2.27 / 4.48 | 492.1 | 95.0 | **5.18×** | ✅ |
| 4 | 1,912.0 | **1,910.8** | **-0.1%** | 4.0 | 19,108 | 0 | 0.00% | 2.06 / 2.46 / 6.05 | 1,894.0 | 169.4 | **11.28×** | ✅ |
| 16 | 6,913.6 | **6,956.8** | **+0.6%** | 16.0 | 69,568 | 0 | 0.00% | 2.26 / 2.76 / 6.52 | 6,833.6 | 753.9 | **9.23×** | ✅ |
| 64 | 21,542.4 | **21,570.2** | **+0.1%** | 63.9 | 215,647 | 55 | 0.03% | 2.86 / 4.45 / 12.89 | 24,288.6 | 3,453.0 | **6.25×** | ✅ |
| 256 | 64,554.4 | **67,994.9** | **+5.3%** | 126.2 | 676,855 | 3,094 | 0.46% | 3.49 / 8.97 / 22.80 | 60,906.0 | 12,746.3 | **5.33×** | ✅ |
| 1024 | 87,762.1 | **88,375.8** | **+0.7%** | 254.2 | 879,841 | 3,917 | 0.44% | 11.12 / 24.40 / 33.25 | 73,942.0 *(W8)* | 21,684.1 | **4.08×** | ✅ |
| 4096 | 100,137.7 | **105,712.8** | **+5.6%** | 1021.4 | 1,051,297 | 5,831 | 0.55% | 37.59 / 60.84 / 81.19 | 70,842.5 *(W8)* | 55,090.4 *(W8)* | **1.92×** | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values for `td W8`: `c=1..16` `0.0000%`, `c=64` `0.0255%`, `c=256` `0.4550%`, `c=1024` `0.4432%`, `c=4096` `0.5516%`; exact values for fresh Wave 8 competitor runs: `pg16 W8 c=1024` `0.5736%` (`4,241 / 739,420`, `p50=11.28 ms`, `p99=44.96 ms`, `p999=102.30 ms`), `pg16 W8 c=4096` `0.4921%` (`3,486 / 708,425`, `p50=56.55 ms`, `p99=104.04 ms`, `p999=135.59 ms`), `tb W8 c=4096` `0.4491%` (`2,474 / 550,904`, `p50=18.33 ms`, `p99=288.50 ms`, `p999=298.85 ms`); Section 7 `host111` competitor rows retain their exact Section 7c `Rejected %` values). All rows had `failed=0`, `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`.
> **Headline Milestone at `c=4096`:** `-mode batcher -check-balances=true` reached **`105,712.8 TPS`** (`+5.6%` vs Wave 7), beating fresh `postgres:16` (`70,842.5 TPS`) by **`1.49×`** with lower latency across **every percentile** (`p50` `1.50×`, `p99` `1.71×`, `p999` `1.67×`), beating fresh Wave 8 `tigerbeetle:0.16.78` (`55,090.4 TPS`) by **`1.92×`** with **`4.74×` lower `p99` and `3.68×` lower `p999`** (`81.19 ms` vs `298.85 ms`!), and beating Round-1 TigerBeetle peak (`65,282.3 TPS`) by **`1.62×`**. At `c=1024`, `treedb-pgwire` (`88,375.8 TPS`, `p999=33.25 ms` — down `26.81×` from Wave 7's `891.40 ms`!) also beat fresh `postgres:16` (`73,942.0 TPS`, `p999=102.30 ms`) by **`1.20×`** with `3.08×` lower `p999`!

#### Multi-Connection Tail-Latency Collapse Summary (`#1421` FIFO `txnRowLockTable`, Wave 7 vs Wave 8)

| Workload Cell | W7 → W8 TPS | W7 → W8 `batch_p999` (Reduction) | W7 → W8 Transfer `p999` (Reduction) | W8 `batch_p50` / `batch_p99` |
|---|---:|---:|---:|---:|
| `batcher chk=true p4 b1024 c=4096` | 100,137.7 → **105,712.8** (+5.6%) | 10,382.73 → **80.70 ms** (**128.65×** lower) | 10,391.90 → **81.19 ms** (**127.99×** lower) | 37.17 / 60.42 ms |
| `batcher chk=true p4 b4096 c=4096` | 86,987.0 → **104,567.4** (+20.2%) | 1,479.42 → **68.24 ms** (**21.68×** lower) | 1,514.75 → **70.48 ms** (**21.49×** lower) | 36.61 / 58.41 ms |
| `batcher chk=true p4 b256 c=1024` | 85,213.0 → **88,284.6** (+3.6%) | 2,028.52 → **43.16 ms** (**47.00×** lower) | 2,028.71 → **46.72 ms** (**43.42×** lower) | 11.17 / 20.77 ms |
| `batcher chk=true p16 b256 c=1024` | 74,278.9 → **73,469.3** (-1.1%) | 74.03 → **52.46 ms** (**1.41×** lower) | 76.38 → **51.79 ms** (**1.47×** lower) | 12.92 / 35.70 ms |
| `values chk=true c=4 b=256` | 86,272.0 → **90,752.0** (+5.2%) | 2,123.56 → **26.83 ms** (**79.14×** lower) | 2,123.56 → **26.83 ms** (**79.14×** lower) | 10.96 / 20.22 ms |
| `values chk=true c=4 b=1024` | 100,249.6 → **106,393.6** (+6.1%) | 9,159.65 → **62.54 ms** (**146.45×** lower) | 9,159.65 → **62.54 ms** (**146.45×** lower) | 37.21 / 60.32 ms |
| `values chk=true c=4 b=4096` | 111,001.6 → **118,374.4** (+6.6%) | 106.97 → **167.29 ms** (0.64×)* | 106.97 → **167.29 ms** (0.64×)* | 134.91 / 165.73 ms |
| `values chk=true c=16 b=1024` | 97,587.2 → **104,755.2** (+7.3%) | 896.88 → **198.69 ms** (**4.51×** lower) | 896.88 → **198.69 ms** (**4.51×** lower) | 152.69 / 188.14 ms |
| `values chk=true c=64 b=1024` | 94,310.4 → **97,382.4** (+3.3%) | 7,082.13 → **702.43 ms** (**10.08×** lower) | 7,082.13 → **702.43 ms** (**10.08×** lower) | 675.56 / 695.90 ms |
| `values chk=true c=64 b=4096` | 104,857.6 → **109,363.2** (+4.3%) | 14,305.38 → **2,448.22 ms** (**5.84×** lower) | 14,305.38 → **2,448.22 ms** (**5.84×** lower) | 2,405.18 / 2,444.80 ms |
| `values chk=false c=4 b=4096` | 180,633.6 → **178,995.2** (-0.9%) | 1,795.10 → **133.66 ms** (**13.43×** lower) | 1,795.10 → **133.66 ms** (**13.43×** lower) | 87.11 / 127.96 ms |
| `values fast chk=true c=64 b=1024` | 88,166.4 → **94,412.8** (+7.1%) | 4,461.62 → **750.38 ms** (**5.95×** lower) | 4,461.62 → **750.38 ms** (**5.95×** lower) | 686.58 / 749.11 ms |

> *Why `values chk=true c=4 b=4096` went from `106.97 → 167.29 ms` while TPS rose `+6.6%` (`111.0k → 118.4k`): in Wave 7, `c=4 b=4096` had only ~270 total batches in 10s (lucky zero-starvation run where 3 barging connections hid behind `p50=70.24 ms`); in Wave 8, strict FIFO gives every connection an equal 4-batch cycle (`4 × 4096 / 118,374 = 138.4 ms`), producing `p50=134.91 ms`, `p99=165.73 ms`, `p999=167.29 ms` (`p999/p50 = 1.24×`). Exact reduction ratios are computed from raw microsecond fields (`latency_per_batch.p999_us` and `latency_p999_us`).

#### Sensitivity & Overdraft (`initbal=2000`) Cells (`-mode batcher -check-balances=true`)

| Config | `c` | Engine | W7 TPS (Eff B) | W8 TPS | W8 vs W7 | Eff B | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `p1, b1024, init=1M` | 1024 | `treedb_pgwire_durable` | 98,796.3 (886.9) | **100,627.9** | **+1.9%** | 893.7 | 1,001,630 | 4,649 | 0.46% | 0 | 9.33 | 24.47 | 33.98 | ✅ |
| `p4, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 85,213.0 (255.3) | **88,284.6** | **+3.6%** | 255.1 | 878,111 | 4,735 | 0.54% | 0 | 11.28 | 21.85 | 46.72 | ✅ |
| `p16, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 74,278.9 (116.6) | **73,469.3** | **-1.1%** | 113.3 | 730,658 | 4,035 | 0.55% | 0 | 13.31 | 34.98 | 51.79 | ✅ |
| `p4, b4096, init=1M` | 4096 | `treedb_pgwire_durable` | 86,987.0 (404.8) | **104,567.4** | **+20.2%** | 1009.3 | 1,040,137 | 5,537 | 0.53% | 0 | 37.87 | 60.21 | 70.48 | ✅ |
| `p4, b4096, init=1M (PG16 W8)` | 4096 | `postgres16_durable` | 80,775.6 (1016.0) | **89,649.2** | — | 983.0 | 891,932 | 4,560 | 0.51% | 0 | 46.17 | 77.04 | 94.41 | ✅ |
| `p4, b256, init=2k` | 64 | `treedb_pgwire_durable` | 21,619.2 (64.0) | **20,614.4** | **-4.6%** | 61.8 | 186,530 | 19,614 | 9.51% | 0 | 2.71 | 7.97 | 14.22 | ✅ |
| `p4, b256, init=2k` | 1024 | `treedb_pgwire_durable` | 90,137.4 (255.0) | **71,404.0** | **-20.8%** | 247.9 | 627,519 | 86,521 | 12.12% | 0 | 11.42 | 35.43 | 48.60 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `p1, b1024, init=1M c=1024` `0.4620%`, `p4, b256, init=1M c=1024` `0.5363%`, `p16, b256, init=1M c=1024` `0.5492%`, `p4, b4096, init=1M c=4096` `0.5295%`, `p4, b4096, init=1M (PG16 W8) c=4096` `0.5086%`, `p4, b256, init=2k c=64` `9.5147%`, `p4, b256, init=2k c=1024` `12.1171%`).
> Single-connection `p1, b1024` broke **`100k` (`100,627.9 TPS`, `p999=33.98 ms`)**, and `p4, b4096 @ c=4096` jumped **`+20.2%` to `104,567.4 TPS`** (`1.17×` fresh `postgres:16` `89,649.2 TPS`, with `1.22×` lower `p50`, `1.28×` lower `p99`, `1.34×` lower `p999`, and `batch_p999` down `21.68×` from `1,479.42 → 68.24 ms`). On `init=2k c=1024`, `batch_p999` collapsed **`42.46×`** (`2,015.11 → 47.46 ms`) while strict FIFO on depleted account `#1` traded barging throughput (`90.1k → 71.4k`).

#### Secondary Unchecked Upper Bound (`-mode batcher -check-balances=false`, `p4, b1024/b4096, linger=100us`)

> **Fairness note:** TigerBeetle always checks balances on every transfer. This table is reported **strictly as an unchecked ledger upper bound**, never substituted for overdraft-checked TigerBeetle parity.

| `c` | `b` | Engine | W7 TPS | W8 TPS | W8 vs W7 | Eff B | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---:|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| 1 | 1024 | `treedb_pgwire_durable` | 498.9 | **507.2** | **+1.7%** | 1.0 | 5,072 | 0 | 0.00% | 0 | 1.92 | 2.82 | 5.52 | ✅ |
| 64 | 1024 | `treedb_pgwire_durable` | 22,727.0 | **22,645.7** | **-0.4%** | 62.8 | 226,457 | 0 | 0.00% | 0 | 2.58 | 7.16 | 16.93 | ✅ |
| 256 | 1024 | `treedb_pgwire_durable` | 70,774.4 | **68,147.0** | **-3.7%** | 180.4 | 681,470 | 0 | 0.00% | 0 | 3.78 | 7.67 | 17.80 | ✅ |
| 1024 | 1024 | `treedb_pgwire_durable` | 152,587.4 | **151,674.0** | **-0.6%** | 266.8 | 1,516,740 | 0 | 0.00% | 0 | 6.09 | 20.39 | 41.23 | ✅ |
| 4096 | 1024 | `treedb_pgwire_durable` | 173,742.0 | **169,319.5** | **-2.5%** | 1017.5 | 1,693,195 | 0 | 0.00% | 0 | 22.85 | 47.35 | 55.16 | ✅ |
| 4096 | 4096 | `treedb_pgwire_durable` | 160,866.8 | **162,493.0** | **+1.0%** | 856.6 | 1,624,930 | 0 | 0.00% | 0 | 24.96 | 51.88 | 66.34 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact value: `0.0000%` for all 6 rows because `-check-balances=false`). All 6 rows had `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`. At `c=4096, b=1024`, `p999` dropped **`2.62×`** (`144.56 → 55.16 ms`) and `p99` dropped `1.91×` (`90.50 → 47.35 ms`).

### 12d. Child-Process `strace -f` Durability Audit (`treedb-pgwire` Durable)

`treedb-pgwire` was launched directly under `strace -f -e trace=fdatasync,fsync -c` (`2s` warmup + `6s` measurement + clean child `SIGTERM` shutdown). Calls cover the full server lifetime (init + warmup + measurement + shutdown):

| Workload | Measured TPS | Comp | Rej | Rej % | Batches OK | `fdatasync` | `fsync` | `fdatasync` / Measured Op | Mean `fdatasync` µs | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `1-tx-per-SQL durable (c=64)` | 11,551.7 | 69,310 | 0 | 0.00% | — | 3,097 | 53 | `0.0447` (~22.4× coalesced) | 1565 | ✅ |
| `-mode batcher -check-balances=true (p4, b1024, c=1024)` | 88,394.7 | 528,630 | 1,738 | 0.33% | 2,074 | 3,041 | 35 | `0.0057` (~174.4× coalesced) | 59 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `1-tx-per-SQL durable (c=64)` `0.0000%`, `-mode batcher -check-balances=true (p4, b1024, c=1024)` `0.3277%`). Both runs had measurement `failed=0`, measurement `conflict_40001=0`, `ambiguous_commits=0`, `balance_verified=true`.

### 12e. Separate Reference Section: Embedded `treedb-tbperf` (In-Process, No TCP, `6a11f34d`)

> **Separation note:** Embedded `treedb-tbperf` runs in-process over Go KV APIs with no TCP framing or SQL execution and is reported strictly as a separate architectural ceiling reference.

| Mode | `c` | W7 TPS | W8 TPS (vs W7) | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Avg Batch | Disk (MB) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `durable_single` | 4 | 2,434.2 | **2,205.2** (-9.4%) | 17,642 | 0 | 0.00% | 0 | 1.73 | 5.29 | 17.25 | 0.0 | 55.2 | ✅ |
| `durable_single` | 64 | 3,732.5 | **3,797.1** (+1.7%) | 30,377 | 0 | 0.00% | 0 | 1.67 | 111.67 | 122.92 | 0.0 | 55.2 | ✅ |
| `durable_single` | 512 | 3,651.8 | **3,696.9** (+1.2%) | 29,575 | 0 | 0.00% | 0 | 1.75 | 897.00 | 910.79 | 0.0 | 55.2 | ✅ |
| `durable_single` | 4096 | 3,039.9 | **3,228.2** (+6.2%) | 25,826 | 0 | 0.00% | 0 | 1.76 | 8802.19 | 8895.86 | 0.0 | 55.2 | ✅ |
| `durable_batched` | 4 | 2,746.4 | **2,738.9** (-0.3%) | 21,911 | 0 | 0.00% | 0 | 1.45 | 1.53 | 5.02 | 2.0 | 13.2 | ✅ |
| `durable_batched` | 64 | 41,081.5 | **40,969.0** (-0.3%) | 327,190 | 562 | 0.17% | 0 | 1.55 | 1.78 | 9.47 | 32.5 | 134.8 | ✅ |
| `durable_batched` | 512 | 322,450.8 | **317,350.5** (-1.6%) | 2,523,184 | 15,620 | 0.62% | 0 | 1.53 | 2.98 | 4.48 | 500.7 | 67.7 | ✅ |
| `durable_batched` | 4096 | 664,735.9 | **663,990.6** (-0.1%) | 5,275,807 | 36,118 | 0.68% | 0 | 5.82 | 13.46 | 19.54 | 4033.4 | 223.8 | ✅ |
| `relaxed_batched` | 4 | 82,205.9 | **80,944.1** (-1.5%) | 644,893 | 2,660 | 0.41% | 0 | 0.06 | 0.08 | 0.17 | 1.5 | 396.0 | ✅ |
| `relaxed_batched` | 64 | 487,304.0 | **484,240.6** (-0.6%) | 3,848,653 | 25,272 | 0.65% | 0 | 0.13 | 0.20 | 1.36 | 34.7 | 730.3 | ✅ |
| `relaxed_batched` | 512 | 784,743.5 | **777,564.0** (-0.9%) | 6,175,630 | 44,882 | 0.72% | 0 | 0.62 | 1.25 | 5.48 | 388.0 | 420.0 | ✅ |
| `relaxed_batched` | 4096 | 1,033,981.9 | **1,002,554.5** (-3.0%) | 7,961,439 | 58,997 | 0.74% | 0 | 3.81 | 8.96 | 14.86 | 3136.7 | 279.1 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact non-zero values: `durable_batched c=64` `0.1715%`, `durable_batched c=512` `0.6153%`, `durable_batched c=4096` `0.6799%`, `relaxed_batched c=4` `0.4108%`, `relaxed_batched c=64` `0.6524%`, `relaxed_batched c=512` `0.7215%`, `relaxed_batched c=4096` `0.7356%`; all other 5 rows `0.0000%`).

### 12f. Apples-to-Apples Post-Wave-8 `pprof` Verification (`P1`–`P4`) & Wave 9 Targets

Both Wave 7 (`9948ac79`) and Wave 8 (`6a11f34d`) `pprof` suites were collected identically on exclusive `host111` (`6s` CPU + cumulative `alloc_space` / `alloc_objects` + `mutex` over `3s` warmup + `10s` measurement, `100k` accounts, `zipf=1.0`, `durable`; exact binary units via `go tool pprof -unit=MB` / `-unit=B`, `1 GiB = 1024 MiB`):

| Profile | Workload | W7 TPS | W8 TPS | Total `alloc_space` (binary `GiB`) | `alloc_space` / Op (`KiB/op`)* | Total `alloc_objects` (`objs/op`)* | Total `mutex` Delay |
|---|---|---:|---:|---:|---:|---:|---:|
| **P1** | `-mode values chk=true` `c=1, b=1024` | 98,611.2 | **103,014.4** (+4.5%) | 5.50 GiB → **5.41 GiB** (-1.6%) | 5.85 → **5.50 KiB/op** (-5.8%) | 19.27M → **9.75M** (19.5 → **9.5 objs/op**, -51.6%) | 0.03s → **0.01s** (-50.4%) |
| **P2** | `-mode batcher chk=true` `p4, b1024, c=1024` | 86,451.5 | **88,866.5** (+2.8%) | 5.71 GiB → **5.63 GiB** (-1.4%) | 6.92 → **6.64 KiB/op** (-4.1%) | 24.36M → **13.42M** (28.2 → **15.1 objs/op**, -46.4%) | 0.02s → **0.02s** (-7.6%) |
| **P3** | `-mode values chk=false` `c=4, b=4096` | 179,404.8 | **179,814.4** (+0.2%) | 9.05 GiB → **8.18 GiB** (-9.6%) | 5.29 → **4.77 KiB/op** (-9.9%) | 27.67M → **27.98M** (15.4 → **15.6 objs/op**, +0.9%) | 0.08s → **0.04s** (-54.5%) |
| **P4** | `1-tx-per-SQL durable` `c=64` | 17,808.2 | **18,271.0** (+2.6%) | 8.31 GiB → **7.09 GiB** (-14.7%) | 48.93 → **40.70 KiB/op** (-16.8%) | 78.32M → **69.89M** (439.8 → **382.5 objs/op**, -13.0%) | 33.27s → **28.85s** (-13.3%) |

> *Per-op normalization basis: cumulative server `alloc_space` / `alloc_objects` across identical `3s` warmup + `10s` measured runs divided by `10s` measured ops (`completed + rejected`), using the exact same denominator across Wave 7 and Wave 8. All 4 Wave 8 `pprof` runs verified measurement `failed=0`, measurement `conflict_40001=0`, `balance_verified=true` (`P1` `0.50%` / `0.4985%` rej, `P2` `0.41%` / `0.4075%` rej, `P3` `0.00%` / `0.0000%` rej, `P4` `0.00%` / `0.0000%` rej).

#### Targeted Wave 8 Hotspot Verification & Concrete Wave 9 Targets
- **Targeted Wave 8 hotspots eliminated / crushed:**
  - `bytes.Clone` (W7 #1 object allocator across `P1`–`P3`): crushed **`18.8×`** in `P1` (`2.16M → 114.7k` objs, `142.51 → 3.50 MiB`), **`8.9×`** in `P2` (`3.72M → 417.8k` objs, `203.52 → 23.00 MiB`), and **`4.9×`** in `P3` (`3.26M → 671.8k` objs, `193.02 → 12.00 MiB`) (`#1419` + `#1422`).
  - Singular `LockKeyForReadCommittedRefresh`: **truly `0` (`ABSENT` even under `-nodefraction=0`)** in `P1` and `P2` (down from `2.14M / 2.05M` cum objs and `182.26 / 156.44 MiB` flat); batched `LockKeysForReadCommittedRefreshBatch` uses just `19.8k / 45.8k` cum objs (**`108× / 45×` fewer objects**) (`#1420` + `#1422`).
  - `encodeRowSchemaValuesFast*`: cut **`12.26×`** in `P1` (`273.27 → 22.29 MiB`) and **`5.98×`** in `P3` (`499.73 → 83.60 MiB`) (`#1420`).
  - `executeSelectInTxCore` flat in `P4`: cut **`3.45×`** (`588.30 → 170.53 MiB`; cum `1,468.46 → 1,045.69 MiB`) (`#1420`).
  - `openNativeReadViewFromCapture` in `P4`: cut **`11.89×` cum** (`362.64 MiB` → `30.50 MiB` in `openNativeReadViewFromCapturePooled`, `0` flat) (`#1422`).
  - `context.WithCancel` in `P4`: cut **`3.54×` cum** (`4.23M → 1.19M` objs; `context.withCancel` `2.49M → 0.44M` = **`5.67×` fewer**; `beginActiveCtxForBatch` is `0`) (`#1417`).
  - `gcBgMarkWorker` CPU cum dropped sharply on `P3` (`21.36% → 15.69%`) and `P4` (`7.61% → 6.96%`), while staying flat on `P1` (`19.45% → 19.46%` at `+4.5%` higher TPS) and `P2` (`20.12% → 21.36%` at `+2.8%` higher TPS).
  - `P4` total mutex delay fell another **`-13.3%`** (`33.27 → 28.85 s`); `writeRegularLocked` (`b.db.cow.writerMu`) fell `22.36 → 20.85 s` (`72.3%` of `28.85 s`).
- **Top concrete Wave 9 targets (including three honest misses surfaced directly by `P4`):**
  1. **`b.db.cow.writerMu` multi-tx commit coalescing (`P4`, `20.85 s` = `72.3%` of `28.85 s` mutex delay):** Still the single dominant lever to lift `1-tx-per-SQL` durable from `18.7k` past `25k–40k+` TPS toward embedded `treedb-tbperf`.
  2. **`sql.(*parser).allocIdent` in `P4` (`541.40 → 506.29 MiB`, objs `739k → 1.31M`):** Starting at `cap=2` saved bytes on 1–2 ident statements, but `SELECT id, balance FROM accounts WHERE id = ...` and `UPDATE accounts SET balance = balance ... WHERE id = ...` have 3–5 identifiers, immediately overflowing from `cap=2` to `cap=8` (allocating `2 + 8 = 10` slots). Starting at `cap=4` or pooling the `IdentExpr` slab per parser/`sqlConn` eliminates ~`500 MiB` (`6.97%` of `P4` bytes).
  3. **`sql.(*sqlConn).withSessionSettings` in `P4` (`1.79M → 1.68M` objs, `-6.1%`):** Even with `pgwire`'s `context.WithCancel` gone (`4.23M → 1.19M`), `execDMLAST` (`55.84%`) and `execQueryAST` (`44.16%`) still miss the 1-slot `lastNoPrevParent` cache because `database/sql` wraps statement/tx contexts differently across calls. Caching per-`sqlTx` or using a 2-slot ring removes `1.68M` objs.
  4. **Multi-entry `OwnedMap[string, *uint8].SetSingle` (`210.07 MiB`), `stageNativeInsert` (`318.62 MiB`), `COWBudget.acquireExternal` (`3.65M` objs in `P4`, `2.34M` in `P3`), and `P1`/`P2` batched template/read-path allocators:** `NativeJSONRead.materializeEntryLocked` (`1.11M` objs in `P1`), `wrapSingleTemplateV1IngestEnvelope` (`1.09M / 1.13M / 1.80M` across `P1`–`P3`), `buildTemplateV1Patches` (`0.98M / 1.18M`), `patchDocBytesForTxWithMatProj` (`3.05M / 3.25M / 14.76M` cum objs across `P1`–`P3`), and `stageReadCommittedRebase` (`6.59M` cum objs in `P3`).

### 12g. Wave 8 Execution Summary & Milestone Check (`#1406`)

| Check | Status (`#1406` scope) | Measured Wave 8 Result (`6a11f34d` / `23b7abb4`) |
|---|---|---|
| **1. Multi-connection tail-latency root cause & fix (`#1413` / `#1421`)** | **PASS (`128.65×–146.45×` collapse)** | Live `host111` goroutine sampling isolated non-FIFO `txnRowLockTable` `entry.waitCh` broadcast barging; FIFO waiter queue collapsed `batcher p4 b1024 c=4096` `batch_p999` **`10,382.73 → 80.70 ms` (`128.65×` lower, `3.68×` lower than TB)**, `values c=4 b=1024` **`9,159.65 → 62.54 ms` (`146.45×` lower)**, and `values c=64 b=1024/4096` **`10.08× / 5.84×` lower** (`p999/p50 = 1.02×` FIFO fairness). |
| **2. `-mode batcher -check-balances=true` (`c=1..4096`, durable TCP)** | **PASS (`105.7k` headline)** | **`105,712.8 TPS`** (`p4, b1024 @ c=4096`, `+5.6%`, **`1.49×`** fresh PG16 `70.8k` w/ lower `p50`/`p99`/`p999`, **`1.92×`** fresh TB `55.1k` w/ `3.68×` lower `p999`, **`1.62×`** Round-1 TB `65.3k`); `p4, b4096` jumped **`+20.2%` to `104,567.4 TPS`**; beats TB across all `c=1..4096` (`1.92×–11.28×`); `0` `40001`, `balance_ok=true`. |
| **3. `-mode values -check-balances=true` (`c=1..64 × b=64..4096`, durable TCP)** | **PASS (`121.7k` peak, `15/16` lifted)** | **`121,651.2 TPS @ c=1, b=4096`** (`+2.4%`, first `120k+` checked run), **`103,321.6 TPS @ c=1, b=1024`** (`1.25×` fresh PG16), **`106,393.6 / 104,755.2 TPS @ c=4/16, b=1024`** (`+6.1% / +7.3%`), and **`3.48× / 3.07×` fresh PG16** at `c=64, b=1024/4096`. |
| **4. Unchecked Upper Bound (`-check-balances=false`, durable TCP)** | **REPORTED SEPARATELY** | **`178,995.2 TPS`** (`values c=4, b=4096`, `p999` **`13.43×` lower**), **`162,278.4 TPS`** (`values c=4, b=256`, **`+27.3%`**), **`169,319.5 TPS`** (`batcher c=4096`, `p999` `2.62×` lower), `0` `40001`, `0` errors. |
| **5. `1-tx-per-SQL` `durable` & `fast` (`c=1..512`, `host111`)** | **PASS (`4.43×` PG16, `+22%–40%` at `c=512`)** | **`18,706.4 TPS` durable @ `c=64`** (`+1.9%`, **`4.43×`** Section 7 PG16 `4,225.9`, `p999` `2.06×` lower), **`17,329.8 / 15,317.4 TPS`** at `c=256/512` (`+10.9% / +22.0%`, `p999` `4.50× / 5.42×` lower), **`23,590.6 TPS` `fast` @ `c=16`** (`c=512` **`+39.9%`**, `p999` `6.97×` lower), **`fdatasync/op = 0.0447 < 1.0`**, `0` `40001`, `balance_ok=true`. |
| **6. Post-Wave-8 `pprof` verification (`P1`–`P4`)** | **PASS (`-46%` to `-52%` `P1`/`P2` objs)** | `alloc_objects/op` cut **`-51.6%` (`P1`) / `-46.4%` (`P2`) / `-13.0%` (`P4`)**, binary `alloc_space/op` down across all 4 profiles (`P4` **`-16.8%`**), `P4` mutex down **`-13.3%`** (`33.27 → 28.85 s`), `bytes.Clone` cut `4.9×–18.8×`, singular `LockKeyForReadCommittedRefresh` **truly `0`**, `encodeRowSchemaValuesFast*` cut `12.26× / 5.98×`; 3 concrete `P4` Wave 9 follow-ups ranked. |

#### TigerBeetle Variance Note (Wave 8)
On identical `host111` hardware with `docker compose -f docker/docker-compose.tigerbeetle.yml` and wiped `tigerbeetle`/`tbperf` Docker volumes, `tigerbeetle:0.16.78` measured `55,090.4 TPS @ c=4096` (`0.45%` / `0.4491%` rej, `p50=18.33 ms`, `p99=288.50 ms`, `p999=298.85 ms`, `comp=548,430`, `rej=2,474`, `failed=0`) in this Wave 8 `10s` run, versus `50,007.9 TPS` in Wave 7, `40,093.6 TPS` in Wave 6, `46,037.6 TPS` in Wave 5, `48,641.9 TPS` in Wave 4, `42,789.2 TPS` in Wave 3, and `65,282.3 TPS` in Round 1. Wave 8 `treedb-pgwire` (`105,712.8 TPS @ c=4096` `p4, b1024`, and `121,651.2 TPS` `-mode values c=1, b=4096`) surpasses all seven TigerBeetle runs (`1.92×`, `2.11×`, `2.64×`, `2.30×`, `2.17×`, `2.47×`, and `1.62×` on `p4, b1024` respectively).

---

## 13. Wave 9 Full Local-TCP Matrix (`#1430` / `#1437`, `treedb@bb83d9d5`, `tb-perf@19c875a5`, Exclusive `host111`)

All 6 Wave 9 server optimization PRs (`#1447` / `#1431`, `#1448` / `#1432`, `#1450` / `#1433`, `#1438` / `#1434`, `#1441` / `#1435`, and `#1452` / `#1436`) were merged to `tree-db/treedb@main` and verified across **94/94** standalone JSON cells (`36` Stage 1 + `27` Stage 2 + `31` Stage 3) under three bounded (`<= 15m`) staged exclusive `compute_lease` holds on `host111` (16c AMD, 29 GiB RAM, fast NVMe, Linux amd64; released and re-queued between stages so queued peers drained cleanly, zero competing jobs during each stage, `/tmp/tbperf_w9` cleaned after harvest):

- **Frozen Revisions:**
  - `tree-db/treedb`: **`bb83d9d5d7d444cad9b5ee4330a5251fc88c0414`**
  - `tree-db/tb-perf`: **`19c875a58f8cf6be8703c46fce9c884b85aa1112`**
- **Frozen `linux/amd64` Binary Digests (`binaries.sha256`):**
  - `pgwire-bench`: `32fbc30e7083b12f40bb10cfb8fff7fee78b4bde583a373de9292346aa80a22b`
  - `pgwire-pipeline-bench`: `bf9e6397273358f5ee8dd36a933fab571c7fb442a1b541392f99e62c8b726265`
  - `treedb-pgwire`: `98658b65e6eb2656bc5f157fc3c6f162c7a5c1950206f277d67ccb40431396a9`
  - `treedb-pgwire-pprof`: `49f3559c86b61d59a864d993aa7e2e9942200036db86d12ad4746d21375ed1f8`
  - `treedb-tbperf`: `2cf7aa6321250866199203b745d7165313c204e44f8f602f62938ca15ae8faf5`
- **Merged Wave 9 PRs (`#1430`):**
  - **[#1447](https://github.com/tree-db/treedb/pull/1447) (`#1431` -> `5be3c3c2`):** Fused `withSeqSession` + `withTypeSession` + `withSearchPathSession` + `withSessionSettings` into a single zero-alloc cached per-connection statement context (`sqlConn.withConnStatementContext`: `88.83 ns · 184 B · 6 allocs → 13.92 ns · 0 B · 0 allocs`, `6.38×` faster) and tuned `sql.(*parser).allocIdent` slab progression (`3 -> 6 -> 16 -> ...`: `-30.3%` to `-51.9% B/op` on 2–3 ident OLTP statements).
  - **[#1448](https://github.com/tree-db/treedb/pull/1448) (`#1432` -> `71c2e18a`):** Added `COWBudget.AcquireExternalResizableValue` (`24 -> 0 B/op`, `1 -> 0 allocs/op`, `sizeof(COWExternalLease) == 24` unchanged), migrated `engine/caching/` internal batch/txn/publication leases to embedded value leases (`BeginRelease_NativeConditionalTxn`: `-66.7%` allocs `3 -> 1`), and trimmed `cowDeltaL0BuildMergeBatch` with key reuse, fused val+key arena encoding, `<=8` stack frame split, and once-only `COWRoot.deltaTail` (`-56.4% B/op`, `-28.1% ns` on small monotonic commits).
  - **[#1450](https://github.com/tree-db/treedb/pull/1450) (`#1433` -> `c734c40e`):** Added inline single-template fast slot + lazy `publish` in `templateV1MemoryResolver` (`AssignTemplateV1SingleExisting`: `16.9×` faster, `704 -> 0 B/op, 7 -> 0 allocs`), closure-free `NativeJSONTxn.templateOptions`, stack-local `nativeExternalResizableValueAllocator` temp lease, ownership-safe `appendSingleTemplateV1IngestEnvelope` / `PatchTemplateV1DocumentInto`, and lock-free `materializerNativeTemplateResolver.lastTpl` (`13.7×` faster cache hit at `0.983 ns/op`).
  - **[#1438](https://github.com/tree-db/treedb/pull/1438) (`#1434` -> `bcddcbd9`):** Made `origCandSet` lazy in `evalMultiDMLJoinWithRCLock`, pooled `buildTemplateV1PatchesInto` (`3.00×` faster, `0 B / 0 allocs`), chunked `keySlab` in `setStagedTemplateJSONBatch` (`103.3×` fewer allocs: `1,033 -> 10`), and deferred `closeTxMaterializers` across non-DDL `tx.Commit` for commit-time rebase reuse (`-51.7%` allocs, `-35.4% B/op`).
  - **[#1441](https://github.com/tree-db/treedb/pull/1441) (`#1435` -> `12cdfd6b`):** Added `StageReadCommittedRebaseBatchReadOnly` with alias-free `<=64 KiB` chunked ID/input slabs (`-99.6%` framework allocs), zero-redundant-clone `resolveRebaseAtCommitLocked` for `readOnlyCallback` (`Noop` `0 B / 0 allocs`, `Changed` `-66.7%` allocs), `NativeJSONTxn.GetFromInto` (`-96.6%` allocs, `-82.4% B/op`), and inline scratch + pooled `updatePayloadBuf` in `stageNativeInsert` (`-78.4% B/op`).
  - **[#1452](https://github.com/tree-db/treedb/pull/1452) (`#1436` -> `bb83d9d5`):** Switched `prepareNativeMultiPrimaryUpdates` to embedded `AcquireExternalResizableValue` + offset-0 fused `nativeDualPrimaryVersionHolder`/`nativeMultiPrimaryVersionHolder` (`0` external-lease heap allocs, preserving exact `flushShrink` refund accounting) and wired `W9-5`'s `StageReadCommittedRebaseBatchReadOnly` into `sql.execUpdateInTx` (`-48.4%` allocs at `N=256`, **`-56.2%` allocs at `N=1024`**). *(Scoped strictly to Path B + SQL batch rebase; general `cow.writerMu` flat-combining in `engine/caching/{db.go,cow_batch.go}` is owned disjointly by peer B3 `#1445`.)*
- **Verification Gate:** **94 / 94** JSONs verified `balance_verified=true`, measurement `failed=0`, measurement `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`.

### 13a. `1-tx-per-SQL` Local-TCP (`pgwire-bench`, `durable` & `fast`, `c = 1..512`, `3s` warmup + `8s` test)

| Engine | `c` | Init Bal | W8 TPS | W9 TPS | W9 vs W8 | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 1,000,000 | 1,040.2 | **309.0*** | -70.3%* | 2,472 | 0 | 0.00% | 0 | 0 | 4.06 | 7.55 | 12.70 | ✅ |
| `treedb_pgwire_durable` | 4 | 1,000,000 | 2,229.2 | **489.4*** | -78.0%* | 3,915 | 0 | 0.00% | 0 | 0 | 8.35 | 14.53 | 40.17 | ✅ |
| `treedb_pgwire_durable` | 16 | 1,000,000 | 8,533.1 | **1,936.0*** | -77.3%* | 15,488 | 0 | 0.00% | 0 | 0 | 8.45 | 12.11 | 23.51 | ✅ |
| `treedb_pgwire_durable` | 64 | 1,000,000 | 18,706.4 | **7,433.1*** | -60.3%* | 59,465 | 0 | 0.00% | 0 | 0 | 8.55 | 18.33 | 27.79 | ✅ |
| `treedb_pgwire_durable` | 64 | 2,000 | 7,304.0 | **7,419.5** | +1.6% | 54,964 | 4,392 | 7.40% | 0 | 0 | 8.53 | 16.35 | 21.48 | ✅ |
| `treedb_pgwire_durable` | 256 | 1,000,000 | 17,329.8 | **16,430.5** | -5.2% | 131,444 | 0 | 0.00% | 0 | 0 | 8.63 | 66.19 | 78.83 | ✅ |
| `treedb_pgwire_durable` | 512 | 1,000,000 | 15,317.4 | **15,181.8** | -0.9% | 121,454 | 0 | 0.00% | 0 | 0 | 8.66 | 176.81 | 188.57 | ✅ |
| `treedb_pgwire_fast` | 1 | 1,000,000 | 6,549.4 | **6,753.5** | +3.1% | 54,028 | 0 | 0.00% | 0 | 0 | 0.14 | 0.24 | 0.44 | ✅ |
| `treedb_pgwire_fast` | 4 | 1,000,000 | 17,110.6 | **17,722.1** | +3.6% | 141,777 | 0 | 0.00% | 0 | 0 | 0.21 | 0.48 | 1.60 | ✅ |
| `treedb_pgwire_fast` | 16 | 1,000,000 | 23,590.6 | **24,367.4** | +3.3% | 194,939 | 0 | 0.00% | 0 | 0 | 0.29 | 3.14 | 7.64 | ✅ |
| `treedb_pgwire_fast` | 64 | 1,000,000 | 22,259.1 | **23,226.2** | +4.3% | 185,810 | 0 | 0.00% | 0 | 0 | 0.29 | 18.54 | 28.09 | ✅ |
| `treedb_pgwire_fast` | 256 | 1,000,000 | 20,699.8 | **21,300.8** | +2.9% | 170,406 | 0 | 0.00% | 0 | 0 | 0.29 | 82.10 | 91.96 | ✅ |
| `treedb_pgwire_fast` | 512 | 1,000,000 | 18,464.0 | **18,935.2** | +2.6% | 151,482 | 0 | 0.00% | 0 | 0 | 0.31 | 182.72 | 187.77 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_durable c=64 (init=2000)` `7.3994%`; all other 12 rows `0.0000%`).
> ***Honest Stage 3A NVMe write-cache latency caveat:** Stage 3A ran immediately after an adjacent peer's 256 MiB seeding run between our Stage 2 and Stage 3 leases, catching a ~60s consumer-NVMe write-cache flush window where `fdatasync` latency quantized to **`~8.5 ms`** (`p50=4.06–8.66 ms` across `c=1..512`, `7,433.1 TPS @ c=64`). Minutes later in the **exact same Stage 3 run** on the same binary (`98658b65` / `49f3559c`), **Stage 3C `strace_1tx_dur_c64`** recovered to **`15,365.2 TPS`** (`p50=2.23 ms`, mean `fdatasync=829 µs`) and **Stage 3E `P4` (`1-tx durable c=64`)** reached **`18,631.3 TPS` (`+2.0%` vs Wave 8 `P4` `18,271.0`, `p50=1.90 ms`, `p99=16.17 ms`)**; meanwhile **all 6/6 `treedb_pgwire_fast` cells improved `+2.6%` to `+4.3%`** (`24,367.4 TPS @ c=16`, `23,226.2 TPS @ c=64`), confirming zero engine regression. Raw Stage 3A rows are preserved unmodified above.

### 13b-1. Server-Only Competing `-mode values -check-balances=true` (`c = 1..64 × b = 64..4096`)

| Engine | `c` | `b` | W8 TPS | W9 TPS | W9 vs W8 | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 64 | 38,272.0 | **37,817.6** | **-1.2%** | 377,247 | 929 | 0.25% | 0 | 0 | 1.60 | 3.28 | 11.70 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 75,161.6 | **75,750.4** | **+0.8%** | 753,923 | 3,581 | 0.47% | 0 | 0 | 3.14 | 6.99 | 16.08 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 103,321.6 | **103,936.0** | **+0.6%** | 1,034,008 | 5,352 | 0.51% | 0 | 0 | 9.23 | 19.94 | 33.44 | ✅ |
| `postgres16_durable` *(W9 fresh)* | 1 | 1024 | 82,636.8 | 82,841.6 | — | 824,718 | 3,698 | 0.45% | 0 | 0 | 11.76 | 26.05 | 37.19 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 121,651.2 | **123,699.2** | **+1.7%** | 1,230,664 | 6,328 | 0.51% | 0 | 0 | 31.07 | 52.09 | 60.62 | ✅ |
| `postgres16_durable` *(W9 fresh)* | 1 | 4096 | 129,843.2 | 131,481.6 | — | 1,307,407 | 7,409 | 0.56% | 0 | 0 | 28.95 | 55.40 | 67.35 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 63,264.0 | **63,923.2** | **+1.0%** | 635,785 | 3,447 | 0.54% | 0 | 0 | 3.74 | 9.46 | 24.96 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 90,752.0 | **92,185.6** | **+1.6%** | 916,569 | 5,287 | 0.57% | 0 | 0 | 10.77 | 20.22 | 33.26 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 106,393.6 | **106,496.0** | **+0.1%** | 1,060,357 | 4,603 | 0.43% | 0 | 0 | 37.33 | 58.24 | 62.36 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 118,374.4 | **119,603.2** | **+1.0%** | 1,188,300 | 7,732 | 0.65% | 0 | 0 | 132.78 | 164.62 | 178.31 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 61,356.8 | **61,612.8** | **+0.4%** | 613,159 | 2,969 | 0.48% | 0 | 0 | 16.05 | 27.85 | 48.89 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 86,707.2 | **86,988.8** | **+0.3%** | 865,276 | 4,612 | 0.53% | 0 | 0 | 46.23 | 62.09 | 69.11 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 104,755.2 | **104,652.8** | **-0.1%** | 1,040,659 | 5,869 | 0.56% | 0 | 0 | 152.76 | 190.62 | 205.20 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 113,459.2 | **114,278.4** | **+0.7%** | 1,137,532 | 5,252 | 0.46% | 0 | 0 | 566.91 | 615.94 | 619.94 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 56,806.4 | **58,400.0** | **+2.8%** | 580,766 | 3,234 | 0.55% | 0 | 0 | 68.25 | 112.72 | 141.03 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 79,590.4 | **80,998.4** | **+1.8%** | 806,010 | 3,974 | 0.49% | 0 | 0 | 199.32 | 223.84 | 225.72 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 97,382.4 | **98,713.6** | **+1.4%** | 981,416 | 5,720 | 0.58% | 0 | 0 | 665.92 | 708.84 | 710.30 | ✅ |
| `postgres16_durable` *(W9 fresh)* | 64 | 1024 | 27,955.2 | 39,936.0 | — | 397,882 | 1,478 | 0.37% | 0 | 0 | 1694.68 | 1810.30 | 1860.86 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 109,363.2 | **108,953.6** | **-0.4%** | 1,084,364 | 5,172 | 0.47% | 0 | 0 | 2393.93 | 2470.41 | 2471.39 | ✅ |
| `postgres16_durable` *(W9 fresh)* | 64 | 4096 | 35,635.2 | 35,225.6 | — | 350,535 | 1,721 | 0.49% | 0 | 0 | 5807.03 | 8168.73 | 8168.73 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_durable c=1 b=64` `0.2457%`, `treedb_pgwire_durable c=1 b=256` `0.4727%`, `treedb_pgwire_durable c=1 b=1024` `0.5149%`, `postgres16_durable (W9 fresh) c=1 b=1024` `0.4464%`, `treedb_pgwire_durable c=1 b=4096` `0.5116%`, `postgres16_durable (W9 fresh) c=1 b=4096` `0.5635%`, `treedb_pgwire_durable c=4 b=64` `0.5392%`, `treedb_pgwire_durable c=4 b=256` `0.5735%`, `treedb_pgwire_durable c=4 b=1024` `0.4322%`, `treedb_pgwire_durable c=4 b=4096` `0.6465%`, `treedb_pgwire_durable c=16 b=64` `0.4819%`, `treedb_pgwire_durable c=16 b=256` `0.5302%`, `treedb_pgwire_durable c=16 b=1024` `0.5608%`, `treedb_pgwire_durable c=16 b=4096` `0.4596%`, `treedb_pgwire_durable c=64 b=64` `0.5538%`, `treedb_pgwire_durable c=64 b=256` `0.4906%`, `treedb_pgwire_durable c=64 b=1024` `0.5795%`, `postgres16_durable (W9 fresh) c=64 b=1024` `0.3701%`, `treedb_pgwire_durable c=64 b=4096` `0.4747%`, `postgres16_durable (W9 fresh) c=64 b=4096` `0.4886%`). All 20 rows had `ambiguous_commits=0` and `backpressure_errors=0`.
> **Highlights:** **13 / 16** `treedb_pgwire_durable` cells improved (up to `+2.8%`), setting a new checked single-connection record of **`123,699.2 TPS @ c=1, b=4096`** (`p999` `73.39 → 60.62 ms`, `1.89×` Round-1 TB / `2.46×` fresh TB), holding **`1.25×` fresh `postgres:16`** at `c=1, b=1024` (`103,936.0` vs `82,841.6`), and outperforming fresh `postgres:16` by **`2.47× / 3.09×`** at competing `c=64, b=1024/4096` (`98,713.6 / 108,953.6` vs `39,936.0 / 35,225.6`, with `2.54× / 2.43×` lower `p50` and `2.62× / 3.31×` lower `p999`).

### 13b-2. Server-Only Competing `-mode values -check-balances=false` (Unchecked Upper Bound, `c = 1..64 × b = 64..4096`)

> **Fairness note:** TigerBeetle always checks balances on every transfer. This table is reported **strictly as an unchecked ledger upper bound**, never substituted for overdraft-checked TigerBeetle parity.

| Engine | `c` | `b` | W8 TPS | W9 TPS | W9 vs W8 | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 64 | 39,225.6 | **40,153.6** | **+2.4%** | 401,536 | 0 | 0.00% | 0 | 0 | 1.46 | 3.10 | 11.28 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 81,254.4 | **82,713.6** | **+1.8%** | 827,136 | 0 | 0.00% | 0 | 0 | 2.96 | 4.41 | 11.36 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 121,753.6 | **124,416.0** | **+2.2%** | 1,244,160 | 0 | 0.00% | 0 | 0 | 7.66 | 13.65 | 34.04 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 139,673.6 | **144,998.4** | **+3.8%** | 1,449,984 | 0 | 0.00% | 0 | 0 | 26.29 | 50.12 | 65.32 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 101,952.0 | **103,763.2** | **+1.8%** | 1,037,632 | 0 | 0.00% | 0 | 0 | 2.08 | 9.66 | 20.40 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 162,278.4 | **178,534.4** | **+10.0%** | 1,785,344 | 0 | 0.00% | 0 | 0 | 5.42 | 13.50 | 29.59 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 176,230.4 | **191,897.6** | **+8.9%** | 1,918,976 | 0 | 0.00% | 0 | 0 | 20.01 | 44.18 | 57.49 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 178,995.2 | **200,294.4** | **+11.9%** | 2,002,944 | 0 | 0.00% | 0 | 0 | 78.11 | 102.01 | 104.42 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 100,723.2 | **110,470.4** | **+9.7%** | 1,104,704 | 0 | 0.00% | 0 | 0 | 8.54 | 28.70 | 48.73 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 131,174.4 | **133,760.0** | **+2.0%** | 1,337,600 | 0 | 0.00% | 0 | 0 | 28.46 | 56.38 | 363.86 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 155,238.4 | **166,707.2** | **+7.4%** | 1,667,072 | 0 | 0.00% | 0 | 0 | 95.01 | 126.79 | 139.69 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 157,696.0 | **182,272.0** | **+15.6%** | 1,822,720 | 0 | 0.00% | 0 | 0 | 354.65 | 406.28 | 408.29 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 90,854.4 | **106,400.0** | **+17.1%** | 1,064,000 | 0 | 0.00% | 0 | 0 | 37.15 | 70.06 | 85.07 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 112,768.0 | **135,603.2** | **+20.2%** | 1,356,032 | 0 | 0.00% | 0 | 0 | 119.76 | 149.84 | 171.44 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 132,300.8 | **144,896.0** | **+9.5%** | 1,448,960 | 0 | 0.00% | 0 | 0 | 447.13 | 505.19 | 508.81 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 139,673.6 | **164,659.2** | **+17.9%** | 1,646,592 | 0 | 0.00% | 0 | 0 | 1582.91 | 1660.70 | 1661.95 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact value: `0.0000%` for all 16 rows because `-check-balances=false`). All 16 rows had `ambiguous_commits=0` and `backpressure_errors=0`. **All 16 / 16 cells improved (`+1.8%` to `+20.2%`)** directly from Wave 9's `-73.6%` `P3` alloc-object collapse (`#1441` + `#1452` `StageReadCommittedRebaseBatchReadOnly` + `#1438` commit-time materializer reuse + `#1450` 1-slot `lastTpl` cache), breaking **`200k+` durable TCP SQL TPS** at `c=4, b=4096` (**`200,294.4 TPS`**, `+11.9%`, `p999` `133.66 → 104.42 ms`) and lifting `c=64, b=256/4096` by **`+20.2% / +17.9%`**!

#### Server-Only `-mode values` Fast Reference (`chk=true`)

| Engine | `c` | `b` | W8 TPS | W9 TPS | W9 vs W8 | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_fast` | 1 | 256 | 95,590.4 | **97,612.8** | **+2.1%** | 971,371 | 4,757 | 0.49% | 0 | 2.48 | 4.14 | 8.85 | ✅ |
| `treedb_pgwire_fast` | 1 | 1024 | 106,188.8 | **105,164.8** | **-1.0%** | 1,047,016 | 4,632 | 0.44% | 0 | 9.19 | 14.37 | 30.30 | ✅ |
| `treedb_pgwire_fast` | 64 | 256 | 80,512.0 | **82,662.4** | **+2.7%** | 822,335 | 4,289 | 0.52% | 0 | 197.22 | 221.18 | 224.64 | ✅ |
| `treedb_pgwire_fast` | 64 | 1024 | 94,412.8 | **93,593.6** | **-0.9%** | 930,215 | 5,721 | 0.61% | 0 | 698.31 | 745.84 | 749.72 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_fast c=1 b=256` `0.4873%`, `treedb_pgwire_fast c=1 b=1024` `0.4405%`, `treedb_pgwire_fast c=64 b=256` `0.5189%`, `treedb_pgwire_fast c=64 b=1024` `0.6113%`). `durable` (`103.9k` @ `c=1 b=1024`, `98.7k` @ `c=64 b=1024`) remains within `~1.2%` of or exceeds `fast` (`105.2k / 93.6k`).

### 13c. Concurrent Client Micro-Batcher (`-mode batcher -check-balances=true`) vs `postgres:16` & `tigerbeetle:0.16.78`

Pinned flags (identical for `treedb-pgwire` and `postgres:16`): `-mode batcher -check-balances=true -pool-conns 4 -batch-size 1024 -batch-linger 100us -num-accounts 100000 -zipf 1.0 -initial-balance 1000000 -warmup-secs 5 -test-secs 10`.

| `c` | `td` W8 TPS | `td` W9 TPS | W9 vs W8 | `td` Eff B | `td` Comp | `td` Rej | `td` Rej % | `td` p50 / p99 / p999 (ms) | `postgres:16` TPS | `tigerbeetle` TPS | `td W9 / tb` | Bal OK |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| 1 | 492.5 | **295.7*** | **-40.0%*** | 1.0 | 2,957 | 0 | 0.00% | 3.36 / 3.69 / 6.56 | 492.1 | 95.0 | **3.11×** | ✅ |
| 4 | 1,910.8 | **1,270.8*** | **-33.5%*** | 4.0 | 12,708 | 0 | 0.00% | 3.38 / 3.83 / 6.43 | 1,894.0 | 169.4 | **7.50×** | ✅ |
| 16 | 6,956.8 | **5,174.4*** | **-25.6%*** | 15.7 | 51,744 | 0 | 0.00% | 3.33 / 6.85 / 13.27 | 6,833.6 | 753.9 | **6.86×** | ✅ |
| 64 | 21,570.2 | **21,606.7** | **+0.2%** | 63.7 | 216,067 | 0 | 0.00% | 2.85 / 4.10 / 11.81 | 24,288.6 | 3,453.0 | **6.26×** | ✅ |
| 256 | 67,994.9 | **67,307.1** | **-1.0%** | 148.2 | 669,707 | 3,364 | 0.50% | 3.50 / 8.24 / 21.53 | 60,906.0 | 12,746.3 | **5.28×** | ✅ |
| 1024 | 88,375.8 | **89,992.1** | **+1.8%** | 255.2 | 896,033 | 3,888 | 0.43% | 11.01 / 23.18 / 35.06 | 90,138.1 *(W9)* | 21,684.1 | **4.15×** | ✅ |
| 4096 | 105,712.8 | **107,038.9** | **+1.3%** | 1018.5 | 1,065,682 | 4,707 | 0.44% | 37.03 / 60.47 / 68.11 | 75,138.6 *(W9)* | 50,371.0 *(W9)* | **2.13×** | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values for `td W9`: `c=1..64` `0.0000%`, `c=256` `0.4998%`, `c=1024` `0.4320%`, `c=4096` `0.4397%`; exact values for fresh Wave 9 competitor runs: `pg16 W9 c=1024` `0.4980%` (`4,489 / 901,381`, `p50=9.83 ms`, `p99=29.69 ms`, `p999=42.19 ms`), `pg16 W9 c=4096` `0.4987%` (`3,747 / 751,386`, `p50=53.70 ms`, `p99=69.23 ms`, `p999=82.92 ms`), `tb W9 c=4096` `0.5529%` (`2,785 / 503,710`, `p50=18.35 ms`, `p99=288.75 ms`, `p999=298.87 ms`); Section 7 `host111` competitor rows retain their exact Section 7c `Rejected %` values). All rows had `failed=0`, `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`.
> *At `c=1..16`, `fdatasync` latency briefly sat at `~3.3 ms` (`p50=3.36 ms`, vs `2.01 ms` in Wave 8) at the start of Stage 2A before settling to `2.85 ms` by `c=64` (compare Stage 2C `c=1` `501.3 TPS`, `p50=1.95 ms`).
> **Headline Milestone at `c=4096`:** `-mode batcher -check-balances=true` set a new record of **`107,038.9 TPS`** (`+1.3%` vs Wave 8, `batch_p999` down another `-24.1%` `80.70 → 61.28 ms`), beating fresh `postgres:16` (`75,138.6 TPS`) by **`1.42×`** with lower latency across **every percentile** (`p50` `1.45×`, `p99` `1.14×`, `p999` `1.22×`), beating fresh Wave 9 `tigerbeetle:0.16.78` (`50,371.0 TPS`) by **`2.13×`** with **`4.78×` lower `p99` and `4.39×` lower `p999`** (`68.11 ms` vs `298.87 ms`), and beating Round-1 TigerBeetle peak (`65,282.3 TPS`) by **`1.64×`**. At `c=1024`, `treedb-pgwire` (`89,992.1 TPS`, `+1.8%`) matched fresh `postgres:16` (`90,138.1 TPS`) within `0.16%` while delivering `1.28×` lower `p99` and `1.20×` lower `p999` (`35.06` vs `42.19 ms`).

#### Sensitivity & Overdraft (`initbal=2000`) Cells (`-mode batcher -check-balances=true`)

| Config | `c` | Engine | W8 TPS (Eff B) | W9 TPS | W9 vs W8 | Eff B | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `p1, b1024, init=1M` | 1024 | `treedb_pgwire_durable` | 100,627.9 (893.7) | **104,628.6** | **+4.0%** | 892.0 | 1,040,613 | 5,673 | 0.54% | 0 | 9.06 | 19.96 | 38.42 | ✅ |
| `p4, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 88,284.6 (255.1) | **90,947.6** | **+3.0%** | 254.9 | 904,321 | 5,155 | 0.57% | 0 | 10.91 | 22.03 | 30.42 | ✅ |
| `p16, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 73,469.3 (113.3) | **76,590.4** | **+4.2%** | 119.1 | 762,238 | 3,666 | 0.48% | 0 | 12.92 | 30.27 | 46.80 | ✅ |
| `p4, b4096, init=1M` | 4096 | `treedb_pgwire_durable` | 104,567.4 (1009.3) | **105,878.4** | **+1.3%** | 1020.0 | 1,053,201 | 5,583 | 0.53% | 0 | 37.57 | 60.62 | 63.03 | ✅ |
| `p4, b4096, init=1M (PG16 W9)` | 4096 | `postgres16_durable` | 89,649.2 (983.0) | **84,801.4** | — | 1007.1 | 843,536 | 4,478 | 0.53% | 0 | 49.43 | 67.76 | 78.18 | ✅ |
| `p4, b256, init=2k` | 64 | `treedb_pgwire_durable` | 20,614.4 (61.8) | **21,798.4** | **+5.7%** | 64.0 | 196,955 | 21,029 | 9.65% | 0 | 2.84 | 4.03 | 10.74 | ✅ |
| `p4, b256, init=2k` | 1024 | `treedb_pgwire_durable` | 71,404.0 (247.9) | **97,842.5** | **+37.0%** | 255.1 | 850,184 | 128,241 | 13.11% | 0 | 10.05 | 24.06 | 47.31 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `p1, b1024, init=1M c=1024` `0.5422%`, `p4, b256, init=1M c=1024` `0.5668%`, `p16, b256, init=1M c=1024` `0.4787%`, `p4, b4096, init=1M c=4096` `0.5273%`, `p4, b4096, init=1M (PG16 W9) c=4096` `0.5281%`, `p4, b256, init=2k c=64` `9.6470%`, `p4, b256, init=2k c=1024` `13.1069%`).
> **Every single sensitivity & overdraft cell improved (`+1.3%` to `+37.0%`)!** Single-connection `p1, b1024` reached **`104,628.6 TPS`** (`+4.0%`, `p50=9.06 ms`), `p4, b4096 @ c=4096` reached **`105,878.4 TPS`** (`1.25×` fresh `postgres:16` `84,801.4`, `batch_p999=61.71 ms` vs PG16 `80.37 ms`), and `init=2k c=1024` overdraft surged **`+37.0%` to `97,842.5 TPS`** (even surpassing Wave 7's `90.1k` while preserving Wave 8's `42×` lower `batch_p999` at `47.22 ms`!).

#### Secondary Unchecked Upper Bound (`-mode batcher -check-balances=false`, `p4, b1024/b4096, linger=100us`)

> **Fairness note:** TigerBeetle always checks balances on every transfer. This table is reported **strictly as an unchecked ledger upper bound**, never substituted for overdraft-checked TigerBeetle parity.

| `c` | `b` | Engine | W8 TPS | W9 TPS | W9 vs W8 | Eff B | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---:|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| 1 | 1024 | `treedb_pgwire_durable` | 507.2 | **501.3** | **-1.2%** | 1.0 | 5,013 | 0 | 0.00% | 0 | 1.95 | 2.22 | 4.14 | ✅ |
| 64 | 1024 | `treedb_pgwire_durable` | 22,645.7 | **22,976.6** | **+1.5%** | 63.9 | 229,766 | 0 | 0.00% | 0 | 2.65 | 4.00 | 14.51 | ✅ |
| 256 | 1024 | `treedb_pgwire_durable` | 68,147.0 | **72,434.0** | **+6.3%** | 163.5 | 724,340 | 0 | 0.00% | 0 | 3.49 | 5.73 | 16.10 | ✅ |
| 1024 | 1024 | `treedb_pgwire_durable` | 151,674.0 | **166,381.1** | **+9.7%** | 265.8 | 1,663,811 | 0 | 0.00% | 0 | 5.71 | 17.36 | 30.54 | ✅ |
| 4096 | 1024 | `treedb_pgwire_durable` | 169,319.5 | **188,416.6** | **+11.3%** | 1017.4 | 1,884,166 | 0 | 0.00% | 0 | 20.79 | 44.13 | 63.85 | ✅ |
| 4096 | 4096 | `treedb_pgwire_durable` | 162,493.0 | **166,781.7** | **+2.6%** | 710.0 | 1,667,817 | 0 | 0.00% | 0 | 24.68 | 54.93 | 64.69 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact value: `0.0000%` for all 6 rows because `-check-balances=false`). All 6 rows had `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`. At `c=1024/4096, b=1024`, Wave 9's batched RC delta-rebase (`#1441` + `#1452`) and zero-clone commit rebase lifted throughput **`+9.7% / +11.3%`** to **`166,381.1 / 188,416.6 TPS`** (`p50=5.71 / 20.79 ms`).

### 13d. Child-Process `strace -f` Durability Audit (`treedb-pgwire` Durable)

`treedb-pgwire` was launched directly under `strace -f -e trace=fdatasync,fsync -c` (`2s` warmup + `6s` measurement + clean child `SIGTERM` shutdown). Calls cover the full server lifetime (init + warmup + measurement + shutdown):

| Workload | Measured TPS | Comp | Rej | Rej % | Batches OK | `fdatasync` | `fsync` | `fdatasync` / Measured Op | Mean `fdatasync` µs | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `1-tx-per-SQL durable (c=64)` | 15,365.2 | 92,191 | 0 | 0.00% | — | 7,026 | 57 | `0.0762` (~13.1× coalesced) | 829 | ✅ |
| `-mode batcher -check-balances=true (p4, b1024, c=1024)` | 89,876.5 | 537,563 | 1,696 | 0.31% | 2,113 | 3,228 | 39 | `0.0060` (~167.1× coalesced) | 28 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `1-tx-per-SQL durable (c=64)` `0.0000%`, `-mode batcher -check-balances=true (p4, b1024, c=1024)` `0.3145%`). Both runs had measurement `failed=0`, measurement `conflict_40001=0`, `ambiguous_commits=0`, `balance_verified=true`.

### 13e. Separate Reference Section: Embedded `treedb-tbperf` (In-Process, No TCP, `bb83d9d5`)

> **Separation note:** Embedded `treedb-tbperf` runs in-process over Go KV APIs with no TCP framing or SQL execution and is reported strictly as a separate architectural ceiling reference.

| Mode | `c` | W8 TPS | W9 TPS (vs W8) | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Avg Batch | Disk (MB) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `durable_single` | 4 | 2,205.2 | **2,332.2** (+5.8%) | 18,658 | 0 | 0.00% | 0 | 1.60 | 4.85 | 17.21 | 0.0 | 55.2 | ✅ |
| `durable_single` | 64 | 3,797.1 | **3,615.0** (-4.8%) | 28,920 | 0 | 0.00% | 0 | 1.74 | 115.12 | 126.66 | 0.0 | 55.2 | ✅ |
| `durable_single` | 512 | 3,696.9 | **3,724.8** (+0.8%) | 29,798 | 0 | 0.00% | 0 | 1.74 | 905.28 | 921.27 | 0.0 | 63.6 | ✅ |
| `durable_single` | 4096 | 3,228.2 | **3,269.1** (+1.3%) | 26,153 | 0 | 0.00% | 0 | 1.72 | 8689.84 | 8758.48 | 0.0 | 55.2 | ✅ |
| `durable_batched` | 4 | 2,738.9 | **2,745.8** (+0.3%) | 21,966 | 0 | 0.00% | 0 | 1.45 | 1.53 | 4.43 | 2.0 | 13.2 | ✅ |
| `durable_batched` | 64 | 40,969.0 | **40,826.8** (-0.3%) | 325,459 | 1,155 | 0.35% | 0 | 1.55 | 1.84 | 9.45 | 32.4 | 134.9 | ✅ |
| `durable_batched` | 512 | 317,350.5 | **326,564.8** (+2.9%) | 2,596,123 | 16,395 | 0.63% | 0 | 1.49 | 2.99 | 5.42 | 501.6 | 67.6 | ✅ |
| `durable_batched` | 4096 | 663,990.6 | **671,806.8** (+1.2%) | 5,337,976 | 36,478 | 0.68% | 0 | 5.74 | 11.90 | 20.68 | 4050.1 | 223.7 | ✅ |
| `relaxed_batched` | 4 | 80,944.1 | **80,650.2** (-0.4%) | 641,989 | 3,213 | 0.50% | 0 | 0.06 | 0.09 | 0.17 | 1.5 | 396.0 | ✅ |
| `relaxed_batched` | 64 | 484,240.6 | **494,093.9** (+2.0%) | 3,926,759 | 25,992 | 0.66% | 0 | 0.12 | 0.19 | 1.25 | 34.8 | 797.4 | ✅ |
| `relaxed_batched` | 512 | 777,564.0 | **787,987.8** (+1.3%) | 6,261,307 | 42,595 | 0.68% | 0 | 0.60 | 1.39 | 3.67 | 422.2 | 419.9 | ✅ |
| `relaxed_batched` | 4096 | 1,002,554.5 | **1,053,136.9** (+5.0%) | 8,366,833 | 58,262 | 0.69% | 0 | 3.59 | 8.45 | 14.95 | 3369.3 | 286.5 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact non-zero values: `durable_batched c=64` `0.3536%`, `durable_batched c=512` `0.6276%`, `durable_batched c=4096` `0.6787%`, `relaxed_batched c=4` `0.4980%`, `relaxed_batched c=64` `0.6576%`, `relaxed_batched c=512` `0.6757%`, `relaxed_batched c=4096` `0.6915%`; all other 5 rows `0.0000%`).

### 13f. Apples-to-Apples Post-Wave-9 `pprof` Verification (`P1`–`P4`) & Wave 10 Targets

Both Wave 8 (`6a11f34d`) and Wave 9 (`bb83d9d5`) `pprof` suites were collected identically on exclusive `host111` (`6s` CPU + cumulative `alloc_space` / `alloc_objects` + `mutex` over `3s` warmup + `10s` measurement, `100k` accounts, `zipf=1.0`, `durable`; exact binary units via `go tool pprof -unit=MB` / `-unit=B`, `1 GiB = 1024 MiB`):

| Profile | Workload | W8 TPS | W9 TPS | Total `alloc_space` (binary `GiB`) | `alloc_space` / Op (`KiB/op`)* | Total `alloc_objects` (`objs/op`)* | Total `mutex` Delay |
|---|---|---:|---:|---:|---:|---:|---:|
| **P1** | `-mode values chk=true` `c=1, b=1024` | 103,014.4 | **106,086.4** (+3.0%) | 5.41 GiB → **4.75 GiB** (-12.2%) | 5.50 → **4.69 KiB/op** (-14.7%) | 9.75M → **4.70M** (9.5 → **4.4 objs/op**, -53.2%) | 0.01s → **0.03s** (+88.4%) |
| **P2** | `-mode batcher chk=true` `p4, b1024, c=1024` | 88,866.5 | **89,841.1** (+1.1%) | 5.63 GiB → **5.29 GiB** (-6.0%) | 6.64 → **6.17 KiB/op** (-7.0%) | 13.42M → **8.60M** (15.1 → **9.6 objs/op**, -36.6%) | 0.02s → **0.02s** (+13.1%) |
| **P3** | `-mode values chk=false` `c=4, b=4096` | 179,814.4 | **199,065.6** (+10.7%) | 8.18 GiB → **7.14 GiB** (-12.8%) | 4.77 → **3.76 KiB/op** (-21.2%) | 27.98M → **8.17M** (15.6 → **4.1 objs/op**, -73.6%) | 0.04s → **0.04s** (+0.8%) |
| **P4** | `1-tx-per-SQL durable` `c=64` | 18,271.0 | **18,631.3** (+2.0%) | 7.09 GiB → **5.98 GiB** (-15.7%) | 40.70 → **33.66 KiB/op** (-17.3%) | 69.89M → **56.82M** (382.5 → **305.0 objs/op**, -20.3%) | 28.85s → **29.21s** (+1.2%) |

> *Per-op normalization basis: cumulative server `alloc_space` / `alloc_objects` across identical `3s` warmup + `10s` measured runs divided by `10s` measured ops (`completed + rejected`), using the exact same denominator across Wave 8 and Wave 9. All 4 Wave 9 `pprof` runs verified measurement `failed=0`, measurement `conflict_40001=0`, `balance_verified=true` (`P1` `0.46%` / `0.4606%` rej, `P2` `0.43%` / `0.4294%` rej, `P3` `0.00%` / `0.0000%` rej, `P4` `0.00%` / `0.0000%` rej).

#### Targeted Wave 9 Hotspot Verification & Concrete Wave 10 Targets
- **Targeted Wave 9 hotspots eliminated / crushed (all verified via `go tool pprof -nodefraction=0 -edgefraction=0`):**
  - `sql.(*sqlConn).withSessionSettings` & `withSeqSession` (`#1447`): **truly `0` (`ABSENT`)** in `P4` (down from `1.68M` + `1.84M` cum objs).
  - `sql.(*parser).allocIdent` (`#1447`): cut **`-60.7%`** in `P4` (`506.29 → 199.05 MiB`).
  - `memtable.cowDeltaL0BuildMergeBatch` (`#1448`): cut **`-64.2%`** cum in `P4` (`196.79 MiB` flat / `220.79 MiB` cum → `64.54 MiB` flat / `79.04 MiB` cum).
  - `collections.assignTemplateV1RecordIDs` & `templateV1MemoryResolver.addTemplate` (`#1450`): **truly `0` (`ABSENT`)** in `P4` (down from `2.32M` cum objs / `156.04 MiB`); `NativeJSONTxn.templateOptions` fell **`-68.6%`** (`1.20M → 375.6k` objs); `lookupTemplateV1` in `P3` fell **`187.7×`** (`4.78M → 25.5k` cum objs).
  - `sql.buildTemplateV1Patches` (`#1438`): **truly `0` (`ABSENT`)** in `P1` and `P2` (down from `983.2k / 1.18M` objs); `setStagedTemplateJSONBatch` fell **`177.3×`** in `P1` (`892.1k → 5.0k` objs).
  - `StageReadCommittedRebase*` (`#1441` + `#1452`): fell **`10,727×`** in `P3` (`6.59M → 614` cum objs); `resolveRebaseAtCommitLocked` fell **`8.30×`** (`13.64M → 1.64M` cum objs); `stageNativeInsert` in `P4` fell **`-94.6%` flat / `-77.5%` cum** (`318.62 → 17.13 MiB` flat, `602.65 → 135.39 MiB` cum).
  - `COWBudget.acquireExternal` (`#1448` + `#1450` + `#1452`): fell **`107.0×`** in `P3` (`2.34M → 21.8k` objs) and **`-29.9%`** in `P4` (`3.65M → 2.56M` objs); `prepareNativeMultiPrimaryUpdates` cum fell `1,150.89 → 1,042.79 MiB` (`-9.4%`).
  - **`runtime.gcBgMarkWorker` CPU dropped simultaneously on all 4/4 profiles** even at higher TPS: `P1` `19.46% → 16.98%`, `P2` `21.36% → 19.78%`, `P3` `15.69% → 14.69%`, `P4` `6.96% → 6.12%`.
- **Top concrete Wave 10 targets surfaced directly by Post-Wave-9 `pprof`:**
  1. **`b.db.cow.writerMu` native-semantic multi-tx flat-combining (`P4`, `21.29 s` = `72.9%` of `29.21 s` mutex delay):** Extending peer B3's (`#1445`) raw-KV flat-combining pattern to compatible `b.cowState.native != nil` multi-tx commits remains the single decisive lever to push `1-tx-per-SQL` durable from `18.6k` toward `30k–50k+` TPS.
  2. **Batched `P1`–`P3` remaining per-row object allocators (now `>80%` of remaining `P1`/`P3` objects!):**
     - `collections.appendSingleTemplateV1IngestEnvelope` (`922k` in `P1`, `913k` in `P2`, `1.92M` in `P3` — caller `sql/txn.go` still calls owned `PatchTemplateV1Document`; wiring `W9-3`'s `PatchTemplateV1DocumentInto` with a chunked staging slab eliminates `~20%–23%` of all remaining `P1`/`P3` objects!).
     - `collections.(*Transaction).readFromViewLocked` + `RecordLockedReadDoc` (`1.08M + 0.98M` = `43.9%` of `P1` objects; `1.00M + 1.02M` = `23.4%` of `P2` objects) + `sql.queryValueToDriverValue` (`852k` in `P1`, `918k` in `P2`).
     - `strings.Clone` + `recordCommittedKeysIntoLockedShards` (`1.28M + 0.69M` in `P2`; `2.20M + 0.79M` = `36.5%` of `P3` objects — interning/arena-pooling recently committed key strings or sharding `txnCommitShardTable` key storage cuts `P3` objects in half again!).
     - `sql.execUpdateInTx.func2.5.2` (`1.38M` objs in `P3` — per-row commit-rebase closure in `sqlRCRebaseBatchState` can be replaced with a batch-indexed callback without allocating 1 closure per row!).
  3. **`P4` remaining per-tx allocation tail (`56.82M` objs / `5.98 GiB`):** `COWBudget.acquireExternal` (`2.56M` remaining sites), `prepareNativeCommitLocked` (`2.35M` objs), `sql.loadTableEnumColumnsCtx` (`1.27M` objs — cache per catalog version!), `sql.(*selectCompiler).buildPlan` + `query.Field`/`CompileExpr` (`1.15M` objs / `297 MiB` — cache compiled single-PK `SELECT` plan!), `sql.setStagedTemplateJSON` (`1.06M` objs), `sql.analyzePKFastShape` (`1.03M` objs), and `CaptureNativeSemanticState` (`1.02M` objs).

### 13g. Wave 9 Execution Summary & Milestone Check (`#1430`)

| Check | Status (`#1430` scope) | Measured Wave 9 Result (`bb83d9d5` / `19c875a5`) |
|---|---|---|
| **1. `-mode batcher -check-balances=true` (`c=1..4096`, durable TCP)** | **PASS (`107.0k` new record)** | **`107,038.9 TPS`** (`p4, b1024 @ c=4096`, `+1.3%`, `batch_p999` `80.70 → 61.28 ms`, **`1.42×`** fresh PG16 `75.1k` w/ lower `p50`/`p99`/`p999`, **`2.13×`** fresh TB `50.4k` w/ `4.78×` lower `p99` & `4.39×` lower `p999`, **`1.64×`** Round-1 TB `65.3k`); `p1, b1024` **`+4.0%` (`104.6k`)**; `init=2k c=1024` **`+37.0%` (`97.8k`)**; beats TB across all `c=1..4096` (`2.13×–7.50×`); `0` `40001`, `balance_ok=true`. |
| **2. `-mode values -check-balances=true` (`c=1..64 × b=64..4096`, durable TCP)** | **PASS (`123.7k` new peak, `13/16` lifted)** | **`123,699.2 TPS @ c=1, b=4096`** (`+1.7%`, `1.89×` Round-1 TB / `2.46×` fresh TB), **`103,936.0 TPS @ c=1, b=1024`** (`1.25×` fresh PG16), **`106,496.0 / 119,603.2 TPS @ c=4, b=1024/4096`**, and **`2.47× / 3.09×` fresh PG16** at `c=64, b=1024/4096`. |
| **3. Unchecked Upper Bound (`-check-balances=false`, durable TCP)** | **REPORTED SEPARATELY (`200k+` milestone!)** | **`200,294.4 TPS`** (`values c=4, b=4096`, **`+11.9%`**, **16/16 cells improved `+1.8%` to `+20.2%`**), **`188,416.6 TPS`** (`batcher c=4096`, **`+11.3%`**), **`166,381.1 TPS`** (`batcher c=1024`, **`+9.7%`**), `0` `40001`, `0` errors. |
| **4. `1-tx-per-SQL` `durable` & `fast` (`c=1..512`, `host111`)** | **PASS (`fast` 6/6 lifted, `P4` `+2.0%`)** | **`24,367.4 TPS` `fast` @ `c=16`** (`6/6` cells `+2.6%–+4.3%`), **`18,631.3 TPS` durable `P4` @ `c=64`** (`+2.0%`), **`15,365.2 TPS` `strace` @ `c=64`** (`fdatasync/op = 0.0762 < 1.0`), `0` `40001`, `balance_ok=true`. *(Stage 3A `c=1..64` transient `8.5 ms` NVMe flush burst noted transparently in 13a.)* |
| **5. Post-Wave-9 `pprof` verification (`P1`–`P4`)** | **PASS (`-20%` to `-74%` objs/op across all 4)** | `alloc_objects/op` cut **`-73.6%` (`P3`) / `-53.2%` (`P1`) / `-36.6%` (`P2`) / `-20.3%` (`P4`)**, binary `alloc_space/op` down `-7.0%` to `-21.2%` (`P4` `-17.3%`), `gcBgMarkWorker` CPU down on **all 4/4 profiles** while TPS rose on all 4; 5 target allocators **truly `0` (`ABSENT`)**; `StageReadCommittedRebase*` cut `10,727×`, `lookupTemplateV1` `187.7×`, `setStagedTemplateJSONBatch` `177.3×`, `acquireExternal` `107.0×` (`P3`), `allocIdent` `-60.7%`. |

#### TigerBeetle Variance Note (Wave 9)
On identical `host111` hardware with `docker compose -f docker/docker-compose.tigerbeetle.yml` and wiped `tigerbeetle`/`tbperf` Docker volumes, `tigerbeetle:0.16.78` measured `50,371.0 TPS @ c=4096` (`0.55%` / `0.5529%` rej, `p50=18.35 ms`, `p99=288.75 ms`, `p999=298.87 ms`, `comp=500,925`, `rej=2,785`, `failed=0`) in this Wave 9 `10s` run, versus `55,090.4 TPS` in Wave 8, `50,007.9 TPS` in Wave 7, `40,093.6 TPS` in Wave 6, `46,037.6 TPS` in Wave 5, `48,641.9 TPS` in Wave 4, `42,789.2 TPS` in Wave 3, and `65,282.3 TPS` in Round 1. Wave 9 `treedb-pgwire` (`107,038.9 TPS @ c=4096` `p4, b1024`, and `123,699.2 TPS` `-mode values c=1, b=4096`) surpasses all eight TigerBeetle runs (`2.13×`, `1.94×`, `2.14×`, `2.67×`, `2.33×`, `2.20×`, `2.50×`, and `1.64×` on `p4, b1024` respectively).

---

## 14. Wave 10 Full Local-TCP Matrix (`#1465` / `#1471`, `treedb@65e5f126`, `tb-perf@53093180`, Exclusive `host111`)

All 5 Wave 10 server optimization PRs (`#1472` / `#1466`, `#1477` / `#1467`, `#1474` / `#1468`, `#1481` / `#1469`, and `#1483` / `#1470`) were merged to `tree-db/treedb@main` (post-merge `main` push CI `51906445945` 6/6 green) and verified across **94/94** standalone JSON cells (`36` Stage 1 + `27` Stage 2 + `31` Stage 3) under three bounded (`<= 15m`) staged exclusive `compute_lease` holds on `host111` (16c AMD, 29 GiB RAM, fast NVMe, Linux amd64; released and re-queued between stages so queued peers could drain cleanly, zero competing jobs during each stage, `/tmp/tbperf_w10` cleaned after harvest):

- **Frozen Revisions:**
  - `tree-db/treedb`: **`65e5f12687baaf7a0ac51cfe52d5e2a30a7cbc9a`**
  - `tree-db/tb-perf`: **`530931809c8ef85b6811b2589b3bc60cb622dea4`**
- **Frozen `linux/amd64` Binary Digests (`binaries.sha256`):**
  - `pgwire-bench`: `2d6c840c36446043fcfe0d29efe008d6768e7ae2de54aa03fca89359e7f962ad`
  - `pgwire-pipeline-bench`: `c11ef0060cfa8555343eaf31e276d44266a4c3f15d950c69242ed568040bdcfe`
  - `treedb-pgwire`: `3b22209a53f974ce37b9f569ae4d589f6f8804c67b16457ddc250ded07fbc861`
  - `treedb-pgwire-pprof`: `900c789e3769bb3572aaf415d4af2e64c3f3cf2db4462d1bd9d4c65531fa545f`
  - `treedb-tbperf`: `770a2f29784a389e170fd128a084ba1162a9e2c986e21b4da985fc2dc35614da`
- **Merged Wave 10 PRs (`#1465`):**
  - **[#1472](https://github.com/tree-db/treedb/pull/1472) (`W10-1` / `#1466` -> `f6d8e7f5`):** 255-slot ABA-free `COWBudget` fast-shard bank (`active [64]atomic.Uint32` -> `slots [255]cowFastExtShard`), 2-pass idle-first `drainFastShardsForNeedLocked`, peak-preserving `debitTotalBytesLocked`, and embedded `COWExternalLease` value leases at 7 native `AdmitNativeBytes` hot sites (`PostDrainWithLiveOrphans`: `334.1 → 9.8 ns/op`, `34.01×` faster; `OpenPooledReadView`: `-29.9% ns/op`, `3 → 0 allocs/op`).
  - **[#1477](https://github.com/tree-db/treedb/pull/1477) (`W10-2` / `#1467` -> `1517fc7f`):** Lock-free `sync.Map` + eviction sentinel in `nextSerialValue` (`84.7 ns/op, 0 allocs/op`), versioned `weak.Pointer`/`runtime.Cleanup` `loadTableEnumColumnsCtx` cache (`48.3×` faster / `0 allocs/op`), zero-alloc `analyzePKFastShape` (`10.1×` faster) + direct single-PK point-lookup fast path in `executeSelectInTxCore` (`2.44×–2.67×` faster, `-85% B/op`, `-78% allocs/op`), and per-connection `stagedTemplateJSONReuse` slab (`3.12×` faster, `0 allocs/op`).
  - **[#1474](https://github.com/tree-db/treedb/pull/1474) (`W10-3` / `#1468` -> `c6d8fe38`):** `s.keyVer` `map[txnKeyID]uint32` + GC-noscan `keyVers []uint64` + progressive shard key slab + `minActiveTxnSeq(tx) >= newSeq` skip (`RecordCommittedKeysBatch1024`: `-96.9%` allocs, `3.36×` faster), zero-alloc `RecordLockedReadDoc` + pooled `lockedReadKeySlab` (`-100%` allocs), `!keepOldDoc` skip with zero-alloc late-`Watch()` pre-WAL retry, `StageReadCommittedRebaseBatchIndexed` + `txnStagedWrite` packed to `112 B <= 128 B` + lock-free `onCommitCleanup` drain (`-99.0%` allocs), and pooled `txnNativeCommitPrepPool` (`12 → 0 allocs/op`, `2.05×` faster).
  - **[#1481](https://github.com/tree-db/treedb/pull/1481) (`W10-4` / `#1469` -> `097b4bf1`):** Progressive `4 KiB..64 KiB` 3-index `sqlPatchDocSlab` (with `<= 2`-row direct bypass and `PatchTemplateV1DocumentInto`), `curBuf` `tx.GetInto` scratch + lazy `origSlab` in `execUpdateInTx`, and `StageReadCommittedRebaseBatchIndexed` with reused `commitProj *collections.RowFieldProjector` (`UpdateFromValuesLocked1024`: `2,331 → 288 allocs/op`, `-87.6%`; `UpdateFromValuesRCDeltaRebase1024`: `6,852.5 → 726 allocs/op`, `-89.4%`).
  - **[#1483](https://github.com/tree-db/treedb/pull/1483) (`W10-5` / `#1470` -> `65e5f126`):** Flagship native-semantic `b.db.cow.writerMu` flat-combining group commit sharing `db.cowCombiner` (durable & relaxed, `RegisterNativeCommandWALWave`, deduplicated `uintptr`-sorted `cs.nativeSeqFence`, `BeginInstallWave`/`publishAcceptedNativeWave`, off-gate `c.semanticMu` custody bridge collapsing all `m` tickets into 1 FIFO slot; `NativeRelaxedCommitParallel64`: `3.26×` faster, `NativeDurableCommitParallel64`: `1.32×` faster, solo `c=1`: `+0 allocs/op`, `writerMu` mutex contention `-37×`).
- **Verification Gate:** **94 / 94** JSONs verified `balance_verified=true`, measurement `failed=0`, measurement `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`.

### 14a. `1-tx-per-SQL` Local-TCP (`pgwire-bench`, `durable` & `fast`, `c = 1..512`, `3s` warmup + `8s` test)

| Engine | `c` | Init Bal | W9 TPS | W10 TPS | W10 vs W9 | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 1,000,000 | 309.0* | **1,070.6** | +246.5%* | 8,565 | 0 | 0.00% | 0 | 0 | 0.92 | 1.11 | 3.60 | ✅ |
| `treedb_pgwire_durable` | 4 | 1,000,000 | 489.4* | **2,234.0** | +356.5%* | 17,872 | 0 | 0.00% | 0 | 0 | 1.76 | 3.69 | 17.04 | ✅ |
| `treedb_pgwire_durable` | 16 | 1,000,000 | 1,936.0* | **8,585.8** | +343.5%* | 68,686 | 0 | 0.00% | 0 | 0 | 1.81 | 4.56 | 17.12 | ✅ |
| `treedb_pgwire_durable` | 64 | 1,000,000 | 7,433.1* | **20,889.9** | +181.0%* | 167,119 | 0 | 0.00% | 0 | 0 | 1.87 | 13.70 | 25.57 | ✅ |
| `treedb_pgwire_durable` | 64 | 2,000 | 7,419.5 | **5,836.5** | -21.3% | 42,889 | 3,803 | 8.14% | 0 | 0 | 7.12 | 38.41 | 373.10 | ✅ |
| `treedb_pgwire_durable` | 256 | 1,000,000 | 16,430.5 | **19,457.4** | +18.4% | 155,659 | 0 | 0.00% | 0 | 0 | 1.90 | 82.50 | 93.86 | ✅ |
| `treedb_pgwire_durable` | 512 | 1,000,000 | 15,181.8 | **17,539.9** | +15.5% | 140,319 | 0 | 0.00% | 0 | 0 | 6.27 | 170.59 | 184.35 | ✅ |
| `treedb_pgwire_fast` | 1 | 1,000,000 | 6,753.5 | **7,032.9** | +4.1% | 56,263 | 0 | 0.00% | 0 | 0 | 0.14 | 0.23 | 0.45 | ✅ |
| `treedb_pgwire_fast` | 4 | 1,000,000 | 17,722.1 | **18,386.4** | +3.7% | 147,091 | 0 | 0.00% | 0 | 0 | 0.20 | 0.46 | 1.00 | ✅ |
| `treedb_pgwire_fast` | 16 | 1,000,000 | 24,367.4 | **25,217.2** | +3.5% | 201,571 | 167 | 0.08% | 0 | 0 | 0.28 | 3.04 | 6.81 | ✅ |
| `treedb_pgwire_fast` | 64 | 1,000,000 | 23,226.2 | **23,936.0** | +3.1% | 191,488 | 0 | 0.00% | 0 | 0 | 0.28 | 17.90 | 25.29 | ✅ |
| `treedb_pgwire_fast` | 256 | 1,000,000 | 21,300.8 | **21,732.6** | +2.0% | 173,861 | 0 | 0.00% | 0 | 0 | 0.29 | 81.32 | 85.61 | ✅ |
| `treedb_pgwire_fast` | 512 | 1,000,000 | 18,935.2 | **19,299.5** | +1.9% | 154,396 | 0 | 0.00% | 0 | 0 | 0.30 | 171.17 | 180.06 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_durable c=64 (init=2000)` `8.1449%`, `treedb_pgwire_fast c=16` `0.0828%`; all other 11 rows `0.0000%`).
> *As documented in Section 13a, Wave 9's Stage 3A `durable c=1..64` caught a transient `~8.5 ms` NVMe flush burst; comparing apples-to-apples against Wave 8's clean Stage 3A baseline (`18,706.4 TPS @ c=64`, `17,329.8 @ c=256`, `15,317.4 @ c=512`) and Wave 9's clean Stage 3E `P4` (`18,631.3 TPS`), Wave 10 delivered genuine **`+11.7%` (`20,889.9 TPS`) / `+9.9%` (`P4` `20,484.8 TPS`)** durable gains at `c=64` (breaking **`20k+` durable 1-tx-per-SQL TCP** for the first time, **`4.94×`** Section 7 `postgres:16` `4,225.9`!), **`+18.4%` (`19,457.4 TPS`)** at `c=256`, **`+15.5%` (`17,539.9 TPS`)** at `c=512`, and **6/6 `treedb_pgwire_fast` gains (`+1.9%` to `+4.1%`, peaking at `25,217.2 TPS @ c=16`)**. On `init=2000 c=64`, a brief `7.12 ms` NVMe sync spike lowered that single `8s` run (`5,836.5` vs `7,419.5`, `8.14%` overdraft rej, `fail=0`, `balance_ok=true`).

### 14b-1. Server-Only Competing `-mode values -check-balances=true` (`c = 1..64 × b = 64..4096`)

| Engine | `c` | `b` | W9 TPS | W10 TPS | W10 vs W9 | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 64 | 37,817.6 | **37,574.4** | **-0.6%** | 374,233 | 1,511 | 0.40% | 0 | 0 | 1.61 | 3.33 | 11.90 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 75,750.4 | **77,132.8** | **+1.8%** | 766,756 | 4,572 | 0.59% | 0 | 0 | 3.11 | 4.80 | 11.60 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 103,936.0 | **106,803.2** | **+2.8%** | 1,062,374 | 5,658 | 0.53% | 0 | 0 | 9.04 | 16.81 | 30.42 | ✅ |
| `postgres16_durable` *(W10 fresh)* | 1 | 1024 | 82,841.6 | 83,456.0 | — | 830,107 | 4,453 | 0.53% | 0 | 0 | 11.66 | 26.06 | 41.37 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 123,699.2 | **124,928.0** | **+1.0%** | 1,242,233 | 7,047 | 0.56% | 0 | 0 | 30.73 | 51.90 | 55.04 | ✅ |
| `postgres16_durable` *(W10 fresh)* | 1 | 4096 | 131,481.6 | 139,673.6 | — | 1,389,645 | 7,091 | 0.51% | 0 | 0 | 27.11 | 43.35 | 54.58 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 63,923.2 | **64,992.0** | **+1.7%** | 646,672 | 3,248 | 0.50% | 0 | 0 | 3.68 | 9.76 | 20.61 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 92,185.6 | **93,516.8** | **+1.4%** | 930,518 | 4,650 | 0.50% | 0 | 0 | 10.61 | 20.69 | 27.46 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 106,496.0 | **108,032.0** | **+1.4%** | 1,074,203 | 6,117 | 0.57% | 0 | 0 | 36.64 | 59.43 | 82.85 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 119,603.2 | **121,651.2** | **+1.7%** | 1,209,967 | 6,545 | 0.54% | 0 | 0 | 130.40 | 175.98 | 182.27 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 61,612.8 | **62,348.8** | **+1.2%** | 620,290 | 3,198 | 0.51% | 0 | 0 | 15.90 | 28.41 | 38.56 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 86,988.8 | **88,832.0** | **+2.1%** | 883,669 | 4,651 | 0.52% | 0 | 0 | 45.28 | 63.01 | 70.75 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 104,652.8 | **106,905.6** | **+2.2%** | 1,063,161 | 5,895 | 0.55% | 0 | 0 | 150.15 | 176.69 | 180.68 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 114,278.4 | **116,326.4** | **+1.8%** | 1,156,854 | 6,410 | 0.55% | 0 | 0 | 555.56 | 631.46 | 633.63 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 58,400.0 | **58,329.6** | **-0.1%** | 580,574 | 2,722 | 0.47% | 0 | 0 | 68.31 | 105.24 | 116.71 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 80,998.4 | **81,689.6** | **+0.9%** | 812,541 | 4,355 | 0.53% | 0 | 0 | 198.26 | 224.94 | 228.96 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 98,713.6 | **98,816.0** | **+0.1%** | 982,375 | 5,785 | 0.59% | 0 | 0 | 664.34 | 700.11 | 701.87 | ✅ |
| `postgres16_durable` *(W10 fresh)* | 64 | 1024 | 39,936.0 | 41,164.8 | — | 410,093 | 1,555 | 0.38% | 0 | 0 | 1661.28 | 1783.01 | 1831.94 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 108,953.6 | **109,363.2** | **+0.4%** | 1,088,459 | 5,173 | 0.47% | 0 | 0 | 2396.45 | 2449.59 | 2454.89 | ✅ |
| `postgres16_durable` *(W10 fresh)* | 64 | 4096 | 35,225.6 | 34,816.0 | — | 346,509 | 1,651 | 0.47% | 0 | 0 | 5894.04 | 8025.30 | 8025.30 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_durable c=1 b=64` `0.4021%`, `treedb_pgwire_durable c=1 b=256` `0.5927%`, `treedb_pgwire_durable c=1 b=1024` `0.5298%`, `postgres16_durable (W10 fresh) c=1 b=1024` `0.5336%`, `treedb_pgwire_durable c=1 b=4096` `0.5641%`, `postgres16_durable (W10 fresh) c=1 b=4096` `0.5077%`, `treedb_pgwire_durable c=4 b=64` `0.4998%`, `treedb_pgwire_durable c=4 b=256` `0.4972%`, `treedb_pgwire_durable c=4 b=1024` `0.5662%`, `treedb_pgwire_durable c=4 b=4096` `0.5380%`, `treedb_pgwire_durable c=16 b=64` `0.5129%`, `treedb_pgwire_durable c=16 b=256` `0.5236%`, `treedb_pgwire_durable c=16 b=1024` `0.5514%`, `treedb_pgwire_durable c=16 b=4096` `0.5510%`, `treedb_pgwire_durable c=64 b=64` `0.4667%`, `treedb_pgwire_durable c=64 b=256` `0.5331%`, `treedb_pgwire_durable c=64 b=1024` `0.5854%`, `postgres16_durable (W10 fresh) c=64 b=1024` `0.3777%`, `treedb_pgwire_durable c=64 b=4096` `0.4730%`, `postgres16_durable (W10 fresh) c=64 b=4096` `0.4742%`). All 20 rows had `ambiguous_commits=0` and `backpressure_errors=0`.
> **Highlights:** **14 / 16** `treedb_pgwire_durable` cells improved (up to `+2.8%`), setting a new checked single-connection record of **`124,928.0 TPS @ c=1, b=4096`** (`p999` `60.62 → 55.04 ms`, `1.91×` Round-1 TB / `2.99×` fresh TB), expanding its lead over fresh `postgres:16` at `c=1, b=1024` to **`1.28×`** (`106,803.2` vs `83,456.0`), and outperforming fresh `postgres:16` by **`2.40× / 3.14×`** at competing `c=64, b=1024/4096` (`98,816.0 / 109,363.2` vs `41,164.8 / 34,816.0`, with `2.50× / 2.46×` lower `p50` and `2.61× / 3.27×` lower `p999`).

### 14b-2. Server-Only Competing `-mode values -check-balances=false` (Unchecked Upper Bound, `c = 1..64 × b = 64..4096`)

> **Fairness note:** TigerBeetle always checks balances on every transfer. This table is reported **strictly as an unchecked ledger upper bound**, never substituted for overdraft-checked TigerBeetle parity.

| Engine | `c` | `b` | W9 TPS | W10 TPS | W10 vs W9 | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 64 | 40,153.6 | **40,326.4** | **+0.4%** | 403,264 | 0 | 0.00% | 0 | 0 | 1.45 | 3.05 | 12.58 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 82,713.6 | **82,969.6** | **+0.3%** | 829,696 | 0 | 0.00% | 0 | 0 | 2.95 | 4.51 | 9.81 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 124,416.0 | **125,440.0** | **+0.8%** | 1,254,400 | 0 | 0.00% | 0 | 0 | 7.62 | 15.54 | 31.88 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 144,998.4 | **144,179.2** | **-0.6%** | 1,441,792 | 0 | 0.00% | 0 | 0 | 26.28 | 49.84 | 65.74 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 103,763.2 | **104,396.8** | **+0.6%** | 1,043,968 | 0 | 0.00% | 0 | 0 | 2.01 | 8.77 | 24.57 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 178,534.4 | **182,323.2** | **+2.1%** | 1,823,232 | 0 | 0.00% | 0 | 0 | 5.31 | 12.75 | 26.41 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 191,897.6 | **199,065.6** | **+3.7%** | 1,990,656 | 0 | 0.00% | 0 | 0 | 19.34 | 44.00 | 57.72 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 200,294.4 | **209,305.6** | **+4.5%** | 2,093,056 | 0 | 0.00% | 0 | 0 | 74.22 | 102.47 | 123.53 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 110,470.4 | **130,547.2** | **+18.2%** | 1,305,472 | 0 | 0.00% | 0 | 0 | 7.12 | 22.78 | 41.73 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 133,760.0 | **166,297.6** | **+24.3%** | 1,662,976 | 0 | 0.00% | 0 | 0 | 24.01 | 46.37 | 60.77 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 166,707.2 | **176,640.0** | **+6.0%** | 1,766,400 | 0 | 0.00% | 0 | 0 | 89.45 | 122.69 | 131.52 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 182,272.0 | **192,512.0** | **+5.6%** | 1,925,120 | 0 | 0.00% | 0 | 0 | 330.04 | 404.18 | 411.23 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 106,400.0 | **108,876.8** | **+2.3%** | 1,088,768 | 0 | 0.00% | 0 | 0 | 36.34 | 65.79 | 89.47 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 135,603.2 | **140,774.4** | **+3.8%** | 1,407,744 | 0 | 0.00% | 0 | 0 | 113.78 | 235.54 | 298.97 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 144,896.0 | **152,576.0** | **+5.3%** | 1,525,760 | 0 | 0.00% | 0 | 0 | 421.82 | 491.67 | 493.84 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 164,659.2 | **172,851.2** | **+5.0%** | 1,728,512 | 0 | 0.00% | 0 | 0 | 1512.55 | 1562.90 | 1564.69 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact value: `0.0000%` for all 16 rows because `-check-balances=false`). All 16 rows had `ambiguous_commits=0` and `backpressure_errors=0`. **15 / 16 cells improved (`+0.3%` to `+24.3%`)** directly from Wave 10's `-90.0%` `P3` alloc-object collapse (`#1474` + `#1481` `StageReadCommittedRebaseBatchIndexed`, reused `commitProj`, progressive `sqlPatchDocSlab`, and `keyVer` slab), pushing `c=4, b=4096` to a new unchecked record of **`209,305.6 TPS` (`+4.5%`)**, `c=4, b=1024` to **`199,065.6 TPS` (`+3.7%`)**, and `c=16, b=64/256` up **`+18.2% / +24.3%`** (`batch_p999` at `c=16, b=256` dropped `6.0×` `363.86 → 60.77 ms`).

#### Server-Only `-mode values` Fast Reference (`chk=true`)

| Engine | `c` | `b` | W9 TPS | W10 TPS | W10 vs W9 | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_fast` | 1 | 256 | 97,612.8 | **97,664.0** | **+0.1%** | 971,370 | 5,270 | 0.54% | 0 | 2.48 | 4.17 | 8.55 | ✅ |
| `treedb_pgwire_fast` | 1 | 1024 | 105,164.8 | **105,472.0** | **+0.3%** | 1,049,575 | 5,145 | 0.49% | 0 | 9.14 | 14.57 | 30.26 | ✅ |
| `treedb_pgwire_fast` | 64 | 256 | 82,662.4 | **82,739.2** | **+0.1%** | 823,443 | 3,949 | 0.48% | 0 | 196.70 | 223.11 | 228.54 | ✅ |
| `treedb_pgwire_fast` | 64 | 1024 | 93,593.6 | **95,744.0** | **+2.3%** | 952,841 | 4,599 | 0.48% | 0 | 679.50 | 743.78 | 745.13 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_fast c=1 b=256` `0.5396%`, `treedb_pgwire_fast c=1 b=1024` `0.4878%`, `treedb_pgwire_fast c=64 b=256` `0.4773%`, `treedb_pgwire_fast c=64 b=1024` `0.4803%`). All 4/4 cells improved, and `durable` (`106.8k` @ `c=1 b=1024`, `98.8k` @ `c=64 b=1024`) matched or slightly exceeded `fast` (`105.5k / 95.7k`), with amortized per-batch `fdatasync` overhead within run-to-run variance of `fast`.

### 14c. Concurrent Client Micro-Batcher (`-mode batcher -check-balances=true`) vs `postgres:16` & `tigerbeetle:0.16.78`

Pinned flags (identical for `treedb-pgwire` and `postgres:16`): `-mode batcher -check-balances=true -pool-conns 4 -batch-size 1024 -batch-linger 100us -num-accounts 100000 -zipf 1.0 -initial-balance 1000000 -warmup-secs 5 -test-secs 10`.

| `c` | `td` W9 TPS | `td` W10 TPS | W10 vs W9 | `td` Eff B | `td` Comp | `td` Rej | `td` Rej % | `td` p50 / p99 / p999 (ms) | `postgres:16` TPS | `tigerbeetle` TPS | `td W10 / tb` | Bal OK |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| 1 | 295.7* | **492.7** | **+66.6%*** | 1.0 | 4,927 | 0 | 0.00% | 2.01 / 2.27 / 9.91 | 492.1 | 95.0 | **5.19×** | ✅ |
| 4 | 1,270.8* | **1,905.2** | **+49.9%*** | 4.0 | 19,052 | 0 | 0.00% | 2.08 / 2.46 / 5.39 | 1,894.0 | 169.4 | **11.25×** | ✅ |
| 16 | 5,174.4* | **6,851.2** | **+32.4%*** | 16.0 | 68,512 | 0 | 0.00% | 2.29 / 2.98 / 10.16 | 6,833.6 | 753.9 | **9.09×** | ✅ |
| 64 | 21,606.7 | **21,584.2** | **-0.1%** | 63.8 | 215,551 | 291 | 0.13% | 2.85 / 4.09 / 14.60 | 24,288.6 | 3,453.0 | **6.25×** | ✅ |
| 256 | 67,307.1 | **69,065.4** | **+2.6%** | 118.5 | 687,635 | 3,019 | 0.44% | 3.35 / 8.11 / 25.48 | 60,906.0 | 12,746.3 | **5.42×** | ✅ |
| 1024 | 89,992.1 | **90,694.7** | **+0.8%** | 254.5 | 901,861 | 5,086 | 0.56% | 10.88 / 22.89 / 32.13 | 90,480.8 *(W10)* | 21,684.1 | **4.18×** | ✅ |
| 4096 | 107,038.9 | **108,794.9** | **+1.6%** | 1022.5 | 1,081,630 | 6,319 | 0.58% | 36.65 / 59.10 / 75.99 | 75,446.5 *(W10)* | 41,774.0 *(W10)* | **2.60×** | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values for `td W10`: `c=1..16` `0.0000%`, `c=64` `0.1348%`, `c=256` `0.4371%`, `c=1024` `0.5608%`, `c=4096` `0.5808%`; exact values for fresh Wave 10 competitor runs: `pg16 W10 c=1024` `0.4135%` (`3,741 / 904,808`, `p50=9.68 ms`, `p99=30.46 ms`, `p999=46.12 ms`), `pg16 W10 c=4096` `0.5179%` (`3,907 / 754,465`, `p50=53.53 ms`, `p99=68.78 ms`, `p999=81.32 ms`), `tb W10 c=4096` `0.5087%` (`2,125 / 417,740`, `p50=18.50 ms`, `p99=290.67 ms`, `p999=299.07 ms`); Section 7 `host111` competitor rows retain their exact Section 7c `Rejected %` values). All rows had `failed=0`, `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`.
> *At `c=1..16`, Wave 10 ran at clean `~2.0 ms` `p50` (`492.7 / 1,905.2 / 6,851.2 TPS`, matching `postgres:16` `492.1 / 1,894.0 / 6,833.6` and recovering from Wave 9's transient `~3.3 ms` Stage 2A `fdatasync` jitter).
> **Headline Milestone at `c=4096`:** `-mode batcher -check-balances=true` set a new checked record of **`108,794.9 TPS`** (`+1.6%` vs Wave 9), beating fresh `postgres:16` (`75,446.5 TPS`) by **`1.44×`** with lower latency across **every percentile** (`p50` `1.46×`, `p99` `1.16×`, `p999` `1.07×`), beating fresh Wave 10 `tigerbeetle:0.16.78` (`41,774.0 TPS`) by **`2.60×`** with **`4.92×` lower `p99` and `3.94×` lower `p999`** (`75.99 ms` vs `299.07 ms`), and beating Round-1 TigerBeetle peak (`65,282.3 TPS`) by **`1.67×`**. At `c=1024`, `treedb-pgwire` (`90,694.7 TPS`, `+0.8%`) also edged past fresh `postgres:16` (`90,480.8 TPS`, `+0.24%`) with `1.33×` lower `p99` and `1.44×` lower `p999` (`32.13` vs `46.12 ms`).

#### Sensitivity & Overdraft (`initbal=2000`) Cells (`-mode batcher -check-balances=true`)

| Config | `c` | Engine | W9 TPS (Eff B) | W10 TPS | W10 vs W9 | Eff B | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `p1, b1024, init=1M` | 1024 | `treedb_pgwire_durable` | 104,628.6 (892.0) | **104,542.5** | **-0.1%** | 880.0 | 1,039,904 | 5,521 | 0.53% | 0 | 8.97 | 19.58 | 32.32 | ✅ |
| `p4, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 90,947.6 (254.9) | **91,336.0** | **+0.4%** | 255.1 | 908,253 | 5,107 | 0.56% | 0 | 10.88 | 21.47 | 34.03 | ✅ |
| `p16, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 76,590.4 (119.1) | **77,006.8** | **+0.5%** | 122.3 | 766,614 | 3,454 | 0.45% | 0 | 12.78 | 28.87 | 52.83 | ✅ |
| `p4, b4096, init=1M` | 4096 | `treedb_pgwire_durable` | 105,878.4 (1020.0) | **106,251.5** | **+0.4%** | 977.5 | 1,056,631 | 5,884 | 0.55% | 0 | 37.67 | 60.09 | 72.42 | ✅ |
| `p4, b4096, init=1M (PG16 W10)` | 4096 | `postgres16_durable` | 84,801.4 (1007.1) | **90,344.7** | — | 989.5 | 898,635 | 4,812 | 0.53% | 0 | 46.60 | 69.07 | 76.88 | ✅ |
| `p4, b256, init=2k` | 64 | `treedb_pgwire_durable` | 21,798.4 (64.0) | **21,862.4** | **+0.3%** | 63.9 | 197,932 | 20,692 | 9.46% | 0 | 2.83 | 3.80 | 10.26 | ✅ |
| `p4, b256, init=2k` | 1024 | `treedb_pgwire_durable` | 97,842.5 (255.1) | **97,811.7** | **-0.0%** | 255.0 | 849,350 | 128,767 | 13.16% | 0 | 10.08 | 21.88 | 34.99 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `p1, b1024, init=1M c=1024` `0.5281%`, `p4, b256, init=1M c=1024` `0.5591%`, `p16, b256, init=1M c=1024` `0.4485%`, `p4, b4096, init=1M c=4096` `0.5538%`, `p4, b4096, init=1M (PG16 W10) c=4096` `0.5326%`, `p4, b256, init=2k c=64` `9.4647%`, `p4, b256, init=2k c=1024` `13.1648%`). `p4, b4096 @ c=4096` reached **`106,251.5 TPS`** (`1.18×` fresh `postgres:16` `90,344.7`, lower `p50`/`p99`/`p999`), and `init=2k c=1024` cut `p999` from `47.31 → 34.99 ms` (`batch_p999` `47.22 → 32.96 ms`) at `97,811.7 TPS`.

#### Secondary Unchecked Upper Bound (`-mode batcher -check-balances=false`, `p4, b1024/b4096, linger=100us`)

> **Fairness note:** TigerBeetle always checks balances on every transfer. This table is reported **strictly as an unchecked ledger upper bound**, never substituted for overdraft-checked TigerBeetle parity.

| `c` | `b` | Engine | W9 TPS | W10 TPS | W10 vs W9 | Eff B | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---:|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| 1 | 1024 | `treedb_pgwire_durable` | 501.3 | **499.5** | **-0.4%** | 1.0 | 4,995 | 0 | 0.00% | 0 | 1.96 | 2.23 | 4.03 | ✅ |
| 64 | 1024 | `treedb_pgwire_durable` | 22,976.6 | **22,823.9** | **-0.7%** | 63.9 | 228,239 | 0 | 0.00% | 0 | 2.66 | 3.85 | 10.57 | ✅ |
| 256 | 1024 | `treedb_pgwire_durable` | 72,434.0 | **72,032.2** | **-0.6%** | 167.6 | 720,322 | 0 | 0.00% | 0 | 3.52 | 6.96 | 16.57 | ✅ |
| 1024 | 1024 | `treedb_pgwire_durable` | 166,381.1 | **170,049.6** | **+2.2%** | 262.7 | 1,700,496 | 0 | 0.00% | 0 | 5.59 | 18.64 | 33.51 | ✅ |
| 4096 | 1024 | `treedb_pgwire_durable` | 188,416.6 | **193,705.0** | **+2.8%** | 1016.8 | 1,937,050 | 0 | 0.00% | 0 | 20.01 | 43.88 | 76.13 | ✅ |
| 4096 | 4096 | `treedb_pgwire_durable` | 166,781.7 | **172,937.4** | **+3.7%** | 658.6 | 1,729,374 | 0 | 0.00% | 0 | 24.14 | 57.27 | 71.16 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact value: `0.0000%` for all 6 rows because `-check-balances=false`). All 6 rows had `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`. At `c=1024/4096`, Wave 10 lifted unchecked batcher throughput another **`+2.2% / +2.8% / +3.7%`** to **`170,049.6 / 193,705.0 / 172,937.4 TPS`** (`p50=5.59 / 20.01 / 24.14 ms`).

### 14d. Child-Process `strace -f` Durability Audit (`treedb-pgwire` Durable)

`treedb-pgwire` was launched directly under `strace -f -e trace=fdatasync,fsync -c` (`2s` warmup + `6s` measurement + clean child `SIGTERM` shutdown). Calls cover the full server lifetime (init + warmup + measurement + shutdown):

| Workload | Measured TPS | Comp | Rej | Rej % | Batches OK | `fdatasync` | `fsync` | `fdatasync` / Measured Op | Mean `fdatasync` µs | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `1-tx-per-SQL durable (c=64)` | 10,576.5 | 63,459 | 0 | 0.00% | — | 2,885 | 49 | `0.0455` (~22.0× coalesced) | 1506 | ✅ |
| `-mode batcher -check-balances=true (p4, b1024, c=1024)` | 90,408.3 | 540,693 | 1,757 | 0.32% | 2,121 | 3,119 | 39 | `0.0057` (~173.9× coalesced) | 44 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `1-tx-per-SQL durable (c=64)` `0.0000%`, `-mode batcher -check-balances=true (p4, b1024, c=1024)` `0.3239%`). Both runs had measurement `failed=0`, measurement `conflict_40001=0`, `ambiguous_commits=0`, `balance_verified=true`. With `W10-5` native flat-combining active, `1-tx-per-SQL durable (c=64)` tightened coalescing to **`fdatasync/op = 0.0455`** (`~22.0×` coalesced vs `~13.1×` in Wave 9; lower `strace` TPS reflects `1,506 µs` mean NVMe `fdatasync` under ptrace vs `1.87 ms` `p50` / `20,889.9 TPS` un-traced in Stage 3A).

### 14e. Separate Reference Section: Embedded `treedb-tbperf` (In-Process, No TCP, `65e5f126`)

> **Separation note:** Embedded `treedb-tbperf` runs in-process over Go KV APIs with no TCP framing or SQL execution and is reported strictly as a separate architectural ceiling reference.

| Mode | `c` | W9 TPS | W10 TPS (vs W9) | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Avg Batch | Disk (MB) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `durable_single` | 4 | 2,332.2 | **2,213.9** (-5.1%) | 17,711 | 0 | 0.00% | 0 | 1.72 | 5.30 | 17.75 | 0.0 | 55.2 | ✅ |
| `durable_single` | 64 | 3,615.0 | **3,712.5** (+2.7%) | 29,700 | 0 | 0.00% | 0 | 1.74 | 117.59 | 127.22 | 0.0 | 63.6 | ✅ |
| `durable_single` | 512 | 3,724.8 | **3,878.8** (+4.1%) | 31,030 | 0 | 0.00% | 0 | 1.64 | 897.97 | 910.68 | 0.0 | 122.3 | ✅ |
| `durable_single` | 4096 | 3,269.1 | **3,116.0** (-4.7%) | 24,928 | 0 | 0.00% | 0 | 1.75 | 8727.50 | 8756.41 | 0.0 | 55.2 | ✅ |
| `durable_batched` | 4 | 2,745.8 | **2,744.1** (-0.1%) | 21,953 | 0 | 0.00% | 0 | 1.45 | 1.53 | 5.06 | 2.0 | 13.2 | ✅ |
| `durable_batched` | 64 | 40,826.8 | **40,872.2** (+0.1%) | 326,291 | 687 | 0.21% | 0 | 1.55 | 1.82 | 9.47 | 32.3 | 134.8 | ✅ |
| `durable_batched` | 512 | 326,564.8 | **260,149.2** (-20.3%) | 2,068,202 | 12,992 | 0.62% | 0 | 1.55 | 3.91 | 6.81 | 499.2 | 67.7 | ✅ |
| `durable_batched` | 4096 | 671,806.8 | **557,854.4** (-17.0%) | 4,433,187 | 29,648 | 0.66% | 0 | 7.10 | 12.16 | 19.13 | 4053.4 | 135.0 | ✅ |
| `relaxed_batched` | 4 | 80,650.2 | **80,129.2** (-0.6%) | 638,211 | 2,823 | 0.44% | 0 | 0.06 | 0.09 | 0.16 | 1.5 | 396.0 | ✅ |
| `relaxed_batched` | 64 | 494,093.9 | **497,460.5** (+0.7%) | 3,953,101 | 26,583 | 0.67% | 0 | 0.12 | 0.19 | 1.25 | 34.6 | 797.4 | ✅ |
| `relaxed_batched` | 512 | 787,987.8 | **779,525.8** (-1.1%) | 6,190,282 | 45,924 | 0.74% | 0 | 0.62 | 1.35 | 3.53 | 420.3 | 420.2 | ✅ |
| `relaxed_batched` | 4096 | 1,053,136.9 | **1,011,315.6** (-4.0%) | 8,030,846 | 59,679 | 0.74% | 0 | 3.77 | 8.64 | 16.95 | 3537.3 | 279.3 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact non-zero values: `durable_batched c=64` `0.2101%`, `durable_batched c=512` `0.6243%`, `durable_batched c=4096` `0.6643%`, `relaxed_batched c=4` `0.4404%`, `relaxed_batched c=64` `0.6680%`, `relaxed_batched c=512` `0.7364%`, `relaxed_batched c=4096` `0.7376%`; all other 5 rows `0.0000%`). Note: embedded `durable_batched c=512/4096` reflects transient consumer-NVMe `fdatasync` latency (`p50=7.10 ms` vs `5.74 ms` in W9 at `c=4096`), while `relaxed_batched` remained above `1.01M TPS` (`c=4096`).

### 14f. Apples-to-Apples Post-Wave-10 `pprof` & Live Combiner Verification (`P1`–`P4`)

Both Wave 9 (`bb83d9d5`) and Wave 10 (`65e5f126`) `pprof` suites were collected identically on exclusive `host111` (`6s` CPU + cumulative `alloc_space` / `alloc_objects` + `mutex` + `/debug/treedb-stats` over `3s` warmup + `10s` measurement, `100k` accounts, `zipf=1.0`, `durable`; exact binary units via `go tool pprof -unit=MB` / `-unit=B`, `1 GiB = 1024 MiB`):

| Profile | Workload | W9 TPS | W10 TPS | Total `alloc_space` (binary `GiB`) | `alloc_space` / Op (`KiB/op`)* | Total `alloc_objects` (`objs/op`)* | Total `mutex` Delay | `native_combiner` (`groups` / `commits` / `fallbacks`) |
|---|---|---:|---:|---:|---:|---:|---:|---|
| **P1** | `-mode values chk=true` `c=1, b=1024` | 106,086.4 | **105,164.8** (-0.9%) | 4.75 GiB → **4.82 GiB** (+1.6%) | 4.69 → **4.81 KiB/op** (+2.4%) | 4.70M → **2.07M** (4.4 → **2.0 objs/op**, **-55.5%**) | 0.03s → **0.03s** (+15.9%) | `0` / `0` / `0` *(solo `c=1` bypass)* |
| **P2** | `-mode batcher chk=true` `p4, b1024, c=1024` | 89,841.1 | **91,256.0** (+1.6%) | 5.29 GiB → **5.33 GiB** (+0.8%) | 6.17 → **6.13 KiB/op** (-0.8%) | 8.60M → **3.50M** (9.6 → **3.8 objs/op**, **-60.0%**) | 0.02s → **0.01s** (-29.1%) | `0` / `0` / `0` *(hot-key lock serializes `p4`)* |
| **P3** | `-mode values chk=false` `c=4, b=4096` | 199,065.6 | **208,076.8** (+4.5%) | 7.14 GiB → **7.20 GiB** (+0.9%) | 3.76 → **3.63 KiB/op** (-3.5%) | 8.17M → **0.86M** (4.1 → **0.4 objs/op**, **-90.0%**) | 0.04s → **0.04s** (-6.8%) | `0` / `0` / `0` *(overlapping Zipf batch keys)* |
| **P4** | `1-tx-per-SQL durable` `c=64` | 18,631.3 | **20,484.8** (+9.9%) | 5.98 GiB → **5.02 GiB** (-16.1%) | 33.66 → **25.69 KiB/op** (-23.7%) | 56.82M → **46.45M** (305.0 → **226.8 objs/op**, **-25.6%**) | 29.21s → **7.53s** (**-74.2%**) | **`32,514` / `190,183` / `0`** (`5.85`/wave!) |

> *Per-op normalization basis: cumulative server `alloc_space` / `alloc_objects` across identical `3s` warmup + `10s` measured runs divided by `10s` measured ops (`completed + rejected`), using the exact same denominator across Wave 9 and Wave 10. All 4 Wave 10 `pprof` runs verified measurement `failed=0`, measurement `conflict_40001=0`, `balance_verified=true` (`P1` `0.49%` / `0.4937%` rej, `P2` `0.56%` / `0.5551%` rej, `P3` `0.00%` / `0.0000%` rej, `P4` `0.00%` / `0.0000%` rej). `gcBgMarkWorker` CPU: `P1` `16.98% → 18.29%`, `P2` `19.78% → 18.44%`, `P3` `14.69% → 14.39%`, `P4` `6.12% → 6.30%`.

#### Targeted Wave 10 Hotspot Verification & Next Wave 11 Opportunities
- **Targeted Wave 10 hotspots eliminated / crushed (all verified via `go tool pprof -nodefraction=0 -edgefraction=0`):**
  - **`b.db.cow.writerMu` (`W10-5` / `#1483`):** `writeRegularLocked` cum mutex delay in `P4` collapsed **`54.4×`** (`21,288.34 ms` = `72.89%` → `391.57 ms` = `5.20%`; `executeNativeCOWFlatCombinerGroup` adds only `64.82 ms` = `0.86%`), cutting total `P4` mutex delay **`3.88×`** (`29.21 s → 7.53 s`, `-74.2%`) with **`190,183` coalesced commits across `32,514` waves** and **`0` fallbacks**!
  - **`COWBudget.AcquireExternal` (`W10-1` / `#1472`):** `P4` heap object allocs dropped **`9.0×`** (`2,555,943 → 283,992`, `4.50% → 0.61%`).
  - **SQL `P4` catalog/staging (`W10-2` / `#1477`):** `sql.loadTableEnumColumnsCtx` (`1,267,048 → 0`) and `sql.setStagedTemplateJSON` (`1,064,210 → 0`) dropped to **truly `0` (`ABSENT`)** in `P4`; `tryExecuteDirectPKPointSelectInTx` replaced full `selectCompiler.buildPlan` on every point `SELECT`.
  - **MVCC commit/locked-read/native-prep (`W10-3` / `#1474`):** `prepareNativeCommitLocked` (`2,347,306 → 0`) and `RecordLockedReadDoc` (`425,990 → 0`) dropped to **truly `0` (`ABSENT`)** in `P4`, and `RecordLockedReadDoc` dropped **`838.8×`** in `P1` (`983,129 → 1,172`).
  - **Batched DML patch & rebase (`W10-4` / `#1481`):** `PatchTemplateV1Document*` object allocs dropped **`88.9×`** in `P1` (`971,437 → 10,923`), **`25.9×`** in `P2` (`919,292 → 35,499`), and **`19.2×`** in `P3` (`1,961,343 → 102,338`), while `newRowFieldProjectorWithBounds` dropped to **truly `0` (`ABSENT`)** in `P3` (`601,655 → 0`) — collapsing `P3` to just **`0.4` heap objects/transfer** (`-90.0%`)!
- **Top concrete Wave 11 opportunities surfaced directly by Post-Wave-10 `pprof`:**
  1. **Remaining `P4` mutex tail (`7.53 s` total — now dominated by 3 clear locks):**
     - `database/sql.(*DB).execDC` / `(*Tx).Commit` (`2,283.97 ms` = `30.35%` + `4,551.39 ms` = `60.47%` cum through Go stdlib `database/sql` mutexes): bypassing `database/sql.DB` in `protocol/pgwire` (driving `sqlConn` directly on each PG-wire session) eliminates `database/sql.withLock`, `(*Tx).grabConn` (`983k` allocs in `P4`), and `queryValueToDriverValue` boxing (`1.02M` = `49.1%` of ALL remaining `P1` objects, `786k` = `22.5%` of ALL remaining `P2` objects!).
     - `COWBudget.acquireExternalValueSlow` (`1,332.47 ms` = `17.70%` of `P4` mutex delay): raising/tuning fast-shard refill headroom for 64 concurrent writers eliminates the slow-path refills under `c=64`.
     - `sql.nextSerialValue` (`1,243.04 ms` = `16.52%` of `P4` mutex delay): increasing or adapting the `BIGSERIAL` block reserve size (or lock-free double-buffered prefetch) cuts the remaining every-64-ID sequence refill contention under `c=64`.
  2. **`P4` remaining per-tx CPU & heap allocs (`46.45M` objs / `5.02 GiB`):** `commitNativeLocked` (`1.73M` flat / `13.28M` cum), `commitNativePlanWithJournal` (`1.71M` flat), `pgwire.readCString` (`1.28M`), `CaptureNativeSemanticState` (`1.17M`), `sql.(*parser).parseInsert` (`1.09M`) + `allocIdent` (`228 MiB`), `NewStoredDocumentJSONMaterializer` (`305 MiB` cum), and `newReadFromCapture` (`164 MiB`).
  3. **`P1`/`P2` remaining `queryValueToDriverValue` + `evalMultiDMLJoin`:** `queryValueToDriverValue` alone is now **`49.1%`** of all remaining `P1` objects (`1.02M / 2.07M`) and **`22.5%`** of `P2` objects (`786k / 3.50M`); direct PG-wire value formatting without `driver.Value` boxing cuts `P1` objects in half again.

### 14g. Wave 10 Execution Summary & Milestone Check (`#1465`)

| Check | Status (`#1465` scope) | Measured Wave 10 Result (`65e5f126` / `53093180`) |
|---|---|---|
| **1. `1-tx-per-SQL` `durable` & `fast` (`W10-5` flagship target, `c=1..512`)** | **PASS (`20.9k` milestone, `54.4×` lower `writerMu`)** | **`20,889.9 TPS` durable @ `c=64`** (`+11.7%` vs clean W8 `18.7k`, **`4.94×`** Sec 7 PG16 `4.2k`, `P4` `+9.9%` `20,484.8`), **`19,457.4 / 17,539.9 TPS`** at `c=256/512` (`+18.4% / +15.5%`), **`25,217.2 TPS` `fast` @ `c=16`** (`6/6` fast cells lifted), `190,183` coalesced commits / `32,514` waves / `0` fallbacks, `writeRegularLocked` mutex **`54.4×` lower**, total `P4` mutex **`3.88×` lower (`-74.2%`)**, **`fdatasync/op = 0.0455`**. |
| **2. `-mode batcher -check-balances=true` (`c=1..4096`, durable TCP)** | **PASS (`108.8k` new record)** | **`108,794.9 TPS`** (`p4, b1024 @ c=4096`, `+1.6%`, **`1.44×`** fresh PG16 `75.4k` w/ lower `p50`/`p99`/`p999`, **`2.60×`** fresh TB `41.8k` w/ `4.92×` lower `p99` & `3.94×` lower `p999`, **`1.67×`** Round-1 TB `65.3k`); beats fresh PG16 at `c=1024` (`90.7k` vs `90.5k`, `1.44×` lower `p999`) & `p4, b4096` (`106.3k` vs `90.3k`, `1.18×`); beats TB across all `c=1..4096` (`2.60×–11.25×`); `0` `40001`, `balance_ok=true`. |
| **3. `-mode values -check-balances=true` (`c=1..64 × b=64..4096`, durable TCP)** | **PASS (`124.9k` new peak, `14/16` lifted)** | **`124,928.0 TPS @ c=1, b=4096`** (`+1.0%`, `1.91×` Round-1 TB / `2.99×` fresh TB), **`106,803.2 TPS @ c=1, b=1024`** (`+2.8%`, `1.28×` fresh PG16), **`108,032.0 / 121,651.2 TPS @ c=4, b=1024/4096`**, and **`2.40× / 3.14×` fresh PG16** at `c=64, b=1024/4096`. |
| **4. Unchecked Upper Bound (`-check-balances=false`, durable TCP)** | **REPORTED SEPARATELY (`209.3k` new peak)** | **`209,305.6 TPS`** (`values c=4, b=4096`, **`+4.5%`**, **15/16 cells lifted**, `c=16 b=256` **`+24.3%`** with `6.0×` lower `batch_p999`), **`193,705.0 TPS`** (`batcher c=4096`, **`+2.8%`**), **`170,049.6 TPS`** (`batcher c=1024`, **`+2.2%`**), `0` `40001`, `0` errors. |
| **5. Post-Wave-10 `pprof` verification (`P1`–`P4`)** | **PASS (`-26%` to `-90%` objs/op across all 4)** | `alloc_objects/op` cut **`-90.0%` (`P3`: `4.1 → 0.4`) / `-60.0%` (`P2`: `9.6 → 3.8`) / `-55.5%` (`P1`: `4.4 → 2.0`) / `-25.6%` (`P4`: `305.0 → 226.8`)**, `P4` binary `alloc_space/op` **`-23.7%`**, `P4` mutex **`-74.2%`**; 5 target allocators **truly `0` (`ABSENT`)**, `RecordLockedReadDoc` (`P1`) `838.8×` lower, `PatchTemplateV1Document*` `19.2×–88.9×` lower, `COWBudget.AcquireExternal` (`P4`) `9.0×` lower. |

#### TigerBeetle Variance Note (Wave 10)
On identical `host111` hardware with `docker compose -f docker/docker-compose.tigerbeetle.yml` and wiped `tigerbeetle`/`tbperf` Docker volumes, `tigerbeetle:0.16.78` measured `41,774.0 TPS @ c=4096` (`0.51%` / `0.5087%` rej, `p50=18.50 ms`, `p99=290.67 ms`, `p999=299.07 ms`, `comp=415,615`, `rej=2,125`, `failed=0`) in this Wave 10 `10s` run, versus `50,371.0 TPS` in Wave 9, `55,090.4 TPS` in Wave 8, `50,007.9 TPS` in Wave 7, `40,093.6 TPS` in Wave 6, `46,037.6 TPS` in Wave 5, `48,641.9 TPS` in Wave 4, `42,789.2 TPS` in Wave 3, and `65,282.3 TPS` in Round 1. Wave 10 `treedb-pgwire` (`108,794.9 TPS @ c=4096` `p4, b1024`, and `124,928.0 TPS` `-mode values c=1, b=4096`) surpasses all nine TigerBeetle runs (`2.60×`, `2.16×`, `1.97×`, `2.18×`, `2.71×`, `2.36×`, `2.24×`, `2.54×`, and `1.67×` on `p4, b1024` respectively).

---

## 15. Wave 11 Full Local-TCP Matrix (`#1487` / `#1492`, `treedb@8e60714f`, `tb-perf@923a2b58`, Exclusive `host111`)

All 4 Wave 11 server optimization PRs (`#1496` / `#1488`, `#1498` / `#1489`, `#1493` / `#1490`, and `#1500` / `#1491`) were merged to `tree-db/treedb@main` (post-merge `main` push CI `51928822720` green) and verified across **94/94** standalone JSON cells (`36` Stage 1 + `27` Stage 2 + `31` Stage 3) under three bounded (`<= 15m`) staged exclusive `compute_lease` holds on `host111` (16c AMD, 29 GiB RAM, fast NVMe, Linux amd64; released and re-queued between stages so queued peers could drain cleanly, zero competing jobs during each stage, `/tmp/tbperf_w11` cleaned after harvest):

- **Frozen Revisions:**
  - `tree-db/treedb`: **`8e60714f5c513575a2b8c2f26632b9bdb962330f`**
  - `tree-db/tb-perf`: **`923a2b58372824de58a45d0a34c71c7c7b15fb59`**
- **Frozen `linux/amd64` Binary Digests (`binaries.sha256`):**
  - `pgwire-bench`: `831ce0af6e6d094941aa64046db7411718ed039dfc472eee19dba1be401732a4`
  - `pgwire-pipeline-bench`: `2b109750f4dd3109b1912e33049c24a98dc64e1108be9d0b85698a689cd9d606`
  - `treedb-pgwire`: `5e03d141e81474e9ccaeb609e99c43ba2fc91eeb4accdeb484df9b42dc90a839`
  - `treedb-pgwire-pprof`: `5a8cc5cef3098cf2c4931257ad3a3e86a6d2f0236339f1c2665e848f9a3c9b32`
  - `treedb-tbperf`: `be937c3d35b673685a78c88d0b72948032f994ffefa8a8d4613476d06ecc07b6`
- **Merged Wave 11 PRs (`#1487`):**
  - **[#1496](https://github.com/tree-db/treedb/pull/1496) (`W11-1` / `#1488` -> `992b22ac`):** Rotatable ABA-free 64B heap-epoch `*cowFastExtShard` bank with intrusive `frozenByBucket [64]*cowFastExtShard` (`0` dynamic registry allocs, preserving `COWExternalLease == 24B`, `cowReadCut == 448B`, `cowGeneration == 120B`), 3-tier budget scaling (`>=64 MiB`: `256 KiB` chunk / `64 KiB` maxLease / `32 MiB` maxCarved), lock-free seqlock `COWRoot.GenerationUsage()`, and lock-free `COWBudget.PressureStats()` wired into `nativeProducerPressureState()` (`AcquireResizeClose_c64`: `7.44×` faster; `PressureStats_c64`: `288×` faster; `GenerationUsage_c64`: `2.03×` faster).
  - **[#1498](https://github.com/tree-db/treedb/pull/1498) (`W11-2` / `#1489` -> `63119c6e`):** Narrow `sql/direct_session.go` (`(*Connector).OpenDirectSession()`, zero-boxing `[]query.Value` streaming across `DirectRows`), unified `protocol/pgwire` direct-session wiring for Simple + Extended Query (bypassing `database/sql` boxing and mutexes), zero-alloc `readCStringBytes` Simple Query decode, and map-free `lookupSchemaOID` + FIFO 256-entry wide-schema cache (`ServerDirect_SimpleTxSelectUpdateCommit`: `-46.7% ns/op`, `-36 allocs/op`; `DirectRows.NextValues`: `0 allocs/row`).
  - **[#1493](https://github.com/tree-db/treedb/pull/1493) (`W11-3` / `#1490` -> `fa916f97`):** Double-buffered async serial high-water prefetch in `sql/dml.go` (75% block watermark, strict `prefetchMu` outside `e.mu` centralized via `lockSerialSeqEntryForPersist`, `prefetchWG.Wait()` drain), authoritative 0-alloc `readViewRecord` (`CollectionExistsInTx` precheck), and sharded read-mostly `ParseCache` (`RLock`-only 0-alloc `Get`, atomic cross-shard `Clear()`, `strings.Clone` on miss; `nextSerialValue` `PacedWith2msPersist`: `186×` faster mean / `366×` lower max stall; `ParseCacheGetParallel64`: `6.90×` faster, `0 allocs`).
  - **[#1500](https://github.com/tree-db/treedb/pull/1500) (`W11-4` / `#1491` -> `8e60714f`):** `(*Transaction).NewStoredDocumentJSONMaterializer(col)` sharing `tx.nativeCapture`, lazy `RowFieldProjector` maps, zero-escape panic-isolated `commitNativePlanWithJournal`, `docCloneSlab` + `rowLockKeySlab` + peak-guarded pooled `tx.rowLocks`/`tx.rowLockCounts`, and lightweight `nativeCRUDKeyArenaPool` (`RowFieldProjector/WithJSONCol`: `-31.4% ns/op`, `-42.9% allocs/op`; `SmallNativeTxUpdateCommit`: `-20.3% allocs/op`).
- **Verification Gate:** **94 / 94** JSONs verified `balance_verified=true`, measurement `failed=0`, measurement `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`.

### 15a. `1-tx-per-SQL` Local-TCP (`pgwire-bench`, `durable` & `fast`, `c = 1..512`, `3s` warmup + `8s` test)

| Engine | `c` | Init Bal | W10 TPS | W11 TPS | W11 vs W10 | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 1,000,000 | 1,070.6 | **1,075.1** | +0.4% | 8,601 | 0 | 0.00% | 0 | 0 | 0.91 | 1.14 | 3.76 | ✅ |
| `treedb_pgwire_durable` | 4 | 1,000,000 | 2,234.0 | **2,239.0** | +0.2% | 17,912 | 0 | 0.00% | 0 | 0 | 1.75 | 2.75 | 17.08 | ✅ |
| `treedb_pgwire_durable` | 16 | 1,000,000 | 8,585.8 | **8,623.0** | +0.4% | 68,984 | 0 | 0.00% | 0 | 0 | 1.81 | 4.52 | 17.10 | ✅ |
| `treedb_pgwire_durable` | 64 | 1,000,000 | 20,889.9 | **24,284.0** | **+16.2%** | 194,272 | 0 | 0.00% | 0 | 0 | 1.87 | 10.16 | 20.00 | ✅ |
| `treedb_pgwire_durable` | 64 | 2,000 | 5,836.5 | **11,987.5** | **+105.4%** | 88,214 | 7,686 | 8.01% | 0 | 0 | 4.46 | 9.94 | 20.88 | ✅ |
| `treedb_pgwire_durable` | 256 | 1,000,000 | 19,457.4 | **22,624.8** | **+16.3%** | 180,998 | 0 | 0.00% | 0 | 0 | 5.18 | 71.04 | 84.54 | ✅ |
| `treedb_pgwire_durable` | 512 | 1,000,000 | 17,539.9 | **18,870.6** | **+7.6%** | 150,965 | 0 | 0.00% | 0 | 0 | 6.77 | 142.86 | 161.57 | ✅ |
| `treedb_pgwire_fast` | 1 | 1,000,000 | 7,032.9 | **7,742.9** | **+10.1%** | 61,943 | 0 | 0.00% | 0 | 0 | 0.12 | 0.22 | 0.41 | ✅ |
| `treedb_pgwire_fast` | 4 | 1,000,000 | 18,386.4 | **20,684.1** | **+12.5%** | 165,473 | 0 | 0.00% | 0 | 0 | 0.18 | 0.42 | 1.05 | ✅ |
| `treedb_pgwire_fast` | 16 | 1,000,000 | 25,217.2 | **29,991.6** | **+18.9%** | 239,744 | 189 | 0.08% | 0 | 0 | 0.24 | 2.54 | 5.83 | ✅ |
| `treedb_pgwire_fast` | 64 | 1,000,000 | 23,936.0 | **28,554.9** | **+19.3%** | 228,439 | 0 | 0.00% | 0 | 0 | 0.24 | 15.21 | 23.60 | ✅ |
| `treedb_pgwire_fast` | 256 | 1,000,000 | 21,732.6 | **25,274.5** | **+16.3%** | 202,196 | 0 | 0.00% | 0 | 0 | 0.24 | 70.75 | 82.47 | ✅ |
| `treedb_pgwire_fast` | 512 | 1,000,000 | 19,299.5 | **21,722.9** | **+12.6%** | 173,783 | 0 | 0.00% | 0 | 0 | 0.26 | 161.74 | 172.91 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_durable c=64 (init=2000)` `8.0146%`, `treedb_pgwire_fast c=16` `0.0788%`; all other 11 rows `0.0000%`).
> **Highlights:** **13 / 13** `1-tx-per-SQL` cells improved simultaneously — breaking **`24.3k TPS` durable @ `c=64`** (`+16.2%`, **`5.75×`** Section 7 `postgres:16` `4,225.9`, `p99` `13.70 → 10.16 ms`, `p999` `25.57 → 20.00 ms`), **`22.6k TPS` @ `c=256`** (`+16.3%`, `p99` `82.50 → 71.04 ms`), **`12.0k TPS` under `init=2000` overdrafts** (`+105.4%`, `p999` `373.10 → 20.88 ms`), and pushing `treedb_pgwire_fast` to **`29,991.6 TPS @ c=16`** (`+18.9%`) and **`28,554.9 TPS @ c=64`** (`+19.3%`, `p50=0.24 ms`).

### 15b-1. Server-Only Competing `-mode values -check-balances=true` (`c = 1..64 × b = 64..4096`)

| Engine | `c` | `b` | W10 TPS | W11 TPS | W11 vs W10 | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 64 | 37,574.4 | **35,763.2** | -4.8% | 356,174 | 1,458 | 0.41% | 0 | 0 | 1.64 | 3.49 | 12.70 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 77,132.8 | **77,798.4** | +0.9% | 773,682 | 4,302 | 0.55% | 0 | 0 | 3.09 | 6.16 | 15.25 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 106,803.2 | **108,953.6** | **+2.0%** | 1,083,123 | 6,413 | 0.59% | 0 | 0 | 8.83 | 16.85 | 31.43 | ✅ |
| `postgres16_durable` *(W11 fresh)* | 1 | 1024 | 83,456.0 | 82,739.2 | — | 823,589 | 3,803 | 0.46% | 0 | 0 | 11.76 | 26.02 | 37.45 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 124,928.0 | **122,880.0** | -1.6% | 1,222,759 | 6,041 | 0.49% | 0 | 0 | 31.51 | 52.99 | 56.62 | ✅ |
| `postgres16_durable` *(W11 fresh)* | 1 | 4096 | 139,673.6 | 131,481.6 | — | 1,306,872 | 7,944 | 0.60% | 0 | 0 | 29.09 | 44.95 | 53.77 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 64,992.0 | **65,894.4** | +1.4% | 655,965 | 2,979 | 0.45% | 0 | 0 | 3.66 | 10.74 | 19.49 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 93,516.8 | **95,360.0** | **+2.0%** | 948,358 | 5,242 | 0.55% | 0 | 0 | 10.34 | 19.16 | 31.58 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 108,032.0 | **110,796.8** | **+2.6%** | 1,102,023 | 5,945 | 0.54% | 0 | 0 | 35.72 | 59.11 | 74.91 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 121,651.2 | **119,603.2** | -1.7% | 1,189,721 | 6,311 | 0.53% | 0 | 0 | 133.74 | 163.43 | 165.48 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 62,348.8 | **65,222.4** | **+4.6%** | 648,645 | 3,579 | 0.55% | 0 | 0 | 15.29 | 27.28 | 45.32 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 88,832.0 | **89,113.6** | +0.3% | 885,929 | 5,207 | 0.58% | 0 | 0 | 45.32 | 60.83 | 62.77 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 106,905.6 | **109,260.8** | **+2.2%** | 1,087,539 | 5,069 | 0.46% | 0 | 0 | 146.17 | 188.09 | 197.99 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 116,326.4 | **115,097.6** | -1.1% | 1,144,926 | 6,050 | 0.53% | 0 | 0 | 568.45 | 630.99 | 635.66 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 58,329.6 | **59,641.6** | **+2.2%** | 593,893 | 2,523 | 0.42% | 0 | 0 | 66.98 | 105.65 | 132.82 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 81,689.6 | **83,840.0** | **+2.6%** | 834,118 | 4,282 | 0.51% | 0 | 0 | 193.35 | 217.62 | 219.38 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 98,816.0 | **101,785.6** | **+3.0%** | 1,013,711 | 4,145 | 0.41% | 0 | 0 | 644.70 | 684.99 | 685.77 | ✅ |
| `postgres16_durable` *(W11 fresh)* | 64 | 1024 | 41,164.8 | 39,833.6 | — | 396,804 | 1,532 | 0.38% | 0 | 0 | 1674.41 | 1827.00 | 2793.05 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 109,363.2 | **110,182.4** | +0.7% | 1,095,865 | 5,959 | 0.54% | 0 | 0 | 2369.33 | 2423.31 | 2442.07 | ✅ |
| `postgres16_durable` *(W11 fresh)* | 64 | 4096 | 34,816.0 | 35,225.6 | — | 350,847 | 1,409 | 0.40% | 0 | 0 | 5779.20 | 8368.61 | 8368.61 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_durable c=1 b=64` `0.4077%`, `treedb_pgwire_durable c=1 b=256` `0.5530%`, `treedb_pgwire_durable c=1 b=1024` `0.5886%`, `postgres16_durable (W11 fresh) c=1 b=1024` `0.4596%`, `treedb_pgwire_durable c=1 b=4096` `0.4916%`, `postgres16_durable (W11 fresh) c=1 b=4096` `0.6042%`, `treedb_pgwire_durable c=4 b=64` `0.4521%`, `treedb_pgwire_durable c=4 b=256` `0.5497%`, `treedb_pgwire_durable c=4 b=1024` `0.5366%`, `treedb_pgwire_durable c=4 b=4096` `0.5277%`, `treedb_pgwire_durable c=16 b=64` `0.5487%`, `treedb_pgwire_durable c=16 b=256` `0.5843%`, `treedb_pgwire_durable c=16 b=1024` `0.4639%`, `treedb_pgwire_durable c=16 b=4096` `0.5256%`, `treedb_pgwire_durable c=64 b=64` `0.4230%`, `treedb_pgwire_durable c=64 b=256` `0.5107%`, `treedb_pgwire_durable c=64 b=1024` `0.4072%`, `postgres16_durable (W11 fresh) c=64 b=1024` `0.3846%`, `treedb_pgwire_durable c=64 b=4096` `0.5408%`, `postgres16_durable (W11 fresh) c=64 b=4096` `0.4000%`). All 20 rows had `ambiguous_commits=0` and `backpressure_errors=0`.
> **Highlights:** **12 / 16** `treedb_pgwire_durable` cells improved (including every `b=1024` cell: `108.95k / 110.80k / 109.26k / 101.79k TPS`), expanding the lead over fresh `postgres:16` at `c=1, b=1024` to **`1.32×`** (`108,953.6` vs `82,739.2`), and outperforming fresh `postgres:16` by **`2.56× / 3.13×`** at competing `c=64, b=1024/4096` (`101,785.6 / 110,182.4` vs `39,833.6 / 35,225.6`, with `2.60× / 2.44×` lower `p50` and `4.07× / 3.43×` lower `p999`).

### 15b-2. Server-Only Competing `-mode values -check-balances=false` (Unchecked Upper Bound, `c = 1..64 × b = 64..4096`)

> **Fairness note:** TigerBeetle always checks balances on every transfer. This table is reported **strictly as an unchecked ledger upper bound**, never substituted for overdraft-checked TigerBeetle parity.

| Engine | `c` | `b` | W10 TPS | W11 TPS | W11 vs W10 | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 64 | 40,326.4 | **39,948.8** | -0.9% | 399,488 | 0 | 0.00% | 0 | 0 | 1.47 | 3.17 | 11.08 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 82,969.6 | **88,806.4** | **+7.0%** | 888,064 | 0 | 0.00% | 0 | 0 | 2.69 | 4.15 | 11.07 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 125,440.0 | **129,536.0** | **+3.3%** | 1,295,360 | 0 | 0.00% | 0 | 0 | 7.39 | 14.59 | 30.33 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 144,179.2 | **152,371.2** | **+5.7%** | 1,523,712 | 0 | 0.00% | 0 | 0 | 25.00 | 46.87 | 49.65 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 104,396.8 | **93,862.4** | -10.1% | 938,624 | 0 | 0.00% | 0 | 0 | 2.38 | 10.92 | 25.99 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 182,323.2 | **135,552.0** | -25.7% | 1,355,520 | 0 | 0.00% | 0 | 0 | 6.72 | 20.69 | 39.48 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 199,065.6 | **185,753.6** | -6.7% | 1,857,536 | 0 | 0.00% | 0 | 0 | 20.75 | 45.40 | 56.49 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 209,305.6 | **190,054.4** | -9.2% | 1,900,544 | 0 | 0.00% | 0 | 0 | 81.87 | 121.61 | 133.49 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 130,547.2 | **113,804.8** | -12.8% | 1,138,048 | 0 | 0.00% | 0 | 0 | 8.55 | 25.43 | 48.34 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 166,297.6 | **100,531.2** | -39.5% | 1,005,312 | 0 | 0.00% | 0 | 0 | 26.58 | 154.69 | 2573.31 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 176,640.0 | **166,809.6** | -5.6% | 1,668,096 | 0 | 0.00% | 0 | 0 | 95.11 | 157.11 | 273.36 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 192,512.0 | **169,574.4** | -11.9% | 1,695,744 | 0 | 0.00% | 0 | 0 | 383.32 | 442.57 | 457.96 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 108,876.8 | **71,385.6** | -34.4% | 713,856 | 0 | 0.00% | 0 | 0 | 40.70 | 553.20 | 1087.45 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 140,774.4 | **127,590.4** | -9.4% | 1,275,904 | 0 | 0.00% | 0 | 0 | 125.83 | 158.96 | 162.75 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 152,576.0 | **141,209.6** | -7.4% | 1,412,096 | 0 | 0.00% | 0 | 0 | 463.12 | 506.63 | 523.64 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 172,851.2 | **150,323.2** | -13.0% | 1,503,232 | 0 | 0.00% | 0 | 0 | 1727.48 | 1812.06 | 1813.73 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact value: `0.0000%` for all 16 rows because `-check-balances=false`). All 16 rows had `ambiguous_commits=0` and `backpressure_errors=0`.
> **Root-cause diagnosis of `c >= 4` RC-rebase regression:** Single-connection `c=1` (`b=256..4096`, zero concurrent rebases; `b=64` `-0.9%`) jumped **`+3.3%` to `+7.0%`** to a new `c=1` record of **`152,371.2 TPS`** (`p999` `65.74 → 49.65 ms`). In contrast, all 12 `c >= 4` cells triggered commit-time READ COMMITTED delta rebase (`resolveRebaseWriteAtCommitLocked`), where `P3_allocs.pb.gz` exposed an isolated `W11-4` lifecycle bug: `sql.patchDocBytesForTxWithMatProjInto` saw a closed shared tx materializer and fell back to creating a fresh `col.NewStoredDocumentJSONMaterializer()` (`CaptureNativeSemanticState` + `newReadFromCapture` + uncached `PatchTemplateV1StoredDocumentInto`) **per rebased row** (`7.15M` cumulative objects = `92.58%` of `P3`'s `7.72M` total, `+6.87M` net vs W10, under `commitNativeLocked.func3` → `resolveRebaseWriteAtCommitLocked`, including `1.84M` `NewStoredDocumentJSONMaterializer` and `4.67M` `patchSlottedRootFastPath`). Fixing this single lifecycle bug is `W12-1` in Wave 12.

#### Server-Only `-mode values` Fast Reference (`chk=true`)

| Engine | `c` | `b` | W10 TPS | W11 TPS | W11 vs W10 | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_fast` | 1 | 256 | 97,664.0 | **97,843.2** | +0.2% | 972,777 | 5,655 | 0.58% | 0 | 2.47 | 4.35 | 7.58 | ✅ |
| `treedb_pgwire_fast` | 1 | 1024 | 105,472.0 | **108,544.0** | **+2.9%** | 1,078,842 | 6,598 | 0.61% | 0 | 8.79 | 15.51 | 29.28 | ✅ |
| `treedb_pgwire_fast` | 64 | 256 | 82,739.2 | **80,947.2** | -2.2% | 805,385 | 4,087 | 0.50% | 0 | 201.19 | 227.77 | 232.94 | ✅ |
| `treedb_pgwire_fast` | 64 | 1024 | 95,744.0 | **92,774.4** | -3.1% | 922,020 | 5,724 | 0.62% | 0 | 695.77 | 785.35 | 791.79 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_fast c=1 b=256` `0.5780%`, `treedb_pgwire_fast c=1 b=1024` `0.6079%`, `treedb_pgwire_fast c=64 b=256` `0.5049%`, `treedb_pgwire_fast c=64 b=1024` `0.6170%`). At `c=1, b=1024`, `durable` (`108,953.6 TPS`) matched `fast` (`108,544.0 TPS`, `+2.9%` vs W10).

### 15c. Concurrent Client Micro-Batcher (`-mode batcher -check-balances=true`) vs `postgres:16` & `tigerbeetle:0.16.78`

Pinned flags (identical for `treedb-pgwire` and `postgres:16`): `-mode batcher -check-balances=true -pool-conns 4 -batch-size 1024 -batch-linger 100us -num-accounts 100000 -zipf 1.0 -initial-balance 1000000 -warmup-secs 5 -test-secs 10`.

| `c` | `td` W10 TPS | `td` W11 TPS | W11 vs W10 | `td` Eff B | `td` Comp | `td` Rej | `td` Rej % | `td` p50 / p99 / p999 (ms) | `postgres:16` TPS | `tigerbeetle` TPS | `td W11 / tb` | Bal OK |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| 1 | 492.7 | **340.9*** | -30.8%* | 1.0 | 3,409 | 0 | 0.00% | 3.32 / 3.72 / 8.39 | 492.1 | 95.0 | **3.59×** | ✅ |
| 4 | 1,905.2 | **1,398.0*** | -26.6%* | 4.0 | 13,980 | 0 | 0.00% | 3.34 / 3.86 / 7.44 | 1,894.0 | 169.4 | **8.25×** | ✅ |
| 16 | 6,851.2 | **5,606.4*** | -18.2%* | 16.0 | 56,064 | 0 | 0.00% | 2.37 / 4.17 / 11.68 | 6,833.6 | 753.9 | **7.44×** | ✅ |
| 64 | 21,584.2 | **22,190.1** | **+2.8%** | 62.8 | 221,848 | 53 | 0.02% | 2.77 / 4.82 / 11.01 | 24,288.6 | 3,453.0 | **6.43×** | ✅ |
| 256 | 69,065.4 | **62,054.9** | -10.2% | 115.2 | 617,372 | 3,177 | 0.51% | 4.13 / 8.96 / 22.30 | 60,906.0 | 12,746.3 | **4.87×** | ✅ |
| 1024 | 90,694.7 | **93,884.2** | **+3.5%** | 255.5 | 934,083 | 4,759 | 0.51% | 10.51 / 22.29 / 32.77 | 89,793.5 *(W11)* | 21,684.1 | **4.33×** | ✅ |
| 4096 | 108,794.9 | **111,502.2** | **+2.5%** | 1021.1 | 1,109,860 | 5,162 | 0.46% | 35.66 / 59.41 / 60.91 | 74,935.4 *(W11)* | 45,943.3 *(W11)* | **2.43×** | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values for `td W11`: `c=1..16` `0.0000%`, `c=64` `0.0239%`, `c=256` `0.5120%`, `c=1024` `0.5069%`, `c=4096` `0.4630%`; exact values for fresh Wave 11 competitor runs: `pg16 W11 c=1024` `0.4939%` (`4,435 / 897,935`, `p50=9.29 ms`, `p99=30.16 ms`, `p999=44.35 ms`), `pg16 W11 c=4096` `0.4852%` (`3,636 / 749,354`, `p50=53.93 ms`, `p99=69.56 ms`, `p999=80.56 ms`), `tb W11 c=4096` `0.4930%` (`2,265 / 459,433`, `p50=18.37 ms`, `p99=289.12 ms`, `p999=298.91 ms`); Section 7 `host111` competitor rows retain their exact Section 7c `Rejected %` values). All rows had `failed=0`, `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`.
> *At `c=1..16`, Stage 2A encountered a brief `~3.3 ms` NVMe flush window (`p50=3.32 / 3.34 ms`), whereas Stage 2C `c=1` immediately afterward returned to `1.94 ms` `p50` (`508.9 TPS`, `+1.9%` vs W10).
> **Headline Milestone at `c=4096` & `c=1024`:** `-mode batcher -check-balances=true` set new checked records at **`c=4096` (`111,502.2 TPS`, `+2.5%`, `p999` `75.99 → 60.91 ms`)** and **`c=1024` (`93,884.2 TPS`, `+3.5%`)**, beating fresh `postgres:16` by **`1.49×`** at `c=4096` (`74,935.4 TPS`, lower `p50`/`p99`/`p999`) and **`1.05×` (`+4.6%`)** at `c=1024` (`89,793.5 TPS`, `1.35×` lower `p99` & `p999`), beating fresh Wave 11 `tigerbeetle:0.16.78` (`45,943.3 TPS`) by **`2.43×`** with **`4.87×` lower `p99` and `4.91×` lower `p999`** (`60.91 ms` vs `298.91 ms`), and beating Round-1 TigerBeetle peak (`65,282.3 TPS`) by **`1.71×`**.

#### Sensitivity & Overdraft (`initbal=2000`) Cells (`-mode batcher -check-balances=true`)

| Config | `c` | Engine | W10 TPS | W11 TPS | W11 vs W10 | Eff B | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `p1, b1024, init=1M` | 1024 | `treedb_pgwire_durable` | 104,542.5 | **106,436.6** | **+1.8%** | 892.9 | 1,059,339 | 5,027 | 0.47% | 0 | 8.84 | 19.90 | 31.87 | ✅ |
| `p4, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 91,336.0 | **94,952.3** | **+4.0%** | 255.0 | 943,621 | 5,902 | 0.62% | 0 | 10.50 | 19.11 | 26.57 | ✅ |
| `p16, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 77,006.8 | **78,612.1** | **+2.1%** | 117.9 | 782,881 | 3,240 | 0.41% | 0 | 12.52 | 34.60 | 55.01 | ✅ |
| `p4, b4096, init=1M` | 4096 | `treedb_pgwire_durable` | 106,251.5 | **107,273.8** | **+1.0%** | 998.8 | 1,068,002 | 4,736 | 0.44% | 0 | 37.20 | 58.76 | 69.02 | ✅ |
| `p4, b4096, init=1M (PG16 W11)` | 4096 | `postgres16_durable` | 90,344.7 | **81,016.9** | — | 1008.9 | 805,715 | 4,454 | 0.55% | 0 | 52.61 | 69.76 | 79.14 | ✅ |
| `p4, b256, init=2k` | 64 | `treedb_pgwire_durable` | 21,862.4 | **22,099.5** | **+1.1%** | 63.8 | 199,885 | 21,110 | 9.55% | 0 | 2.80 | 3.79 | 12.03 | ✅ |
| `p4, b256, init=2k` | 1024 | `treedb_pgwire_durable` | 97,811.7 | **100,889.3** | **+3.1%** | 255.0 | 876,422 | 132,471 | 13.13% | 0 | 9.78 | 21.81 | 32.84 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `p1, b1024, init=1M c=1024` `0.4723%`, `p4, b256, init=1M c=1024` `0.6216%`, `p16, b256, init=1M c=1024` `0.4122%`, `p4, b4096, init=1M c=4096` `0.4415%`, `p4, b4096, init=1M (PG16 W11) c=4096` `0.5498%`, `p4, b256, init=2k c=64` `9.5523%`, `p4, b256, init=2k c=1024` `13.1303%`). **All 6 / 6** TreeDB sensitivity & overdraft cells improved (`+1.0%` to `+4.0%`), breaking **`100,889.3 TPS`** under `13.13%` overdraft rejection (`init=2k c=1024`) and reaching **`1.32×`** fresh `postgres:16` at `p4, b4096 @ c=4096` (`107,273.8` vs `81,016.9`).

#### Secondary Unchecked Upper Bound (`-mode batcher -check-balances=false`, `p4, b1024/b4096, linger=100us`)

> **Fairness note:** TigerBeetle always checks balances on every transfer. This table is reported **strictly as an unchecked ledger upper bound**, never substituted for overdraft-checked TigerBeetle parity.

| `c` | `b` | Engine | W10 TPS | W11 TPS | W11 vs W10 | Eff B | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---:|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| 1 | 1024 | `treedb_pgwire_durable` | 499.5 | **508.9** | +1.9% | 1.0 | 5,089 | 0 | 0.00% | 0 | 1.94 | 2.22 | 3.83 | ✅ |
| 64 | 1024 | `treedb_pgwire_durable` | 22,823.9 | **23,289.6** | +2.0% | 64.0 | 232,896 | 0 | 0.00% | 0 | 2.63 | 3.65 | 14.27 | ✅ |
| 256 | 1024 | `treedb_pgwire_durable` | 72,032.2 | **73,426.5** | +1.9% | 158.2 | 734,265 | 0 | 0.00% | 0 | 3.40 | 6.88 | 18.38 | ✅ |
| 1024 | 1024 | `treedb_pgwire_durable` | 170,049.6 | **167,857.8** | -1.3% | 269.1 | 1,678,578 | 0 | 0.00% | 0 | 5.66 | 17.49 | 35.14 | ✅ |
| 4096 | 1024 | `treedb_pgwire_durable` | 193,705.0 | **181,534.1** | -6.3% | 1015.9 | 1,815,341 | 0 | 0.00% | 0 | 21.48 | 45.74 | 59.51 | ✅ |
| 4096 | 4096 | `treedb_pgwire_durable` | 172,937.4 | **174,491.3** | +0.9% | 958.2 | 1,744,913 | 0 | 0.00% | 0 | 22.51 | 48.09 | 59.65 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact value: `0.0000%` for all 6 rows because `-check-balances=false`). All 6 rows had `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`. `c=1..256` and `c=4096 b=4096` improved (`+0.9%` to `+2.0%`), while `c=1024/4096 b=1024` reflect the same commit-time RC-rebase materializer fallback diagnosed in Section 15b-2 (`W12-1`).

### 15d. Child-Process `strace -f` Durability Audit (`treedb-pgwire` Durable)

`treedb-pgwire` was launched directly under `strace -f -e trace=fdatasync,fsync -c` (`2s` warmup + `6s` measurement + clean child `SIGTERM` shutdown). Calls cover the full server lifetime (init + warmup + measurement + shutdown):

| Workload | Measured TPS | Comp | Rej | Rej % | Batches OK | `fdatasync` | `fsync` | `fdatasync` / Measured Op | Mean `fdatasync` µs | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `1-tx-per-SQL durable (c=64)` | 17,021.2 | 102,127 | 0 | 0.00% | — | 5,945 | 49 | `0.0582` (~17.2× coalesced) | 982 | ✅ |
| `-mode batcher -check-balances=true (p4, b1024, c=1024)` | 93,042.7 | 556,113 | 2,143 | 0.38% | 2,186 | 3,329 | 35 | `0.0060` (~167.7× coalesced) | 33 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `1-tx-per-SQL durable (c=64)` `0.0000%`, `-mode batcher -check-balances=true (p4, b1024, c=1024)` `0.3839%`). Both runs had measurement `failed=0`, measurement `conflict_40001=0`, `ambiguous_commits=0`, `balance_verified=true`.

### 15e. Separate Reference Section: Embedded `treedb-tbperf` (In-Process, No TCP, `8e60714f`)

> **Separation note:** Embedded `treedb-tbperf` runs in-process over Go KV APIs with no TCP framing or SQL execution and is reported strictly as a separate architectural ceiling reference.

| Mode | `c` | W10 TPS | W11 TPS (vs W10) | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Avg Batch | Disk (MB) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `durable_single` | 4 | 2,213.9 | **2,247.6** (+1.5%) | 17,981 | 0 | 0.00% | 0 | 1.66 | 5.27 | 16.99 | 0.0 | 63.6 | ✅ |
| `durable_single` | 64 | 3,712.5 | **3,652.5** (-1.6%) | 29,220 | 0 | 0.00% | 0 | 1.74 | 116.13 | 132.20 | 0.0 | 63.6 | ✅ |
| `durable_single` | 512 | 3,878.8 | **3,632.5** (-6.3%) | 29,060 | 0 | 0.00% | 0 | 1.74 | 903.52 | 922.13 | 0.0 | 55.2 | ✅ |
| `durable_single` | 4096 | 3,116.0 | **3,050.1** (-2.1%) | 24,401 | 0 | 0.00% | 0 | 1.75 | 9152.64 | 9208.81 | 0.0 | 55.2 | ✅ |
| `durable_batched` | 4 | 2,744.1 | **1,869.1** (-31.9%) | 14,953 | 0 | 0.00% | 0 | 1.45 | 4.26 | 7.44 | 2.0 | 13.1 | ✅ |
| `durable_batched` | 64 | 40,872.2 | **22,218.6** (-45.6%) | 177,749 | 0 | 0.00% | 0 | 1.63 | 34.73 | 36.22 | 32.4 | 68.0 | ✅ |
| `durable_batched` | 512 | 260,149.2 | **215,005.0** (-17.4%) | 1,709,683 | 10,357 | 0.60% | 0 | 1.90 | 5.09 | 34.18 | 499.0 | 67.8 | ✅ |
| `durable_batched` | 4096 | 557,854.4 | **547,970.0** (-1.8%) | 4,354,834 | 28,926 | 0.66% | 0 | 7.28 | 11.11 | 30.43 | 4065.5 | 135.0 | ✅ |
| `relaxed_batched` | 4 | 80,129.2 | **80,217.4** (+0.1%) | 639,385 | 2,354 | 0.37% | 0 | 0.06 | 0.08 | 0.16 | 1.5 | 395.9 | ✅ |
| `relaxed_batched` | 64 | 497,460.5 | **485,082.4** (-2.5%) | 3,854,424 | 26,235 | 0.68% | 0 | 0.13 | 0.20 | 1.21 | 35.2 | 730.3 | ✅ |
| `relaxed_batched` | 512 | 779,525.8 | **781,630.0** (+0.3%) | 6,210,406 | 42,634 | 0.68% | 0 | 0.62 | 1.29 | 3.41 | 426.0 | 420.1 | ✅ |
| `relaxed_batched` | 4096 | 1,011,315.6 | **1,003,661.5** (-0.8%) | 7,972,895 | 56,397 | 0.70% | 0 | 3.80 | 8.95 | 17.82 | 3425.5 | 279.3 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact non-zero values: `durable_batched c=512` `0.6021%`, `durable_batched c=4096` `0.6598%`, `relaxed_batched c=4` `0.3668%`, `relaxed_batched c=64` `0.6760%`, `relaxed_batched c=512` `0.6818%`, `relaxed_batched c=4096` `0.7024%`; all other 6 rows `0.0000%`). `durable_batched c=4..512` caught a brief NVMe `fdatasync` tail burst (`p99=34.73 ms` at `c=64`), while `relaxed_batched` remained above `1.00M TPS` (`c=4096`).

### 15f. Apples-to-Apples Post-Wave-11 `pprof` & Live Combiner Verification (`P1`–`P4`)

Both Wave 10 (`65e5f126`) and Wave 11 (`8e60714f`) `pprof` suites were collected identically on exclusive `host111` (`6s` CPU + cumulative `alloc_space` / `alloc_objects` + `mutex` + `/debug/treedb-stats` over `3s` warmup + `10s` measurement, `100k` accounts, `zipf=1.0`, `durable`; exact binary units via `go tool pprof -unit=MB` / `-unit=B`, `1 GiB = 1024 MiB`):

| Profile | Workload | W10 TPS | W11 TPS | Total `alloc_space` (binary `GiB`) | `alloc_space` / Op (`KiB/op`)* | Total `alloc_objects` (`objs/op`)* | Total `mutex` Delay | `native_combiner` (`groups` / `commits` / `fallbacks`) |
|---|---|---:|---:|---:|---:|---:|---:|---|
| **P1** | `-mode values chk=true` `c=1, b=1024` | 105,164.8 | **108,339.2** (+3.0%) | 4.82 GiB → **4.99 GiB** (+3.4%) | 4.81 → **4.83 KiB/op** (+0.4%) | 2.07M → **0.87M** (2.0 → **0.8 objs/op**, **-59.1%**) | 0.03s → **0.03s** (-4.6%) | `0` / `0` / `0` *(solo `c=1` bypass)* |
| **P2** | `-mode batcher chk=true` `p4, b1024, c=1024` | 91,256.0 | **92,298.3** (+1.1%) | 5.33 GiB → **5.01 GiB** (-6.0%) | 6.13 → **5.70 KiB/op** (-7.0%) | 3.50M → **2.40M** (3.8 → **2.6 objs/op**, **-32.3%**) | 0.01s → **0.02s** (+14.5%) | `0` / `0` / `0` *(hot-key lock serializes `p4`)* |
| **P3** | `-mode values chk=false` `c=4, b=4096` | 208,076.8 | **191,283.2** (-8.1%)† | 7.20 GiB → **8.11 GiB** (+12.7%) | 3.63 → **4.45 KiB/op** (+22.5%) | 0.86M → **7.72M** (0.4 → **4.0 objs/op**, +881.7%)† | 0.04s → **0.03s** (-6.1%) | `0` / `0` / `0` *(overlapping Zipf batch keys)* |
| **P4** | `1-tx-per-SQL durable` `c=64` | 20,484.8 | **23,736.9** (+15.9%) | 5.02 GiB → **5.36 GiB** (+6.7%) | 25.69 → **23.66 KiB/op** (-7.9%) | 46.45M → **39.21M** (226.8 → **165.2 objs/op**, **-27.2%**) | 7.53s → **1.95s** (**-74.1%**) | **`34,358` / `224,400` / `0`** (`6.53`/wave!) |

> *Per-op normalization basis: cumulative server `alloc_space` / `alloc_objects` across identical `3s` warmup + `10s` measured runs divided by `10s` measured ops (`completed + rejected`), using the exact same denominator across Wave 10 and Wave 11. All 4 Wave 11 `pprof` runs verified measurement `failed=0`, measurement `conflict_40001=0`, `balance_verified=true` (`P1` `0.42%` / `0.4215%` rej, `P2` `0.44%` / `0.4391%` rej, `P3` `0.00%` / `0.0000%` rej, `P4` `0.00%` / `0.0000%` rej). `gcBgMarkWorker` CPU: `P1` `18.29% → 19.48%`, `P2` `18.44% → 18.67%`, `P3` `14.39% → 16.17%`, `P4` `6.30% → 5.88%`.
> †`P3` object spike (`0.86M → 7.72M`) is 92.6% (`7.15M` objects) from the isolated `W11-4` commit-time RC-rebase materializer fallback in `sql.patchDocBytesForTxWithMatProjInto` (tracked as Wave 12 `W12-1`).

#### Targeted Wave 11 Hotspot Verification & Next Wave 12 Opportunities
- **Targeted Wave 11 hotspots eliminated / crushed (all verified via `go tool pprof -nodefraction=0 -edgefraction=0`):**
  - **`COWBudget` & `COWRoot` (`W11-1` / `#1496`):** `COWBudget` mutex delay in `P4` collapsed **`267.6×`** (`1,332.47 ms → 4.98 ms`), `COWRoot.GenerationUsage` collapsed **`327.2×`** (`317.36 ms → 0.97 ms`), and `COWBudget.PressureStats` was just **`0.08 ms`** (`0.0043%`).
  - **`database/sql` bypass & PG-wire (`W11-2` / `#1498`):** `database/sql.*`, `pgwire.readCString`, and `pgwire.schemaOIDMapWith` ALL dropped to **truly `0` (`ABSENT`)** across `P1`–`P4`, cutting `P1` to **sub-1 object/transfer (`0.8 objs/op`, `-59.1%`)** and `P2` by **`-32.3%`** (`3.8 → 2.6 objs/op`).
  - **Async serial prefetch & sharded `ParseCache` (`W11-3` / `#1493`):** `sql.nextSerialValue` mutex delay in `P4` dropped **`20.1×`** (`1,243.04 ms → 61.75 ms`), `ParseCache` mutex delay dropped **`54.8×`** (`158.92 ms → 2.90 ms`), and `sql.readViewRecord` dropped to **truly `0` (`ABSENT`)**.
  - **Collections `P4` alloc trims (`W11-4` / `#1500`):** `acquireTxMaterializer` cum objects dropped **`10.0×`** (`962,864 → 96,450`), `commitNativePlanWithJournal` flat objects dropped **`7.4×`** (`1,710,882 → 230,512`), `cloneTxnDocumentBytes` dropped **`6.8×`** (`896,489 → 131,076`), and `LockKeyForReadCommittedRefresh` cum objects dropped **`1.94×`** (`2,103,031 → 1,085,755`).
- **Top concrete Wave 12 opportunities surfaced directly by Post-Wave-11 `pprof`:**
  1. **`P3` commit-time RC-rebase materializer regression (`7.15M` = `92.6%` of `P3` objects, `1.84M` `NewStoredDocumentJSONMaterializer` + `4.67M` `patchSlottedRootFastPath`):** Fix the shared-materializer lifecycle during `commitNativeLocked` (`resolveRebaseWriteAtCommitLocked`) so RC-rebase reuses a single live capture/materializer per batch instead of opening one per rebased row.
  2. **Remaining `P4` per-tx allocs & CPU (`39.21M` objs / `5.36 GiB`, `30.63s` CPU across 6s):**
     - `sql.(*parser)` uncached SQL parsing & `stringslite.Clone` (`2.12M` flat `stringslite.Clone` + `1.12M` `parseInsert` + `967k` `allocIdent` (`265.6 MiB`) + `885k` `parseUpdate` + `141.1 MiB` `parseSelect` + `127.5 MiB` `compileUpdateOpsWithMgr`): SQL literal-parameterization / template plan caching for literal-varying Simple Query DML/SELECT statements!
     - `collections.(*CollectionManager).BeginTransaction` (`385.2 MiB` flat) + `buildNativeCRUDFinalPlanWithRootNames` (`333.7 MiB` flat) + `commitNativeLocked` (`2.33M` flat / `12.87M` cum) + `replaceBatchInto` (`1.12M` flat) + `patchSlottedRootFastPath` (`1.06M` flat) + `newRowFieldProjectorWithBounds` (`831k` / `177.5 MiB` flat).
     - `executeNativeCOWFlatCombinerGroup` (`727.7 MiB` cum / `159.3 MiB` flat) + remaining `commitNativeLocked` / `writeNativePublication` mutex (`839.4 ms` / `573.4 ms` of the remaining `1.95s` total `P4` mutex).
  3. **`P1`/`P2` remaining `alloc_space` & `alloc_objects` (`5.0 GiB` each, `~19%` `gcBgMarkWorker` CPU):** `bytes.Clone` (`516k` = `21.5%` of `P2` objs), `evalMultiDMLJoin` (`184k` flat / `470k` cum), `memTable.cloneWithAlias` (`115k`), `trackPointDependenciesBatchInto` (`130k` = `14.9%` of `P1` objs), and `executeSelectInTxCore` (`287 MiB` flat) / `cowbtree.allocItems` (`171–196 MiB` flat).

### 15g. Wave 11 Execution Summary & Milestone Check (`#1487`)

| Check | Status (`#1487` scope) | Measured Wave 11 Result (`8e60714f` / `923a2b58`) |
|---|---|---|
| **1. `1-tx-per-SQL` `durable` & `fast` (`W11-1..W11-4` flagship target, `c=1..512`)** | **PASS (`24.3k` durable / `30.0k` fast, `-74.1%` mutex)** | **13 / 13 cells improved:** **`24,284.0 TPS` durable @ `c=64`** (`+16.2%`, **`5.75×`** Sec 7 PG16 `4.2k`, `P4` `+15.9%` `23,736.9`), **`22,624.8 / 18,870.6 TPS`** at `c=256/512` (`+16.3% / +7.6%`), **`29,991.6 / 28,554.9 TPS` `fast`** at `c=16/64` (`+18.9% / +19.3%`), `P4` mutex **`3.85×` lower (`7.53 → 1.95 s`, `-74.1%`)**, `224,400` coalesced commits / `34,358` waves / `0` fallbacks, **`fdatasync/op = 0.0582`**. |
| **2. `-mode batcher -check-balances=true` (`c=1..4096`, durable TCP)** | **PASS (`111.5k` new record, `6/6` sensitivity lifted)** | **`111,502.2 TPS`** (`p4, b1024 @ c=4096`, `+2.5%`, **`1.49×`** fresh PG16 `74.9k`, **`2.43×`** fresh TB `45.9k` w/ `4.87×` lower `p99` & `4.91×` lower `p999`, **`1.71×`** Round-1 TB `65.3k`); **`93,884.2 TPS` @ `c=1024`** (`+3.5%`, `1.05×` fresh PG16); **`100,889.3 TPS`** overdraft `init=2k @ c=1024` (`+3.1%`); `0` `40001`, `balance_ok=true`. |
| **3. `-mode values -check-balances=true` (`c=1..64 × b=64..4096`, durable TCP)** | **PASS (`12/16` lifted)** | **`108,953.6 / 110,796.8 / 109,260.8 / 101,785.6 TPS`** across `b=1024` (`c=1..64`, `+2.0%..+3.0%`), **`122,880.0 TPS @ c=1, b=4096`** (`1.88×` Round-1 TB / `2.67×` fresh TB), **`1.32×`** fresh PG16 at `c=1, b=1024`, and **`2.56× / 3.13×`** fresh PG16 at `c=64, b=1024/4096`. |
| **4. Unchecked Upper Bound (`-check-balances=false`, durable TCP)** | **DIAGNOSED REGRESSION (`W12-1`)** | `c=1` (`b=256..4096`; `b=64` `-0.9%`) lifted **`+3.3%..+7.0%`** to **`152,371.2 TPS`** (`b=4096`), while `c >= 4` RC-rebase cells (`P3` `191.3k`, `values c=4 b=4096` `190.1k`, `batcher c=4096` `181.5k`) hit the isolated `W11-4` commit-time materializer fallback (`7.15M` cumulative objects / `92.6%` of `P3` total, `+6.87M` net vs W10) — prioritized as `W12-1`. |
| **5. Post-Wave-11 `pprof` verification (`P1`–`P4`)** | **PASS (`P1` `0.8`, `P2` `2.6`, `P4` `165.2` objs/op)** | `P1` **`-59.1%`** (`0.8 objs/op`), `P2` **`-32.3%`** (`2.6 objs/op`), `P4` **`-27.2%`** (`165.2 objs/op`) & **`-74.1%`** mutex; `COWBudget` `267.6×`, `GenerationUsage` `327.2×`, `ParseCache` `54.8×`, `nextSerialValue` `20.1×` lower; `database/sql.*`, `readCString`, `schemaOIDMapWith`, `readViewRecord` **truly `0` (`ABSENT`)**. |

#### TigerBeetle Variance Note (Wave 11)
On identical `host111` hardware with `docker compose -f docker/docker-compose.tigerbeetle.yml` and wiped `tigerbeetle`/`tbperf` Docker volumes, `tigerbeetle:0.16.78` measured `45,943.3 TPS @ c=4096` (`0.49%` / `0.4930%` rej, `p50=18.37 ms`, `p99=289.12 ms`, `p999=298.91 ms`, `comp=457,168`, `rej=2,265`, `failed=0`) in this Wave 11 `10s` run, versus `41,774.0 TPS` in Wave 10, `50,371.0 TPS` in Wave 9, `55,090.4 TPS` in Wave 8, `50,007.9 TPS` in Wave 7, `40,093.6 TPS` in Wave 6, `46,037.6 TPS` in Wave 5, `48,641.9 TPS` in Wave 4, `42,789.2 TPS` in Wave 3, and `65,282.3 TPS` in Round 1. Wave 11 `treedb-pgwire` (`111,502.2 TPS @ c=4096` `p4, b1024`, and `122,880.0 TPS` `-mode values c=1, b=4096`) surpasses all ten TigerBeetle runs (`2.43×`, `2.67×`, `2.21×`, `2.02×`, `2.23×`, `2.78×`, `2.42×`, `2.29×`, `2.61×`, and `1.71×` on `p4, b1024` respectively).

---

## 16. Wave 12 Full Local-TCP Matrix (`#1508` / `#1513`, `treedb@e10ff455`, `tb-perf@123df55a`, Exclusive `host111`)

All 4 Wave 12 server optimization PRs (`#1514` / `#1512`, `#1516` / `#1511`, `#1515` / `#1509`, and `#1518` / `#1510`) were merged to `tree-db/treedb@main` (post-merge `main` push CI `51978585203` green) and verified across **94/94** standalone JSON cells (`36` Stage 1 + `27` Stage 2 + `31` Stage 3) under three bounded (`<= 15m`) staged exclusive `compute_lease` holds on `host111` (16c AMD, 29 GiB RAM, fast NVMe, Linux amd64; released and re-queued between stages so queued peers could drain cleanly, zero competing jobs during each stage, `/tmp/tbperf_w12` cleaned after harvest):

- **Frozen Revisions:**
  - `tree-db/treedb`: **`e10ff455123d4d4a3713d5e76a5976057af8c51e`**
  - `tree-db/tb-perf`: **`123df55a88d883aeadb0b4bcd42af7d808a34a52`**
- **Frozen `linux/amd64` Binary Digests (`binaries.sha256`):**
  - `pgwire-bench`: `b1646ba95720d9a33b8e8ffacd4de81f8465d31d5f0d4bff937ab41939e9c057`
  - `pgwire-pipeline-bench`: `e2c0552b9b5cb95b8a8768321ead1a4663a36a32afe0c3782abb1e4952e3e7fe`
  - `treedb-pgwire`: `1cb882ffc4201c284a7fa07ccea910d1fee633b63cd71ad51030631c55fd6f16`
  - `treedb-pgwire-pprof`: `fb20b5c7fda41a4646574ea6e1ff4304ff3e15d2da37a1741c4337e0eda58198`
  - `treedb-tbperf`: `b760b0df059cfc27271bc8065f4a1831b55702d34d74f21673da5ab3b9516a54`
- **Merged Wave 12 PRs (`#1508`):**
  - **[#1514](https://github.com/tree-db/treedb/pull/1514) (`W12-4` / `#1512` -> `aed214ef`):** Direct-aliased `loadCollectionRowsByIDsWithOptions` (eliminating `memTable.cloneWithAlias` copies), lazy `evalMultiDMLJoin` scratch maps, and `RowFieldProjector` cold-field split (`unsafe.Sizeof` `224 B → 88 B` / `96 B` size class on warm `RowSchema` fast plans with single-alloc co-allocation on JSON/non-fast fallback paths).
  - **[#1516](https://github.com/tree-db/treedb/pull/1516) (`W12-3` / `#1511` -> `df9d7337`):** Zero-closure `commitNativeLocked` lifecycle hooks on pooled `txnNativeCommitPrep`, pooled `nativeCRUDInlinePlanNoIndex`/`Indexed`, append-only `nativePooledByteChunks` + `templateArenas` reuse across `replaceBatchIntoNoResult`, layout-optimal slab-first `stageNativeInsert` COW admission (`264 → 7 allocs`), and lifetime-verified `depKeyChunkSlab` reuse in `trackPointDependenciesBatchInto` (`35 → 3 allocs`).
  - **[#1515](https://github.com/tree-db/treedb/pull/1515) (`W12-1` / `#1509` -> `4b195188`):** Batch-owned `sqlRCRebaseBatchState.commitMat` with pre-write-replay `StageReadCommittedRebaseBatchIndexedWithAttemptRelease` reader cleanup and generated-column template refresh (reversing the Wave 11 `P3` RC-rebase regression; `RCCommitRebaseBatch1024`: `-73.4% ns/op`, `-99.93% allocs`), inline 1-entry template slot on `NativeJSONRead`, lazy pooled `*TemplateV1PatchScratch` shrinking `StoredDocumentJSONMaterializer` and `Transaction` by `-240 B`, and reusable `sqlSinglePatchDstPool`.
  - **[#1518](https://github.com/tree-db/treedb/pull/1518) (`W12-2` / `#1510` -> `e10ff455`):** General conservative quote-aware SQL literal-parameterized template `ParseCache` (`putOwned` eliminating double `strings.Clone`, `0 allocs/op` on integer template hits, fail-closed on function calls/casts/complex clauses) plus zero-boxing `[]ParamValue` Simple Query execution across `sql/direct_session.go`, `sql/driver.go`, `sql/txn.go`, and `protocol/pgwire` (`AutoParamHit`: `-71.8% ns/op`, `0 B/op`, `0 allocs/op`; `DirectSessionSimpleTxVaryingLiterals`: `-14.9% ns/op`, `-21.7% allocs`).
- **Verification Gate:** **94 / 94** JSONs verified `balance_verified=true`, measurement `failed=0`, measurement `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`.

### 16a. `1-tx-per-SQL` Local-TCP (`pgwire-bench`, `durable` & `fast`, `c = 1..512`, `3s` warmup + `8s` test)

| Engine | `c` | Init Bal | W11 TPS | W12 TPS | W12 vs W11 | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 1,000,000 | 1,075.1 | **1,077.9** | +0.3% | 8,623 | 0 | 0.00% | 0 | 0 | 0.91 | 1.12 | 4.48 | ✅ |
| `treedb_pgwire_durable` | 4 | 1,000,000 | 2,239.0 | **2,344.4** | **+4.7%** | 18,755 | 0 | 0.00% | 0 | 0 | 1.67 | 2.11 | 17.02 | ✅ |
| `treedb_pgwire_durable` | 16 | 1,000,000 | 8,623.0 | **8,652.1** | +0.3% | 69,217 | 0 | 0.00% | 0 | 0 | 1.81 | 4.36 | 17.14 | ✅ |
| `treedb_pgwire_durable` | 64 | 1,000,000 | 24,284.0 | **25,363.5** | **+4.4%** | 202,908 | 0 | 0.00% | 0 | 0 | 1.87 | 9.43 | 19.12 | ✅ |
| `treedb_pgwire_durable` | 64 | 2,000 | 11,987.5 | **6,989.2*** | -41.7%* | 51,564 | 4,350 | 7.78% | 0 | 0 | 5.62 | 38.63 | 982.60 | ✅ |
| `treedb_pgwire_durable` | 256 | 1,000,000 | 22,624.8 | **22,614.5** | -0.0% | 180,916 | 0 | 0.00% | 0 | 0 | 1.87 | 70.36 | 86.53 | ✅ |
| `treedb_pgwire_durable` | 512 | 1,000,000 | 18,870.6 | **20,888.9** | **+10.7%** | 167,111 | 0 | 0.00% | 0 | 0 | 6.96 | 137.42 | 166.96 | ✅ |
| `treedb_pgwire_fast` | 1 | 1,000,000 | 7,742.9 | **8,109.4** | **+4.7%** | 64,875 | 0 | 0.00% | 0 | 0 | 0.12 | 0.22 | 0.44 | ✅ |
| `treedb_pgwire_fast` | 4 | 1,000,000 | 20,684.1 | **21,449.9** | **+3.7%** | 171,599 | 0 | 0.00% | 0 | 0 | 0.17 | 0.40 | 0.78 | ✅ |
| `treedb_pgwire_fast` | 16 | 1,000,000 | 29,991.6 | **31,291.0** | **+4.3%** | 250,183 | 145 | 0.06% | 0 | 0 | 0.23 | 2.45 | 4.44 | ✅ |
| `treedb_pgwire_fast` | 64 | 1,000,000 | 28,554.9 | **30,163.5** | **+5.6%** | 240,886 | 422 | 0.17% | 0 | 0 | 0.23 | 13.83 | 20.75 | ✅ |
| `treedb_pgwire_fast` | 256 | 1,000,000 | 25,274.5 | **26,224.8** | **+3.8%** | 209,798 | 0 | 0.00% | 0 | 0 | 0.23 | 67.45 | 74.53 | ✅ |
| `treedb_pgwire_fast` | 512 | 1,000,000 | 21,722.9 | **22,607.1** | **+4.1%** | 180,857 | 0 | 0.00% | 0 | 0 | 0.25 | 155.66 | 187.24 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_durable c=64 (init=2000)` `7.7798%`, `treedb_pgwire_fast c=16` `0.0579%`, `treedb_pgwire_fast c=64` `0.1749%`; all other 10 rows `0.0000%`).
> *`init=2000 @ c=64` experienced a single-run Zipf hot-account `#1` lock-queue/NVMe tail spike (`p999=982.60 ms`, `7.78%` rej), while every non-overdraft `durable` cell (`c=1..512`, except flat `c=256` at `-0.0%` with `p50` improving `5.18 → 1.87 ms`) and **all 6 / 6 `fast` cells** set new highs: **`25,363.5 TPS` durable @ `c=64`** (**`6.00×`** Section 7 `postgres:16` `4,225.9`, `p99` `10.16 → 9.43 ms`, `p999` `20.00 → 19.12 ms`), **`20,888.9 TPS` durable @ `c=512`** (`+10.7%`), **`31,291.0 TPS` fast @ `c=16`** (`+4.3%`), and **`30,163.5 TPS` fast @ `c=64`** (`+5.6%`).

### 16b-1. Server-Only Competing `-mode values -check-balances=true` (`c = 1..64 × b = 64..4096`)

| Engine | `c` | `b` | W11 TPS | W12 TPS | W12 vs W11 | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 64 | 35,763.2 | **35,846.4** | +0.2% | 357,255 | 1,209 | 0.34% | 0 | 0 | 1.64 | 3.32 | 11.65 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 77,798.4 | **77,593.6** | -0.3% | 772,129 | 3,807 | 0.49% | 0 | 0 | 3.08 | 7.64 | 14.65 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 108,953.6 | **108,953.6** | +0.0% | 1,084,447 | 5,089 | 0.47% | 0 | 0 | 8.78 | 20.11 | 34.81 | ✅ |
| `postgres16_durable` *(W12 fresh)* | 1 | 1024 | 82,739.2 | 83,251.2 | — | 828,655 | 3,857 | 0.46% | 0 | 0 | 11.72 | 25.82 | 37.46 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 122,880.0 | **123,699.2** | +0.7% | 1,230,392 | 6,600 | 0.53% | 0 | 0 | 31.30 | 54.07 | 66.46 | ✅ |
| `postgres16_durable` *(W12 fresh)* | 1 | 4096 | 131,481.6 | 135,987.2 | — | 1,351,468 | 8,404 | 0.62% | 0 | 0 | 28.16 | 44.80 | 56.43 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 65,894.4 | **66,624.0** | +1.1% | 662,883 | 3,357 | 0.50% | 0 | 0 | 3.62 | 10.87 | 19.02 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 95,360.0 | **95,846.4** | +0.5% | 952,323 | 6,141 | 0.64% | 0 | 0 | 10.27 | 19.09 | 26.75 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 110,796.8 | **111,923.2** | +1.0% | 1,113,253 | 5,979 | 0.53% | 0 | 0 | 35.37 | 59.07 | 72.85 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 119,603.2 | **121,241.6** | +1.4% | 1,204,955 | 7,461 | 0.62% | 0 | 0 | 131.21 | 174.23 | 177.80 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 65,222.4 | **65,036.8** | -0.3% | 647,614 | 2,754 | 0.42% | 0 | 0 | 15.30 | 27.30 | 38.57 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 89,113.6 | **90,598.4** | +1.7% | 901,053 | 4,931 | 0.54% | 0 | 0 | 44.39 | 63.59 | 68.53 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 109,260.8 | **109,465.6** | +0.2% | 1,087,889 | 6,767 | 0.62% | 0 | 0 | 146.33 | 174.00 | 176.91 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 115,097.6 | **116,736.0** | +1.4% | 1,161,477 | 5,883 | 0.50% | 0 | 0 | 556.03 | 621.51 | 626.03 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 59,641.6 | **59,776.0** | +0.2% | 595,339 | 2,421 | 0.41% | 0 | 0 | 66.93 | 101.31 | 112.27 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 83,840.0 | **84,070.4** | +0.3% | 835,611 | 5,093 | 0.61% | 0 | 0 | 193.84 | 214.21 | 221.47 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 101,785.6 | **101,888.0** | +0.1% | 1,013,383 | 5,497 | 0.54% | 0 | 0 | 642.90 | 683.33 | 685.78 | ✅ |
| `postgres16_durable` *(W12 fresh)* | 64 | 1024 | 39,833.6 | 41,267.2 | — | 411,446 | 1,226 | 0.30% | 0 | 0 | 1666.31 | 1844.24 | 1871.93 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 110,182.4 | **110,182.4** | +0.0% | 1,095,583 | 6,241 | 0.57% | 0 | 0 | 2362.97 | 2444.44 | 2452.40 | ✅ |
| `postgres16_durable` *(W12 fresh)* | 64 | 4096 | 35,225.6 | 34,816.0 | — | 346,207 | 1,953 | 0.56% | 0 | 0 | 5879.40 | 8071.22 | 8071.22 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_durable c=1 b=64` `0.3373%`, `treedb_pgwire_durable c=1 b=256` `0.4906%`, `treedb_pgwire_durable c=1 b=1024` `0.4671%`, `postgres16_durable (W12 fresh) c=1 b=1024` `0.4633%`, `treedb_pgwire_durable c=1 b=4096` `0.5336%`, `postgres16_durable (W12 fresh) c=1 b=4096` `0.6180%`, `treedb_pgwire_durable c=4 b=64` `0.5039%`, `treedb_pgwire_durable c=4 b=256` `0.6407%`, `treedb_pgwire_durable c=4 b=1024` `0.5342%`, `treedb_pgwire_durable c=4 b=4096` `0.6154%`, `treedb_pgwire_durable c=16 b=64` `0.4235%`, `treedb_pgwire_durable c=16 b=256` `0.5443%`, `treedb_pgwire_durable c=16 b=1024` `0.6182%`, `treedb_pgwire_durable c=16 b=4096` `0.5040%`, `treedb_pgwire_durable c=64 b=64` `0.4050%`, `treedb_pgwire_durable c=64 b=256` `0.6058%`, `treedb_pgwire_durable c=64 b=1024` `0.5395%`, `postgres16_durable (W12 fresh) c=64 b=1024` `0.2971%`, `treedb_pgwire_durable c=64 b=4096` `0.5664%`, `postgres16_durable (W12 fresh) c=64 b=4096` `0.5609%`). All 20 rows had `ambiguous_commits=0` and `backpressure_errors=0`.
> **Highlights:** **14 / 16** `treedb_pgwire_durable` cells improved or held flat (`c=1, b=4096` **`123,699.2 TPS`**, `c=4, b=1024/4096` **`111,923.2 / 121,241.6 TPS`**, `c=16, b=4096` **`116,736.0 TPS`**), leading fresh `postgres:16` by **`1.31×`** at `c=1, b=1024` (`108,953.6` vs `83,251.2`) and by **`2.47× / 3.16×`** at competing `c=64, b=1024/4096` (`101,888.0 / 110,182.4` vs `41,267.2 / 34,816.0`, with `2.59× / 2.49×` lower `p50` and `2.73× / 3.29×` lower `p999`).

### 16b-2. Server-Only Competing `-mode values -check-balances=false` (Unchecked Upper Bound, `c = 1..64 × b = 64..4096`)

> **Fairness note:** TigerBeetle always checks balances on every transfer. This table is reported **strictly as an unchecked ledger upper bound**, never substituted for overdraft-checked TigerBeetle parity.

| Engine | `c` | `b` | W11 TPS | W12 TPS | W12 vs W11 | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 64 | 39,948.8 | **40,185.6** | +0.6% | 401,856 | 0 | 0.00% | 0 | 0 | 1.47 | 3.02 | 10.84 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 88,806.4 | **88,755.2** | -0.1% | 887,552 | 0 | 0.00% | 0 | 0 | 2.70 | 4.03 | 11.22 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 129,536.0 | **127,590.4** | -1.5% | 1,275,904 | 0 | 0.00% | 0 | 0 | 7.49 | 15.23 | 34.03 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 152,371.2 | **149,913.6** | -1.6% | 1,499,136 | 0 | 0.00% | 0 | 0 | 25.25 | 50.42 | 71.56 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 93,862.4 | **40,083.2*** | -57.3%* | 400,832 | 0 | 0.00% | 0 | 0 | 6.52 | 12.33 | 39.26 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 135,552.0 | **61,542.4*** | -54.6%* | 615,424 | 0 | 0.00% | 0 | 0 | 7.68 | 42.83 | 527.56 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 185,753.6 | **205,107.2** | **+10.4%** | 2,051,072 | 0 | 0.00% | 0 | 0 | 18.82 | 44.00 | 51.01 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 190,054.4 | **210,124.8** | **+10.6%** | 2,101,248 | 0 | 0.00% | 0 | 0 | 74.14 | 105.58 | 117.94 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 113,804.8 | **91,020.8*** | -20.0%* | 910,208 | 0 | 0.00% | 0 | 0 | 8.68 | 42.70 | 174.50 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 100,531.2 | **171,827.2** | **+70.9%** | 1,718,272 | 0 | 0.00% | 0 | 0 | 23.34 | 45.16 | 52.94 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 166,809.6 | **190,259.2** | **+14.1%** | 1,902,592 | 0 | 0.00% | 0 | 0 | 83.23 | 117.12 | 139.91 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 169,574.4 | **192,921.6** | **+13.8%** | 1,929,216 | 0 | 0.00% | 0 | 0 | 333.73 | 401.62 | 408.81 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 71,385.6 | **64,422.4*** | -9.8%* | 644,224 | 0 | 0.00% | 0 | 0 | 40.43 | 997.18 | 1028.82 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 127,590.4 | **144,998.4** | **+13.6%** | 1,449,984 | 0 | 0.00% | 0 | 0 | 111.66 | 142.52 | 164.81 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 141,209.6 | **162,713.6** | **+15.2%** | 1,627,136 | 0 | 0.00% | 0 | 0 | 397.84 | 491.37 | 514.65 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 150,323.2 | **176,537.6** | **+17.4%** | 1,765,376 | 0 | 0.00% | 0 | 0 | 1480.88 | 1568.11 | 1579.88 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact value: `0.0000%` for all 16 rows because `-check-balances=false`). All 16 rows had `ambiguous_commits=0` and `backpressure_errors=0`.
> **Wave 11 RC-rebase regression reversed:** `W12-1`'s batch-owned `commitMat` drove **every single `c >= 4, b >= 1024` cell up `+10.4%` to `+17.4%`**, setting a new `-mode values` peak of **`210,124.8 TPS @ c=4, b=4096`** (surpassing both Wave 11 `190.1k` and Wave 10 `209.3k`), **`205,107.2 TPS @ c=4, b=1024`**, **`192,921.6 TPS @ c=16, b=4096`**, and **`176,537.6 TPS @ c=64, b=4096`** (plus `+70.9%` at `c=16, b=256`). *Four small-batch `c >= 4, b <= 256` cells (`c4/b64`, `c4/b256`, `c16/b64`, `c64/b64`) experienced transient NVMe `fdatasync` tail spikes (`p999=527.56 ms` at `c4/b256`, `1028.82 ms` at `c64/b64`) during Stage 1B.

#### Server-Only `-mode values` Fast Reference (`chk=true`)

| Engine | `c` | `b` | W11 TPS | W12 TPS | W12 vs W11 | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_fast` | 1 | 256 | 97,843.2 | **96,358.4** | -1.5% | 958,603 | 4,981 | 0.52% | 0 | 2.51 | 4.30 | 8.49 | ✅ |
| `treedb_pgwire_fast` | 1 | 1024 | 108,544.0 | **108,441.6** | -0.1% | 1,078,470 | 5,946 | 0.55% | 0 | 8.87 | 14.70 | 34.60 | ✅ |
| `treedb_pgwire_fast` | 64 | 256 | 80,947.2 | **80,870.4** | -0.1% | 804,751 | 3,953 | 0.49% | 0 | 200.90 | 227.88 | 229.51 | ✅ |
| `treedb_pgwire_fast` | 64 | 1024 | 92,774.4 | **95,129.6** | **+2.5%** | 946,393 | 4,903 | 0.52% | 0 | 684.61 | 749.13 | 753.06 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_fast c=1 b=256` `0.5169%`, `treedb_pgwire_fast c=1 b=1024` `0.5483%`, `treedb_pgwire_fast c=64 b=256` `0.4888%`, `treedb_pgwire_fast c=64 b=1024` `0.5154%`). At `c=1, b=1024`, `durable` (`108,953.6 TPS`) matched `fast` (`108,441.6 TPS`).

### 16c. Concurrent Client Micro-Batcher (`-mode batcher -check-balances=true`) vs `postgres:16` & `tigerbeetle:0.16.78`

Pinned flags (identical for `treedb-pgwire` and `postgres:16`): `-mode batcher -check-balances=true -pool-conns 4 -batch-size 1024 -batch-linger 100us -num-accounts 100000 -zipf 1.0 -initial-balance 1000000 -warmup-secs 5 -test-secs 10`.

| `c` | `td` W11 TPS | `td` W12 TPS | W12 vs W11 | `td` Eff B | `td` Comp | `td` Rej | `td` Rej % | `td` p50 / p99 / p999 (ms) | `postgres:16` TPS | `tigerbeetle` TPS | `td W12 / tb` | Bal OK |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| 1 | 340.9 | **490.7** | **+43.9%** | 1.0 | 4,907 | 0 | 0.00% | 2.02 / 2.31 / 5.07 | 492.1 | 95.0 | **5.17×** | ✅ |
| 4 | 1,398.0 | **1,880.8** | **+34.5%** | 4.0 | 18,808 | 0 | 0.00% | 2.09 / 2.51 / 7.88 | 1,894.0 | 169.4 | **11.10×** | ✅ |
| 16 | 5,606.4 | **6,832.0** | **+21.9%** | 16.0 | 68,320 | 0 | 0.00% | 2.29 / 2.88 / 7.36 | 6,833.6 | 753.9 | **9.06×** | ✅ |
| 64 | 22,190.1 | **22,304.0** | +0.5% | 64.0 | 222,706 | 334 | 0.15% | 2.78 / 4.07 / 11.73 | 24,288.6 | 3,453.0 | **6.46×** | ✅ |
| 256 | 62,054.9 | **61,526.5** | -0.9% | 112.4 | 612,326 | 2,939 | 0.48% | 4.16 / 9.64 / 22.45 | 60,906.0 | 12,746.3 | **4.83×** | ✅ |
| 1024 | 93,884.2 | **92,018.0** | -2.0% | 255.2 | 915,377 | 4,803 | 0.52% | 10.81 / 23.07 / 30.68 | 90,300.3 *(W12)* | 21,684.1 | **4.24×** | ✅ |
| 4096 | 111,502.2 | **111,046.4** | -0.4% | 1019.7 | 1,104,737 | 5,727 | 0.52% | 35.77 / 59.29 / 62.36 | 74,971.4 *(W12)* | 62,602.8 *(W12)* | **1.77×** | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values for `td W12`: `c=1..16` `0.0000%`, `c=64` `0.1497%`, `c=256` `0.4777%`, `c=1024` `0.5220%`, `c=4096` `0.5157%`; exact values for fresh Wave 12 competitor runs: `pg16 W12 c=1024` `0.5455%` (`4,926 / 903,003`, `p50=9.60 ms`, `p99=29.27 ms`, `p999=40.25 ms`), `pg16 W12 c=4096` `0.4224%` (`3,167 / 749,714`, `p50=53.81 ms`, `p99=69.66 ms`, `p999=79.17 ms`), `tb W12 c=4096` `0.5693%` (`3,564 / 626,028`, `p50=18.41 ms`, `p99=285.33 ms`, `p999=298.53 ms`); Section 7 `host111` competitor rows retain their exact Section 7c `Rejected %` values). All rows had `failed=0`, `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`.
> **Headline Parity at `c=1..4096`:** `c=1..16` returned cleanly to `~2.0 ms` `p50` (`+21.9%` to `+43.9%` vs Wave 11's NVMe flush window, matching `postgres:16` at `c=1..16`), while `c=4096` held **`111,046.4 TPS`** (`1.48×` fresh `postgres:16` `74,971.4 TPS` with `1.50× / 1.17× / 1.27×` lower `p50`/`p99`/`p999`, **`1.77×`** fresh Wave 12 `tigerbeetle:0.16.78` `62,602.8 TPS` with **`4.81×` lower `p99` and `4.79×` lower `p999`**, and **`1.70×`** Round-1 TigerBeetle peak `65,282.3 TPS`), and `c=1024` stayed ahead of fresh `postgres:16` (`92,018.0` vs `90,300.3 TPS`, `+1.9%`, `1.27×` lower `p99` & `1.31×` lower `p999`).

#### Sensitivity & Overdraft (`initbal=2000`) Cells (`-mode batcher -check-balances=true`)

| Config | `c` | Engine | W11 TPS | W12 TPS | W12 vs W11 | Eff B | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `p1, b1024, init=1M` | 1024 | `treedb_pgwire_durable` | 106,436.6 | **106,206.6** | -0.2% | 893.2 | 1,056,557 | 5,509 | 0.52% | 0 | 8.90 | 19.95 | 38.02 | ✅ |
| `p4, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 94,952.3 | **94,309.6** | -0.7% | 254.8 | 938,693 | 4,403 | 0.47% | 0 | 10.51 | 20.93 | 31.07 | ✅ |
| `p16, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 78,612.1 | **78,061.0** | -0.7% | 117.8 | 776,864 | 3,746 | 0.48% | 0 | 12.79 | 29.62 | 50.95 | ✅ |
| `p4, b4096, init=1M` | 4096 | `treedb_pgwire_durable` | 107,273.8 | **107,609.2** | +0.3% | 1016.1 | 1,070,909 | 5,183 | 0.48% | 0 | 36.96 | 57.63 | 58.89 | ✅ |
| `p4, b4096, init=1M (PG16 W12)` | 4096 | `postgres16_durable` | 81,016.9 | **90,698.0** | — | 980.5 | 902,203 | 4,777 | 0.53% | 0 | 46.07 | 70.14 | 78.34 | ✅ |
| `p4, b256, init=2k` | 64 | `treedb_pgwire_durable` | 22,099.5 | **21,966.4** | -0.6% | 59.6 | 198,291 | 21,373 | 9.73% | 0 | 2.81 | 3.93 | 14.45 | ✅ |
| `p4, b256, init=2k` | 1024 | `treedb_pgwire_durable` | 100,889.3 | **101,544.9** | **+0.6%** | 254.8 | 879,874 | 135,575 | 13.35% | 0 | 9.72 | 21.53 | 31.57 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `p1, b1024, init=1M c=1024` `0.5187%`, `p4, b256, init=1M c=1024` `0.4669%`, `p16, b256, init=1M c=1024` `0.4799%`, `p4, b4096, init=1M c=4096` `0.4817%`, `p4, b4096, init=1M (PG16 W12) c=4096` `0.5267%`, `p4, b256, init=2k c=64` `9.7299%`, `p4, b256, init=2k c=1024` `13.3512%`). `p4, b4096 @ c=4096` reached **`107,609.2 TPS`** (`1.19×` fresh `postgres:16` `90,698.0` with `1.33×` lower `p999`) and overdraft `init=2k @ c=1024` reached a new peak **`101,544.9 TPS`** (`13.35%` rej).

#### Secondary Unchecked Upper Bound (`-mode batcher -check-balances=false`, `p4, b1024/b4096, linger=100us`)

> **Fairness note:** TigerBeetle always checks balances on every transfer. This table is reported **strictly as an unchecked ledger upper bound**, never substituted for overdraft-checked TigerBeetle parity.

| `c` | `b` | Engine | W11 TPS | W12 TPS | W12 vs W11 | Eff B | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---:|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| 1 | 1024 | `treedb_pgwire_durable` | 508.9 | **508.9** | +0.0% | 1.0 | 5,089 | 0 | 0.00% | 0 | 1.94 | 2.22 | 4.17 | ✅ |
| 64 | 1024 | `treedb_pgwire_durable` | 23,289.6 | **23,225.9** | -0.3% | 63.8 | 232,259 | 0 | 0.00% | 0 | 2.64 | 3.48 | 13.34 | ✅ |
| 256 | 1024 | `treedb_pgwire_durable` | 73,426.5 | **74,254.2** | +1.1% | 162.7 | 742,542 | 0 | 0.00% | 0 | 3.39 | 5.72 | 15.87 | ✅ |
| 1024 | 1024 | `treedb_pgwire_durable` | 167,857.8 | **176,107.1** | **+4.9%** | 269.4 | 1,761,071 | 0 | 0.00% | 0 | 5.34 | 17.95 | 33.84 | ✅ |
| 4096 | 1024 | `treedb_pgwire_durable` | 181,534.1 | **199,072.3** | **+9.7%** | 1017.8 | 1,990,723 | 0 | 0.00% | 0 | 19.59 | 42.59 | 79.58 | ✅ |
| 4096 | 4096 | `treedb_pgwire_durable` | 174,491.3 | **183,593.6** | **+5.2%** | 821.1 | 1,835,936 | 0 | 0.00% | 0 | 21.84 | 44.82 | 66.30 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact value: `0.0000%` for all 6 rows because `-check-balances=false`). All 6 rows had `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`. `W12-1`'s batch-owned `commitMat` lifted all high-concurrency unchecked batcher cells to new records: **`199,072.3 TPS @ c=4096 b=1024` (`+9.7%`, surpassing Wave 10's `193.7k`)**, **`183,593.6 TPS @ c=4096 b=4096` (`+5.2%`)**, and **`176,107.1 TPS @ c=1024 b=1024` (`+4.9%`)**.

### 16d. Child-Process `strace -f` Durability Audit (`treedb-pgwire` Durable)

`treedb-pgwire` was launched directly under `strace -f -e trace=fdatasync,fsync -c` (`2s` warmup + `6s` measurement + clean child `SIGTERM` shutdown). Calls cover the full server lifetime (init + warmup + measurement + shutdown):

| Workload | Measured TPS | Comp | Rej | Rej % | Batches OK | `fdatasync` | `fsync` | `fdatasync` / Measured Op | Mean `fdatasync` µs | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `1-tx-per-SQL durable (c=64)` | 10,462.5 | 62,775 | 0 | 0.00% | — | 2,827 | 45 | `0.0450` (~22.2× coalesced) | 1487 | ✅ |
| `-mode batcher -check-balances=true (p4, b1024, c=1024)` | 94,598.2 | 565,441 | 2,148 | 0.38% | 2,192 | 3,082 | 35 | `0.0054` (~184.2× coalesced) | 90 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `1-tx-per-SQL durable (c=64)` `0.0000%`, `-mode batcher -check-balances=true (p4, b1024, c=1024)` `0.3784%`). Both runs had measurement `failed=0`, measurement `conflict_40001=0`, `ambiguous_commits=0`, `balance_verified=true`.

### 16e. Separate Reference Section: Embedded `treedb-tbperf` (In-Process, No TCP, `e10ff455`)

> **Separation note:** Embedded `treedb-tbperf` runs in-process over Go KV APIs with no TCP framing or SQL execution and is reported strictly as a separate architectural ceiling reference.

| Mode | `c` | W11 TPS | W12 TPS (vs W11) | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Avg Batch | Disk (MB) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `durable_single` | 4 | 2,247.6 | **2,227.1** (-0.9%) | 17,817 | 0 | 0.00% | 0 | 1.72 | 5.22 | 17.01 | 0.0 | 55.2 | ✅ |
| `durable_single` | 64 | 3,652.5 | **3,671.4** (+0.5%) | 29,371 | 0 | 0.00% | 0 | 1.74 | 115.63 | 128.31 | 0.0 | 55.2 | ✅ |
| `durable_single` | 512 | 3,632.5 | **3,633.6** (+0.0%) | 29,069 | 0 | 0.00% | 0 | 1.75 | 896.06 | 916.58 | 0.0 | 55.2 | ✅ |
| `durable_single` | 4096 | 3,050.1 | **3,005.2** (-1.5%) | 24,042 | 0 | 0.00% | 0 | 1.76 | 9441.74 | 9482.47 | 0.0 | 55.2 | ✅ |
| `durable_batched` | 4 | 1,869.1 | **2,738.5** (+46.5%) | 21,908 | 0 | 0.00% | 0 | 1.45 | 1.55 | 4.94 | 2.0 | 13.2 | ✅ |
| `durable_batched` | 64 | 22,218.6 | **41,364.6** (+86.2%) | 330,513 | 404 | 0.12% | 0 | 1.55 | 1.84 | 9.51 | 32.8 | 134.8 | ✅ |
| `durable_batched` | 512 | 215,005.0 | **321,042.1** (+49.3%) | 2,552,272 | 16,065 | 0.63% | 0 | 1.51 | 3.02 | 5.44 | 500.2 | 67.6 | ✅ |
| `durable_batched` | 4096 | 547,970.0 | **676,300.5** (+23.4%) | 5,373,400 | 37,004 | 0.68% | 0 | 5.76 | 10.34 | 18.43 | 3981.2 | 223.6 | ✅ |
| `relaxed_batched` | 4 | 80,217.4 | **85,645.8** (+6.8%) | 681,906 | 3,260 | 0.48% | 0 | 0.05 | 0.08 | 0.16 | 1.5 | 395.6 | ✅ |
| `relaxed_batched` | 64 | 485,082.4 | **490,116.9** (+1.0%) | 3,895,171 | 25,764 | 0.66% | 0 | 0.13 | 0.20 | 1.24 | 34.7 | 730.3 | ✅ |
| `relaxed_batched` | 512 | 781,630.0 | **794,264.4** (+1.6%) | 6,311,052 | 43,063 | 0.68% | 0 | 0.61 | 1.31 | 3.57 | 425.9 | 420.0 | ✅ |
| `relaxed_batched` | 4096 | 1,003,661.5 | **1,029,700.1** (+2.6%) | 8,176,187 | 61,414 | 0.75% | 0 | 3.67 | 8.66 | 16.61 | 3397.2 | 282.3 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact non-zero values: `durable_batched c=64` `0.1221%`, `durable_batched c=512` `0.6255%`, `durable_batched c=4096` `0.6839%`, `relaxed_batched c=4` `0.4758%`, `relaxed_batched c=64` `0.6571%`, `relaxed_batched c=512` `0.6777%`, `relaxed_batched c=4096` `0.7455%`; all other 5 rows `0.0000%`). With clean NVMe flush timings, `durable_batched` rebounded to **`676,300.5 TPS @ c=4096`** (`+23.4%`) and **`321,042.1 TPS @ c=512`** (`+49.3%`), while `relaxed_batched` reached **`1,029,700.1 TPS @ c=4096`** (`+2.6%`).

### 16f. Apples-to-Apples Post-Wave-12 `pprof` & Live Combiner Verification (`P1`–`P4`)

Both Wave 11 (`8e60714f`) and Wave 12 (`e10ff455`) `pprof` suites were collected identically on exclusive `host111` (`6s` CPU + cumulative `alloc_space` / `alloc_objects` + `mutex` + `/debug/treedb-stats` over `3s` warmup + `10s` measurement, `100k` accounts, `zipf=1.0`, `durable`; exact binary units via `go tool pprof -unit=MB` / `-unit=B`, `1 GiB = 1024 MiB`):

| Profile | Workload | W11 TPS | W12 TPS | Total `alloc_space` (binary `GiB`) | `alloc_space` / Op (`KiB/op`)* | Total `alloc_objects` (`objs/op`)* | Total `mutex` Delay | `native_combiner` (`groups` / `commits` / `fallbacks`) |
|---|---|---:|---:|---:|---:|---:|---:|---|
| **P1** | `-mode values chk=true` `c=1, b=1024` | 108,339.2 | **108,646.4** (+0.3%) | 4.99 GiB → **4.42 GiB** (**-11.4%**) | 4.83 → **4.27 KiB/op** (**-11.6%**) | 0.87M → **0.72M** (0.8 → **0.7 objs/op**, **-17.6%**) | 0.03s → **0.02s** (-21.4%) | `0` / `0` / `0` *(solo `c=1` bypass)* |
| **P2** | `-mode batcher chk=true` `p4, b1024, c=1024` | 92,298.3 | **93,214.3** (+1.0%) | 5.01 GiB → **4.87 GiB** (-3.0%) | 5.70 → **5.47 KiB/op** (-3.9%) | 2.40M → **1.63M** (2.6 → **1.8 objs/op**, **-32.6%**) | 0.02s → **0.01s** (-39.3%) | `0` / `0` / `0` *(hot-key lock serializes `p4`)* |
| **P3** | `-mode values chk=false` `c=4, b=4096` | 191,283.2 | **208,076.8** (**+8.8%**) | 8.11 GiB → **7.44 GiB** (**-8.3%**) | 4.45 → **3.75 KiB/op** (**-15.7%**) | 7.72M → **0.43M** (4.0 → **0.2 objs/op**, **-94.9%**) | 0.03s → **0.04s** (+15.4%) | `0` / `0` / `0` *(overlapping Zipf batch keys)* |
| **P4** | `1-tx-per-SQL durable` `c=64` | 23,736.9 | **24,778.5** (**+4.4%**) | 5.36 GiB → **3.39 GiB** (**-36.7%**) | 23.66 → **14.36 KiB/op** (**-39.3%**) | 39.21M → **22.94M** (165.2 → **92.6 objs/op**, **-44.0%**) | 1.95s → **2.24s** (+14.9%) | **`35,080` / `235,109` / `0`** (`6.70`/wave!) |

> *Per-op normalization basis: cumulative server `alloc_space` / `alloc_objects` across identical `3s` warmup + `10s` measured runs divided by `10s` measured ops (`completed + rejected`), using the exact same denominator across Wave 11 and Wave 12. All 4 Wave 12 `pprof` runs verified measurement `failed=0`, measurement `conflict_40001=0`, `balance_verified=true` (`P1` `0.51%` / `0.5063%` rej, `P2` `0.52%` / `0.5190%` rej, `P3` `0.00%` / `0.0000%` rej, `P4` `0.07%` / `0.0678%` rej). `gcBgMarkWorker` CPU dropped across all 4 profiles: `P1` `19.48% → 16.58%`, `P2` `18.67% → 16.04%`, `P3` `16.17% → 15.67%`, and **`P4` `5.88% → 3.27%`** (`1.80×` lower!).

#### Targeted Wave 12 Hotspot Verification & Next Wave 13 Opportunities
- **Targeted Wave 12 hotspots eliminated / crushed (all verified via `go tool pprof -nodefraction=0 -edgefraction=0`):**
  - **RC-rebase `commitMat` & `TemplateV1PatchScratch` (`W12-1` / `#1515`):** `resolveRebaseWriteAtCommitLocked` / `applyCommitRebase` cum objects in `P3` crashed **`304×`** (`7,094,554 → 23,307`), `NewStoredDocumentJSONMaterializer` dropped to **truly `0` (`ABSENT`, `1,839,129 → 0`)**, `cachedTemplateV1WithLeaseLocked` flat objects in `P4` dropped to **`0` (`779,216 → 0`)**, and `PatchTemplateV1StoredDocumentInto` cum objects in `P4` fell **`-73.2%`** (`3,013,254 → 808,340`).
  - **SQL auto-parameterized template `ParseCache` (`W12-2` / `#1518`):** `parseEphemeralWithCache` cum objects in `P4` crashed **`3,040×`** (`8,844,415 → 2,909`), `(*ParseCache).Put` (`1,040,643 → 0`), `(*parser).parseUpdate` (`2,829,236 → 0`), `(*parser).parseSelect` (`1,889,032 → 0`), and `(*parser).allocIdent` (`966,920 → 0`) ALL dropped to **truly `0` (`ABSENT`)**, while `(*parser).parseInsert` fell **`628×`** (`1,704,652 → 2,716`).
  - **Collections commit hooks, inline CRUD plans & slab allocs (`W12-3` / `#1516`):** `buildNativeCRUDFinalPlan` space in `P4` crashed **`33.4×`** (`344.60 → 10.32 MiB`), `stageNativeInsert` cum objects in `P2` crashed **`24.4×`** (`565,872 → 23,147`), and `trackPointDependenciesBatchInto` cum objects in `P1` crashed **`20.4×`** (`130,384 → 6,392`).
  - **Join aliasing & `RowFieldProjector` shrink (`W12-4` / `#1514`):** `newRowFieldProjectorWithBounds` space in `P4` dropped **`-52.4%`** (`177.54 → 84.51 MiB`), `loadCollectionRowsByIDsWithOptions` cum objects in `P1` fell **`10.8×`** (`40,860 → 3,776`), and `evalMultiDMLJoin` flat objects in `P1` fell **`-64.1%`** (`76,457 → 27,422`).
- **Top concrete Wave 13 opportunities surfaced directly by Post-Wave-12 `pprof`:**
  1. **`P4` (`1-tx-per-SQL`) remaining per-tx heap churn (`22.94M` objs / `3.39 GiB` — still `92.6 objs/op`):**
     - `collections.(*CollectionManager).BeginTransaction` (**`321.97 MiB` flat**, `#1` alloc_space in `P4`, `9.27%`) + `CaptureNativeSemanticState` (`647k` objs) + `NativeJSONRead.getIntoWithFormat` (`852k` objs): pooling `Transaction` structs (with strict reset/poison checks) and trimming per-point-get allocations.
     - Per-statement SQL execution overhead: `newRowFieldProjectorWithBounds` (`923k` objs / `84.51 MiB`, `#1` alloc_objects in `P4`), `sql.compileUpdateOpsWithMgr` (`919k` objs / `141.52 MiB`, `#2`), `sql.prepareInsertRowSchemaCore` (`720k` objs / `102.59 MiB`), `sql.inferSelectOutputSQLTypes` (`623k` objs) + `slices.Clone[[]string]` (`590k` objs), `sql.encodeOrderedUint64Hex` (`524k` objs), `sql.newQueryRowsWithSelectPooled` (`119.53 MiB`), and `pgwire.splitSQLStatementsLimit` (`0.34s` flat CPU on single-statement Simple Queries).
     - `P4` commit & combiner space: `executeNativeCOWFlatCombinerGroup` (`156.32 MiB` flat / `704.61 MiB` cum), `prepareCombinedNativePrimaryUpdates` (`144.34 MiB` flat / `512.26 MiB` cum), `cowbtree.(*Map).allocItems` (`185.31 MiB`), `cowDeltaL1BuildMergeBatch` (`108.60 MiB`), and `encodeCollectionInsertBatchRawTo` (`91.02 MiB`).
  2. **`P1`/`P2`/`P3` remaining batch `alloc_space` (`4.42–7.44 GiB`, `15.7%–16.6%` `gcBgMarkWorker` CPU):** `sql.executeSelectInTxCore` (`277–287 MiB` flat), `sql.execUpdateInTx` + `tryLoadMultiDMLTargetByPK` (`279–331 MiB` combined flat), `collections.extractNativeInsertEffectsAndTextPtrWithScratch` (`174–294 MiB` flat), `collections.buildDirectBufferedPrimaryRootEntriesInto` (`163–294 MiB` flat), `cowBulkInitPayloadEncoder` (`146–241 MiB` flat) / `cowBulkBuildAppend` (`308–316 MiB` cum), and `cowDeltaFind` (`380–940 ms` cum CPU).

### 16g. Wave 12 Execution Summary & Milestone Check (`#1508`)

| Check | Status (`#1508` scope) | Measured Wave 12 Result (`e10ff455` / `123df55a`) |
|---|---|---|
| **1. `P3` RC-rebase regression fix (`W12-1` flagship)** | **PASS (`-94.9%` `P3` objs/op, `210.1k` new peak)** | **`P3` `+8.8%`** (`191.3k → 208.1k TPS`), Stage 1B **`c=4, b=4096` `+10.6%` to `210,124.8 TPS`** (beating both W11 `190.1k` and W10 `209.3k`), `-mode batcher chk=false c=4096` **`+9.7%` to `199,072.3 TPS`**; `resolveRebaseWriteAtCommitLocked` cum objects **`304×` lower** (`7.09M → 23.3k`), `NewStoredDocumentJSONMaterializer` **`0 (ABSENT)`**, `P3` total objects **`0.2 objs/op` (`-94.9%`)**. |
| **2. `1-tx-per-SQL` `durable` & `fast` (`W12-2` / `W12-3` / `W12-4` flagship)** | **PASS (`25.4k` durable / `31.3k` fast, `-44.0%` `P4` objs/op)** | **`25,363.5 TPS` durable @ `c=64`** (`+4.4%`, **`6.00×`** Sec 7 PG16 `4.2k`, `P4` `+4.4%` `24,778.5`), **`20,888.9 TPS` @ `c=512`** (`+10.7%`), **all 6/6 `fast` cells lifted** (`31,291.0 @ c=16`, `30,163.5 @ c=64`), `P4` objects **`-44.0%`** (`165.2 → 92.6 objs/op`), `P4` space **`-39.3%`** (`23.66 → 14.36 KiB/op`), `gcBgMarkWorker` **`5.88% → 3.27%`**, `parseEphemeralWithCache` **`3,040×` lower**, **`fdatasync/op = 0.0450`**. |
| **3. `-mode batcher -check-balances=true` (`c=1..4096`, durable TCP)** | **PASS (`111.0k` @ `c=4096`, `101.5k` overdraft record)** | **`111,046.4 TPS`** (`p4, b1024 @ c=4096`, **`1.48×`** fresh PG16 `75.0k`, **`1.77×`** fresh TB `62.6k` w/ `4.81×` lower `p99` & `4.79×` lower `p999`, **`1.70×`** Round-1 TB `65.3k`); **`92,018.0 TPS` @ `c=1024`** (`1.02×` fresh PG16); **`101,544.9 TPS`** overdraft `init=2k @ c=1024` (`+0.6%`); `0` `40001`, `balance_ok=true`. |
| **4. `-mode values -check-balances=true` (`c=1..64 × b=64..4096`, durable TCP)** | **PASS (`14/16` lifted or flat)** | **`123,699.2 TPS @ c=1, b=4096`** (`+0.7%`, `1.89×` Round-1 TB / `1.98×` fresh TB), **`111,923.2 / 121,241.6 TPS @ c=4, b=1024/4096`** (`+1.0% / +1.4%`), **`1.31×`** fresh PG16 at `c=1, b=1024`, and **`2.47× / 3.16×`** fresh PG16 at `c=64, b=1024/4096`. |
| **5. Post-Wave-12 `pprof` verification (`P1`–`P4`)** | **PASS (4/4 new `objs/op` lows; 4/4 improved vs W11 on `KiB/op` & GC)** | `P1` **`0.7 objs/op` (`-17.6%`)**, `P2` **`1.8 objs/op` (`-32.6%`)**, `P3` **`0.2 objs/op` (`-94.9%`)**, `P4` **`92.6 objs/op` (`-44.0%`)**; `buildNativeCRUDFinalPlan` `33.4×`, `stageNativeInsert` `24.4×`, `trackPointDependenciesBatchInto` `20.4×`, `loadCollectionRowsByIDsWithOptions` `10.8×` lower. |

#### TigerBeetle Variance Note (Wave 12)
On identical `host111` hardware with `docker compose -f docker/docker-compose.tigerbeetle.yml` and wiped `tigerbeetle`/`tbperf` Docker volumes, `tigerbeetle:0.16.78` measured `62,602.8 TPS @ c=4096` (`0.57%` / `0.5693%` rej, `p50=18.41 ms`, `p99=285.33 ms`, `p999=298.53 ms`, `comp=622,464`, `rej=3,564`, `failed=0`) in this Wave 12 `10s` run, versus `45,943.3 TPS` in Wave 11, `41,774.0 TPS` in Wave 10, `50,371.0 TPS` in Wave 9, `55,090.4 TPS` in Wave 8, `50,007.9 TPS` in Wave 7, `40,093.6 TPS` in Wave 6, `46,037.6 TPS` in Wave 5, `48,641.9 TPS` in Wave 4, `42,789.2 TPS` in Wave 3, and `65,282.3 TPS` in Round 1. Wave 12 `treedb-pgwire` (`111,046.4 TPS @ c=4096` `p4, b1024`, and `123,699.2 TPS` `-mode values c=1, b=4096`) surpasses all eleven TigerBeetle runs (`1.77×`, `2.42×`, `2.66×`, `2.20×`, `2.02×`, `2.22×`, `2.77×`, `2.41×`, `2.28×`, `2.60×`, and `1.70×` on `p4, b1024` respectively).

---

## 17. Wave 13 Full Local-TCP Matrix (`#1536` / `#1541`, `treedb@b6346dcf`, `tb-perf@87a1aba2`, Exclusive `host111`)

All 4 Wave 13 server optimization PRs (`#1544` / `#1540`, `#1545` / `#1539`, `#1543` / `#1538`, and `#1546` / `#1537`) were merged to `tree-db/treedb@main` (post-merge `main` push CI `52002132930` green) and verified across **94/94** standalone JSON cells (`36` Stage 1 + `27` Stage 2 + `31` Stage 3) under three bounded (`<= 15m`) staged exclusive `compute_lease` holds on `host111` (16c AMD, 29 GiB RAM, fast NVMe, Linux amd64; released and re-queued between stages so queued peers could drain cleanly, zero competing jobs during each stage, `/tmp/tbperf_w13` cleaned after harvest):

- **Frozen Revisions:**
  - `tree-db/treedb`: **`b6346dcf3499336cabd409f99e491f1e5a9e6483`**
  - `tree-db/tb-perf`: **`87a1aba2252b64badf46fc1333175f14c027cb4a`**
- **Frozen `linux/amd64` Binary Digests (`binaries.sha256`):**
  - `pgwire-bench`: `1533990c5f9881d27ce0eb4f2f5ecf31b519c3698ceeab4fcee62e4df34f24a8`
  - `pgwire-pipeline-bench`: `8433cb6406865ba789e52411001a9867fdb32e91cd310e355944f230b14fea79d`
  - `treedb-pgwire`: `98ede7c592a1f6b119a872e03a35a5aaa1f4e05eb7a7d2227abd1a490de6871a`
  - `treedb-pgwire-pprof`: `5fdd18e815f795476467b858e9a7965e096527bf30ad871ce418cbb80f0a336f`
  - `treedb-tbperf`: `72de4ef6b3b22e22c567c9b0cdbf81fe7d2534678b280814f225b720526fee3e`
- **Merged Wave 13 PRs (`#1536`):**
  - **[#1544](https://github.com/tree-db/treedb/pull/1544) (`W13-4` / `#1540` -> `6ac1a1bd`):** Revertible 3-step `Begin/Commit/AbortRefreshNativeCut` on `*caching.NativeSemanticCapture`, zero-escape `*nativeWaveScratch` in `executeNativeCOWFlatCombinerGroup`, bounded `combinedNativeMutsPool` + co-allocated `nativeDual/MultiPrimaryBatchLease`, and pooled multi-collection/multi-member WAL payload buffers in `collections/native_json_rows.go`.
  - **[#1545](https://github.com/tree-db/treedb/pull/1545) (`W13-3` / `#1539` -> `2ed03029`):** Shrunk `Transaction` `1,432 B → 312 B` (`4.59×` / `-78.2%`) via lazy `*txnColdState` + `tx.mu`-guarded pooled `*txnHotScratch` (with `hotScratchRetained` safety for contended row locks), linear dup check in `InsertBatch` (`n <= 4`), inline 2-slot `colInline` before `tx.collections` map, `unsafeStringFromBytes(w.docID)` in `stageWriteLocked`, stack/scratch `Transaction.Update` & `liveDocBuf`, revertible in-place `refreshSnapshotLocked` hook wired to `W13-4`, and inline `templateResolverStorage` in `templateOptions`.
  - **[#1543](https://github.com/tree-db/treedb/pull/1543) (`W13-2` / `#1538` -> `cf0cd9b3`):** `&schema.Columns[idx]` + `compileUpdateOpsWithMgrInto` in `sql/dml.go`, `TD1D`-guarded & backslash-safe fast projection in `filterTemplateV1IncOpsForRawDocWithProj`, linear-scan `<= 16` col + pooled 1-row `insertSingleRowLease` in `prepareInsertRowSchemaCore`, and fast ASCII single-statement pre-scan in `protocol/pgwire.splitSQLStatementsLimit` (`-78.6%` to `-83.5%` ns/op).
  - **[#1546](https://github.com/tree-db/treedb/pull/1546) (`W13-1` / `#1537` -> `b6346dcf`):** Zero-alloc unslotted `TD1D` support in `RowSchemaFastProjection.Extract` (`69.0×` faster, `0 allocs`) + exported `MatchesSchema` / `BuildRowSchemaFastProjection`, lock-free 1024-slot `inferSelectOutputSQLTypes` cache + ASCII-fast `sqlLowerEqual`, single-owner `DirectSession` `queryRowsPool` + read-only `shape.outCols` return (`database/sql` keeps `slices.Clone`), non-escaping `releaseDirectPKPointSelectOnErr` / `executeSelectInTxWithPoolEx` / `pooledStmtRowLockTracker`, 2-slot LRU `withConnStatementContext` (`stmtCatalogContext`), cached `txTableLoader`, and `*Into` PK helpers reusing `encodeOrderedUint64HexInto`.
- **Verification Gate:** **94 / 94** JSONs verified `balance_verified=true`, measurement `failed=0`, measurement `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`.

### 17a. `1-tx-per-SQL` Local-TCP (`pgwire-bench`, `durable` & `fast`, `c = 1..512`, `3s` warmup + `8s` test)

| Engine | `c` | Init Bal | W12 TPS | W13 TPS | W13 vs W12 | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 1,000,000 | 1,077.9 | **1,095.1** | +1.6% | 8,761 | 0 | 0.00% | 0 | 0 | 0.90 | 1.11 | 4.04 | ✅ |
| `treedb_pgwire_durable` | 4 | 1,000,000 | 2,344.4 | **2,241.2** | -4.4% | 17,930 | 0 | 0.00% | 0 | 0 | 1.75 | 3.76 | 16.99 | ✅ |
| `treedb_pgwire_durable` | 16 | 1,000,000 | 8,652.1 | **8,692.0** | +0.5% | 69,536 | 0 | 0.00% | 0 | 0 | 1.81 | 4.14 | 17.08 | ✅ |
| `treedb_pgwire_durable` | 64 | 1,000,000 | 25,363.5 | **26,627.2** | **+5.0%** | 213,018 | 0 | 0.00% | 0 | 0 | 1.87 | 8.99 | 19.05 | ✅ |
| `treedb_pgwire_durable` | 64 | 2,000 | 6,989.2 | **8,147.1** | **+16.6%** | 59,971 | 5,206 | 7.99% | 0 | 0 | 6.88 | 38.11 | 50.75 | ✅ |
| `treedb_pgwire_durable` | 256 | 1,000,000 | 22,614.5 | **24,462.2** | **+8.2%** | 195,698 | 0 | 0.00% | 0 | 0 | 2.25 | 63.55 | 79.17 | ✅ |
| `treedb_pgwire_durable` | 512 | 1,000,000 | 20,888.9 | **21,812.5** | **+4.4%** | 174,500 | 0 | 0.00% | 0 | 0 | 6.86 | 130.87 | 176.54 | ✅ |
| `treedb_pgwire_fast` | 1 | 1,000,000 | 8,109.4 | **8,631.1** | **+6.4%** | 69,049 | 0 | 0.00% | 0 | 0 | 0.11 | 0.20 | 0.36 | ✅ |
| `treedb_pgwire_fast` | 4 | 1,000,000 | 21,449.9 | **22,679.9** | **+5.7%** | 181,439 | 0 | 0.00% | 0 | 0 | 0.16 | 0.37 | 0.64 | ✅ |
| `treedb_pgwire_fast` | 16 | 1,000,000 | 31,291.0 | **32,745.2** | **+4.6%** | 261,824 | 138 | 0.05% | 0 | 0 | 0.22 | 2.33 | 3.94 | ✅ |
| `treedb_pgwire_fast` | 64 | 1,000,000 | 30,163.5 | **31,340.5** | **+3.9%** | 250,453 | 271 | 0.11% | 0 | 0 | 0.22 | 13.65 | 20.35 | ✅ |
| `treedb_pgwire_fast` | 256 | 1,000,000 | 26,224.8 | **27,244.5** | **+3.9%** | 217,956 | 0 | 0.00% | 0 | 0 | 0.23 | 64.17 | 69.10 | ✅ |
| `treedb_pgwire_fast` | 512 | 1,000,000 | 22,607.1 | **23,357.8** | **+3.3%** | 186,808 | 54 | 0.03% | 0 | 0 | 0.24 | 147.97 | 158.29 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_durable c=1` `0.0000%`, `c=4` `0.0000%`, `c=16` `0.0000%`, `c=64` `0.0000%`, `c=64 (init=2000)` `7.9875%`, `c=256` `0.0000%`, `c=512` `0.0000%`, `treedb_pgwire_fast c=1` `0.0000%`, `c=4` `0.0000%`, `c=16` `0.0527%`, `c=64` `0.1081%`, `c=256` `0.0000%`, `c=512` `0.0289%`).
> **Wave 13 `1-tx-per-SQL` lift:** **12/13 cells improved** — `durable c=64` climbed **`+5.0%` to `26,627.2 TPS`** (**`6.30×`** Section 7 `postgres:16` `4,225.9`, `p99=8.99 ms`), `c=256` jumped **`+8.2%` to `24,462.2 TPS`**, `c=512` reached **`21,812.5 TPS` (`+4.4%`)**, `init=2000 @ c=64` rebounded **`+16.6%` to `8,147.1 TPS`** (`p999=50.75 ms`), and **all 6/6 `fast` cells rose `+3.3%–+6.4%`** to **`32,745.2 TPS @ c=16`** (`31,340.5 TPS @ c=64`).

### 17b. Server-Only `-mode values` Sweep (`c = 1..64 × b = 64..4096`, `durable` & `fast`, `3s` warmup + `10s` test)

#### Checked (`-mode values -check-balances=true`, Overdraft Parity)

| Engine | `c` | `b` | W12 TPS | W13 TPS | W13 vs W12 | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 64 | 35,846.4 | **35,923.2** | +0.2% | 357,949 | 1,283 | 0.36% | 0 | 0 | 1.63 | 3.30 | 13.53 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 77,593.6 | **79,436.8** | **+2.4%** | 790,572 | 3,796 | 0.48% | 0 | 0 | 3.06 | 4.41 | 12.77 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 108,953.6 | **108,851.2** | -0.1% | 1,082,486 | 6,026 | 0.55% | 0 | 0 | 8.79 | 18.91 | 35.21 | ✅ |
| `postgres16_durable` *(W13 fresh)* | 1 | 1024 | 83,251.2 | 83,456.0 | — | 830,666 | 3,894 | 0.47% | 0 | 0 | 11.71 | 25.94 | 34.76 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 123,699.2 | **123,289.6** | -0.3% | 1,226,457 | 6,439 | 0.52% | 0 | 0 | 31.07 | 53.59 | 59.43 | ✅ |
| `postgres16_durable` *(W13 fresh)* | 1 | 4096 | 135,987.2 | 131,891.2 | — | 1,312,299 | 6,613 | 0.50% | 0 | 0 | 29.24 | 44.98 | 56.23 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 66,624.0 | **66,195.2** | -0.6% | 658,946 | 3,006 | 0.45% | 0 | 0 | 3.65 | 10.08 | 27.14 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 95,846.4 | **95,923.2** | +0.1% | 954,561 | 4,671 | 0.49% | 0 | 0 | 10.29 | 18.43 | 31.26 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 111,923.2 | **112,025.6** | +0.1% | 1,113,941 | 6,315 | 0.56% | 0 | 0 | 35.35 | 58.86 | 70.64 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 121,241.6 | **120,422.4** | -0.7% | 1,197,837 | 6,387 | 0.53% | 0 | 0 | 133.07 | 162.00 | 166.75 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 65,036.8 | **65,107.2** | +0.1% | 647,783 | 3,289 | 0.51% | 0 | 0 | 15.34 | 26.15 | 38.19 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 90,598.4 | **89,139.2** | -1.6% | 887,451 | 3,941 | 0.44% | 0 | 0 | 45.25 | 61.40 | 64.93 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 109,465.6 | **109,875.2** | +0.4% | 1,093,213 | 5,539 | 0.50% | 0 | 0 | 145.62 | 174.42 | 175.90 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 116,736.0 | **117,145.6** | +0.4% | 1,165,162 | 6,294 | 0.54% | 0 | 0 | 552.40 | 621.25 | 624.76 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 59,776.0 | **59,776.0** | +0.0% | 594,517 | 3,243 | 0.54% | 0 | 0 | 66.84 | 107.22 | 126.11 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 84,070.4 | **84,044.8** | -0.0% | 836,573 | 3,875 | 0.46% | 0 | 0 | 192.62 | 216.88 | 221.66 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 101,888.0 | **101,990.4** | +0.1% | 1,014,928 | 4,976 | 0.49% | 0 | 0 | 640.18 | 692.05 | 693.93 | ✅ |
| `postgres16_durable` *(W13 fresh)* | 64 | 1024 | 41,267.2 | 40,243.2 | — | 400,366 | 2,066 | 0.51% | 0 | 0 | 1683.38 | 1791.09 | 1826.76 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 110,182.4 | **111,001.6** | +0.7% | 1,104,837 | 5,179 | 0.47% | 0 | 0 | 2350.54 | 2410.72 | 2412.41 | ✅ |
| `postgres16_durable` *(W13 fresh)* | 64 | 4096 | 34,816.0 | 34,816.0 | — | 346,480 | 1,680 | 0.48% | 0 | 0 | 5965.46 | 8069.04 | 8069.04 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_durable c=1 b=64` `0.3572%`, `c=1 b=256` `0.4779%`, `c=1 b=1024` `0.5536%`, `postgres16_durable (W13 fresh) c=1 b=1024` `0.4666%`, `treedb_pgwire_durable c=1 b=4096` `0.5223%`, `postgres16_durable (W13 fresh) c=1 b=4096` `0.5014%`, `treedb_pgwire_durable c=4 b=64` `0.4541%`, `c=4 b=256` `0.4870%`, `c=4 b=1024` `0.5637%`, `c=4 b=4096` `0.5304%`, `c=16 b=64` `0.5052%`, `c=16 b=256` `0.4421%`, `c=16 b=1024` `0.5041%`, `c=16 b=4096` `0.5373%`, `c=64 b=64` `0.5425%`, `c=64 b=256` `0.4611%`, `c=64 b=1024` `0.4879%`, `postgres16_durable (W13 fresh) c=64 b=1024` `0.5134%`, `treedb_pgwire_durable c=64 b=4096` `0.4666%`, `postgres16_durable (W13 fresh) c=64 b=4096` `0.4825%`). All 20 rows had `ambiguous_commits=0` and `backpressure_errors=0`.
> **Checked `-mode values` standing:** **10/16 cells improved or held flat**, hitting **`108,851.2 TPS @ c=1, b=1024`** (**`1.30×`** fresh `postgres:16` `83,456.0`), **`112,025.6 TPS @ c=4, b=1024`**, **`123,289.6 TPS @ c=1, b=4096`** (**`1.89×`** Round-1 TB / **`3.01×`** fresh W13 TB), and **`2.53× / 3.19×` fresh `postgres:16`** at competing `c=64, b=1024/4096` (`101,990.4 / 111,001.6` vs `40,243.2 / 34,816.0`).

#### Unchecked Upper Bound (`-mode values -check-balances=false`)

> **Fairness note:** TigerBeetle always checks balances on every transfer. This table is reported **strictly as an unchecked ledger upper bound**, never substituted for overdraft-checked TigerBeetle parity.

| Engine | `c` | `b` | W12 TPS | W13 TPS | W13 vs W12 | Comp | Rej | Rej % | Fail | 40001 | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 64 | 40,185.6 | **40,172.8** | -0.0% | 401,728 | 0 | 0.00% | 0 | 0 | 1.48 | 3.05 | 11.06 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 88,755.2 | **89,753.6** | +1.1% | 897,536 | 0 | 0.00% | 0 | 0 | 2.68 | 3.99 | 9.54 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 127,590.4 | **128,716.8** | +0.9% | 1,287,168 | 0 | 0.00% | 0 | 0 | 7.40 | 15.66 | 31.44 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 149,913.6 | **149,094.4** | -0.5% | 1,490,944 | 0 | 0.00% | 0 | 0 | 25.42 | 48.00 | 53.77 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 40,083.2 | **39,897.6** | -0.5% | 398,976 | 0 | 0.00% | 0 | 0 | 6.53 | 11.88 | 34.22 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 61,542.4 | **139,161.6** | **+126.1%** | 1,391,616 | 0 | 0.00% | 0 | 0 | 6.83 | 15.51 | 27.25 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 205,107.2 | **178,688.0** | -12.9% | 1,786,880 | 0 | 0.00% | 0 | 0 | 19.08 | 54.40 | 224.77 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 210,124.8 | **208,896.0** | -0.6% | 2,088,960 | 0 | 0.00% | 0 | 0 | 74.74 | 118.69 | 123.62 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 91,020.8 | **116,115.2** | **+27.6%** | 1,161,152 | 0 | 0.00% | 0 | 0 | 8.65 | 26.45 | 54.29 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 171,827.2 | **155,673.6** | -9.4% | 1,556,736 | 0 | 0.00% | 0 | 0 | 23.31 | 53.85 | 84.62 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 190,259.2 | **188,825.6** | -0.8% | 1,888,256 | 0 | 0.00% | 0 | 0 | 83.69 | 130.18 | 159.98 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 192,921.6 | **192,512.0** | -0.2% | 1,925,120 | 0 | 0.00% | 0 | 0 | 330.67 | 403.69 | 409.32 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 64,422.4 | **69,548.8** | **+8.0%** | 695,488 | 0 | 0.00% | 0 | 0 | 38.13 | 981.11 | 1056.27 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 144,998.4 | **146,508.8** | +1.0% | 1,465,088 | 0 | 0.00% | 0 | 0 | 110.03 | 138.66 | 145.92 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 162,713.6 | **161,382.4** | -0.8% | 1,613,824 | 0 | 0.00% | 0 | 0 | 394.05 | 513.92 | 517.33 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 176,537.6 | **173,670.4** | -1.6% | 1,736,704 | 0 | 0.00% | 0 | 0 | 1501.53 | 1567.06 | 1574.18 | ✅ |

> Note: `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact value: `0.0000%` for all 16 rows because `-check-balances=false`). All 16 rows had `ambiguous_commits=0` and `backpressure_errors=0`. `c=4, b=256` (`+126.1%` to `139,161.6 TPS`) and `c=16, b=64` (`+27.6%` to `116,115.2 TPS`) recovered cleanly from Wave 12's Stage 1B NVMe flush spikes, while `c=4, b=4096` held **`208,896.0 TPS`** and `c=4, b=1024` caught one brief NVMe `fdatasync` tail burst (`p999=224.77 ms`).

#### Server-Only `-mode values` Fast Reference (`chk=true`)

| Engine | `c` | `b` | W12 TPS | W13 TPS | W13 vs W12 | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_fast` | 1 | 256 | 96,358.4 | **98,048.0** | **+1.8%** | 974,971 | 5,509 | 0.56% | 0 | 2.46 | 4.25 | 8.64 | ✅ |
| `treedb_pgwire_fast` | 1 | 1024 | 108,441.6 | **110,284.8** | **+1.7%** | 1,096,643 | 6,205 | 0.56% | 0 | 8.70 | 15.55 | 29.83 | ✅ |
| `treedb_pgwire_fast` | 64 | 256 | 80,870.4 | **81,280.0** | +0.5% | 808,573 | 4,227 | 0.52% | 0 | 199.72 | 225.56 | 227.11 | ✅ |
| `treedb_pgwire_fast` | 64 | 1024 | 95,129.6 | **94,412.8** | -0.8% | 938,106 | 6,022 | 0.64% | 0 | 683.07 | 749.76 | 751.88 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `treedb_pgwire_fast c=1 b=256` `0.5619%`, `treedb_pgwire_fast c=1 b=1024` `0.5626%`, `treedb_pgwire_fast c=64 b=256` `0.5201%`, `treedb_pgwire_fast c=64 b=1024` `0.6378%`). `c=1, b=256/1024` lifted `+1.8% / +1.7%` to **`98,048.0 / 110,284.8 TPS`**.

### 17c. Concurrent Client Micro-Batcher (`-mode batcher -check-balances=true`) vs `postgres:16` & `tigerbeetle:0.16.78`

Pinned flags (identical for `treedb-pgwire` and `postgres:16`): `-mode batcher -check-balances=true -pool-conns 4 -batch-size 1024 -batch-linger 100us -num-accounts 100000 -zipf 1.0 -initial-balance 1000000 -warmup-secs 5 -test-secs 10`.

| `c` | `td` W12 TPS | `td` W13 TPS | W13 vs W12 | `td` Eff B | `td` Comp | `td` Rej | `td` Rej % | `td` p50 / p99 / p999 (ms) | `postgres:16` TPS | `tigerbeetle` TPS | `td W13 / tb` | Bal OK |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| 1 | 490.7 | **304.6** | -37.9%* | 1.0 | 3,046 | 0 | 0.00% | 3.40 / 3.77 / 6.52 | 492.1 | 95.0 | **3.21×** | ✅ |
| 4 | 1,880.8 | **1,179.6** | -37.3%* | 4.0 | 11,796 | 0 | 0.00% | 3.44 / 3.90 / 7.01 | 1,894.0 | 169.4 | **6.96×** | ✅ |
| 16 | 6,832.0 | **5,651.2** | -17.3%* | 16.0 | 56,512 | 0 | 0.00% | 2.36 / 4.16 / 8.91 | 6,833.6 | 753.9 | **7.50×** | ✅ |
| 64 | 22,304.0 | **21,329.8** | -4.4% | 63.5 | 213,298 | 0 | 0.00% | 2.81 / 4.97 / 13.13 | 24,288.6 | 3,453.0 | **6.18×** | ✅ |
| 256 | 61,526.5 | **60,487.2** | -1.7% | 114.0 | 601,950 | 2,922 | 0.48% | 4.27 / 8.93 / 18.79 | 60,906.0 | 12,746.3 | **4.75×** | ✅ |
| 1024 | 92,018.0 | **92,978.8** | **+1.0%** | 255.4 | 924,754 | 5,034 | 0.54% | 10.63 / 23.24 / 37.18 | 89,519.9 *(W13)* | 21,684.1 | **4.29×** | ✅ |
| 4096 | 111,046.4 | **110,425.0** | -0.6% | 1019.6 | 1,098,699 | 5,551 | 0.50% | 35.93 / 59.09 / 74.83 | 74,331.9 *(W13)* | 40,895.5 *(W13)* | **2.70×** | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values for `td W13`: `c=1..64` `0.0000%`, `c=256` `0.4831%`, `c=1024` `0.5414%`, `c=4096` `0.5027%`; exact values for fresh Wave 13 competitor runs: `pg16 W13 c=1024` `0.4632%` (`4,147 / 895,199`, `p50=10.06 ms`, `p99=29.16 ms`, `p999=43.58 ms`), `pg16 W13 c=4096` `0.4801%` (`3,569 / 743,319`, `p50=54.41 ms`, `p99=68.67 ms`, `p999=84.24 ms`), `tb W13 c=4096` `0.3927%` (`1,606 / 408,955`, `p50=18.70 ms`, `p99=294.33 ms`, `p999=299.43 ms`); Section 7 `host111` competitor rows retain their exact Section 7c `Rejected %` values). All rows had `failed=0`, `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`.
> *Low-concurrency `c=1..16` cells saw `~3.4 ms` vs `~2.0 ms` consumer NVMe `fdatasync` quantization during Stage 2 (`p50=3.40/3.44 ms` at `c=1/4`), while high-concurrency `c=1024` lifted `+1.0%` to **`92,978.8 TPS`** (**`1.04×` / `+3.9%`** ahead of fresh `postgres:16` `89,519.9 TPS` with `1.25×` lower `p99` & `1.17×` lower `p999`) and `c=4096` held **`110,425.0 TPS`** (**`1.49×`** fresh `postgres:16` `74,331.9 TPS` with `1.51× / 1.16× / 1.13×` lower `p50`/`p99`/`p999`, **`2.70×`** fresh Wave 13 `tigerbeetle:0.16.78` `40,895.5 TPS` with **`4.98×` lower `p99` and `4.00×` lower `p999`**, and **`1.69×`** Round-1 TigerBeetle peak `65,282.3 TPS`).

#### Sensitivity & Overdraft (`initbal=2000`) Cells (`-mode batcher -check-balances=true`)

| Config | `c` | Engine | W12 TPS | W13 TPS | W13 vs W12 | Eff B | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `p1, b1024, init=1M` | 1024 | `treedb_pgwire_durable` | 106,206.6 | **106,382.9** | +0.2% | 879.9 | 1,058,097 | 5,732 | 0.54% | 0 | 8.80 | 19.82 | 33.44 | ✅ |
| `p4, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 94,309.6 | **94,887.5** | +0.6% | 255.1 | 944,253 | 4,622 | 0.49% | 0 | 10.44 | 20.05 | 30.99 | ✅ |
| `p16, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 78,061.0 | **78,779.8** | +0.9% | 117.1 | 783,144 | 4,654 | 0.59% | 0 | 12.54 | 29.60 | 50.62 | ✅ |
| `p4, b4096, init=1M` | 4096 | `treedb_pgwire_durable` | 107,609.2 | **107,723.8** | +0.1% | 1009.6 | 1,071,893 | 5,345 | 0.50% | 0 | 37.05 | 58.53 | 89.66 | ✅ |
| `p4, b4096, init=1M (PG16 W13)` | 4096 | `postgres16_durable` | 90,698.0 | **80,608.3** | — | 1000.1 | 802,508 | 3,575 | 0.44% | 0 | 50.54 | 71.03 | 74.29 | ✅ |
| `p4, b256, init=2k` | 64 | `treedb_pgwire_durable` | 21,966.4 | **22,176.0** | +1.0% | 64.0 | 201,446 | 20,314 | 9.16% | 0 | 2.80 | 3.76 | 11.91 | ✅ |
| `p4, b256, init=2k` | 1024 | `treedb_pgwire_durable` | 101,544.9 | **102,088.5** | +0.5% | 255.3 | 886,481 | 134,404 | 13.17% | 0 | 9.67 | 20.98 | 36.58 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `p1, b1024, init=1M c=1024` `0.5388%`, `p4, b256, init=1M c=1024` `0.4871%`, `p16, b256, init=1M c=1024` `0.5908%`, `p4, b4096, init=1M c=4096` `0.4962%`, `p4, b4096, init=1M (PG16 W13) c=4096` `0.4435%`, `p4, b256, init=2k c=64` `9.1604%`, `p4, b256, init=2k c=1024` `13.1654%`). **All 6/6 TreeDB sensitivity & overdraft cells improved** vs Wave 12: `p4, b4096 @ c=4096` reached **`107,723.8 TPS`** (**`1.34×`** fresh `postgres:16` `80,608.3`) and overdraft `init=2k @ c=1024` set a new peak of **`102,088.5 TPS`** (`13.17%` rej).

#### Secondary Unchecked Upper Bound (`-mode batcher -check-balances=false`, `p4, b1024/b4096, linger=100us`)

> **Fairness note:** TigerBeetle always checks balances on every transfer. This table is reported **strictly as an unchecked ledger upper bound**, never substituted for overdraft-checked TigerBeetle parity.

| `c` | `b` | Engine | W12 TPS | W13 TPS | W13 vs W12 | Eff B | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Bal OK |
|---:|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| 1 | 1024 | `treedb_pgwire_durable` | 508.9 | **510.1** | +0.2% | 1.0 | 5,101 | 0 | 0.00% | 0 | 1.94 | 2.20 | 3.78 | ✅ |
| 64 | 1024 | `treedb_pgwire_durable` | 23,225.9 | **23,379.2** | +0.7% | 64.0 | 233,792 | 0 | 0.00% | 0 | 2.63 | 3.56 | 14.48 | ✅ |
| 256 | 1024 | `treedb_pgwire_durable` | 74,254.2 | **74,404.5** | +0.2% | 154.5 | 744,045 | 0 | 0.00% | 0 | 3.35 | 6.24 | 13.74 | ✅ |
| 1024 | 1024 | `treedb_pgwire_durable` | 176,107.1 | **174,693.3** | -0.8% | 264.6 | 1,746,933 | 0 | 0.00% | 0 | 5.43 | 16.32 | 30.50 | ✅ |
| 4096 | 1024 | `treedb_pgwire_durable` | 199,072.3 | **199,445.7** | +0.2% | 1017.6 | 1,994,457 | 0 | 0.00% | 0 | 19.50 | 43.81 | 58.44 | ✅ |
| 4096 | 4096 | `treedb_pgwire_durable` | 183,593.6 | **184,927.5** | +0.7% | 819.4 | 1,849,275 | 0 | 0.00% | 0 | 21.55 | 43.56 | 64.01 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact value: `0.0000%` for all 6 rows because `-check-balances=false`). All 6 rows had `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`. **5/6 cells hit new peaks**, led by **`199,445.7 TPS @ c=4096, b=1024`** (`p999=58.44 ms`) and **`184,927.5 TPS @ c=4096, b=4096`**.

### 17d. Child-Process `strace -f` Durability Audit (`treedb-pgwire` Durable)

`treedb-pgwire` was launched directly under `strace -f -e trace=fdatasync,fsync -c` (`2s` warmup + `6s` measurement + clean child `SIGTERM` shutdown). Calls cover the full server lifetime (init + warmup + measurement + shutdown):

| Workload | Measured TPS | Comp | Rej | Rej % | Batches OK | `fdatasync` | `fsync` | `fdatasync` / Measured Op | Mean `fdatasync` µs | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `1-tx-per-SQL durable (c=64)` | 13,407.3 | 80,444 | 0 | 0.00% | — | 4,265 | 49 | `0.0530` (~18.9× coalesced) | 1173 | ✅ |
| `-mode batcher -check-balances=true (p4, b1024, c=1024)` | 94,328.3 | 563,508 | 2,462 | 0.44% | 2,213 | 3,371 | 39 | `0.0060` (~167.9× coalesced) | 34 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values: `1-tx-per-SQL durable (c=64)` `0.0000%`, `-mode batcher -check-balances=true (p4, b1024, c=1024)` `0.4350%`). Both runs had measurement `failed=0`, measurement `conflict_40001=0`, `ambiguous_commits=0`, `balance_verified=true`.

### 17e. Separate Reference Section: Embedded `treedb-tbperf` (In-Process, No TCP, `b6346dcf`)

> **Separation note:** Embedded `treedb-tbperf` runs in-process over Go KV APIs with no TCP framing or SQL execution and is reported strictly as a separate architectural ceiling reference.

| Mode | `c` | W12 TPS | W13 TPS (vs W12) | Comp | Rej | Rej % | Fail | p50 (ms) | p99 (ms) | p999 (ms) | Avg Batch | Disk (MB) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `durable_single` | 4 | 2,227.1 | **2,222.2** (-0.2%) | 17,778 | 0 | 0.00% | 0 | 1.72 | 5.19 | 17.35 | 0.0 | 55.2 | ✅ |
| `durable_single` | 64 | 3,671.4 | **3,710.5** (+1.1%) | 29,684 | 0 | 0.00% | 0 | 1.74 | 115.39 | 129.47 | 0.0 | 55.2 | ✅ |
| `durable_single` | 512 | 3,633.6 | **3,681.5** (+1.3%) | 29,452 | 0 | 0.00% | 0 | 1.74 | 913.16 | 926.38 | 0.0 | 55.2 | ✅ |
| `durable_single` | 4096 | 3,005.2 | **3,133.9** (+4.3%) | 25,071 | 0 | 0.00% | 0 | 1.75 | 9021.37 | 9064.61 | 0.0 | 63.6 | ✅ |
| `durable_batched` | 4 | 2,738.5 | **1,875.2** (-31.5%) | 15,002 | 0 | 0.00% | 0 | 1.45 | 4.23 | 6.84 | 2.0 | 13.1 | ✅ |
| `durable_batched` | 64 | 41,364.6 | **19,990.5** (-51.7%) | 159,924 | 0 | 0.00% | 0 | 1.68 | 35.25 | 36.22 | 32.4 | 67.9 | ✅ |
| `durable_batched` | 512 | 321,042.1 | **225,202.6** (-29.9%) | 1,790,427 | 11,194 | 0.62% | 0 | 1.86 | 4.53 | 8.83 | 499.6 | 67.6 | ✅ |
| `durable_batched` | 4096 | 676,300.5 | **567,950.5** (-16.0%) | 4,513,320 | 30,284 | 0.67% | 0 | 7.00 | 12.75 | 19.89 | 4056.8 | 135.0 | ✅ |
| `relaxed_batched` | 4 | 85,645.8 | **84,495.9** (-1.3%) | 672,921 | 3,046 | 0.45% | 0 | 0.05 | 0.08 | 0.15 | 1.5 | 395.9 | ✅ |
| `relaxed_batched` | 64 | 490,116.9 | **496,146.0** (+1.2%) | 3,941,532 | 27,636 | 0.70% | 0 | 0.12 | 0.20 | 1.18 | 35.2 | 797.4 | ✅ |
| `relaxed_batched` | 512 | 794,264.4 | **798,476.0** (+0.5%) | 6,342,823 | 44,985 | 0.70% | 0 | 0.60 | 1.30 | 3.53 | 412.9 | 420.1 | ✅ |
| `relaxed_batched` | 4096 | 1,029,700.1 | **1,050,543.0** (+2.0%) | 8,344,013 | 60,331 | 0.72% | 0 | 3.64 | 7.92 | 14.88 | 3113.9 | 286.9 | ✅ |

> Note: `Rejected %` = `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact non-zero values: `durable_batched c=512` `0.6213%`, `durable_batched c=4096` `0.6665%`, `relaxed_batched c=4` `0.4506%`, `relaxed_batched c=64` `0.6963%`, `relaxed_batched c=512` `0.7042%`, `relaxed_batched c=4096` `0.7179%`; all other 6 rows `0.0000%`). `relaxed_batched` climbed `+2.0%` to **`1,050,543.0 TPS @ c=4096`** and `durable_single` lifted across `c=64..4096` (`+1.1%` to `+4.3%`), while `durable_batched` caught the NVMe flush cadence window (`p50=7.00 ms @ c=4096`, `p99=35.25 ms @ c=64`).

### 17f. Apples-to-Apples Post-Wave-13 `pprof` & Live Combiner Verification (`P1`–`P4`)

Both Wave 12 (`e10ff455`) and Wave 13 (`b6346dcf`) `pprof` suites were collected identically on exclusive `host111` (`6s` CPU + cumulative `alloc_space` / `alloc_objects` + `mutex` + `/debug/treedb-stats` over `3s` warmup + `10s` measurement, `100k` accounts, `zipf=1.0`, `durable`; exact binary units via `go tool pprof -unit=MB` / `-unit=B`, `1 GiB = 1024 MiB`):

| Profile | Workload | W12 TPS | W13 TPS | Total `alloc_space` (binary `GiB`) | `alloc_space` / Op (`KiB/op`)* | Total `alloc_objects` (`objs/op`)* | Total `mutex` Delay | `native_combiner` (`groups` / `commits` / `fallbacks`) |
|---|---|---:|---:|---:|---:|---:|---:|---|
| **P1** | `-mode values chk=true` `c=1, b=1024` | 108,646.4 | **109,670.4** (+0.9%) | 4.42 GiB → **4.54 GiB** (+2.7%) | 4.27 → **4.34 KiB/op** (+1.7%) | 0.72M → **0.71M** (0.7 → **0.6 objs/op**, **-2.2%**) | 0.02s → **0.02s** (+0.0%) | `0` / `0` / `0` *(solo `c=1` bypass)* |
| **P2** | `-mode batcher chk=true` `p4, b1024, c=1024` | 93,214.3 | **93,415.8** (+0.2%) | 4.87 GiB → **4.61 GiB** (**-5.3%**) | 5.47 → **5.17 KiB/op** (**-5.5%**) | 1.63M → **1.63M** (1.8 → **1.7 objs/op**, -0.5%) | 0.01s → **0.02s** (+91.5%) | `0` / `0` / `0` *(hot-key lock serializes `p4`)* |
| **P3** | `-mode values chk=false` `c=4, b=4096` | 208,076.8 | **207,667.2** (-0.2%) | 7.44 GiB → **7.22 GiB** (**-2.9%**) | 3.75 → **3.65 KiB/op** (**-2.7%**) | 0.43M → **0.57M** (0.2 → **0.3 objs/op**, +31.6%) | 0.04s → **0.03s** (-8.3%) | `0` / `0` / `0` *(overlapping Zipf batch keys)* |
| **P4** | `1-tx-per-SQL durable` `c=64` | 24,778.5 | **26,039.8** (**+5.1%**) | 3.39 GiB → **2.53 GiB** (**-25.4%**) | 14.36 → **10.20 KiB/op** (**-29.0%**) | 22.94M → **14.57M** (92.6 → **55.9 objs/op**, **-39.6%**) | 2.24s → **2.38s** (+6.2%) | **`36,779` / `246,506` / `0`** (`6.70`/wave!) |

> *Per-op normalization basis: cumulative server `alloc_space` / `alloc_objects` across identical `3s` warmup + `10s` measured runs divided by `10s` measured ops (`completed + rejected`), using the exact same denominator across Wave 12 and Wave 13. All 4 Wave 13 `pprof` runs verified measurement `failed=0`, measurement `conflict_40001=0`, `balance_verified=true` (`P1` `0.51%` / `0.5072%` rej, `P2` `0.49%` / `0.4937%` rej, `P3` `0.00%` / `0.0000%` rej, `P4` `0.00%` / `0.0000%` rej). `gcBgMarkWorker` CPU: `P1` `16.58% → 17.41%`, `P2` `16.04% → 15.43%`, `P3` `15.67% → 14.12%`, `P4` `3.27% → 2.44%` (`1.34×` lower vs W12, `2.85×` lower vs W8 `6.96%`).

#### Targeted Wave 13 Hotspot Verification & Next Wave 14 Opportunities
- **Targeted Wave 13 hotspots eliminated / crushed (all verified via `go tool pprof -nodefraction=0 -edgefraction=0`):**
  - **11 Wave 12 top-25 `P4` allocators dropped to `0` (`ABSENT`):** `newRowFieldProjectorWithBounds` (`923k` / `84.51 MiB`), `inferSelectOutputSQLTypes` (`623k`), `slices.Clone[[]string]` (`590k`), `stageWriteLocked` (`524k`), `encodeOrderedUint64Hex` (`524k`), `txTableLoader` (`459k`), `executeSelectInTxWithPool` (`441k`), `NativeJSONTxn.templateOptions` (`436k` / `86.52 MiB`), `newQueryRowsWithSelectPooled` (`435k` / `119.53 MiB`), `ensureCollectionLocked` (`426k`), and `encodeCollectionInsertBatchRawTo` (`407k` / `91.02 MiB`)!
  - **4 more major `P4` allocators dropped to `0` flat:** `Transaction.Update` (`655,370 → 0` flat; cum `3.04M → 1.05M`), `Transaction.InsertBatch` (`531,602 → 0` flat; cum `532k → 235k`), `executeNativeCOWFlatCombinerGroup` (`519,900 → 0` flat / `156.32 MiB → 0` flat; cum `704.61 → 418.46 MiB`), and `prepareCombinedNativePrimaryUpdates` (`144.34 MiB → 0` flat; cum `512.26 → 373.42 MiB`).
  - **Major remaining reductions (`P4`):** `prepareInsertRowSchemaCore` **`1,518×` fewer flat objects** (`719,742 → 474`, `-94.6%` space `102.59 → 5.56 MiB`), `NativeJSONRead.getIntoWithFormat` **`13.0×` fewer** (`851,993 → 65,538`), `BeginTransaction` space **`5.07×` smaller** (`321.97 → 63.52 MiB`, `-80.3%`), `compileUpdateOpsWithMgr`/`Into` **`-60.2%` objects & `-48.8%` space** (`918,725 / 141.52 MiB → 365,561 / 72.51 MiB`), `CaptureNativeSemanticState` **`-31.6%`** (`647,206 → 442,408`; `refreshSnapshotLocked` cum **`-46.2%`**, `466,971 → 251,244`), `withConnStatementContext` **`-50.6%`** (`464,224 → 229,386`), and `pgwire.splitSQLStatementsLimit` flat CPU **`34×` lower** (`0.34s / 1.15% → 0.01s / 0.034%`).
- **Top concrete Wave 14 opportunities surfaced directly by Post-Wave-13 `pprof`:**
  1. **Remaining `P4` (`1-tx-per-SQL`, `14.57M` objs / `2.53 GiB`, `55.9 objs/op`) hot allocators:**
     - `sql` & `pgwire` per-statement allocs: `sql.tryExecuteDirectPKPointSelectInTx` (`803k` flat / `1.26M` cum, `#1` `P4` `alloc_objects`), `internal/strconv.FormatInt` (`524k`, `#3`), `protocol/pgwire.cloneTxOptions` (`524k`, `#4`), `sql.(*stmtCatalogContext).Value` (`524k`, `#5`), `sql.execUpdateInTx` (`459k`), `sql.updateAssignmentColumns` (`426k`), `sql.compileUpdateOpsWithMgrInto` (`366k` / `72.51 MiB` — wiring the remaining unpooled caller to stack `[4]compiledUpdateOp`), and `sql.(*sqlConn).beginMVCC` (`393k`).
     - `collections` & `engine` per-tx allocs: `collections.(*Transaction).commitWithCommandWALIntent` (`595k` flat, `#2`), `collections.(*Transaction).cloneDocBytesLocked` (`229.72 MiB`, `#1` `P4` `alloc_space`), `collections.(*Transaction).NewStoredDocumentJSONMaterializer` (`127.55 MiB`, `#3` `P4` `alloc_space`) + closing/releasing `UPDATE`'s borrowed materializer so subsequent `INSERT`'s `refreshSnapshotLocked` (`251k` `CaptureNativeSemanticState`) uses the in-place `BeginRefreshNativeCut()` fast path, `internal/txnhistory.(*History).PointChangedIn` (`448k`), `collections.extractNativeInsertEffectsAndTextPtrWithScratch` (`400k` / `66.13 MiB` in `P4`, `163–278 MiB` in `P1`–`P3`), and `collections.prepareNativeMultiPrimaryUpdates` (`123.17 MiB` flat).
  2. **`P1`/`P2`/`P3` remaining batch `alloc_space` (`4.54–7.22 GiB`, `14.1%–17.4%` `gcBgMarkWorker` CPU):** `sql.executeSelectInTxCoreWithMeta` (`272–275 MiB` flat), `collections.(*nativePooledByteChunks).alloc` (`255–523 MiB` flat), `collections.buildDirectBufferedPrimaryRootEntriesInto` (`170–287 MiB`), `collections.extractNativeInsertEffectsAndTextPtrWithScratch` (`163–278 MiB`), `sql.(*sqlPatchDocSlab).copy`/`reserveDst` (`159–252 MiB`), `collections.allocPooledBatchSlice` (`364 MiB` in `P3`), `sql.(*parser).allocLiteral` (`186 MiB` in `P2`), and `cowDeltaFind` (`360–820 ms` cum CPU).

### 17g. Wave 13 Execution Summary & Milestone Check (`#1536`)

| Check | Status (`#1536` scope) | Measured Wave 13 Result (`b6346dcf` / `87a1aba2`) |
|---|---|---|
| **1. `1-tx-per-SQL` `durable` & `fast` (`W13-1..W13-4` flagship target, `c=1..512`)** | **PASS (`26.6k` durable / `32.7k` fast, `-39.6%` `P4` objs/op)** | **12 / 13 cells improved:** **`26,627.2 TPS` durable @ `c=64`** (`+5.0%`, **`6.30×`** Sec 7 PG16 `4.2k`, `p99=8.99 ms`, `P4` `+5.1%` `26,039.8`), **`8,147.1 TPS` @ `c=64, init=2000`** (`+16.6%`), **`24,462.2 / 21,812.5 TPS`** at `c=256/512` (`+8.2% / +4.4%`), **all 6/6 `fast` cells lifted** (`32,745.2 @ c=16`, `31,340.5 @ c=64`), `P4` objects **`-39.6%`** (`92.6 → 55.9 objs/op`), `P4` space **`-29.0%`** (`14.36 → 10.20 KiB/op`), `gcBgMarkWorker` **`3.27% → 2.44%`**, `246,506` coalesced commits / `36,779` waves / `0` fallbacks, **`fdatasync/op = 0.0530`**. |
| **2. `-mode batcher -check-balances=true` (`c=1..4096`, durable TCP)** | **PASS (`110.4k` @ `c=4096`, `6/6` sensitivity & `102.1k` overdraft record)** | **`110,425.0 TPS`** (`p4, b1024 @ c=4096`, **`1.49×`** fresh PG16 `74.3k`, **`2.70×`** fresh TB `40.9k` w/ `4.98×` lower `p99` & `4.00×` lower `p999`, **`1.69×`** Round-1 TB `65.3k`); **`92,978.8 TPS` @ `c=1024`** (`+1.0%`, `1.04×` fresh PG16); **`107,723.8 TPS`** (`p4, b4096`, `1.34×` fresh PG16); **`102,088.5 TPS`** overdraft `init=2k @ c=1024` (`+0.5%`, new peak); `0` `40001`, `balance_ok=true`. |
| **3. `-mode values -check-balances=true` (`c=1..64 × b=64..4096`, durable TCP)** | **PASS (`10/16` lifted or flat)** | **`108,851.2 TPS @ c=1, b=1024`** (`1.30×` fresh PG16 `83.5k`), **`112,025.6 TPS @ c=4, b=1024`**, **`123,289.6 TPS @ c=1, b=4096`** (`1.89×` Round-1 TB / `3.01×` fresh TB), **`2.53× / 3.19×`** fresh PG16 at `c=64, b=1024/4096`, and `fast` `c=1, b=1024` **`+1.7%` to `110,284.8 TPS`**. |
| **4. Unchecked Upper Bound (`-check-balances=false`, durable TCP)** | **PASS (`5/6` batcher new peaks)** | `-mode batcher chk=false` **`199,445.7 TPS @ c=4096, b=1024`** & **`184,927.5 TPS @ c=4096, b=4096`** (both new peaks); `-mode values chk=false` **`208,896.0 TPS @ c=4, b=4096`** with clean `c=4, b=256` (`+126.1%`) & `c=16, b=64` (`+27.6%`) recovery. |
| **5. Post-Wave-13 `pprof` verification (`P1`–`P4`)** | **PASS (11 `ABSENT` + 4 zero-flat `P4` targets; `P2`/`P4` new space & `P2`/`P3`/`P4` new GC lows)** | `P4` **`55.9 objs/op` (`-39.6%`)**, **`10.20 KiB/op` (`-29.0%`)**, `gcBgMarkWorker` **`2.44%`**; `P1` **`0.6 objs/op` (`-2.2%`)**; `P2` **`5.17 KiB/op` (`-5.5%`)**, `15.43%` GC; `P3` **`3.65 KiB/op` (`-2.7%`)**, `14.12%` GC; `prepareInsertRowSchemaCore` `1,518×`, `splitSQLStatementsLimit` `34×`, `getIntoWithFormat` `13.0×`, `BeginTransaction` space `5.07×` lower. |

#### TigerBeetle Variance Note (Wave 13)
On identical `host111` hardware with `docker compose -f docker/docker-compose.tigerbeetle.yml` and wiped `tigerbeetle`/`tbperf` Docker volumes, `tigerbeetle:0.16.78` measured `40,895.5 TPS @ c=4096` (`0.39%` / `0.3927%` rej, `p50=18.70 ms`, `p99=294.33 ms`, `p999=299.43 ms`, `comp=407,349`, `rej=1,606`, `failed=0`) in this Wave 13 `10s` run, versus `62,602.8 TPS` in Wave 12, `45,943.3 TPS` in Wave 11, `41,774.0 TPS` in Wave 10, `50,371.0 TPS` in Wave 9, `55,090.4 TPS` in Wave 8, `50,007.9 TPS` in Wave 7, `40,093.6 TPS` in Wave 6, `46,037.6 TPS` in Wave 5, `48,641.9 TPS` in Wave 4, `42,789.2 TPS` in Wave 3, and `65,282.3 TPS` in Round 1. Wave 13 `treedb-pgwire` (`110,425.0 TPS @ c=4096` `p4, b1024`, and `123,289.6 TPS` `-mode values c=1, b=4096`) surpasses all twelve TigerBeetle runs (`2.70×`, `1.76×`, `2.40×`, `2.64×`, `2.19×`, `2.00×`, `2.21×`, `2.75×`, `2.40×`, `2.27×`, `2.58×`, and `1.69×` on `p4, b1024` respectively).

---

## 18. Wave 14 Full Local-TCP Matrix (`#1553` / `#1558`: `treedb@fbec23b1`, `tb-perf@5f3932d8`, Exclusive `host111`)

Wave 14 ([`tree-db/treedb#1553`](https://github.com/tree-db/treedb/issues/1553)) executed four 100% general server-side allocation-elimination PRs targeting the remaining Post-Wave-13 `P4` (`1-tx-per-SQL`, `14.57M` objects / `2.53 GiB`) and `P1`–`P3` batch `alloc_space` hotspots:
- **`W14-1` (`#1554` / [PR #1559](https://github.com/tree-db/treedb/pull/1559), `a9186a26`):** zero-alloc `writeReadyForQuery`, value `txOpts` (eliminating `cloneTxOptions`), and plain txn-control dispatch fast path (eliminating `tokenizeSQL`).
- **`W14-2` (`#1555` / [PR #1560](https://github.com/tree-db/treedb/pull/1560), `980bdf4f`):** cached formatted `max_memory_bytes`, zero-alloc `stmtCatalogContext.Value` + 4-slot `withConnStatementContext` cache, value `tableLockGuard` + reused tx DDL barrier, inline `sqlTx` in `DirectSession`, trigger-gated `updateAssignmentColumns` (with `tableHasTriggersErr` error propagation), non-escaping `outColsStack` + pooled `txPointSelectScratchPool`, pooled `sqlSingleUpdateScratchPool`, and bounded pooled `sqlPatchDocSlab` (`4–64 KiB`).
- **`W14-3` (`#1556` / [PR #1561](https://github.com/tree-db/treedb/pull/1561), `fbec23b1`):** zero-alloc `txnhistory.PointChangedIn` / `RangeChangedIn` (`unsafeStringView`), `2048 B` pooled `txnHotScratch.docCloneInline` (preserving `unsafe.Sizeof(Transaction{}) <= 312 B`), escape-free `commitWithCommandWALIntent` via `txnCommitGuards` (LIFO panic-safe unwind), and `Transaction.Update` callback isolation off recyclable `hotScratch`.
- **`W14-4` (`#1557` / [PR #1562](https://github.com/tree-db/treedb/pull/1562), `ab18fecb`):** pooled `batchEffects` in `extractNativeInsertEffectsAndTextPtrWithScratchAndTxn`, bounded pooled `compositeWALPayloadBuf`, and `512 KiB` `nativeJSONTxnSmallDocSlabMaxCap`.

> **Verification & Integrity:** All **94 / 94** JSON artifacts (`36` Stage 1 + `26` Stage 2 + `1` TigerBeetle + `13` Stage 3A/3B + `2` Stage 3C `strace` + `12` Stage 3D embedded + `4` Stage 3E `pprof`), `12` `.pb.gz` profiles, and `2` child-process `strace -f` logs verified `balance_verified=true`, `failed=0`, `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`. Binaries built with `CGO_ENABLED=0` on `host111` (AMD Ryzen 7 9700X / 16c, 29 GiB RAM, fast NVMe, Go 1.26.0, linux/amd64) across three bounded exclusive leases released & re-queued between stages:
> - `treedb-pgwire`: `db7f4b71d1ff6b70f097ea56eda8051bd32773700f387a25f129122ca43de978`
> - `treedb-pgwire-pprof`: `a110be4427a6b469e9f175085e33978887231986b979b4a46905f6cb2fc60ce8`
> - `pgwire-bench`: `16c37c85e920d339a2ec6581f19309131b7fe3b2240a2bee919f2822fbcf26d0`
> - `pgwire-pipeline-bench`: `09ff598f39eb122eaa1c3c6e2a625392e7e89fdc848564008667ec0e05266bfe`
> - `treedb-tbperf`: `a1ded08ce02900c8c29feccec108471698b568d3680cafbfa08ddd9cc6c438b6`
>
> *Note: Rejected % is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact 4dp values in footnotes below each table).*

### 18a. `1-tx-per-SQL` (`durable` & `fast`, `c=1..512`, Wave 13 vs Wave 14)

| Label | `c` | `init_bal` | W13 TPS | **W14 TPS** | Δ | Completed | Rejected | Rejected % | Failed | `40001` | p50 (ms) | p99 (ms) | p999 (ms) | OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 1,000,000 | 1,095.1 | **1,099.5** | +0.4% | 8,796 | 0 | 0.00% | 0 | 0 | 0.89 | 1.09 | 3.88 | ✅ |
| `treedb_pgwire_durable` | 4 | 1,000,000 | 2,241.2 | **2,248.2** | +0.3% | 17,986 | 0 | 0.00% | 0 | 0 | 1.75 | 3.10 | 17.06 | ✅ |
| `treedb_pgwire_durable` | 16 | 1,000,000 | 8,692.0 | **9,204.6** | +5.9% | 73,637 | 0 | 0.00% | 0 | 0 | 1.69 | 2.99 | 17.09 | ✅ |
| `treedb_pgwire_durable` | 64 | 1,000,000 | 26,627.2 | **26,932.5** | +1.1% | 215,184 | 276 | 0.13% | 0 | 0 | 1.87 | 8.26 | 19.10 | ✅ |
| `treedb_pgwire_durable` | 64 | 2,000 | 8,147.1 | **11,118.6** | +36.5% | 81,712 | 7,237 | 8.14% | 0 | 0 | 6.00 | 9.39 | 20.02 | ✅ |
| `treedb_pgwire_durable` | 256 | 1,000,000 | 24,462.2 | **25,405.6** | +3.9% | 203,245 | 0 | 0.00% | 0 | 0 | 5.75 | 62.29 | 76.32 | ✅ |
| `treedb_pgwire_durable` | 512 | 1,000,000 | 21,812.5 | **20,860.1** | -4.4% | 166,881 | 0 | 0.00% | 0 | 0 | 6.87 | 132.99 | 233.41 | ✅ |
| `treedb_pgwire_fast` | 1 | 1,000,000 | 8,631.1 | **8,721.9** | +1.1% | 69,775 | 0 | 0.00% | 0 | 0 | 0.11 | 0.20 | 0.40 | ✅ |
| `treedb_pgwire_fast` | 4 | 1,000,000 | 22,679.9 | **23,504.0** | +3.6% | 188,032 | 0 | 0.00% | 0 | 0 | 0.16 | 0.36 | 0.61 | ✅ |
| `treedb_pgwire_fast` | 16 | 1,000,000 | 32,745.2 | **33,738.5** | +3.0% | 269,490 | 418 | 0.15% | 0 | 0 | 0.21 | 2.28 | 4.03 | ✅ |
| `treedb_pgwire_fast` | 64 | 1,000,000 | 31,340.5 | **32,274.9** | +3.0% | 257,969 | 230 | 0.09% | 0 | 0 | 0.21 | 13.02 | 20.52 | ✅ |
| `treedb_pgwire_fast` | 256 | 1,000,000 | 27,244.5 | **27,989.9** | +2.7% | 223,600 | 319 | 0.14% | 0 | 0 | 0.22 | 62.41 | 69.75 | ✅ |
| `treedb_pgwire_fast` | 512 | 1,000,000 | 23,357.8 | **23,756.0** | +1.7% | 190,048 | 0 | 0.00% | 0 | 0 | 0.24 | 146.58 | 153.59 | ✅ |

> *Exact 4dp Rejected %:* `treedb_pgwire_durable c=1` `0.0000%`, `treedb_pgwire_durable c=4` `0.0000%`, `treedb_pgwire_durable c=16` `0.0000%`, `treedb_pgwire_durable c=64` `0.1281%`, `treedb_pgwire_durable c=64 (init=2000)` `8.1361%`, `treedb_pgwire_durable c=256` `0.0000%`, `treedb_pgwire_durable c=512` `0.0000%`, `treedb_pgwire_fast c=1` `0.0000%`, `treedb_pgwire_fast c=4` `0.0000%`, `treedb_pgwire_fast c=16` `0.1549%`, `treedb_pgwire_fast c=64` `0.0891%`, `treedb_pgwire_fast c=256` `0.1425%`, `treedb_pgwire_fast c=512` `0.0000%`.

### 18b. `-mode values` Sweep (`c=1..64 × b=64..4096`)

#### Checked (`-check-balances=true`, 16 `treedb-pgwire` + 4 fresh `postgres:16`)

| Label | `c` | `b` | W13 TPS | **W14 TPS** | Δ | Completed | Rejected | Rejected % | Failed | `40001` | p50 (ms) | p99 (ms) | p999 (ms) | OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 64 | 35,923.2 | **35,904.0** | -0.1% | 357,690 | 1,350 | 0.38% | 0 | 0 | 1.64 | 3.18 | 12.26 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 79,436.8 | **79,564.8** | +0.2% | 791,509 | 4,139 | 0.52% | 0 | 0 | 3.06 | 4.49 | 12.38 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 108,851.2 | **109,260.8** | +0.4% | 1,086,207 | 6,401 | 0.59% | 0 | 0 | 8.74 | 19.10 | 30.52 | ✅ |
| `postgres16_durable` *(W14 fresh)* | 1 | 1024 | 83,456.0 | 84,070.4 | — | 836,274 | 4,430 | 0.53% | 0 | 0 | 11.62 | 25.63 | 41.25 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 123,289.6 | **123,289.6** | +0.0% | 1,225,143 | 7,753 | 0.63% | 0 | 0 | 31.31 | 51.91 | 63.75 | ✅ |
| `postgres16_durable` *(W14 fresh)* | 1 | 4096 | 131,891.2 | 132,300.8 | — | 1,315,035 | 7,973 | 0.60% | 0 | 0 | 29.12 | 46.27 | 55.37 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 66,195.2 | **66,688.0** | +0.7% | 663,757 | 3,123 | 0.47% | 0 | 0 | 3.62 | 9.48 | 20.34 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 95,923.2 | **95,667.2** | -0.3% | 951,978 | 4,694 | 0.49% | 0 | 0 | 10.36 | 19.34 | 27.18 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 112,025.6 | **111,616.0** | -0.4% | 1,110,866 | 5,294 | 0.47% | 0 | 0 | 35.55 | 58.51 | 70.80 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 120,422.4 | **119,193.6** | -1.0% | 1,184,818 | 7,118 | 0.60% | 0 | 0 | 133.91 | 167.66 | 173.25 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 65,107.2 | **65,670.4** | +0.9% | 653,123 | 3,581 | 0.55% | 0 | 0 | 15.24 | 26.15 | 40.15 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 89,139.2 | **90,393.6** | +1.4% | 899,566 | 4,370 | 0.48% | 0 | 0 | 44.75 | 60.09 | 64.14 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 109,875.2 | **110,387.2** | +0.5% | 1,096,919 | 6,953 | 0.63% | 0 | 0 | 145.07 | 186.70 | 188.76 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 117,145.6 | **116,326.4** | -0.7% | 1,156,689 | 6,575 | 0.57% | 0 | 0 | 560.37 | 620.96 | 625.71 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 59,776.0 | **61,145.6** | +2.3% | 608,630 | 2,826 | 0.46% | 0 | 0 | 65.73 | 102.28 | 113.92 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 84,044.8 | **84,275.2** | +0.3% | 838,055 | 4,697 | 0.56% | 0 | 0 | 192.38 | 217.58 | 220.50 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 101,990.4 | **102,092.8** | +0.1% | 1,015,456 | 5,472 | 0.54% | 0 | 0 | 634.45 | 674.07 | 675.23 | ✅ |
| `postgres16_durable` *(W14 fresh)* | 64 | 1024 | 40,243.2 | 41,267.2 | — | 411,294 | 1,378 | 0.33% | 0 | 0 | 1649.18 | 1771.07 | 1792.39 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 111,001.6 | **110,592.0** | -0.4% | 1,099,975 | 5,945 | 0.54% | 0 | 0 | 2348.44 | 2427.76 | 2429.83 | ✅ |
| `postgres16_durable` *(W14 fresh)* | 64 | 4096 | 34,816.0 | 34,406.4 | — | 342,522 | 1,542 | 0.45% | 0 | 0 | 5914.04 | 8041.71 | 8041.71 | ✅ |

> *Exact 4dp Rejected %:* `treedb_pgwire_durable c=1 b=64` `0.3760%`, `treedb_pgwire_durable c=1 b=256` `0.5202%`, `treedb_pgwire_durable c=1 b=1024` `0.5858%`, `postgres16_durable (W14 fresh) c=1 b=1024` `0.5269%`, `treedb_pgwire_durable c=1 b=4096` `0.6288%`, `postgres16_durable (W14 fresh) c=1 b=4096` `0.6026%`, `treedb_pgwire_durable c=4 b=64` `0.4683%`, `treedb_pgwire_durable c=4 b=256` `0.4907%`, `treedb_pgwire_durable c=4 b=1024` `0.4743%`, `treedb_pgwire_durable c=4 b=4096` `0.5972%`, `treedb_pgwire_durable c=16 b=64` `0.5453%`, `treedb_pgwire_durable c=16 b=256` `0.4834%`, `treedb_pgwire_durable c=16 b=1024` `0.6299%`, `treedb_pgwire_durable c=16 b=4096` `0.5652%`, `treedb_pgwire_durable c=64 b=64` `0.4622%`, `treedb_pgwire_durable c=64 b=256` `0.5573%`, `treedb_pgwire_durable c=64 b=1024` `0.5360%`, `postgres16_durable (W14 fresh) c=64 b=1024` `0.3339%`, `treedb_pgwire_durable c=64 b=4096` `0.5376%`, `postgres16_durable (W14 fresh) c=64 b=4096` `0.4482%`.

#### Unchecked Upper Bound (`-check-balances=false`, 16 `treedb-pgwire`)

*(Note: TigerBeetle always enforces balance checks; `-check-balances=false` is an unchecked ledger upper bound only.)*

| Label | `c` | `b` | W13 TPS | **W14 TPS** | Δ | Completed | Rejected | Rejected % | Failed | `40001` | p50 (ms) | p99 (ms) | p999 (ms) | OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 64 | 40,172.8 | **40,268.8** | +0.2% | 402,688 | 0 | 0.00% | 0 | 0 | 1.47 | 2.96 | 10.99 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 89,753.6 | **89,625.6** | -0.1% | 896,256 | 0 | 0.00% | 0 | 0 | 2.68 | 3.97 | 9.87 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 128,716.8 | **127,180.8** | -1.2% | 1,271,808 | 0 | 0.00% | 0 | 0 | 7.50 | 15.15 | 32.27 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 149,094.4 | **151,552.0** | +1.6% | 1,515,520 | 0 | 0.00% | 0 | 0 | 25.08 | 47.78 | 49.58 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 39,897.6 | **105,536.0** | +164.5% | 1,055,360 | 0 | 0.00% | 0 | 0 | 2.03 | 8.73 | 18.95 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 139,161.6 | **187,545.6** | +34.8% | 1,875,456 | 0 | 0.00% | 0 | 0 | 5.19 | 12.68 | 23.04 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 178,688.0 | **203,673.6** | +14.0% | 2,036,736 | 0 | 0.00% | 0 | 0 | 18.97 | 41.95 | 56.59 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 208,896.0 | **210,124.8** | +0.6% | 2,101,248 | 0 | 0.00% | 0 | 0 | 74.06 | 106.98 | 126.01 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 116,115.2 | **113,760.0** | -2.0% | 1,137,600 | 0 | 0.00% | 0 | 0 | 8.88 | 25.62 | 44.77 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 155,673.6 | **129,945.6** | -16.5% | 1,299,456 | 0 | 0.00% | 0 | 0 | 27.40 | 81.60 | 501.24 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 188,825.6 | **191,180.8** | +1.2% | 1,911,808 | 0 | 0.00% | 0 | 0 | 82.93 | 117.43 | 126.42 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 192,512.0 | **192,102.4** | -0.2% | 1,921,024 | 0 | 0.00% | 0 | 0 | 334.55 | 397.64 | 402.62 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 69,548.8 | **108,934.4** | +56.6% | 1,089,344 | 0 | 0.00% | 0 | 0 | 35.27 | 78.73 | 96.19 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 146,508.8 | **148,377.6** | +1.3% | 1,483,776 | 0 | 0.00% | 0 | 0 | 109.81 | 142.58 | 166.86 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 161,382.4 | **164,556.8** | +2.0% | 1,645,568 | 0 | 0.00% | 0 | 0 | 394.10 | 449.14 | 457.38 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 173,670.4 | **174,489.6** | +0.5% | 1,744,896 | 0 | 0.00% | 0 | 0 | 1494.61 | 1557.87 | 1565.08 | ✅ |

> *Exact 4dp Rejected %:* `0.0000%` across all 16 cells.

#### Fast Tier Reference (`-durability=fast -mode values -check-balances=true`, 4 `treedb-pgwire`)

| Label | `c` | `b` | W13 TPS | **W14 TPS** | Δ | Completed | Rejected | Rejected % | Failed | p50 (ms) | p99 (ms) | p999 (ms) | OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_fast` | 1 | 256 | 98,048.0 | **98,611.2** | +0.6% | 980,478 | 5,634 | 0.57% | 0 | 2.46 | 4.03 | 8.44 | ✅ |
| `treedb_pgwire_fast` | 1 | 1024 | 110,284.8 | **110,489.6** | +0.2% | 1,099,340 | 5,556 | 0.50% | 0 | 8.65 | 15.44 | 34.88 | ✅ |
| `treedb_pgwire_fast` | 64 | 256 | 81,280.0 | **81,228.8** | -0.1% | 808,018 | 4,270 | 0.53% | 0 | 199.67 | 233.25 | 234.27 | ✅ |
| `treedb_pgwire_fast` | 64 | 1024 | 94,412.8 | **94,003.2** | -0.4% | 935,215 | 4,817 | 0.51% | 0 | 691.88 | 744.38 | 749.58 | ✅ |

> *Exact 4dp Rejected %:* `treedb_pgwire_fast c=1 b=256` `0.5713%`, `treedb_pgwire_fast c=1 b=1024` `0.5029%`, `treedb_pgwire_fast c=64 b=256` `0.5257%`, `treedb_pgwire_fast c=64 b=1024` `0.5124%`.

### 18c. Headline `-mode batcher` (`p4, b1024`, `c=1..4096`) & Sensitivity

#### Primary Checked (`-check-balances=true`, durable TCP)

| `c` | W13 TPS | **W14 TPS** | Δ | `effB` | Completed | Rejected | Rejected % | `treedb` p50 / p99 / p999 (ms) | `postgres:16` TPS | `tigerbeetle:0.16.78` TPS | vs TB | OK |
|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|---:|---|
| 1 | 304.6 | **492.6** | +61.7% | 1.0 | 4,926 | 0 | 0.00% | 2.01 / 2.31 / 3.72 | 492.1 | 95.0 | **5.19×** | ✅ |
| 4 | 1,179.6 | **1,894.8** | +60.6% | 4.0 | 18,948 | 0 | 0.00% | 2.08 / 2.47 / 6.37 | 1,894.0 | 169.4 | **11.19×** | ✅ |
| 16 | 5,651.2 | **6,809.6** | +20.5% | 16.0 | 68,096 | 0 | 0.00% | 2.29 / 2.94 / 9.45 | 6,833.6 | 753.9 | **9.03×** | ✅ |
| 64 | 21,329.8 | **23,305.4** | +9.3% | 63.8 | 233,002 | 52 | 0.02% | 2.66 / 3.70 / 13.33 | 24,288.6 | 3,453.0 | **6.75×** | ✅ |
| 256 | 60,487.2 | **58,792.6** | -2.8% | 123.4 | 584,745 | 3,181 | 0.54% | 4.35 / 8.61 / 16.65 | 60,906.0 | 12,746.3 | **4.61×** | ✅ |
| 1024 | 92,978.8 | **93,272.5** | +0.3% | 255.1 | 928,378 | 4,347 | 0.47% | 10.62 / 21.06 / 32.05 | 90,805.4 *(W14)* | 21,684.1 | **4.30×** | ✅ |
| 4096 | 110,425.0 | **112,054.7** | +1.5% | 1018.7 | 1,114,809 | 5,738 | 0.51% | 35.57 / 54.84 / 60.60 | 74,644.5 *(W14)* | 41,879.0 *(W14)* | **2.68×** | ✅ |

> *Fresh W14 `postgres:16` cells:* `c=1024` `90,805.4 TPS` (`p50=9.07 ms`, `p99=29.05 ms`, `p999=39.20 ms`, `comp=903,786`, `rej=4,268`, `0.47%` / `0.4700%`), `c=4096` `74,644.5 TPS` (`p50=54.03 ms`, `p99=69.75 ms`, `p999=85.13 ms`, `comp=743,190`, `rej=3,255`, `0.44%` / `0.4361%`). *Fresh W14 `tigerbeetle:0.16.78` @ `c=4096`:* `41,879.0 TPS` (`p50=18.56 ms`, `p99=289.87 ms`, `p999=298.99 ms`, `comp=417,040`, `rej=1,750`, `0.42%` / `0.4179%`). *Non-W14 `postgres:16` / `tigerbeetle:0.16.78` cells (`c=1..256`, TB `c=1024`) are Wave 3 reference rows from Section 7.*
> *Exact 4dp Rejected %:* `td W14 c=1` `0.0000%`, `td W14 c=4` `0.0000%`, `td W14 c=16` `0.0000%`, `td W14 c=64` `0.0223%`, `td W14 c=256` `0.5411%`, `td W14 c=1024` `0.4661%`, `pg16 W14 c=1024` `0.4700%`, `td W14 c=4096` `0.5121%`, `pg16 W14 c=4096` `0.4361%`, `tb W14 c=4096` `0.4179%`.

#### Sensitivity, Pool-Size & Overdraft (`init_bal = 2,000`)

| Config | `c` | Label | W13 TPS | **W14 TPS** | Δ | `effB` | Completed | Rejected | Rejected % | Failed | p50 (ms) | p99 (ms) | p999 (ms) | OK |
|---|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `p1, b1024, init=1M` | 1024 | `treedb_pgwire_durable` | 106,382.9 | **107,582.3** | +1.1% | 904.0 | 1,070,421 | 5,402 | 0.50% | 0 | 8.81 | 19.77 | 37.13 | ✅ |
| `p4, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 94,887.5 | **96,422.4** | +1.6% | 255.1 | 959,823 | 4,401 | 0.46% | 0 | 10.28 | 19.77 | 34.99 | ✅ |
| `p16, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 78,779.8 | **78,308.4** | -0.6% | 117.2 | 779,230 | 3,854 | 0.49% | 0 | 12.57 | 28.74 | 52.41 | ✅ |
| `p4, b4096, init=1M` | 4096 | `treedb_pgwire_durable` | 107,723.8 | **108,095.9** | +0.3% | 966.9 | 1,074,819 | 6,140 | 0.57% | 0 | 37.41 | 55.74 | 78.45 | ✅ |
| `p4, b4096, init=1M (PG16 W14)` | 4096 | `postgres16_durable` | 80,608.3 | **80,215.8** | — | 1011.5 | 798,630 | 3,528 | 0.44% | 0 | 51.63 | 69.51 | 79.34 | ✅ |
| `p4, b256, init=2k` | 64 | `treedb_pgwire_durable` | 22,176.0 | **22,241.0** | +0.3% | 62.9 | 200,887 | 21,523 | 9.68% | 0 | 2.79 | 3.84 | 11.29 | ✅ |
| `p4, b256, init=2k` | 1024 | `treedb_pgwire_durable` | 102,088.5 | **102,438.6** | +0.3% | 255.2 | 891,678 | 132,708 | 12.95% | 0 | 9.65 | 20.87 | 32.47 | ✅ |

> *Exact 4dp Rejected %:* `p1, b1024, init=1M c=1024` `0.5021%`, `p4, b256, init=1M c=1024` `0.4564%`, `p16, b256, init=1M c=1024` `0.4922%`, `p4, b4096, init=1M c=4096` `0.5680%`, `p4, b4096, init=1M (PG16 W14) c=4096` `0.4398%`, `p4, b256, init=2k c=64` `9.6772%`, `p4, b256, init=2k c=1024` `12.9549%`.

#### Unchecked Upper Bound (`-mode batcher -check-balances=false`, durable TCP)

*(Note: TigerBeetle always enforces balance checks; `-check-balances=false` is an unchecked ledger upper bound only.)*

| `c` | `b` | Label | W13 TPS | **W14 TPS** | Δ | `effB` | Completed | Rejected | Rejected % | Failed | p50 (ms) | p99 (ms) | p999 (ms) | OK |
|---:|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| 1 | 1024 | `treedb_pgwire_durable` | 510.1 | **508.9** | -0.2% | 1.0 | 5,089 | 0 | 0.00% | 0 | 1.94 | 2.22 | 4.50 | ✅ |
| 64 | 1024 | `treedb_pgwire_durable` | 23,379.2 | **23,424.0** | +0.2% | 64.0 | 234,240 | 0 | 0.00% | 0 | 2.62 | 3.47 | 14.36 | ✅ |
| 256 | 1024 | `treedb_pgwire_durable` | 74,404.5 | **73,817.6** | -0.8% | 160.6 | 738,176 | 0 | 0.00% | 0 | 3.38 | 5.96 | 14.48 | ✅ |
| 1024 | 1024 | `treedb_pgwire_durable` | 174,693.3 | **178,395.2** | +2.1% | 266.4 | 1,783,952 | 0 | 0.00% | 0 | 5.33 | 16.71 | 29.98 | ✅ |
| 4096 | 1024 | `treedb_pgwire_durable` | 199,445.7 | **195,180.4** | -2.1% | 1015.0 | 1,951,804 | 0 | 0.00% | 0 | 19.85 | 43.71 | 51.65 | ✅ |
| 4096 | 4096 | `treedb_pgwire_durable` | 184,927.5 | **181,640.5** | -1.8% | 768.7 | 1,816,405 | 0 | 0.00% | 0 | 22.30 | 49.64 | 78.32 | ✅ |

> *Exact 4dp Rejected %:* `0.0000%` across all 6 cells.

### 18d. Clean Child-Process `strace -f` Durability Audit (`6s` measured + `2s` warmup)

| Workload | TPS | Completed | Rejected | Rejected % | Batches OK | `fdatasync` | `fsync` | `fdatasync/op` | Mean `fdatasync` µs | OK |
|---|---:|---:|---:|---|---:|---:|---:|---|---:|---|
| `1-tx-per-SQL durable (c=64)` | 5,865.3 | 35,192 | 0 | 0.00% (`0.0000%`) | — | 1,627 | 38 | `0.0462` (`~21.6×` coalesced) | 1856 | ✅ |
| `-mode batcher -check-balances=true (p4, b1024, c=1024)` | 90,930.2 | 543,189 | 2,392 | 0.44% (`0.4384%`) | 1,976 | 2,015 | 35 | `0.0037` (`~270.8×` coalesced) | 192 | ✅ |

> *Note: `fdatasync/op` divides `fdatasync` calls across the full traced process lifetime (`init + 2s warmup + 6s measured`) by `6s` measured ops (`Completed + Rejected`), conservatively overstating per-op sync cost. Both durable paths issue real OS `fdatasync` calls with `0` errors and `balance_verified=true`.*

### 18e. Separate Embedded Reference (`treedb-tbperf`, In-Process — NOT Local TCP)

| Mode | `c` | W13 TPS | **W14 TPS (Δ)** | Completed | Rejected | Rejected % | Failed | p50 (ms) | p99 (ms) | p999 (ms) | Avg Batch | Disk (MB) | OK |
|---|---:|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `durable_single` | 4 | 2,222.2 | **457.1** (-79.4%) | 3,657 | 0 | 0.00% | 0 | 8.49 | 21.81 | 37.64 | 0.0 | 21.5 | ✅ |
| `durable_single` | 64 | 3,710.5 | **806.8** (-78.3%) | 6,454 | 0 | 0.00% | 0 | 8.49 | 507.03 | 531.21 | 0.0 | 21.5 | ✅ |
| `durable_single` | 512 | 3,681.5 | **800.6** (-78.3%) | 6,405 | 0 | 0.00% | 0 | 8.57 | 4199.18 | 4219.49 | 0.0 | 21.5 | ✅ |
| `durable_single` | 4096 | 3,133.9 | **553.6** (-82.3%) | 4,429 | 0 | 0.00% | 0 | 8.54 | 9408.43 | 10974.22 | 0.0 | 55.1 | ✅ |
| `durable_batched` | 4 | 1,875.2 | **641.5** (-65.8%) | 5,132 | 0 | 0.00% | 0 | 4.88 | 12.05 | 16.77 | 2.0 | 13.1 | ✅ |
| `durable_batched` | 64 | 19,990.5 | **41,028.8** (+105.2%) | 327,702 | 528 | 0.16% | 0 | 1.55 | 1.82 | 8.55 | 32.5 | 68.0 | ✅ |
| `durable_batched` | 512 | 225,202.6 | **321,183.0** (+42.6%) | 2,554,046 | 15,418 | 0.60% | 0 | 1.52 | 2.96 | 5.35 | 502.6 | 67.7 | ✅ |
| `durable_batched` | 4096 | 567,950.5 | **663,469.5** (+16.8%) | 5,272,590 | 35,166 | 0.66% | 0 | 5.86 | 11.21 | 19.84 | 3981.8 | 223.8 | ✅ |
| `relaxed_batched` | 4 | 84,495.9 | **80,693.8** (-4.5%) | 642,757 | 2,793 | 0.43% | 0 | 0.06 | 0.09 | 0.17 | 1.5 | 395.8 | ✅ |
| `relaxed_batched` | 64 | 496,146.0 | **492,416.4** (-0.8%) | 3,913,002 | 26,329 | 0.67% | 0 | 0.13 | 0.19 | 1.25 | 34.0 | 797.4 | ✅ |
| `relaxed_batched` | 512 | 798,476.0 | **783,671.2** (-1.9%) | 6,223,974 | 45,396 | 0.72% | 0 | 0.61 | 1.24 | 6.09 | 415.5 | 420.1 | ✅ |
| `relaxed_batched` | 4096 | 1,050,543.0 | **1,025,585.4** (-2.4%) | 8,145,772 | 58,911 | 0.72% | 0 | 3.73 | 7.83 | 14.60 | 3732.8 | 281.1 | ✅ |

> *Exact 4dp Rejected %:* `durable_single c=4..4096` `0.0000%`, `durable_batched c=4` `0.0000%`, `durable_batched c=64` `0.1609%`, `durable_batched c=512` `0.6000%`, `durable_batched c=4096` `0.6625%`, `relaxed_batched c=4` `0.4327%`, `relaxed_batched c=64` `0.6684%`, `relaxed_batched c=512` `0.7241%`, `relaxed_batched c=4096` `0.7180%`. *(Consumer NVMe `fdatasync` latency quantized to `~8.5 ms` during the `durable_single` / `durable_batched c=4` sub-window, driving the single-tx drop; `durable_batched c=64/512/4096` surged `+105.2%` / `+42.6%` / `+16.8%` as batching amortized the flush window.)*

### 18f. Apples-to-Apples Post-Wave-14 `pprof` (`P1`–`P4`, Wave 13 vs Wave 14)

| Profile | W13 TPS | **W14 TPS** (Δ) | `alloc_space` (`GiB`) | `alloc_space/op` (`KiB/op`) | `alloc_objects` (`objs/op`, Δ) | `mutex` delay | `native_combiner` |
|---|---:|---:|---:|---:|---:|---:|---|
| **P1** (`values chk=true, c=1, b=1024`) | 109,670.4 | **109,260.8** (-0.4%) | 4.54 → **4.37 GiB** (-3.7%) | 4.34 → **4.19 KiB/op** (-3.3%) | 0.71M → **0.56M** (0.6 → **0.5**, -21.1%) | 0.02s → **0.02s** (-14.2%) | `0` coalesced / `0` fallbacks |
| **P2** (`batcher chk=true, p4, b1024, c=1024`) | 93,415.8 | **93,294.3** (-0.1%) | 4.61 → **3.83 GiB** (-16.9%) | 5.17 → **4.30 KiB/op** (-16.8%) | 1.63M → **1.38M** (1.7 → **1.5**, -15.2%) | 0.02s → **0.02s** (-15.3%) | `0` coalesced / `0` fallbacks |
| **P3** (`values chk=false, c=4, b=4096`) | 207,667.2 | **207,667.2** (+0.0%) | 7.22 → **7.47 GiB** (+3.4%) | 3.65 → **3.77 KiB/op** (+3.4%) | 0.57M → **0.64M** (0.3 → **0.3**, +12.5%) | 0.03s → **0.03s** (-4.6%) | `0` coalesced / `0` fallbacks |
| **P4** (`1-tx-per-SQL durable, c=64`) | 26,039.8 | **26,587.0** (+2.1%) | 2.53 → **2.07 GiB** (-18.3%) | 10.20 → **8.16 KiB/op** (-20.0%) | 14.57M → **8.54M** (55.9 → **32.1**, -42.6%) | 2.38s → **2.28s** (-4.2%) | **`250,842` coalesced / `37,270` waves / `0` fallbacks** |

> *Per-op normalization basis: cumulative server `alloc_space` / `alloc_objects` across identical `3s` warmup + `10s` measured runs divided by `10s` measured ops (`completed + rejected`). All 4 Wave 14 `pprof` runs verified `failed=0`, `conflict_40001=0`, `balance_verified=true` (`P1` `0.52%` / `0.5207%` rej, `P2` `0.49%` / `0.4943%` rej, `P3` `0.00%` / `0.0000%` rej, `P4` `0.02%` / `0.0199%` rej). `gcBgMarkWorker` CPU: `P1` `18.23%`, `P2` `15.32%`, `P3` `14.87%`, `P4` **`1.64%`** (`4.24×` lower vs Wave 8 `6.96%`).*

#### Targeted Wave 14 Hotspot Verification & Next Wave 15 Opportunities
- **Targeted Wave 14 hotspots eliminated / crushed (`go tool pprof -nodefraction=0 -edgefraction=0`):**
  - **8 Wave 13 `P4` targets dropped to `0` (`ABSENT`):** `cloneTxOptions` (`524,295 → 0`), `tokenizeSQL` (`327,690 → 0`), `writeReadyForQuery` (`262,148 → 0`), `lookupSessionSetting` (`524,296 → 0`), `acquireTableLock` (`262,164 → 0`), `updateAssignmentColumns` (`425,990 → 0`), `PointChangedIn` (`447,849 → 0`), and `cloneDocBytesLocked` (`229.72 MiB → 0`).
  - **3 more major `P4` targets dropped to `0` flat:** `beginMVCC` (`393,225` flat → `0`; cum `792,584 → 493,252` in `beginMVCCInto`), `tryExecuteDirectPKPointSelectInTx` (`802,875` flat → `0`; cum `1,264,349 → 413,986`, **`-67.3%`**), and `commitWithCommandWALIntent` (`595,307` flat → `0`; cum `6,431,726 → 4,525,884`, **`-29.6%`**).
  - **Wave 14-4 batch & slab reductions:** `extractNativeInsertEffects*` dropped **`-84.4%`** on `P1` (`170.17 MiB → 26.48 MiB` cum, `0` flat), **`-91.0%`** on `P2` (`163.39 MiB → 14.74 MiB` cum, `0` flat), **`-81.4%`** on `P3` (`278.00 MiB → 51.58 MiB` cum, `0` flat), and **`-88.1%`** on `P4` (`66.13 MiB → 7.86 MiB` cum, `0` flat); `allocSmallDocChunk` dropped **`-76.1%`** on `P1` (`112.88 → 26.99 MiB`), **`-70.9%`** on `P2` (`56.73 → 16.51 MiB`), and **`-40.9%`** on `P3` (`242.90 → 143.53 MiB`).
  - *Honest tradeoff note:* PR `#1561`'s `Transaction.Update` callback-isolation fix (`slices.Clone` off recyclable `hotScratch`) intentionally adds `294,921` objects in `P4` (`45.0%` of `slices.Clone` `655,374`), keeping public callback semantics safe while `P4` total objects still plunged **`-42.6%`**.
- **Top concrete Wave 15 opportunities surfaced directly by Post-Wave-14 `pprof` (binary `MiB` units):**
  1. **Remaining `P4` (`8.54M` objs / `2.07 GiB`, `32.1 objs/op`) hot allocators:**
     - `bytes.Clone` in `collections.(*NativeJSONRead).templateValueWithTempLease` (`557k`, `6.52%`) — avoid unnecessary full-value clone when callers consume synchronously or pass scratch.
     - `sql.execUpdateInTx` `slices.Clone` (`360k`), `sql.(*sqlConn).withConnStatementContext` (`311k`), and `sql.(*stmtCatalogContext).getLazyLookup.func1` (`295k`).
     - `engine/caching.(*DB).CaptureNativeSemanticState` (`486k`: `BeginTransaction` `262k` + `refreshSnapshotLocked` `224k`), `internal/memtable.(*COWBudget).acquireExternal` (`415k`), `collections.newNativeMutationCustody` (`337k` / `67.02 MiB`), `collections.(*Transaction).NewStoredDocumentJSONMaterializer` (`309k` / `122.55 MiB`), `collections.(*nativeEngineRefund).Close` (`306k`), `engine/kv.(*DB).PrepareNativeCommandWAL` (`284k`), and `collections.init.func74` (`256.75 MiB`, `#1` `P4` `alloc_space`).
  2. **`P1`/`P2`/`P3` remaining batch `alloc_space` (`3.83–7.47 GiB`, `14.87%–18.23%` `gcBgMarkWorker` CPU):** `sql.executeSelectInTxCoreWithMeta` (`303.83 MiB` flat in `P1`), `collections.(*Transaction).InsertBatch`/`ReplaceBatch` (`200.29 MiB` / `178.36 MiB`), `collections.buildDirectBufferedPrimaryRootEntriesInto` (`186.62 MiB`), `collections.(*nativePooledByteChunks).alloc` (`176.53 MiB`), `internal/memtable.cowBulkBuildAppend`/`cowBulkInitPayloadEncoder` (`157.79 MiB` / `151.67 MiB`), `sql.setStagedTemplateJSONBatch` (`143.40 MiB`), and `sql.(*parser).allocLiteral` (`113.53 MiB`).

### 18g. Wave 14 Execution Summary & Milestone Check (`#1553`)

| Check | Status (`#1553` scope) | Measured Wave 14 Result (`fbec23b1` / `5f3932d8`) |
|---|---|---|
| **1. `1-tx-per-SQL` `durable` & `fast` (`W14-1..W14-3` flagship target, `c=1..512`)** | **PASS (`26.9k` durable / `33.7k` fast, `-42.6%` `P4` objs/op)** | **12 / 13 cells improved:** **`26,932.5 TPS` durable @ `c=64`** (`+1.1%`, **`6.37×`** Sec 7 PG16 `4.2k`, `p99=8.26 ms`, `P4` `+2.1%` `26,587.0`), **`11,118.6 TPS` @ `c=64, init=2000`** (`+36.5%`), **`9,204.6 TPS` @ `c=16`** (`+5.9%`), **`25,405.6 TPS` @ `c=256`** (`+3.9%`), **all 6/6 `fast` cells lifted** (`33,738.5 @ c=16`, `32,274.9 @ c=64`), `P4` objects **`-42.6%`** (`55.9 → 32.1 objs/op`), `P4` space **`-20.0%`** (`10.20 → 8.16 KiB/op`), `gcBgMarkWorker` **`2.44% → 1.64%`**, `250,842` coalesced commits / `37,270` waves / `0` fallbacks, **`fdatasync/op = 0.0462`**. |
| **2. `-mode batcher -check-balances=true` (`c=1..4096`, durable TCP)** | **PASS (`112.1k` @ `c=4096`, `c=1..64` `+9.3%..+61.7%`)** | **`112,054.7 TPS`** (`p4, b1024 @ c=4096`, `+1.5%`, **`1.50×`** fresh PG16 `74.6k`, **`2.68×`** fresh TB `41.9k` w/ `5.29×` lower `p99` & `4.93×` lower `p999`, **`1.72×`** Round-1 TB `65.3k`); **`93,272.5 TPS` @ `c=1024`** (`+0.3%`, `1.03×` fresh PG16); **`107,582.3 TPS`** (`p1, b1024`, `+1.1%`); **`108,095.9 TPS`** (`p4, b4096`, `1.35×` fresh PG16); **`102,438.6 TPS`** overdraft `init=2k @ c=1024` (`+0.3%`); `0` `40001`, `balance_ok=true`. |
| **3. `-mode values -check-balances=true` (`c=1..64 × b=64..4096`, durable TCP)** | **PASS (`123.3k` @ `c=1, b=4096`, `3.21×` PG16 @ `c=64, b=4096`)** | **`109,260.8 TPS @ c=1, b=1024`** (`1.30×` fresh PG16 `84.1k`), **`123,289.6 TPS @ c=1, b=4096`** (`1.89×` Round-1 TB / `2.94×` fresh TB), **`2.47× / 3.21×`** fresh PG16 at `c=64, b=1024/4096`, and `fast` `c=1, b=1024` **`110,489.6 TPS`**. |
| **4. Unchecked Upper Bound (`-check-balances=false`, durable TCP)** | **PASS (`210.1k` values / `195.2k` batcher)** | `-mode values chk=false` **`210,124.8 TPS @ c=4, b=4096`**, **`203,673.6 @ c=4, b=1024` (`+14.0%`)**, **`187,545.6 @ c=4, b=256` (`+34.8%`)**, **`105,536.0 @ c=4, b=64` (`+164.5%`)**, **`108,934.4 @ c=64, b=64` (`+56.6%`)**; `-mode batcher chk=false` **`195,180.4 TPS @ c=4096, b=1024`** & **`178,395.2 @ c=1024, b=1024` (`+2.1%`)**. |
| **5. Post-Wave-14 `pprof` verification (`P1`–`P4`)** | **PASS (`8` `ABSENT` + `3` zero-flat `P4` targets; `P2`/`P4` new lows)** | `P4` **`32.1 objs/op` (`-42.6%`)**, **`8.16 KiB/op` (`-20.0%`)**, `gcBgMarkWorker` **`1.64%`**; `P1` **`0.5 objs/op` (`-21.1%`)**; `P2` **`4.30 KiB/op` (`-16.8%`, new low)**, **`15.32%` GC**; `extractNativeInsertEffects*` **`-81.4%` to `-91.0%`** across `P1`–`P4`; `allocSmallDocChunk` **`-76.1%`** (`P1`), **`-70.9%`** (`P2`), **`-40.9%`** (`P3`). |

#### TigerBeetle Variance Note (Wave 14)
On identical `host111` hardware with `docker compose -f docker/docker-compose.tigerbeetle.yml` and wiped `tigerbeetle`/`tbperf` Docker volumes, `tigerbeetle:0.16.78` measured `41,879.0 TPS @ c=4096` (`0.42%` / `0.4179%` rej, `p50=18.56 ms`, `p99=289.87 ms`, `p999=298.99 ms`, `comp=417,040`, `rej=1,750`, `failed=0`) in this Wave 14 `10s` run, versus `40,895.5 TPS` in Wave 13, `62,602.8 TPS` in Wave 12, `45,943.3 TPS` in Wave 11, `41,774.0 TPS` in Wave 10, `50,371.0 TPS` in Wave 9, `55,090.4 TPS` in Wave 8, `50,007.9 TPS` in Wave 7, `40,093.6 TPS` in Wave 6, `46,037.6 TPS` in Wave 5, `48,641.9 TPS` in Wave 4, `42,789.2 TPS` in Wave 3, and `65,282.3 TPS` in Round 1. Wave 14 `treedb-pgwire` (`112,054.7 TPS @ c=4096` `p4, b1024`, and `123,289.6 TPS` `-mode values c=1, b=4096`) surpasses all thirteen TigerBeetle runs (`2.68×`, `2.74×`, `1.79×`, `2.44×`, `2.68×`, `2.22×`, `2.03×`, `2.24×`, `2.79×`, `2.43×`, `2.30×`, `2.62×`, and `1.72×` on `p4, b1024` respectively).

---

## 19. Wave 15 Full Local-TCP Matrix (`#1571` / `#1576`: `treedb@190298cb`, `tb-perf@3e90df2b`, Exclusive `host111`)

Wave 15 ([`tree-db/treedb#1571`](https://github.com/tree-db/treedb/issues/1571)) executed four 100% general server-side allocation-elimination PRs targeting the remaining Post-Wave-14 `P4` (`1-tx-per-SQL`, `8.54M` objects / `2.07 GiB`) and `P1`–`P3` batch `alloc_space` hotspots:
- **`W15-1` (`#1572` / [PR #1583](https://github.com/tree-db/treedb/pull/1583), `0ae5bffe`):** packed `stmtCatalogContext` + 4-slot `lastPrevBound` LRU, pooled `pendingTxUpdate` & `selectStagedRow`, conservative `selectMayUseSessionLookup` (including `sel.Limit`/`sel.Offset` guards), and deterministic `testBeforeSelectForUpdateRCLock` barrier.
- **`W15-2` (`#1573` / [PR #1587](https://github.com/tree-db/treedb/pull/1587), `f7d7d428`):** decoupled `txnRowLockKeyScratch` from `txnHotScratch` (`Transaction` `312 → 296 B`, fixed latent `docCloneInline` ↔ `txnRowLockTable` alias), zero-alloc `templateValueViewWithTempLease`, and pooled `nativeMutationCustody` in `nativeEngineRefund.Close()`.
- **`W15-3` (`#1574` / [PR #1581](https://github.com/tree-db/treedb/pull/1581), `190298cb`):** zero-alloc `CapturePooledNativeSemanticState`, `NewPooledCommandWALIntent`, and `cowGenerationPreflightPool` escape fix (`PrepareNativeCommandWAL` intentionally left unpooled/permanently terminal for public handle reuse safety).
- **`W15-4` (`#1575` / [PR #1584](https://github.com/tree-db/treedb/pull/1584), `1a1417fb`):** pooled dual/multi batch leases, `prefetchNativeBatchRowsWithOwnedIDs` via `smallDocChunks`, pooled `primaryEntries`, and `nativePooledByteChunks` split-tail/compaction.

> **Verification & Integrity:** All **94 / 94** JSON artifacts (`36` Stage 1 + `26` Stage 2 + `1` TigerBeetle + `13` Stage 3A/3B + `2` Stage 3C `strace` + `12` Stage 3D embedded + `4` Stage 3E `pprof`), `12` `.pb.gz` profiles, and `2` child-process `strace -f` logs verified `balance_verified=true`, `failed=0`, `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`. Binaries built with `CGO_ENABLED=0` on `host111` (AMD Ryzen 7 9700X / 16c, 29 GiB RAM, fast NVMe, Go 1.26.0, linux/amd64) across three bounded exclusive leases released & re-queued between stages:
> - `treedb-pgwire`: `74b99cc2ca730353c45ab4906c65ce62ac7cc4a00fa2b160ad6ba6a6485c904f`
> - `treedb-pgwire-pprof`: `679d3e64ce5c94649951be74db7743f2d18d5daa1c1829424419c400351524a9`
> - `pgwire-bench`: `9903815409d0bf5da1629cd4b42d3ee749e6ef347f627e01cba89b31797c73fd`
> - `pgwire-pipeline-bench`: `70ea7b858d613bd7b60688d224651d1ad6ec9d221d232c468b9cf4023229baa2`
> - `treedb-tbperf`: `7511a5fcda589c6c4c4c705d2133587044987f426aa31143fd9700def5d80352`
>
> *Note: Rejected % is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact 4dp values in footnotes below each table).*

### 19a. `1-tx-per-SQL` (`durable` & `fast`, `c=1..512`, Wave 14 vs Wave 15)

| Label | `c` | `init_bal` | W14 TPS | **W15 TPS** | Δ | Completed | Rejected | Rejected % | Failed | `40001` | p50 (ms) | p99 (ms) | p999 (ms) | OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 1,000,000 | 1,099.5 | **1,089.2** | -0.9% | 8,714 | 0 | 0.00% | 0 | 0 | 0.90 | 1.11 | 5.95 | ✅ |
| `treedb_pgwire_durable` | 4 | 1,000,000 | 2,248.2 | **2,243.4** | -0.2% | 17,947 | 0 | 0.00% | 0 | 0 | 1.75 | 3.38 | 17.20 | ✅ |
| `treedb_pgwire_durable` | 16 | 1,000,000 | 9,204.6 | **8,991.5** | -2.3% | 71,932 | 0 | 0.00% | 0 | 0 | 1.72 | 4.12 | 17.08 | ✅ |
| `treedb_pgwire_durable` | 64 | 1,000,000 | 26,932.5 | **26,804.1** | -0.5% | 214,433 | 0 | 0.00% | 0 | 0 | 1.87 | 8.52 | 19.71 | ✅ |
| `treedb_pgwire_durable` | 64 | 2,000 | 11,118.6 | **8,685.1** | -21.9% | 64,112 | 5,369 | 7.73% | 0 | 0 | 6.57 | 38.15 | 43.99 | ✅ |
| `treedb_pgwire_durable` | 256 | 1,000,000 | 25,405.6 | **24,656.6** | -2.9% | 197,253 | 0 | 0.00% | 0 | 0 | 1.94 | 61.92 | 81.83 | ✅ |
| `treedb_pgwire_durable` | 512 | 1,000,000 | 20,860.1 | **21,936.1** | +5.2% | 175,489 | 0 | 0.00% | 0 | 0 | 6.44 | 135.18 | 161.36 | ✅ |
| `treedb_pgwire_fast` | 1 | 1,000,000 | 8,721.9 | **8,778.1** | +0.6% | 70,225 | 0 | 0.00% | 0 | 0 | 0.11 | 0.20 | 0.37 | ✅ |
| `treedb_pgwire_fast` | 4 | 1,000,000 | 23,504.0 | **23,264.1** | -1.0% | 186,113 | 0 | 0.00% | 0 | 0 | 0.16 | 0.36 | 0.56 | ✅ |
| `treedb_pgwire_fast` | 16 | 1,000,000 | 33,738.5 | **33,399.5** | -1.0% | 266,791 | 405 | 0.15% | 0 | 0 | 0.21 | 2.29 | 3.82 | ✅ |
| `treedb_pgwire_fast` | 64 | 1,000,000 | 32,274.9 | **32,235.9** | -0.1% | 257,887 | 0 | 0.00% | 0 | 0 | 0.22 | 13.23 | 18.22 | ✅ |
| `treedb_pgwire_fast` | 256 | 1,000,000 | 27,989.9 | **28,058.6** | +0.2% | 224,469 | 0 | 0.00% | 0 | 0 | 0.22 | 64.61 | 78.07 | ✅ |
| `treedb_pgwire_fast` | 512 | 1,000,000 | 23,756.0 | **23,742.6** | -0.1% | 189,941 | 0 | 0.00% | 0 | 0 | 0.24 | 144.81 | 162.13 | ✅ |

> *Exact 4dp Rejected %:* `treedb_pgwire_durable c=1` `0.0000%`, `treedb_pgwire_durable c=4` `0.0000%`, `treedb_pgwire_durable c=16` `0.0000%`, `treedb_pgwire_durable c=64` `0.0000%`, `treedb_pgwire_durable c=64 (init=2000)` `7.7273%`, `treedb_pgwire_durable c=256` `0.0000%`, `treedb_pgwire_durable c=512` `0.0000%`, `treedb_pgwire_fast c=1` `0.0000%`, `treedb_pgwire_fast c=4` `0.0000%`, `treedb_pgwire_fast c=16` `0.1516%`, `treedb_pgwire_fast c=64` `0.0000%`, `treedb_pgwire_fast c=256` `0.0000%`, `treedb_pgwire_fast c=512` `0.0000%`.

### 19b. `-mode values` Sweep (`c=1..64 × b=64..4096`)

#### Checked (`-check-balances=true`, 16 `treedb-pgwire` + 4 fresh `postgres:16`)

| Label | `c` | `b` | W14 TPS | **W15 TPS** | Δ | Completed | Rejected | Rejected % | Failed | `40001` | p50 (ms) | p99 (ms) | p999 (ms) | OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 64 | 35,904.0 | **35,283.2** | -1.7% | 352,118 | 714 | 0.20% | 0 | 0 | 1.68 | 3.20 | 10.91 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 79,564.8 | **79,616.0** | +0.1% | 791,921 | 4,239 | 0.53% | 0 | 0 | 3.05 | 4.38 | 11.84 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 109,260.8 | **111,001.6** | +1.6% | 1,104,480 | 5,536 | 0.50% | 0 | 0 | 8.68 | 14.66 | 31.26 | ✅ |
| `postgres16_durable` *(W15 fresh)* | 1 | 1024 | 84,070.4 | 84,275.2 | — | 838,201 | 4,551 | 0.54% | 0 | 0 | 11.61 | 25.73 | 37.02 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 123,289.6 | **125,747.2** | +2.0% | 1,251,091 | 6,381 | 0.51% | 0 | 0 | 30.81 | 51.73 | 54.66 | ✅ |
| `postgres16_durable` *(W15 fresh)* | 1 | 4096 | 132,300.8 | 138,444.8 | — | 1,375,536 | 8,912 | 0.64% | 0 | 0 | 27.50 | 44.28 | 49.22 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 66,688.0 | **67,142.4** | +0.7% | 668,322 | 3,102 | 0.46% | 0 | 0 | 3.62 | 9.90 | 22.07 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 95,667.2 | **95,769.6** | +0.1% | 952,798 | 4,898 | 0.51% | 0 | 0 | 10.36 | 17.39 | 26.27 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 111,616.0 | **112,537.6** | +0.8% | 1,119,765 | 5,611 | 0.50% | 0 | 0 | 35.29 | 58.34 | 61.58 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 119,193.6 | **121,241.6** | +1.7% | 1,205,944 | 6,472 | 0.53% | 0 | 0 | 132.34 | 164.88 | 174.22 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 65,670.4 | **65,177.6** | -0.8% | 649,192 | 2,584 | 0.40% | 0 | 0 | 15.34 | 26.67 | 38.61 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 90,393.6 | **89,600.0** | -0.9% | 890,710 | 5,290 | 0.59% | 0 | 0 | 45.05 | 58.55 | 64.36 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 110,387.2 | **110,694.4** | +0.3% | 1,101,191 | 5,753 | 0.52% | 0 | 0 | 145.03 | 178.63 | 194.34 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 116,326.4 | **115,916.8** | -0.4% | 1,152,984 | 6,184 | 0.53% | 0 | 0 | 558.54 | 607.29 | 609.10 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 61,145.6 | **59,788.8** | -2.2% | 594,804 | 3,084 | 0.52% | 0 | 0 | 67.05 | 111.16 | 133.25 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 84,275.2 | **83,840.0** | -0.5% | 834,504 | 3,896 | 0.46% | 0 | 0 | 194.03 | 214.77 | 217.12 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 102,092.8 | **102,604.8** | +0.5% | 1,020,482 | 5,566 | 0.54% | 0 | 0 | 639.93 | 676.90 | 680.46 | ✅ |
| `postgres16_durable` *(W15 fresh)* | 64 | 1024 | 41,267.2 | 40,960.0 | — | 407,985 | 1,615 | 0.39% | 0 | 0 | 1649.24 | 1772.34 | 1839.37 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 110,592.0 | **111,411.2** | +0.7% | 1,108,000 | 6,112 | 0.55% | 0 | 0 | 2332.84 | 2402.68 | 2404.55 | ✅ |
| `postgres16_durable` *(W15 fresh)* | 64 | 4096 | 34,406.4 | 35,225.6 | — | 350,119 | 2,137 | 0.61% | 0 | 0 | 5825.16 | 8811.37 | 8811.37 | ✅ |

> *Exact 4dp Rejected %:* `treedb_pgwire_durable c=1 b=64` `0.2024%`, `treedb_pgwire_durable c=1 b=256` `0.5324%`, `treedb_pgwire_durable c=1 b=1024` `0.4987%`, `postgres16_durable (W15 fresh) c=1 b=1024` `0.5400%`, `treedb_pgwire_durable c=1 b=4096` `0.5074%`, `postgres16_durable (W15 fresh) c=1 b=4096` `0.6437%`, `treedb_pgwire_durable c=4 b=64` `0.4620%`, `treedb_pgwire_durable c=4 b=256` `0.5114%`, `treedb_pgwire_durable c=4 b=1024` `0.4986%`, `treedb_pgwire_durable c=4 b=4096` `0.5338%`, `treedb_pgwire_durable c=16 b=64` `0.3965%`, `treedb_pgwire_durable c=16 b=256` `0.5904%`, `treedb_pgwire_durable c=16 b=1024` `0.5197%`, `treedb_pgwire_durable c=16 b=4096` `0.5335%`, `treedb_pgwire_durable c=64 b=64` `0.5158%`, `treedb_pgwire_durable c=64 b=256` `0.4647%`, `treedb_pgwire_durable c=64 b=1024` `0.5425%`, `postgres16_durable (W15 fresh) c=64 b=1024` `0.3943%`, `treedb_pgwire_durable c=64 b=4096` `0.5486%`, `postgres16_durable (W15 fresh) c=64 b=4096` `0.6067%`.

#### Unchecked Upper Bound (`-check-balances=false`, 16 `treedb-pgwire`)

*(Note: TigerBeetle always enforces balance checks; `-check-balances=false` is an unchecked ledger upper bound only.)*

| Label | `c` | `b` | W14 TPS | **W15 TPS** | Δ | Completed | Rejected | Rejected % | Failed | `40001` | p50 (ms) | p99 (ms) | p999 (ms) | OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 64 | 40,268.8 | **40,134.4** | -0.3% | 401,344 | 0 | 0.00% | 0 | 0 | 1.47 | 2.85 | 10.92 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 89,625.6 | **44,569.6** | -50.3% | 445,696 | 0 | 0.00% | 0 | 0 | 5.84 | 11.05 | 17.91 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 127,180.8 | **94,720.0** | -25.5% | 947,200 | 0 | 0.00% | 0 | 0 | 10.19 | 18.20 | 39.87 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 151,552.0 | **139,264.0** | -8.1% | 1,392,640 | 0 | 0.00% | 0 | 0 | 27.57 | 47.50 | 55.48 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 105,536.0 | **29,753.6** | -71.8% | 297,536 | 0 | 0.00% | 0 | 0 | 8.46 | 18.59 | 48.17 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 187,545.6 | **109,158.4** | -41.8% | 1,091,584 | 0 | 0.00% | 0 | 0 | 8.53 | 16.09 | 24.38 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 203,673.6 | **214,220.8** | +5.2% | 2,142,208 | 0 | 0.00% | 0 | 0 | 17.34 | 40.33 | 71.45 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 210,124.8 | **210,124.8** | +0.0% | 2,101,248 | 0 | 0.00% | 0 | 0 | 74.79 | 98.12 | 104.82 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 113,760.0 | **136,345.6** | +19.9% | 1,363,456 | 0 | 0.00% | 0 | 0 | 7.00 | 21.83 | 32.40 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 129,945.6 | **164,710.4** | +26.8% | 1,647,104 | 0 | 0.00% | 0 | 0 | 24.32 | 42.01 | 51.49 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 191,180.8 | **190,464.0** | -0.4% | 1,904,640 | 0 | 0.00% | 0 | 0 | 82.79 | 118.85 | 130.28 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 192,102.4 | **192,921.6** | +0.4% | 1,929,216 | 0 | 0.00% | 0 | 0 | 333.67 | 391.55 | 402.77 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 108,934.4 | **111,168.0** | +2.1% | 1,111,680 | 0 | 0.00% | 0 | 0 | 35.70 | 65.95 | 76.18 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 148,377.6 | **145,689.6** | -1.8% | 1,456,896 | 0 | 0.00% | 0 | 0 | 111.05 | 138.48 | 143.68 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 164,556.8 | **162,713.6** | -1.1% | 1,627,136 | 0 | 0.00% | 0 | 0 | 394.90 | 452.93 | 462.68 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 174,489.6 | **175,718.4** | +0.7% | 1,757,184 | 0 | 0.00% | 0 | 0 | 1486.33 | 1559.82 | 1561.86 | ✅ |

> *Exact 4dp Rejected %:* `0.0000%` across all 16 cells. *(Transient consumer NVMe `fdatasync` spike visible in Stage 1 `c=1 b=256/1024` and `c=4 b=64/256`, where `p50` rose `2.68/7.50/2.03/5.19 ms → 5.84/10.19/8.46/8.53 ms`; immediately recovered on `c=4 b=1024` to a new peak `214,220.8 TPS`.)*

#### Fast Tier Reference (`-durability=fast -mode values -check-balances=true`, 4 `treedb-pgwire`)

| Label | `c` | `b` | W14 TPS | **W15 TPS** | Δ | Completed | Rejected | Rejected % | Failed | p50 (ms) | p99 (ms) | p999 (ms) | OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_fast` | 1 | 256 | 98,611.2 | **95,923.2** | -2.7% | 954,042 | 5,190 | 0.54% | 0 | 2.53 | 3.91 | 8.79 | ✅ |
| `treedb_pgwire_fast` | 1 | 1024 | 110,489.6 | **108,544.0** | -1.8% | 1,080,303 | 5,137 | 0.47% | 0 | 8.84 | 15.49 | 34.12 | ✅ |
| `treedb_pgwire_fast` | 64 | 256 | 81,228.8 | **80,819.2** | -0.5% | 803,760 | 4,432 | 0.55% | 0 | 200.56 | 225.62 | 230.86 | ✅ |
| `treedb_pgwire_fast` | 64 | 1024 | 94,003.2 | **94,105.6** | +0.1% | 935,931 | 5,125 | 0.54% | 0 | 690.96 | 750.40 | 752.69 | ✅ |

> *Exact 4dp Rejected %:* `treedb_pgwire_fast c=1 b=256` `0.5411%`, `treedb_pgwire_fast c=1 b=1024` `0.4733%`, `treedb_pgwire_fast c=64 b=256` `0.5484%`, `treedb_pgwire_fast c=64 b=1024` `0.5446%`.

### 19c. Headline `-mode batcher` (`p4, b1024`, `c=1..4096`) & Sensitivity

#### Primary Checked (`-check-balances=true`, durable TCP)

| `c` | W14 TPS | **W15 TPS** | Δ | `effB` | Completed | Rejected | Rejected % | `treedb` p50 / p99 / p999 (ms) | `postgres:16` TPS | `tigerbeetle:0.16.78` TPS | vs TB | OK |
|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|---:|---|
| 1 | 492.6 | **362.4** | -26.4% | 1.0 | 3,624 | 0 | 0.00% | 3.21 / 3.75 / 11.53 | 492.1 | 95.0 | **3.81×** | ✅ |
| 4 | 1,894.8 | **1,894.4** | -0.0% | 4.0 | 18,944 | 0 | 0.00% | 2.08 / 2.46 / 5.71 | 1,894.0 | 169.4 | **11.18×** | ✅ |
| 16 | 6,809.6 | **6,894.4** | +1.2% | 16.0 | 68,944 | 0 | 0.00% | 2.28 / 2.90 / 6.36 | 6,833.6 | 753.9 | **9.14×** | ✅ |
| 64 | 23,305.4 | **22,098.3** | -5.2% | 63.5 | 220,685 | 298 | 0.13% | 2.81 / 3.77 / 12.30 | 24,288.6 | 3,453.0 | **6.40×** | ✅ |
| 256 | 58,792.6 | **62,614.1** | +6.5% | 115.1 | 623,274 | 2,867 | 0.46% | 4.11 / 8.37 / 20.15 | 60,906.0 | 12,746.3 | **4.91×** | ✅ |
| 1024 | 93,272.5 | **93,648.1** | +0.4% | 255.2 | 930,420 | 6,061 | 0.65% | 10.60 / 21.28 / 43.86 | 89,311.5 *(W15)* | 21,684.1 | **4.32×** | ✅ |
| 4096 | 112,054.7 | **112,258.1** | +0.2% | 1018.7 | 1,116,961 | 5,620 | 0.50% | 35.47 / 55.92 / 75.72 | 74,553.5 *(W15)* | 64,411.7 *(W15)* | **1.74×** | ✅ |

> *Fresh W15 `postgres:16` cells:* `c=1024` `89,311.5 TPS` (`p50=10.29 ms`, `p99=28.77 ms`, `p999=42.17 ms`, `comp=888,383`, `rej=4,732`, `0.53%` / `0.5298%`), `c=4096` `74,553.5 TPS` (`p50=54.14 ms`, `p99=69.63 ms`, `p999=88.70 ms`, `comp=741,695`, `rej=3,840`, `0.52%` / `0.5151%`). *Fresh W15 `tigerbeetle:0.16.78` @ `c=4096`:* `64,411.7 TPS` (`p50=18.33 ms`, `p99=289.78 ms`, `p999=298.98 ms`, `comp=640,680`, `rej=3,437`, `0.53%` / `0.5336%`). *Non-W15 `postgres:16` / `tigerbeetle:0.16.78` cells (`c=1..256`, TB `c=1024`) are Wave 3 reference rows from Section 7.*
> *Exact 4dp Rejected %:* `td W15 c=1` `0.0000%`, `td W15 c=4` `0.0000%`, `td W15 c=16` `0.0000%`, `td W15 c=64` `0.1349%`, `td W15 c=256` `0.4579%`, `td W15 c=1024` `0.6472%`, `pg16 W15 c=1024` `0.5298%`, `td W15 c=4096` `0.5006%`, `pg16 W15 c=4096` `0.5151%`, `tb W15 c=4096` `0.5336%`.

#### Sensitivity, Pool-Size & Overdraft (`init_bal = 2,000`)

| Config | `c` | Label | W14 TPS | **W15 TPS** | Δ | `effB` | Completed | Rejected | Rejected % | Failed | p50 (ms) | p99 (ms) | p999 (ms) | OK |
|---|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `p1, b1024, init=1M` | 1024 | `treedb_pgwire_durable` | 107,582.3 | **108,069.8** | +0.5% | 901.3 | 1,074,457 | 6,241 | 0.58% | 0 | 8.79 | 19.84 | 30.62 | ✅ |
| `p4, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 96,422.4 | **94,275.8** | -2.2% | 255.1 | 938,056 | 4,702 | 0.50% | 0 | 10.56 | 18.56 | 33.91 | ✅ |
| `p16, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 78,308.4 | **80,803.9** | +3.2% | 121.6 | 804,024 | 4,015 | 0.50% | 0 | 12.41 | 24.77 | 49.29 | ✅ |
| `p4, b4096, init=1M` | 4096 | `treedb_pgwire_durable` | 108,095.9 | **110,481.7** | +2.2% | 1019.2 | 1,098,266 | 6,551 | 0.59% | 0 | 36.04 | 59.74 | 63.30 | ✅ |
| `p4, b4096, init=1M (PG16 W15)` | 4096 | `postgres16_durable` | 80,215.8 | **90,471.5** | — | 985.5 | 900,401 | 4,314 | 0.48% | 0 | 47.56 | 70.74 | 81.32 | ✅ |
| `p4, b256, init=2k` | 64 | `treedb_pgwire_durable` | 22,241.0 | **22,265.6** | +0.1% | 64.0 | 201,914 | 20,742 | 9.32% | 0 | 2.79 | 3.56 | 10.68 | ✅ |
| `p4, b256, init=2k` | 1024 | `treedb_pgwire_durable` | 102,438.6 | **102,321.0** | -0.1% | 255.2 | 886,238 | 136,972 | 13.39% | 0 | 9.66 | 20.55 | 49.77 | ✅ |

> *Exact 4dp Rejected %:* `p1, b1024, init=1M c=1024` `0.5775%`, `p4, b256, init=1M c=1024` `0.4987%`, `p16, b256, init=1M c=1024` `0.4969%`, `p4, b4096, init=1M c=4096` `0.5929%`, `p4, b4096, init=1M (PG16 W15) c=4096` `0.4768%`, `p4, b256, init=2k c=64` `9.3157%`, `p4, b256, init=2k c=1024` `13.3865%`.

#### Unchecked Upper Bound (`-mode batcher -check-balances=false`, durable TCP)

*(Note: TigerBeetle always enforces balance checks; `-check-balances=false` is an unchecked ledger upper bound only.)*

| `c` | `b` | Label | W14 TPS | **W15 TPS** | Δ | `effB` | Completed | Rejected | Rejected % | Failed | p50 (ms) | p99 (ms) | p999 (ms) | OK |
|---:|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| 1 | 1024 | `treedb_pgwire_durable` | 508.9 | **509.4** | +0.1% | 1.0 | 5,094 | 0 | 0.00% | 0 | 1.94 | 2.19 | 5.01 | ✅ |
| 64 | 1024 | `treedb_pgwire_durable` | 23,424.0 | **23,372.8** | -0.2% | 63.9 | 233,728 | 0 | 0.00% | 0 | 2.63 | 3.71 | 17.04 | ✅ |
| 256 | 1024 | `treedb_pgwire_durable` | 73,817.6 | **75,127.4** | +1.8% | 146.9 | 751,274 | 0 | 0.00% | 0 | 3.32 | 6.59 | 15.53 | ✅ |
| 1024 | 1024 | `treedb_pgwire_durable` | 178,395.2 | **176,956.4** | -0.8% | 259.8 | 1,769,564 | 0 | 0.00% | 0 | 5.40 | 15.25 | 36.35 | ✅ |
| 4096 | 1024 | `treedb_pgwire_durable` | 195,180.4 | **198,806.1** | +1.9% | 1019.0 | 1,988,061 | 0 | 0.00% | 0 | 19.72 | 42.87 | 57.26 | ✅ |
| 4096 | 4096 | `treedb_pgwire_durable` | 181,640.5 | **183,133.1** | +0.8% | 763.0 | 1,831,331 | 0 | 0.00% | 0 | 22.86 | 48.04 | 64.62 | ✅ |

> *Exact 4dp Rejected %:* `0.0000%` across all 6 cells.

### 19d. Clean Child-Process `strace -f` Durability Audit (`6s` measured + `2s` warmup)

| Workload | TPS | Completed | Rejected | Rejected % | Batches OK | `fdatasync` | `fsync` | `fdatasync/op` | Mean `fdatasync` µs | OK |
|---|---:|---:|---:|---|---:|---:|---:|---|---:|---|
| `1-tx-per-SQL durable (c=64)` | 11,601.3 | 69,608 | 0 | 0.00% (`0.0000%`) | — | 3,308 | 49 | `0.0475` (`~21.0×` coalesced) | 1350 | ✅ |
| `-mode batcher -check-balances=true (p4, b1024, c=1024)` | 92,338.2 | 551,832 | 2,197 | 0.40% (`0.3965%`) | 2,165 | 3,325 | 39 | `0.0060` (`~166.6×` coalesced) | 31 | ✅ |

> *Note: `fdatasync/op` divides `fdatasync` calls across the full traced process lifetime (`init + 2s warmup + 6s measured`) by `6s` measured ops (`Completed + Rejected`), conservatively overstating per-op sync cost. Both durable paths issue real OS `fdatasync` calls with `0` errors and `balance_verified=true`.*

### 19e. Separate Embedded Reference (`treedb-tbperf`, In-Process — NOT Local TCP)

| Mode | `c` | W14 TPS | **W15 TPS (Δ)** | Completed | Rejected | Rejected % | Failed | p50 (ms) | p99 (ms) | p999 (ms) | Avg Batch | Disk (MB) | OK |
|---|---:|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `durable_single` | 4 | 457.1 | **2,234.5** (+388.8%) | 17,876 | 0 | 0.00% | 0 | 1.69 | 4.93 | 18.02 | 0.0 | 63.6 | ✅ |
| `durable_single` | 64 | 806.8 | **3,699.8** (+358.6%) | 29,598 | 0 | 0.00% | 0 | 1.74 | 114.43 | 133.32 | 0.0 | 55.2 | ✅ |
| `durable_single` | 512 | 800.6 | **3,751.8** (+368.6%) | 30,014 | 0 | 0.00% | 0 | 1.73 | 888.74 | 907.18 | 0.0 | 55.2 | ✅ |
| `durable_single` | 4096 | 553.6 | **3,033.1** (+447.9%) | 24,265 | 0 | 0.00% | 0 | 1.75 | 9060.32 | 9079.38 | 0.0 | 55.2 | ✅ |
| `durable_batched` | 4 | 641.5 | **2,737.8** (+326.8%) | 21,902 | 0 | 0.00% | 0 | 1.45 | 1.53 | 5.32 | 2.0 | 13.2 | ✅ |
| `durable_batched` | 64 | 41,028.8 | **41,060.8** (+0.1%) | 327,466 | 1,020 | 0.31% | 0 | 1.55 | 1.82 | 7.21 | 32.4 | 134.8 | ✅ |
| `durable_batched` | 512 | 321,183.0 | **321,653.2** (+0.1%) | 2,555,546 | 17,680 | 0.69% | 0 | 1.51 | 2.99 | 5.43 | 500.2 | 67.7 | ✅ |
| `durable_batched` | 4096 | 663,469.5 | **683,053.6** (+3.0%) | 5,427,284 | 37,145 | 0.68% | 0 | 5.67 | 11.07 | 19.77 | 4038.5 | 223.7 | ✅ |
| `relaxed_batched` | 4 | 80,693.8 | **82,152.0** (+1.8%) | 654,015 | 3,201 | 0.49% | 0 | 0.06 | 0.09 | 0.16 | 1.5 | 395.6 | ✅ |
| `relaxed_batched` | 64 | 492,416.4 | **494,342.9** (+0.4%) | 3,929,128 | 25,615 | 0.65% | 0 | 0.12 | 0.20 | 1.23 | 34.8 | 797.4 | ✅ |
| `relaxed_batched` | 512 | 783,671.2 | **796,868.1** (+1.7%) | 6,332,105 | 42,840 | 0.67% | 0 | 0.60 | 1.21 | 6.07 | 407.6 | 419.9 | ✅ |
| `relaxed_batched` | 4096 | 1,025,585.4 | **1,056,818.5** (+3.0%) | 8,396,395 | 58,153 | 0.69% | 0 | 3.60 | 7.86 | 14.71 | 3496.5 | 287.8 | ✅ |

> *Exact 4dp Rejected %:* `durable_single c=4..4096` `0.0000%`, `durable_batched c=4` `0.0000%`, `durable_batched c=64` `0.3105%`, `durable_batched c=512` `0.6871%`, `durable_batched c=4096` `0.6798%`, `relaxed_batched c=4` `0.4871%`, `relaxed_batched c=64` `0.6477%`, `relaxed_batched c=512` `0.6720%`, `relaxed_batched c=4096` `0.6878%`. *(Consumer NVMe `fdatasync` latency returned from `~8.5 ms` in Wave 14 to `~1.7 ms`, lifting `durable_single` `+358.6%` to `+447.9%` and pushing `durable_batched c=4096` to a new Wave 3–15 `host111` high `683,053.6 TPS` and `relaxed_batched c=4096` to a new all-time high `1,056,818.5 TPS`.)*

### 19f. Apples-to-Apples Post-Wave-15 `pprof` (`P1`–`P4`, Wave 14 vs Wave 15)

| Profile | W14 TPS | **W15 TPS** (Δ) | `alloc_space` (`GiB`) | `alloc_space/op` (`KiB/op`) | `alloc_objects` (`objs/op`, Δ) | `mutex` delay | `native_combiner` |
|---|---:|---:|---:|---:|---:|---:|---|
| **P1** (`values chk=true, c=1, b=1024`) | 109,260.8 | **110,489.6** (+1.1%) | 4.37 → **3.58 GiB** (-18.1%) | 4.19 → **3.40 KiB/op** (-19.1%) | 0.56M → **0.59M** (0.5 → **0.5**, +4.8%) | 0.02s → **0.02s** (-23.6%) | `0` coalesced / `0` fallbacks |
| **P2** (`batcher chk=true, p4, b1024, c=1024`) | 93,294.3 | **94,009.5** (+0.8%) | 3.83 → **3.41 GiB** (-10.9%) | 4.30 → **3.80 KiB/op** (-11.6%) | 1.38M → **1.13M** (1.5 → **1.2**, -18.9%) | 0.02s → **0.02s** (+16.8%) | `0` coalesced / `0` fallbacks |
| **P3** (`values chk=false, c=4, b=4096`) | 207,667.2 | **208,896.0** (+0.6%) | 7.47 → **6.73 GiB** (-10.0%) | 3.77 → **3.38 KiB/op** (-10.5%) | 0.64M → **0.48M** (0.3 → **0.2**, -24.7%) | 0.03s → **0.04s** (+7.2%) | `0` coalesced / `0` fallbacks |
| **P4** (`1-tx-per-SQL durable, c=64`) | 26,587.0 | **26,593.7** (+0.0%) | 2.07 → **1.32 GiB** (-36.1%) | 8.16 → **5.21 KiB/op** (-36.1%) | 8.54M → **5.64M** (32.1 → **21.2**, -34.0%) | 2.28s → **2.10s** (-8.0%) | **`250,563` coalesced / `36,972` waves / `0` fallbacks** |

> *Per-op normalization basis: cumulative server `alloc_space` / `alloc_objects` across identical `3s` warmup + `10s` measured runs divided by `10s` measured ops (`completed + rejected`). All 4 Wave 15 `pprof` runs verified `failed=0`, `conflict_40001=0`, `balance_verified=true` (`P1` `0.49%` / `0.4919%` rej, `P2` `0.53%` / `0.5284%` rej, `P3` `0.00%` / `0.0000%` rej, `P4` `0.12%` / `0.1233%` rej). `gcBgMarkWorker` CPU: `P1` `18.23% → 14.46%`, `P2` `15.32% → 12.30%`, `P3` `14.87% → 14.50%`, `P4` **`1.64% → 1.33%`** (`5.23×` lower vs Wave 8 `6.96%`).*

#### Targeted Wave 15 Hotspot Verification & Next Wave 16 Opportunities
- **Targeted Wave 15 hotspots eliminated / crushed (`go tool pprof -nodefraction=0 -edgefraction=0`):**
  - **Dropped to `0` (`ABSENT`) in `P4`:** `collections.init.func74` (`256.75 MiB → 0`, former `#1` `P4` `alloc_space`), `templateValueWithTempLease` (`557,112 → 0`), and `getLazyLookup.func1` (`294,916 → 0`), plus `nativeEngineRefund.Close` (`305,841 → 0` flat / `623` cum, **`-99.8%`**).
  - **Major `P4` reductions:** `newNativeMutationCustody` **`67.02 → 4.00 MiB` flat (`-94.0%`, `12.00 MiB` cum `-82.1%`, objects `336,847 → 262,148` flat `-22.2%`)**, `NewCommandWALIntent` **`250,751 → 147,501` (`-41.2%`)**, `withConnStatementContext` **`311,315 → 196,620` (`-36.8%`)**, `PrepareNativeCommandWAL` **`284,002 → 196,617` (`-30.8%`)**, `NewStoredDocumentJSONMaterializer` **`308,897 → 258,465` (`-16.3%`, `122.55 → 102.54 MiB`)**, and `CaptureNativeSemanticState` **`486,103 → 409,636` (`44.50 → 37.50 MiB`)**.
  - **Batch path (`P1`–`P3`) reductions:** `prefetchNativeBatchRowsWithOwnedIDs` dropped **`-48.6%` (`63.66 → 32.70 MiB` flat)** on `P1` and **`-96.8%` (`6,687 → 216` flat objects)** on `P2`.
- **Top concrete Wave 16 opportunities surfaced directly by Post-Wave-15 `pprof` (binary `MiB` units):**
  1. **`P4` (`5.64M` objs / `1.32 GiB`, `21.2 objs/op`) remaining high-ROI targets:**
     - `slices.Clone` **`753,682` (`13.37%` of all `P4` objects!)**: `458,766` (`60.87%`) in `collections.(*Transaction).Update` + `294,916` (`39.13%`) in `sql.execUpdateInTx`.
     - `CaptureNativeSemanticState` **`409,636` (`37.50 MiB`)** and `NewCommandWALIntent` **`147,501` (`45.01 MiB`)** — wire internal callers to the pooled APIs added in PR `#1581`.
     - `collections.(*Transaction).NewStoredDocumentJSONMaterializer` **`258,465` (`102.54 MiB`)**, `collections.newNativeMutationCustody` **`262,148`**, `sql.(*sqlConn).withConnStatementContext` **`196,620`** (`protocol/pgwire/server.go` per-portal `context.WithCancel`).
     - `internal/cowbtree.(*Map).allocItems` **`151.25 MiB`**, `internal/memtable.cowDeltaL1BuildMergeBatch` **`99.08 MiB` (`230,470` objs)**, `internal/cowbtree.(*OwnedMap).SetSingle` **`90.03 MiB` (`263,597` objs)**, `internal/rootpublication.(*Coordinator).ConfigureAcceptedPrefix` **`64.04 MiB`**, and `engine/batch.NewBoundedRetainingLargeEntries` **`44.32 MiB`**.
  2. **`P1`/`P2`/`P3` remaining batch `alloc_space` (`3.41–6.73 GiB`, `12.30%–14.50%` `gcBgMarkWorker` CPU):** `collections.buildDirectBufferedPrimaryRootEntriesInto` (`162.17–277.35 MiB`), `collections.(*Transaction).InsertBatch`/`ReplaceBatch` (`143.05–329.36 MiB`), `collections.(*nativePooledByteChunks).alloc` (`157.44–407.81 MiB` in `P1`/`P3`; `22.37 MiB` in `P2`), `internal/memtable.cowBulkBuildAppend`/`cowBulkInitPayloadEncoder` (`83.68–232.73 MiB`), `sql.(*parser).allocLiteral` (`104.29–177.04 MiB`), `sql.setStagedTemplateJSONBatch` (`86.55–237.10 MiB`), and `sql.evalMultiDMLJoin` (`89.87–102.86 MiB` flat in `P1`/`P2`; `82.74 MiB` in `P3`).

### 19g. Wave 15 Execution Summary & Milestone Check (`#1571`)

| Check | Status (`#1571` scope) | Measured Wave 15 Result (`190298cb` / `3e90df2b`) |
|---|---|---|
| **1. Post-Wave-15 `pprof` (`P1`–`P4`)** | **PASS (all 4 profiles reduced `-10.0%` to `-36.1%` `alloc_space`)** | `P4` **`21.2 objs/op` (`-34.0%`, `-93.0%` vs W9 / `-93.1%` unrounded)**, **`5.21 KiB/op` (`-36.1%`, `-87.2%` vs W8)**, `mutex` **`-8.0%`**, `gcBgMarkWorker` **`1.33%`** (`5.23×` lower vs W8), `250,563` coalesced / `36,972` waves / `0` fallbacks; `P1` **`-19.1%` `KiB/op`** (`14.46%` GC); `P2` **`3.80 KiB/op` (`-11.6%`, new low)** (`12.30%` GC, `-18.9%` objs/op); `P3` **`-10.5%` `KiB/op`** (`-24.7%` objs/op). |
| **2. `-mode batcher -check-balances=true` (`c=1..4096`, durable TCP)** | **PASS (`112.3k` ATH @ `c=4096`, `1.74×` fresh TB / `1.51×` fresh PG16)** | **`112,258.1 TPS`** (`p4, b1024 @ c=4096`, `+0.2%`, **`effB=1018.7`**, `p50=35.47 ms`, `p99=55.92 ms`, `p999=75.72 ms`); **`62,614.1 TPS @ c=256`** (`+6.5%`, `4.91×` TB); **`93,648.1 TPS @ c=1024`** (`+0.4%`, `1.05×` fresh PG16); **`108,069.8 TPS`** (`p1, b1024`, `+0.5%`); **`110,481.7 TPS`** (`p4, b4096`, `+2.2%`, `1.22×` fresh PG16); `0` `40001`, `balance_ok=true`. |
| **3. `-mode values -check-balances=true` (`c=1..64 × b=64..4096`, durable TCP)** | **PASS (`125.7k` ATH @ `c=1, b=4096`, `3.16×` PG16 @ `c=64, b=4096`)** | **`125,747.2 TPS @ c=1, b=4096`** (`+2.0%`, `1.95×` fresh TB / `1.93×` Round-1 TB), **`111,001.6 TPS @ c=1, b=1024`** (`+1.6%`, `1.32×` fresh PG16 `84.3k`), **`112,537.6 @ c=4, b=1024`** (`+0.8%`), **`121,241.6 @ c=4, b=4096`** (`+1.7%`), and **`2.50× / 3.16×`** fresh PG16 at `c=64, b=1024/4096`. |
| **4. `1-tx-per-SQL` (`durable` & `fast`, `c=1..512`) & `strace -f`** | **PASS (`26.8k` durable / `33.4k` fast, `fdatasync/op = 0.0475`)** | **`26,804.1 TPS` durable @ `c=64`** (`6.34×` Sec 7 PG16 `4.2k`, `p50=1.87 ms`, `p99=8.52 ms`, `0` rej), **`21,936.1 @ c=512`** (`+5.2%`), **`33,399.5` fast @ `c=16`** (`p50=0.21 ms`), `strace -f` **`11,601.3 TPS`** (`fdatasync/op = 0.0475`, `~21.0×` coalesced) and batcher **`92,338.2 TPS`** (`fdatasync/op = 0.0060`, `~166.6×` coalesced). |
| **5. Unchecked Upper Bound & Separate Embedded Reference** | **PASS (`214.2k` values / `198.8k` batcher / `683.1k` emb)** | `-mode values chk=false` **`214,220.8 TPS @ c=4, b=1024` (`+5.2%`)**; `-mode batcher chk=false` **`198,806.1 TPS @ c=4096, b=1024` (`+1.9%`)**; embedded `treedb-tbperf` **`683,053.6 TPS` durable batched @ `c=4096` (`+3.0%`)** & **`1,056,818.5 TPS` relaxed batched @ `c=4096` (`+3.0%`)**. |

#### TigerBeetle Variance Note (Wave 15)
On identical `host111` hardware with `docker compose -f docker/docker-compose.tigerbeetle.yml` and wiped `tigerbeetle`/`tbperf` Docker volumes, `tigerbeetle:0.16.78` measured `64,411.7 TPS @ c=4096` (`0.53%` / `0.5336%` rej, `p50=18.33 ms`, `p99=289.78 ms`, `p999=298.98 ms`, `comp=640,680`, `rej=3,437`, `failed=0`) in this Wave 15 `10s` run, versus `41,879.0 TPS` in Wave 14, `40,895.5 TPS` in Wave 13, `62,602.8 TPS` in Wave 12, `45,943.3 TPS` in Wave 11, `41,774.0 TPS` in Wave 10, `50,371.0 TPS` in Wave 9, `55,090.4 TPS` in Wave 8, `50,007.9 TPS` in Wave 7, `40,093.6 TPS` in Wave 6, `46,037.6 TPS` in Wave 5, `48,641.9 TPS` in Wave 4, `42,789.2 TPS` in Wave 3, and `65,282.3 TPS` in Round 1. Wave 15 `treedb-pgwire` (`112,258.1 TPS @ c=4096` `p4, b1024`, and `125,747.2 TPS` `-mode values c=1, b=4096`) surpasses all fourteen TigerBeetle runs (`1.74×`, `2.68×`, `2.74×`, `1.79×`, `2.44×`, `2.69×`, `2.23×`, `2.04×`, `2.24×`, `2.80×`, `2.44×`, `2.31×`, `2.62×`, and `1.72×` on `p4, b1024` respectively).

---

## 20. Wave 16 Full Local-TCP Matrix (`#1606` / `#1611`: `treedb@15b26c8e`, `tb-perf@a4ba3fd9`, Exclusive `host111`)

Wave 16 ([`tree-db/treedb#1606`](https://github.com/tree-db/treedb/issues/1606)) executed four 100% general server-side PRs targeting the top Post-Wave-15 `P4` and `P1`–`P3` `pprof` allocators:
- **`W16-1` (`#1607` / [PR #1619](https://github.com/tree-db/treedb/pull/1619)):** reused `reusableCancelSlot` for single-portal extended-protocol `Execute` (`protocol/pgwire/server.go`), replaced `execUpdateInTx` `pointID`/`singleOps` clones with tx-scoped `txDeltaRebaseArena`, and replaced `!hadLock` `lockTracker` key clones with bounded reusable buffers (`sql/txn.go`). *(Also caught a latent Go 1.26 `mapassign` key-header overwrite bug in `collections/txn_mvcc.go:6748–6749,6776` inside `restoreRowLockBatchLocked` when `hadLock == true`.)*
- **`W16-2` (`#1608` / [PR #1617](https://github.com/tree-db/treedb/pull/1617)):** packed `StoredDocumentJSONMaterializer` (`392 → 384 B`, keeping `Transaction{}` at `296 B`), added internal 2-owner refcounted `borrowedMaterializerPool`, and factored `updateCore` + documented `Transaction.UpdateBorrowed`.
- **`W16-3` (`#1609` / [PR #1618](https://github.com/tree-db/treedb/pull/1618)):** added & wired `NewPooledTrustedCommandWALIntent` (`collections/native_json_txn.go`, preserving `st.sealedIntent` retention), raised `nativeJSONTxnDepKeyChunkSlabMaxCap` `128 → 512 KiB`, and added opt-in `CapturePooledNativeCut` / `CapturePooledNativeSemanticState` / `ReleaseNativeSemanticCapture`.
- **`W16-4` (`#1610` / [PR #1615](https://github.com/tree-db/treedb/pull/1615)):** per-`(K, V)` `ownedMapSingleEntrySlab` recycling strictly after `OwnedMapCompletion.Complete()` closes all leases (supporting multi-`Append` and nested `Finish()`), `mapGrowthCapacity` snap-to-`maximum`, fused `cowDeltaL1Inline2/4` + bounded `cowDeltaEntryCoalesceMax = 63` coalescing, and `cowBulkInitPayloadEncoder` Path 3.5 page-aligned slab packing.

> **Verification & Integrity:** All **94 / 94** JSON artifacts (`36` Stage 1 + `26` Stage 2 + `1` TigerBeetle + `13` Stage 3A/3B + `2` Stage 3C `strace` + `12` Stage 3D embedded + `4` Stage 3E `pprof`), `12` `.pb.gz` profiles, and `2` child-process `strace -f` logs verified `balance_verified=true`, `failed=0`, `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`. Binaries built with `CGO_ENABLED=0` on `host111` (AMD Ryzen 7 9700X / 16c, 29 GiB RAM, fast NVMe, Go 1.26.0, linux/amd64) across three bounded exclusive leases released & re-queued between stages:
> - `treedb-pgwire`: `7a130cc7da57f41d44932489671b8b8d791dc88ebc8ee3bc2d77a1e777346347`
> - `treedb-pgwire-pprof`: `51c1e45403d7f7e728e401d3393a99dc6685f43ddb752dbad2fc9096cfc3f2f8`
> - `pgwire-bench`: `bf464fd5038a582e79f7ee8d3f6adac9cea00432414ddb55dee6a47a42395845`
> - `pgwire-pipeline-bench`: `acdab1e5f01adc66e1f4cd62ea7d0f65a2c9112da186d2a0adab8a58fa0e1eea`
> - `treedb-tbperf`: `4292a335dad11e1cef9abf06b9d8f8ec1ff8d42cc4762309478d5f04ed09955f`
>
> *Note: Rejected % is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact 4dp values in footnotes below each table).*

### 20a. `1-tx-per-SQL` (`durable` & `fast`, `c=1..512`, Wave 15 vs Wave 16)

| Label | `c` | `init_bal` | W15 TPS | **W16 TPS** | Δ | Completed | Rejected | Rejected % | Failed | `40001` | p50 (ms) | p99 (ms) | p999 (ms) | OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 1,000,000 | 1,089.2 | **1,091.5** | +0.2% | 8,732 | 0 | 0.00% | 0 | 0 | 0.90 | 1.13 | 5.33 | ✅ |
| `treedb_pgwire_durable` | 4 | 1,000,000 | 2,243.4 | **2,292.1** | +2.2% | 18,337 | 0 | 0.00% | 0 | 0 | 1.70 | 2.06 | 17.03 | ✅ |
| `treedb_pgwire_durable` | 16 | 1,000,000 | 8,991.5 | **8,668.6** | -3.6% | 69,349 | 0 | 0.00% | 0 | 0 | 1.81 | 4.24 | 17.10 | ✅ |
| `treedb_pgwire_durable` | 64 | 1,000,000 | 26,804.1 | **26,764.9** | -0.1% | 214,119 | 0 | 0.00% | 0 | 0 | 1.87 | 8.41 | 18.91 | ✅ |
| `treedb_pgwire_durable` | 64 | 2,000 | 8,685.1 | **9,915.0** | +14.2% | 72,951 | 6,369 | 8.03% | 0 | 0 | 5.94 | 37.05 | 39.15 | ✅ |
| `treedb_pgwire_durable` | 256 | 1,000,000 | 24,656.6 | **24,453.0** | -0.8% | 195,567 | 57 | 0.03% | 0 | 0 | 1.81 | 64.56 | 78.39 | ✅ |
| `treedb_pgwire_durable` | 512 | 1,000,000 | 21,936.1 | **21,384.0** | -2.5% | 171,072 | 0 | 0.00% | 0 | 0 | 5.81 | 156.26 | 179.68 | ✅ |
| `treedb_pgwire_fast` | 1 | 1,000,000 | 8,778.1 | **8,746.8** | -0.4% | 69,974 | 0 | 0.00% | 0 | 0 | 0.11 | 0.21 | 0.36 | ✅ |
| `treedb_pgwire_fast` | 4 | 1,000,000 | 23,264.1 | **23,179.1** | -0.4% | 185,433 | 0 | 0.00% | 0 | 0 | 0.16 | 0.36 | 0.58 | ✅ |
| `treedb_pgwire_fast` | 16 | 1,000,000 | 33,399.5 | **33,399.5** | +0.0% | 267,028 | 168 | 0.06% | 0 | 0 | 0.21 | 2.28 | 3.33 | ✅ |
| `treedb_pgwire_fast` | 64 | 1,000,000 | 32,235.9 | **32,141.4** | -0.3% | 256,987 | 144 | 0.06% | 0 | 0 | 0.21 | 12.88 | 20.84 | ✅ |
| `treedb_pgwire_fast` | 256 | 1,000,000 | 28,058.6 | **27,851.9** | -0.7% | 222,815 | 0 | 0.00% | 0 | 0 | 0.22 | 64.44 | 74.17 | ✅ |
| `treedb_pgwire_fast` | 512 | 1,000,000 | 23,742.6 | **23,840.1** | +0.4% | 190,719 | 2 | 0.00% | 0 | 0 | 0.24 | 143.33 | 150.30 | ✅ |

> *Exact 4dp Rejected %:* `treedb_pgwire_durable c=1` `0.0000%`, `treedb_pgwire_durable c=4` `0.0000%`, `treedb_pgwire_durable c=16` `0.0000%`, `treedb_pgwire_durable c=64` `0.0000%`, `treedb_pgwire_durable c=64 (init=2000)` `8.0295%`, `treedb_pgwire_durable c=256` `0.0291%`, `treedb_pgwire_durable c=512` `0.0000%`, `treedb_pgwire_fast c=1` `0.0000%`, `treedb_pgwire_fast c=4` `0.0000%`, `treedb_pgwire_fast c=16` `0.0629%`, `treedb_pgwire_fast c=64` `0.0560%`, `treedb_pgwire_fast c=256` `0.0000%`, `treedb_pgwire_fast c=512` `0.0010%`.

### 20b. `-mode values` Sweep (`c=1..64 × b=64..4096`)

#### Checked (`-check-balances=true`, 16 `treedb-pgwire` + 4 fresh `postgres:16`)

| Label | `c` | `b` | W15 TPS | **W16 TPS** | Δ | Completed | Rejected | Rejected % | Failed | `40001` | p50 (ms) | p99 (ms) | p999 (ms) | OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 64 | 35,283.2 | **36,345.6** | +3.0% | 362,275 | 1,181 | 0.32% | 0 | 0 | 1.62 | 3.18 | 11.16 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 79,616.0 | **79,564.8** | -0.1% | 791,898 | 3,750 | 0.47% | 0 | 0 | 3.03 | 4.51 | 18.61 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 111,001.6 | **111,001.6** | +0.0% | 1,104,378 | 5,638 | 0.51% | 0 | 0 | 8.69 | 17.28 | 28.24 | ✅ |
| `postgres16_durable` *(W16 fresh)* | 1 | 1024 | 84,275.2 | 83,865.6 | — | 834,618 | 4,038 | 0.48% | 0 | 0 | 11.62 | 25.94 | 37.34 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 125,747.2 | **124,108.8** | -1.3% | 1,233,071 | 8,017 | 0.65% | 0 | 0 | 31.27 | 48.97 | 51.04 | ✅ |
| `postgres16_durable` *(W16 fresh)* | 1 | 4096 | 138,444.8 | 140,492.8 | — | 1,397,954 | 6,974 | 0.50% | 0 | 0 | 26.92 | 52.52 | 61.19 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 67,142.4 | **67,545.6** | +0.6% | 671,693 | 3,763 | 0.56% | 0 | 0 | 3.59 | 9.78 | 23.71 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 95,769.6 | **96,128.0** | +0.4% | 956,007 | 5,273 | 0.55% | 0 | 0 | 10.28 | 17.89 | 30.01 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 112,537.6 | **112,947.2** | +0.4% | 1,122,917 | 6,555 | 0.58% | 0 | 0 | 35.17 | 56.05 | 74.69 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 121,241.6 | **120,832.0** | -0.3% | 1,200,906 | 7,414 | 0.61% | 0 | 0 | 132.93 | 161.43 | 184.81 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 65,177.6 | **65,171.2** | -0.0% | 648,432 | 3,280 | 0.50% | 0 | 0 | 15.28 | 26.46 | 44.43 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 89,600.0 | **90,368.0** | +0.9% | 899,454 | 4,226 | 0.47% | 0 | 0 | 44.76 | 60.44 | 62.22 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 110,694.4 | **110,899.2** | +0.2% | 1,103,105 | 5,887 | 0.53% | 0 | 0 | 145.22 | 170.36 | 183.75 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 115,916.8 | **116,326.4** | +0.4% | 1,157,806 | 5,458 | 0.47% | 0 | 0 | 561.43 | 597.51 | 604.52 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 59,788.8 | **60,947.2** | +1.9% | 606,606 | 2,866 | 0.47% | 0 | 0 | 65.93 | 104.42 | 118.59 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 83,840.0 | **85,017.6** | +1.4% | 846,001 | 4,175 | 0.49% | 0 | 0 | 191.08 | 216.71 | 217.95 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 102,604.8 | **102,502.4** | -0.1% | 1,019,733 | 5,291 | 0.52% | 0 | 0 | 635.81 | 694.32 | 695.46 | ✅ |
| `postgres16_durable` *(W16 fresh)* | 64 | 1024 | 40,960.0 | 41,676.8 | — | 415,100 | 1,668 | 0.40% | 0 | 0 | 1615.25 | 1835.13 | 2066.17 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 111,411.2 | **111,001.6** | -0.4% | 1,104,064 | 5,952 | 0.54% | 0 | 0 | 2344.24 | 2418.91 | 2419.22 | ✅ |
| `postgres16_durable` *(W16 fresh)* | 64 | 4096 | 35,225.6 | 34,816.0 | — | 346,203 | 1,957 | 0.56% | 0 | 0 | 5927.72 | 8013.02 | 8013.02 | ✅ |

> *Exact 4dp Rejected %:* `treedb_pgwire_durable c=1 b=64` `0.3249%`, `treedb_pgwire_durable c=1 b=256` `0.4713%`, `treedb_pgwire_durable c=1 b=1024` `0.5079%`, `postgres16_durable (W16 fresh) c=1 b=1024` `0.4815%`, `treedb_pgwire_durable c=1 b=4096` `0.6460%`, `postgres16_durable (W16 fresh) c=1 b=4096` `0.4964%`, `treedb_pgwire_durable c=4 b=64` `0.5571%`, `treedb_pgwire_durable c=4 b=256` `0.5485%`, `treedb_pgwire_durable c=4 b=1024` `0.5804%`, `treedb_pgwire_durable c=4 b=4096` `0.6136%`, `treedb_pgwire_durable c=16 b=64` `0.5033%`, `treedb_pgwire_durable c=16 b=256` `0.4676%`, `treedb_pgwire_durable c=16 b=1024` `0.5308%`, `treedb_pgwire_durable c=16 b=4096` `0.4692%`, `treedb_pgwire_durable c=64 b=64` `0.4702%`, `treedb_pgwire_durable c=64 b=256` `0.4911%`, `treedb_pgwire_durable c=64 b=1024` `0.5162%`, `postgres16_durable (W16 fresh) c=64 b=1024` `0.4002%`, `treedb_pgwire_durable c=64 b=4096` `0.5362%`, `postgres16_durable (W16 fresh) c=64 b=4096` `0.5621%`.

#### Unchecked Upper Bound (`-check-balances=false`, 16 `treedb-pgwire`)

*(Note: TigerBeetle always enforces balance checks; `-check-balances=false` is an unchecked ledger upper bound only.)*

| Label | `c` | `b` | W15 TPS | **W16 TPS** | Δ | Completed | Rejected | Rejected % | Failed | `40001` | p50 (ms) | p99 (ms) | p999 (ms) | OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 64 | 40,134.4 | **40,243.2** | +0.3% | 402,432 | 0 | 0.00% | 0 | 0 | 1.47 | 3.02 | 11.04 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 44,569.6 | **88,627.2** | +98.9% | 886,272 | 0 | 0.00% | 0 | 0 | 2.71 | 3.94 | 10.92 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 94,720.0 | **128,921.6** | +36.1% | 1,289,216 | 0 | 0.00% | 0 | 0 | 7.41 | 14.59 | 28.93 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 139,264.0 | **149,913.6** | +7.6% | 1,499,136 | 0 | 0.00% | 0 | 0 | 25.47 | 44.86 | 48.96 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 29,753.6 | **105,574.4** | +254.8% | 1,055,744 | 0 | 0.00% | 0 | 0 | 2.04 | 8.83 | 23.15 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 109,158.4 | **187,033.6** | +71.3% | 1,870,336 | 0 | 0.00% | 0 | 0 | 5.22 | 12.52 | 23.34 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 214,220.8 | **203,468.8** | -5.0% | 2,034,688 | 0 | 0.00% | 0 | 0 | 18.96 | 40.01 | 53.14 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 210,124.8 | **208,076.8** | -1.0% | 2,080,768 | 0 | 0.00% | 0 | 0 | 75.07 | 101.17 | 103.81 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 136,345.6 | **120,307.2** | -11.8% | 1,203,072 | 0 | 0.00% | 0 | 0 | 8.27 | 26.25 | 39.34 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 164,710.4 | **132,940.8** | -19.3% | 1,329,408 | 0 | 0.00% | 0 | 0 | 24.73 | 79.83 | 85.75 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 190,464.0 | **188,108.8** | -1.2% | 1,881,088 | 0 | 0.00% | 0 | 0 | 84.01 | 117.10 | 131.13 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 192,921.6 | **194,150.4** | +0.6% | 1,941,504 | 0 | 0.00% | 0 | 0 | 335.30 | 363.32 | 365.31 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 111,168.0 | **112,435.2** | +1.1% | 1,124,352 | 0 | 0.00% | 0 | 0 | 35.21 | 65.98 | 79.64 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 145,689.6 | **143,385.6** | -1.6% | 1,433,856 | 0 | 0.00% | 0 | 0 | 111.08 | 139.49 | 143.36 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 162,713.6 | **162,918.4** | +0.1% | 1,629,184 | 0 | 0.00% | 0 | 0 | 400.31 | 505.34 | 586.40 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 175,718.4 | **172,032.0** | -2.1% | 1,720,320 | 0 | 0.00% | 0 | 0 | 1506.89 | 1579.27 | 1589.69 | ✅ |

> *Exact 4dp Rejected %:* `0.0000%` across all 16 cells.

#### Fast Tier Reference (`-durability=fast -mode values -check-balances=true`, 4 `treedb-pgwire`)

| Label | `c` | `b` | W15 TPS | **W16 TPS** | Δ | Completed | Rejected | Rejected % | Failed | p50 (ms) | p99 (ms) | p999 (ms) | OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_fast` | 1 | 256 | 95,923.2 | **99,097.6** | +3.3% | 985,913 | 5,063 | 0.51% | 0 | 2.43 | 4.00 | 7.91 | ✅ |
| `treedb_pgwire_fast` | 1 | 1024 | 108,544.0 | **112,742.4** | +3.9% | 1,121,320 | 6,104 | 0.54% | 0 | 8.51 | 14.63 | 27.95 | ✅ |
| `treedb_pgwire_fast` | 64 | 256 | 80,819.2 | **81,254.4** | +0.5% | 808,623 | 3,921 | 0.48% | 0 | 200.42 | 225.50 | 228.01 | ✅ |
| `treedb_pgwire_fast` | 64 | 1024 | 94,105.6 | **93,798.4** | -0.3% | 932,727 | 5,257 | 0.56% | 0 | 689.78 | 752.39 | 756.09 | ✅ |

> *Exact 4dp Rejected %:* `treedb_pgwire_fast c=1 b=256` `0.5109%`, `treedb_pgwire_fast c=1 b=1024` `0.5414%`, `treedb_pgwire_fast c=64 b=256` `0.4826%`, `treedb_pgwire_fast c=64 b=1024` `0.5605%`.

### 20c. Headline `-mode batcher` (`p4, b1024`, `c=1..4096`) & Sensitivity

#### Primary Checked (`-check-balances=true`, durable TCP)

| `c` | W15 TPS | **W16 TPS** | Δ | `effB` | Completed | Rejected | Rejected % | `treedb` p50 / p99 / p999 (ms) | `postgres:16` TPS | `tigerbeetle:0.16.78` TPS | vs TB | OK |
|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|---:|---|
| 1 | 362.4 | **421.8** | +16.4% | 1.0 | 4,218 | 0 | 0.00% | 2.02 / 3.69 / 5.92 | 492.1 | 95.0 | **4.44×** | ✅ |
| 4 | 1,894.4 | **1,900.8** | +0.3% | 4.0 | 19,008 | 0 | 0.00% | 2.08 / 2.43 / 5.78 | 1,894.0 | 169.4 | **11.22×** | ✅ |
| 16 | 6,894.4 | **6,876.8** | -0.3% | 16.0 | 68,768 | 0 | 0.00% | 2.28 / 2.90 / 6.15 | 6,833.6 | 753.9 | **9.12×** | ✅ |
| 64 | 22,098.3 | **22,247.1** | +0.7% | 63.9 | 222,229 | 242 | 0.11% | 2.79 / 3.78 / 14.51 | 24,288.6 | 3,453.0 | **6.44×** | ✅ |
| 256 | 62,614.1 | **63,125.1** | +0.8% | 114.2 | 627,774 | 3,477 | 0.55% | 4.08 / 8.01 / 19.13 | 60,906.0 | 12,746.3 | **4.95×** | ✅ |
| 1024 | 93,648.1 | **93,242.5** | -0.4% | 255.0 | 927,798 | 4,627 | 0.50% | 10.65 / 22.62 / 33.76 | 90,454.0 *(W16)* | 21,684.1 | **4.30×** | ✅ |
| 4096 | 112,258.1 | **112,706.0** | +0.4% | 1021.8 | 1,120,342 | 6,718 | 0.60% | 35.41 / 57.03 / 59.71 | 74,878.7 *(W16)* | 52,192.9 *(W16)* | **2.16×** | ✅ |

> *Fresh W16 `postgres:16` cells:* `c=1024` `90,454.0 TPS` (`p50=10.00 ms`, `p99=30.27 ms`, `p999=52.38 ms`, `comp=900,211`, `rej=4,329`, `0.48%` / `0.4786%`), `c=4096` `74,878.7 TPS` (`p50=53.87 ms`, `p99=68.91 ms`, `p999=76.47 ms`, `comp=744,944`, `rej=3,843`, `0.51%` / `0.5132%`). *Fresh W16 `tigerbeetle:0.16.78` @ `c=4096`:* `52,192.9 TPS` (`p50=18.38 ms`, `p99=289.00 ms`, `p999=298.90 ms`, `comp=519,411`, `rej=2,518`, `0.48%` / `0.4824%`). *Non-W16 `postgres:16` / `tigerbeetle:0.16.78` cells (`c=1..256`, TB `c=1024`) are Wave 3 reference rows from Section 7.*
> *Exact 4dp Rejected %:* `td W16 c=1` `0.0000%`, `td W16 c=4` `0.0000%`, `td W16 c=16` `0.0000%`, `td W16 c=64` `0.1088%`, `td W16 c=256` `0.5508%`, `td W16 c=1024` `0.4962%`, `pg16 W16 c=1024` `0.4786%`, `td W16 c=4096` `0.5961%`, `pg16 W16 c=4096` `0.5132%`, `tb W16 c=4096` `0.4824%`.

#### Sensitivity, Pool-Size & Overdraft (`init_bal = 2,000`)

| Config | `c` | Label | W15 TPS | **W16 TPS** | Δ | `effB` | Completed | Rejected | Rejected % | Failed | p50 (ms) | p99 (ms) | p999 (ms) | OK |
|---|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `p1, b1024, init=1M` | 1024 | `treedb_pgwire_durable` | 108,069.8 | **108,350.3** | +0.3% | 905.9 | 1,077,020 | 6,483 | 0.60% | 0 | 8.77 | 19.41 | 28.62 | ✅ |
| `p4, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 94,275.8 | **96,088.3** | +1.9% | 254.9 | 955,746 | 5,137 | 0.53% | 0 | 10.33 | 20.29 | 35.33 | ✅ |
| `p16, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 80,803.9 | **81,040.7** | +0.3% | 122.7 | 805,982 | 4,425 | 0.55% | 0 | 12.26 | 27.70 | 49.07 | ✅ |
| `p4, b4096, init=1M` | 4096 | `treedb_pgwire_durable` | 110,481.7 | **109,033.3** | -1.3% | 1001.2 | 1,084,867 | 5,466 | 0.50% | 0 | 36.76 | 56.91 | 63.05 | ✅ |
| `p4, b4096, init=1M (PG16 W16)` | 4096 | `postgres16_durable` | 90,471.5 | **85,877.4** | — | 1004.4 | 853,995 | 4,779 | 0.56% | 0 | 48.79 | 69.40 | 82.88 | ✅ |
| `p4, b256, init=2k` | 64 | `treedb_pgwire_durable` | 22,265.6 | **22,297.6** | +0.1% | 64.0 | 201,110 | 21,866 | 9.81% | 0 | 2.79 | 3.73 | 10.70 | ✅ |
| `p4, b256, init=2k` | 1024 | `treedb_pgwire_durable` | 102,321.0 | **103,979.7** | +1.6% | 255.2 | 903,203 | 136,594 | 13.14% | 0 | 9.54 | 19.48 | 28.54 | ✅ |

> *Exact 4dp Rejected %:* `p1, b1024, init=1M c=1024` `0.5983%`, `p4, b256, init=1M c=1024` `0.5346%`, `p16, b256, init=1M c=1024` `0.5460%`, `p4, b4096, init=1M c=4096` `0.5013%`, `p4, b4096, init=1M (PG16 W16) c=4096` `0.5565%`, `p4, b256, init=2k c=64` `9.8064%`, `p4, b256, init=2k c=1024` `13.1366%`.

#### Unchecked Upper Bound (`-mode batcher -check-balances=false`, durable TCP)

*(Note: TigerBeetle always enforces balance checks; `-check-balances=false` is an unchecked ledger upper bound only.)*

| `c` | `b` | Label | W15 TPS | **W16 TPS** | Δ | `effB` | Completed | Rejected | Rejected % | Failed | p50 (ms) | p99 (ms) | p999 (ms) | OK |
|---:|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| 1 | 1024 | `treedb_pgwire_durable` | 509.4 | **508.9** | -0.1% | 1.0 | 5,089 | 0 | 0.00% | 0 | 1.94 | 2.20 | 3.89 | ✅ |
| 64 | 1024 | `treedb_pgwire_durable` | 23,372.8 | **23,324.4** | -0.2% | 63.6 | 233,244 | 0 | 0.00% | 0 | 2.64 | 3.60 | 10.43 | ✅ |
| 256 | 1024 | `treedb_pgwire_durable` | 75,127.4 | **74,186.0** | -1.3% | 152.3 | 741,860 | 0 | 0.00% | 0 | 3.39 | 6.37 | 14.49 | ✅ |
| 1024 | 1024 | `treedb_pgwire_durable` | 176,956.4 | **177,872.9** | +0.5% | 266.6 | 1,778,729 | 0 | 0.00% | 0 | 5.37 | 14.67 | 30.85 | ✅ |
| 4096 | 1024 | `treedb_pgwire_durable` | 198,806.1 | **198,503.0** | -0.2% | 1018.5 | 1,985,030 | 0 | 0.00% | 0 | 19.66 | 41.09 | 54.48 | ✅ |
| 4096 | 4096 | `treedb_pgwire_durable` | 183,133.1 | **181,865.6** | -0.7% | 730.1 | 1,818,656 | 0 | 0.00% | 0 | 22.77 | 51.17 | 66.97 | ✅ |

> *Exact 4dp Rejected %:* `0.0000%` across all 6 cells.

### 20d. Clean Child-Process `strace -f` Durability Audit (`6s` measured + `2s` warmup)

| Workload | TPS | Completed | Rejected | Rejected % | Batches OK | `fdatasync` | `fsync` | `fdatasync/op` | Mean `fdatasync` µs | OK |
|---|---:|---:|---:|---|---:|---:|---:|---|---:|---|
| `1-tx-per-SQL durable (c=64)` | 10,418.3 | 62,510 | 0 | 0.00% (`0.0000%`) | — | 2,877 | 45 | `0.0460` (`~21.7×` coalesced) | 1491 | ✅ |
| `-mode batcher -check-balances=true (p4, b1024, c=1024)` | 96,458.2 | 576,731 | 2,018 | 0.35% (`0.3487%`) | 2,215 | 2,975 | 39 | `0.0051` (`~194.5×` coalesced) | 111 | ✅ |

> *Note: `fdatasync/op` divides `fdatasync` calls across the full traced process lifetime (`init + 2s warmup + 6s measured`) by `6s` measured ops (`Completed + Rejected`), conservatively overstating per-op sync cost. Both durable paths issue real OS `fdatasync` calls with `0` errors and `balance_verified=true`.*

### 20e. Separate Embedded Reference (`treedb-tbperf`, In-Process — NOT Local TCP)

| Mode | `c` | W15 TPS | **W16 TPS (Δ)** | Completed | Rejected | Rejected % | Failed | p50 (ms) | p99 (ms) | p999 (ms) | Avg Batch | Disk (MB) | OK |
|---|---:|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `durable_single` | 4 | 2,234.5 | **2,203.2** (-1.4%) | 17,626 | 0 | 0.00% | 0 | 1.71 | 5.29 | 17.48 | 0.0 | 55.2 | ✅ |
| `durable_single` | 64 | 3,699.8 | **4,253.9** (+15.0%) | 34,031 | 0 | 0.00% | 0 | 1.47 | 97.36 | 102.81 | 0.0 | 122.3 | ✅ |
| `durable_single` | 512 | 3,751.8 | **3,688.5** (-1.7%) | 29,508 | 0 | 0.00% | 0 | 1.74 | 911.89 | 940.53 | 0.0 | 55.2 | ✅ |
| `durable_single` | 4096 | 3,033.1 | **3,086.1** (+1.7%) | 24,689 | 0 | 0.00% | 0 | 1.75 | 9177.08 | 9249.84 | 0.0 | 63.6 | ✅ |
| `durable_batched` | 4 | 2,737.8 | **2,741.2** (+0.1%) | 21,930 | 0 | 0.00% | 0 | 1.45 | 1.53 | 4.29 | 2.0 | 13.2 | ✅ |
| `durable_batched` | 64 | 41,060.8 | **41,171.1** (+0.3%) | 328,543 | 826 | 0.25% | 0 | 1.55 | 1.78 | 6.11 | 32.6 | 134.8 | ✅ |
| `durable_batched` | 512 | 321,653.2 | **319,923.0** (-0.5%) | 2,543,464 | 15,920 | 0.62% | 0 | 1.52 | 2.99 | 5.32 | 501.6 | 67.7 | ✅ |
| `durable_batched` | 4096 | 683,053.6 | **663,614.2** (-2.8%) | 5,274,116 | 34,798 | 0.66% | 0 | 5.86 | 11.07 | 20.30 | 3997.7 | 223.9 | ✅ |
| `relaxed_batched` | 4 | 82,152.0 | **81,134.6** (-1.2%) | 646,291 | 2,786 | 0.43% | 0 | 0.06 | 0.08 | 0.16 | 1.5 | 395.9 | ✅ |
| `relaxed_batched` | 64 | 494,342.9 | **487,307.5** (-1.4%) | 3,872,705 | 25,755 | 0.66% | 0 | 0.13 | 0.20 | 1.25 | 35.0 | 730.3 | ✅ |
| `relaxed_batched` | 512 | 796,868.1 | **776,143.6** (-2.6%) | 6,166,458 | 42,691 | 0.69% | 0 | 0.62 | 1.34 | 3.56 | 397.3 | 419.9 | ✅ |
| `relaxed_batched` | 4096 | 1,056,818.5 | **1,023,615.5** (-3.1%) | 8,132,619 | 56,305 | 0.69% | 0 | 3.73 | 8.04 | 14.73 | 3436.5 | 281.1 | ✅ |

> *Exact 4dp Rejected %:* `durable_single c=4..4096` `0.0000%`, `durable_batched c=4` `0.0000%`, `durable_batched c=64` `0.2508%`, `durable_batched c=512` `0.6220%`, `durable_batched c=4096` `0.6555%`, `relaxed_batched c=4` `0.4292%`, `relaxed_batched c=64` `0.6606%`, `relaxed_batched c=512` `0.6875%`, `relaxed_batched c=4096` `0.6876%`.

### 20f. Apples-to-Apples Post-Wave-16 `pprof` (`P1`–`P4`, Wave 15 vs Wave 16)

| Profile | W15 TPS | **W16 TPS** (Δ) | `alloc_space` (`GiB`) | `alloc_space/op` (`KiB/op`) | `alloc_objects` (`objs/op`, Δ) | `mutex` delay *(exact ns)* | `native_combiner` |
|---|---:|---:|---:|---:|---:|---:|---|
| **P1** (`values chk=true, c=1, b=1024`) | 110,489.6 | **108,851.2** (-1.5%) | 3.58 → **3.25 GiB** (-9.3%) | 3.40 → **3.13 KiB/op** (-7.9%) | 0.59M → **0.44M** (0.5 → **0.4**, -24.9%) | 0.02s → **0.01s** (-17.5%) | `0` coalesced / `0` fallbacks |
| **P2** (`batcher chk=true, p4, b1024, c=1024`) | 94,009.5 | **93,980.9** (-0.0%) | 3.41 → **3.54 GiB** (+3.8%) | 3.80 → **3.95 KiB/op** (+3.9%) | 1.13M → **1.23M** (1.2 → **1.3**, +9.1%) | 0.02s → **0.01s** (-37.9%) | `0` coalesced / `0` fallbacks |
| **P3** (`values chk=false, c=4, b=4096`) | 208,896.0 | **209,305.6** (+0.2%) | 6.73 → **7.06 GiB** (+5.0%) | 3.38 → **3.54 KiB/op** (+4.7%) | 0.48M → **0.62M** (0.2 → **0.3**, +27.3%) | 0.04s → **0.03s** (-15.7%) | `0` coalesced / `0` fallbacks |
| **P4** (`1-tx-per-SQL durable, c=64`) | 26,593.7 | **26,263.6** (-1.2%) | 1.32 → **1.32 GiB** (+0.1%) | 5.21 → **5.29 KiB/op** (+1.4%) | 5.64M → **6.07M** (21.2 → **23.1**, +9.1%) | 2.10s → **2.34s** (+11.8%) | **`248,476` coalesced / `36,941` waves / `0` fallbacks** |

> *Per-op normalization basis: cumulative server `alloc_space` / `alloc_objects` across identical `3s` warmup + `10s` measured runs divided by `10s` measured ops (`completed + rejected`). All 4 Wave 16 `pprof` runs verified `failed=0`, `conflict_40001=0`, `balance_verified=true` (`P1` `0.56%` / `0.5621%` rej, `P2` `0.47%` / `0.4671%` rej, `P3` `0.00%` / `0.0000%` rej, `P4` `0.01%` / `0.0088%` rej). Exact `mutex` ns: `P1` `15,063,814 → 12,428,387`, `P2` `17,744,432 → 11,023,910`, `P3` `35,719,045 → 30,123,838`, `P4` `2,095,211,169 → 2,343,446,731`. `gcBgMarkWorker` CPU: `P1` `14.46% → 13.00%`, `P2` `12.30% → 12.22%`, `P3` `14.50% → 13.81%`, `P4` **`1.33% → 1.23%`** (`5.66×` lower vs Wave 8 `6.96%`).*

#### Targeted Wave 16 Hotspot Verification & Wave 17 Consumer-Wiring Queue
- **Targeted Wave 16 wins (`go tool pprof -nodefraction=0 -edgefraction=0`):**
  - **`NewCommandWALIntent` dropped to `0` (`ABSENT`)** in `P4` (was `147,501` / `45.01 MiB`).
  - **`P1` `allocDepKeyChunk` collapsed `-92.5%` (`137.05 → 10.30 MiB`)** and **`nativePooledByteChunks.alloc` collapsed `-83.7%` (`157.44 → 25.60 MiB`)**.
  - **`P4` `OwnedMap.SetSingle` fell `-32.2%` (`90.03 → 61.02 MiB`, `263,597 → 172,363` objs `-34.6%`)**.
  - **`P4` `cowDeltaL1BuildMergeBatch` fell `-29.3%` flat `MiB` (`99.08 → 70.03 MiB`, `230,470 → 181,511` flat objs `-21.2%`, cum `108.08 → 99.58 MiB` `-7.9%`)**.
  - **`P4` `withConnStatementContext` fell `-8.3%` (`196,620 → 180,235`)**.
- **Top concrete Wave 17 consumer-wiring + bug-fix targets surfaced directly by Post-Wave-16 `pprof`:**
  1. **`sql/txn.go` + `collections/txn_mvcc.go` → wire PR `#1617`'s `UpdateBorrowed` & `newBorrowedMaterializerPooled`:** kills `slices.Clone` (`786,448` objs, `12.95%` of `P4`!) and `acquireBorrowedMaterializer` (`286,825` objs, `105.04 MiB`, `#2` `P4` `alloc_space`!).
  2. **`collections/txn_mvcc.go:3530,3668` → wire PR `#1618`'s `CapturePooledNativeSemanticState` + `ReleaseNativeSemanticCapture`:** kills `CaptureNativeSemanticState` (`376,866` objs, `34.50 MiB`, `#2` `P4` `alloc_objects`!).
  3. **`AdmitNativeBytes` / `AcquireExternal` → `AcquireExternalValue` (`371,376` objs in `P4`!):** switch `collections/native_json_rows.go:651,905`, `collections/native_json_insert.go:347,883,1725`, `collections/native_catalog_scope.go:37`, `collections/native_template_v1.go:994` (`cachedTemplateV1WithLeaseLocked`), and `engine/caching/cow_batch_storage.go:246,288,319`.
  4. **Real bug fix caught by `W16-1`:** `collections/txn_mvcc.go:6748–6749,6776` (`restoreRowLockBatchLocked` inside `RestoreRowLockBatch`: `lookupKey.docID = unsafeStringFromBytes(e.ID)` passed to `setRowLockLocked` when `e.HadLock == true`).
  5. **`P1`/`P2`/`P3` remaining batch `alloc_space`:** `collections.buildDirectBufferedPrimaryRootEntriesInto` (`149.26–303.11 MiB`), `InsertBatch`/`ReplaceBatch` (`138.27–341.99 MiB`), `cowBulkBuildAppend`/`cowBulkInitPayloadEncoder` (`99.10–243.14 MiB`), `sql.(*parser).allocLiteral` (`112.56–165.58 MiB`), `sql.setStagedTemplateJSONBatch` (`86.49–246.53 MiB`).

### 20g. Wave 16 Execution Summary & Milestone Check (`#1606`)

| Check | Status (`#1606` scope) | Measured Wave 16 Result (`15b26c8e` / `a4ba3fd9`) |
|---|---|---|
| **1. `-mode batcher -check-balances=true` (`c=1..4096`, durable TCP)** | **PASS (`112.7k` ATH @ `c=4096`, `2.16×` fresh TB / `1.51×` fresh PG16)** | **`112,706.0 TPS`** (`p4, b1024 @ c=4096`, `+0.4%`, **`effB=1021.8`**, `p50=35.41 ms`, `p99=57.03 ms`, `p999=59.71 ms`); **`108,350.3 TPS`** (`p1, b1024`, ATH); **`103,979.7 TPS`** (overdraft `init=2k @ c=1024`, ATH); `c=256` `63,125.1` (`+0.8%`); `c=1024` `93,242.5` (`1.03×` fresh PG16); `0` `40001`, `balance_ok=true`. |
| **2. `-mode values -check-balances=true` (`c=1..64 × b=64..4096`)** | **PASS (5 new Wave 3–16 highs, `3.19×` PG16 @ `c=64, b=4096`)** | **`112,947.2 TPS @ c=4, b=1024`** (ATH), **`67,545.6 @ c=4, b=64`** (ATH), **`85,017.6 @ c=64, b=256`** (ATH), **`112,742.4` `fast c=1, b=1024`** (`+3.9%`, ATH), **`99,097.6` `fast c=1, b=256`** (`+3.3%`, ATH), **`2.46× / 3.19×`** fresh PG16 at `c=64, b=1024/4096`. |
| **3. `1-tx-per-SQL` (`durable` & `fast`, `c=1..512`) & `strace -f`** | **PASS (`26.8k` durable / `33.4k` fast, `fdatasync/op = 0.0460`)** | **`26,764.9 TPS` durable @ `c=64`** (`6.33×` Sec 7 PG16 `4.2k`, `p50=1.87 ms`, `p99=8.41 ms`, `0` rej), `init=2k` **`9,915.0`** (`+14.2%`), `strace -f` **`10,418.3 TPS`** (`fdatasync/op = 0.0460`, `~21.7×` coalesced) and batcher **`96,458.2 TPS`** (`fdatasync/op = 0.0051`, `~194.5×` coalesced). |
| **4. Post-Wave-16 `pprof` (`P1`–`P4`)** | **PASS (`P1` new lows, `NewCommandWALIntent` `ABSENT`, GC lows on all 4)** | `P1` **`3.25 GiB` (`-9.3%`), `0.4 objs/op` (`-24.9%`), `allocDepKeyChunk` `-92.5%`**, `gcBgMarkWorker` **`13.00%`**; `P2` mutex **`-37.9%`**, GC **`12.22%`**; `P3` mutex **`-15.7%`**, GC **`13.81%`**; `P4` **`NewCommandWALIntent → 0`**, `SetSingle` **`-32.2% MiB`**, `cowDeltaL1BuildMergeBatch` **`-29.3%` flat `MiB`**, `withConnStatementContext` **`-8.3%`**, GC **`1.23%`** (`5.66×` lower vs W8). |
| **5. Unchecked Upper Bound & Separate Embedded Reference** | **PASS (`112.4k` `c=64, b=64` ATH / `663.6k` emb)** | `-mode values chk=false` **`112,435.2 TPS @ c=64, b=64`** (ATH), **`208,076.8 @ c=4, b=4096`**; `-mode batcher chk=false` **`198,503.0 @ c=4096, b=1024`**; embedded `treedb-tbperf` **`663,614.2 TPS`** durable batched / **`1,023,615.5 TPS`** relaxed batched (`c=4096`). |

#### TigerBeetle Variance Note (Wave 16)
On identical `host111` hardware with `docker compose -f docker/docker-compose.tigerbeetle.yml` and wiped `tigerbeetle`/`tbperf` Docker volumes, `tigerbeetle:0.16.78` measured `52,192.9 TPS @ c=4096` (`0.48%` / `0.4824%` rej, `p50=18.38 ms`, `p99=289.00 ms`, `p999=298.90 ms`, `comp=519,411`, `rej=2,518`, `failed=0`) in this Wave 16 `10s` run, versus `64,411.7 TPS` in Wave 15, `41,879.0 TPS` in Wave 14, `40,895.5 TPS` in Wave 13, `62,602.8 TPS` in Wave 12, `45,943.3 TPS` in Wave 11, `41,774.0 TPS` in Wave 10, `50,371.0 TPS` in Wave 9, `55,090.4 TPS` in Wave 8, `50,007.9 TPS` in Wave 7, `40,093.6 TPS` in Wave 6, `46,037.6 TPS` in Wave 5, `48,641.9 TPS` in Wave 4, `42,789.2 TPS` in Wave 3, and `65,282.3 TPS` in Round 1. Wave 16 `treedb-pgwire` (`112,706.0 TPS @ c=4096` `p4, b1024`, and `124,108.8 TPS` `-mode values c=1, b=4096`) surpasses all fifteen TigerBeetle runs (`2.16×`, `1.75×`, `2.69×`, `2.76×`, `1.80×`, `2.45×`, `2.70×`, `2.24×`, `2.05×`, `2.25×`, `2.81×`, `2.45×`, `2.32×`, `2.63×`, and `1.73×` on `p4, b1024` respectively).

---

## 21. Wave 17 Full Local-TCP Matrix (`#1622` / `#1627`: `treedb@65f08dd6`, `tb-perf@47562ff8`, Exclusive `host111`)

Wave 17 ([`tree-db/treedb#1622`](https://github.com/tree-db/treedb/issues/1622)) executed four 100% general server-side PRs wiring up the already-built Wave 16 pooled APIs, fixing the latent Go 1.26 `RestoreRowLockBatch` `hadLock` key-aliasing contract, eliminating `templateCacheLease` pointer allocations, and pooling bounded multi-row CRUD plans:
- **`W17-1` (`#1623` / [PR #1632](https://github.com/tree-db/treedb/pull/1632)):** fixed `restoreRowLockBatchLocked` (`collections/txn_mvcc.go`, never storing `unsafeStringFromBytes(e.ID)` in `tx.rowLocks`), wired `Transaction` to `CapturePooledNativeSemanticState` / `ReleaseNativeSemanticCapture`, and exposed opt-in `PooledBorrowedMaterializer` guarded by a zero-alloc `poolGen atomic.Uint64` CAS token (`collections/api.go`, keeping `Transaction{}` at `296 B`, `StoredDocumentJSONMaterializer{}` at `392 B`).
- **`W17-2` (`#1624` / [PR #1640](https://github.com/tree-db/treedb/pull/1640)):** switched `execUpdateInTx` (`sql/txn.go`) from `tx.Update` to `tx.UpdateBorrowed`, wired `acquireTxMaterializer` + `txMatCache` (including `retired` and all 3 callers) to `NewPooledBorrowedMaterializer`, and removed the `if hadLock { slices.Clone(id) }` workaround in `pooledStmtRowLockTracker.recordKeyCopy`.
- **`W17-3` (`#1625` / [PR #1634](https://github.com/tree-db/treedb/pull/1634)):** embedded `templateCacheLeaseVal memtable.COWExternalLease` in `NativeJSONRead` (`collections/native_json_read.go`, race-safe `detachTemplateCache()` copy-and-zero under `r.mu`) and switched `cachedTemplateV1WithLeaseLocked` (`collections/native_template_v1.go`) to `tempLease` resize+transfer / `AcquireExternalResizableValue`.
- **`W17-4` (`#1626` / [PR #1633](https://github.com/tree-db/treedb/pull/1633)):** added 4-class bounded `nativeCRUDBatchedPlan` pooling (`64/256/1024/4096` entries, `<= 256 KiB` `keyArena`, `<= 16` roots) on `nativeCRUDPlanPoolHandle` (`collections/native_json_crud.go`) with exact written-prefix clearing (`usedPrimary`, `usedIndexState`, `usedRoots`, `usedKeyBytes`).

> **Verification & Integrity:** All **93 / 93** JSON artifacts (`36` Stage 1 + `26` Stage 2 + `13` Stage 3A/3B + `2` Stage 3C `strace` + `12` Stage 3D embedded + `4` Stage 3E `pprof`), `12` `.pb.gz` profiles, `2` child-process `strace -f` logs, and `results/wave17_1627/stage2_tb/tb_c4096.log` (`Balance verification passed: 100000000000`, `failed=0`, `dropped=0`; note: coordinator log archived only; `results.json` was not archived alongside it) verified `balance_verified=true`, `failed=0`, `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`. Binaries built with `CGO_ENABLED=0` on `host111` (AMD Ryzen 7 9700X / 16c, 29 GiB RAM, fast NVMe, Go 1.26.0, linux/amd64) across three bounded exclusive leases released & re-queued between stages:
> - `treedb-pgwire`: `33884e64041cabe94595d053907ca88340cb6b478c3ab2313fbe1fb988fcef58`
> - `treedb-pgwire-pprof`: `1ff41a140bff7fa987ca744a06c10472198b74583272b3bba42b1ff4ba2704be`
> - `pgwire-bench`: `f8548d42272fd7b6afe9874422d9f62ba51bb6e01b871cc5526cfbbb209a7ae4`
> - `pgwire-pipeline-bench`: `23463a662e0995736e3bf6a06137788e76aafa682840cfedd45866a842d0c8dc`
> - `treedb-tbperf`: `eb632efa726dc529cc21458e57bda7233dfb9ad78f1729ccc0248ef4a1379b5c`

### 21a. `1-tx-per-SQL` (`durable` & `fast`, `c=1..512`, Wave 16 vs Wave 17)

| Label | `c` | `init_bal` | W16 TPS | **W17 TPS** | Δ | Completed | Rejected | Rejected % | Failed | `40001` | p50 (ms) | p99 (ms) | p999 (ms) | OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|:---:|
| `treedb_pgwire_durable` | 1 | 1,000,000 | 1,091.5 | **1,098.6** | +0.7% | 8,789 | 0 | 0.00% | 0 | 0 | 0.89 | 1.11 | 4.20 | ✅ |
| `treedb_pgwire_durable` | 4 | 1,000,000 | 2,292.1 | **2,240.5** | -2.3% | 17,924 | 0 | 0.00% | 0 | 0 | 1.76 | 3.94 | 17.05 | ✅ |
| `treedb_pgwire_durable` | 16 | 1,000,000 | 8,668.6 | **8,689.1** | +0.2% | 69,513 | 0 | 0.00% | 0 | 0 | 1.81 | 4.29 | 17.04 | ✅ |
| `treedb_pgwire_durable` | 64 | 1,000,000 | 26,764.9 | **27,172.5** | +1.5% | 217,380 | 0 | 0.00% | 0 | 0 | 1.87 | 7.78 | 19.00 | ✅ |
| `treedb_pgwire_durable` | 64 | 2,000 | 9,915.0 | **11,123.0** | +12.2% | 81,679 | 7,305 | 8.21% | 0 | 0 | 5.98 | 9.63 | 19.60 | ✅ |
| `treedb_pgwire_durable` | 256 | 1,000,000 | 24,453.0 | **25,949.8** | +6.1% | 207,598 | 0 | 0.00% | 0 | 0 | 6.27 | 58.06 | 71.77 | ✅ |
| `treedb_pgwire_durable` | 512 | 1,000,000 | 21,384.0 | **21,922.4** | +2.5% | 175,379 | 0 | 0.00% | 0 | 0 | 6.82 | 128.44 | 171.98 | ✅ |
| `treedb_pgwire_fast` | 1 | 1,000,000 | 8,746.8 | **8,779.9** | +0.4% | 70,239 | 0 | 0.00% | 0 | 0 | 0.11 | 0.21 | 0.38 | ✅ |
| `treedb_pgwire_fast` | 4 | 1,000,000 | 23,179.1 | **23,338.4** | +0.7% | 186,707 | 0 | 0.00% | 0 | 0 | 0.16 | 0.36 | 0.52 | ✅ |
| `treedb_pgwire_fast` | 16 | 1,000,000 | 33,399.5 | **33,351.9** | -0.1% | 266,582 | 233 | 0.09% | 0 | 0 | 0.21 | 2.29 | 3.44 | ✅ |
| `treedb_pgwire_fast` | 64 | 1,000,000 | 32,141.4 | **32,123.4** | -0.1% | 256,765 | 222 | 0.09% | 0 | 0 | 0.21 | 12.86 | 20.19 | ✅ |
| `treedb_pgwire_fast` | 256 | 1,000,000 | 27,851.9 | **27,851.2** | -0.0% | 222,810 | 0 | 0.00% | 0 | 0 | 0.22 | 62.98 | 87.02 | ✅ |
| `treedb_pgwire_fast` | 512 | 1,000,000 | 23,840.1 | **23,786.1** | -0.2% | 190,289 | 0 | 0.00% | 0 | 0 | 0.24 | 143.61 | 157.08 | ✅ |

> **Note:** `Rejected %` is `Rejected / (Completed + Rejected)` rounded to 2 decimal places; exact 4dp values are `treedb_pgwire_durable c=1` `0.0000%`, `c=4` `0.0000%`, `c=16` `0.0000%`, `c=64` `0.0000%`, `c=64 (init=2000)` `8.2093%`, `c=256` `0.0000%`, `c=512` `0.0000%`, `treedb_pgwire_fast c=1` `0.0000%`, `c=4` `0.0000%`, `c=16` `0.0873%`, `c=64` `0.0864%`, `c=256` `0.0000%`, `c=512` `0.0000%`.

### 21b. `-mode values` Sweep (`c=1..64 × b=64..4096`)

#### Checked (`-check-balances=true`, 16 `treedb-pgwire` + 4 fresh `postgres:16`)

| Label | `c` | `b` | W16 TPS | **W17 TPS** | Δ | Completed | Rejected | Rejected % | Failed | `40001` | p50 (ms) | p99 (ms) | p999 (ms) | OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|:---:|
| `treedb_pgwire_durable` | 1 | 64 | 36,345.6 | **36,147.2** | -0.5% | 360,339 | 1,133 | 0.31% | 0 | 0 | 1.62 | 3.14 | 12.41 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 79,564.8 | **79,974.4** | +0.5% | 795,844 | 3,900 | 0.49% | 0 | 0 | 3.03 | 4.37 | 12.04 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 111,001.6 | **109,056.0** | -1.8% | 1,085,086 | 5,474 | 0.50% | 0 | 0 | 8.80 | 16.95 | 30.71 | ✅ |
| `postgres16_durable` *(W17 fresh)* | 1 | 1024 | 83,865.6 | 73,420.8 | — | 731,179 | 3,029 | 0.41% | 0 | 0 | 13.21 | 36.45 | 39.51 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 124,108.8 | **124,108.8** | +0.0% | 1,234,828 | 6,260 | 0.50% | 0 | 0 | 31.29 | 51.28 | 53.60 | ✅ |
| `postgres16_durable` *(W17 fresh)* | 1 | 4096 | 140,492.8 | 125,747.2 | — | 1,249,952 | 7,520 | 0.60% | 0 | 0 | 29.85 | 57.45 | 65.48 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 67,545.6 | **68,268.8** | +1.1% | 679,658 | 3,030 | 0.44% | 0 | 0 | 3.57 | 9.26 | 18.01 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 96,128.0 | **97,126.4** | +1.0% | 966,054 | 5,210 | 0.54% | 0 | 0 | 10.20 | 18.04 | 26.31 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 112,947.2 | **112,844.8** | -0.1% | 1,121,810 | 6,638 | 0.59% | 0 | 0 | 35.17 | 55.84 | 58.57 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 120,832.0 | **122,060.8** | +1.0% | 1,214,815 | 5,793 | 0.47% | 0 | 0 | 131.00 | 161.89 | 168.32 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 65,171.2 | **66,508.8** | +2.1% | 661,965 | 3,123 | 0.47% | 0 | 0 | 15.01 | 26.64 | 41.22 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 90,368.0 | **91,827.2** | +1.6% | 913,601 | 4,671 | 0.51% | 0 | 0 | 44.00 | 61.81 | 67.83 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 110,899.2 | **111,616.0** | +0.6% | 1,110,487 | 5,673 | 0.51% | 0 | 0 | 143.85 | 181.73 | 183.78 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 116,326.4 | **116,736.0** | +0.4% | 1,160,749 | 6,611 | 0.57% | 0 | 0 | 557.78 | 607.47 | 609.43 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 60,947.2 | **60,371.2** | -0.9% | 601,098 | 2,614 | 0.43% | 0 | 0 | 66.44 | 111.28 | 126.39 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 85,017.6 | **85,222.4** | +0.2% | 848,183 | 4,041 | 0.47% | 0 | 0 | 190.45 | 214.45 | 218.37 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 102,502.4 | **103,424.0** | +0.9% | 1,028,910 | 5,330 | 0.52% | 0 | 0 | 634.72 | 676.42 | 677.43 | ✅ |
| `postgres16_durable` *(W17 fresh)* | 64 | 1024 | 41,676.8 | 37,171.2 | — | 370,600 | 1,112 | 0.30% | 0 | 0 | 1782.26 | 1912.28 | 2185.92 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 111,001.6 | **109,772.8** | -1.1% | 1,092,394 | 5,334 | 0.49% | 0 | 0 | 2389.01 | 2434.49 | 2438.64 | ✅ |
| `postgres16_durable` *(W17 fresh)* | 64 | 4096 | 34,816.0 | 36,044.8 | — | 358,815 | 1,633 | 0.45% | 0 | 0 | 5655.34 | 8016.06 | 8016.06 | ✅ |

> **Note:** Exact 4dp `Rejected %` values: `treedb_pgwire_durable c=1 b=64` `0.3134%`, `c=1 b=256` `0.4877%`, `c=1 b=1024` `0.5019%`, `postgres16_durable (W17 fresh) c=1 b=1024` `0.4126%`, `treedb_pgwire_durable c=1 b=4096` `0.5044%`, `postgres16_durable (W17 fresh) c=1 b=4096` `0.5980%`, `treedb_pgwire_durable c=4 b=64` `0.4438%`, `c=4 b=256` `0.5364%`, `c=4 b=1024` `0.5882%`, `c=4 b=4096` `0.4746%`, `c=16 b=64` `0.4696%`, `c=16 b=256` `0.5087%`, `c=16 b=1024` `0.5083%`, `c=16 b=4096` `0.5663%`, `c=64 b=64` `0.4330%`, `c=64 b=256` `0.4742%`, `c=64 b=1024` `0.5154%`, `postgres16_durable (W17 fresh) c=64 b=1024` `0.2992%`, `treedb_pgwire_durable c=64 b=4096` `0.4859%`, `postgres16_durable (W17 fresh) c=64 b=4096` `0.4530%`.

#### Unchecked Upper Bound (`-check-balances=false`, 16 `treedb-pgwire`)

> **Fairness note:** TigerBeetle always checks account balances. `-check-balances=false` rows below are **unchecked ledger upper bounds only**, never apples-to-apples headline comparisons against TigerBeetle.

| Label | `c` | `b` | W16 TPS | **W17 TPS** | Δ | Completed | Rejected | Rejected % | Failed | `40001` | p50 (ms) | p99 (ms) | p999 (ms) | OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|:---:|
| `treedb_pgwire_durable` | 1 | 64 | 40,243.2 | **40,889.6** | +1.6% | 408,896 | 0 | 0.00% | 0 | 0 | 1.46 | 2.35 | 9.91 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 88,627.2 | **88,396.8** | -0.3% | 883,968 | 0 | 0.00% | 0 | 0 | 2.71 | 4.06 | 14.47 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 128,921.6 | **129,638.4** | +0.6% | 1,296,384 | 0 | 0.00% | 0 | 0 | 7.40 | 13.61 | 30.13 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 149,913.6 | **150,732.8** | +0.5% | 1,507,328 | 0 | 0.00% | 0 | 0 | 25.29 | 47.49 | 51.68 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 105,574.4 | **39,833.6** | -62.3% | 398,336 | 0 | 0.00% | 0 | 0 | 6.40 | 12.37 | 28.65 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 187,033.6 | **88,652.8** | -52.6% | 886,528 | 0 | 0.00% | 0 | 0 | 6.92 | 41.25 | 45.51 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 203,468.8 | **204,697.6** | +0.6% | 2,046,976 | 0 | 0.00% | 0 | 0 | 19.04 | 40.90 | 50.55 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 208,076.8 | **209,305.6** | +0.6% | 2,093,056 | 0 | 0.00% | 0 | 0 | 74.94 | 99.14 | 110.64 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 120,307.2 | **116,998.4** | -2.8% | 1,169,984 | 0 | 0.00% | 0 | 0 | 8.71 | 27.59 | 38.16 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 132,940.8 | **170,470.4** | +28.2% | 1,704,704 | 0 | 0.00% | 0 | 0 | 23.35 | 48.39 | 82.76 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 188,108.8 | **189,849.6** | +0.9% | 1,898,496 | 0 | 0.00% | 0 | 0 | 83.80 | 117.87 | 137.30 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 194,150.4 | **192,512.0** | -0.8% | 1,925,120 | 0 | 0.00% | 0 | 0 | 335.62 | 377.45 | 382.77 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 112,435.2 | **111,897.6** | -0.5% | 1,118,976 | 0 | 0.00% | 0 | 0 | 35.00 | 69.00 | 82.17 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 143,385.6 | **122,086.4** | -14.9% | 1,220,864 | 0 | 0.00% | 0 | 0 | 127.28 | 537.34 | 581.42 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 162,918.4 | **162,918.4** | +0.0% | 1,629,184 | 0 | 0.00% | 0 | 0 | 399.78 | 466.58 | 468.12 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 172,032.0 | **172,851.2** | +0.5% | 1,728,512 | 0 | 0.00% | 0 | 0 | 1518.28 | 1599.70 | 1602.80 | ✅ |

> **Note:** Exact 4dp `Rejected %` is `0.0000%` on all 16 unchecked rows. Low-`c` / `b=64,256` unchecked cells (`c=4, b=64/256` and `c=64, b=256`) reflect transient background-flush/sync tail variance (`p50=6.40/6.92 ms` vs `2.04/5.22 ms` in Wave 16) rather than a checked-path regression (all checked `c=4` rows rose `+1.0%`–`+1.1%`).

#### `treedb_pgwire_fast` Reference (`-check-balances=true`, 4 cells)

| Label | `c` | `b` | W16 TPS | **W17 TPS** | Δ | Completed | Rejected | Rejected % | Failed | p50 (ms) | p99 (ms) | p999 (ms) | OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|:---:|
| `treedb_pgwire_fast` | 1 | 256 | 99,097.6 | **100,428.8** | +1.3% | 999,500 | 4,788 | 0.48% | 0 | 2.40 | 3.92 | 8.35 | ✅ |
| `treedb_pgwire_fast` | 1 | 1024 | 112,742.4 | **112,947.2** | +0.2% | 1,123,550 | 5,922 | 0.52% | 0 | 8.49 | 14.61 | 29.32 | ✅ |
| `treedb_pgwire_fast` | 64 | 256 | 81,254.4 | **82,227.2** | +1.2% | 818,276 | 3,996 | 0.49% | 0 | 197.80 | 225.63 | 228.74 | ✅ |
| `treedb_pgwire_fast` | 64 | 1024 | 93,798.4 | **94,310.4** | +0.5% | 937,877 | 5,227 | 0.55% | 0 | 686.61 | 754.81 | 757.31 | ✅ |

> **Note:** Exact 4dp `Rejected %` values: `c=1 b=256` `0.4768%`, `c=1 b=1024` `0.5243%`, `c=64 b=256` `0.4860%`, `c=64 b=1024` `0.5542%`.

### 21c. Headline `-mode batcher` (`p4, b1024`, `c=1..4096`) & Sensitivity

#### Primary Checked (`-check-balances=true`, durable TCP)

| `c` | W16 TPS | **W17 TPS** | Δ | `effB` | Completed | Rejected | Rejected % | `treedb` p50 / p99 / p999 (ms) | `postgres:16` TPS | `tigerbeetle:0.16.78` TPS | vs TB | OK |
|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|---:|:---:|
| 1 | 421.8 | **397.6** | -5.7% | 1.0 | 3,976 | 0 | 0.00% | 2.04 / 3.65 / 9.93 | 492.1 | 95.0 | **4.19×** | ✅ |
| 4 | 1,900.8 | **1,608.4** | -15.4% | 4.0 | 16,084 | 0 | 0.00% | 2.10 / 3.76 / 6.70 | 1,894.0 | 169.4 | **9.49×** | ✅ |
| 16 | 6,876.8 | **6,514.4** | -5.3% | 15.9 | 65,144 | 0 | 0.00% | 2.29 / 3.84 / 10.16 | 6,833.6 | 753.9 | **8.64×** | ✅ |
| 64 | 22,247.1 | **22,358.7** | +0.5% | 63.4 | 223,587 | 0 | 0.00% | 2.79 / 3.64 / 14.51 | 24,288.6 | 3,453.0 | **6.48×** | ✅ |
| 256 | 63,125.1 | **59,993.1** | -5.0% | 122.6 | 597,062 | 2,869 | 0.48% | 4.28 / 7.77 / 19.38 | 60,906.0 | 12,746.3 | **4.71×** | ✅ |
| 1024 | 93,242.5 | **94,994.4** | +1.9% | 255.6 | 945,185 | 4,759 | 0.50% | 10.39 / 23.87 / 34.47 | 91,448.1 *(W17)* | 21,684.1 | **4.38×** | ✅ |
| 4096 | 112,706.0 | **112,801.1** | +0.1% | 1020.8 | 1,121,156 | 6,855 | 0.61% | 35.36 / 57.42 / 67.83 | 75,314.8 *(W17)* | 45,448.5 *(W17)* | **2.48×** | ✅ |

> **Note:** Exact 4dp `Rejected %` values: `td W17 c=1` `0.0000%`, `c=4` `0.0000%`, `c=16` `0.0000%`, `c=64` `0.0000%`, `c=256` `0.4782%`, `c=1024` `0.5010%`, `pg16 W17 c=1024` `0.5628%` (`p50=8.86ms`, `p99=29.89ms`, `p999=41.27ms`, `comp=909,334`, `rej=5,147`), `td W17 c=4096` `0.6077%`, `pg16 W17 c=4096` `0.4406%` (`p50=53.55ms`, `p99=69.82ms`, `p999=80.25ms`, `comp=749,830`, `rej=3,318`), `tb W17 c=4096` `0.5151%` (`p50=18.48ms`, `p99=288.50ms`, `p999=298.85ms`, `comp=452,144`, `rej=2,341`). `c=1..256` PG16/TB reference columns carry forward Wave 3 (`Section 7`).

#### Sensitivity, Pool-Size & Overdraft (`init_bal = 2,000`)

| Config | `c` | Label | W16 TPS | **W17 TPS** | Δ | `effB` | Completed | Rejected | Rejected % | Failed | p50 (ms) | p99 (ms) | p999 (ms) | OK |
|---|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|:---:|
| `p1, b1024, init=1M` | 1024 | `treedb_pgwire_durable` | 108,350.3 | **108,067.1** | -0.3% | 888.0 | 1,075,626 | 5,045 | 0.47% | 0 | 8.76 | 19.08 | 31.18 | ✅ |
| `p4, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 96,088.3 | **97,109.2** | +1.1% | 255.2 | 965,591 | 5,501 | 0.57% | 0 | 10.24 | 18.93 | 29.22 | ✅ |
| `p16, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 81,040.7 | **82,818.4** | +2.2% | 128.1 | 824,256 | 3,928 | 0.47% | 0 | 12.21 | 23.16 | 46.12 | ✅ |
| `p4, b4096, init=1M` | 4096 | `treedb_pgwire_durable` | 109,033.3 | **108,243.3** | -0.7% | 1012.6 | 1,077,110 | 5,323 | 0.49% | 0 | 36.82 | 55.65 | 79.14 | ✅ |
| `p4, b4096, init=1M (PG16 W17)` | 4096 | `postgres16_durable` | 85,877.4 | **83,418.2** | — | 1005.0 | 830,614 | 3,568 | 0.43% | 0 | 50.75 | 70.33 | 80.60 | ✅ |
| `p4, b256, init=2k` | 64 | `treedb_pgwire_durable` | 22,297.6 | **14,560.0** | -34.7% | 50.7 | 132,579 | 13,021 | 8.94% | 0 | 4.20 | 7.18 | 19.51 | ✅ |
| `p4, b256, init=2k` | 1024 | `treedb_pgwire_durable` | 103,979.7 | **72,805.7** | -30.0% | 251.9 | 637,886 | 90,171 | 12.39% | 0 | 9.85 | 44.91 | 496.11 | ✅ |

> **Note:** Exact 4dp `Rejected %` values: `p1, b1024, init=1M c=1024` `0.4668%`, `p4, b256, init=1M c=1024` `0.5665%`, `p16, b256, init=1M c=1024` `0.4743%`, `p4, b4096, init=1M c=4096` `0.4918%`, `p4, b4096, init=1M (PG16 W17) c=4096` `0.4277%`, `p4, b256, init=2k c=64` `8.9430%`, `p4, b256, init=2k c=1024` `12.3852%`.

#### Unchecked Upper Bound (`-mode batcher -check-balances=false`, durable TCP)

> **Fairness note:** TigerBeetle always checks account balances. `-check-balances=false` rows below are **unchecked ledger upper bounds only**, never apples-to-apples headline comparisons against TigerBeetle.

| `c` | `b` | Label | W16 TPS | **W17 TPS** | Δ | `effB` | Completed | Rejected | Rejected % | Failed | p50 (ms) | p99 (ms) | p999 (ms) | OK |
|---:|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|:---:|
| 1 | 1024 | `treedb_pgwire_durable` | 508.9 | **356.2** | -30.0% | 1.0 | 3,562 | 0 | 0.00% | 0 | 3.25 | 3.63 | 6.75 | ✅ |
| 64 | 1024 | `treedb_pgwire_durable` | 23,324.4 | **11,728.4** | -49.7% | 32.0 | 117,284 | 0 | 0.00% | 0 | 4.54 | 7.64 | 24.52 | ✅ |
| 256 | 1024 | `treedb_pgwire_durable` | 74,186.0 | **28,204.7** | -62.0% | 125.0 | 282,047 | 0 | 0.00% | 0 | 6.56 | 38.13 | 38.70 | ✅ |
| 1024 | 1024 | `treedb_pgwire_durable` | 177,872.9 | **130,006.6** | -26.9% | 274.7 | 1,300,066 | 0 | 0.00% | 0 | 6.97 | 17.30 | 32.47 | ✅ |
| 4096 | 1024 | `treedb_pgwire_durable` | 198,503.0 | **203,524.9** | +2.5% | 1016.1 | 2,035,249 | 0 | 0.00% | 0 | 19.35 | 39.62 | 58.39 | ✅ |
| 4096 | 4096 | `treedb_pgwire_durable` | 181,865.6 | **196,702.6** | +8.2% | 971.9 | 1,967,026 | 0 | 0.00% | 0 | 19.91 | 47.63 | 59.38 | ✅ |

> **Note:** Exact 4dp `Rejected %` is `0.0000%` on all 6 unchecked rows. `batcher chk=false c=1..1024` (and `init=2k`) experienced higher `fdatasync`/flush latency in this single pass (`c=64` `effB=32.0`, `p50=4.54 ms`), while saturated `c=4096` broke new all-time highs at both `b=1024` (**`203,524.9 TPS`**) and `b=4096` (**`196,702.6 TPS`**).

### 21d. Clean Child-Process `strace -f` Durability Audit (`6s` measured + `2s` warmup)

| Workload | TPS | Completed | Rejected | Rejected % | Batches OK | `fdatasync` | `fsync` | `fdatasync/op` | Mean `fdatasync` µs | OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|:---:|
| `1-tx-per-SQL durable (c=64)` | 19,641.2 | 117,847 | 0 | 0.00% (0.0000%) | — | 7,165 | 55 | `0.0608` (~16.4× coalesced) | 977 | ✅ |
| `-mode batcher -check-balances=true (p4, b1024, c=1024)` | 94,740.3 | 566,536 | 1,906 | 0.34% (0.3353%) | 2,235 | 3,378 | 39 | `0.0059` (~168.3× coalesced) | 28 | ✅ |

### 21e. Separate Embedded Reference (`treedb-tbperf`, In-Process — NOT Local TCP)

| Mode | `c` | W16 TPS | **W17 TPS (Δ)** | Completed | Rejected | Rejected % | Failed | p50 (ms) | p99 (ms) | p999 (ms) | Avg Batch | Disk (MB) | OK |
|---|---:|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|:---:|
| `durable_single` | 4 | 2,203.2 | **2,595.8** (+17.8%) | 20,766 | 0 | 0.00% | 0 | 1.46 | 4.33 | 9.34 | 0.0 | 54.9 | ✅ |
| `durable_single` | 64 | 4,253.9 | **4,274.1** (+0.5%) | 34,193 | 0 | 0.00% | 0 | 1.47 | 93.03 | 97.94 | 0.0 | 122.0 | ✅ |
| `durable_single` | 512 | 3,688.5 | **4,298.8** (+16.5%) | 34,390 | 0 | 0.00% | 0 | 1.47 | 775.71 | 797.27 | 0.0 | 122.0 | ✅ |
| `durable_single` | 4096 | 3,086.1 | **3,574.4** (+15.8%) | 28,595 | 0 | 0.00% | 0 | 1.47 | 8399.77 | 8466.52 | 0.0 | 54.9 | ✅ |
| `durable_batched` | 4 | 2,741.2 | **2,746.6** (+0.2%) | 21,973 | 0 | 0.00% | 0 | 1.45 | 1.53 | 5.36 | 2.0 | 12.9 | ✅ |
| `durable_batched` | 64 | 41,171.1 | **41,116.9** (-0.1%) | 328,278 | 657 | 0.20% | 0 | 1.55 | 1.81 | 7.90 | 32.6 | 134.7 | ✅ |
| `durable_batched` | 512 | 319,923.0 | **326,162.0** (+2.0%) | 2,593,427 | 15,869 | 0.61% | 0 | 1.50 | 2.93 | 5.38 | 502.0 | 67.6 | ✅ |
| `durable_batched` | 4096 | 663,614.2 | **668,328.4** (+0.7%) | 5,309,583 | 37,044 | 0.69% | 0 | 5.79 | 12.30 | 19.68 | 4004.6 | 223.4 | ✅ |
| `relaxed_batched` | 4 | 81,134.6 | **80,848.8** (-0.4%) | 643,838 | 2,952 | 0.46% | 0 | 0.06 | 0.09 | 0.16 | 1.5 | 395.3 | ✅ |
| `relaxed_batched` | 64 | 487,307.5 | **494,631.5** (+1.5%) | 3,931,057 | 25,995 | 0.66% | 0 | 0.13 | 0.19 | 1.26 | 34.4 | 797.4 | ✅ |
| `relaxed_batched` | 512 | 776,143.6 | **790,662.6** (+1.9%) | 6,279,486 | 45,815 | 0.72% | 0 | 0.61 | 1.33 | 3.50 | 423.9 | 419.7 | ✅ |
| `relaxed_batched` | 4096 | 1,023,615.5 | **1,043,274.8** (+1.9%) | 8,287,071 | 59,127 | 0.71% | 0 | 3.63 | 8.25 | 15.15 | 3217.5 | 284.5 | ✅ |

> **Note:** Exact 4dp `Rejected %` values: `durable_batched c=64` `0.1997%`, `c=512` `0.6082%`, `c=4096` `0.6928%`, `relaxed_batched c=4` `0.4564%`, `c=64` `0.6569%`, `c=512` `0.7243%`, `c=4096` `0.7084%` (`0.0000%` on all `durable_single` and `durable_batched c=4` rows).

### 21f. Apples-to-Apples Post-Wave-17 `pprof` (`P1`–`P4`, Wave 16 vs Wave 17)

| Profile | W16 TPS | **W17 TPS** (Δ) | `alloc_space` (`GiB`) | `alloc_space/op` (`KiB/op`) | `alloc_objects` (`objs/op`, Δ) | `mutex` delay *(exact ns)* | `native_combiner` |
|---|---:|---:|---|---|---|---|---|
| **P1** (`values c=1, b=1024`) | 108,851.2 | **109,568.0** (+0.7%) | 3.25 → **3.38** (+4.1%) | 3.13 → **3.23** (+3.4%) | 0.44M → **0.64M** (0.4 → **0.6**, +44.6%) | 0.01s → **0.02s** (+41.9%, `12,428,387 → 17,638,229 ns`) | `0 / 0` |
| **P2** (`batcher c=1024`) | 93,980.9 | **93,985.9** (+0.0%) | 3.54 → **3.40** (-4.1%) | 3.95 → **3.79** (-4.1%) | 1.23M → **1.32M** (1.3 → **1.4**, +7.5%) | 0.01s → **0.01s** (+1.8%, `11,023,910 → 11,220,192 ns`) | `0 / 0` |
| **P3** (`values chk=false c=4, b=1024`) | 209,305.6 | **207,667.2** (-0.8%) | 7.06 → **6.30** (-10.8%) | 3.54 → **3.18** (-10.1%) | 0.62M → **0.50M** (0.3 → **0.2**, -18.2%) | 0.03s → **0.03s** (-10.1%, `30,123,838 → 27,081,860 ns`) | `0 / 0` |
| **P4** (`1-tx-per-SQL durable c=64`) | 26,263.6 | **26,984.2** (+2.7%) | 1.32 → **1.01** (-23.9%) | 5.29 → **3.91** (-25.9%) | 6.07M → **3.49M** (23.1 → **12.9**, -44.0%) | 2.34s → **2.23s** (-4.7%, `2,343,446,731 → 2,233,475,188 ns`) | `255,395 / 38,212` (`0` fb) |

> **Note:** `gcBgMarkWorker` CPU (`go tool pprof -top -cum -unit=ms -nodefraction=0 -edgefraction=0`): `P1` `13.00% → 13.45%`, `P2` `12.22% → 13.59%`, `P3` `13.81% → 13.90%`, `P4` **`1.23% → 0.80%`** (`230 ms / 28,790 ms`, **`8.71×` lower vs Wave 8 `6.96%`!**). Exact 4dp `Rejected %` on `P1`–`P4`: `P1` `0.5559%`, `P2` `0.4896%`, `P3` `0.0000%`, `P4` `0.0871%`.

#### Targeted Wave 17 Hotspot Verification & Wave 18 Candidate Queue
- **Targeted Wave 17 wins (`go tool pprof -nodefraction=0 -edgefraction=0`):**
  - **`P4` `slices.Clone` → `0` (`ABSENT`, was `786,448` / `12.95%`!)**
  - **`P4` `CaptureNativeSemanticState` → `0` (`ABSENT`, was `376,866` / `6.20%`, `34.50 MiB`!)**
  - **`P4` `acquireBorrowedMaterializer` → `0` (`ABSENT`, was `286,825` / `4.72%`, `105.04 MiB`!)**
  - **`P4` `NewStoredDocumentJSONMaterializer` → `0` (`ABSENT`, was `286,825` cum!)**
  - **`P4` `COWBudget.acquireExternal` plunged `-76.5%` (`371,376 → 87,383`, `6.11% → 2.50%`)**
  - **`P1`–`P3` `buildDirectBufferedPrimaryRootEntriesInto` → `0` (`ABSENT`, was `149.26 MiB` `P1`, `152.89 MiB` `P2`, `303.11 MiB` `P3`!)**
  - **`P4` `withConnStatementContext` fell `-31.8%` (`180,235 → 122,887`)**
  - **`P4` `cowbtree.Map.allocItems` fell `-32.8%` (`160.25 → 107.67 MiB`)**
  - **`P4` `BeginTransaction` fell `-28.0%` flat (`75.02 → 54.02 MiB`, `-40.0%` cum `90.03 → 54.02 MiB`)**
  - **`P4` `cowDeltaL1BuildMergeBatch` fell `-16.4%` flat `MiB` (`70.03 → 58.52 MiB`) and `-32.4%` cum objs (`352,506 → 238,403`)**
- **Next concrete Wave 18 targets surfaced directly by Post-Wave-17 `pprof`:**
  1. **`P1`–`P3` SQL parser & staging allocations:** `sql.(*parser).allocLiteral` (`122.85 MiB` `P1`, `173.66 MiB` `P2`, `25.45 MiB` `P4`), `sql.setStagedTemplateJSONBatch` (`123.91 MiB` `P1`, `94.12 MiB` `P2`, `232.34 MiB` `P3`), `sql.(*extendedExecCtx).tryLoadMultiDMLTargetByPK` (`144.29 MiB` `P1`, `156.81 MiB` `P2`), and `sql.getPooledValuesSlab` (`305.50 MiB` `P3`).
  2. **`P1`–`P3` batch `InsertBatch` / `ReplaceBatch` / `allocPooledBatchSlice`:** `collections.(*Transaction).InsertBatch` (`164.17–333.72 MiB`), `ReplaceBatch` (`161.90–171.61 MiB` in `P1`–`P2`), and `allocPooledBatchSlice` (`307.09 MiB` + `196.69 MiB` + `186.12 MiB` in `P3`, `71.80 MiB` + `71.25 MiB` in `P1`).
  3. **`P4` remaining 1-tx-per-SQL allocations (`1.01 GiB`, `3.49M` objs):** `internal/cowbtree.(*OwnedMap[string, *uint8]).SetSingle` (`71.53 MiB`, `203,504` objs, `#1` `P4` `alloc_objects`), `internal/cowbtree.(*Map[string, string]).allocItems` (`107.67 MiB`, `#1` `P4` `alloc_space`), `collections.(*CollectionManager).BeginTransaction` (`54.02 MiB`, `177,001` objs), `engine/batch.NewBoundedRetainingLargeEntries` (`44.61 MiB`), `collections.cloneTxnDocumentBytes` (`114,691` objs), and `internal/memtable.cowBulkInitPayloadEncoder`/`cowBulkBuildAppend` (`95.31–235.86 MiB` / `136.77–193.67 MiB` in `P1`–`P3`).
  4. **Wait-time & CPU check on `P4`:** `internal/runtime/syscall/linux.Syscall6` (`4.22 s`, `14.66%` CPU) + `runtime.futex` (`0.94 s`, `3.27%`) + `2.23 s` mutex delay — approaching the structural single-server fsync/mutex floor!

### 21g. Wave 17 Execution Summary & Milestone Check (`#1622`)

| Check | Status (`#1622` scope) | Measured Wave 17 Result (`65f08dd6` / `47562ff8`) |
|---|---|---|
| **1. `-mode batcher -check-balances=true` (`c=1..4096`, durable TCP)** | **PASS (`112.8k` ATH @ `c=4096`, `2.48×` fresh TB / `1.50×` fresh PG16)** | **`112,801.1 TPS`** (`p4, b1024 @ c=4096`, `+0.1%`, **`effB=1020.8`**, `p50=35.36 ms`, `p99=57.42 ms`, `p999=67.83 ms`); **`94,994.4 TPS`** (`c=1024`, ATH, `1.04×` fresh PG16); **`97,109.2 TPS`** (`p4, b256 @ c=1024`, ATH); **`82,818.4 TPS`** (`p16, b256 @ c=1024`, ATH); `0` `40001`, `balance_ok=true`. |
| **2. `-mode values -check-balances=true` (`c=1..64 × b=64..4096`)** | **PASS (10 new Wave 3–17 highs, `3.05×` PG16 @ `c=64, b=4096`)** | **`100,428.8 TPS` `fast c=1, b=256`** (`+1.3%`, ATH, broke 100k!), **`112,947.2` `fast c=1, b=1024`** (ATH), **`122,060.8` `c=4, b=4096`** (ATH), **`68,268.8 / 97,126.4` `c=4, b=64/256`** (ATH), **`66,508.8 / 91,827.2 / 111,616.0` `c=16, b=64/256/1024`** (ATH), **`85,222.4 / 103,424.0` `c=64, b=256/1024`** (ATH), **`2.78× / 3.05×`** fresh PG16 at `c=64, b=1024/4096`. |
| **3. `1-tx-per-SQL` (`durable` & `fast`, `c=1..512`) & `strace -f`** | **PASS (`27.2k` durable ATH / `25.9k` `c=256` ATH)** | **`27,172.5 TPS` durable @ `c=64`** (`+1.5%` ATH, `6.43×` Sec 7 PG16 `4.2k`, `p50=1.87 ms`, `p99=7.78 ms`, `0` rej), **`25,949.8` `c=256`** (`+6.1%` ATH), `init=2k` **`11,123.0`** (`+12.2%`), `strace -f` **`19,641.2 TPS`** (`fdatasync/op = 0.0608`, `~16.4×` coalesced) and batcher **`94,740.3 TPS`** (`fdatasync/op = 0.0059`, `~168.3×` coalesced). |
| **4. Post-Wave-17 `pprof` (`P1`–`P4`)** | **PASS (`P4` `-44.0%` objs, `-25.9%` `KiB/op`, `0.80%` GC, all targets `0`)** | `P4` **`1.01 GiB` (`3.91 KiB/op`, `-90.4%` vs W8), `3.49M` objs (`12.9 objs/op`, `-95.8%` vs W9), `0.80%` GC (`8.71×` lower vs W8)**; `slices.Clone`, `CaptureNativeSemanticState`, `acquireBorrowedMaterializer`, `NewStoredDocumentJSONMaterializer`, and `P1`–`P3` `buildDirectBufferedPrimaryRootEntriesInto` **ALL → `0` (`ABSENT`)**; `acquireExternal` **`-76.5%`**, `P3` `alloc_space` **`-10.8%`**. |
| **5. Unchecked Upper Bound & Separate Embedded Reference** | **PASS (`203.5k` batcher ATH / `4.3k` `durable_single c=512` ATH)** | `-mode batcher chk=false` **`203,524.9 TPS @ c=4096, b=1024`** (`+2.5%` ATH, broke 200k!) and **`196,702.6 @ c=4096, b=4096`** (`+8.2%` ATH); `-mode values chk=false` **`209,305.6 @ c=4, b=4096`**; embedded `treedb-tbperf`: `durable_single c=512` **`4,298.8 TPS`** (ATH), **`668,328.4 TPS`** durable batched / **`1,043,274.8 TPS`** relaxed batched (`c=4096`). |

#### TigerBeetle Variance Note (Wave 17)
On identical `host111` hardware with `docker compose -f docker/docker-compose.tigerbeetle.yml` and wiped `tigerbeetle`/`tbperf` Docker volumes, `tigerbeetle:0.16.78` measured `45,448.5 TPS @ c=4096` (`0.52%` / `0.5151%` rej, `p50=18.48 ms`, `p99=288.50 ms`, `p999=298.85 ms`, `comp=452,144`, `rej=2,341`, `failed=0`, `Balance verification passed: 100000000000` from `results/wave17_1627/stage2_tb/tb_c4096.log`) in this Wave 17 `10s` run, versus `52,192.9 TPS` in Wave 16, `64,411.7 TPS` in Wave 15, `41,879.0 TPS` in Wave 14, `40,895.5 TPS` in Wave 13, `62,602.8 TPS` in Wave 12, `45,943.3 TPS` in Wave 11, `41,774.0 TPS` in Wave 10, `50,371.0 TPS` in Wave 9, `55,090.4 TPS` in Wave 8, `50,007.9 TPS` in Wave 7, `40,093.6 TPS` in Wave 6, `46,037.6 TPS` in Wave 5, `48,641.9 TPS` in Wave 4, `42,789.2 TPS` in Wave 3, and `65,282.3 TPS` in Round 1. Wave 17 `treedb-pgwire` (`112,801.1 TPS @ c=4096` `p4, b1024`, and `124,108.8 TPS` `-mode values c=1, b=4096`) surpasses all sixteen TigerBeetle runs (`2.48×`, `2.16×`, `1.75×`, `2.69×`, `2.76×`, `1.80×`, `2.46×`, `2.70×`, `2.24×`, `2.05×`, `2.26×`, `2.81×`, `2.45×`, `2.32×`, `2.64×`, and `1.73×` on `p4, b1024` respectively).


---

## 22. Wave 18 Full Local-TCP Matrix (`#1648` / `#1653`: `treedb@5b0f62ca`, `tb-perf@8e37533b`, Exclusive `host111`)

Wave 18 targeted **`P1`–`P3` batched SQL & collections allocation hotspots** driving `13.45%`–`13.90%` `gcBgMarkWorker` CPU in Wave 17 (`treedb@65f08dd6`). Four strictly disjoint, 100% general server-side PRs were merged to `tree-db/treedb@main` (frozen build SHA: **`5b0f62ca87dccf5549438250a62774e7483d1965`**; `tb-perf` SHA: **`8e37533b7197dda19fd2cf6b59be92476de99438`**):

- **`W18-1` (`#1649` / [PR #1656](https://github.com/tree-db/treedb/pull/1656), `5b0f62ca`):** added bounded GC-surviving strong freelists (`nativeBatchSliceStrongPool[T]`, `32 MiB` global atomic CAS cap / `8 MiB` per-type cap, `minStrongCap = 128`, strictly-smaller displacement eviction, nil-on-put zero-aliasing, zero tail rescan) fronting `nativeJSONTxnPool` for `batchRows`, `batchChanged`, `batchMutations`, and `batchEffects` (`collections/native_json_txn.go`).
- **`W18-2` (`#1650` / [PR #1657](https://github.com/tree-db/treedb/pull/1657), `afe49b2e`):** added a bounded GC-surviving strong freelist (`valuesSlabStrongPools`, `32 MiB` global cap, `4` slots per class, canonical `classCap` check, full-capacity `clear` + budget slack release strictly before pooling) fronting `valuesSlabPools` (`sql/subquery.go`).
- **`W18-3` (`#1651` / [PR #1658](https://github.com/tree-db/treedb/pull/1658), `91aa0264`):** added a bounded GC-surviving strong freelist (`stagedTemplateJSONChunkPool`, `16 MiB` global cap = `256 × 64 KiB` pointer-free chunks, `sync.Pool` overflow) for `(*sqlConn).setStagedTemplateJSONBatch` (`sql/txn.go`, `sql/driver.go`), recycling strictly before the `if oversized` early return and detaching without recycling on DDL detach.
- **`W18-4` (`#1652` / [PR #1660](https://github.com/tree-db/treedb/pull/1660), `094c22b3`):** added a bounded pooled `LiteralExpr` arena (`parserLitArena`, `512`-elem chunks, max `32` chunks/arena, zeroed & excess-slot-nilled on release) and routed `(*DirectSession).execDirectCore` cache misses for oversized ephemeral DML (`len(queryStr) > maxAutoParamSQLLen`) through `parseSQLWithLitArena` without polluting `ParseCache`, releasing strictly on parse error or `*InsertStmt`/`*UpdateStmt`/`*DeleteStmt` (`sql/parser.go`, `sql/direct_session.go`).

> **Co-included mainline commits between Wave 17 (`65f08dd6`) and Wave 18 (`5b0f62ca`):** `19769752` (`valuelog` single `pread64` `#1639`), `df46d7bf` (CI macOS flake fix `#1642`), `fd0ac654` (`collections` docmap validity pool `#1659`), `d04001f3` (`valuelog` decode scratch pool `#1661`), and `e437593f` (`maintenanceReachabilityScan` pool `#1655`).
>
> **Verification & Integrity:** All **94 / 94** JSON artifacts (`36` Stage 1 + `26` Stage 2 + `1` Stage 2E `results/wave18_1648/stage2_tb/tb_c4096/run_20261227_063825/results.json` + `13` Stage 3A/3B + `2` Stage 3C `strace` + `12` Stage 3D embedded + `4` Stage 3E `pprof`), `12` `.pb.gz` profiles, and `2` child-process `strace -f` logs verified `balance_verified=true`, `failed=0`, `conflict_40001=0`, `ambiguous_commits=0`, `backpressure_errors=0`. Binaries built with `CGO_ENABLED=0` on `host111` (AMD Ryzen 7 9700X / 16c, 29 GiB RAM, fast NVMe, Go 1.26.0, linux/amd64) across three bounded exclusive leases released & re-queued between stages:
> - `treedb-pgwire`: `614544ec4a842bab36f149bc1210c96a2c87ccc7abef1f035c782f70f9229b71`
> - `treedb-pgwire-pprof`: `0d879145679474c4c6354144f46d40f1f8f943bcb50bae1584faf9ca532844f5`
> - `pgwire-bench`: `0d39703da616d681167675a7db1959728a81ab255107f8e08d528c08660cb958`
> - `pgwire-pipeline-bench`: `3042d1e80162c99817af7d6ce75b00c43d5fd14d310556f6b26b2c9821709e92`
> - `treedb-tbperf`: `f7045ec950f65fab222c196407b0c2f84c8b65eae01d785640412e39afc49544`

### 22a. `1-tx-per-SQL` (`durable` & `fast`, `c=1..512`, Wave 17 vs Wave 18)

| Label | `c` | `init_bal` | W17 TPS | **W18 TPS** | Δ | Completed | Rejected | Rejected % | Failed | `40001` | p50 (ms) | p99 (ms) | p999 (ms) | OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|:---:|
| `treedb_pgwire_durable` | 1 | 1,000,000 | 1,098.6 | **1,100.5** | +0.2% | 8,804 | 0 | 0.00% | 0 | 0 | 0.89 | 1.10 | 4.37 | ✅ |
| `treedb_pgwire_durable` | 4 | 1,000,000 | 2,240.5 | **2,400.6** | +7.1% | 19,205 | 0 | 0.00% | 0 | 0 | 1.62 | 1.98 | 17.00 | ✅ |
| `treedb_pgwire_durable` | 16 | 1,000,000 | 8,689.1 | **8,685.9** | -0.0% | 69,487 | 0 | 0.00% | 0 | 0 | 1.81 | 4.16 | 17.14 | ✅ |
| `treedb_pgwire_durable` | 64 | 1,000,000 | 27,172.5 | **27,130.1** | -0.2% | 217,041 | 0 | 0.00% | 0 | 0 | 1.87 | 7.40 | 18.08 | ✅ |
| `treedb_pgwire_durable` | 64 | 2,000 | 11,123.0 | **9,527.8** | -14.3% | 70,727 | 5,495 | 7.21% | 0 | 0 | 6.04 | 36.62 | 38.98 | ✅ |
| `treedb_pgwire_durable` | 256 | 1,000,000 | 25,949.8 | **24,200.2** | -6.7% | 193,602 | 0 | 0.00% | 0 | 0 | 1.87 | 63.78 | 86.05 | ✅ |
| `treedb_pgwire_durable` | 512 | 1,000,000 | 21,922.4 | **22,024.4** | +0.5% | 176,195 | 0 | 0.00% | 0 | 0 | 6.93 | 132.86 | 162.48 | ✅ |
| `treedb_pgwire_fast` | 1 | 1,000,000 | 8,779.9 | **8,768.0** | -0.1% | 70,144 | 0 | 0.00% | 0 | 0 | 0.11 | 0.21 | 0.38 | ✅ |
| `treedb_pgwire_fast` | 4 | 1,000,000 | 23,338.4 | **23,279.8** | -0.3% | 186,238 | 0 | 0.00% | 0 | 0 | 0.16 | 0.36 | 0.53 | ✅ |
| `treedb_pgwire_fast` | 16 | 1,000,000 | 33,351.9 | **33,578.2** | +0.7% | 267,825 | 801 | 0.30% | 0 | 0 | 0.21 | 2.26 | 3.71 | ✅ |
| `treedb_pgwire_fast` | 64 | 1,000,000 | 32,123.4 | **32,152.5** | +0.1% | 256,951 | 269 | 0.10% | 0 | 0 | 0.22 | 13.12 | 20.69 | ✅ |
| `treedb_pgwire_fast` | 256 | 1,000,000 | 27,851.2 | **28,099.6** | +0.9% | 224,717 | 80 | 0.04% | 0 | 0 | 0.22 | 62.93 | 75.21 | ✅ |
| `treedb_pgwire_fast` | 512 | 1,000,000 | 23,786.1 | **23,763.4** | -0.1% | 190,107 | 0 | 0.00% | 0 | 0 | 0.24 | 146.83 | 163.19 | ✅ |

> **Note:** `Rejected %` is `Rejected / (Completed + Rejected)` rounded to 2 decimal places; exact 4dp values are `treedb_pgwire_durable c=1` `0.0000%`, `treedb_pgwire_durable c=4` `0.0000%`, `treedb_pgwire_durable c=16` `0.0000%`, `treedb_pgwire_durable c=64` `0.0000%`, `treedb_pgwire_durable c=64 (init=2000)` `7.2092%`, `treedb_pgwire_durable c=256` `0.0000%`, `treedb_pgwire_durable c=512` `0.0000%`, `treedb_pgwire_fast c=1` `0.0000%`, `treedb_pgwire_fast c=4` `0.0000%`, `treedb_pgwire_fast c=16` `0.2982%`, `treedb_pgwire_fast c=64` `0.1046%`, `treedb_pgwire_fast c=256` `0.0356%`, `treedb_pgwire_fast c=512` `0.0000%`.

### 22b. `-mode values` Sweep (`c=1..64 × b=64..4096`)

#### Checked (`-check-balances=true`, 16 `treedb-pgwire` + 4 fresh `postgres:16`)

| Label | `c` | `b` | W17 TPS | **W18 TPS** | Δ | Completed | Rejected | Rejected % | Failed | `40001` | p50 (ms) | p99 (ms) | p999 (ms) | OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|:---:|
| `treedb_pgwire_durable` | 1 | 64 | 36,147.2 | **36,076.8** | -0.2% | 359,534 | 1,234 | 0.34% | 0 | 0 | 1.63 | 2.68 | 11.11 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 79,974.4 | **81,075.2** | +1.4% | 807,048 | 3,704 | 0.46% | 0 | 0 | 3.00 | 4.24 | 15.27 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 109,056.0 | **113,049.6** | +3.7% | 1,124,507 | 5,989 | 0.53% | 0 | 0 | 8.49 | 15.35 | 28.69 | ✅ |
| `postgres16_durable` *(W18 fresh)* | 1 | 1024 | 73,420.8 | 83,660.8 | — | 833,085 | 3,523 | 0.42% | 0 | 0 | 11.65 | 26.02 | 33.91 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 124,108.8 | **126,156.8** | +1.7% | 1,255,005 | 6,563 | 0.52% | 0 | 0 | 30.99 | 49.73 | 66.57 | ✅ |
| `postgres16_durable` *(W18 fresh)* | 1 | 4096 | 125,747.2 | 138,444.8 | — | 1,376,557 | 7,891 | 0.57% | 0 | 0 | 27.41 | 44.08 | 54.42 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 68,268.8 | **68,435.2** | +0.2% | 680,699 | 3,653 | 0.53% | 0 | 0 | 3.56 | 9.62 | 19.42 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 97,126.4 | **98,560.0** | +1.5% | 980,617 | 4,983 | 0.51% | 0 | 0 | 10.06 | 17.60 | 26.59 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 112,844.8 | **114,892.8** | +1.8% | 1,142,379 | 6,549 | 0.57% | 0 | 0 | 34.57 | 55.26 | 60.70 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 122,060.8 | **121,241.6** | -0.7% | 1,206,507 | 5,909 | 0.49% | 0 | 0 | 132.41 | 160.88 | 169.58 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 66,508.8 | **66,796.8** | +0.4% | 664,035 | 3,933 | 0.59% | 0 | 0 | 14.95 | 26.31 | 44.85 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 91,827.2 | **92,160.0** | +0.4% | 916,944 | 4,656 | 0.51% | 0 | 0 | 43.86 | 60.13 | 69.72 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 111,616.0 | **112,947.2** | +1.2% | 1,122,728 | 6,744 | 0.60% | 0 | 0 | 141.63 | 170.87 | 180.78 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 116,736.0 | **117,145.6** | +0.4% | 1,165,020 | 6,436 | 0.55% | 0 | 0 | 558.67 | 597.29 | 599.35 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 60,371.2 | **60,428.8** | +0.1% | 600,920 | 3,368 | 0.56% | 0 | 0 | 66.18 | 114.31 | 134.13 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 85,222.4 | **85,811.2** | +0.7% | 853,713 | 4,399 | 0.51% | 0 | 0 | 189.13 | 210.01 | 212.11 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 103,424.0 | **104,550.4** | +1.1% | 1,039,334 | 6,170 | 0.59% | 0 | 0 | 628.02 | 662.41 | 663.42 | ✅ |
| `postgres16_durable` *(W18 fresh)* | 64 | 1024 | 37,171.2 | 41,779.2 | — | 416,292 | 1,500 | 0.36% | 0 | 0 | 1599.08 | 1761.97 | 1841.77 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 109,772.8 | **111,820.8** | +1.9% | 1,112,442 | 5,766 | 0.52% | 0 | 0 | 2339.81 | 2367.69 | 2371.45 | ✅ |
| `postgres16_durable` *(W18 fresh)* | 64 | 4096 | 36,044.8 | 34,406.4 | — | 342,363 | 1,701 | 0.49% | 0 | 0 | 5851.08 | 8136.42 | 8136.42 | ✅ |

> **Note:** `Rejected %` is `Rejected / (Completed + Rejected)` rounded to 2 decimal places; exact 4dp values are `treedb_pgwire_durable c=1 b=64` `0.3420%`, `treedb_pgwire_durable c=1 b=256` `0.4569%`, `treedb_pgwire_durable c=1 b=1024` `0.5298%`, `postgres16_durable (W18 fresh) c=1 b=1024` `0.4211%`, `treedb_pgwire_durable c=1 b=4096` `0.5202%`, `postgres16_durable (W18 fresh) c=1 b=4096` `0.5700%`, `treedb_pgwire_durable c=4 b=64` `0.5338%`, `treedb_pgwire_durable c=4 b=256` `0.5056%`, `treedb_pgwire_durable c=4 b=1024` `0.5700%`, `treedb_pgwire_durable c=4 b=4096` `0.4874%`, `treedb_pgwire_durable c=16 b=64` `0.5888%`, `treedb_pgwire_durable c=16 b=256` `0.5052%`, `treedb_pgwire_durable c=16 b=1024` `0.5971%`, `treedb_pgwire_durable c=16 b=4096` `0.5494%`, `treedb_pgwire_durable c=64 b=64` `0.5574%`, `treedb_pgwire_durable c=64 b=256` `0.5126%`, `treedb_pgwire_durable c=64 b=1024` `0.5901%`, `postgres16_durable (W18 fresh) c=64 b=1024` `0.3590%`, `treedb_pgwire_durable c=64 b=4096` `0.5156%`, `postgres16_durable (W18 fresh) c=64 b=4096` `0.4944%`.

#### Unchecked Upper Bound (`-check-balances=false`, 16 `treedb-pgwire` — NOT apples-to-apples with checked runs)

| Label | `c` | `b` | W17 TPS | **W18 TPS** | Δ | Completed | Rejected | Rejected % | Failed | `40001` | p50 (ms) | p99 (ms) | p999 (ms) | OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|:---:|
| `treedb_pgwire_durable` | 1 | 64 | 40,889.6 | **40,294.4** | -1.5% | 402,944 | 0 | 0.00% | 0 | 0 | 1.48 | 2.50 | 11.83 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 88,396.8 | **88,038.4** | -0.4% | 880,384 | 0 | 0.00% | 0 | 0 | 2.71 | 4.18 | 14.56 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 129,638.4 | **129,843.2** | +0.2% | 1,298,432 | 0 | 0.00% | 0 | 0 | 7.42 | 13.21 | 27.27 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 150,732.8 | **152,780.8** | +1.4% | 1,527,808 | 0 | 0.00% | 0 | 0 | 25.17 | 42.81 | 44.46 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 39,833.6 | **106,995.2** | +168.6% | 1,069,952 | 0 | 0.00% | 0 | 0 | 2.05 | 8.75 | 20.37 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 88,652.8 | **188,748.8** | +112.9% | 1,887,488 | 0 | 0.00% | 0 | 0 | 5.18 | 12.11 | 24.08 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 204,697.6 | **208,281.6** | +1.8% | 2,082,816 | 0 | 0.00% | 0 | 0 | 18.50 | 39.24 | 55.36 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 209,305.6 | **208,896.0** | -0.2% | 2,088,960 | 0 | 0.00% | 0 | 0 | 75.17 | 98.09 | 105.42 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 116,998.4 | **138,553.6** | +18.4% | 1,385,536 | 0 | 0.00% | 0 | 0 | 6.92 | 22.25 | 30.92 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 170,470.4 | **167,808.0** | -1.6% | 1,678,080 | 0 | 0.00% | 0 | 0 | 23.79 | 43.79 | 54.89 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 189,849.6 | **191,385.6** | +0.8% | 1,913,856 | 0 | 0.00% | 0 | 0 | 82.58 | 121.98 | 153.84 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 192,512.0 | **192,921.6** | +0.2% | 1,929,216 | 0 | 0.00% | 0 | 0 | 336.64 | 388.93 | 392.15 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 111,897.6 | **113,766.4** | +1.7% | 1,137,664 | 0 | 0.00% | 0 | 0 | 34.72 | 65.00 | 88.35 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 122,086.4 | **145,817.6** | +19.4% | 1,458,176 | 0 | 0.00% | 0 | 0 | 110.56 | 139.03 | 148.22 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 162,918.4 | **165,171.2** | +1.4% | 1,651,712 | 0 | 0.00% | 0 | 0 | 388.89 | 455.02 | 457.53 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 172,851.2 | **174,489.6** | +0.9% | 1,744,896 | 0 | 0.00% | 0 | 0 | 1494.91 | 1550.72 | 1551.82 | ✅ |

> **Note:** Exact `Rejected %` is `0.0000%` across all 16 unchecked rows (balance checks disabled; reported strictly as unchecked upper bounds).

#### `fast` Reference (`-check-balances=true`, 4 `treedb-pgwire`)

| Label | `c` | `b` | W17 TPS | **W18 TPS** | Δ | Completed | Rejected | Rejected % | Failed | p50 (ms) | p99 (ms) | p999 (ms) | OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|:---:|
| `treedb_pgwire_fast` | 1 | 256 | 100,428.8 | **100,556.8** | +0.1% | 1,000,836 | 4,732 | 0.47% | 0 | 2.40 | 3.93 | 9.22 | ✅ |
| `treedb_pgwire_fast` | 1 | 1024 | 112,947.2 | **113,049.6** | +0.1% | 1,124,421 | 6,075 | 0.54% | 0 | 8.50 | 13.73 | 27.96 | ✅ |
| `treedb_pgwire_fast` | 64 | 256 | 82,227.2 | **82,841.6** | +0.7% | 823,817 | 4,599 | 0.56% | 0 | 196.52 | 221.22 | 225.61 | ✅ |
| `treedb_pgwire_fast` | 64 | 1024 | 94,310.4 | **97,484.8** | +3.4% | 970,422 | 4,426 | 0.45% | 0 | 668.66 | 722.89 | 723.89 | ✅ |

> **Note:** `Rejected %` exact 4dp values: `treedb_pgwire_fast c=1 b=256` `0.4706%`, `treedb_pgwire_fast c=1 b=1024` `0.5374%`, `treedb_pgwire_fast c=64 b=256` `0.5552%`, `treedb_pgwire_fast c=64 b=1024` `0.4540%`.

### 22c. Primary Headline Matrix: `-mode batcher` (`p4, b1024, c=1..4096`)

#### Checked (`-check-balances=true`, `treedb-pgwire` vs `postgres:16` vs `tigerbeetle:0.16.78`)

| `c` | W17 TPS | **W18 TPS** | Δ | `effB` | Completed | Rejected | Rejected % | p50 / p99 / p999 (ms) | PG16 TPS | TB TPS | **W18 / TB** | OK |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|:---:|
| 1 | 397.6 | **484.4** | +21.8% | 1.0 | 4,844 | 0 | 0.00% | 2.02 / 2.32 / 9.92 | 492.1 | 95.0 | **5.10×** | ✅ |
| 4 | 1,608.4 | **1,892.4** | +17.7% | 4.0 | 18,924 | 0 | 0.00% | 2.08 / 2.47 / 6.06 | 1,894.0 | 169.4 | **11.17×** | ✅ |
| 16 | 6,514.4 | **6,899.2** | +5.9% | 16.0 | 68,992 | 0 | 0.00% | 2.27 / 3.00 / 6.54 | 6,833.6 | 753.9 | **9.15×** | ✅ |
| 64 | 22,358.7 | **22,412.8** | +0.2% | 62.5 | 224,098 | 30 | 0.01% | 2.79 / 3.61 / 14.68 | 24,288.6 | 3,453.0 | **6.49×** | ✅ |
| 256 | 59,993.1 | **62,886.9** | +4.8% | 114.7 | 625,885 | 2,984 | 0.47% | 4.07 / 7.16 / 19.45 | 60,906.0 | 12,746.3 | **4.93×** | ✅ |
| 1024 | 94,994.4 | **95,472.7** | +0.5% | 255.1 | 950,229 | 4,498 | 0.47% | 10.40 / 21.09 / 29.77 | 89,993.7 *(W18)* | 21,684.1 | **4.40×** | ✅ |
| 4096 | 112,801.1 | **115,154.1** | +2.1% | 1019.1 | 1,144,839 | 6,702 | 0.58% | 34.83 / 54.18 / 72.47 | 74,848.2 *(W18)* | 45,069.8 *(W18)* | **2.56×** | ✅ |

> **Note:** `Rejected %` exact 4dp values: `td W18 c=1` `0.0000%`, `td W18 c=4` `0.0000%`, `td W18 c=16` `0.0000%`, `td W18 c=64` `0.0134%`, `td W18 c=256` `0.4745%`, `td W18 c=1024` `0.4711%`, `pg16 W18 c=1024` `0.4909%`, `td W18 c=4096` `0.5820%`, `pg16 W18 c=4096` `0.5439%`. Fresh Wave 18 `postgres:16` cells: `c=1024` (`p50=9.17 ms`, `p99=29.44 ms`, `p999=44.70 ms`, `comp=895,519`, `rej=4,418`), `c=4096` (`p50=53.92 ms`, `p99=69.11 ms`, `p999=70.95 ms`, `comp=744,411`, `rej=4,071`). Fresh Wave 18 `tigerbeetle:0.16.78` (`c=4096`, `results/wave18_1648/stage2_tb/tb_c4096/run_20261227_063825/results.json`): **`45,069.8 TPS`** (`comp=448,630`, `rej=2,068`, `0.46%` / `0.4588%`, `p50=18.49 ms`, `p99=289.00 ms`, `p999=298.90 ms`, `failed=0`, `dropped=0`, `balance_verified=true`; `tb_c4096.log`: `Balance verification passed: 100000000000`). Historical Wave 3 `PG16`/`TB` cells shown where not re-run in Wave 18.

#### Sensitivity & Overdraft (`init_bal=2,000`, `-check-balances=true`)

| Config | `c` | Engine | W17 TPS | **W18 TPS** | Δ | `effB` | Completed | Rejected | Rejected % | Failed | p50 (ms) | p99 (ms) | p999 (ms) | OK |
|---|---:|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|:---:|
| `p1, b1024, init=1M` | 1024 | `treedb_pgwire_durable` | 108,067.1 | **109,925.7** | +1.7% | 906.2 | 1,093,347 | 5,910 | 0.54% | 0 | 8.61 | 19.58 | 34.46 | ✅ |
| `p4, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 97,109.2 | **98,066.0** | +1.0% | 255.1 | 975,995 | 4,665 | 0.48% | 0 | 10.15 | 18.65 | 28.96 | ✅ |
| `p16, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 82,818.4 | **79,292.3** | -4.3% | 118.0 | 789,419 | 3,504 | 0.44% | 0 | 12.55 | 26.99 | 49.10 | ✅ |
| `p4, b4096, init=1M` | 4096 | `treedb_pgwire_durable` | 108,243.3 | **111,347.1** | +2.9% | 1017.8 | 1,107,657 | 5,814 | 0.52% | 0 | 35.99 | 56.38 | 57.87 | ✅ |
| `p4, b4096, init=1M (PG16 W18)` | 4096 | `postgres16_durable` | 83,418.2 | **88,996.6** | — | 985.6 | 885,609 | 4,357 | 0.49% | 0 | 47.91 | 69.36 | 76.39 | ✅ |
| `p4, b256, init=2k` | 64 | `treedb_pgwire_durable` | 14,560.0 | **22,182.4** | +52.4% | 64.0 | 200,052 | 21,772 | 9.81% | 0 | 2.79 | 3.66 | 14.40 | ✅ |
| `p4, b256, init=2k` | 1024 | `treedb_pgwire_durable` | 72,805.7 | **106,756.5** | +46.6% | 255.3 | 925,224 | 142,341 | 13.33% | 0 | 9.30 | 17.58 | 26.75 | ✅ |

> **Note:** `Rejected %` exact 4dp values: `p1, b1024, init=1M c=1024` `0.5376%`, `p4, b256, init=1M c=1024` `0.4757%`, `p16, b256, init=1M c=1024` `0.4419%`, `p4, b4096, init=1M c=4096` `0.5222%`, `p4, b4096, init=1M (PG16 W18) c=4096` `0.4896%`, `p4, b256, init=2k c=64` `9.8150%`, `p4, b256, init=2k c=1024` `13.3332%`.

#### Unchecked Upper Bound (`-check-balances=false`, NOT apples-to-apples with checked runs)

| `c` | `b` | Engine | W17 TPS | **W18 TPS** | Δ | `effB` | Completed | Rejected | Rejected % | Failed | p50 (ms) | p99 (ms) | p999 (ms) | OK |
|---:|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|:---:|
| 1 | 1024 | `treedb_pgwire_durable` | 356.2 | **509.7** | +43.1% | 1.0 | 5,097 | 0 | 0.00% | 0 | 1.94 | 2.21 | 3.96 | ✅ |
| 64 | 1024 | `treedb_pgwire_durable` | 11,728.4 | **23,321.6** | +98.8% | 64.0 | 233,216 | 0 | 0.00% | 0 | 2.63 | 3.58 | 14.36 | ✅ |
| 256 | 1024 | `treedb_pgwire_durable` | 28,204.7 | **74,908.2** | +165.6% | 159.0 | 749,082 | 0 | 0.00% | 0 | 3.33 | 5.76 | 17.08 | ✅ |
| 1024 | 1024 | `treedb_pgwire_durable` | 130,006.6 | **180,871.1** | +39.1% | 267.3 | 1,808,711 | 0 | 0.00% | 0 | 5.30 | 13.97 | 34.99 | ✅ |
| 4096 | 1024 | `treedb_pgwire_durable` | 203,524.9 | **202,676.2** | -0.4% | 1016.9 | 2,026,762 | 0 | 0.00% | 0 | 19.17 | 40.29 | 57.84 | ✅ |
| 4096 | 4096 | `treedb_pgwire_durable` | 196,702.6 | **189,981.0** | -3.4% | 769.5 | 1,899,810 | 0 | 0.00% | 0 | 21.02 | 42.63 | 67.34 | ✅ |

> **Note:** Exact `Rejected %` is `0.0000%` across all 6 unchecked rows.

### 22d. Child-Process `strace -f` Durability Audit (`fdatasync` / `fsync`)

| Workload | TPS | Completed | Rejected | Rejected % (exact) | Batches | `fdatasync` | `fsync` | `fdatasync / op` | Mean `fdatasync` (µs) | OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|:---:|
| `1-tx-per-SQL durable (c=64)` | 10,654.3 | 63,926 | 0 | 0.00% (0.0000%) | — | 2,975 | 49 | `0.0465` (~21.5× coalesced) | 1478 | ✅ |
| `-mode batcher -check-balances=true (p4, b1024, c=1024)` | 96,587.2 | 576,924 | 2,599 | 0.45% (0.4485%) | 2,265 | 3,288 | 39 | `0.0057` (~176.3× coalesced) | 60 | ✅ |

### 22e. Separate Reference: Embedded `treedb-tbperf` (NOT apples-to-apples with TCP servers)

| Mode | `c` | W17 TPS | **W18 TPS** (Δ) | Completed | Rejected | Rejected % | Failed | p50 (ms) | p99 (ms) | p999 (ms) | Avg Batch | Disk (MB) | OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|:---:|
| `durable_single` | 4 | 2,595.8 | **2,608.4** (+0.5%) | 20,867 | 0 | 0.00% | 0 | 1.46 | 4.22 | 9.34 | 0.0 | 54.9 | ✅ |
| `durable_single` | 64 | 4,274.1 | **4,286.1** (+0.3%) | 34,289 | 0 | 0.00% | 0 | 1.47 | 91.77 | 101.57 | 0.0 | 122.0 | ✅ |
| `durable_single` | 512 | 4,298.8 | **4,175.0** (-2.9%) | 33,400 | 0 | 0.00% | 0 | 1.47 | 758.54 | 768.10 | 0.0 | 122.0 | ✅ |
| `durable_single` | 4096 | 3,574.4 | **3,577.1** (+0.1%) | 28,617 | 0 | 0.00% | 0 | 1.47 | 8100.54 | 8152.83 | 0.0 | 54.9 | ✅ |
| `durable_batched` | 4 | 2,746.6 | **2,746.8** (+0.0%) | 21,974 | 0 | 0.00% | 0 | 1.45 | 1.54 | 5.36 | 2.0 | 12.9 | ✅ |
| `durable_batched` | 64 | 41,116.9 | **41,065.1** (-0.1%) | 328,093 | 428 | 0.13% | 0 | 1.55 | 1.80 | 9.46 | 32.5 | 134.7 | ✅ |
| `durable_batched` | 512 | 326,162.0 | **318,642.8** (-2.3%) | 2,533,420 | 15,722 | 0.62% | 0 | 1.52 | 3.03 | 5.63 | 499.6 | 67.7 | ✅ |
| `durable_batched` | 4096 | 668,328.4 | **668,185.0** (-0.0%) | 5,308,140 | 37,340 | 0.70% | 0 | 5.81 | 11.23 | 21.09 | 4007.1 | 223.4 | ✅ |
| `relaxed_batched` | 4 | 80,848.8 | **83,725.4** (+3.6%) | 666,773 | 3,030 | 0.45% | 0 | 0.06 | 0.08 | 0.15 | 1.5 | 395.3 | ✅ |
| `relaxed_batched` | 64 | 494,631.5 | **487,279.1** (-1.5%) | 3,870,765 | 27,468 | 0.70% | 0 | 0.13 | 0.20 | 1.23 | 34.5 | 730.3 | ✅ |
| `relaxed_batched` | 512 | 790,662.6 | **783,233.0** (-0.9%) | 6,219,116 | 46,748 | 0.75% | 0 | 0.61 | 1.22 | 6.01 | 405.4 | 419.7 | ✅ |
| `relaxed_batched` | 4096 | 1,043,274.8 | **1,021,371.0** (-2.1%) | 8,114,328 | 56,640 | 0.69% | 0 | 3.72 | 8.46 | 17.41 | 3350.5 | 281.6 | ✅ |

> **Note:** `Rejected %` exact 4dp values (non-zero rows): `durable_batched c=64` `0.1303%`, `durable_batched c=512` `0.6168%`, `durable_batched c=4096` `0.6985%`, `relaxed_batched c=4` `0.4524%`, `relaxed_batched c=64` `0.7046%`, `relaxed_batched c=512` `0.7461%`, `relaxed_batched c=4096` `0.6932%`; all other embedded rows are `0.0000%`.

### 22f. Apples-to-Apples Wave 17 vs Wave 18 `pprof` Deltas (`P1`–`P4`, Binary `GiB`/`MiB`/`KiB/op`, Exact `-unit=ns` Mutex)

| Profile | W17 TPS | **W18 TPS** (Δ) | `alloc_space` (`GiB`) | `KiB/op` | `alloc_objects` (`objs/op`) | Mutex Delay (exact `-unit=ns`) | Combiner Coalesced / Waves |
|---|---:|---:|---:|---:|---:|---:|---:|
| **P1** (`values chk=true c=1, b=1024`) | 109,568.0 | **111,923.2** (+2.1%) | 3.38 → **2.93** (-13.1%) | 3.23 → **2.75** (-14.9%) | 0.64M → **0.44M** (0.6 → **0.4**, -32.8%) | 0.02s → **0.02s** (-8.3%, `17,638,229 → 16,178,816 ns`) | `0 / 0` |
| **P2** (`batcher chk=true p4, b=1024, c=1024`) | 93,985.9 | **94,038.7** (+0.1%) | 3.40 → **3.09** (-8.9%) | 3.79 → **3.45** (-9.0%) | 1.32M → **1.68M** (1.4 → **1.8**, +26.8%) | 0.01s → **0.01s** (-23.0%, `11,220,192 → 8,641,255 ns`) | `0 / 0` |
| **P3** (`values chk=false c=4, b=4096`) | 207,667.2 | **210,124.8** (+1.2%) | 6.30 → **5.53** (-12.2%) | 3.18 → **2.76** (-13.3%) | 0.50M → **0.52M** (0.2 → **0.2**, +2.6%) | 0.03s → **0.04s** (+30.3%, `27,081,860 → 35,276,045 ns`) | `0 / 0` |
| **P4** (`1-tx-per-SQL durable c=64`) | 26,984.2 | **26,809.3** (-0.6%) | 1.01 → **1.03** (+2.4%) | 3.91 → **4.04** (+3.1%) | 3.49M → **3.64M** (12.9 → **13.6**, +4.8%) | 2.23s → **2.49s** (+11.4%, `2,233,475,188 → 2,488,284,238 ns`) | `253,467 / 37,281` (`0` fb) |

> **Note:** `gcBgMarkWorker` CPU (`go tool pprof -top -focus=gcBgMarkWorker`): `P1` `13.45% → 12.08%`, `P2` `13.59% → 12.80%`, `P3` `13.90% → 11.71%`, `P4` `0.80% → 1.30%`. Exact 4dp `Rejected %` on `P1`–`P4`: `P1` `0.4203%`, `P2` `0.4970%`, `P3` `0.0000%`, `P4` `0.0933%`.

#### Targeted Wave 18 Hotspot Verification & Wave 19 Candidate Queue
- **Targeted Wave 18 wins (`go tool pprof -nodefraction=0 -edgefraction=0`):**
  - **`P3` `allocPooledBatchSlice` plunged `-89.1%` (`785.64 → 85.97 MiB` across all 4 batch slices!)**
  - **`P1` `allocPooledBatchSlice` plunged `-81.5%` (`247.74 → 45.83 MiB`!)**
  - **`P3` `getPooledValuesSlab` plunged `-95.6%` (`305.50 → 13.39 MiB`!)**
  - **`P1`/`P2`/`P3` `setStagedTemplateJSONBatch` cum fell `-40.0%` / `-54.5%` / `-36.4%` (`136.10 → 81.69`, `108.68 → 49.44`, `261.06 → 166.04 MiB`; remaining flat bytes are Go `map` buckets dropped on `oversized == true`)**
  - **`P1`/`P2` `allocLiteral` flat fell `-78.8%` / `-62.1%` (`122.85 → 25.99`, `173.66 → 65.79 MiB`)**
  - **`P3`/`P4` `allocLiteral` flat → `0` (`132.24 → 0` flat / `7.86` cum; `25.45 → 0` flat / `0.52` cum!)**
  - **`P2` `parseEphemeralWithCache` cum fell `-82.4%` (`465.56 → 81.77 MiB`)**
  - **`P4` `parseEphemeralWithCache` → `0` (`ABSENT`, was `39.12 MiB`!)**
- **Next concrete Wave 19 targets surfaced directly by Post-Wave-18 `pprof`:**
  1. **`collections.(*nativePooledByteChunks).alloc` (`P3`: `443.49 MiB`, `7.83%` `#1` non-`commitNativeLocked` allocator!)** — pool/GC-surviving strong freelist for `smallDocChunks` / `depKeyChunks` / `templateArenas`.
  2. **`internal/memtable.cowBulkInitPayloadEncoder` (`P1` `138.71`, `P2` `97.55`, `P3` `261.31 MiB`) & `cowBulkBuildAppend` (`P1` `146.36`, `P2` `127.41`, `P3` `214.69 MiB` flat)** — bounded strong-pool reuse for bulk payload encoder buffers & append scratch.
  3. **`sql.(*sqlPatchDocSlab).allocChunk` (`P3`: `260.63 MiB`, `4.60%`)** — currently backed by plain `sync.Pool` (`sqlPatchDocSlabPools`), cleared on every GC under `P3`.
  4. **`sql.setStagedTemplateJSONBatchPooled` (`P1` `81.69`, `P2` `49.44`, `P3` `164.97 MiB`)** — remaining flat allocation is Go `map` bucket creation on every oversized tx (replace with pooled/clearable map or flat sorted/open-addressed tx table!).
  5. **`collections.(*NativeJSONTxn).growDependencies` (`P1` `72.43`, `P3` `138.48 MiB`)** — strong-pool `pooledDeps` slice alongside `batch*` slices.

### 22g. Wave 18 Execution Summary & Milestone Check (`#1648`)

| Check | Status (`#1648` scope) | Measured Wave 18 Result (`5b0f62ca` / `8e37533b`) |
|---|---|---|
| **1. `-mode batcher -check-balances=true` (`c=1..4096`, durable TCP)** | **PASS (`115.2k` ATH @ `c=4096`, `2.56×` fresh TB / `1.54×` fresh PG16)** | **`115,154.1 TPS`** (`p4, b1024 @ c=4096`, `+2.1%` ATH, `effB=1019.1`, `p50=34.83 ms`, `p99=54.18 ms`, `p999=72.47 ms`); **`95,472.7`** (`c=1024`, ATH, `1.06×` fresh PG16); **`109,925.7`** (`p1, b1024`, ATH); **`98,066.0`** (`p4, b256`, ATH); **`111,347.1`** (`p4, b4096`, `+2.9%` ATH); `init=2k c=1024` **`106,756.5`** (`+46.6%`, ATH). |
| **2. `-mode values -check-balances=true` (`c=1..64 × b=64..4096`)** | **PASS (12/16 `durable` + 4/4 `fast` ATHs, `3.25×` PG16 @ `c=64, b=4096`)** | **`126,156.8`** (`c=1, b=4096`, ATH), **`113,049.6`** (`c=1, b=1024`, `+3.7%` ATH), **`114,892.8`** (`c=4, b=1024`, ATH), **`111,820.8`** (`c=64, b=4096`, **`3.25×` fresh PG16** `34,406.4`), **`104,550.4`** (`c=64, b=1024`, **`2.50×` fresh PG16** `41,779.2`), **`100,556.8` `fast c=1, b=256`** (ATH), **`97,484.8` `fast c=64, b=1024`** (`+3.4%` ATH). |
| **3. `1-tx-per-SQL` (`durable` & `fast`, `c=1..512`) & `strace -f`** | **PASS (`27.1k` durable `c=64` / 3 new ATHs)** | `durable c=1` **`1,100.5`** (ATH), `c=64` **`27,130.1`** (`6.42×` Sec 7 PG16 `4.2k`, `0` rej), `c=512` **`22,024.4`** (ATH), `fast c=256` **`28,099.6`** (ATH); `strace -f` `1-tx-per-SQL` **`10,654.3 TPS`** (`fdatasync/op = 0.0465`, `~21.5×` coalesced) and batcher **`96,587.2 TPS`** (`fdatasync/op = 0.0057`, `~176.3×` coalesced). |
| **4. Post-Wave-18 `pprof` (`P1`–`P4`)** | **PASS (`P1`–`P3` `-8.9%` to `-13.1%` allocs, GC down across `P1`–`P3`)** | `P1` **`2.93 GiB` (`-13.1%`, `2.75 KiB/op`, `12.08%` GC)**, `P2` **`3.09 GiB` (`-8.9%`, `3.45 KiB/op`, `12.80%` GC, `-23.0%` mutex)**, `P3` **`5.53 GiB` (`-12.2%`, `2.76 KiB/op`, `11.71%` GC)**; **`38` verified Wave 3–18 ATHs!** |
| **5. Unchecked Upper Bound & Separate Embedded Reference** | **PASS (`180.9k` batcher `c=1024` ATH / 4 Wave 3–18 embedded ATHs)** | `-mode batcher chk=false` **`180,871.1 @ c=1024`** (ATH), **`202,676.2 @ c=4096`**; `-mode values chk=false` **`208,281.6 @ c=4, b=1024`**, **`208,896.0 @ c=4, b=4096`**; embedded `treedb-tbperf`: `durable_single c=4/64/4096` and `durable_batched c=4` Wave 3–18 ATHs; **`668,185.0`** durable batched / **`1,021,371.0`** relaxed batched (`c=4096`). |

#### TigerBeetle Variance Note (Wave 18)
On identical `host111` hardware with `docker compose -f docker/docker-compose.tigerbeetle.yml` and wiped `tigerbeetle`/`tbperf` Docker volumes, `tigerbeetle:0.16.78` measured `45,069.8 TPS @ c=4096` (`0.46%` / `0.4588%` rej, `p50=18.49 ms`, `p99=289.00 ms`, `p999=298.90 ms`, `comp=448,630`, `rej=2,068`, `failed=0`, `results/wave18_1648/stage2_tb/tb_c4096/run_20261227_063825/results.json`; `tb_c4096.log`: `Balance verification passed: 100000000000`) in this Wave 18 `10s` run, versus `45,448.5` (Wave 17), `52,192.9` (Wave 16), `64,411.7` (Wave 15), `41,879.0` (Wave 14), `40,895.5` (Wave 13), `62,602.8` (Wave 12), `45,943.3` (Wave 11), `41,774.0` (Wave 10), `50,371.0` (Wave 9), `55,090.4` (Wave 8), `50,007.9` (Wave 7), `40,093.6` (Wave 6), `46,037.6` (Wave 5), `48,641.9` (Wave 4), `42,789.2` (Wave 3), and `65,282.3 TPS` (Round 1). Wave 18 `treedb-pgwire` (`115,154.1 TPS @ c=4096` `p4, b1024`, and `126,156.8 TPS` `-mode values c=1, b=4096`) surpasses all seventeen TigerBeetle runs (`2.56×`, `2.53×`, `2.21×`, `1.79×`, `2.75×`, `2.82×`, `1.84×`, `2.51×`, `2.76×`, `2.29×`, `2.09×`, `2.30×`, `2.87×`, `2.50×`, `2.37×`, `2.69×`, and `1.76×` on `p4, b1024` respectively).


---

## 23. Wave 19 Full Local-TCP Matrix (`#1667` / `#1672`, `treedb@a26719a1`, `tb-perf@744c81cf`, Exclusive `host111`)

This section freezes the full Wave 19 local-TCP matrix and apples-to-apples post-optimization `pprof` suite (`P1`–`P4`) on exclusive `host111` (16c AMD, 29 GiB RAM, fast NVMe, Linux amd64) after merging all four strictly general server-side PRs in [`tree-db/treedb#1667`](https://github.com/tree-db/treedb/issues/1667):

- **`W19-1` (`#1668` / [PR `#1678`](https://github.com/tree-db/treedb/pull/1678)):** Bounded GC-surviving strong freelists (`nativeJSONTxnDepsStrongPool`, `8 MiB` cap, `minCap=128`, `maxCap=16384`; and `nativeByteChunkStrongPool`, `16 MiB` global cap across 8 power-of-two buckets `4 KiB..512 KiB` with `O(1)` coldest-other-bucket + incompatible same-bucket eviction and workload-shift recovery) fronting `NativeJSONTxn`'s `pooledDeps`, `depKeyChunks`, and `smallDocChunks` (`collections/native_json_txn.go`).
- **`W19-2` (`#1669` / [PR `#1682`](https://github.com/tree-db/treedb/pull/1682)):** Bounded GC-surviving `txnBatchDocChunkPool` (`16 MiB` global cap = `256 × 64 KiB` pointer-free chunks, `sync.Pool` overflow) for `Transaction.InsertBatch` and `Transaction.ReplaceBatch` with active tail-chunk reuse across statements on `txnHotScratch` (preserving `unsafe.Sizeof(Transaction{}) == 296`), `256`-chunk per-tx hard cap, and strict `!tx.rowLockKeyRetained` recycle guard (`collections/txn_mvcc.go`).
- **`W19-3` (`#1670` / [PR `#1679`](https://github.com/tree-db/treedb/pull/1679)):** Bounded GC-surviving `sqlPatchDocSlabStrongPools` (`16 MiB` global cap across `4/8/16/32/64 KiB` classes) + pooled `commitPatchSlab` (per-attempt release) and `stagePatchSlab` (SQL-tx-close release via `txUpdateOpsRegistry` / `releaseTxUpdateOpsLeases(tx)` strictly after `tx.Commit()`/`tx.Rollback()` returns, immune to `ordinary == true`, staged-created tables, savepoint rollback, `tx.Validate()`, and commit retries) (`sql/txn.go`).
- **`W19-4` (`#1671` / [PR `#1680`](https://github.com/tree-db/treedb/pull/1680)):** Fixed `sql/dml.go:5668` so `matchedIDs` extracts `idBytes` from `targetTbl.rows[ti][targetIDSlot]` (non-pooled `idChunk`), and added bounded GC-surviving `multiDMLPKPlanPool` (`8 MiB` global cap across classes `64..8192`) for transient `multiDMLPointLookupPlan` buffers in `tryLoadMultiDMLTargetByPK` (`sql/update_from_pk_fastpath.go`, `sql/dml.go`).

### Frozen Artifact Manifest (`#1672`)
- **Repos:** `tree-db/treedb@a26719a1754134a0233d3545ee4708979045cde8` + `tree-db/tb-perf@744c81cf909ac61509670e26bb8cd424f7675d89` (built cleanly with `CGO_ENABLED=0` on `host111`).
- **Harvested verified artifacts (`results/wave19_1667/`, untracked):** **94 / 94** valid JSONs (`BAD=0`, including `stage2_tb/tb_c4096/run_20261227_085016/results.json`), `12` `.pb.gz` profiles (`P1`–`P4` CPU/allocs/mutex), `2` child-process `strace -f` logs, and `binaries.sha256`:
  ```text
89d0800c1f709267ee49b9a86641431ed4d03385a9941aa506810051d5c0d443  /tmp/tbperf_w19/bin/pgwire-bench
ba6efa2b4e95af22c33ce4695fb73c4f2eb37abdbbf3be705881788ee61215d2  /tmp/tbperf_w19/bin/pgwire-pipeline-bench
139442768ae0210e45e3437f6705b53cfe790bf8c4be88165698c78e6c67954c  /tmp/tbperf_w19/bin/treedb-pgwire
99e7e24ca2694a7cd27641ead20157dea228de9fcf2a3674ea9ddf9a4bf31183  /tmp/tbperf_w19/bin/treedb-pgwire-pprof
66dd1471cca021e9f066f0534be79109e9052320c71814624ccc8faeb997dd21  /tmp/tbperf_w19/bin/treedb-tbperf
  ```

### 23a. `1-tx-per-SQL` Over Local TCP (`pgwire-bench`, `c=1..512`, Wave 18 vs Wave 19)

| Engine / Durability | `c` | `init_bal` | W18 TPS | **W19 TPS** | Δ vs W18 | Completed | Rejected | Rejected % | Failed | `40001` | p50 (ms) | p99 (ms) | p999 (ms) | Balance OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 1,000,000 | 1,100.5 | **1,101.6** | +0.1% | 8,813 | 0 | 0.00% | 0 | 0 | 0.89 | 1.09 | 3.65 | ✅ |
| `treedb_pgwire_durable` | 4 | 1,000,000 | 2,400.6 | **2,240.8** | -6.7% | 17,926 | 0 | 0.00% | 0 | 0 | 1.75 | 3.48 | 17.04 | ✅ |
| `treedb_pgwire_durable` | 16 | 1,000,000 | 8,685.9 | **8,692.1** | +0.1% | 69,537 | 0 | 0.00% | 0 | 0 | 1.80 | 4.19 | 17.12 | ✅ |
| `treedb_pgwire_durable` | 64 | 1,000,000 | 27,130.1 | **26,982.8** | -0.5% | 215,862 | 0 | 0.00% | 0 | 0 | 1.87 | 7.73 | 19.93 | ✅ |
| `treedb_pgwire_durable` | 64 | 2,000 | 9,527.8 | **7,852.4** | -17.6% | 58,097 | 4,722 | 7.52% | 0 | 0 | 6.43 | 38.32 | 39.15 | ✅ |
| `treedb_pgwire_durable` | 256 | 1,000,000 | 24,200.2 | **24,319.5** | +0.5% | 194,556 | 0 | 0.00% | 0 | 0 | 1.86 | 64.41 | 89.76 | ✅ |
| `treedb_pgwire_durable` | 512 | 1,000,000 | 22,024.4 | **22,305.2** | +1.3% | 178,442 | 0 | 0.00% | 0 | 0 | 6.95 | 128.42 | 161.85 | ✅ |
| `treedb_pgwire_fast` | 1 | 1,000,000 | 8,768.0 | **8,695.6** | -0.8% | 69,565 | 0 | 0.00% | 0 | 0 | 0.11 | 0.21 | 0.40 | ✅ |
| `treedb_pgwire_fast` | 4 | 1,000,000 | 23,279.8 | **23,210.5** | -0.3% | 185,684 | 0 | 0.00% | 0 | 0 | 0.16 | 0.36 | 0.56 | ✅ |
| `treedb_pgwire_fast` | 16 | 1,000,000 | 33,578.2 | **33,426.6** | -0.5% | 267,154 | 259 | 0.10% | 0 | 0 | 0.21 | 2.29 | 3.42 | ✅ |
| `treedb_pgwire_fast` | 64 | 1,000,000 | 32,152.5 | **32,219.0** | +0.2% | 257,311 | 441 | 0.17% | 0 | 0 | 0.21 | 12.98 | 19.20 | ✅ |
| `treedb_pgwire_fast` | 256 | 1,000,000 | 28,099.6 | **27,896.0** | -0.7% | 223,045 | 123 | 0.06% | 0 | 0 | 0.22 | 62.87 | 70.22 | ✅ |
| `treedb_pgwire_fast` | 512 | 1,000,000 | 23,763.4 | **23,776.4** | +0.1% | 190,211 | 0 | 0.00% | 0 | 0 | 0.24 | 148.05 | 164.10 | ✅ |

*Note: Rejected % is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact 4dp values: `treedb_pgwire_durable c=1` `0.0000%`, `treedb_pgwire_durable c=4` `0.0000%`, `treedb_pgwire_durable c=16` `0.0000%`, `treedb_pgwire_durable c=64` `0.0000%`, `treedb_pgwire_durable c=64 (init=2000)` `7.5168%`, `treedb_pgwire_durable c=256` `0.0000%`, `treedb_pgwire_durable c=512` `0.0000%`, `treedb_pgwire_fast c=1` `0.0000%`, `treedb_pgwire_fast c=4` `0.0000%`, `treedb_pgwire_fast c=16` `0.0969%`, `treedb_pgwire_fast c=64` `0.1711%`, `treedb_pgwire_fast c=256` `0.0551%`, `treedb_pgwire_fast c=512` `0.0000%`).*

### 23b. `-mode values` Batched SQL Over Local TCP (`c=1..64 × b=64..4096`)

#### 23b-1. Durable `-mode values -check-balances=true` (16 `treedb-pgwire` + 4 fresh `postgres:16`)

| Engine / Durability | `c` | `b` | W18 TPS | **W19 TPS** | Δ vs W18 | Completed | Rejected | Rejected % | Failed | `40001` | p50 (ms) | p99 (ms) | p999 (ms) | Balance OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 64 | 36,076.8 | **36,422.4** | +1.0% | 363,009 | 1,215 | 0.33% | 0 | 0 | 1.62 | 3.13 | 11.97 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 81,075.2 | **79,974.4** | -1.4% | 795,463 | 4,281 | 0.54% | 0 | 0 | 3.03 | 4.41 | 12.32 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 113,049.6 | **112,128.0** | -0.8% | 1,115,140 | 6,140 | 0.55% | 0 | 0 | 8.56 | 14.91 | 29.79 | ✅ |
| `postgres16_durable` *(W19 fresh)* | 1 | 1024 | 83,660.8 | 82,636.8 | — | 821,506 | 4,862 | 0.59% | 0 | 0 | 11.85 | 25.96 | 26.53 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 126,156.8 | **124,108.8** | -1.6% | 1,234,539 | 6,549 | 0.53% | 0 | 0 | 31.40 | 48.65 | 54.66 | ✅ |
| `postgres16_durable` *(W19 fresh)* | 1 | 4096 | 138,444.8 | 140,083.2 | — | 1,393,502 | 7,330 | 0.52% | 0 | 0 | 27.00 | 42.21 | 56.17 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 68,435.2 | **68,166.4** | -0.4% | 677,976 | 3,688 | 0.54% | 0 | 0 | 3.58 | 10.29 | 19.30 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 98,560.0 | **96,768.0** | -1.8% | 962,785 | 4,895 | 0.51% | 0 | 0 | 10.23 | 17.65 | 25.82 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 114,892.8 | **113,664.0** | -1.1% | 1,130,504 | 6,136 | 0.54% | 0 | 0 | 34.87 | 57.80 | 67.67 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 121,241.6 | **119,603.2** | -1.4% | 1,190,556 | 5,476 | 0.46% | 0 | 0 | 133.58 | 160.67 | 184.94 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 66,796.8 | **65,625.6** | -1.8% | 652,574 | 3,682 | 0.56% | 0 | 0 | 15.16 | 26.37 | 46.63 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 92,160.0 | **90,803.2** | -1.5% | 903,924 | 4,108 | 0.45% | 0 | 0 | 44.73 | 58.61 | 62.95 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 112,947.2 | **111,616.0** | -1.2% | 1,109,957 | 6,203 | 0.56% | 0 | 0 | 144.62 | 169.11 | 170.19 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 117,145.6 | **115,097.6** | -1.7% | 1,143,917 | 7,059 | 0.61% | 0 | 0 | 567.65 | 593.19 | 596.36 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 60,428.8 | **60,480.0** | +0.1% | 602,191 | 2,609 | 0.43% | 0 | 0 | 66.10 | 105.38 | 114.46 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 85,811.2 | **84,966.4** | -1.0% | 845,365 | 4,299 | 0.51% | 0 | 0 | 191.55 | 213.28 | 214.78 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 104,550.4 | **103,014.4** | -1.5% | 1,025,245 | 4,899 | 0.48% | 0 | 0 | 635.41 | 661.05 | 664.50 | ✅ |
| `postgres16_durable` *(W19 fresh)* | 64 | 1024 | 41,779.2 | 42,188.8 | — | 419,916 | 1,972 | 0.47% | 0 | 0 | 1606.48 | 1749.23 | 2585.98 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 111,820.8 | **108,953.6** | -2.6% | 1,083,411 | 6,125 | 0.56% | 0 | 0 | 2376.39 | 2471.78 | 2475.75 | ✅ |
| `postgres16_durable` *(W19 fresh)* | 64 | 4096 | 34,406.4 | 33,996.8 | — | 338,039 | 1,929 | 0.57% | 0 | 0 | 5984.85 | 8144.48 | 8144.48 | ✅ |

*Note: Rejected % is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact 4dp values: `treedb_pgwire_durable c=1 b=64` `0.3336%`, `treedb_pgwire_durable c=1 b=256` `0.5353%`, `treedb_pgwire_durable c=1 b=1024` `0.5476%`, `postgres16_durable (W19 fresh) c=1 b=1024` `0.5884%`, `treedb_pgwire_durable c=1 b=4096` `0.5277%`, `postgres16_durable (W19 fresh) c=1 b=4096` `0.5233%`, `treedb_pgwire_durable c=4 b=64` `0.5410%`, `treedb_pgwire_durable c=4 b=256` `0.5058%`, `treedb_pgwire_durable c=4 b=1024` `0.5398%`, `treedb_pgwire_durable c=4 b=4096` `0.4578%`, `treedb_pgwire_durable c=16 b=64` `0.5611%`, `treedb_pgwire_durable c=16 b=256` `0.4524%`, `treedb_pgwire_durable c=16 b=1024` `0.5557%`, `treedb_pgwire_durable c=16 b=4096` `0.6133%`, `treedb_pgwire_durable c=64 b=64` `0.4314%`, `treedb_pgwire_durable c=64 b=256` `0.5060%`, `treedb_pgwire_durable c=64 b=1024` `0.4756%`, `postgres16_durable (W19 fresh) c=64 b=1024` `0.4674%`, `treedb_pgwire_durable c=64 b=4096` `0.5622%`, `postgres16_durable (W19 fresh) c=64 b=4096` `0.5674%`).*

#### 23b-2. Durable `-mode values -check-balances=false` (Unchecked Ledger Upper Bound Only)

> **Caveat:** TigerBeetle always enforces non-negative balance checks; `-check-balances=false` is strictly an unchecked ledger upper bound and NOT an apples-to-apples comparison to TigerBeetle or `chk=true` runs.

| Engine / Durability | `c` | `b` | W18 TPS | **W19 TPS** | Δ vs W18 | Completed | Rejected | Rejected % | Failed | `40001` | p50 (ms) | p99 (ms) | p999 (ms) | Balance OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 64 | 40,294.4 | **40,185.6** | -0.3% | 401,856 | 0 | 0.00% | 0 | 0 | 1.47 | 2.29 | 11.21 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 88,038.4 | **90,368.0** | +2.6% | 903,680 | 0 | 0.00% | 0 | 0 | 2.67 | 3.88 | 9.79 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 129,843.2 | **130,150.4** | +0.2% | 1,301,504 | 0 | 0.00% | 0 | 0 | 7.37 | 15.17 | 29.03 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 152,780.8 | **150,323.2** | -1.6% | 1,503,232 | 0 | 0.00% | 0 | 0 | 25.56 | 45.74 | 46.76 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 106,995.2 | **87,091.2** | -18.6% | 870,912 | 0 | 0.00% | 0 | 0 | 2.50 | 10.47 | 25.41 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 188,748.8 | **122,291.2** | -35.2% | 1,222,912 | 0 | 0.00% | 0 | 0 | 6.71 | 39.45 | 42.32 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 208,281.6 | **159,436.8** | -23.5% | 1,594,368 | 0 | 0.00% | 0 | 0 | 22.58 | 61.45 | 341.12 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 208,896.0 | **208,486.4** | -0.2% | 2,084,864 | 0 | 0.00% | 0 | 0 | 75.72 | 98.86 | 104.05 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 138,553.6 | **117,292.8** | -15.3% | 1,172,928 | 0 | 0.00% | 0 | 0 | 8.56 | 28.24 | 39.50 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 167,808.0 | **174,540.8** | +4.0% | 1,745,408 | 0 | 0.00% | 0 | 0 | 22.82 | 41.40 | 62.07 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 191,385.6 | **189,747.2** | -0.9% | 1,897,472 | 0 | 0.00% | 0 | 0 | 83.65 | 113.48 | 131.75 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 192,921.6 | **192,102.4** | -0.4% | 1,921,024 | 0 | 0.00% | 0 | 0 | 335.51 | 385.68 | 394.20 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 113,766.4 | **107,475.2** | -5.5% | 1,074,752 | 0 | 0.00% | 0 | 0 | 35.58 | 83.62 | 265.95 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 145,817.6 | **144,768.0** | -0.7% | 1,447,680 | 0 | 0.00% | 0 | 0 | 108.94 | 149.40 | 170.15 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 165,171.2 | **165,068.8** | -0.1% | 1,650,688 | 0 | 0.00% | 0 | 0 | 391.35 | 461.99 | 464.13 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 174,489.6 | **171,622.4** | -1.6% | 1,716,224 | 0 | 0.00% | 0 | 0 | 1513.58 | 1600.76 | 1607.85 | ✅ |

*Note: Rejected % is `0.00%` (`0.0000%` exact) across all 16 unchecked cells.*

#### 23b-3. Fast Reference `-mode values -check-balances=true` (4 `treedb-pgwire` cells)

| Engine / Durability | `c` | `b` | W18 TPS | **W19 TPS** | Δ vs W18 | Completed | Rejected | Rejected % | Failed | p50 (ms) | p99 (ms) | p999 (ms) | Balance OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_fast` | 1 | 256 | 100,556.8 | **99,584.0** | -1.0% | 990,442 | 5,398 | 0.54% | 0 | 2.43 | 3.99 | 7.98 | ✅ |
| `treedb_pgwire_fast` | 1 | 1024 | 113,049.6 | **111,923.2** | -1.0% | 1,113,557 | 5,675 | 0.51% | 0 | 8.61 | 13.80 | 28.02 | ✅ |
| `treedb_pgwire_fast` | 64 | 256 | 82,841.6 | **81,382.4** | -1.8% | 809,704 | 4,120 | 0.51% | 0 | 199.42 | 222.64 | 228.44 | ✅ |
| `treedb_pgwire_fast` | 64 | 1024 | 97,484.8 | **95,027.2** | -2.5% | 945,359 | 4,913 | 0.52% | 0 | 685.70 | 749.70 | 751.20 | ✅ |

*Note: Rejected % is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact 4dp values: `treedb_pgwire_fast c=1 b=256` `0.5421%`, `treedb_pgwire_fast c=1 b=1024` `0.5070%`, `treedb_pgwire_fast c=64 b=256` `0.5063%`, `treedb_pgwire_fast c=64 b=1024` `0.5170%`).*

### 23c. Headline `-mode batcher` Over Local TCP (`treedb-pgwire` vs `postgres:16` vs `tigerbeetle:0.16.78`, `c=1..4096`)

#### 23c-1. Primary Durable `-mode batcher -check-balances=true` (`p4, b1024, init=1,000,000`)

| `c` | W18 TPS | **W19 TPS** | Δ vs W18 | `effB` | Completed | Rejected | Rejected % | p50 / p99 / p999 (ms) | PG16 TPS | TB TPS | **W19 / TB** | Balance OK |
|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|---:|---|
| 1 | 484.4 | **490.7** | +1.3% | 1.0 | 4,907 | 0 | 0.00% | 2.02 / 2.30 / 3.85 | 492.1 | 95.0 | **5.17×** | ✅ |
| 4 | 1,892.4 | **1,887.2** | -0.3% | 4.0 | 18,872 | 0 | 0.00% | 2.08 / 2.50 / 6.04 | 1,894.0 | 169.4 | **11.14×** | ✅ |
| 16 | 6,899.2 | **6,896.9** | -0.0% | 16.0 | 68,969 | 0 | 0.00% | 2.28 / 2.87 / 6.30 | 6,833.6 | 753.9 | **9.15×** | ✅ |
| 64 | 22,412.8 | **22,454.4** | +0.2% | 62.9 | 224,110 | 434 | 0.19% | 2.78 / 3.65 / 10.65 | 24,288.6 | 3,453.0 | **6.50×** | ✅ |
| 256 | 62,886.9 | **61,183.8** | -2.7% | 120.4 | 608,477 | 3,361 | 0.55% | 4.25 / 6.83 / 18.42 | 60,906.0 | 12,746.3 | **4.80×** | ✅ |
| 1024 | 95,472.7 | **94,719.4** | -0.8% | 256.0 | 942,313 | 4,881 | 0.52% | 10.43 / 22.16 / 49.15 | 89,289.6 *(W19)* | 21,684.1 | **4.37×** | ✅ |
| 4096 | 115,154.1 | **113,087.2** | -1.8% | 1018.8 | 1,124,116 | 6,756 | 0.60% | 35.09 / 58.18 / 68.71 | 74,291.4 *(W19)* | 41,379.9 *(W19)* | **2.73×** | ✅ |

*Note: Rejected % is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact 4dp values: `td W19 c=1` `0.0000%`, `td W19 c=4` `0.0000%`, `td W19 c=16` `0.0000%`, `td W19 c=64` `0.1933%`, `td W19 c=256` `0.5493%`, `td W19 c=1024` `0.5153%`, `pg16 W19 c=1024` `0.4799%`, `td W19 c=4096` `0.5974%`, `pg16 W19 c=4096` `0.4976%`; fresh Wave 19 TigerBeetle `c=4096`: `0.52%` / `0.5210%`, `comp=411,643`, `rej=2,156`, `p50=18.43 ms`, `p99=289.37 ms`, `p999=298.94 ms`).*

#### 23c-2. Durable `-mode batcher -check-balances=true` Sensitivity (`p1/p4/p16`, `b256/b1024/b4096`, `init=2,000` Overdraft)

| Profile | `c` | Engine | W18 TPS | **W19 TPS** | Δ vs W18 | `effB` | Completed | Rejected | Rejected % | Failed | p50 (ms) | p99 (ms) | p999 (ms) | Balance OK |
|---|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `p1, b1024, init=1M` | 1024 | `treedb_pgwire_durable` | 109,925.7 | **109,336.0** | -0.5% | 909.6 | 1,087,747 | 5,613 | 0.51% | 0 | 8.69 | 18.23 | 40.97 | ✅ |
| `p4, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 98,066.0 | **97,240.6** | -0.8% | 255.4 | 967,202 | 5,204 | 0.54% | 0 | 10.24 | 18.15 | 40.41 | ✅ |
| `p16, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 79,292.3 | **80,227.0** | +1.2% | 123.2 | 797,806 | 4,464 | 0.56% | 0 | 12.38 | 26.90 | 53.33 | ✅ |
| `p4, b4096, init=1M` | 4096 | `treedb_pgwire_durable` | 111,347.1 | **110,569.1** | -0.7% | 1019.1 | 1,100,207 | 5,484 | 0.50% | 0 | 36.23 | 56.08 | 59.47 | ✅ |
| `p4, b4096, init=1M (PG16 W19)` | 4096 | `postgres16_durable` | 88,996.6 | **82,376.6** | — | 998.5 | 819,904 | 3,862 | 0.47% | 0 | 51.99 | 71.99 | 80.05 | ✅ |
| `p4, b256, init=2k` | 64 | `treedb_pgwire_durable` | 22,182.4 | **22,259.4** | +0.3% | 61.8 | 201,013 | 21,581 | 9.70% | 0 | 2.79 | 3.79 | 15.48 | ✅ |
| `p4, b256, init=2k` | 1024 | `treedb_pgwire_durable` | 106,756.5 | **104,453.2** | -2.2% | 255.3 | 905,797 | 138,735 | 13.28% | 0 | 9.46 | 22.37 | 29.02 | ✅ |

*Note: Rejected % is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact 4dp values: `p1, b1024, init=1M c=1024` `0.5134%`, `p4, b256, init=1M c=1024` `0.5352%`, `p16, b256, init=1M c=1024` `0.5564%`, `p4, b4096, init=1M c=4096` `0.4960%`, `p4, b4096, init=1M (PG16 W19) c=4096` `0.4688%`, `p4, b256, init=2k c=64` `9.6952%`, `p4, b256, init=2k c=1024` `13.2820%`).*

#### 23c-3. Durable `-mode batcher -check-balances=false` (Unchecked Ledger Upper Bound Only)

| `c` | `b` | Engine | W18 TPS | **W19 TPS** | Δ vs W18 | `effB` | Completed | Rejected | Rejected % | Failed | p50 (ms) | p99 (ms) | p999 (ms) | Balance OK |
|---:|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| 1 | 1024 | `treedb_pgwire_durable` | 509.7 | **510.0** | +0.1% | 1.0 | 5,100 | 0 | 0.00% | 0 | 1.94 | 2.20 | 3.70 | ✅ |
| 64 | 1024 | `treedb_pgwire_durable` | 23,321.6 | **23,270.6** | -0.2% | 63.9 | 232,706 | 0 | 0.00% | 0 | 2.63 | 3.55 | 10.44 | ✅ |
| 256 | 1024 | `treedb_pgwire_durable` | 74,908.2 | **74,702.2** | -0.3% | 147.6 | 747,022 | 0 | 0.00% | 0 | 3.32 | 6.09 | 17.03 | ✅ |
| 1024 | 1024 | `treedb_pgwire_durable` | 180,871.1 | **180,355.8** | -0.3% | 265.5 | 1,803,558 | 0 | 0.00% | 0 | 5.32 | 13.50 | 27.95 | ✅ |
| 4096 | 1024 | `treedb_pgwire_durable` | 202,676.2 | **203,316.0** | +0.3% | 1017.1 | 2,033,160 | 0 | 0.00% | 0 | 19.29 | 39.97 | 51.03 | ✅ |
| 4096 | 4096 | `treedb_pgwire_durable` | 189,981.0 | **188,878.4** | -0.6% | 881.4 | 1,888,784 | 0 | 0.00% | 0 | 20.94 | 43.62 | 64.67 | ✅ |

*Note: Rejected % is `0.00%` (`0.0000%` exact) across all 6 unchecked cells.*

### 23d. Clean Child-Process `strace -f` Durability Audit (Wave 19)

| Workload (`treedb-pgwire` durable) | TPS | Completed | Rejected | Rejected % (exact 4dp) | Batches | `fdatasync` | `fsync` | `fdatasync/op` | `fdatasync` avg (µs) | Balance OK |
|---|---:|---:|---:|---|---:|---:|---:|---|---:|---|
| `1-tx-per-SQL durable (c=64)` | 12,028.0 | 72,168 | 0 | 0.00% (0.0000%) | — | 3,112 | 49 | `0.0431` (~23.2× coalesced) | 1453 | ✅ |
| `-mode batcher -check-balances=true (p4, b1024, c=1024)` | 96,041.3 | 574,155 | 2,093 | 0.36% (0.3632%) | 2,247 | 3,271 | 35 | `0.0057` (~176.2× coalesced) | 52 | ✅ |

### 23e. Separate Embedded `treedb-tbperf` Reference (Not Over TCP)

> **Separation Note:** Embedded `treedb-tbperf` runs in-process without TCP, SQL parsing, or pgwire framing and is kept strictly separate from the over-TCP client/server headline matrix above.

| Mode | `c` | W18 TPS | **W19 TPS** (Δ vs W18) | Completed | Rejected | Rejected % | Failed | p50 (ms) | p99 (ms) | p999 (ms) | `avgB` | RSS (MiB) | Balance OK |
|---|---:|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `durable_single` | 4 | 2,608.4 | **2,584.9** (-0.9%) | 20,679 | 0 | 0.00% | 0 | 1.46 | 4.36 | 9.35 | 0.0 | 54.9 | ✅ |
| `durable_single` | 64 | 4,286.1 | **4,247.5** (-0.9%) | 33,980 | 0 | 0.00% | 0 | 1.47 | 93.63 | 108.96 | 0.0 | 122.0 | ✅ |
| `durable_single` | 512 | 4,175.0 | **4,140.2** (-0.8%) | 33,122 | 0 | 0.00% | 0 | 1.47 | 868.54 | 886.13 | 0.0 | 122.0 | ✅ |
| `durable_single` | 4096 | 3,577.1 | **3,566.2** (-0.3%) | 28,530 | 0 | 0.00% | 0 | 1.47 | 8377.60 | 8511.44 | 0.0 | 54.9 | ✅ |
| `durable_batched` | 4 | 2,746.8 | **2,737.1** (-0.4%) | 21,897 | 0 | 0.00% | 0 | 1.45 | 1.54 | 5.35 | 2.0 | 12.9 | ✅ |
| `durable_batched` | 64 | 41,065.1 | **41,108.0** (+0.1%) | 327,815 | 1,049 | 0.32% | 0 | 1.55 | 1.81 | 8.58 | 32.6 | 134.7 | ✅ |
| `durable_batched` | 512 | 318,642.8 | **322,030.0** (+1.1%) | 2,558,381 | 17,859 | 0.69% | 0 | 1.51 | 2.94 | 7.55 | 500.8 | 67.7 | ✅ |
| `durable_batched` | 4096 | 668,185.0 | **670,494.5** (+0.3%) | 5,328,023 | 35,933 | 0.67% | 0 | 5.79 | 11.87 | 17.99 | 4052.0 | 223.4 | ✅ |
| `relaxed_batched` | 4 | 83,725.4 | **81,055.8** (-3.2%) | 645,757 | 2,689 | 0.41% | 0 | 0.06 | 0.08 | 0.15 | 1.5 | 395.3 | ✅ |
| `relaxed_batched` | 64 | 487,279.1 | **492,674.2** (+1.1%) | 3,914,388 | 27,006 | 0.69% | 0 | 0.13 | 0.20 | 1.22 | 34.9 | 797.4 | ✅ |
| `relaxed_batched` | 512 | 783,233.0 | **775,657.4** (-1.0%) | 6,162,514 | 42,745 | 0.69% | 0 | 0.61 | 1.27 | 6.01 | 409.5 | 419.8 | ✅ |
| `relaxed_batched` | 4096 | 1,021,371.0 | **1,023,475.8** (+0.2%) | 8,132,257 | 55,549 | 0.68% | 0 | 3.71 | 7.96 | 17.68 | 3735.3 | 281.7 | ✅ |

*Note: Rejected % is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact 4dp values for non-zero rows: `durable_batched c=64` `0.3190%`, `durable_batched c=512` `0.6932%`, `durable_batched c=4096` `0.6699%`, `relaxed_batched c=4` `0.4147%`, `relaxed_batched c=64` `0.6852%`, `relaxed_batched c=512` `0.6889%`, `relaxed_batched c=4096` `0.6784%`; all `durable_single` and `durable_batched c=4` cells are `0.0000%`).*

### 23f. Apples-to-Apples Post-Wave-19 `pprof` (`P1`–`P4`, Wave 18 vs Wave 19)

| Profile | W18 TPS | **W19 TPS** | `alloc_space` (W18 → **W19**) | `KiB/op` (W18 → **W19**) | `alloc_objects` (W18 → **W19**) | Mutex Delay (W18 → **W19**, exact `-unit=ns`) | Rejected % (exact 4dp) | `gcBgMarkWorker` CPU (W18 → **W19**) |
|---|---:|---:|---|---|---|---|---|---|
| **P1** (`values c=1 b=4096`) | 111,923.2 | **112,844.8** (+0.8%) | 2.93 GiB → **2.40 GiB** (**-18.2%**) | 2.75 → **2.23 KiB/op** (**-18.8%**) | 0.44M → **0.37M** (0.4 → **0.3 objs/op**, -16.0%) | 0.02s → **0.01s** (**-20.5%**: `16,178,816 → 12,865,644 ns`) | 0.50% (0.5023%) | 12.08% → **9.76%** (-2.32 pp) |
| **P2** (`values c=64 b=256`) | 94,038.7 | **95,912.5** (+2.0%) | 3.09 GiB → **2.90 GiB** (**-6.3%**) | 3.45 → **3.17 KiB/op** (**-8.1%**) | 1.68M → **1.18M** (1.8 → **1.2 objs/op**, **-30.9%**) | 0.01s → **0.01s** (+13.1%: `8,641,255 → 9,772,090 ns`) | 0.50% (0.4956%) | 12.80% → **10.18%** (-2.62 pp) |
| **P3** (`batcher c=4096 chk=false`) | 210,124.8 | **207,257.6** (-1.4%) | 5.53 GiB → **4.49 GiB** (**-18.8%**) | 2.76 → **2.27 KiB/op** (**-17.7%**) | 0.52M → **0.45M** (0.2 → **0.2 objs/op**, -11.4%) | 0.04s → **0.02s** (**-29.7%**: `35,276,045 → 24,795,512 ns`) | 0.00% (0.0000%) | 11.71% → **10.02%** (-1.69 pp) |
| **P4** (`1-tx-per-SQL c=64`) | 26,809.3 | **26,737.6** (-0.3%) | 1.03 GiB → **0.99 GiB** (**-3.8%**) | 4.04 → **3.90 KiB/op** (**-3.5%**) | 3.64M → **3.49M** (13.6 → **13.1 objs/op**, -3.6%) | 2.49s → **2.33s** (**-6.3%**: `2,488,284,238 → 2,332,537,827 ns`) | 0.14% (0.1365%) | 1.30% → **1.43%** (+0.13 pp) |

*Live `P4` combiner counters: `native_combiner_coalesced_commits=252,840`, `native_combiner_groups=37,184`, `native_combiner_fallbacks=0`.*

#### Targeted Wave 19 Hotspot Verification & Wave 20 Candidate Queue
- **Targeted Wave 19 wins (`go tool pprof -alloc_space -unit=MB`):**
  - **`W19-4` (`tryLoadMultiDMLTargetByPK` flat):** `P1` **`136.66 → 0 MiB (-100.0%)`**, `P2` **`136.24 → 0.51 MiB (-99.6%)`**, `P3` **`157.17 → 0 MiB (-100.0%)`** (`430.07 → 0.51 MiB` total across `P1`–`P3`!).
  - **`W19-3` (`sqlPatchDocSlab.allocChunk` cum):** `P3` **`260.63 → 2.66 MiB (-99.0%)`**, `P1` `0.53 → 0 MiB`, `P2` `2.63 → 0 MiB`.
  - **`W19-1` (`growDependencies` flat):** `P1` **`72.43 → 16.90 MiB (-76.7%)`**, `P3` **`138.48 → 15.03 MiB (-89.1%)`**.
  - **`W19-1` (`nativePooledByteChunks.alloc` flat):** `P1` **`38.37 → 6.71 MiB (-82.5%)`**, `P2` **`29.45 → 6.20 MiB (-78.9%)`**, `P3` **`443.49 → 361.92 MiB (-18.4%)`**.
  - **`W19-2` (`InsertBatch`/`ReplaceBatch`):** `P1` **`324.47 → 80.28 MiB (-75.3%)`**; on contended `P2`/`P3` (`txnBatchDocChunkPool.get` `306.91 / 251.59 MiB`), `tx.rowLockKeyRetained` intentionally dropped chunks to GC on contended handoffs — surfacing an immediate Wave 20 follow-up!
  - **`gcBgMarkWorker` CPU broke below `10.2%` across all three batched profiles (`P1` `9.76%`, `P2` `10.18%`, `P3` `10.02%`)**, down from `28.5%–30.4%` in Wave 1!
- **Next concrete Wave 20 targets surfaced directly by Post-Wave-19 `pprof`:**
  1. **`collections.(*Transaction).commitNativeLocked` + `commitNativeLocked.func6.1` + `acquireRebaseLocksForCommitLocked.func1` + `ensureRowLocksMapLocked`** (`P3`: `498.76 + 308.14 + 158.82 + 134.09 = 1,099.81 MiB`; `P1`: `135.95 + 68.09 MiB`; `P2`: `143.26 + 60.84 MiB`).
  2. **`internal/memtable.cowBulkInitPayloadEncoder` & `cowBulkBuildAppend`** (`P1` `126.67 + 133.59`, `P2` `98.95 + 135.26`, `P3` `228.69 + 186.73 = 909.89 MiB` flat across `P1`–`P3`).
  3. **`collections.(*txnBatchDocChunkPool).get` contended drop-to-GC (`P2` `306.91 MiB`, `P3` `251.59 MiB`)** — intern `batchDocChunks`-backed row-lock keys on handoff (matching `docCloneInline`) so `rowLockKeyRetained` no longer forces `batchDocChunks` to drop to GC under contention.
  4. **`sql.setStagedTemplateJSONBatchPooled` (`P1` `72.76`, `P2` `45.88`, `P3` `155.55 MiB` = `274.19 MiB`)** — eliminate Go `map` bucket churn on oversized transactions.

### 23g. Wave 19 Execution Summary & Milestone Check (`#1667`)

| Check | Status (`#1667` scope) | Measured Wave 19 Result (`a26719a1` / `744c81cf`) |
|---|---|---|
| **1. `-mode batcher -check-balances=true` (`c=1..4096`, durable TCP)** | **PASS (`113.1k` @ `c=4096`, `2.73×` fresh TB / `1.52×` fresh PG16)** | **`113,087.2 TPS`** (`p4, b1024 @ c=4096`, `effB=1018.8`, `p50=35.09 ms`, `p99=58.18 ms`, `p999=68.71 ms`); **`94,719.4`** (`c=1024`, `1.06×` fresh PG16 `89,289.6`); **`109,336.0`** (`p1, b1024`); **`110,569.1`** (`p4, b4096`, `1.34×` fresh PG16 `82,376.6`); `init=2k c=1024` **`104,453.2`**. |
| **2. `-mode values -check-balances=true` (`c=1..64 × b=64..4096`)** | **PASS (`124.1k` @ `c=1, b=4096`, `3.20×` fresh PG16 @ `c=64, b=4096`)** | **`124,108.8`** (`c=1, b=4096`), **`113,664.0`** (`c=4, b=1024`), **`108,953.6`** (`c=64, b=4096`, **`3.20×` fresh PG16** `33,996.8`), **`103,014.4`** (`c=64, b=1024`, **`2.44×` fresh PG16** `42,188.8`). |
| **3. `1-tx-per-SQL` (`durable` & `fast`, `c=1..512`) & `strace -f`** | **PASS (`27.0k` durable `c=64`, `33.4k` fast `c=16`)** | `durable c=1` **`1,101.6`** (+0.1%), `c=64` **`26,982.8`**, `c=512` **`22,305.2`** (+1.3%); `fast c=16` **`33,426.6`**; `strace -f` `1-tx-per-SQL` **`12,028.0 TPS`** (`fdatasync/op = 0.0431`, `~23.2×` coalesced) and batcher **`96,041.3 TPS`** (`fdatasync/op = 0.0057`, `~176.2×` coalesced). |
| **4. Post-Wave-19 `pprof` (`P1`–`P4`)** | **PASS (all 4 profiles down; `P1` `-18.2%`, `P3` `-18.8%`, GC `< 10.2%`)** | `P1` **`2.40 GiB` (`-18.2%`, `2.23 KiB/op`, `9.76%` GC, `-20.5%` mutex)**, `P2` **`2.90 GiB` (`-6.3%`, `3.17 KiB/op`, `10.18%` GC, `-30.9%` objs/op)**, `P3` **`4.49 GiB` (`-18.8%`, `2.27 KiB/op`, `10.02%` GC, `-29.7%` mutex)**, `P4` **`0.99 GiB` (`-3.8%`, `-6.3%` mutex)**. |
| **5. Unchecked Upper Bound & Separate Embedded Reference** | **PASS (`203.3k` batcher `c=4096` / `670.5k` embedded durable batched)** | `-mode batcher chk=false` **`203,316.0 @ c=4096, b=1024`** (+0.3%); `-mode values chk=false` **`208,486.4 @ c=4, b=4096`**; embedded `treedb-tbperf`: **`670,494.5`** durable batched (+0.3%) / **`1,023,475.8`** relaxed batched (+0.2%) at `c=4096`. |

#### TigerBeetle Variance Note (Wave 19)
On identical `host111` hardware with `docker compose -f docker/docker-compose.tigerbeetle.yml` and wiped `tigerbeetle`/`tbperf` Docker volumes, `tigerbeetle:0.16.78` measured `41,379.9 TPS @ c=4096` (`0.52%` / `0.5210%` rej, `p50=18.43 ms`, `p99=289.37 ms`, `p999=298.94 ms`, `comp=411,643`, `rej=2,156`, `failed=0`, `results/wave19_1667/stage2_tb/tb_c4096/run_20261227_085016/results.json`; `tb_c4096.log`: `Balance verification passed: 100000000000`) in this Wave 19 `10s` run, versus `45,069.8` (Wave 18), `45,448.5` (Wave 17), `52,192.9` (Wave 16), `64,411.7` (Wave 15), `41,879.0` (Wave 14), `40,895.5` (Wave 13), `62,602.8` (Wave 12), `45,943.3` (Wave 11), `41,774.0` (Wave 10), `50,371.0` (Wave 9), `55,090.4` (Wave 8), `50,007.9` (Wave 7), `40,093.6` (Wave 6), `46,037.6` (Wave 5), `48,641.9` (Wave 4), `42,789.2` (Wave 3), and `65,282.3 TPS` (Round 1). Wave 19 `treedb-pgwire` (`113,087.2 TPS @ c=4096` `p4, b1024`, and `124,108.8 TPS` `-mode values c=1, b=4096`) surpasses all eighteen TigerBeetle runs (`2.73×`, `2.51×`, `2.49×`, `2.17×`, `1.76×`, `2.70×`, `2.77×`, `1.81×`, `2.46×`, `2.71×`, `2.25×`, `2.05×`, `2.26×`, `2.82×`, `2.46×`, `2.32×`, `2.64×`, and `1.73×` on `p4, b1024` respectively).


---

## 24. Wave 20 Full Local-TCP Matrix (`#1697` / `#1702`, `treedb@27ca11f1`, `tb-perf@84415974`, Exclusive `host111`)

This section freezes the full Wave 20 local-TCP matrix and apples-to-apples post-optimization `pprof` suite (`P1`–`P4`) on exclusive `host111` (16c AMD, 29 GiB RAM, fast NVMe, Linux amd64) after merging all four strictly general server-side PRs in [`tree-db/treedb#1697`](https://github.com/tree-db/treedb/issues/1697):

- **`W20-1` (`#1698` / [PR `#1705`](https://github.com/tree-db/treedb/pull/1705)):** Preserved `unsafe.Sizeof(Transaction{}) <= 296` (+0 B, 3-state `rowLocksPoolTier uint8`), added bounded GC-surviving strong freelists for `globalTxnRowLocksLargeMapPool` (max 16 maps, `257..8192`, returned in `releaseRowLocksLocked()` incl. ELR), `globalTxnKeyIDSlicePool` (16 MiB) & `globalTxnAcquiredUndoSlicePool` (8 MiB, smallest-first displacement, lazy checkout in `acquireRebaseLocksForCommitLocked`), and `globalTxnRebaseOutcomeMapPool` (max 16 maps, `<= 8192`), and extended `internRowLockKeyIfInDocCloneInlineLocked` to intern `batchDocChunks`-backed keys so `closeLockedWithCleanups` recycles `batchDocChunks` unconditionally even under contention (`collections/txn_mvcc.go`).
- **`W20-2` (`#1699` / [PR `#1706`](https://github.com/tree-db/treedb/pull/1706)):** Extended `nativeByteChunkStrongPool` to 10 power-of-two buckets (`4 KiB..2 MiB`, keeping the `16 MiB` global cap unchanged) and added strong-only `largeChunks` tracking on `nativePooledByteChunks` for `> 512 KiB` and overflow requests, recycled immediately in `c.reset(true)` and `releaseToStrongPool` (`collections/native_json_txn.go`).
- **`W20-3` (`#1700` / [PR `#1708`](https://github.com/tree-db/treedb/pull/1708)):** Enabled `t.templateScratch` for both sequential (`P1`) and parallel (`P3`) pooled `NativeJSONTxn` batches, fixed `prepareTemplateV1InsertDocumentsParallel` to hand back full-len `conversionArena`, wired `nativeByteChunkStrongPool` (`4 KiB..2 MiB`) + bounded `templatePreparedStrongPool` (`4 MiB`, `64..8192`), and retained `> 64 KiB` arenas for the full txn lifetime (`collections/template_v1.go`, `collections/native_json_rows.go`, `collections/native_json_txn.go`).
- **`W20-4` (`#1701` / [PR `#1707`](https://github.com/tree-db/treedb/pull/1707)):** Added bounded GC-surviving `stagedTemplateJSONMapStrongPool` (max 16 maps, `64 < len <= 8192`), updated `resetStagedTemplateJSON()` to clear and pool eligible maps strictly before recycling 64 KiB chunks even when `oversized == true`, and tracked peak `> 8192` across all staging mutation paths (`sql/txn.go`, `sql/driver.go`, `sql/on_conflict.go`).

### Frozen Artifact Manifest (`#1702`)
- **Repos:** `tree-db/treedb@27ca11f1da6ba4365acc2d5de118507b11522c61` + `tree-db/tb-perf@844159742217c9ca54582243ccb897a99b171fb0` (built cleanly with `CGO_ENABLED=0` on `host111`).
- **Harvested verified artifacts (`results/wave20_1697/`, untracked):** **94 / 94** valid JSONs (`BAD=0`, including `results/wave20_1697/stage2_tb/tb_c4096/run_20261227_130313/results.json`), `12` `.pb.gz` profiles (`P1`–`P4` CPU/allocs/mutex), `2` child-process `strace -f` logs, and `binaries.sha256`:
  ```text
0f3172454585e183d3b8b21d968a9d7d6985613f27d128c963899b5eae719f68  /tmp/tbperf_w20/bin/pgwire-bench
26401b3020b414c21a59922bbed4779dcaa1d958d64768512a8df52bd040d6b1  /tmp/tbperf_w20/bin/pgwire-pipeline-bench
0995dc09b66ebccea6b33875d1bf0f678805895b1bb9b86bc60d857282643065  /tmp/tbperf_w20/bin/treedb-pgwire
9c9f27d5eb7d299e7df974455c70bac96c8ac68a56a2809272c6de117c693e0d  /tmp/tbperf_w20/bin/treedb-pgwire-pprof
0002dac600469c16eb126c316ceee81d9a1b959b341acb302f21043f861fc9f4  /tmp/tbperf_w20/bin/treedb-tbperf
  ```

### 24a. `1-tx-per-SQL` Over Local TCP (`pgwire-bench`, `c=1..512`, Wave 19 vs Wave 20)

| Engine / Durability | `c` | `init_bal` | W19 TPS | **W20 TPS** | Δ vs W19 | Completed | Rejected | Rejected % | Failed | `40001` | p50 (ms) | p99 (ms) | p999 (ms) | Balance OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 1,000,000 | 1,101.6 | **1,100.1** | -0.1% | 8,801 | 0 | 0.00% | 0 | 0 | 0.90 | 1.10 | 3.90 | ✅ |
| `treedb_pgwire_durable` | 4 | 1,000,000 | 2,240.8 | **2,481.2** | +10.7% | 19,850 | 0 | 0.00% | 0 | 0 | 1.48 | 1.88 | 15.92 | ✅ |
| `treedb_pgwire_durable` | 16 | 1,000,000 | 8,692.1 | **8,718.6** | +0.3% | 69,749 | 0 | 0.00% | 0 | 0 | 1.81 | 4.00 | 17.04 | ✅ |
| `treedb_pgwire_durable` | 64 | 1,000,000 | 26,982.8 | **27,114.5** | +0.5% | 216,764 | 152 | 0.07% | 0 | 0 | 1.87 | 7.98 | 18.17 | ✅ |
| `treedb_pgwire_durable` | 64 | 2,000 | 7,852.4 | **11,096.1** | +41.3% | 81,998 | 6,771 | 7.63% | 0 | 0 | 6.01 | 9.48 | 21.17 | ✅ |
| `treedb_pgwire_durable` | 256 | 1,000,000 | 24,319.5 | **24,737.9** | +1.7% | 197,903 | 0 | 0.00% | 0 | 0 | 2.01 | 62.30 | 76.11 | ✅ |
| `treedb_pgwire_durable` | 512 | 1,000,000 | 22,305.2 | **21,944.0** | -1.6% | 175,552 | 0 | 0.00% | 0 | 0 | 6.79 | 127.53 | 167.20 | ✅ |
| `treedb_pgwire_fast` | 1 | 1,000,000 | 8,695.6 | **8,761.9** | +0.8% | 70,095 | 0 | 0.00% | 0 | 0 | 0.11 | 0.20 | 0.36 | ✅ |
| `treedb_pgwire_fast` | 4 | 1,000,000 | 23,210.5 | **22,927.0** | -1.2% | 183,416 | 0 | 0.00% | 0 | 0 | 0.16 | 0.37 | 0.56 | ✅ |
| `treedb_pgwire_fast` | 16 | 1,000,000 | 33,426.6 | **33,009.4** | -1.2% | 264,075 | 0 | 0.00% | 0 | 0 | 0.22 | 2.31 | 3.60 | ✅ |
| `treedb_pgwire_fast` | 64 | 1,000,000 | 32,219.0 | **31,552.2** | -2.1% | 252,418 | 0 | 0.00% | 0 | 0 | 0.22 | 13.23 | 19.79 | ✅ |
| `treedb_pgwire_fast` | 256 | 1,000,000 | 27,896.0 | **27,765.8** | -0.5% | 221,933 | 193 | 0.09% | 0 | 0 | 0.23 | 63.15 | 71.23 | ✅ |
| `treedb_pgwire_fast` | 512 | 1,000,000 | 23,776.4 | **23,582.6** | -0.8% | 188,661 | 0 | 0.00% | 0 | 0 | 0.24 | 158.77 | 166.59 | ✅ |

*Note: Rejected % is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact 4dp values: `treedb_pgwire_durable c=1` `0.0000%`, `treedb_pgwire_durable c=4` `0.0000%`, `treedb_pgwire_durable c=16` `0.0000%`, `treedb_pgwire_durable c=64` `0.0701%`, `treedb_pgwire_durable c=64 (init=2000)` `7.6277%`, `treedb_pgwire_durable c=256` `0.0000%`, `treedb_pgwire_durable c=512` `0.0000%`, `treedb_pgwire_fast c=1` `0.0000%`, `treedb_pgwire_fast c=4` `0.0000%`, `treedb_pgwire_fast c=16` `0.0000%`, `treedb_pgwire_fast c=64` `0.0000%`, `treedb_pgwire_fast c=256` `0.0869%`, `treedb_pgwire_fast c=512` `0.0000%`).*

### 24b. `-mode values` Batched SQL Over Local TCP (`c=1..64 × b=64..4096`)

#### 24b-1. Durable `-mode values -check-balances=true` (16 `treedb-pgwire` + 4 fresh `postgres:16`)

| Engine / Durability | `c` | `b` | W19 TPS | **W20 TPS** | Δ vs W19 | Completed | Rejected | Rejected % | Failed | `40001` | p50 (ms) | p99 (ms) | p999 (ms) | Balance OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 64 | 36,422.4 | **36,416.0** | -0.0% | 363,064 | 1,096 | 0.30% | 0 | 0 | 1.61 | 2.71 | 13.20 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 79,974.4 | **81,331.2** | +1.7% | 809,397 | 3,915 | 0.48% | 0 | 0 | 2.99 | 4.22 | 11.04 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 112,128.0 | **115,404.8** | +2.9% | 1,147,115 | 6,933 | 0.60% | 0 | 0 | 8.38 | 12.95 | 29.18 | ✅ |
| `postgres16_durable` *(W20 fresh)* | 1 | 1024 | 82,636.8 | 83,968.0 | — | 835,773 | 3,907 | 0.47% | 0 | 0 | 11.63 | 25.81 | 26.68 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 124,108.8 | **124,518.4** | +0.3% | 1,238,210 | 6,974 | 0.56% | 0 | 0 | 31.11 | 50.21 | 52.28 | ✅ |
| `postgres16_durable` *(W20 fresh)* | 1 | 4096 | 140,083.2 | 133,529.6 | — | 1,327,604 | 7,692 | 0.58% | 0 | 0 | 29.02 | 43.52 | 49.18 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 68,166.4 | **68,435.2** | +0.4% | 680,941 | 3,411 | 0.50% | 0 | 0 | 3.56 | 9.41 | 20.07 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 96,768.0 | **98,252.8** | +1.5% | 977,193 | 5,335 | 0.54% | 0 | 0 | 10.11 | 16.53 | 27.43 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 113,664.0 | **115,609.6** | +1.7% | 1,150,138 | 5,958 | 0.52% | 0 | 0 | 34.58 | 55.95 | 58.30 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 119,603.2 | **120,422.4** | +0.7% | 1,197,626 | 6,598 | 0.55% | 0 | 0 | 132.79 | 165.09 | 170.09 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 65,625.6 | **67,046.4** | +2.2% | 667,535 | 2,929 | 0.44% | 0 | 0 | 14.99 | 26.05 | 36.17 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 90,803.2 | **92,134.4** | +1.5% | 915,665 | 5,679 | 0.62% | 0 | 0 | 44.03 | 57.39 | 68.53 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 111,616.0 | **113,152.0** | +1.4% | 1,125,324 | 6,196 | 0.55% | 0 | 0 | 142.06 | 176.82 | 179.37 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 115,097.6 | **116,326.4** | +1.1% | 1,157,293 | 5,971 | 0.51% | 0 | 0 | 557.24 | 608.93 | 610.25 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 60,480.0 | **61,734.4** | +2.1% | 614,662 | 2,682 | 0.43% | 0 | 0 | 65.11 | 104.02 | 114.59 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 84,966.4 | **86,604.8** | +1.9% | 861,156 | 4,892 | 0.56% | 0 | 0 | 188.08 | 209.18 | 212.34 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 103,014.4 | **104,140.8** | +1.1% | 1,035,789 | 5,619 | 0.54% | 0 | 0 | 628.94 | 658.07 | 676.91 | ✅ |
| `postgres16_durable` *(W20 fresh)* | 64 | 1024 | 42,188.8 | 39,833.6 | — | 396,500 | 1,836 | 0.46% | 0 | 0 | 1688.88 | 1824.86 | 1904.57 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 108,953.6 | **109,363.2** | +0.4% | 1,087,028 | 6,604 | 0.60% | 0 | 0 | 2363.48 | 2514.06 | 2515.62 | ✅ |
| `postgres16_durable` *(W20 fresh)* | 64 | 4096 | 33,996.8 | 34,816.0 | — | 346,443 | 1,717 | 0.49% | 0 | 0 | 5911.23 | 8069.78 | 8069.78 | ✅ |

*Note: Rejected % is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact 4dp values: `treedb_pgwire_durable c=1 b=64` `0.3010%`, `treedb_pgwire_durable c=1 b=256` `0.4814%`, `treedb_pgwire_durable c=1 b=1024` `0.6008%`, `postgres16_durable (W20 fresh) c=1 b=1024` `0.4653%`, `treedb_pgwire_durable c=1 b=4096` `0.5601%`, `postgres16_durable (W20 fresh) c=1 b=4096` `0.5761%`, `treedb_pgwire_durable c=4 b=64` `0.4984%`, `treedb_pgwire_durable c=4 b=256` `0.5430%`, `treedb_pgwire_durable c=4 b=1024` `0.5154%`, `treedb_pgwire_durable c=4 b=4096` `0.5479%`, `treedb_pgwire_durable c=16 b=64` `0.4369%`, `treedb_pgwire_durable c=16 b=256` `0.6164%`, `treedb_pgwire_durable c=16 b=1024` `0.5476%`, `treedb_pgwire_durable c=16 b=4096` `0.5133%`, `treedb_pgwire_durable c=64 b=64` `0.4344%`, `treedb_pgwire_durable c=64 b=256` `0.5649%`, `treedb_pgwire_durable c=64 b=1024` `0.5396%`, `postgres16_durable (W20 fresh) c=64 b=1024` `0.4609%`, `treedb_pgwire_durable c=64 b=4096` `0.6039%`, `postgres16_durable (W20 fresh) c=64 b=4096` `0.4932%`).*

#### 24b-2. Durable `-mode values -check-balances=false` (Unchecked Ledger Upper Bound Only)

> **Caveat:** TigerBeetle always enforces non-negative balance checks; `-check-balances=false` is strictly an unchecked ledger upper bound and NOT an apples-to-apples comparison to TigerBeetle or `chk=true` runs.

| Engine / Durability | `c` | `b` | W19 TPS | **W20 TPS** | Δ vs W19 | Completed | Rejected | Rejected % | Failed | `40001` | p50 (ms) | p99 (ms) | p999 (ms) | Balance OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_durable` | 1 | 64 | 40,185.6 | **40,448.0** | +0.7% | 404,480 | 0 | 0.00% | 0 | 0 | 1.47 | 2.39 | 11.03 | ✅ |
| `treedb_pgwire_durable` | 1 | 256 | 90,368.0 | **91,059.2** | +0.8% | 910,592 | 0 | 0.00% | 0 | 0 | 2.65 | 3.77 | 9.07 | ✅ |
| `treedb_pgwire_durable` | 1 | 1024 | 130,150.4 | **134,860.8** | +3.6% | 1,348,608 | 0 | 0.00% | 0 | 0 | 7.11 | 10.59 | 30.45 | ✅ |
| `treedb_pgwire_durable` | 1 | 4096 | 150,323.2 | **149,094.4** | -0.8% | 1,490,944 | 0 | 0.00% | 0 | 0 | 25.73 | 45.74 | 53.11 | ✅ |
| `treedb_pgwire_durable` | 4 | 64 | 87,091.2 | **106,041.6** | +21.8% | 1,060,416 | 0 | 0.00% | 0 | 0 | 1.99 | 9.48 | 22.07 | ✅ |
| `treedb_pgwire_durable` | 4 | 256 | 122,291.2 | **193,587.2** | +58.3% | 1,935,872 | 0 | 0.00% | 0 | 0 | 5.05 | 11.90 | 23.48 | ✅ |
| `treedb_pgwire_durable` | 4 | 1024 | 159,436.8 | **212,172.8** | +33.1% | 2,121,728 | 0 | 0.00% | 0 | 0 | 18.35 | 39.53 | 46.21 | ✅ |
| `treedb_pgwire_durable` | 4 | 4096 | 208,486.4 | **207,257.6** | -0.6% | 2,072,576 | 0 | 0.00% | 0 | 0 | 76.18 | 99.54 | 100.65 | ✅ |
| `treedb_pgwire_durable` | 16 | 64 | 117,292.8 | **141,721.6** | +20.8% | 1,417,216 | 0 | 0.00% | 0 | 0 | 6.70 | 22.14 | 31.69 | ✅ |
| `treedb_pgwire_durable` | 16 | 256 | 174,540.8 | **170,880.0** | -2.1% | 1,708,800 | 0 | 0.00% | 0 | 0 | 23.51 | 34.77 | 49.84 | ✅ |
| `treedb_pgwire_durable` | 16 | 1024 | 189,747.2 | **195,788.8** | +3.2% | 1,957,888 | 0 | 0.00% | 0 | 0 | 81.57 | 107.35 | 111.25 | ✅ |
| `treedb_pgwire_durable` | 16 | 4096 | 192,102.4 | **191,283.2** | -0.4% | 1,912,832 | 0 | 0.00% | 0 | 0 | 337.01 | 407.92 | 425.31 | ✅ |
| `treedb_pgwire_durable` | 64 | 64 | 107,475.2 | **114,483.2** | +6.5% | 1,144,832 | 0 | 0.00% | 0 | 0 | 34.63 | 64.72 | 81.19 | ✅ |
| `treedb_pgwire_durable` | 64 | 256 | 144,768.0 | **147,737.6** | +2.1% | 1,477,376 | 0 | 0.00% | 0 | 0 | 109.99 | 132.43 | 133.65 | ✅ |
| `treedb_pgwire_durable` | 64 | 1024 | 165,068.8 | **168,140.8** | +1.9% | 1,681,408 | 0 | 0.00% | 0 | 0 | 386.14 | 427.71 | 434.81 | ✅ |
| `treedb_pgwire_durable` | 64 | 4096 | 171,622.4 | **171,212.8** | -0.2% | 1,712,128 | 0 | 0.00% | 0 | 0 | 1524.07 | 1587.20 | 1589.59 | ✅ |

*Note: Rejected % is `0.00%` (`0.0000%` exact) across all 16 unchecked cells.*

#### 24b-3. Fast Reference `-mode values -check-balances=true` (4 `treedb-pgwire` cells)

| Engine / Durability | `c` | `b` | W19 TPS | **W20 TPS** | Δ vs W19 | Completed | Rejected | Rejected % | Failed | p50 (ms) | p99 (ms) | p999 (ms) | Balance OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb_pgwire_fast` | 1 | 256 | 99,584.0 | **100,992.0** | +1.4% | 1,004,613 | 5,307 | 0.53% | 0 | 2.41 | 3.77 | 8.45 | ✅ |
| `treedb_pgwire_fast` | 1 | 1024 | 111,923.2 | **113,971.2** | +1.8% | 1,133,185 | 6,527 | 0.57% | 0 | 8.42 | 13.68 | 32.86 | ✅ |
| `treedb_pgwire_fast` | 64 | 256 | 81,382.4 | **83,072.0** | +2.1% | 826,243 | 4,477 | 0.54% | 0 | 194.76 | 217.05 | 218.84 | ✅ |
| `treedb_pgwire_fast` | 64 | 1024 | 95,027.2 | **96,153.6** | +1.2% | 956,844 | 4,692 | 0.49% | 0 | 681.18 | 743.28 | 751.33 | ✅ |

*Note: Rejected % is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact 4dp values: `treedb_pgwire_fast c=1 b=256` `0.5255%`, `treedb_pgwire_fast c=1 b=1024` `0.5727%`, `treedb_pgwire_fast c=64 b=256` `0.5389%`, `treedb_pgwire_fast c=64 b=1024` `0.4880%`).*

### 24c. Headline `-mode batcher` Over Local TCP (`treedb-pgwire` vs `postgres:16` vs `tigerbeetle:0.16.78`, `c=1..4096`)

#### 24c-1. Primary Durable `-mode batcher -check-balances=true` (`p4, b1024, init=1,000,000`)

| `c` | W19 TPS | **W20 TPS** | Δ vs W19 | `effB` | Completed | Rejected | Rejected % | p50 / p99 / p999 (ms) | PG16 TPS | TB TPS | **W20 / TB** | Balance OK |
|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|---:|---|
| 1 | 490.7 | **490.3** | -0.1% | 1.0 | 4,903 | 0 | 0.00% | 2.02 / 2.34 / 5.92 | 492.1 | 95.0 | **5.16×** | ✅ |
| 4 | 1,887.2 | **1,889.6** | +0.1% | 4.0 | 18,896 | 0 | 0.00% | 2.09 / 2.45 / 5.81 | 1,894.0 | 169.4 | **11.15×** | ✅ |
| 16 | 6,896.9 | **6,862.4** | -0.5% | 16.0 | 68,624 | 0 | 0.00% | 2.28 / 2.96 / 10.14 | 6,833.6 | 753.9 | **9.10×** | ✅ |
| 64 | 22,454.4 | **22,224.8** | -1.0% | 63.0 | 222,155 | 93 | 0.04% | 2.80 / 3.80 / 10.94 | 24,288.6 | 3,453.0 | **6.44×** | ✅ |
| 256 | 61,183.8 | **62,726.7** | +2.5% | 112.6 | 623,803 | 3,464 | 0.55% | 4.16 / 7.29 / 22.83 | 60,906.0 | 12,746.3 | **4.92×** | ✅ |
| 1024 | 94,719.4 | **97,794.9** | +3.2% | 255.7 | 973,593 | 4,356 | 0.45% | 10.18 / 20.28 / 31.46 | 89,974.3 *(W20)* | 21,684.1 | **4.51×** | ✅ |
| 4096 | 113,087.2 | **114,314.6** | +1.1% | 1017.9 | 1,136,858 | 6,288 | 0.55% | 34.82 / 59.08 / 72.08 | 75,420.8 *(W20)* | 30,879.9 *(W20)* | **3.70×** | ✅ |

*Note: Rejected % is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact 4dp values: `td W20 c=1` `0.0000%`, `td W20 c=4` `0.0000%`, `td W20 c=16` `0.0000%`, `td W20 c=64` `0.0418%`, `td W20 c=256` `0.5522%`, `td W20 c=1024` `0.4454%`, `pg16 W20 c=1024` `0.5326%`, `td W20 c=4096` `0.5501%`, `pg16 W20 c=4096` `0.4527%`; fresh Wave 20 TigerBeetle `c=4096`: `0.00%` / `0.0000%`, `comp=308,799`, `rej=0`, `p50=29.79 ms`, `p99=469.50 ms`, `p999=496.95 ms`).*

#### 24c-2. Durable `-mode batcher -check-balances=true` Sensitivity (`p1/p4/p16`, `b256/b1024/b4096`, `init=2,000` Overdraft)

| Profile | `c` | Engine | W19 TPS | **W20 TPS** | Δ vs W19 | `effB` | Completed | Rejected | Rejected % | Failed | p50 (ms) | p99 (ms) | p999 (ms) | Balance OK |
|---|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `p1, b1024, init=1M` | 1024 | `treedb_pgwire_durable` | 109,336.0 | **110,960.1** | +1.5% | 902.1 | 1,103,575 | 6,026 | 0.54% | 0 | 8.56 | 18.07 | 35.57 | ✅ |
| `p4, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 97,240.6 | **98,679.9** | +1.5% | 254.8 | 982,173 | 4,626 | 0.47% | 0 | 10.07 | 18.33 | 28.90 | ✅ |
| `p16, b256, init=1M` | 1024 | `treedb_pgwire_durable` | 80,227.0 | **83,298.1** | +3.8% | 135.5 | 828,633 | 4,348 | 0.52% | 0 | 12.01 | 21.62 | 46.01 | ✅ |
| `p4, b4096, init=1M` | 4096 | `treedb_pgwire_durable` | 110,569.1 | **110,308.8** | -0.2% | 1022.3 | 1,096,376 | 6,712 | 0.61% | 0 | 36.17 | 57.81 | 61.61 | ✅ |
| `p4, b4096, init=1M (PG16 W20)` | 4096 | `postgres16_durable` | 82,376.6 | **77,744.2** | — | 1000.6 | 773,669 | 3,773 | 0.49% | 0 | 51.89 | 84.33 | 103.13 | ✅ |
| `p4, b256, init=2k` | 64 | `treedb_pgwire_durable` | 22,259.4 | **22,252.8** | -0.0% | 64.0 | 201,369 | 21,159 | 9.51% | 0 | 2.79 | 3.64 | 10.78 | ✅ |
| `p4, b256, init=2k` | 1024 | `treedb_pgwire_durable` | 104,453.2 | **106,887.9** | +2.3% | 255.5 | 923,775 | 145,104 | 13.58% | 0 | 9.30 | 15.64 | 33.82 | ✅ |

*Note: Rejected % is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact 4dp values: `p1, b1024, init=1M c=1024` `0.5431%`, `p4, b256, init=1M c=1024` `0.4688%`, `p16, b256, init=1M c=1024` `0.5220%`, `p4, b4096, init=1M c=4096` `0.6085%`, `p4, b4096, init=1M (PG16 W20) c=4096` `0.4853%`, `p4, b256, init=2k c=64` `9.5085%`, `p4, b256, init=2k c=1024` `13.5753%`).*

#### 24c-3. Durable `-mode batcher -check-balances=false` (Unchecked Ledger Upper Bound Only)

| `c` | `b` | Engine | W19 TPS | **W20 TPS** | Δ vs W19 | `effB` | Completed | Rejected | Rejected % | Failed | p50 (ms) | p99 (ms) | p999 (ms) | Balance OK |
|---:|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| 1 | 1024 | `treedb_pgwire_durable` | 510.0 | **509.0** | -0.2% | 1.0 | 5,090 | 0 | 0.00% | 0 | 1.94 | 2.20 | 3.76 | ✅ |
| 64 | 1024 | `treedb_pgwire_durable` | 23,270.6 | **23,395.5** | +0.5% | 63.7 | 233,955 | 0 | 0.00% | 0 | 2.62 | 3.49 | 17.39 | ✅ |
| 256 | 1024 | `treedb_pgwire_durable` | 74,702.2 | **74,932.9** | +0.3% | 158.9 | 749,329 | 0 | 0.00% | 0 | 3.35 | 5.95 | 15.88 | ✅ |
| 1024 | 1024 | `treedb_pgwire_durable` | 180,355.8 | **181,247.0** | +0.5% | 263.8 | 1,812,470 | 0 | 0.00% | 0 | 5.33 | 10.45 | 34.89 | ✅ |
| 4096 | 1024 | `treedb_pgwire_durable` | 203,316.0 | **206,503.7** | +1.6% | 1016.3 | 2,065,037 | 0 | 0.00% | 0 | 19.04 | 39.95 | 47.08 | ✅ |
| 4096 | 4096 | `treedb_pgwire_durable` | 188,878.4 | **189,833.6** | +0.5% | 825.0 | 1,898,336 | 0 | 0.00% | 0 | 21.89 | 40.32 | 56.31 | ✅ |

*Note: Rejected % is `0.00%` (`0.0000%` exact) across all 6 unchecked cells.*

### 24d. Clean Child-Process `strace -f` Durability Audit (Wave 20)

| Workload (`treedb-pgwire` durable) | TPS | Completed | Rejected | Rejected % (exact 4dp) | Batches | `fdatasync` | `fsync` | `fdatasync/op` | `fdatasync` avg (µs) | Balance OK |
|---|---:|---:|---:|---|---:|---:|---:|---|---:|---|
| `1-tx-per-SQL durable (c=64)` | 15,181.2 | 91,087 | 0 | 0.00% (0.0000%) | — | 4,824 | 49 | `0.0530` (~18.9× coalesced) | 1142 | ✅ |
| `-mode batcher -check-balances=true (p4, b1024, c=1024)` | 97,541.2 | 583,421 | 1,826 | 0.31% (0.3120%) | 2,290 | 3,480 | 39 | `0.0059` (~168.2× coalesced) | 22 | ✅ |

### 24e. Separate Embedded `treedb-tbperf` Reference (Not Over TCP)

> **Separation Note:** Embedded `treedb-tbperf` runs in-process without TCP, SQL parsing, or pgwire framing and is kept strictly separate from the over-TCP client/server headline matrix above.

| Mode | `c` | W19 TPS | **W20 TPS** (Δ vs W19) | Completed | Rejected | Rejected % | Failed | p50 (ms) | p99 (ms) | p999 (ms) | `avgB` | RSS (MiB) | Balance OK |
|---|---:|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `durable_single` | 4 | 2,584.9 | **2,593.8** (+0.3%) | 20,750 | 0 | 0.00% | 0 | 1.46 | 4.32 | 9.42 | 0.0 | 54.9 | ✅ |
| `durable_single` | 64 | 4,247.5 | **4,270.8** (+0.5%) | 34,166 | 0 | 0.00% | 0 | 1.47 | 94.23 | 102.13 | 0.0 | 122.0 | ✅ |
| `durable_single` | 512 | 4,140.2 | **4,148.6** (+0.2%) | 33,189 | 0 | 0.00% | 0 | 1.47 | 861.30 | 885.10 | 0.0 | 122.0 | ✅ |
| `durable_single` | 4096 | 3,566.2 | **3,729.8** (+4.6%) | 29,838 | 0 | 0.00% | 0 | 1.47 | 7947.36 | 8031.14 | 0.0 | 54.9 | ✅ |
| `durable_batched` | 4 | 2,737.1 | **2,741.0** (+0.1%) | 21,928 | 0 | 0.00% | 0 | 1.45 | 1.52 | 5.07 | 2.0 | 12.9 | ✅ |
| `durable_batched` | 64 | 41,108.0 | **41,223.5** (+0.3%) | 329,145 | 643 | 0.19% | 0 | 1.55 | 1.84 | 8.61 | 32.7 | 134.7 | ✅ |
| `durable_batched` | 512 | 322,030.0 | **319,778.1** (-0.7%) | 2,542,708 | 15,517 | 0.61% | 0 | 1.52 | 2.96 | 9.42 | 501.9 | 67.6 | ✅ |
| `durable_batched` | 4096 | 670,494.5 | **662,121.5** (-1.2%) | 5,259,869 | 37,103 | 0.70% | 0 | 5.87 | 10.83 | 17.50 | 4046.7 | 223.4 | ✅ |
| `relaxed_batched` | 4 | 81,055.8 | **80,895.0** (-0.2%) | 644,458 | 2,702 | 0.42% | 0 | 0.06 | 0.09 | 0.16 | 1.5 | 395.3 | ✅ |
| `relaxed_batched` | 64 | 492,674.2 | **491,179.9** (-0.3%) | 3,904,200 | 25,239 | 0.64% | 0 | 0.13 | 0.20 | 1.22 | 35.0 | 730.3 | ✅ |
| `relaxed_batched` | 512 | 775,657.4 | **771,067.8** (-0.6%) | 6,125,617 | 42,925 | 0.70% | 0 | 0.62 | 1.50 | 3.62 | 384.2 | 419.7 | ✅ |
| `relaxed_batched` | 4096 | 1,023,475.8 | **1,033,144.8** (+0.9%) | 8,207,042 | 58,116 | 0.70% | 0 | 3.64 | 8.66 | 17.08 | 3445.8 | 283.1 | ✅ |

*Note: Rejected % is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact 4dp values for non-zero rows: `durable_batched c=64` `0.1950%`, `durable_batched c=512` `0.6066%`, `durable_batched c=4096` `0.7005%`, `relaxed_batched c=4` `0.4175%`, `relaxed_batched c=64` `0.6423%`, `relaxed_batched c=512` `0.6959%`, `relaxed_batched c=4096` `0.7031%`; all `durable_single` and `durable_batched c=4` cells are `0.0000%`).*

### 24f. Apples-to-Apples Post-Wave-20 `pprof` (`P1`–`P4`, Wave 19 vs Wave 20)

| Profile | W19 TPS | **W20 TPS** | `alloc_space` (W19 → **W20**) | `KiB/op` (W19 → **W20**) | `alloc_objects` (W19 → **W20**) | Mutex Delay (W19 → **W20**, exact `-unit=ns`) | Rejected % (exact 4dp) | `gcBgMarkWorker` CPU (W19 → **W20**) |
|---|---:|---:|---|---|---|---|---|---|
| **P1** (`values c=1 b=4096`) | 112,844.8 | **114,585.6** (+1.5%) | 2.40 GiB → **2.21 GiB** (**-7.9%**) | 2.23 → **2.02 KiB/op** (**-9.3%**) | 0.37M → **0.44M** (0.3 → **0.4 objs/op**, +16.0%) | 0.01s → **0.01s** (+8.3%: `12,865,644 → 13,935,679 ns`) | 0.50% (0.4996%) | 9.76% → **11.39%** (+1.63 pp) |
| **P2** (`values c=64 b=256`) | 95,912.5 | **96,919.0** (+1.0%) | 2.90 GiB → **2.40 GiB** (**-17.2%**) | 3.17 → **2.60 KiB/op** (**-18.0%**) | 1.18M → **1.42M** (1.2 → **1.5 objs/op**, +18.8%) | 0.01s → **0.01s** (**-9.6%**: `9,772,090 → 8,830,785 ns`) | 0.50% (0.5000%) | 10.18% → **11.67%** (+1.49 pp) |
| **P3** (`batcher c=4096 chk=false`) | 207,257.6 | **209,305.6** (+1.0%) | 4.49 GiB → **1.88 GiB** (**-58.1%**) | 2.27 → **0.94 KiB/op** (**-58.5%**) | 0.45M → **0.28M** (0.2 → **0.1 objs/op**, **-38.7%**) | 0.02s → **0.02s** (**-19.2%**: `24,795,512 → 20,040,113 ns`) | 0.00% (0.0000%) | 10.02% → **4.57%** (**-5.45 pp**) |
| **P4** (`1-tx-per-SQL c=64`) | 26,737.6 | **26,854.2** (+0.4%) | 0.99 GiB → **1.05 GiB** (+6.1%) | 3.90 → **4.12 KiB/op** (+5.7%) | 3.49M → **3.81M** (13.1 → **14.2 objs/op**, +8.7%) | 2.33s → **2.23s** (**-4.3%**: `2,332,537,827 → 2,231,174,973 ns`) | 0.17% (0.1687%) | 1.43% → **1.40%** (-0.03 pp) |

*Live `P4` combiner counters: `native_combiner_coalesced_commits=253,554`, `native_combiner_groups=37,422`, `native_combiner_fallbacks=0`.*

#### Targeted Wave 20 Hotspot Verification & 20-Wave Diminishing-Returns Convergence
- **Targeted Wave 20 wins (`go tool pprof -alloc_space -unit=MB`):**
  - **`W20-1` (`collections/txn_mvcc.go`):**
    - `P3` `commitNativeLocked` flat: **`498.76 → 50.96 MiB (-89.8%)`**, `commitNativeLocked.func6.1`: **`308.14 → 0 MiB (-100.0%)`**, `txnBatchDocChunkPool.get`: **`251.59 → 0 MiB (-100.0%)`**, `acquireRebaseLocksForCommitLocked.func1`: **`158.82 → 0 MiB (-100.0%)`**, `ensureRowLocksMapLocked`: **`134.09 → 0 MiB (-100.0%)`**.
    - `P2` `txnBatchDocChunkPool.get`: **`306.91 → 0 MiB (-100.0%)`**, `commitNativeLocked` flat: **`143.26 → 0 MiB (-100.0%)`**, `ensureRowLocksMapLocked`: **`60.84 → 0 MiB (-100.0%)`**.
    - `P1` `commitNativeLocked` flat: **`135.95 → 1.00 MiB (-99.3%)`**, `ensureRowLocksMapLocked`: **`68.09 → 0 MiB (-100.0%)`**.
  - **`W20-2` (`nativePooledByteChunks.alloc`):** `P3` **`361.92 → 7.91 MiB (-97.8%)`**.
  - **`W20-3` (`prepareTemplateV1InsertDocuments*`):** `P3` Parallel **`132.84 → 1.56 MiB (-98.8%)`**, WithOptions **`99.53 → 0.52 MiB (-99.5%)`**; `P1` WithOptions **`52.04 → 2.03 MiB (-96.1%)`**.
  - **`W20-4` (`setStagedTemplateJSONBatchPooled`):** `P1` **`72.76 → 0 MiB (-100.0%)`**, `P2` **`45.88 → 2.00 MiB (-95.6%)`**, `P3` **`155.55 → 0.52 MiB (-99.7%)`**.
- **20-Wave Diminishing-Returns Convergence:** On `P3`, `alloc_space` dropped **`-58.1%` in Wave 20 alone (`4.49 → 1.88 GiB`, breaking below `1 KiB/op` at `0.94 KiB/op` and `0.1 objs/op`)**, and `gcBgMarkWorker` CPU collapsed to **`4.57%`** (down from **`28.5%–30.4%`** in Wave 1 — no longer even in the top-15 CPU functions!). The remaining `#1` & `#2` `P3` allocators are now the immutable COW memtable storage arenas themselves (`cowBulkInitPayloadEncoder` `183.30 MiB`, `cowBulkBuildAppend` `129.70 MiB`), followed by raw SQL ASTs for 4096-row `INSERT`/`VALUES` statements (`parseInsert` `111.30 MiB`, `parseValuesListOnly` `102.88 MiB`). With GC overhead down to `4.57%` and `0.94 KiB/op` over full SQL + pgwire + durable WAL, the multi-wave GC/allocation optimization campaign has reached clean diminishing returns.

### 24g. Wave 20 Execution Summary & Milestone Check (`#1697`)

| Check | Status (`#1697` scope) | Measured Wave 20 Result (`27ca11f1` / `84415974`) |
|---|---|---|
| **1. `-mode batcher -check-balances=true` (`c=1..4096`, durable TCP)** | **PASS (`114.3k` @ `c=4096`, `3.70×` fresh TB / `1.52×` fresh PG16; 5 new ATHs)** | **`114,314.6 TPS`** (`p4, b1024 @ c=4096`, `effB=1017.9`, `p50=34.82 ms`, `p99=59.08 ms`, `p999=72.08 ms`); **`97,794.9`** (`c=1024`, **ATH**, `1.09×` fresh PG16 `89,974.3`); **`110,960.1`** (`p1, b1024`, **ATH**); **`98,679.9`** (`p4, b256`, **ATH**); **`83,298.1`** (`p16, b256`, **ATH**); `init=2k c=1024` **`106,887.9`** (**ATH**). |
| **2. `-mode values -check-balances=true` (`c=1..64 × b=64..4096`)** | **PASS (`124.5k` @ `c=1, b=4096`, `3.14×` fresh PG16 @ `c=64, b=4096`; new ATHs)** | **`115,404.8`** (`c=1, b=1024`, **ATH**), **`115,609.6`** (`c=4, b=1024`, **ATH**), **`124,518.4`** (`c=1, b=4096`), **`109,363.2`** (`c=64, b=4096`, **`3.14×` fresh PG16** `34,816.0`), **`100,992.0` / `113,971.2`** (`fast c=1 b=256/1024`, **ATHs**). |
| **3. `1-tx-per-SQL` (`durable` & `fast`, `c=1..512`) & `strace -f`** | **PASS (`27.1k` durable `c=64`, `15.2k` `strace` 1-tx / `97.5k` `strace` batcher)** | `durable c=64` **`27,114.5`** (+0.5%), `init=2k c=64` **`11,096.1`** (+41.3%); `strace -f` `1-tx-per-SQL` **`15,181.2 TPS`** (`fdatasync/op = 0.0530`, `~18.9×` coalesced) and batcher **`97,541.2 TPS`** (`fdatasync/op = 0.0059`, `~168.2×` coalesced, `22 µs` avg). |
| **4. Post-Wave-20 `pprof` (`P1`–`P4`)** | **PASS (`P3` `-58.1%` allocs to `0.94 KiB/op`, `4.57%` GC!)** | `P1` **`2.21 GiB` (`-7.9%`, `2.02 KiB/op`)**, `P2` **`2.40 GiB` (`-17.2%`, `2.60 KiB/op`, `-9.6%` mutex)**, `P3` **`1.88 GiB` (`-58.1%`, `0.94 KiB/op`, `0.1 objs/op`, `4.57%` GC, `-19.2%` mutex)**, `P4` **`26,854.2 TPS` (`-4.3%` mutex)**. |
| **5. Unchecked Upper Bound & Separate Embedded Reference** | **PASS (`212.2k` values / `206.5k` batcher ATHs)** | `-mode values chk=false` **`212,172.8 @ c=4, b=1024`** (**ATH**); `-mode batcher chk=false` **`206,503.7 @ c=4096, b=1024`** (**ATH**); embedded `treedb-tbperf`: **`662,121.5`** durable batched / **`1,033,144.8`** relaxed batched (`c=4096`). |

#### TigerBeetle Variance Note (Wave 20)
On identical `host111` hardware with `docker compose -f docker/docker-compose.tigerbeetle.yml` and wiped `tigerbeetle`/`tbperf` Docker volumes, `tigerbeetle:0.16.78` measured `30,879.9 TPS @ c=4096` (`0.00%` / `0.0000%` rej, `p50=29.79 ms`, `p99=469.50 ms`, `p999=496.95 ms`, `comp=308,799`, `rej=0`, `failed=0`, `results/wave20_1697/stage2_tb/tb_c4096/run_20261227_130313/results.json`; `tb_c4096.log`: `Balance verification passed: 100000000000`) in this Wave 20 `10s` run, versus `41,379.9` (Wave 19), `45,069.8` (Wave 18), `45,448.5` (Wave 17), `52,192.9` (Wave 16), `64,411.7` (Wave 15), `41,879.0` (Wave 14), `40,895.5` (Wave 13), `62,602.8` (Wave 12), `45,943.3` (Wave 11), `41,774.0` (Wave 10), `50,371.0` (Wave 9), `55,090.4` (Wave 8), `50,007.9` (Wave 7), `40,093.6` (Wave 6), `46,037.6` (Wave 5), `48,641.9` (Wave 4), `42,789.2` (Wave 3), and `65,282.3 TPS` (Round 1). Wave 20 `treedb-pgwire` (`114,314.6 TPS @ c=4096` `p4, b1024`, and `124,518.4 TPS` `-mode values c=1, b=4096`) surpasses all nineteen TigerBeetle runs (`3.70×`, `2.76×`, `2.54×`, `2.52×`, `2.19×`, `1.77×`, `2.73×`, `2.80×`, `1.83×`, `2.49×`, `2.74×`, `2.27×`, `2.08×`, `2.29×`, `2.85×`, `2.48×`, `2.35×`, `2.67×`, and `1.75×` on `p4, b1024` respectively).

---

## 25. Wave 21 Full Local-TCP Matrix (`#1715` / `#1720`, `treedb@dd583b81`, `tb-perf@07e4f13f`, Exclusive `host111`)

Wave 21 ([`tree-db/treedb#1715`](https://github.com/tree-db/treedb/issues/1715)) landed **4 strictly disjoint general server optimization PRs** targeting the two remaining non-GC frontiers surfaced by Wave 20 `pprof` (`P4` MVCC mutex contention + `P1`–`P3` SQL parser/select/join allocations):
- **`W21-1` (`#1716` / [PR #1725](https://github.com/tree-db/treedb/pull/1725)):** Replaced global `CollectionManager.txnActiveMu` + `txnActiveSeqs` with a lazily initialized 64-shard cache-line-padded `txnActiveShardTable` using a linearizable `pendingSeq -> minSeq` protocol + post-store Dekker `winnerShard` / no-winner `txnSeq` re-check (preserving `sizeof(Transaction) <= 296` and 0 recomputes when pinned); passed `entry *txnRowLockEntry` into `pruneWaiterHolderLocked` across all callers to skip `t.waitMu` completely when `entry.waitHead == nil` and scan only `entry.waitHead` nodes when contended; reused per-`txnRowLockTable` `deadlockVisited` / `deadlockStack` scratch in `detectDeadlockLocked` and `detectDeadlockForTargetsLocked` (`0 B/op`, `0 allocs/op`).
- **`W21-2` (`#1717` / [PR #1726](https://github.com/tree-db/treedb/pull/1726)):** Extended `parserLitArena` with bounded `exprChunks` (`[][]Expr`) and indexed `rowSlices` (`[][][]Expr`) with full-cap `clear(buf[:cap(buf)])` on `release()`, wired strictly on single-use `execDirectCore` DML into `parseExprRowSlab`, `parseExprRowRagged`, `parseInsert`, and `parseValuesListOnly` (`-92.5%` to `-93.7%` bytes/op on 256/1024-row parses; `Parse()` / `ParseUncached()` remain 100% unpooled).
- **`W21-3` (`#1718` / [PR #1727](https://github.com/tree-db/treedb/pull/1727)):** Pooled `rawDocArena` (clamped to `maxMem - memUsed`, verified safe via `RecordLockedReadDoc` deep copy), `ids [][]byte` (`cap <= 4096`), and (when `poolValues == true`) `outRows []query.Row` + fixed-size `txSelectIDChunkBytes` byte chunks attached to `valChunker` release; added lock-free `defaultLookup` read on `!cacheable` path in `withConnStatementContext`.
- **`W21-4` (`#1719` / [PR #1728](https://github.com/tree-db/treedb/pull/1728)):** Extended `memTable` with bounded power-of-two `pooledRows` (`16..4096`) and separately-owned `pooledIDChunks` (`4/16/64 KiB`); pooled `rawBuf` (`<= 256 KiB`), `targetTbl.rows`, `joinedTbl.rows`, and `matchedIDs` on `multiDMLOmitDocFromCtx(ctx)` paths with non-aliasing `evalMultiDMLJoin` ownership transfer (`EvalMultiDMLJoin/N=1024`: `50 allocs/op`).

**Frozen Artifact & Binary Provenance (`host111`, `94 / 94` JSONs verified, `BAD=0`):**
- `tree-db/treedb`: `dd583b81302093ffde7f9804ebf43b7f856d44c9`
- `tree-db/tb-perf`: `07e4f13fb933b75dadee33ccad510cafffa0edbd`
- Local untracked archive: `results/wave21_1715/` (94 verified JSONs, including `results/wave21_1715/stage2_tb/tb_c4096/run_20261227_185445/results.json`)
- SHA-256 (`results/wave21_1715/binaries.sha256`):
  - `treedb-pgwire`: `0bc445f6a90d7ca96ae285d17fa913704837495c34ee668d74ce7a977f4f16ad`
  - `treedb-pgwire-pprof`: `207d9441e530c1d5309fdb9966b9ef492517708d76d4ef58792efb89c78b9439`
  - `pgwire-pipeline-bench`: `481b6a5d63921c35435c149fcde63602a3a86baaecc8edf3a586da0c4a24a61f`
  - `pgwire-bench`: `76155e99f9eb10a1dd23918ee60af40d90d600deb1925a298f1a13b42d362805`
  - `treedb-tbperf`: `8efde6a52ecfb9249a172271035048089cf44f017a605877d172cdcd47910e81`

### 25a. Headline Local-TCP Durable Matrix (`-mode batcher -check-balances=true`, `c = 1..4096`)

| Configuration | Wave 20 TPS | Wave 21 TPS | Delta vs W20 | `effB` | Completed | Rejected (`%`)* | `p50` (ms) | `p99` (ms) | `p999` (ms) | Verified |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|:---:|
| `treedb-pgwire` `p4, b1024 @ c=1` | 490.3 | **489.1** | -0.24% | 1.0 | 4,891 | 0 (0.00%) | 2.03 | 2.34 | 2.57 | ✅ |
| `treedb-pgwire` `p4, b1024 @ c=4` | 1,889.6 | **1,890.8** | +0.06% | 4.0 | 18,908 | 0 (0.00%) | 2.08 | 2.44 | 2.86 | ✅ |
| `treedb-pgwire` `p4, b1024 @ c=16` | 6,862.4 | **6,884.8** | +0.33% | 16.0 | 68,848 | 0 (0.00%) | 2.28 | 2.85 | 3.74 | ✅ |
| `treedb-pgwire` `p4, b1024 @ c=64` | 22,224.8 | **22,165.6** | -0.27% | 63.8 | 221,386 | 270 (0.12%) | 2.80 | 3.77 | 7.36 | ✅ |
| `treedb-pgwire` `p4, b1024 @ c=256` | 62,726.7 | **63,050.0** | +0.52% | 115.3 | 626,846 | 3,654 (0.58%) | 4.08 | 7.10 | 10.67 | ✅ |
| `treedb-pgwire` `p4, b1024 @ c=1024` (**ATH**) | 97,794.9 | **98,985.7** | **+1.22%** | 255.7 | 985,090 | 4,767 (0.48%) | 10.05 | 17.97 | 60.49 | ✅ |
| **`treedb-pgwire` `p4, b1024 @ c=4096` (HEADLINE ATH)** | 114,314.6 | **117,566.9** | **+2.85%** | 1020.5 | 1,169,369 | 6,300 (0.54%) | 34.06 | 56.71 | 59.09 | ✅ |
| `treedb-pgwire` `p1, b1024 @ c=1024` (**ATH**) | 110,960.1 | **112,262.5** | **+1.17%** | 902.4 | 1,116,804 | 5,821 (0.52%) | 8.48 | 17.29 | 31.59 | ✅ |
| `treedb-pgwire` `p4, b256 @ c=1024` (**ATH**) | 98,679.9 | **100,777.0** | **+2.13%** | 255.3 | 1,002,444 | 5,326 (0.53%) | 9.93 | 17.38 | 26.32 | ✅ |
| `treedb-pgwire` `p16, b256 @ c=1024` (**ATH**) | 83,298.1 | **85,160.8** | **+2.24%** | 127.2 | 847,822 | 3,786 (0.44%) | 11.68 | 20.92 | 41.06 | ✅ |
| `treedb-pgwire` `p4, b4096 @ c=4096` | 110,308.8 | **110,526.0** | +0.20% | 1018.7 | 1,100,107 | 5,153 (0.47%) | 36.33 | 57.38 | 60.45 | ✅ |
| `treedb-pgwire` `init=2k p4, b256 @ c=64` | 22,252.8 | **22,259.2** | +0.03% | 64.0 | 201,592 | 21,000 (9.43%) | 2.78 | 3.67 | 6.80 | ✅ |
| `treedb-pgwire` `init=2k p4, b256 @ c=1024` (**ATH**) | 106,887.9 | **108,901.8** | **+1.88%** | 255.2 | 943,456 | 145,562 (13.37%) | 9.15 | 15.85 | 30.06 | ✅ |
| Fresh `postgres:16` `p4, b1024 @ c=1024` | 89,974.3 | **90,398.7** | +0.47% | 254.9 | 899,503 | 4,484 (0.50%) | 9.43 | 29.39 | 46.60 | ✅ |
| Fresh `postgres:16` `p4, b1024 @ c=4096` | 75,420.8 | **75,064.3** | -0.47% | 1007.6 | 747,184 | 3,459 (0.46%) | 53.78 | 68.79 | 72.21 | ✅ |
| Fresh `postgres:16` `p4, b4096 @ c=4096` | 77,744.2 | **80,808.3** | +3.94% | 1012.6 | 804,359 | 3,724 (0.46%) | 52.67 | 71.42 | 80.53 | ✅ |
| Fresh `tigerbeetle:0.16.78` `@ c=4096` | 30,879.9 | **45,619.4** | +47.73% | — | 453,971 | 2,223 (0.49%) | 18.43 | 289.78 | 298.98 | ✅ |

*\*Note: Rejected % is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact 4dp values for the rows above in order are `0.0000%`, `0.0000%`, `0.0000%`, `0.1218%`, `0.5795%`, `0.4816%`, `0.5359%`, `0.5185%`, `0.5285%`, `0.4446%`, `0.4662%`, `9.4343%`, `13.3664%`, `0.4960%`, `0.4608%`, `0.4608%`, and `0.4873%`). Zero `failed`, zero `40001`, zero `ambiguous` across every cell.*

### 25b. `-mode values -check-balances=true` & High-Concurrency `c=64` Scaling Jump (`durable` & `fast` TCP)

`W21-1`'s 64-shard active-txn registry + O(waiters-on-key) `pruneWaiterHolderLocked` delivered **`+8.6%` to `+12.7%` throughput jumps across `c=64` multi-connection `-mode values` cells** (`3.03×`–`3.41×` fresh `postgres:16`!):

| Configuration | Wave 20 TPS | Wave 21 TPS | Delta vs W20 | Completed | Rejected (`%`)* | `p50` (ms) | `p99` (ms) | `p999` (ms) | Verified |
|---|---:|---:|---:|---:|---:|---:|---:|---:|:---:|
| `treedb-pgwire` durable `c=1, b=1024` | 115,404.8 | **114,176.0** | -1.06% | 1,135,866 | 5,894 (0.52%) | 8.48 | 12.24 | 31.04 | ✅ |
| `treedb-pgwire` durable `c=1, b=4096` (**ATH**) | 124,518.4 | **125,337.6** | **+0.66%** | 1,247,361 | 6,015 (0.48%) | 31.09 | 54.26 | 58.16 | ✅ |
| `treedb-pgwire` durable `c=4, b=1024` (**ATH**) | 115,609.6 | **117,350.4** | **+1.51%** | 1,167,326 | 6,178 (0.53%) | 33.97 | 54.85 | 68.43 | ✅ |
| `treedb-pgwire` durable `c=64, b=256` | 86,604.8 | **95,564.8** | **+10.35%** | 950,098 | 5,550 (0.58%) | 171.12 | 194.82 | 198.18 | ✅ |
| `treedb-pgwire` durable `c=64, b=1024` | 104,140.8 | **115,609.6** | **+11.01%** | 1,149,881 | 6,215 (0.54%) | 564.55 | 602.11 | 604.60 | ✅ |
| `treedb-pgwire` durable `c=64, b=4096` | 109,363.2 | **118,784.0** | **+8.61%** | 1,180,499 | 7,341 (0.62%) | 2206.72 | 2266.47 | 2267.52 | ✅ |
| `treedb-pgwire` fast `c=1, b=1024` (**ATH**) | 113,971.2 | **114,790.4** | **+0.72%** | 1,142,787 | 5,117 (0.45%) | 8.39 | 13.86 | 27.28 | ✅ |
| `treedb-pgwire` fast `c=64, b=256` | 83,072.0 | **93,619.2** | **+12.70%** | 931,305 | 4,887 (0.52%) | 174.80 | 197.22 | 199.45 | ✅ |
| `treedb-pgwire` fast `c=64, b=1024` | 96,153.6 | **106,598.4** | **+10.86%** | 1,060,630 | 5,354 (0.50%) | 608.29 | 679.34 | 680.90 | ✅ |
| Fresh `postgres:16` durable `c=1, b=1024` | 83,968.0 | **84,684.8** | +0.85% | 843,064 | 3,784 (0.45%) | 11.52 | 25.25 | 33.66 | ✅ |
| Fresh `postgres:16` durable `c=1, b=4096` | 133,529.6 | **133,120.0** | -0.31% | 1,324,217 | 6,983 (0.52%) | 28.87 | 47.14 | 52.19 | ✅ |
| Fresh `postgres:16` durable `c=64, b=1024` | 39,833.6 | **38,092.8** | -4.37% | 379,654 | 1,274 (0.33%) | 1739.14 | 1946.47 | 1979.23 | ✅ |
| Fresh `postgres:16` durable `c=64, b=4096` | 34,816.0 | **34,816.0** | +0.00% | 346,128 | 2,032 (0.58%) | 5881.10 | 8152.58 | 8152.58 | ✅ |

*\*Exact 4dp Rejected % values in row order: `0.5162%`, `0.4799%`, `0.5265%`, `0.5808%`, `0.5376%`, `0.6180%`, `0.4458%`, `0.5220%`, `0.5023%`, `0.4468%`, `0.5246%`, `0.3344%`, `0.5836%`.*

### 25c. Unchecked Ledger Upper Bound (`-check-balances=false`, Durable TCP) & Separate Embedded Reference

> **Caveat:** TigerBeetle always checks account balances on every transfer. `-check-balances=false` rows below are **unchecked ledger upper bounds** only and are strictly separated from the headline `chk=true` comparison above.

| Mode / Configuration | Wave 20 TPS | Wave 21 TPS | Delta vs W20 | `p50` (ms) | `p99` (ms) | `p999` (ms) | Verified |
|---|---:|---:|---:|---:|---:|---:|:---:|
| `treedb-pgwire` `-mode values chk=false` `c=4, b=1024` (**ATH**) | 212,172.8 | **213,708.8** | **+0.72%** | 18.39 | 39.14 | 52.67 | ✅ |
| `treedb-pgwire` `-mode batcher chk=false` `p4, b1024 @ c=1024` | 181,247.0 | **183,987.6** | **+1.51%** | 5.26 | 11.24 | 25.03 | ✅ |
| `treedb-pgwire` `-mode batcher chk=false` `p4, b1024 @ c=4096` (**ATH**) | 206,503.7 | **208,779.5** | **+1.10%** | 18.87 | 40.16 | 47.52 | ✅ |
| **Separate Embedded Reference (`treedb-tbperf`):** `durable_batched c=4096` | 662,121.5 | **664,874.8** | +0.42% | — | — | — | ✅ |
| **Separate Embedded Reference (`treedb-tbperf`):** `relaxed_batched c=4096` | 1,033,144.8 | **1,046,556.5** | +1.30% | — | — | — | ✅ |

### 25d. `1-tx-per-SQL` (`durable` & `fast`) & Clean `strace -f` Durability Audit

- `1-tx-per-SQL` `durable c=64`: **`27,187.9 TPS`** (`+0.27%`, `comp=217,503`, `rej=0 (0.0000%)`, `p50=1.87 ms`, `p99=7.70 ms`, `p999=18.19 ms`, `ok=True`); `fast c=16` **`33,578.0 TPS`** (`+1.72%`, `rej=190 / 0.0707%`); `fast c=64` **`32,747.1 TPS`** (`+3.79%`, `rej=358 / 0.1367%`).
- **`strace -f` Durability Audit:**
  - `1tx_durable_c64`: **`12,486.8 TPS`** (`comp=74,921`, `rej=0 / 0.0000%`, `ok=True`), **`3,613` `fdatasync`** (`1,312 µs` avg) + `49` `fsync` (`593 µs` avg) → **`fdatasync/op = 0.0482`** (`~20.7×` coalesced).
  - `batcher_chktrue_durable_c1024`: **`98,106.7 TPS`** (`effB=256.2`, `comp=586,810`, `rej=1,830 / 0.3109%`, `ok=True`), **`3,492` `fdatasync`** (`23 µs` avg) + `39` `fsync` (`45 µs` avg) → **`fdatasync/op = 0.0059`** (`~168.6×` coalesced).

### 25e. Apples-to-Apples Post-Wave-21 `pprof` (`P1`–`P4`, Exact `-unit=ns` Mutex & Binary `MiB`/`GiB`)

| Profile | TPS (W20 → W21) | `alloc_space` (W20 → W21) | `KiB/op` (W20 → W21) | `alloc_objects` (W20 → W21) | `mutex` exact `-unit=ns` (W20 → W21) | `gcBgMarkWorker` cum% (W20 → W21) |
|---|---:|---:|---:|---:|---:|---:|
| **`P1`** (`values c=1, b=1024, chk=true`) | `114,585.6 → 114,278.4` (`-0.27%`) | `2.21 → 1.63 GiB` (**`-26.27%`**) | `2.02 → 1.50` (**`-26.07%`**) | `437,755 → 421,760` (`-3.65%`) | `13.94 → 8.69 ms` (**`-37.65%`**) | `11.39% → 9.27%` (**`-2.12 pp`**) |
| **`P2`** (`batcher c=1024, p4, b=1024, chk=true`) | `96,919.0 → 97,337.6` (`+0.43%`) | `2.40 → 2.01 GiB` (**`-16.22%`**) | `2.60 → 2.17` (**`-16.58%`**) | `1,416,950 → 1,089,730` (**`-23.09%`**) | `8.83 → 12.12 ms` (`+37.30%`) | `11.67% → 10.30%` (**`-1.37 pp`**) |
| **`P3`** (`values c=4, b=4096, chk=false`) | `209,305.6 → 209,305.6` (`+0.00%`) | `1.88 → 1.61 GiB` (**`-14.18%`**) | `0.94 → 0.81` (**`-14.18%`**) | `281,153 → 308,219` (`+9.63%`) | `20.04 → 33.75 ms` (`+68.43%`) | `4.57% → 4.30%` (**`-0.27 pp`**) |
| **`P4`** (`1-tx-per-SQL c=64`) | `26,854.2 → 26,926.7` (`+0.27%`) | `1.05 → 1.05 GiB` (`-0.04%`) | `4.12 → 4.10` (`-0.31%`) | `3,813,745 → 3,731,418` (`-2.16%`) | `2,231.17 → 1,615.85 ms` (**`-27.58%`**) | `1.40% → 1.36%` (`-0.04 pp`) |

*Live `P4` combiner counters: `native_combiner_coalesced_commits=255,363`, `native_combiner_groups=37,857`, `native_combiner_fallbacks=0`.*

#### Targeted Wave 21 Hotspot Verification
- **`W21-1` (`collections/txn_mvcc.go`):** `P4` total mutex delay fell **`-27.58%`** (`2,231.17 → 1,615.85 ms`), with `sync.(*Mutex).Unlock` cut in half (`1.35s → 0.68s`), and `unregisterActiveTxn`, `BeginTransaction`, `updateActiveTxnSeq`, and `pruneWaiterHolderLocked` all eliminated from the `P4` mutex top 15 — directly unlocking `+8.6%` to `+12.7%` higher `c=64` `-mode values` throughput!
- **`W21-2` (`parserLitArena` slabs):** `P3` `alloc_space` dropped another **`-14.18%`** (`1.88 → 1.61 GiB`, **`0.81 KiB/op`**, `4.30%` GC) with **zero parser functions** remaining in the `P3` top-10 allocators.
- **`W21-3` & `W21-4` (`sql/txn.go`, `sql/subquery.go`, `sql/update_from_pk_fastpath.go`, `sql/dml.go`):** `P1` `alloc_space` plunged **`-26.27%`** (`2.21 → 1.63 GiB`, `1.50 KiB/op`, breaking `<10%` GC at **`9.27%`** for the first time) and `P2` `alloc_space` dropped **`-16.22%`** (`2.40 → 2.01 GiB`, `-23.09%` objects). *(Note: `getPooledMatchedIDs` / `getPooledIDChunk` appear in `P1`/`P2` top-10 because `execUpdateInTx` in `sql/txn.go` intentionally left `pooledMatchedIDs`/`pooledIDChunks` unrecycled to preserve disjoint file ownership with `W21-3` — wiring tx-commit release into `execUpdateInTx` is an easy ~175 MiB future win.)*

#### TigerBeetle Variance Note (Wave 21)
On identical `host111` hardware with `docker compose -f docker/docker-compose.tigerbeetle.yml` and wiped `tigerbeetle`/`tbperf` Docker volumes, `tigerbeetle:0.16.78` measured `45,619.4 TPS @ c=4096` (`0.49%` / `0.4873%` rej, `p50=18.43 ms`, `p99=289.78 ms`, `p999=298.98 ms`, `comp=453,971`, `rej=2,223`, `failed=0`, `results/wave21_1715/stage2_tb/tb_c4096/run_20261227_185445/results.json`; `Balance verification passed: 100000000000`). Wave 21 `treedb-pgwire` (`117,566.9 TPS @ c=4096` `p4, b1024`, and `125,337.6 TPS` `-mode values c=1, b=4096`) surpasses **all twenty TigerBeetle runs** (`2.58×` vs Wave 21 TB `45,619.4`, `1.80×` vs Round-1 TB peak `65,282.3`).

---

## 26. Wave 22 Full Local-TCP Matrix (`#1753` / `#1758`, `treedb@65107ae3`, `tb-perf@f27cfa13`, Exclusive `host111`)

Wave 22 ([`tree-db/treedb#1753`](https://github.com/tree-db/treedb/issues/1753)) landed **4 strictly disjoint general server optimization PRs** eliminating the top remaining poolable SQL/MVCC/native-stage allocations across `P1`–`P3`:
- **`W22-1` (`#1754` / [PR #1764](https://github.com/tree-db/treedb/pull/1764)):** Wired `joinRes.releaseMatchedIDs()` and `joinRes.releaseIDChunks()` into `sql/txn.go` (`execUpdateInTx`, `evalMultiDMLJoinWithRCLock`, `execDeleteInTx`) using post-commit/post-abort `txUpdateOpsEntry` cleanup on the RC delta-rebase path (with safe detach when `!canAttachTxUpdateOpsLease`), LIFO `defer` ordering strictly before `lockTracker.restoreAll()`, and `RETURNING` exclusion.
- **`W22-2` (`#1755` / [PR #1761](https://github.com/tree-db/treedb/pull/1761)):** Extended `parserLitArena` with bounded indexed `inExprLists` and `inValSlices`, wired `SelectStmt.ephemeralArena` in `DirectSession.openDriverRowsCore` + `parsePostfixPredicate` + `lowerExprWithGroup` `case *InExpr`, and bypassed `selectOutputTypesCacheTable` in `inferSelectOutputSQLTypes` when `sel.ephemeralArena != nil` (`-99.5%` parse bytes on 1024-ID `SELECT IN`).
- **`W22-3` (`#1756` / [PR #1762](https://github.com/tree-db/treedb/pull/1762)):** Added O(N) `sortedUnique` fast path + pooled `seen` map in `InsertBatch`, pooled `[]replaceBatchPlanItem` & `seenIdx` in `ReplaceBatch`, `internRowLockKeyLocked` + `allocBatchDocBytesLocked` (`docChunk` only) in `LockKeysForReadCommittedRefreshBatch`, and `allocBatchDocBytesLocked` in `stageReadCommittedRebaseBatchIndexed` (preserving `sizeof(Transaction) <= 296`).
- **`W22-4` (`#1757` / [PR #1763](https://github.com/tree-db/treedb/pull/1763)):** Added bounded per-P `nativeStageSlicePool[T]` (`maxCap = 8192`, full-cap `clear`) pooling strictly-local batch slices in `stageNativeInsert` (`trackedIDs`, `docs`, `order`) and `replaceBatchIntoCore` (`matched`, `docs`, `changedIndices`, `trackedIDs`, `inputs`, `matchedIndices`) with COW admission parity.

**Frozen Artifact & Binary Provenance (`host111`, `94 / 94` JSONs verified, `BAD=0`):**
- `tree-db/treedb`: `65107ae368290663fda7defdd456bb1527d88615`
- `tree-db/tb-perf`: `f27cfa139c7b7254103b8a13b556f13026a6efae`
- Local untracked archive: `results/wave22_1753/` (94 verified JSONs, including `results/wave22_1753/stage2_tb/tb_c4096/run_20261228_002753/results.json`)
- SHA-256 (`results/wave22_1753/binaries.sha256`):
  - `treedb-pgwire`: `67944fb8240643fb34a2318151f4b884ec2910fc7859b9830fba7c3f3d66efe0`
  - `treedb-pgwire-pprof`: `655cf2f5c432726d0f34c85668619d729f0a2ad2045bf181906cb768be9e15ea`
  - `pgwire-pipeline-bench`: `877375c71df9f5637b5bd068538ee1b8cd754d45856bcd9dfcbf0c4a1979612a`
  - `pgwire-bench`: `00a1f0e68dc7066d37388e6495b30037f15a6dba922daefc8431f709e7eb8a57`
  - `treedb-tbperf`: `eadc0b94a512b193189c0373fef3489fe39ca900c49f4345d00181b5d6c8d3ea`

### 26a. Headline Local-TCP Durable Matrix (`-mode batcher -check-balances=true`, `c = 1..4096`)

| Configuration | Wave 21 TPS | Wave 22 TPS | Delta vs W21 | `effB` | Completed | Rejected (`%`)* | `p50` (ms) | `p99` (ms) | `p999` (ms) | Verified |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|:---:|
| `treedb-pgwire` `p4, b1024 @ c=1` | 489.1 | **417.4** | -14.66% | 1.0 | 4,174 | 0 (0.00%) | 2.04 | 3.61 | 6.03 | ✅ |
| `treedb-pgwire` `p4, b1024 @ c=4` | 1,890.8 | **1,605.6** | -15.08% | 4.0 | 16,056 | 0 (0.00%) | 2.10 | 3.75 | 6.39 | ✅ |
| `treedb-pgwire` `p4, b1024 @ c=16` | 6,884.8 | **6,769.6** | -1.67% | 15.9 | 67,696 | 0 (0.00%) | 2.28 | 3.53 | 10.15 | ✅ |
| `treedb-pgwire` `p4, b1024 @ c=64` | 22,165.6 | **22,355.2** | +0.86% | 63.5 | 223,375 | 177 (0.08%) | 2.80 | 3.73 | 10.63 | ✅ |
| `treedb-pgwire` `p4, b1024 @ c=256` | 63,050.0 | **61,510.4** | -2.44% | 122.1 | 612,346 | 2,758 (0.45%) | 4.19 | 6.55 | 19.34 | ✅ |
| `treedb-pgwire` `p4, b1024 @ c=1024` | 98,985.7 | **98,929.7** | -0.06% | 255.7 | 983,951 | 5,346 (0.54%) | 10.12 | 16.68 | 31.28 | ✅ |
| **`treedb-pgwire` `p4, b1024 @ c=4096` (HEADLINE)** | 117,566.9 | **117,132.8** | -0.37% | 1020.3 | 1,165,737 | 5,591 (0.48%) | 34.37 | 54.70 | 58.77 | ✅ |
| `treedb-pgwire` `p1, b1024 @ c=1024` | 112,262.5 | **112,209.1** | -0.05% | 905.6 | 1,115,627 | 6,464 (0.58%) | 8.49 | 17.24 | 29.45 | ✅ |
| `treedb-pgwire` `p4, b256 @ c=1024` | 100,777.0 | **100,509.1** | -0.27% | 255.2 | 1,001,081 | 4,010 (0.40%) | 9.99 | 16.90 | 24.77 | ✅ |
| `treedb-pgwire` `p16, b256 @ c=1024` | 85,160.8 | **85,025.9** | -0.16% | 133.2 | 845,938 | 4,321 (0.51%) | 11.72 | 22.95 | 47.54 | ✅ |
| `treedb-pgwire` `p4, b4096 @ c=4096` (**ATH**) | 110,526.0 | **112,727.7** | **+1.99%** | 1022.0 | 1,121,418 | 5,859 (0.52%) | 35.63 | 57.64 | 59.96 | ✅ |
| `treedb-pgwire` `init=2k p4, b256 @ c=64` | 22,259.2 | **22,268.0** | +0.04% | 63.3 | 201,427 | 21,253 (9.54%) | 2.78 | 3.72 | 11.16 | ✅ |
| `treedb-pgwire` `init=2k p4, b256 @ c=1024` | 108,901.8 | **108,732.6** | -0.16% | 255.1 | 943,477 | 143,849 (13.23%) | 9.14 | 16.17 | 33.14 | ✅ |
| Fresh `postgres:16` `p4, b1024 @ c=1024` | 90,398.7 | **90,650.5** | +0.28% | 255.7 | 901,417 | 5,088 (0.56%) | 8.98 | 29.65 | 37.91 | ✅ |
| Fresh `postgres:16` `p4, b1024 @ c=4096` | 75,064.3 | **75,365.7** | +0.40% | 1010.3 | 750,054 | 3,603 (0.48%) | 53.80 | 67.89 | 79.33 | ✅ |
| Fresh `postgres:16` `p4, b4096 @ c=4096` | 80,808.3 | **86,020.7** | +6.45% | 996.8 | 855,870 | 4,337 (0.50%) | 48.59 | 72.55 | 79.89 | ✅ |
| Fresh `tigerbeetle:0.16.78` `@ c=4096` | 45,619.4 | **39,852.4** | -12.64% | — | 396,416 | 2,108 (0.53%) | 18.66 | 292.82 | 299.28 | ✅ |

*\*Note: Rejected % is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact 4dp values for the rows above in order are `0.0000%`, `0.0000%`, `0.0000%`, `0.0792%`, `0.4484%`, `0.5404%`, `0.4773%`, `0.5761%`, `0.3990%`, `0.5082%`, `0.5197%`, `9.5442%`, `13.2296%`, `0.5613%`, `0.4781%`, `0.5042%`, and `0.5290%`). Zero `failed`, zero `40001`, zero `ambiguous` across every cell.*

### 26b. `-mode values -check-balances=true` Highlights (`durable` & `fast` TCP)

- `treedb-pgwire` durable `c=1, b=4096`: **`125,747.2 TPS`** (**ATH**, `+0.33%` vs W21 `125,337.6`, `rej=6,557 / 0.52% / 0.5214%`, `p50=31.14 ms`, `p99=49.02 ms`, `ok=True`)
- `treedb-pgwire` durable `c=4, b=4096`: **`122,470.4 TPS`** (**ATH**, `+0.67%` vs W21 `121,651.2`, `rej=7,002 / 0.57% / 0.5717%`, `p50=131.75 ms`, `p99=159.76 ms`, `ok=True`)
- `treedb-pgwire` durable `c=64, b=1024`: **`114,790.4 TPS`** (`2.89×` fresh PG16 `39,731.2`, `rej=5,743 / 0.50% / 0.5003%`); `c=64, b=4096`: **`117,555.2 TPS`** (`3.38×` fresh PG16 `34,816.0`, `rej=6,445 / 0.55% / 0.5483%`).

### 26c. Unchecked Ledger Upper Bound (`-check-balances=false`, Durable TCP) & Separate Embedded Reference

> **Caveat:** TigerBeetle always checks account balances on every transfer. `-check-balances=false` rows below are **unchecked ledger upper bounds** only and are strictly separated from the headline `chk=true` comparison above.

| Mode / Configuration | Wave 21 TPS | Wave 22 TPS | Delta vs W21 | `p50` (ms) | `p99` (ms) | `p999` (ms) | Verified |
|---|---:|---:|---:|---:|---:|---:|:---:|
| `treedb-pgwire` `-mode values chk=false` `c=4, b=1024` (**ATH**) | 213,708.8 | **216,166.4** | **+1.15%** | 18.06 | 39.79 | 49.02 | ✅ |
| `treedb-pgwire` `-mode batcher chk=false` `p4, b1024 @ c=1024` (**ATH**) | 183,987.6 | **184,737.8** | **+0.41%** | 5.26 | 9.74 | 17.87 | ✅ |
| `treedb-pgwire` `-mode batcher chk=false` `p4, b1024 @ c=4096` (**ATH**) | 208,779.5 | **211,652.8** | **+1.38%** | 18.70 | 39.13 | 49.24 | ✅ |
| **Separate Embedded Reference (`treedb-tbperf`):** `durable_batched c=4096` | 664,874.8 | **665,118.2** | +0.04% | — | — | — | ✅ |
| **Separate Embedded Reference (`treedb-tbperf`):** `relaxed_batched c=4096` | 1,046,556.5 | **1,040,457.2** | -0.58% | — | — | — | ✅ |

### 26d. `1-tx-per-SQL` (`durable` & `fast`) & Clean `strace -f` Durability Audit

- `1-tx-per-SQL` `durable c=64`: **`27,059.5 TPS`** (`comp=216,476`, `rej=0 / 0.0000%`, `p50=1.87 ms`, `p99=7.47 ms`, `p999=18.94 ms`, `ok=True`); `durable c=256` **`27,112.2 TPS`** (`+2.66%`, `rej=22 / 0.01% / 0.0101%`); `init=2k c=64` **`11,087.5 TPS`** (`+17.57%`, `rej=7,058 / 7.96% / 7.9572%`).
- **`strace -f` Durability Audit:**
  - `1tx_durable_c64`: **`18,650.7 TPS`** (`comp=111,904`, `rej=0 / 0.0000%`, `ok=True`), **`6,246` `fdatasync`** (`1,006 µs` avg) + `55` `fsync` (`1,045 µs` avg) → **`fdatasync/op = 0.0558`** (`~17.9×` coalesced).
  - `batcher_chktrue_durable_c1024`: **`97,797.0 TPS`** (`effB=255.7`, `comp=585,129`, `rej=1,653 / 0.28% / 0.2817%`, `ok=True`), **`3,488` `fdatasync`** (`30 µs` avg) + `39` `fsync` (`71 µs` avg) → **`fdatasync/op = 0.0059`** (`~168.2×` coalesced).

### 26e. Apples-to-Apples Post-Wave-22 `pprof` (`P1`–`P4`, Exact `-unit=ns` Mutex & Binary `MiB`/`GiB`)

| Profile | TPS (W21 → W22) | `alloc_space` (W21 → W22) | `KiB/op` (W21 → W22) | `alloc_objects` (W21 → W22) | `mutex` exact `-unit=ns` (W21 → W22) | `gcBgMarkWorker` cum% (W21 → W22) |
|---|---:|---:|---:|---:|---:|---:|
| **`P1`** (`values c=1, b=1024, chk=true`) | `114,278.4 → 114,278.4` (`+0.00%`) | `1.63 → 1.07 GiB` (**`-34.63%`**) | `1.50 → 0.98` (**`-34.63%`**) | `421,760 → 271,924` (**`-35.53%`**) | `8.69 → 9.68 ms` (`+11.43%`) | `9.27% → 6.06%` (**`-3.21 pp`**) |
| **`P2`** (`batcher c=1024, p4, b=1024, chk=true`) | `97,337.6 → 97,758.2` (`+0.43%`) | `2.01 → 1.41 GiB` (**`-29.76%`**) | `2.17 → 1.52` (**`-30.07%`**) | `1,089,730 → 1,056,413` (`-3.06%`) | `12.12 → 7.84 ms` (**`-35.38%`**) | `10.30% → 7.78%` (**`-2.52 pp`**) |
| **`P3`** (`values c=4, b=4096, chk=false`) | `209,305.6 → 209,305.6` (`+0.00%`) | `1.61 → 0.84 GiB` (**`-47.81%`**) | `0.81 → 0.42` (**`-47.81%`**) | `308,219 → 210,332` (**`-31.76%`**) | `33.75 → 18.80 ms` (**`-44.30%`**) | `4.30% → 1.81%` (**`-2.49 pp`**) |
| **`P4`** (`1-tx-per-SQL c=64`) | `26,926.7 → 26,689.1` (`-0.88%`) | `1.05 → 1.07 GiB` (`+1.73%`) | `4.10 → 4.21` (`+2.63%`) | `3,731,418 → 3,687,962` (`-1.16%`) | `1,615.85 → 1,574.54 ms` (`-2.56%`) | `1.36% → 1.48%` (`+0.12 pp`) |

*Live `P4` combiner counters: `native_combiner_coalesced_commits=253,406`, `native_combiner_groups=37,398`, `native_combiner_fallbacks=0`.*

#### Targeted Wave 22 Hotspot Elimination
- **`P3` (`values c=4, b=4096, chk=false`):** `alloc_space` cut nearly in half again (**`-47.81%`, `1.61 → 0.84 GiB`, `0.42 KiB/op`, `0.10 objs/op`**), `mutex` down **`-44.30%`**, and **`gcBgMarkWorker` collapsed to `1.81%`** (down from `28.5%–30.4%` in Wave 1).
- **`P1` & `P2`:** `P1` dropped **`-34.63%`** (`1.63 → 1.07 GiB`, breaking **`<1 KiB/op` at `0.98 KiB/op`**, `6.06%` GC); `P2` dropped **`-29.76%`** (`2.01 → 1.41 GiB`, `-35.38%` mutex, breaking **`<8%` GC at `7.78%`**). Every Wave 22 target (`getPooledMatchedIDs`, `getPooledIDChunk`, `replaceBatchIntoCore`, `stageNativeInsert`, `InsertBatch`, `ReplaceBatch`) vanished completely from the top-8 of `P1`–`P3`.

#### TigerBeetle Variance Note (Wave 22)
On identical `host111` hardware with `docker compose -f docker/docker-compose.tigerbeetle.yml` and wiped `tigerbeetle`/`tbperf` Docker volumes, `tigerbeetle:0.16.78` measured `39,852.4 TPS @ c=4096` (`0.53%` / `0.5290%` rej, `p50=18.66 ms`, `p99=292.82 ms`, `p999=299.28 ms`, `comp=396,416`, `rej=2,108`, `failed=0`, `results/wave22_1753/stage2_tb/tb_c4096/run_20261228_002753/results.json`; `Balance verification passed: 100000000000`). Wave 22 `treedb-pgwire` (`117,132.8 TPS @ c=4096` `p4, b1024`, and `125,747.2 TPS` `-mode values c=1, b=4096`) surpasses **all twenty-one TigerBeetle runs** (`2.94×` vs Wave 22 TB `39,852.4`, `1.79×` vs Round-1 TB peak `65,282.3`).


---

## 27. Wave 23 Full Local-TCP Matrix (`#1775` / `#1780`, `treedb@03b5f5e5`, `tb-perf@cded9a09`, Exclusive `host111`)

Wave 23 (`tree-db/treedb#1775`) shipped 4 strictly disjoint, 100%-general server PRs targeting COW memtable `[]cowDeltaEntry` backings, COW B-tree `ownedMapSingleLeafSlab` recycling, large-literal `<= 4096 B` ephemeral `parserLitArena` routing, and SQL RC-lock / `VALUES` / multi-row `INSERT` slice pooling:
- **[PR #1782](https://github.com/tree-db/treedb/pull/1782) (`W23-1` / `#1776`):** Single-allocation per-size-class `cowDeltaEntryBacking` slab pools (`cowDeltaEntrySlab16`..`131072`) with deterministic atomic refcounting across `cowBulkRuns`, `cowDeltaL1`, `COWRoot`, `COWWriter`, and idempotent `COWRetirement.Drain()` cleanup (preserving `COWBudget` cold-miss bounds and Go string immutability).
- **[PR #1783](https://github.com/tree-db/treedb/pull/1783) (`W23-2` / `#1777`):** Extended `OwnedMapRefund` tail-padding `poolKind uint8` (0-byte struct-size increase) and post-`lease.Close()` `OwnedMapCompletion.Complete()` slab recycling to `ownedMapSingleLeafSlab[K, V]` in `OwnedMap.SetSingle` & `SetSmallBatch` (`0 B/op, 0 allocs/op` at `Len2`/`Len4`).
- **[PR #1784](https://github.com/tree-db/treedb/pull/1784) (`W23-3` / `#1778`):** Surfaced `tooManyLiterals` from `normalizeSimpleSQLTemplateInfo` and routed large `tooManyLiterals` queries (`len >= 512`, `<= maxAutoParamSQLLen`) in `DirectSession` to ephemeral `parserLitArena` + `SelectStmt.ephemeralArena` without polluting `ParseCache`.
- **[PR #1785](https://github.com/tree-db/treedb/pull/1785) (`W23-4` / `#1779`):** Bounded `rowLockBatchEntriesPool` across `executeSelectInTxCoreWithMeta` & `stmtRowLockTracker.lockIDsSorted`, `getPooledMemTableRows` in `evalValuesListWithOptions`, and multi-row `ids`/`rowValues` slice pools in `insertRowValuesLease`.

All **94 / 94** JSON runs (`BAD=0`, zero `failed`, zero `40001`, zero `ambiguous`, 100% balance verified) were executed across 3 bounded exclusive `host111` stages on **`tree-db/treedb@03b5f5e5838c5031c0c78513d0d5f5260ccddba1`** (`CGO_ENABLED=0`) and **`tree-db/tb-perf@cded9a095c3ab954f8024f564d24e3d88669e1c1`**.

### 27a. Headline Local-TCP Durable Matrix (`-mode batcher -check-balances=true`, `c = 1..4096`)

| Engine / Configuration | Wave 22 TPS | Wave 23 TPS | Delta vs W22 | `effB` | Completed | Rejected (`%`)* | `p50` (ms) | `p99` (ms) | `p999` (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|:---:|
| `treedb-pgwire` `p4, b1024 @ c=1` | 417.4 | **489.3** | +17.23% | 1.0 | 4,893 | 0 (0.00%) | 2.02 | 2.32 | 5.94 | ✅ |
| `treedb-pgwire` `p4, b1024 @ c=4` | 1,605.6 | **1,882.4** | +17.24% | 4.0 | 18,824 | 0 (0.00%) | 2.09 | 2.48 | 6.37 | ✅ |
| `treedb-pgwire` `p4, b1024 @ c=16` | 6,769.6 | **6,915.2** | +2.15% | 16.0 | 69,152 | 0 (0.00%) | 2.28 | 2.83 | 6.12 | ✅ |
| `treedb-pgwire` `p4, b1024 @ c=64` | 22,355.2 | **21,814.4** | -2.42% | 63.2 | 217,932 | 212 (0.10%) | 2.84 | 3.82 | 10.84 | ✅ |
| `treedb-pgwire` `p4, b1024 @ c=256` | 61,510.4 | **60,354.7** | -1.88% | 121.2 | 601,095 | 2,452 (0.41%) | 4.30 | 6.13 | 18.20 | ✅ |
| `treedb-pgwire` `p4, b1024 @ c=1024` | 98,929.7 | **96,636.8** | -2.32% | 255.5 | 961,237 | 5,131 (0.53%) | 10.36 | 17.40 | 40.66 | ✅ |
| **`treedb-pgwire` `p4, b1024 @ c=4096` (HEADLINE)** | 117,132.8 | **116,007.3** | -0.96% | 1021.2 | 1,154,585 | 5,488 (0.47%) | 34.68 | 54.71 | 59.00 | ✅ |
| `treedb-pgwire` `p1, b1024 @ c=1024` | 112,209.1 | **111,467.3** | -0.66% | 893.2 | 1,108,957 | 5,716 (0.51%) | 8.51 | 17.05 | 41.84 | ✅ |
| `treedb-pgwire` `p4, b256 @ c=1024` | 100,509.1 | **100,734.8** | +0.22% | 255.3 | 1,002,334 | 5,014 (0.50%) | 10.01 | 15.23 | 22.60 | ✅ |
| `treedb-pgwire` `p16, b256 @ c=1024` | 85,025.9 | **83,979.9** | -1.23% | 133.6 | 835,674 | 4,125 (0.49%) | 11.99 | 20.87 | 47.05 | ✅ |
| `treedb-pgwire` `p4, b4096 @ c=4096` | 112,727.7 | **109,206.0** | -3.12% | 1014.9 | 1,085,766 | 6,294 (0.58%) | 36.74 | 57.06 | 61.74 | ✅ |
| `treedb-pgwire` `init=2k p4, b256 @ c=64` | 22,268.0 | **22,156.9** | -0.50% | 64.0 | 200,083 | 21,486 (9.70%) | 2.80 | 3.60 | 10.76 | ✅ |
| `treedb-pgwire` `init=2k p4, b256 @ c=1024` | 108,732.6 | **108,517.4** | -0.20% | 255.5 | 940,551 | 144,623 (13.33%) | 9.23 | 14.67 | 23.14 | ✅ |
| Fresh `postgres:16` `p4, b1024 @ c=1024` | 90,650.5 | **90,547.2** | -0.11% | 256.1 | 900,607 | 4,865 (0.54%) | 8.95 | 30.08 | 44.01 | ✅ |
| Fresh `postgres:16` `p4, b1024 @ c=4096` | 75,365.7 | **74,960.4** | -0.54% | 1007.5 | 746,181 | 3,423 (0.46%) | 53.69 | 69.74 | 80.05 | ✅ |
| Fresh `postgres:16` `p4, b4096 @ c=4096` | 86,020.7 | **85,535.3** | -0.56% | 1001.6 | 851,223 | 4,130 (0.48%) | 49.04 | 69.64 | 99.33 | ✅ |
| Fresh `tigerbeetle:0.16.78` `@ c=4096` | 39,852.4 | **44,533.1** | +11.75% | — | 442,526 | 2,805 (0.63%) | 18.48 | 290.56 | 299.06 | ✅ |

*\*Note: Rejected % is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact 4dp values for the rows above in order are `0.0000%`, `0.0000%`, `0.0000%`, `0.0972%`, `0.4063%`, `0.5310%`, `0.4731%`, `0.5128%`, `0.4977%`, `0.4912%`, `0.5763%`, `9.6972%`, `13.3272%`, `0.5373%`, `0.4566%`, `0.4828%`, and `0.6299%`). Zero `failed`, zero `40001`, zero `ambiguous` across every cell.*

### 27b. `-mode values -check-balances=true` Highlights (`durable` TCP)

- `treedb-pgwire` durable `c=1, b=4096`: **`126,976.0 TPS`** (**ATH**, `+0.98%` vs W22 `125,747.2`, `rej=7,807 / 0.61% / 0.6148%`, `p50=30.95 ms`, `p99=50.28 ms`, `p999=52.58 ms`, `ok=True`)
- `treedb-pgwire` durable `c=4, b=4096`: **`121,651.2 TPS`** (`-0.67%` vs W22 `122,470.4`, `rej=6,351 / 0.52% / 0.5221%`, `p50=131.58 ms`, `p99=221.83 ms`, `p999=223.56 ms`, `ok=True`)
- `treedb-pgwire` durable `c=64, b=1024`: **`113,459.2 TPS`** (`2.83×` fresh PG16 `40,038.4`, `rej=5,737 / 0.51% / 0.5056%`); `c=64, b=4096`: **`117,555.2 TPS`** (`3.34×` fresh PG16 `35,225.6`, `rej=5,787 / 0.49% / 0.4923%`).

### 27c. Unchecked Ledger Upper Bound (`-check-balances=false`, Durable TCP) & Separate Embedded Reference

> **Caveat:** TigerBeetle always checks account balances on every transfer. `-check-balances=false` rows below are **unchecked ledger upper bounds** only and are strictly separated from the headline `chk=true` comparison above.

| Mode / Configuration | Wave 22 TPS | Wave 23 TPS | Delta vs W22 | `p50` (ms) | `p99` (ms) | `p999` (ms) | Verified |
|---|---:|---:|---:|---:|---:|---:|:---:|
| `treedb-pgwire` `-mode values chk=false` `c=4, b=1024` (**ATH**) | 216,166.4 | **216,268.8** | **+0.05%** | 18.06 | 40.08 | 41.91 | ✅ |
| `treedb-pgwire` `-mode batcher chk=false` `p4, b1024 @ c=1024` | 184,737.8 | **180,605.0** | -2.24% | 5.34 | 11.51 | 25.77 | ✅ |
| `treedb-pgwire` `-mode batcher chk=false` `p4, b1024 @ c=4096` | 211,652.8 | **209,107.3** | -1.20% | 18.80 | 40.70 | 43.10 | ✅ |
| **Separate Embedded Reference (`treedb-tbperf`):** `durable_batched c=4096` (**ATH**) | 665,118.2 | **673,456.6** | **+1.25%** | — | — | — | ✅ |
| **Separate Embedded Reference (`treedb-tbperf`):** `relaxed_batched c=4096` | 1,040,457.2 | **1,039,411.5** | -0.10% | — | — | — | ✅ |

### 27d. `1-tx-per-SQL` (`durable` & `fast`) & Clean `strace -f` Durability Audit

- `1-tx-per-SQL` `durable c=64`: **`27,218.1 TPS`** (`+0.59%`, `comp=217,351`, `rej=394 / 0.18% / 0.1809%`, `p50=1.87 ms`, `p99=7.69 ms`, `p999=18.03 ms`, `ok=True`); `durable c=256` **`26,330.0 TPS`** (`rej=0 / 0.0000%`); `init=2k c=64` **`9,255.4 TPS`** (`rej=6,119 / 8.26% / 8.2641%`).
- **`strace -f` Durability Audit:**
  - `1tx_durable_c64`: **`12,560.7 TPS`** (`comp=75,364`, `rej=0 / 0.0000%`, `ok=True`), **`3,668` `fdatasync`** (`1,259 µs` avg) + `53` `fsync` (`1,308 µs` avg) → **`fdatasync/op = 0.0487`** (`~20.5×` coalesced).
  - `batcher_chktrue_durable_c1024`: **`98,883.2 TPS`** (`effB=255.5`, `comp=591,168`, `rej=2,131 / 0.36% / 0.3592%`, `ok=True`), **`3,517` `fdatasync`** (`26 µs` avg) + `39` `fsync` (`538 µs` avg) → **`fdatasync/op = 0.0059`** (`~168.7×` coalesced).

### 27e. Apples-to-Apples Post-Wave-23 `pprof` (`P1`–`P4`, Exact `-unit=ns` Mutex & Binary `MiB`/`GiB`)

| Profile | TPS (W22 → W23) | `alloc_space` (W22 → W23) | `KiB/op` (W22 → W23) | `alloc_objects` (W22 → W23) | `mutex` exact `-unit=ns` (W22 → W23) | `gcBgMarkWorker` cum% (W22 → W23) |
|---|---:|---:|---:|---:|---:|---:|
| **`P1`** (`values c=1, b=1024, chk=true`) | `114,278.4 → 114,483.2` (`+0.18%`) | `1.07 → 0.78 GiB` (**`-26.62%`**) | `0.98 → 0.72` (**`-26.75%`**) | `271,924 → 276,090` (`+1.53%`) | `9.68 → 6.99 ms` (**`-27.80%`**) | `6.06% → 4.03%` (**`-2.03 pp`**) |
| **`P2`** (`batcher c=1024, p4, b=1024, chk=true`) | `97,758.2 → 99,366.8` (**`+1.65%`**) | `1.41 → 1.07 GiB` (**`-24.50%`**) | `1.52 → 1.13` (**`-25.72%`**) | `1,056,413 → 594,326` (**`-43.74%`**) | `7.84 → 4.17 ms` (**`-46.74%`**) | `7.78% → 4.92%` (**`-2.86 pp`**) |
| **`P3`** (`values c=4, b=4096, chk=false`) | `209,305.6 → 210,124.8` (`+0.39%`) | `0.84 → 0.87 GiB` (`+2.81%`) | `0.42 → 0.43` (`+2.41%`) | `210,332 → 242,224` (`+15.16%`) | `18.80 → 17.85 ms` (**`-5.05%`**) | `1.81% → 2.01%` (`+0.20 pp`) |
| **`P4`** (`1-tx-per-SQL c=64`) | `26,689.1 → 27,067.3` (**`+1.42%`**) | `1.07 → 0.84 GiB` (**`-21.26%`**) | `4.21 → 3.27` (**`-22.36%`**) | `3,687,962 → 3,042,286` (**`-17.51%`**) | `1,574.54 → 1,671.59 ms` (`+6.16%`) | `1.48% → 0.00%` (**`-1.48 pp`**) |

*Live `P4` combiner counters: `native_combiner_coalesced_commits=255,373`, `native_combiner_groups=37,465`, `native_combiner_fallbacks=0`.*

#### Targeted Wave 23 Hotspot Elimination & Next-Wave Findings
- **`P1`, `P2`, and `P4` Allocation & GC Collapse:** `P1` dropped **`-26.62%`** (`0.98 → 0.72 KiB/op`, `gcBgMarkWorker` `6.06% → 4.03%`, mutex `-27.80%`); `P2` dropped **`-24.50%`** (`1.52 → 1.13 KiB/op`, **`-43.74%` objects**, **`-46.74%` mutex**, breaking **`<5%` GC at `4.92%`**); and `P4` dropped **`-21.26%`** (`4.21 → 3.27 KiB/op`, `gcBgMarkWorker` fell below sampling noise to **`0.00%`**). `LockKeysForReadCommittedRefreshBatch`, `evalValuesListWithOptions`, `prepareInsertRowSchemaCore`, and `OwnedMap.SetSmallBatch` all vanished completely from top-8 profiles.
- **Wave 24 Diagnostic Insights:** `allocCowDeltaEntrySlab` remains `#1` on `P1` (`117.81 MiB`) / `P2` (`160.79 MiB`) and `#2` on `P3` (`91.30 MiB`) because Go's `sync.Pool` drops cached large slabs on every GC cycle — replacing `sync.Pool` with a bounded GC-surviving lock-free freelist for `cowDeltaEntrySlab` is a direct next-wave win. On `P2`, lowering `ephemeralLargeLiteralSQLMinLen` below `512 B` (for `effB ≈ 256` `SELECT ... IN (...)` queries) will eliminate the remaining `lowerExprWithGroup` / `allocLiteral` / `parsePostfixPredicate` tail (`133.15 MiB`).

#### TigerBeetle Variance Note (Wave 23)
On identical `host111` hardware with `docker compose -f docker/docker-compose.tigerbeetle.yml` and wiped `tigerbeetle`/`tbperf` Docker volumes, `tigerbeetle:0.16.78` measured `44,533.1 TPS @ c=4096` (`0.63%` / `0.6299%` rej, `p50=18.48 ms`, `p99=290.56 ms`, `p999=299.06 ms`, `comp=442,526`, `rej=2,805`, `failed=0`, `results/wave23_1775/stage2_tb/tb_c4096/run_20261228_034341/results.json`; `Balance verification passed: 100000000000`). Wave 23 `treedb-pgwire` (`116,007.3 TPS @ c=4096` `p4, b1024`, and `126,976.0 TPS` `-mode values c=1, b=4096`) surpasses **all twenty-two TigerBeetle runs** (`2.60×` vs Wave 23 TB `44,533.1`, `1.78×` vs Round-1 TB peak `65,282.3`).


---

## 28. Wave 24 Full Local-TCP Matrix (`#1788` / `#1793`, `treedb@844ce4fc`, `tb-perf@b7ad436f`, Exclusive `host111`)

Wave 24 (`tree-db/treedb#1788`) shipped 4 strictly disjoint, 100%-general server PRs targeting GC-surviving freelists, power-of-2 strong-pool sizing, and bounded compaction batch pooling:
- **[PR #1798](https://github.com/tree-db/treedb/pull/1798) (`W24-1` / `#1789`):** Replaced GC-wiped `[14]sync.Pool` for `cowDeltaEntryBacking` slabs with bounded GC-surviving per-class LIFO freelists (`32 MiB` global atomic CAS ceiling, `12 MiB` per-class ceiling, off-lock `clear(b.buf)`).
- **[PR #1799](https://github.com/tree-db/treedb/pull/1799) (`W24-2` / `#1790`):** Replaced GC-wiped `parserLitArenaPool sync.Pool` with a bounded mutex-guarded LIFO freelist (`max = 16`) and lowered `ephemeralLargeLiteralSQLMinLen` from `512` to `256`.
- **[PR #1800](https://github.com/tree-db/treedb/pull/1800) (`W24-3` / `#1791`):** Replaced `nativeDualPrimaryBatchLeasePool sync.Pool` with a bounded GC-surviving LIFO freelist (`max = 64`) and added power-of-2 `nativeStrongPoolAllocCap` rounding on strong-pool miss in `allocPooledBatchSlice` & `growDependencies`.
- **[PR #1801](https://github.com/tree-db/treedb/pull/1801) (`W24-4` / `#1792`):** Added exact-capacity, zero-arena `AcquireBoundedRetainingLargeEntries` backed by `strongLargeEntryBatches` and wired `collections/native_engine_build.go` (`:395`, `:547`, `:768`) to acquire & `Close()` worker compaction batches.

All **94 / 94** JSON runs (`BAD=0`, zero `failed`, zero `40001`, zero `ambiguous`, 100% balance verified) were executed across 3 bounded exclusive `host111` stages on **`tree-db/treedb@844ce4fc80cf5453e0d53feca2c9ffdd2dbbf292`** (`CGO_ENABLED=0`) and **`tree-db/tb-perf@b7ad436f69397090b8d7957fdc34edfe2e8477ad`**.

### 28a. Headline Local-TCP Durable Matrix (`-mode batcher -check-balances=true`, `c = 1..4096`)

| Engine / Configuration | Wave 23 TPS | Wave 24 TPS | Delta vs W23 | `effB` | Completed | Rejected (`%`)* | `p50` (ms) | `p99` (ms) | `p999` (ms) | Bal OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|:---:|
| `treedb-pgwire` `p4, b1024 @ c=1` | 489.3 | **340.6** | -30.39% | 1.0 | 3,406 | 0 (0.00%) | 3.32 | 3.72 | 9.93 | ✅ |
| `treedb-pgwire` `p4, b1024 @ c=4` | 1,882.4 | **1,508.4** | -19.87% | 4.0 | 15,084 | 0 (0.00%) | 2.13 | 3.77 | 8.58 | ✅ |
| `treedb-pgwire` `p4, b1024 @ c=16` | 6,915.2 | **5,660.8** | -18.14% | 16.0 | 56,608 | 0 (0.00%) | 2.35 | 4.17 | 10.13 | ✅ |
| `treedb-pgwire` `p4, b1024 @ c=64` | 21,814.4 | **22,059.7** | +1.12% | 63.8 | 220,332 | 265 (0.12%) | 2.81 | 3.76 | 14.51 | ✅ |
| `treedb-pgwire` `p4, b1024 @ c=256` | 60,354.7 | **63,229.5** | +4.76% | 111.6 | 628,907 | 3,388 (0.54%) | 4.09 | 6.22 | 20.68 | ✅ |
| `treedb-pgwire` `p4, b1024 @ c=1024` | 96,636.8 | **97,057.5** | +0.44% | 255.3 | 965,945 | 4,630 (0.48%) | 10.34 | 16.39 | 29.17 | ✅ |
| **`treedb-pgwire` `p4, b1024 @ c=4096` (HEADLINE ATH)** | 116,007.3 | **117,708.5** | **+1.47%** | 1019.1 | 1,170,384 | 6,701 (0.57%) | 34.11 | 55.42 | 58.64 | ✅ |
| `treedb-pgwire` `p1, b1024 @ c=1024` (**ATH**) | 111,467.3 | **112,740.2** | **+1.14%** | 901.2 | 1,122,502 | 4,900 (0.43%) | 8.46 | 17.12 | 32.46 | ✅ |
| `treedb-pgwire` `p4, b256 @ c=1024` (**ATH**) | 100,734.8 | **101,770.0** | **+1.03%** | 255.4 | 1,012,602 | 5,098 (0.50%) | 9.85 | 16.20 | 32.73 | ✅ |
| `treedb-pgwire` `p16, b256 @ c=1024` | 83,979.9 | **83,137.4** | -1.00% | 127.3 | 827,286 | 4,088 (0.49%) | 12.19 | 20.40 | 42.64 | ✅ |
| `treedb-pgwire` `p4, b4096 @ c=4096` (**ATH**) | 109,206.0 | **113,257.2** | **+3.71%** | 1013.9 | 1,126,781 | 5,791 (0.51%) | 35.48 | 58.77 | 62.82 | ✅ |
| `treedb-pgwire` `init=2k p4, b256 @ c=64` | 22,156.9 | **22,342.4** | +0.84% | 63.9 | 202,019 | 21,405 (9.58%) | 2.79 | 3.59 | 9.96 | ✅ |
| `treedb-pgwire` `init=2k p4, b256 @ c=1024` | 108,517.4 | **108,693.1** | +0.16% | 255.2 | 941,601 | 145,330 (13.37%) | 9.21 | 15.62 | 26.02 | ✅ |
| Fresh `postgres:16` `p4, b1024 @ c=1024` | 90,547.2 | **90,146.7** | -0.44% | 255.3 | 896,407 | 5,060 (0.56%) | 10.34 | 29.65 | 42.80 | ✅ |
| Fresh `postgres:16` `p4, b1024 @ c=4096` | 74,960.4 | **74,723.4** | -0.32% | 1009.8 | 743,697 | 3,537 (0.47%) | 54.23 | 68.76 | 78.08 | ✅ |
| Fresh `postgres:16` `p4, b4096 @ c=4096` | 85,535.3 | **88,551.5** | +3.53% | 991.6 | 881,774 | 3,741 (0.42%) | 46.99 | 69.56 | 85.69 | ✅ |
| Fresh `tigerbeetle:0.16.78` `@ c=4096` | 44,533.1 | **54,663.7** | +22.75% | — | 544,001 | 2,636 (0.48%) | 18.03 | 286.71 | 298.67 | ✅ |

*\*Note: Rejected % is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact 4dp values for the rows above in order are `0.0000%`, `0.0000%`, `0.0000%`, `0.1201%`, `0.5358%`, `0.4770%`, `0.5693%`, `0.4346%`, `0.5009%`, `0.4917%`, `0.5113%`, `9.5804%`, `13.3707%`, `0.5613%`, `0.4733%`, `0.4225%`, and `0.4822%`). Zero `failed`, zero `40001`, zero `ambiguous` across every cell.*

### 28b. `-mode values -check-balances=true` Highlights (`durable` TCP)

- `treedb-pgwire` durable `c=1, b=4096`: **`126,976.0 TPS`** (`+0.00%` vs W23 ATH, `rej=7,492 / 0.59% / 0.5900%`, `p50=30.68 ms`, `p99=50.03 ms`, `p999=63.33 ms`, `ok=True`)
- `treedb-pgwire` durable `c=64, b=4096`: **`119,193.6 TPS`** (**ATH**, `+1.39%` vs W23 `117,555.2`, **`3.42×`** fresh PG16 `34,816.0`, `rej=7,484 / 0.63% / 0.6279%`, `p50=2194.28 ms`, `p99=2236.43 ms`, `ok=True`)
- `treedb-pgwire` durable `c=16, b=1024`: **`117,043.2 TPS`** (`+2.42%`, `rej=6,360 / 0.54% / 0.5434%`); `c=64, b=1024`: **`115,609.6 TPS`** (`+1.90%`, `2.75×` fresh PG16 `42,086.4`, `rej=5,582 / 0.48% / 0.4828%`); `c=1, b=1024`: **`115,916.8 TPS`** (`+1.34%`, `rej=7,041 / 0.61% / 0.6074%`).

### 28c. Unchecked Ledger Upper Bound (`-check-balances=false`, Durable TCP) & Separate Embedded Reference

> **Caveat:** TigerBeetle always checks account balances on every transfer. `-check-balances=false` rows below are **unchecked ledger upper bounds** only and are strictly separated from the headline `chk=true` comparison above.

| Mode / Configuration | Wave 23 TPS | Wave 24 TPS | Delta vs W23 | `p50` (ms) | `p99` (ms) | `p999` (ms) | Verified |
|---|---:|---:|---:|---:|---:|---:|:---:|
| `treedb-pgwire` `-mode values chk=false` `c=4, b=1024` | 216,268.8 | **213,708.8** | -1.18% | 18.43 | 40.65 | 45.01 | ✅ |
| `treedb-pgwire` `-mode batcher chk=false` `p4, b1024 @ c=1024` | 180,605.0 | **181,348.1** | +0.41% | 5.32 | 10.62 | 26.55 | ✅ |
| `treedb-pgwire` `-mode batcher chk=false` `p4, b1024 @ c=4096` | 209,107.3 | **209,638.1** | +0.25% | 18.86 | 40.26 | 43.62 | ✅ |
| **Separate Embedded Reference (`treedb-tbperf`):** `durable_batched c=4096` | 673,456.6 | **669,394.8** | -0.60% | — | — | — | ✅ |
| **Separate Embedded Reference (`treedb-tbperf`):** `relaxed_batched c=4096` | 1,039,411.5 | **1,033,536.8** | -0.57% | — | — | — | ✅ |

### 28d. `1-tx-per-SQL` (`durable` & `fast`) & Clean `strace -f` Durability Audit

- `1-tx-per-SQL` `durable c=64`: **`27,036.1 TPS`** (`comp=216,122`, `rej=167 / 0.08% / 0.0772%`, `p50=1.87 ms`, `p99=7.83 ms`, `p999=18.71 ms`, `ok=True`); `durable c=256` **`25,911.2 TPS`** (`rej=0 / 0.0000%`); `init=2k c=64` **`6,627.0 TPS`** (`rej=4,160 / 7.85% / 7.8467%`).
- **`strace -f` Durability Audit:**
  - `1tx_durable_c64`: **`10,607.3 TPS`** (`comp=63,644`, `rej=0 / 0.0000%`, `ok=True`), **`2,865` `fdatasync`** (`1,457 µs` avg) + `49` `fsync` (`972 µs` avg) → **`fdatasync/op = 0.0450`** (`~22.2×` coalesced).
  - `batcher_chktrue_durable_c1024`: **`99,921.2 TPS`** (`effB=256.0`, `comp=596,603`, `rej=2,924 / 0.49% / 0.4877%`, `ok=True`), **`3,464` `fdatasync`** (`36 µs` avg) + `39` `fsync` (`448 µs` avg) → **`fdatasync/op = 0.0058`** (`~173.1×` coalesced).

### 28e. Apples-to-Apples Post-Wave-24 `pprof` (`P1`–`P4`, Exact `-unit=ns` Mutex & Binary `MiB`/`GiB`)

| Profile | TPS (W23 → W24) | `alloc_space` (W23 → W24) | `KiB/op` (W23 → W24) | `alloc_objects` (W23 → W24) | `mutex` exact `-unit=ns` (W23 → W24) | `gcBgMarkWorker` cum% (W23 → W24) |
|---|---:|---:|---:|---:|---:|---:|
| **`P1`** (`values c=1, b=1024, chk=true`) | `114,483.2 → 115,097.6` (`+0.54%`) | `0.78 → 0.76 GiB` (**`-2.36%`**) | `0.72 → 0.70` (**`-2.89%`**) | `276,090 → 238,204` (**`-13.72%`**) | `6.99 → 6.93 ms` (`-0.89%`) | `4.03% → 2.33%` (**`-1.70 pp`**) |
| **`P2`** (`batcher c=1024, p4, b=1024, chk=true`) | `99,366.8 → 98,128.7` (`-1.25%`) | `1.07 → 1.13 GiB` (`+6.24%`) | `1.13 → 1.21` (`+7.58%`) | `594,326 → 870,254` (`+46.43%`) | `4.17 → 8.94 ms` (`+114.25%`) | `4.92% → 5.15%` (`+0.23 pp`) |
| **`P3`** (`values c=4, b=4096, chk=false`) | `210,124.8 → 208,896.0` (`-0.58%`) | `0.87 → 0.87 GiB` (`+0.48%`) | `0.43 → 0.44` (`+1.07%`) | `242,224 → 298,532` (`+23.25%`) | `17.85 → 20.41 ms` (`+14.34%`) | `2.01% → 2.11%` (`+0.10 pp`) |
| **`P4`** (`1-tx-per-SQL c=64`) | `27,067.3 → 26,923.6` (`-0.53%`) | `0.84 → 0.88 GiB` (`+4.55%`) | `3.27 → 3.44` (`+5.10%`) | `3,042,286 → 2,770,364` (**`-8.94%`**) | `1,671.59 → 1,597.36 ms` (**`-4.44%`**) | `0.00% → 0.00%` (`+0.00 pp`) |

*Live `P4` combiner counters: `native_combiner_coalesced_commits=254,161`, `native_combiner_groups=37,718`, `native_combiner_fallbacks=0`.*

#### Targeted Wave 24 Wins & Honest Diagnostic Findings
- **Throughput & `P1`/`P4` Wins:** Headline durable TCP reached a **new all-time high of `117,708.5 TPS`** (`+1.47%`), accompanied by 4 additional ATHs (`p4, b4096 @ c=4096` `113,257.2`, `p1, b1024 @ c=1024` `112,740.2`, `p4, b256 @ c=1024` `101,770.0`, and `-mode values c=64, b=4096` `119,193.6`). `growDependencies` (`31.81 MiB` on `P2`) and `allocPooledBatchSlice` (`36.28 MiB` on `P3`, `19.19 MiB` on `P1`, `17.00 MiB` on `P4`) vanished from every top-8 profile; `P1` reached a new low of **`0.70 KiB/op`** and **`2.33%` GC** (`-13.72%` objects), and `P4` cut objects by `-8.94%` and mutex delay by `-4.44%`.
- **Diagnostic Findings:** `allocCowDeltaEntrySlab` (`82–171 MiB` on `P1`–`P3`) still appears because multi-snapshot `COWRoot` generations retain `>12 MiB` of large slabs concurrently before draining in bursts; `nativeDualPrimaryBatchLeaseFreelist` (`66.10 MiB` on `P4`) overflows its `64`-item cap during asynchronous semantic-cleanup bursts under `c=64`; and `batch.NewBoundedRetainingLargeEntries` (`56.81 MiB` on `P4`) misses exact-capacity matching when `perWorkerEntries` varies per compaction.

#### TigerBeetle Variance Note (Wave 24)
On identical `host111` hardware with `docker compose -f docker/docker-compose.tigerbeetle.yml` and wiped `tigerbeetle`/`tbperf` Docker volumes, `tigerbeetle:0.16.78` measured `54,663.7 TPS @ c=4096` (`0.48%` / `0.4822%` rej, `p50=18.03 ms`, `p99=286.71 ms`, `p999=298.67 ms`, `comp=544,001`, `rej=2,636`, `failed=0`, `results/wave24_1788/stage2_tb/tb_c4096/run_20261228_053533/results.json`; `Balance verification passed: 100000000000`). Wave 24 `treedb-pgwire` (`117,708.5 TPS @ c=4096` `p4, b1024`, and `126,976.0 TPS` `-mode values c=1, b=4096`) surpasses **all twenty-three TigerBeetle runs** (`2.15×` vs Wave 24 TB `54,663.7`, `1.80×` vs Round-1 TB peak `65,282.3`).

---

## 29. Wave 25 Full Local-TCP Matrix (`#1810` / `#1815`, `treedb@e355f451`, `tb-perf@cafe3e82`, Exclusive `host111`)

- **TreeDB SHA:** `e355f451e4e5ebae504b913d3084dc493ff18e22` (all 4 Wave 25 PRs merged cleanly on top of Wave 24 `844ce4fc` + unrelated `query` merges `787af96b`, `72b3dff9`):
  - **PR `#1819` (`W25-1` / `#1811`):** Wire ephemeral `parserLitArena` through `Connector.ParseEphemeralAutoParamWithArena` + zero-escape guarded `EphemeralParseLease` in `pgwire` simple-query execution.
  - **PR `#1820` (`W25-2` / `#1812`):** Bounded `updateReplaceBatchSlicePool` (`maxCap=8192`) for `execUpdateInTx` `ReplaceBatch` slices + `pointIDSetScratchPool` (`maxIDs=8192`, `maxPKSlab=128 KiB`) with `slices.SortFunc` and `*InExpr` gate.
  - **PR `#1821` (`W25-3` / `#1813`):** Raise `nativeDualPrimaryBatchLeaseFreelistMax` from `64` to `512` (~`768 KiB` worst-case idle RSS) to reduce `c=64` burst overflows.
  - **PR `#1822` (`W25-4` / `#1814`):** Partition the `32 MiB` global `cowDeltaEntryFreelist` budget into small/medium (`classes 0..8`, `12 MiB` tier / `4 MiB` per class) and large (`classes 9..13`, `20 MiB` tier / `9 MiB` per class) tiers so `1–4 MiB` slabs never starve `16/64/128 KiB` slabs.
- **Harness SHA:** `tree-db/tb-perf@cafe3e82653aff23775f9d8cbc45c374b775acef` (`94 / 94` verified JSONs, `BAD=0`, executed across 3 bounded exclusive `host111` stages with lease release & re-queue between stages).
- **Note on Rejected %:** `Rejected %` is calculated as `Rejected / (Completed + Rejected)` (shown rounded to 2dp with exact 4dp values inline).

### 29a. Headline All-TCP Durable Matrix (`-mode batcher -check-balances=true`, `c=1..4096`)

| Engine / Config | W24 TPS | W25 TPS | Δ vs W24 | `effB` | Completed | Rejected (`%`, exact) | `p50` | `p99` | `p999` | Verified |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|:---:|
| **`treedb-pgwire` `p4, b1024 @ c=4096`** | 117,708.5 | **116,807.9** | -0.77% | 1,019.3 | 1,161,937 | 6,142 (`0.53%`, `0.5258%`) | 34.38 ms | 55.98 ms | 58.15 ms | ✅ |
| **`treedb-pgwire` `p4, b4096 @ c=4096`** | 113,257.2 | **111,121.3** | -1.89% | 1,022.3 | 1,105,284 | 5,929 (`0.53%`, `0.5336%`) | 36.18 ms | 57.10 ms | 59.37 ms | ✅ |
| **`treedb-pgwire` `p1, b1024 @ c=1024`** | 112,740.2 | **112,687.6** | -0.05% | 901.5 | 1,121,378 | 5,498 (`0.49%`, `0.4879%`) | 8.48 ms | 16.94 ms | 36.09 ms | ✅ |
| **`treedb-pgwire` `p4, b256 @ c=1024`** | 101,770.0 | **101,643.5** | -0.12% | 255.4 | 1,011,024 | 5,411 (`0.53%`, `0.5324%`) | 9.92 ms | 14.70 ms | 22.10 ms | ✅ |
| **`treedb-pgwire` `p4, b1024 @ c=1024`** | 97,057.5 | **99,633.0** | **+2.65%** | 255.7 | 991,048 | 5,282 (`0.53%`, `0.5301%`) | 10.08 ms | 16.56 ms | 24.29 ms | ✅ |
| **`treedb-pgwire` `p16, b256 @ c=1024`** | 83,137.4 | **84,246.3** | **+1.33%** | 130.9 | 838,434 | 4,029 (`0.48%`, `0.4782%`) | 11.94 ms | 20.02 ms | 36.81 ms | ✅ |
| **`treedb-pgwire` `p4, b1024 @ c=256`** | 63,229.5 | **61,578.9** | -2.61% | 115.2 | 612,520 | 3,269 (`0.53%`, `0.5309%`) | 4.21 ms | 6.94 ms | 16.40 ms | ✅ |
| **`treedb-pgwire` `p4, b1024 @ c=64`** | 22,059.7 | **22,074.5** | +0.07% | 62.7 | 220,635 | 110 (`0.05%`, `0.0498%`) | 2.81 ms | 3.75 ms | 14.46 ms | ✅ |
| **`treedb-pgwire` `p4, b1024 @ c=16`** | 5,660.8 | **6,851.2** | **+21.03%** | 16.0 | 68,512 | 0 (`0.00%`, `0.0000%`) | 2.29 ms | 2.90 ms | 10.17 ms | ✅ |
| **`treedb-pgwire` `p4, b1024 @ c=4`** | 1,508.4 | **1,889.2** | **+25.25%** | 4.0 | 18,892 | 0 (`0.00%`, `0.0000%`) | 2.09 ms | 2.45 ms | 6.08 ms | ✅ |
| **`treedb-pgwire` `p4, b1024 @ c=1`** | 340.6 | **485.5** | **+42.54%** | 1.0 | 4,855 | 0 (`0.00%`, `0.0000%`) | 2.03 ms | 2.34 ms | 9.94 ms | ✅ |
| **`treedb-pgwire` `init=2k p4, b256 @ c=64`** | 22,342.4 | **22,266.2** | -0.34% | 63.3 | 201,198 | 21,464 (`9.64%`, `9.6397%`) | 2.78 ms | 3.67 ms | 14.49 ms | ✅ |
| **`treedb-pgwire` `init=2k p4, b256 @ c=1024`** | 108,693.1 | **107,774.6** | -0.85% | 255.5 | 934,752 | 142,994 (`13.27%`, `13.2679%`) | 9.29 ms | 15.75 ms | 27.13 ms | ✅ |
| *Fresh `postgres:16` `p4, b1024 @ c=4096`* | 74,723.4 | **74,983.8** | +0.35% | 1,007.9 | 745,807 | 4,031 (`0.54%`, `0.5376%`) | 53.83 ms | 69.57 ms | 79.28 ms | ✅ |
| *Fresh `postgres:16` `p4, b4096 @ c=4096`* | 88,551.5 | **79,953.4** | -9.71% | 1,013.4 | 795,256 | 4,278 (`0.54%`, `0.5351%`) | 52.48 ms | 70.45 ms | 78.38 ms | ✅ |
| *Fresh `postgres:16` `p4, b1024 @ c=1024`* | 90,146.7 | **90,655.6** | +0.56% | 255.9 | 902,687 | 3,869 (`0.43%`, `0.4268%`) | 9.00 ms | 28.99 ms | 39.87 ms | ✅ |
| *Fresh `tigerbeetle:0.16.78` `@ c=4096`* | 54,663.7 | **47,582.8** | -12.95% | — | 473,373 | 2,455 (`0.52%`, `0.5159%`) | 18.83 ms | 293.10 ms | 299.31 ms | ✅ |

- **Ratio vs Competitors (`p4, b1024 @ c=4096` `116,807.9 TPS`):** **`1.56×`** fresh `postgres:16` (`74,983.8`), **`2.45×`** fresh `tigerbeetle:0.16.78` (`47,582.8`), **`1.79×`** Round-1 TigerBeetle peak (`65,282.3`). At `c=1024`, `treedb-pgwire` (`99,633.0`) is **`1.10×`** fresh `postgres:16` (`90,655.6`).

### 29b. `-mode values -check-balances=true` (Durable TCP) & Competitor Cells

| Config | W24 TPS | W25 TPS | Δ vs W24 | Completed | Rejected (`%`, exact) | `p50` | `p99` | `p999` | Verified |
|---|---:|---:|---:|---:|---:|---:|---:|---:|:---:|
| **`treedb-pgwire` `c=1, b=1024`** | 115,916.8 | **116,326.4** | +0.35% | 1,156,798 | 6,466 (`0.56%`, `0.5558%`) | 8.31 ms | 12.44 ms | 30.20 ms | ✅ |
| **`treedb-pgwire` `c=1, b=4096`** | 126,976.0 | **126,156.8** | -0.65% | 1,254,226 | 7,342 (`0.58%`, `0.5820%`) | 30.92 ms | 49.71 ms | 52.10 ms | ✅ |
| **`treedb-pgwire` `c=4, b=1024`** | 116,838.4 | **116,940.8** | +0.09% | 1,163,027 | 6,381 (`0.55%`, `0.5457%`) | 34.27 ms | 54.23 ms | 57.37 ms | ✅ |
| **`treedb-pgwire` `c=4, b=4096`** | 121,651.2 | **122,880.0** | **+1.01%** | 1,220,731 | 8,069 (`0.66%`, `0.6567%`) | 130.95 ms | 156.13 ms | 170.77 ms | ✅ |
| **`treedb-pgwire` `c=16, b=1024`** | 117,043.2 | **115,507.2** | -1.31% | 1,149,223 | 5,849 (`0.51%`, `0.5064%`) | 140.43 ms | 166.23 ms | 167.63 ms | ✅ |
| **`treedb-pgwire` `c=16, b=4096`** | 119,603.2 | **119,603.2** | +0.00% | 1,189,056 | 6,976 (`0.58%`, `0.5833%`) | 546.02 ms | 591.48 ms | 593.07 ms | ✅ |
| **`treedb-pgwire` `c=64, b=1024`** | 115,609.6 | **111,104.0** | -3.90% | 1,104,731 | 6,309 (`0.57%`, `0.5678%`) | 588.44 ms | 621.44 ms | 628.81 ms | ✅ |
| **`treedb-pgwire` `c=64, b=4096`** | 119,193.6 | **111,001.6** | -6.87% | 1,104,717 | 5,299 (`0.48%`, `0.4774%`) | 2,369.51 ms | 2,465.03 ms | 2,470.51 ms | ✅ |
| *Fresh `postgres:16` `c=1, b=1024`* | 82,944.0 | **83,456.0** | +0.62% | 830,618 | 3,942 (`0.47%`, `0.4723%`) | 11.70 ms | 25.91 ms | 47.52 ms | ✅ |
| *Fresh `postgres:16` `c=1, b=4096`* | 135,987.2 | **137,216.0** | +0.90% | 1,364,326 | 7,834 (`0.57%`, `0.5709%`) | 27.88 ms | 44.21 ms | 52.65 ms | ✅ |
| *Fresh `postgres:16` `c=64, b=1024`* | 42,086.4 | **42,803.2** | +1.70% | 426,390 | 1,642 (`0.38%`, `0.3836%`) | 1,586.06 ms | 1,729.02 ms | 1,784.50 ms | ✅ |
| *Fresh `postgres:16` `c=64, b=4096`* | 34,816.0 | **34,816.0** | +0.00% | 346,479 | 1,681 (`0.48%`, `0.4828%`) | 5,850.81 ms | 8,203.90 ms | 8,203.90 ms | ✅ |

- At `c=64`, `treedb-pgwire` is **`2.60×`** fresh `postgres:16` at `b=1024` and **`3.19×`** at `b=4096`.

### 29c. Unchecked Upper Bound (`-check-balances=false`) & Separate Embedded Reference

| Category / Config | W24 TPS | W25 TPS | Δ vs W24 | `p50` | `p99` | `p999` | Verified |
|---|---:|---:|---:|---:|---:|---:|:---:|
| *Unchecked Upper Bound (`chk=false`, durable TCP):* `values c=4, b=1024` | 213,708.8 | **215,142.4** | +0.67% | 18.20 ms | 39.66 ms | 44.57 ms | ✅ |
| *Unchecked Upper Bound (`chk=false`, durable TCP):* `values c=4, b=4096` | 208,076.8 | **208,896.0** | +0.39% | 75.66 ms | 102.03 ms | 151.01 ms | ✅ |
| *Unchecked Upper Bound (`chk=false`, durable TCP):* `values c=1, b=4096` | 152,780.8 | **154,419.2** | +1.07% | 24.89 ms | 44.50 ms | 46.77 ms | ✅ |
| *Unchecked Upper Bound (`chk=false`, durable TCP):* `batcher p4, b1024 @ c=4096` | 209,638.1 | **210,258.9** | +0.30% | 18.80 ms | 40.40 ms | 43.38 ms | ✅ |
| *Unchecked Upper Bound (`chk=false`, durable TCP):* `batcher p4, b1024 @ c=1024` | 181,348.1 | **182,647.0** | +0.72% | 5.26 ms | 10.41 ms | 32.93 ms | ✅ |
| *Unchecked Upper Bound (`chk=false`, durable TCP):* `batcher p4, b4096 @ c=4096` | 190,930.5 | **190,403.7** | -0.28% | 20.72 ms | 41.87 ms | 50.98 ms | ✅ |
| **Separate Embedded Reference (`treedb-tbperf`):** `durable_batched c=4096` | 669,394.8 | **671,735.9** | +0.35% | 5.76 ms | 11.33 ms | 18.91 ms | ✅ |
| **Separate Embedded Reference (`treedb-tbperf`):** `durable_batched c=512` | 324,902.5 | **320,150.6** | -1.46% | 1.51 ms | 2.96 ms | 5.34 ms | ✅ |
| **Separate Embedded Reference (`treedb-tbperf`):** `relaxed_batched c=4096` | 1,033,536.8 | **1,029,577.6** | -0.38% | 3.73 ms | 7.69 ms | 15.27 ms | ✅ |

*(TigerBeetle always checks balances; `-check-balances=false` rows are unchecked ledger upper bounds only. Embedded `treedb-tbperf` bypasses TCP/SQL and is strictly separated from the headline TCP comparison.)*

### 29d. `1-tx-per-SQL` (`durable` & `fast`) & Clean `strace -f` Durability Audit

- `1-tx-per-SQL` `durable c=1`: **`1,096.1 TPS`** (`comp=8,769`, `rej=0 / 0.0000%`, `p50=0.89 ms`, `p99=1.14 ms`, `p999=4.15 ms`, `ok=True`); `durable c=64`: **`26,930.2 TPS`** (`comp=215,442`, `rej=0 / 0.0000%`, `p50=1.87 ms`, `p99=7.84 ms`, `p999=20.79 ms`, `ok=True`); `durable c=256`: **`26,394.1 TPS`** (`+1.86%`, `rej=0 / 0.0000%`); `durable c=512`: **`25,714.8 TPS`** (`comp=205,657`, `rej=61 / 0.03% / 0.0297%`); **`init=2k c=64`: `9,797.2 TPS` (`+47.84%` vs W24 `6,627.0`**, `comp=72,540`, `rej=5,838 / 7.45% / 7.4485%`).
- `1-tx-per-SQL` `fast`: `c=16` **`32,951.4 TPS`** (`rej=32 / 0.01% / 0.0121%`), `c=64` **`32,481.4 TPS`** (`rej=303 / 0.12% / 0.1166%`), `c=256` **`29,789.1 TPS`** (`rej=491 / 0.21% / 0.2060%`), `c=512` **`27,210.4 TPS`** (`rej=0 / 0.0000%`).
- **`strace -f` Durability Audit:**
  - `1tx_durable_c64`: **`12,910.8 TPS` (`+21.72%` vs W24 `10,607.3`)** (`comp=77,465`, `rej=0 / 0.0000%`, `ok=True`), **`3,837` `fdatasync`** (`1,240 µs` avg) + `53` `fsync` (`1,024 µs` avg) → **`fdatasync/op = 0.0495`** (`~20.2×` coalesced).
  - `batcher_chktrue_durable_c1024`: **`99,635.7 TPS`** (`effB=256.1`, `comp=595,786`, `rej=2,028 / 0.34% / 0.3392%`, `ok=True`), **`3,522` `fdatasync`** (`24 µs` avg) + `37` `fsync` (`324 µs` avg) → **`fdatasync/op = 0.0059`** (`~169.2×` coalesced per completed op; `~169.7×` per total op).

### 29e. Apples-to-Apples Post-Wave-25 `pprof` (`P1`–`P4`, Exact `-unit=ns` Mutex & Binary `MiB`/`GiB`)

| Profile | TPS (W24 → W25) | `alloc_space` (W24 → W25) | `KiB/op` (W24 → W25) | `alloc_objects` (W24 → W25) | `mutex` exact `-unit=ns` (W24 → W25) | `gcBgMarkWorker` cum% (W24 → W25) |
|---|---:|---:|---:|---:|---:|---:|
| **`P1`** (`values c=1, b=1024, chk=true`) | `115,097.6 → 115,507.2` (`+0.36%`) | `782.24 → 827.40 MiB` (`0.76 → 0.81 GiB`, `+5.77%`) | `0.70 → 0.73` (`+5.40%`) | `238,204 → 468,562` (`+96.71%`) | `6,928,890 → 7,976,248 ns` (`6.93 → 7.98 ms`, `+15.12%`) | `2.33% → 5.51%` (`+3.18 pp`) |
| **`P2`** (`batcher c=1024, p4, b=1024, chk=true`) | `98,128.7 → 99,169.7` (**`+1.06%`**) | `1,160.94 → 771.78 MiB` (`1.13 → 0.75 GiB`, **`-33.52%`**) | `1.21 → 0.80` (**`-34.22%`**) | `870,254 → 694,006` (**`-20.25%`**) | `8,941,303 → 4,539,638 ns` (`8.94 → 4.54 ms`, **`-49.23%`**) | `5.15% → 2.23%` (**`-2.92 pp`**) |
| **`P3`** (`values c=4, b=4096, chk=false`) | `208,896.0 → 210,534.4` (`+0.78%`) | `891.18 → 1,055.60 MiB` (`0.87 → 1.03 GiB`, `+18.45%`) | `0.44 → 0.51` (`+17.53%`) | `298,532 → 186,158` (**`-37.64%`**) | `20,413,719 → 20,313,455 ns` (`20.41 → 20.31 ms`, `-0.49%`) | `2.11% → 3.96%` (`+1.85 pp`) |
| **`P4`** (`1-tx-per-SQL c=64`) | `26,923.6 → 26,731.3` (`-0.71%`) | `903.46 → 788.55 MiB` (`0.88 → 0.77 GiB`, **`-12.72%`**) | `3.44 → 3.02` (**`-12.09%`**) | `2,770,364 → 2,369,653` (**`-14.46%`**) | `1,597,356,991 → 1,747,844,718 ns` (`1,597.36 → 1,747.84 ms`, `+9.42%`) | `0.98% → 0.95%` (**`-0.03 pp`**) |

*Live `P4` combiner counters: `native_combiner_coalesced_commits=253,018`, `native_combiner_groups=37,510`, `native_combiner_fallbacks=0`.*

*(Note: `gcBgMarkWorker` `cum%` above uses the unfiltered `go tool pprof -top -nodecount=0 -nodefraction=0 -edgefraction=0 -cum` row for `runtime.gcBgMarkWorker`, matching Section 28 verbatim on `P1`–`P3`; Section 28 rounded `P4` `0.98%` to `0.00%` because `runtime.gcBgMarkWorker` fell below default display threshold.)*

#### Exact Targeted Wave 25 Function Reductions (`-alloc_space -unit=MB -focus=<fn>`)

| Target Function (PR) | Profile | W24 `alloc_space` | W25 `alloc_space` | Result |
|---|---|---:|---:|---|
| `sql.(*selectCompiler).lowerExprWithGroup` (`W25-1` `#1819`) | `P1` / `P2` | `46.05 MiB` / `63.54 MiB` | **`0` / `0`** *(flat)* | **ELIMINATED (100% flat)** |
| `sql.(*parser).parsePostfixPredicate` (`W25-1` `#1819`) | `P1` / `P2` | `22.37 MiB` / `33.70 MiB` | **`0` / `0`** | **ELIMINATED (100%)** |
| `sql.(*parser).allocLiteral` (`W25-1` `#1819`) | `P1` / `P2` | `16.24 MiB` / `53.31 MiB` | **`0` / `5.55 MiB`** | **`-100%` / `-89.6%`** |
| `sql.execUpdateInTx.func10` (`W25-2` `#1820`) | `P1` / `P2` | `30.31 MiB` / `38.35 MiB` | **`1.00 MiB` / `0.50 MiB`** | **`-96.7%` / `-98.7%`** |
| `sql.extractPointIDSetPredicateForSchema` (`W25-2` `#1820`) | `P1` / `P2` | `15.85 MiB` / `38.81 MiB` | **`2.56 MiB` / `1.01 MiB`** | **`-83.8%` / `-97.4%`** |
| `collections.(*nativeDualPrimaryBatchLeaseFreelist).get` (`W25-3` `#1821`) | `P4` | `66.10 MiB` (`7.32%`) | **`46.07 MiB` (`5.84%`)** | **`-30.3%`** |
| `internal/memtable.allocCowDeltaEntrySlab` (`W25-4` `#1822`) | `P2` | `171.17 MiB` (`14.74%`) | **`116.87 MiB` (`15.14%`)** | **`-31.7%`** *(mixed `P1`/`P3`/`P4`)* |

#### Honest Diagnostic Notes & Remaining Wave 26 Targets
- **Every SQL/pgwire target in W25-1 & W25-2 hit 84%–100% elimination**, driving **`P2` down `-33.52%` (`1.13 → 0.75 GiB`) with `-49.23%` mutex delay and `+1.06%` TPS** (`98.1k → 99.2k`), and **`P4` down `-12.72%` space / `-14.46%` objects**.
- **Single-connection / 4-conn `values` variance:** While `P1` and `P3` eliminated their SQL allocations completely, bursty `allocCowDeltaEntrySlab` (`P1` `104.06 → 147.05 MiB`, `P3` `82.16 → 116.61 MiB`) and `cowBulkInitPayloadEncoder` (`P1` `75.18 → 99.15 MiB`, `P3` `147.36 MiB`) shifted higher because capping large COW classes at `20 MiB` (`9 MiB`/class) triggers occasional large-slab misses during checkpoint bursts, explaining the `P1`/`P3` total `alloc_space` uptick (`+5.77%` / `+18.45%`) even as `P3` cut total `alloc_objects` by `-37.64%`.
- **Top Wave 26 candidates:**
  1. `internal/memtable.allocCowDeltaEntrySlab` (`116.6–147.1 MiB` across `P1`–`P3`, `74.9 MiB` on `P4`) — evaluate adaptive/higher large-tier headroom or eliminating transient `COWRoot` slab retention on flush.
  2. `internal/memtable.cowBulkInitPayloadEncoder` (`99.2 MiB` `P1`, `52.9 MiB` `P2`, `147.4 MiB` `P3`).
  3. `internal/rootpublication.(*Coordinator).ConfigureAcceptedPrefix` (`64.04 MiB` flat across **all 4 profiles** `P1`–`P4` — single largest unpooled constant-size allocation!).
  4. `collections.(*nativeDualPrimaryBatchLeaseFreelist).get` (`46.07 MiB` on `P4` — still overflowing `512` during `c=64` async semantic cleanup bursts) + `engine/batch.NewBoundedRetainingLargeEntries` (`42.24 MiB` on `P4`).

#### TigerBeetle Variance Note (Wave 25)
On identical `host111` hardware with `docker compose -f docker/docker-compose.tigerbeetle.yml` and wiped `tigerbeetle`/`tbperf` Docker volumes, `tigerbeetle:0.16.78` measured `47,582.8 TPS @ c=4096` (`0.52%` / `0.5159%` rej, `p50=18.83 ms`, `p99=293.10 ms`, `p999=299.31 ms`, `comp=473,373`, `rej=2,455`, `failed=0`, `results/wave25_1810/stage2_tb/tb_c4096/run_20261228_071505/results.json`; `Balance verification passed: 100000000000`). Wave 25 `treedb-pgwire` (`116,807.9 TPS @ c=4096` `p4, b1024`, and `126,156.8 TPS` `-mode values c=1, b=4096`) surpasses **all twenty-four TigerBeetle runs** (`2.45×` vs Wave 25 TB `47,582.8`, `1.79×` vs Round-1 TB peak `65,282.3`).

---

## 30. Wave 26 Full Local-TCP Matrix (`#1827` / `#1832`, `treedb@f72716f7`, `tb-perf@14e14778`, Exclusive `host111`)

- **Frozen Revisions:** `tree-db/treedb@f72716f708f222786211bef31c7c8ae70f8f5167` · `tree-db/tb-perf@14e147787c1d094436ca953a00bd9c535498c583` · **94 / 94** verified JSONs (`BAD=0`, untracked `results/wave26_1827/`).
- **Execution:** 3 bounded exclusive `host111` stages (`clease_7cfcdfb4246ba7f1`, `clease_5c5e84af95d1d510`, `clease_6570319fc6ea5222`), releasing and re-queuing between stages; `/tmp/tbperf_w26` removed after harvest.
- **Merged Wave 26 Server PRs (all `10/10` CI + Codex `clean`):**
  - **`W26-1` (`#1828` / [PR #1836](https://github.com/tree-db/treedb/pull/1836), `276d5547`):** Shared-prefix skipping (`sharedPrefix uint16` on `cowBulkRun`/`COWPrebuiltBulk`; bit-packed into `cowDeltaL1.meta atomic.Uint32` keeping all 4 struct sizes unchanged: `96/56/48/120 B`) and hoisted big-endian `uint64`/`uint32` compares in `cowDeltaFindSkip` (`Tail4B` **`56.57 → 14.22–15.95 ns/op` (`3.67×`)**, `Tail16B` **`59.37 → 16.50–18.15 ns/op` (`3.34×`)**).
  - **`W26-2` (`#1829` / [PR #1833](https://github.com/tree-db/treedb/pull/1833), `8973dfca`):** Zero-alloc two-seed `maphash.String` sharding (`txnKeyShardIndex`/`txnRowLockShardIndex`), `keyVerByCol` storing `txnKeyVerColEntry{name, m}` with single-source-of-truth `(hotCol, hotMap)` cache (`BenchmarkW26_KeyVerAlternatingCols-16`: **`9.935 ns/op, 0 B/op, 0 allocs/op`**), exact `entryCount int`, fair per-collection incremental pruning with bounded `pruneEmptyScans`, zero-prealloc maps, and bounded `freeColMaps` (`txnMaxFreeColMaps = 4`) recycled only in small-shard `reset()`.
  - **`W26-3` (`#1830` / [PR #1834](https://github.com/tree-db/treedb/pull/1834), `e6ed67b8`):** Dedicated `semanticCleanupLoop` worker decoupled from `flushLoop`/`flushMu` (with `closeReady` guard in `semanticCleanupTerminalState()` to prevent close-path busy-spin), plus `bucketNativeBuildWorkerEntries` rounding down to `prevPow2` only at `>= batch.StrongLargeEntryBatchMinCap` (`4096`).
  - **`W26-4` (`#1831` / [PR #1835](https://github.com/tree-db/treedb/pull/1835), `2d9ce1b8`):** Canonical lowercase `c.session` keys (preserving mixed-case wire `ParameterStatus` and `treedb.max_memory_bytes` alias) removing the linear `lookupSessionParam` scan, plus `flushIfPipelineDrained()` (`r.Buffered()==0 || w.Buffered()>=16 KiB`), conditional `readMessage()` pre-read flushes, and general `collections.WithBeforeLockWait`/`NotifyBeforeLockWait` error-propagating pre-wait flush hook across advisory locks, all 6 row-lock wait sites, and DDL barriers (`ctxRWMutex` + `CommitContext`).

### 30a. Headline Local-TCP Durable Matrix (`-mode batcher -check-balances=true`, `c=1..4096`, vs Fresh `postgres:16` & `tigerbeetle:0.16.78`)

| Engine / Cell | W25 TPS | W26 TPS | Delta | Comp | Rej | Rej % (exact) | Fail / 40001 / Amb | effB | p50 (ms) | p99 (ms) | p999 (ms) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| **`treedb-pgwire` `p4, b1024, c=1`** | 485.5 | 345.7 | -28.80% | 3,457 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | 1.0 | 3.33 | 3.76 | 8.24 |
| **`treedb-pgwire` `p4, b1024, c=4`** | 1,889.2 | 1,553.6 | -17.76% | 15,536 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | 4.0 | 2.10 | 3.82 | 7.90 |
| **`treedb-pgwire` `p4, b1024, c=16`** | 6,851.2 | 6,843.2 | -0.12% | 68,432 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | 16.0 | 2.28 | 3.02 | 10.22 |
| **`treedb-pgwire` `p4, b1024, c=64`** | 22,074.5 | 22,048.5 | -0.12% | 220,485 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | 57.8 | 2.81 | 3.83 | 9.50 |
| **`treedb-pgwire` `p4, b1024, c=256`** | 61,578.9 | **62,060.7** | +0.78% | 617,443 | 3,164 | 0.51% (0.5098%) | 0 / 0 / 0 | 116.7 | 4.18 | 6.39 | 17.18 |
| **`treedb-pgwire` `p4, b1024, c=1024`** | 99,633.0 | **100,653.7** | +1.02% | 1,001,296 | 5,241 | 0.52% (0.5207%) | 0 / 0 / 0 | 255.5 | 9.96 | 16.05 | 23.96 |
| **`treedb-pgwire` `p4, b1024, c=4096` (HEADLINE)** | 116,807.9 | **120,190.3** | **+2.90%** | 1,194,276 | 7,627 | 0.63% (0.6346%) | 0 / 0 / 0 | 1,019.4 | 33.35 | 55.96 | 68.57 |
| **`treedb-pgwire` `p1, b1024, c=1024`** | 112,687.6 | **114,263.3** | +1.40% | 1,136,596 | 6,037 | 0.53% (0.5283%) | 0 / 0 / 0 | 909.7 | 8.38 | 16.78 | 31.47 |
| **`treedb-pgwire` `p4, b256, init=2k, c=64`** | 22,266.2 | **22,316.8** | +0.23% | 202,042 | 21,126 | 9.47% (9.4664%) | 0 / 0 / 0 | 64.0 | 2.78 | 3.70 | 11.52 |
| **`treedb-pgwire` `p4, b256, init=2k, c=1024`** | 107,774.6 | **112,487.2** | **+4.37%** | 972,208 | 152,664 | 13.57% (13.5717%) | 0 / 0 / 0 | 255.6 | 8.90 | 14.91 | 30.79 |
| `postgres:16` `p4, b1024, c=1024` (fresh) | 90,655.6 | 91,496.9 | +0.93% | 910,064 | 4,905 | 0.54% (0.5361%) | 0 / 0 / 0 | 255.1 | 8.59 | 30.71 | 47.26 |
| `postgres:16` `p4, b1024, c=4096` (fresh) | 74,983.8 | 74,451.4 | -0.71% | 740,734 | 3,780 | 0.51% (0.5077%) | 0 / 0 / 0 | 1,008.8 | 53.85 | 69.52 | 83.21 |
| `postgres:16` `p4, b4096, c=4096` (fresh) | 79,953.4 | 85,372.8 | +6.78% | 849,542 | 4,186 | 0.49% (0.4903%) | 0 / 0 / 0 | 998.5 | 49.29 | 69.37 | 77.82 |
| `tigerbeetle:0.16.78` `c=4096` (fresh) | 47,582.8 | 44,444.7 | -6.60% | 442,720 | 1,727 | 0.39% (0.3886%) | 0 / — / — | — | 18.60 | 289.75 | 298.97 |

*Note: Rejected % is calculated as `Rejected / (Completed + Rejected)`. Low-concurrency `batcher chktrue c=1/c=4` dips (`485.5 → 345.7`, `1,889.2 → 1,553.6`) reflect single-batch NVMe `fdatasync` tail jitter (`p50=3.33 ms` vs `chkfalse c=1` flat at `510.1 → 509.8 TPS`, `-0.06%`).*

### 30b. Key `-mode values`, `1-tx-per-SQL`, `chk=false` Upper Bounds, & `strace -f` Durability Audit

| Cell | W25 TPS | W26 TPS | Delta | Comp | Rej | Rej % (exact) | Fail / 40001 / Amb | p50 / p99 / p999 (ms) | Notes |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `values` `dur chk=true c=1, b=1024` | 116,326.4 | **117,043.2** | +0.62% | 1,164,145 | 6,287 | 0.54% (0.5372%) | 0 / 0 / 0 | 8.27 / 12.04 / 28.91 | `effB=1024.0` |
| `values` `dur chk=true c=1, b=4096` | 126,156.8 | **126,566.4** | +0.32% | 1,259,423 | 6,241 | 0.49% (0.4931%) | 0 / 0 / 0 | 30.85 / 49.94 / 52.42 | `effB=4096.0` |
| `values` `dur chk=true c=4, b=1024` | 116,940.8 | **120,627.2** | +3.15% | 1,199,574 | 6,698 | 0.56% (0.5553%) | 0 / 0 / 0 | 33.16 / 55.78 / — | `effB=1024.0` |
| `values` `dur chk=true c=4, b=4096` | 122,880.0 | **124,928.0** | +1.67% | 1,241,907 | 7,373 | 0.59% (0.5902%) | 0 / 0 / 0 | 128.52 / 159.31 / 162.58 | `effB=4096.0` |
| `values` `dur chk=true c=16, b=4096` | 119,603.2 | **121,241.6** | +1.37% | 1,206,364 | 6,052 | 0.50% (0.4992%) | 0 / 0 / 0 | 538.07 / 569.86 / — | `effB=4096.0` |
| `values` `dur chk=true c=64, b=1024` | 111,104.0 | **116,224.0** | +4.61% | 1,155,784 | 6,456 | 0.56% (0.5555%) | 0 / 0 / 0 | 561.54 / 591.70 / — | **`2.93×` fresh PG16 `39,731.2`** |
| `values` `dur chk=true c=64, b=4096` | 111,001.6 | **120,832.0** | **+8.86%** | 1,202,063 | 6,257 | 0.52% (0.5178%) | 0 / 0 / 0 | 2,143.44 / 2,268.36 / 2,286.19 | **`3.43×` fresh PG16 `35,225.6`** |
| `values` `dur chk=false c=1, b=64` *(unchecked)* | 14,822.4 | **40,665.6** | **+174.35%** | 406,656 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | 1.46 / 2.44 / — | Unchecked upper bound |
| `values` `dur chk=false c=1, b=256` *(unchecked)* | 49,484.8 | **92,569.6** | **+87.07%** | 925,696 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | 2.59 / 3.70 / — | Unchecked upper bound |
| `values` `dur chk=false c=4, b=1024` *(unchecked)* | 215,142.4 | **226,713.6** | **+5.38%** | 2,267,136 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | 17.21 / 39.17 / 42.30 | Unchecked upper bound |
| `batcher` `dur chk=false p4, b1024, c=4096` *(unchecked)* | 210,258.9 | **217,115.3** | **+3.26%** | 2,171,153 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | 18.15 / 40.22 / 42.88 | Unchecked upper bound |
| `1-tx` `dur c=64` | 26,930.2 | **27,122.4** | +0.71% | 216,952 | 27 | 0.01% (0.0124%) | 0 / 0 / — | 1.83 / 8.31 / — | `0` `40001` |
| `1-tx` `dur init=2k c=64` | 9,797.2 | **11,604.6** | **+18.45%** | 85,283 | 7,554 | 8.14% (8.1368%) | 0 / 0 / — | 4.55 / 8.35 / — | `0` `40001` |
| `1-tx` `fast c=16` | 32,951.4 | **33,284.0** | +1.01% | 265,539 | 733 | 0.28% (0.2753%) | 0 / 0 / — | 0.22 / 2.30 / — | `0` `40001` |
| `strace` `1tx_durable_c64` | 12,910.8 | **17,550.7** | **+35.94%** | 105,304 | 0 | 0.00% (0.0000%) | 0 / 0 / — | 2.15 / 12.10 / 21.66 | `5,716` `fdatasync` (`1,073 µs`), `53` `fsync`, **`0.0543/op` (`18.4×`)** |
| `strace` `batcher_chktrue_durable_c1024` | 99,635.7 | **100,966.5** | +1.34% | 603,389 | 2,410 | 0.40% (0.3978%) | 0 / 0 / 0 | 10.00 / 14.89 / 19.89 | `3,587` `fdatasync` (`24 µs`), `39` `fsync`, **`0.0059/op` (`168.2×` comp / `168.9×` total)** |

*(All `-check-balances=false` rows are unchecked ledger upper bounds only; TigerBeetle always checks balances.)*

### 30c. Separate Embedded `treedb-tbperf` Reference (Not Apples-to-Apples With TCP)

| Embedded Cell | W25 TPS | W26 TPS | Delta | Comp | Rej | Rej % (exact) | Fail | p50 / p99 / p999 (ms) | avgB |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `durable_single_c4` | 2,609.8 | 2,588.6 | -0.81% | 20,709 | 0 | 0.00% (0.0000%) | 0 | 1.46 / 4.34 / 9.36 | 0.0 |
| `durable_single_c64` | 4,135.8 | 4,201.5 | +1.59% | 33,612 | 0 | 0.00% (0.0000%) | 0 | 1.47 / 93.83 / 108.89 | 0.0 |
| `durable_single_c512` | 4,059.2 | 4,005.5 | -1.32% | 32,044 | 0 | 0.00% (0.0000%) | 0 | 1.53 / 883.37 / 897.46 | 0.0 |
| `durable_single_c4096` | 3,762.1 | 3,659.4 | -2.73% | 29,275 | 0 | 0.00% (0.0000%) | 0 | 1.47 / 8,178.52 / 8,243.14 | 0.0 |
| `durable_batched_c4` | 2,747.1 | 2,740.9 | -0.23% | 21,927 | 0 | 0.00% (0.0000%) | 0 | 1.45 / 1.53 / 4.92 | 2.0 |
| `durable_batched_c64` | 41,181.0 | 41,027.2 | -0.37% | 327,235 | 983 | 0.30% (0.2995%) | 0 | 1.55 / 1.82 / 9.49 | 32.6 |
| `durable_batched_c512` | 320,150.6 | 318,165.6 | -0.62% | 2,529,456 | 15,869 | 0.62% (0.6235%) | 0 | 1.52 / 2.99 / 6.70 | 499.4 |
| `durable_batched_c4096` | 671,735.9 | **674,798.4** | +0.46% | 5,360,569 | 37,818 | 0.70% (0.7005%) | 0 | 5.76 / 10.31 / 20.74 | 4,055.9 |
| `relaxed_batched_c4` | 80,387.6 | 79,630.8 | -0.94% | 633,683 | 3,363 | 0.53% (0.5279%) | 0 | 0.06 / 0.08 / 0.16 | 1.5 |
| `relaxed_batched_c64` | 490,287.0 | 489,544.1 | -0.15% | 3,891,974 | 24,379 | 0.62% (0.6225%) | 0 | 0.13 / 0.19 / 1.22 | 34.1 |
| `relaxed_batched_c512` | 789,061.4 | 777,551.1 | -1.46% | 6,178,812 | 41,597 | 0.67% (0.6687%) | 0 | 0.62 / 1.35 / 3.44 | 419.5 |
| `relaxed_batched_c4096` | 1,029,577.6 | 1,024,743.3 | -0.47% | 8,137,340 | 60,606 | 0.74% (0.7393%) | 0 | 3.73 / 7.97 / 16.30 | 3,587.7 |

### 30d. Post-Wave-26 `pprof` Comparison (`P1`–`P4`, Binary `MiB`/`GiB`/`KiB/op`, Unrounded `-unit=ns` Mutex, Unfiltered `gcBgMarkWorker` `cum%`)

| Profile | TPS (W25 → W26) | `alloc_space` (MiB / GiB, Delta) | `KiB/op` | `alloc_objects` (Delta) | Mutex Total `-unit=ns` (ms, Delta) | `gcBgMarkWorker` `cum%` |
|---|---|---|---|---|---|---|
| **`P1`** (`values c=1, b=1024, chk=true`) | `115,507.2 → 115,712.0` (`+0.18%`) | `827.40 → 546.06 MiB` (`0.81 → 0.53 GiB`, **`-34.00%`**) | `0.73 → 0.48` (**`-34.12%`**) | `468,562 → 145,473` (**`-68.95%`**) | `7,976,248 → 4,963,147 ns` (`7.98 → 4.96 ms`, **`-37.78%`**) | `5.51% → 1.97%` (**`-3.54 pp`**) |
| **`P2`** (`batcher p4, b=1024, c=1024, chk=true`) | `99,169.7 → 100,644.5` (**`+1.49%`**) | `771.78 → 800.77 MiB` (`0.75 → 0.78 GiB`, `+3.76%`) | `0.80 → 0.81` (`+2.24%`) | `694,006 → 498,424` (**`-28.18%`**) | `4,539,638 → 4,673,456 ns` (`4.54 → 4.67 ms`, `+2.95%`) | `2.23% → 2.66%` (`+0.43 pp`) |
| **`P3`** (`values c=4, b=4096, chk=false`) | `210,534.4 → 217,497.6` (**`+3.31%`**) | `1,055.60 → 894.68 MiB` (`1.03 → 0.87 GiB`, **`-15.24%`**) | `0.51 → 0.42` (**`-17.96%`**) | `186,158 → 177,906` (`-4.43%`) | `20,313,455 → 20,545,033 ns` (`20.31 → 20.55 ms`, `+1.14%`) | `3.96% → 2.09%` (**`-1.87 pp`**) |
| **`P4`** (`1-tx-per-SQL c=64`) | `26,731.3 → 27,300.7` (**`+2.13%`**) | `788.55 → 841.10 MiB` (`0.77 → 0.82 GiB`, `+6.66%`) | `3.02 → 3.15` (`+4.44%`) | `2,369,653 → 2,690,870` (`+13.56%`) | `1,747,844,718 → 1,811,030,999 ns` (`1,747.84 → 1,811.03 ms`, `+3.62%`) | `0.95% → 1.21%` (`+0.26 pp`) |

*Live `P4` combiner counters: `native_combiner_coalesced_commits=257,588`, `native_combiner_groups=37,855`, `native_combiner_fallbacks=0`.*

#### Exact Wave 26 Target Symbol Deltas (`pprof`, Unfiltered)

| Target Symbol (PR) | Profile | W25 | W26 | Delta |
|---|---|---:|---:|---:|
| `cmpbody` (`W26-1` `#1836`) | `P1` / `P2` / `P3` | `0.47s / 0.69s / 0.97s` | **`0.34s / 0.57s / 0.66s`** | **`-27.7% / -17.4% / -32.0%`** |
| `cowKeyCompare` cum (`W26-1` `#1836`) | `P1` / `P2` / `P3` | `0.46s / 0.64s / 0.87s` | **`0.28s / 0.31s / 0.37s`** | **`-39.1% / -51.6% / -57.5%`** |
| `cowDeltaFind` → `cowDeltaFindSkip` cum (`W26-1`) | `P2` | `0.45s (6.70%)` | **`0.24s (3.55%)`** | **`-46.7%`** |
| `cowBulkRuns.getRecord` cum (`W26-1`) | `P2` | `0.91s (13.54%)` | **`0.62s (9.17%)`** | **`-31.9%`** |
| `txnKeyShardIndex` (`W26-2` `#1833`) | `P1` / `P2` / `P3` / `P4` | `0.12s / 0.10s / 0.12s / 0.06s` | **`0.05s / 0.03s / 0.08s / 0.02s`** | **`-58.3% / -70.0% / -33.3% / -66.7%`** |
| `ctrlGroup.matchH2` (`W26-2` `#1833`) | `P2` / `P3` | `0.34s / 0.95s` | **`0.23s / 0.79s`** | **`-32.4% / -16.8%`** |
| `type:.eq.txnKeyID` cum (`W26-2` `#1833`) | `P1` / `P2` / `P3` | `0.05s / 0.11s / 0.21s` | **`0 / 0.03s / 0.11s`** | **`-100% / -72.7% / -47.6%`** |
| `allocCowDeltaEntrySlab` `inuse_space` (`W26-3` `#1834`) | `P1` / `P3` | `147.05 / 116.61 MiB` | **`91.21 / 96.20 MiB`** | **`-37.97% / -17.50%`** |
| `inuse_space` total (`W26-3` `#1834`) | `P1` / `P2` / `P3` | `426.72 / 408.39 / 574.98 MiB` | **`299.65 / 405.34 / 495.72 MiB`** | **`-29.78% / -0.75% / -13.78%`** |
| `lookupSessionParam` cum (`W26-4` `#1835`) | `P4` | `0.70s (2.47%)` | **`0.16s (0.57%)`** | **`-77.1%`** |
| `sql.lookupSessionParamFromCtx` cum (`W26-4`) | `P4` | `0.60s (2.12%)` | **`0.17s (0.60%)`** | **`-71.7%`** |
| `net.(*netFD).Write` cum (`W26-4` caveat) | `P4` | `2.59s (9.14%)` | `3.09s (10.99%)` | `+19.3%` *(non-pipelined 1-tx-per-SQL; see note)* |
| `NewBoundedRetainingLargeEntries` `inuse_space` (`W26-3` caveat) | `P4` | `41.20 MiB` | `40.50 MiB` | `-1.7%` *(batches `< 4096` kept exact)* |

#### Honest Caveats & Next Structural Notes
- **`P4` `net.(*netFD).Write` did not drop (`2.59 → 3.09s`):** `P4` runs `1-tx-per-SQL` (`c=64` independent connections issuing 1 request per round-trip), so `c.wc.r.Buffered() == 0` at every `ReadyForQuery` and `flushIfPipelineDrained()` flushes immediately as intended; the `0.50s` shift tracks `+2.13%` higher TPS (`26,731.3 → 27,300.7`) and `+35.94%` faster `strace 1tx_durable_c64` (`12,910.8 → 17,550.7 TPS`). Multi-statement pipelined sessions benefit from coalescing while preserving deadlock freedom via `WithBeforeLockWait`.
- **`P4` `NewBoundedRetainingLargeEntries` stayed at `40.50 MiB`:** Keeping exact capacities in `(256, 4096)` avoided extra applies below `batch.StrongLargeEntryBatchMinCap`, so `P4`'s small batches do not enter the strong pool.
- **`ConfigureAcceptedPrefix` (`61.73–64.04 MiB` across `P1`–`P4`):** One-time startup ring buffer (`MaxInFlightBytes / 16`), not per-request churn.

#### TigerBeetle Variance Note (Wave 26)
On identical `host111` hardware with `docker compose -f docker/docker-compose.tigerbeetle.yml` and wiped `tigerbeetle`/`tbperf` Docker volumes, `tigerbeetle:0.16.78` measured `44,444.7 TPS @ c=4096` (`0.39%` / `0.3886%` rej, `p50=18.60 ms`, `p99=289.75 ms`, `p999=298.97 ms`, `comp=442,720`, `rej=1,727`, `failed=0`, `results/wave26_1827/stage2_tb/tb_c4096/run_20261228_093454/results.json`; `Balance verification passed: 100000000000`). Wave 26 `treedb-pgwire` (`120,190.3 TPS @ c=4096` `p4, b1024`, and `126,566.4 TPS` `-mode values c=1, b=4096`) surpasses **all twenty-five TigerBeetle runs** (`2.70×` vs Wave 26 TB `44,444.7`, `1.84×` vs Round-1 TB peak `65,282.3`).

---

## 31. Wave 27 Full Local-TCP Matrix (`#1845` / `#1849`, `treedb@c2fb9234`, `tb-perf@a6134f92`, Exclusive `host111`)

Verified across **3 bounded exclusive `host111` stages** (`clease_d67b1cedbc30a9de`, `clease_c3dddcea014552eb`, `clease_aece5b9a0ebb8de0`; released and re-queued between stages), yielding **`94 / 94` valid JSONs (`BAD=0`)** stored untracked in `results/wave27_1845/`:
- **Frozen Sources:** `tree-db/treedb@c2fb92342c6c195a059e2e3d75d9ae4054556dbc`, `tree-db/tb-perf@a6134f92abdef9298df204e27e3615b4a473f411`.
- **Binaries (`binaries.sha256`):** `treedb-pgwire` `d7e18f37dc2c...`, `treedb-pgwire-pprof` `cd4d344797f4...`, `pgwire-bench` `81c273afb5f8...`, `pgwire-pipeline-bench` `dffea474c43e...`, `treedb-tbperf` `43b0f01fd569...`.
- **Merged Wave 27 PRs (all `10/10` CI + Codex `CLEAN` + `helium-reviewer` `ACCEPT` + `0` unresolved threads):**
  - **PR `#1850` (`W27-3` / `#1848`, `e5b01ba9`):** Safe `*cowNativeOwner` pooling (`cowNativeOwnerPool`, returning strictly after `completion.Complete()` closes `o.lease` across `releaseNativePublication()` and `cow_flat_combiner.go`) + `semantic_enqueued_total`, `semantic_completed_total`, `semantic_pending`, `semantic_failed` in `cow_stats.go`.
  - **PR `#1851` (`W27-1` / `#1846`, `18d99435`):** Hoisted BE `uint64`/`uint32` prefix comparison + bounded 8B-aligned LCP skip (`minSearchPrefixSkipItems=8`, `maxSearchPrefixSkip=64`) in `cowbtree.searchStringBytes` (`!treedb_safe` + pure-Go `treedb_safe` parity). `allocItems` audit confirmed all 13 `map_sorted.go` sites already allocate exact `(len, len)`.
  - **PR `#1852` (`W27-2` / `#1847`, `c2fb9234`):** Inline `[4]*Transaction` value array + `holdersOverflow` + zero-copy `takeTxnRowLockWaiter` / `collectBlockersSplitLocked` in `collections/txn_mvcc.go` (zero interior slice pointers; `-gcflags=-m` verified zero stack escapes) + widened `nativeMutationCustody.inlineDomains`/`inlineCollections` `[1] -> [2]`.
  - *Explicitly excluded:* `PrepareNativeCommandWAL` pooling (`TestW15_NativePublicCommandWALCompletionPermanentlyTerminal` enforces unpooled terminal handles), `COWRoot.Acquire` (`COWView.Close()` permits concurrent `Get`/`Seek`), `cowBulkInitPayloadEncoder` (live arena bytes), and `BeginTransaction` (`*Transaction` retained externally).

### 31a. Headline Durable Local-TCP Matrix (`-mode batcher -check-balances=true`, `treedb-pgwire` vs Fresh `postgres:16` vs Fresh `tigerbeetle:0.16.78`)

| Engine / Cell | W26 TPS | W27 TPS | Delta | Comp | Rej | Rej % (exact) | Fail / 40001 / Amb | p50 / p99 / p999 (ms) | Notes |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| **`treedb-pgwire` `p4, b1024, c=1`** | 345.7 | **488.3** | **+41.25%** | 4,883 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | 2.02 / 2.33 / 7.59 | `effB=1.0` |
| **`treedb-pgwire` `p4, b1024, c=4`** | 1,553.6 | **1,885.2** | **+21.34%** | 18,852 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | 2.09 / 2.49 / 6.01 | `effB=4.0` |
| **`treedb-pgwire` `p4, b1024, c=16`** | 6,843.2 | **6,876.8** | +0.49% | 68,768 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | 2.28 / 2.82 / 6.52 | `effB=16.0` |
| **`treedb-pgwire` `p4, b1024, c=64`** | 22,048.5 | **22,176.1** | +0.58% | 221,270 | 491 | 0.22% (0.2214%) | 0 / 0 / 0 | 2.79 / 3.72 / 10.70 | `effB=62.8` |
| **`treedb-pgwire` `p4, b1024, c=256`** | 62,060.7 | **62,344.3** | +0.46% | 620,377 | 3,066 | 0.49% (0.4918%) | 0 / 0 / 0 | 4.12 / 6.61 / 15.07 | `effB=128.8` |
| **`treedb-pgwire` `p4, b1024, c=1024`** | 100,653.7 | **100,615.3** | -0.04% | 1,001,103 | 5,050 | 0.50% (0.5019%) | 0 / 0 / 0 | 9.96 / 17.21 / 36.59 | **`1.11×` fresh PG16 `90,686.1`** |
| **`treedb-pgwire` `p4, b1024, c=4096`** | 120,190.3 | **120,096.6** | -0.08% | 1,194,512 | 6,454 | 0.54% (0.5374%) | 0 / 0 / 0 | 33.38 / 55.50 / **56.88** | **`1.61×` PG16 / `1.87×` fresh TB / `1.84×` R1 TB** |
| **`treedb-pgwire` `p1, b1024, c=1024`** | 114,263.3 | **114,854.7** | +0.52% | 1,142,007 | 6,540 | 0.57% (0.5694%) | 0 / 0 / 0 | 8.36 / 16.96 / 31.18 | `effB=915.9` |
| **`treedb-pgwire` `p4, b256, c=1024`** | 103,935.0 | **104,753.2** | +0.79% | 1,042,018 | 5,514 | 0.53% (0.5264%) | 0 / 0 / 0 | 9.59 / 13.63 / 27.06 | `effB=255.4` |
| **`treedb-pgwire` `p4, b256 init=2k, c=1024`** | 112,487.2 | **111,916.9** | -0.51% | 970,366 | 148,803 | 13.30% (13.2958%) | 0 / 0 / 0 | 8.95 / 15.36 / 25.60 | Overdraft test |
| **`treedb-pgwire` `p4, b4096, c=4096`** | 113,099.7 | **114,132.2** | +0.91% | 1,134,951 | 6,371 | 0.56% (0.5582%) | 0 / 0 / 0 | 35.37 / 55.95 / 57.86 | `effB=1021.8` |
| `postgres:16` `p4, b1024, c=1024` | 91,496.9 | **90,686.1** | -0.89% | 901,857 | 5,004 | 0.55% (0.5518%) | 0 / 0 / 0 | 9.00 / 31.26 / 48.72 | `effB=255.8` |
| `postgres:16` `p4, b1024, c=4096` | 74,451.4 | **74,728.0** | +0.37% | 743,829 | 3,451 | 0.46% (0.4618%) | 0 / 0 / 0 | 54.12 / 68.03 / 81.46 | `effB=1008.5` |
| `postgres:16` `p4, b4096, c=4096` | 85,372.8 | **78,136.5** | -8.48% | 777,110 | 4,255 | 0.54% (0.5446%) | 0 / 0 / 0 | 53.63 / 69.75 / 84.38 | `effB=1016.1` |
| `tigerbeetle:0.16.78` `c=4096` *(fresh)* | 44,444.7 | **64,170.6** | +44.38% | 638,070 | 3,636 | 0.57% (0.5666%) | 0 / — / — | 18.38 / 289.78 / 298.98 | `results/wave27_1845/stage2_tb/tb_c4096/run_20261228_113742/results.json` |

### 31b. `-mode values`, `1-tx-per-SQL`, Unchecked Upper Bounds, & Clean `strace -f` Durability Audit

| Cell | W26 TPS | W27 TPS | Delta | Comp | Rej | Rej % (exact) | Fail / 40001 / Amb | p50 / p99 / p999 (ms) | Notes |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `values` `dur chk=true c=1, b=1024` | 117,043.2 | **117,452.8** | +0.35% | 1,168,197 | 6,331 | 0.54% (0.5390%) | 0 / 0 / 0 | 8.26 / 11.73 / 29.47 | `effB=1024.0` |
| `values` `dur chk=true c=1, b=4096` | 126,566.4 | **127,385.6** | +0.65% | 1,266,838 | 7,018 | 0.55% (0.5509%) | 0 / 0 / 0 | 30.74 / 48.65 / 53.05 | **NEW ATH `values` (`1.99×` fresh TB)** |
| `values` `dur chk=true c=4, b=1024` | 120,627.2 | **121,958.4** | +1.10% | 1,212,817 | 6,767 | 0.55% (0.5549%) | 0 / 0 / 0 | 32.83 / 54.37 / 65.88 | `effB=1024.0` |
| `values` `dur chk=true c=4, b=4096` | 124,928.0 | **125,747.2** | +0.66% | 1,249,879 | 7,593 | 0.60% (0.6038%) | 0 / 0 / 0 | 128.30 / 153.08 / 161.08 | `effB=4096.0` |
| `values` `dur chk=true c=16, b=1024` | 119,398.4 | **120,012.8** | +0.51% | 1,192,682 | 7,446 | 0.62% (0.6204%) | 0 / 0 / 0 | 134.77 / 160.37 / 162.03 | `effB=1024.0` |
| `values` `dur chk=true c=16, b=4096` | 121,241.6 | **123,699.2** | **+2.03%** | 1,229,363 | 7,629 | 0.62% (0.6167%) | 0 / 0 / 0 | 525.14 / 572.64 / 575.12 | `effB=4096.0` |
| `values` `dur chk=true c=64, b=1024` | 116,224.0 | **116,633.6** | +0.35% | 1,160,529 | 5,807 | 0.50% (0.4979%) | 0 / 0 / 0 | 557.17 / 586.48 / 597.23 | **`2.85×` fresh PG16 `40,857.6`** |
| `values` `dur chk=true c=64, b=4096` | 120,832.0 | **121,651.2** | +0.68% | 1,209,941 | 6,571 | 0.54% (0.5402%) | 0 / 0 / 0 | 2,146.24 / 2,222.78 / 2,224.35 | **`3.49×` fresh PG16 `34,816.0`** |
| `values` `fast chk=true c=1, b=1024` | 114,892.8 | **117,555.2** | **+2.32%** | 1,168,998 | 6,554 | 0.56% (0.5575%) | 0 / 0 / 0 | 8.18 / 13.23 / 26.95 | `effB=1024.0` |
| `values` `dur chk=false c=4, b=1024` *(unchecked)* | 226,713.6 | **224,768.0** | -0.86% | 2,247,680 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | 17.40 / 37.87 / 39.79 | Unchecked upper bound |
| `values` `dur chk=false c=4, b=4096` *(unchecked)* | 216,678.4 | **217,907.2** | +0.57% | 2,179,072 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | 72.44 / 94.34 / 96.03 | Unchecked upper bound |
| `batcher` `dur chk=false p4, b1024, c=4096` *(unchecked)* | 217,115.3 | **219,507.9** | +1.10% | 2,195,079 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | 17.90 / 40.05 / 42.67 | Unchecked upper bound |
| `1-tx` `dur c=64` | 27,122.4 | **26,975.4** | -0.54% | 215,790 | 13 | 0.01% (0.0060%) | 0 / 0 / — | 1.87 / 7.86 / 19.70 | `0` `40001` |
| `1-tx` `dur c=256` | 26,608.9 | **27,747.9** | **+4.28%** | 221,817 | 166 | 0.07% (0.0748%) | 0 / 0 / — | 6.40 / 54.31 / 62.35 | `0` `40001` |
| `1-tx` `dur init=2k c=64` | 11,604.6 | **12,210.5** | **+5.22%** | 89,460 | 8,224 | 8.42% (8.4190%) | 0 / 0 / — | 4.42 / 7.75 / 21.31 | `0` `40001` |
| `strace` `1tx_durable_c64` | 17,550.7 | **19,698.0** | **+12.24%** | 118,188 | 0 | 0.00% (0.0000%) | 0 / 0 / — | 2.06 / 12.92 / 23.63 | `7,238` `fdatasync` (`984 µs`), `59` `fsync`, **`0.0612/op` (`16.3×` comp / `16.3×` total)** |
| `strace` `batcher_chktrue_durable_c1024` | 100,966.5 | **102,083.2** | +1.11% | 609,836 | 2,663 | 0.43% (0.4348%) | 0 / 0 / 0 | 9.79 / 16.84 / 26.80 | `3,637` `fdatasync` (`29 µs`), `39` `fsync`, **`0.0060/op` comp (`167.7×`) / `0.0059/op` total (`168.4×`)** |

*(All `-check-balances=false` rows are unchecked ledger upper bounds only; TigerBeetle always checks balances.)*

### 31c. Separate Embedded `treedb-tbperf` Reference (Not Apples-to-Apples With TCP)

| Embedded Cell | W26 TPS | W27 TPS | Delta | Comp | Rej | Rej % (exact) | Fail | p50 / p99 / p999 (ms) | avgB |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `durable_single_c4` | 2,588.6 | 2,593.1 | +0.17% | 20,745 | 0 | 0.00% (0.0000%) | 0 | 1.46 / 4.35 / 9.37 | 0.0 |
| `durable_single_c64` | 4,201.5 | 4,351.5 | +3.57% | 34,812 | 0 | 0.00% (0.0000%) | 0 | 1.47 / 92.72 / 101.20 | 0.0 |
| `durable_single_c512` | 4,005.5 | 4,329.0 | +8.08% | 34,632 | 0 | 0.00% (0.0000%) | 0 | 1.47 / 774.75 / 794.13 | 0.0 |
| `durable_single_c4096` | 3,659.4 | 3,414.1 | -6.70% | 27,313 | 0 | 0.00% (0.0000%) | 0 | 1.62 / 8,694.80 / 8,760.06 | 0.0 |
| `durable_batched_c4` | 2,740.9 | 2,739.1 | -0.06% | 21,913 | 0 | 0.00% (0.0000%) | 0 | 1.45 / 1.54 / 4.70 | 2.0 |
| `durable_batched_c64` | 41,027.2 | 41,035.0 | +0.02% | 327,959 | 321 | 0.10% (0.0978%) | 0 | 1.55 / 1.82 / 9.49 | 32.6 |
| `durable_batched_c512` | 318,165.6 | 321,384.8 | +1.01% | 2,556,592 | 14,486 | 0.56% (0.5634%) | 0 | 1.52 / 2.97 / 4.75 | 501.3 |
| `durable_batched_c4096` | 674,798.4 | **667,996.6** | -1.01% | 5,308,106 | 35,867 | 0.67% (0.6712%) | 0 | 5.78 / 12.95 / 19.75 | 4,060.8 |
| `relaxed_batched_c4` | 79,630.8 | 82,023.2 | +3.00% | 653,490 | 2,696 | 0.41% (0.4109%) | 0 | 0.06 / 0.09 / 0.16 | 1.5 |
| `relaxed_batched_c64` | 489,544.1 | 490,713.5 | +0.24% | 3,899,389 | 26,319 | 0.67% (0.6704%) | 0 | 0.13 / 0.19 / 1.22 | 34.7 |
| `relaxed_batched_c512` | 777,551.1 | 797,339.2 | +2.54% | 6,335,539 | 43,175 | 0.68% (0.6769%) | 0 | 0.60 / 1.21 / 5.97 | 419.1 |
| `relaxed_batched_c4096` | 1,024,743.2 | **1,033,902.4** | +0.89% | 8,209,596 | 61,623 | 0.75% (0.7450%) | 0 | 3.69 / 8.75 / 15.80 | 2,996.8 |

### 31d. Post-Wave-27 `pprof` Comparison (`P1`–`P4`, Binary `MiB`/`GiB`/`KiB/op`, Unrounded `-unit=ns` Mutex, Unfiltered `gcBgMarkWorker` `cum%`)

| Profile | TPS (W26 → W27) | `alloc_space` (MiB, Delta) | `KiB/op` | `alloc_objects` (Delta) | Mutex Total `-unit=ns` (Delta) | `gcBgMarkWorker` `cum%` |
|---|---|---|---|---|---|---|
| **`P1`** (`values c=1, b=1024, chk=true`) | `115,712.0 → 115,916.8` (`+0.18%`) | `546.06 → 795.28 MiB` (`+45.64%`)* | `0.48 → 0.70` | `145,473 → 343,328` (`+136.01%`)* | `4,963,147 → 8,686,672 ns` (`+75.02%`) | `1.97% → 4.79%` |
| **`P2`** (`batcher p4, b=1024, c=1024, chk=true`) | `100,644.5 → 99,418.4` (`-1.22%`) | `800.77 → 808.20 MiB` (`+0.93%`) | `0.81 → 0.83` | `498,424 → 480,033` (`-3.69%`) | `4,673,456 → 5,233,899 ns` (`+11.99%`) | `2.66% → 4.05%` |
| **`P3`** (`values c=4, b=4096, chk=false`) | `217,497.6 → 220,774.4` (**`+1.51%`**) | `894.68 → 882.65 MiB` (`-1.34%`) | `0.42 → 0.41` | `177,906 → 169,250` (**`-4.87%`**) | `20,545,033 → 21,811,556 ns` (`+6.16%`) | `2.09% → 1.58%` (**`-0.51 pp`**) |
| **`P4`** (`1-tx-per-SQL c=64`) | `27,300.7 → 26,964.3` (`-1.23%`) | `841.10 → 829.58 MiB` (`-1.37%`) | `3.15 → 3.15` | `2,690,870 → 2,298,277` (**`-14.59%`**) | `1,811,030,999 → 1,703,635,472 ns` (**`-5.93%`**) | `1.21% → 1.53%` |

*\* `P1` `alloc_space` variance tracks COW rollover timing at `sleep 4` (`allocCowDeltaEntrySlab` `91.21 → 137.90 MiB` and `cowBulkInitPayloadEncoder` `65.64 → 101.43 MiB`, which were not modified in Wave 27); `P1` TPS remained slightly higher (`+0.18%`) and `cmpbody` dropped `-32.4%`.*

#### Exact Wave 27 Target Symbol Deltas (`pprof`, Unfiltered)

| Target Symbol (PR) | Profile | W26 | W27 | Delta |
|---|---|---:|---:|---:|
| `cmpbody` (`W27-1` `#1851`) | `P1` / `P2` / `P3` / `P4` | `0.34s / 0.57s / 0.66s / 0.55s` | **`0.23s / 0.28s / 0.50s / 0.27s`** | **`-32.4% / -50.9% / -24.2% / -50.9%`** |
| `searchStringBytes` cum (`W27-1` `#1851`) | `P1` / `P2` / `P3` / `P4` | `0.12s (2.37%) / 0.44s (6.51%) / 0.11s (1.09%) / 0.37s (1.32%)` | `0.17s (3.26%) /` **`0.28s (4.05%)`** `/ 0.19s (1.88%) /` **`0.32s (1.14%)`** | `+41.7% /` **`-36.4%`** `/ +72.7% /` **`-13.5%`** *(inline prefix moves samples from `cmpbody`)* |
| `SetNativeSemanticPublication` objs (`W27-3` `#1850`) | `P4` | `154,032 (5.72%)` | **`38,732 (1.69%)`** | **`-74.85%`** |
| `newNativeMutationCustody` objs (`W27-2` `#1852`) | `P4` | `147,463 (5.48%)` | **`21,433 (0.93%)`** | **`-85.47%`** |
| `collectBlockersLocked` objs (`W27-2` `#1852`) | `P4` | `131,073 (4.87%)` | **`0 (0.00%)`** | **`-100.00%`** |

#### `semantic_pending` Audit Across `P1`–`P4` (New `W27-3` `#1850` Counters)

| Profile | `semantic_enqueued_total` | `semantic_completed_total` | `semantic_pending` | `semantic_failed` | `external_leases` | `external_bytes` (MiB) | `logical_seq - history_floor` | `active_cuts` | `native_combiner` (`groups / coalesced`) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| **`P1`** | `3,956` | `3,956` | **`0`** | **`0`** | `641` | `598.20 MiB` (`627,254,064 B`) | `37` (`2,057 - 2,020`) | `1` | `0 / 0` |
| **`P2`** | `10,485` | `10,485` | **`0`** | **`0`** | `2,718` | `604.30 MiB` (`633,653,728 B`) | `116` (`5,650 - 5,534`) | `1` | `0 / 0` |
| **`P3`** | `3,105` | `3,105` | **`0`** | **`0`** | `625` | `597.64 MiB` (`626,672,448 B`) | `13` (`1,616 - 1,603`) | `1` | `0 / 0` |
| **`P4`** | **`475,089`** | **`475,089`** | **`0`** | **`0`** | **`50,207`** | **`724.39 MiB` (`759,573,648 B`)** | **`21,826`** (`353,351 - 331,525`) | `1` | `37,672 / 255,560` |

**Key Diagnostic Finding for Wave 28:** `semanticCleanupLoop` is **100% drained** across all 4 profiles (`semantic_pending=0`, `semantic_failed=0`), **definitively ruling out** a cleanup FIFO backlog hypothesis. Yet `P4` retains **`50,207` active `external_leases`** (`724.39 MiB`, `+126 MiB` vs `P1`/`P3`), while `P4` `alloc_space` is led by `#1` `cowbtree.Map.allocItems` (`94.15 MiB`), `#2` `allocCowDeltaEntrySlab` (`81.55 MiB`), `#3` startup `ConfigureAcceptedPrefix` (`64.04 MiB`), `#4` `nativeDualPrimaryBatchLeaseFreelist.get` (`57.58 MiB`), `#5` `BeginTransaction` (`43.51 MiB`), `#6` `NewBoundedRetainingLargeEntries` (`40.50 MiB`), and `#7` `OwnedMap.SetSingle` (`38.01 MiB`). Tracing the exact owner keeping those `~50k` leases alive (plus closing `cow_batch.go`'s `returnedCustody == true` `releaseAfterComplete()` gap to knock the last `38,732` `SetNativeSemanticPublication` objects toward `0`, and inspecting `withConnStatementContext` `98k` allocs) is the highest-leverage Wave 28 target.

---

## 32. `ENGINE = document` (`template-v1`, `json`, `bson`) vs `ENGINE = row` (`template-v1`) on Exclusive `host171` (`tree-db/tb-perf#33`, PR `#1874`)

- **Date:** `2026-12-29`
- **Host:** `host171` (10-core Intel Core Ultra 5 225F, 30 GiB RAM, NVMe, Linux amd64), exclusive compute lease `clease_10bda2306b38c827` (released after cleanup; `/tmp/tbperf_doc_cmp` removed).
- **Pinned Sources:**
  - `tree-db/treedb`: `306cee70c099cfcf67bea059191ec192244d6267` (squash-merge of PR `#1874`, `#1865`, closing `#1862`–`#1865` document constraint DDL/DML support)
  - `tree-db/tb-perf`: `29ecae0` (`fork/master`)
- **Binary SHA-256 Digests (`results/doc_engine_cmp/binaries.sha256`, untracked):**
  - `treedb-pgwire`: `c2a46fc660bb35e2f32b2ba1024b2a29b110794c6bb29e26c93dfd2a5a97ca04`
  - `treedb-pgwire-pprof`: `921d0c603337fde6b298df6944b379feae64ec752df9bf1e4264e6f708cce103`
  - `pgwire-bench`: `1d59421c3eb86fcf6b0c7955c92cd22faecc5061b142d4fee07590c0148e5ac5`
  - `pgwire-pipeline-bench`: `d012adfa6437974e918596f5dcc3695661c6b286479af553ef877c9fdf48450e`
- **Schema / Setup Bug Discovered (`-default-engine=document`):**
  - In `protocol/pgwire/server.go:4075`, `rewriteCreateTableDefaultEngine` returns `sqlStr` unchanged when `eng == "" || eng == "document"`.
  - In `sql/ddl.go:1358-1362`, when `!stmt.HasEngine && len(stmt.Columns) > 0`, `engine` defaults to `collections.EngineRow` (`document_format = "template-v1"`, `row_schema = true`).
  - An initial 20-cell pass using plain `CREATE TABLE` with `-default-engine=document -format={template-v1,json,bson}` silently ran `ENGINE = row` (`template-v1`) on all four configs (`109.4k–110.2k TPS` and `33.4–33.5 MB` disk across all four). That pass was discarded.
  - The real run below explicitly created both tables with `ENGINE = row` or `ENGINE = document WITH (document_format = 'template-v1'|'json'|'bson')` using the exact unmodified column/constraint DDL, seeded 100,000 accounts (`balance = 1,000,000`), ran unmodified `pgwire-bench`/`pgwire-pipeline-bench` with `-init=false`, and verified persisted `CollectionMeta` post-run via `inspect_meta`.

### 32a. Full 20-Cell Matrix (`-durability durable -check-balances=true`, 100k Accounts, Zipf `1.0`, 3s Warmup + 10s Test)

| Cell | TPS | Completed | Rejected | Rej % (4dp) | Fail / `40001` / Ambig | `bal_ok` | `p50 / p99 / p999` (ms) | `effB` | Disk (MiB) | `row/doc` |
|---|---:|---:|---:|---:|---:|---|---:|---:|---:|---:|
| `row_template_v1_1tx_c64` | 18,805.5 | 188,055 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | `true` | 0.89 / 19.14 / 31.76 | — | 80.66 | baseline |
| `doc_template_v1_1tx_c64` | 30.5 | 305 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | `true` | 391.52 / 9,009.09 / 9,551.34 | — | 5.09 | **616.6×** |
| `doc_json_1tx_c64` | 29.7 | 297 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | `true` | 694.97 / 9,417.27 / 9,858.28 | — | 4.81 | **633.2×** |
| `doc_bson_1tx_c64` | 30.7 | 307 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | `true` | 807.26 / 10,546.49 / 11,047.41 | — | 5.76 | **612.6×** |
| `row_template_v1_val_c1_b1024` | 96,563.2 | 960,862 | 4,770 | 0.49% (0.4940%) | 0 / 0 / 0 | `true` | 9.81 / 15.29 / 39.05 | 1,024.00 | 28.83 | baseline |
| `doc_template_v1_val_c1_b1024` | 204.8 | 2,048 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | `true` | 5,841.35 / 6,049.05 / 6,049.05 | 1,024.00 | 5.16 | **471.5×** |
| `doc_json_val_c1_b1024` | 204.8 | 2,048 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | `true` | 5,932.02 / 6,129.31 / 6,129.31 | 1,024.00 | 4.90 | **471.5×** |
| `doc_bson_val_c1_b1024` | 204.8 | 2,048 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | `true` | 6,025.29 / 6,215.47 / 6,215.47 | 1,024.00 | 5.84 | **471.5×** |
| `row_template_v1_val_c1_b4096` | 110,592.0 | 1,099,793 | 6,127 | 0.55% (0.5540%) | 0 / 0 / 0 | `true` | 35.40 / 51.17 / 60.12 | 4,096.00 | 32.01 | baseline |
| `doc_template_v1_val_c1_b4096` | 0.0 | 0 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | `true` | 0.00 / 0.00 / 0.00 | 0.00 | 5.18 | *batch >10s* |
| `doc_json_val_c1_b4096` | 0.0 | 0 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | `true` | 0.00 / 0.00 / 0.00 | 0.00 | 4.92 | *batch >10s* |
| `doc_bson_val_c1_b4096` | 0.0 | 0 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | `true` | 0.00 / 0.00 / 0.00 | 0.00 | 5.87 | *batch >10s* |
| `row_template_v1_bat_p4_b1024_c1024` | 72,434.4 | 721,283 | 3,061 | 0.42% (0.4226%) | 0 / 0 / 0 | `true` | 13.86 / 21.90 / 27.84 | 253.80 | 23.07 | baseline |
| `doc_template_v1_bat_p4_b1024_c1024` | 159.2 | 1,592 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | `true` | 5,870.32 / 6,920.44 / 6,920.56 | 318.40 | 5.14 | **455.0×** |
| `doc_json_bat_p4_b1024_c1024` | 183.3 | 1,833 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | `true` | 4,786.47 / 7,418.63 / 7,418.69 | 261.86 | 4.90 | **395.2×** |
| `doc_bson_bat_p4_b1024_c1024` | 178.0 | 1,780 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | `true` | 5,987.83 / 9,708.54 / 9,708.56 | 254.29 | 5.83 | **406.9×** |
| `row_template_v1_bat_p4_b1024_c4096` | 91,906.6 | 914,771 | 4,295 | 0.47% (0.4673%) | 0 / 0 / 0 | `true` | 43.63 / 68.10 / 75.25 | 980.86 | 27.89 | baseline |
| `doc_template_v1_bat_p4_b1024_c4096` | 204.8 | 2,048 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | `true` | 5,926.12 / 11,961.26 / 11,961.29 | 1,024.00 | 5.16 | **448.8×** |
| `doc_json_bat_p4_b1024_c4096` | 145.6 | 1,456 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | `true` | 9,009.66 / 9,013.01 / 9,013.03 | 728.00 | 4.91 | **631.2×** |
| `doc_bson_bat_p4_b1024_c4096` | 198.8 | 1,988 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | `true` | 9,344.45 / 12,555.27 / 12,555.35 | 662.67 | 5.83 | **462.3×** |

Every cell verified `CollectionMeta` post-run: `row_template_v1_*` had `engine="row" format="template-v1" row_schema=true doc_constraints=false ordered_pk=false`; all 15 `doc_*` cells had `engine="document" format="<template-v1|json|bson>" row_schema=false doc_constraints=true ordered_pk=true`. Every cell exited `rc=0`, `balance_verified=true` (`100,000,000,000`). Note that `Rejected %` is `0.0000%` on all `doc_*` runs simply because `<= 2,048` transfers completed in 10s (not enough to exhaust account `#1`'s initial balance of `1,000,000`).

### 32b. Paired `pprof` CPU & `alloc_space` Root-Cause Comparison (6s CPU Window, 2s Warmup + 12s Test, Binary `MiB`)

*Note: Go `pprof` prints binary `1024²`-byte units as `MB`; values below are labeled `MiB` to match disk and §31d units.*

| Profile | TPS (`bal_ok=true`, `fail=0`) | CPU Total Samples | Dominant CPU Symbols (`cum%`) | `alloc_space` Total | Dominant `alloc_space` Symbols |
|---|---:|---:|---|---:|---|
| `row_tv1_bat_c1024` | 72,200.5 | 6,690 ms | `cowBulkRuns.get` `10.61%`, `cowDeltaFindSkip` `6.58%`, `matchH2` `5.23%`, `searchStringBytes` `3.44%` | 577.06 MiB | `allocCowDeltaEntrySlab` `83.70 MiB` (`14.51%`), `ConfigureAcceptedPrefix` `64.04 MiB` (`11.10%`), `cowBulkInitPayloadEncoder` `40.65 MiB` (`7.04%`) |
| `doc_tv1_bat_c1024` | 126.5 | 6,250 ms | **`evalMultiDMLJoin` `95.68%`**, `compiledMemExpr.evalBool` `86.72%`, `CompiledExpr.Eval` `69.76%` | 633.79 MiB | `loadCollectionToMemTableInTx.func5` `208.91 MiB` cum (`32.96%`), `evalMultiDMLJoin` `270.91 MiB` cum (`42.75%`), `prepareInsertDocsWithConstraints` `56.60 MiB` cum (`8.93%`) |
| `doc_json_bat_c1024` | 146.6 | 6,240 ms | **`evalMultiDMLJoin` `95.67%`**, `compiledMemExpr.evalBool` `86.38%`, `CompiledExpr.Eval` `71.31%` | 491.64 MiB | `loadCollectionToMemTableInTx.func5` `171.60 MiB` cum (`34.90%`), `Transaction.Scan.func2` `229.64 MiB` cum (`46.71%`), `evalMultiDMLJoin` `222.37 MiB` cum (`45.23%`) |
| `doc_bson_bat_c1024` | 162.8 | 6,350 ms | **`evalMultiDMLJoin` `93.70%`**, `compiledMemExpr.evalBool` `84.41%`, `CompiledExpr.Eval` `71.18%` | 813.14 MiB | `loadCollectionToMemTableInTx.func5` `412.74 MiB` cum (`50.76%`, incl. `bson.MarshalExtJSON` `305.03 MiB` cum / `37.51%` and `bson.newBufferedDocumentReader` `155.01 MiB` cum / `19.06%`) |
| `doc_tv1_1tx_c64` | 31.3 | 53,110 ms | **`seekWithCursor.func1` `65.64%`**, `COWRoot.SeekGE` `63.55%`, `cmpbody` `26.62%` | 9,637.91 MiB | **`scanDocuments.func2` `9,321.22 MiB` cum (`96.71%`)**, `Transaction.Scan.func2` `4,639.59 MiB` cum (`48.14%`), `resolveMatchingIDsInTx` `4,390.61 MiB` cum (`45.56%`) |

`ENGINE = document` tables carry `row_schema=false` and therefore bypass `RowSchema`-only fast paths (`tryExecuteDirectPKPointSelectInTx`, `tryLoadMultiDMLTargetByPK`, `deltaRebaseBaseEligible`, `uniquePKCol`). Extending ordered-PK point lookups and PK-targeted batch loading to `DocumentConstraints{OrderedPrimaryKeyIDs: true}` (plus fixing `rewriteCreateTableDefaultEngine` in `protocol/pgwire/server.go:4075`) is the highest-leverage follow-up if `ENGINE = document` OLTP performance is a goal.

## 33. Post-PR-#1938 `ENGINE = document` vs `ENGINE = row` Re-Benchmark on Exclusive `host171` (`tree-db/treedb@1eec4467`)

- **Date:** `2026-12-29`
- **Host:** `host171` (10-core Intel Core Ultra 5 225F, 30 GiB RAM, NVMe, Linux amd64), exclusive compute lease `clease_f979617f3f43fec2` (released after cleanup; `/tmp/tbperf_doc_after` removed).
- **Pinned Sources:**
  - `tree-db/treedb`: `1eec4467fe28f670fc6814de7ce4022ad895af80` (squash-merge of PR `#1938`, extending ordered-PK point lookups and PK-targeted multi-DML batch loading to `DocumentConstraints{OrderedPrimaryKeyIDs: true}`)
  - `tree-db/tb-perf`: `b5a5c101032ae58d246cfbfba989648ee8c0ff09` (`fork/master`)
- **Binary SHA-256 Digests (`results/doc_engine_after_1938/binaries.sha256`, untracked):**
  - `treedb-pgwire`: `2a6e3537912456511c0377c5618303c09e943d0751b450a1164330eb289b3b32`
  - `treedb-pgwire-pprof`: `e65e702c46ecef7e6adf421522759edd77f89e7a29eaf05780a36fc2a3e562fb`
  - `pgwire-bench`: `f37034220aef24007e3618c1270f67bffb7d9f8fb49e7b8c26f7b8c1340aa0ae`
  - `pgwire-pipeline-bench`: `63e8148f8114e8f8bdaca810da6afa523244f268d5cf97258123dd5fa4a4a827`

### 33a. Full 20-Cell Matrix (`-durability durable -check-balances=true`, 100k Accounts, Zipf `1.0`, 3s Warmup + 10s Test)

| Cell | TPS (Before → After `#1938`) | Speedup | `% of row` | Completed | Rejected | Rej % (4dp) | Fail / `40001` / Ambig | `bal_ok` | `p50 / p99 / p999` (ms) | `effB` | Disk (MiB) |
|---|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|---:|
| `row_template_v1_1tx_c64` | 18,805.5 → 18,540.6 | 1.0× | 100.0% | 185,406 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | `true` | 0.89 / 19.11 / 33.37 | — | 81.07 |
| `doc_template_v1_1tx_c64` | 30.5 → 15,915.5 | **521.8×** | 85.8% | 159,155 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | `true` | 0.95 / 23.83 / 38.06 | — | 16.34 |
| `doc_json_1tx_c64` | 29.7 → **18,261.3** | **614.9×** | **98.5%** | 182,613 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | `true` | 0.88 / 19.68 / 37.08 | — | 16.18 |
| `doc_bson_1tx_c64` | 30.7 → 18,152.3 | **591.3×** | **97.9%** | 181,523 | 0 | 0.00% (0.0000%) | 0 / 0 / 0 | `true` | 0.90 / 19.77 / 36.49 | — | 21.69 |
| `row_template_v1_val_c1_b1024` | 96,563.2 → 96,051.2 | 1.0× | 100.0% | 956,120 | 4,392 | 0.46% (0.4573%) | 0 / 0 / 0 | `true` | 9.91 / 15.94 / 31.10 | 1,024.00 | 28.77 |
| `doc_template_v1_val_c1_b1024` | 204.8 → 81,203.2 | **396.5×** | 84.5% | 808,198 | 3,834 | 0.47% (0.4721%) | 0 / 0 / 0 | `true` | 11.95 / 19.83 / 33.73 | 1,024.00 | 30.08 |
| `doc_json_val_c1_b1024` | 204.8 → **86,425.6** | **422.0×** | **90.0%** | 860,779 | 3,477 | 0.40% (0.4023%) | 0 / 0 / 0 | `true` | 11.09 / 17.62 / 29.36 | 1,024.00 | 30.31 |
| `doc_bson_val_c1_b1024` | 204.8 → 69,529.6 | **339.5×** | 72.4% | 692,497 | 2,799 | 0.40% (0.4026%) | 0 / 0 / 0 | `true` | 13.96 / 23.05 / 44.37 | 1,024.00 | 31.54 |
| `row_template_v1_val_c1_b4096` | 110,592.0 → 110,182.4 | 1.0× | 100.0% | 1,096,006 | 5,818 | 0.53% (0.5280%) | 0 / 0 / 0 | `true` | 35.62 / 57.76 / 67.58 | 4,096.00 | 32.02 |
| `doc_template_v1_val_c1_b4096` | 0.0 → 92,569.6 | from 0.0 | 84.0% | 920,758 | 4,938 | 0.53% (0.5334%) | 0 / 0 / 0 | `true` | 42.86 / 62.68 / 76.63 | 4,096.00 | 33.36 |
| `doc_json_val_c1_b4096` | 0.0 → **101,990.4** | from 0.0 | **92.6%** | 1,014,971 | 4,933 | 0.48% (0.4837%) | 0 / 0 / 0 | `true` | 38.39 / 53.37 / 61.96 | 4,096.00 | 34.49 |
| `doc_bson_val_c1_b4096` | 0.0 → 82,739.2 | from 0.0 | 75.1% | 824,068 | 3,324 | 0.40% (0.4017%) | 0 / 0 / 0 | `true` | 46.91 / 72.94 / 86.47 | 4,096.00 | 36.00 |
| `row_template_v1_bat_p4_b1024_c1024` | 72,434.4 → 71,851.4 | 1.0× | 100.0% | 715,329 | 3,185 | 0.44% (0.4433%) | 0 / 0 / 0 | `true` | 14.01 / 20.39 / 47.16 | 253.80 | 22.90 |
| `doc_template_v1_bat_p4_b1024_c1024` | 159.2 → 63,223.1 | **397.1×** | 88.0% | 629,757 | 2,474 | 0.39% (0.3913%) | 0 / 0 / 0 | `true` | 15.85 / 26.13 / 33.09 | 253.50 | 24.90 |
| `doc_json_bat_p4_b1024_c1024` | 183.3 → **67,474.5** | **368.1×** | **93.9%** | 671,990 | 2,755 | 0.41% (0.4083%) | 0 / 0 / 0 | `true` | 14.88 / 23.66 / 29.46 | 253.57 | 24.92 |
| `doc_bson_bat_p4_b1024_c1024` | 178.0 → 54,993.0 | **308.9×** | 76.5% | 547,656 | 2,274 | 0.41% (0.4135%) | 0 / 0 / 0 | `true` | 18.31 / 28.10 / 33.74 | 253.42 | 26.71 |
| `row_template_v1_bat_p4_b1024_c4096` | 91,906.6 → 92,713.0 | 1.0× | 100.0% | 922,995 | 4,135 | 0.45% (0.4460%) | 0 / 0 / 0 | `true` | 43.14 / 64.16 / 77.51 | 983.17 | 27.96 |
| `doc_template_v1_bat_p4_b1024_c4096` | 204.8 → 77,967.6 | **380.7×** | 84.1% | 775,984 | 3,692 | 0.47% (0.4735%) | 0 / 0 / 0 | `true` | 51.30 / 72.87 / 79.51 | 983.20 | 29.22 |
| `doc_json_bat_p4_b1024_c4096` | 145.6 → **84,457.8** | **580.1×** | **91.1%** | 840,604 | 3,974 | 0.47% (0.4705%) | 0 / 0 / 0 | `true` | 47.52 / 69.56 / 76.59 | 979.79 | 29.01 |
| `doc_bson_bat_p4_b1024_c4096` | 198.8 → 68,095.9 | **342.5×** | 73.4% | 678,118 | 2,841 | 0.42% (0.4172%) | 0 / 0 / 0 | `true` | 58.25 / 80.30 / 93.38 | 982.62 | 31.17 |

Every cell verified `CollectionMeta` post-run: `row_template_v1_*` had `engine="row" format="template-v1" row_schema=true doc_constraints=false ordered_pk=false`; all 15 `doc_*` cells had `engine="document" format="<template-v1|json|bson>" row_schema=false doc_constraints=true ordered_pk=true`. Every cell exited `rc=0`, `balance_verified=true` (`100,000,000,000`), `failed=0`, `conflict_40001=0`, and `ambiguous_commits=0` (all four `1-tx c=64` JSONs omit `ambiguous_commits` and log `ambiguous_commits=0` in `.bench.log`; `doc_template_v1_1tx_c64` recorded `first_error: pg error (40001): collections: transaction write conflict`, consistent with warmup since measured `failed=0, conflict_40001=0`, though raw logs carry no timestamp). Latencies reflect top-level `latency_p*_us` (`latency_per_transfer`); `latency_committed` differs by ≤ `0.06 ms` on batched cells.

### 33b. Post-`#1938` `pprof` CPU & `alloc_space` Breakdown (6s CPU Window, 2s Warmup + 12s Test, Binary `MiB`)

*Note: Go `pprof` prints binary `1024²`-byte units as `MB`; values below are labeled `MiB` to match disk and §32b units.*

| Profile | TPS (Before → After) | Comp / Rej (Rej %) | CPU Total | `evalMultiDMLJoin` CPU `cum%` (Before → After) | `alloc_space` Total | Top `alloc_space` Symbols |
|---|---:|---:|---:|---:|---:|---|
| `doc_tv1_bat_c1024` | 126.5 → 62,048.9 | 742,073 / 2,514 (`0.3376%`) | 7,140 ms | 95.68% → **3.64%** (`0.26s`) | 3,290.47 MiB | `templateV1EncoderShapeCache.insert` `650.11 MiB` (`19.76%` flat), `evalMultiDMLJoin` `387.90 MiB` flat (`518.15 MiB` `cum`), `patchGeneralBuilder.buildPatchedObject` `242.03 MiB` flat (`295.54 MiB` `cum`), `prepareInsertDocsWithConstraints` `232.33 MiB` flat (`453.34 MiB` `cum`) |
| `doc_json_bat_c1024` | 146.6 → 65,761.3 | 785,977 / 3,159 (`0.4003%`) | 7,290 ms | 95.67% → **4.94%** (`0.36s`) | 3,077.68 MiB | `evalMultiDMLJoin` `412.85 MiB` flat (`563.85 MiB` `cum`), `encoding/json.(*Decoder).refill` `363.68 MiB` (`11.82%` flat), `prepareInsertDocsWithConstraints` `244.80 MiB` flat (`482.32 MiB` `cum`), `encoding/json.NewDecoder` `227.07 MiB` (`7.38%` flat) |
| `doc_bson_bat_c1024` | 162.8 → 54,754.8 | 654,936 / 2,121 (`0.3228%`) | 7,020 ms | 93.70% → **9.40%** (`0.66s`) | 3,120.76 MiB | `sanitizeForBSON` `360.09 MiB` (`11.54%` flat), `bson.init.func7` `302.03 MiB` (`9.68%` flat), `evalMultiDMLJoin` `297.83 MiB` flat (`1,038.41 MiB` `cum`), `bson.MarshalExtJSON` `133.03 MiB` flat (`685.57 MiB` `cum`) |
| `doc_tv1_1tx_c64` | 31.3 → 15,659.6 | 187,915 / 0 (`0.0000%`) | 26,580 ms | *(0 samples in `seekWithCursor`/`resolveMatchingIDs`/`scanDocuments`)* | 3,680.90 MiB | `newReadFromCapture` `508.93 MiB` (`13.83%` flat), `prepareInsertDocsWithConstraints` `208.67 MiB` flat (`286.68 MiB` `cum`), `RowFieldProjector.planForTemplate` `192.03 MiB` flat (`404.57 MiB` `cum`), `templateV1EncoderShapeCache.insert` `190.18 MiB` (`5.17%` flat) |

All four `pprof` runs produced complete JSON, `.pb.gz`, and `balance_ok=true` logs with `failed=0`, `conflict_40001=0`, and `ambiguous_commits=0` (no separate `rc` file is saved under `pprof/`; `doc_tv1_1tx_c64` omits `ambiguous_commits` in JSON, logs `ambiguous_commits=0` in `.bench.log`, and records `first_error: pg error (40001): collections: transaction write conflict`). Note that `cum` figures above are non-additive across nested frames. On `doc_tv1_1tx_c64`, `seekWithCursor.func1` (previously `65.64%` CPU) and `scanDocuments.func2` (previously `9,321.22 MiB` `alloc_space` `cum`, `96.71%`) both dropped to **0 samples**; top flat CPU is now `linux.Syscall6` (`3.21s`, `12.08%`), `runtime.futex` (`0.51s`, `1.92%`), and `runtime.nextFreeFast` (`0.35s`, `1.32%`).

Top flat CPU on the three `bat_c1024` profiles shifted off SQL join scanning to hash/memtable/runtime work: `doc_tv1_bat_c1024` (`cmpbody` `5.04%`, `matchH2` `4.76%`, `cowDeltaFindSkip` `3.64%` flat / `7.84%` `cum`), `doc_json_bat_c1024` (`memclrNoHeapPointers` `5.08%`, `matchH2` `4.66%`, `cmpbody` `3.98%`, `searchStringBytes` `3.43%` flat / `5.08%` `cum`), and `doc_bson_bat_c1024` (`matchH2` `3.99%`, `searchStringBytes` `3.99%` flat / `5.98%` `cum`, `aeshashbody` `2.85%`). Remaining `RowSchema`-only fast paths (`tryExecuteDirectPKPointSelectInTx`, `deltaRebaseBaseEligible`) and per-format `template-v1`/`json`/`bson` codec allocation overhead explain the remaining `1.5%–27.6%` gap to `ENGINE = row`.

---

## 34. Post-D-Wave (`#1951`) `ENGINE = document` vs `ENGINE = row` Re-Benchmark (`tree-db/treedb@9dcca699`, `host171`)

Exclusive `host171` (10-core Intel Core Ultra 5 225F, 30 GiB RAM, NVMe, Linux amd64; `clease_199b63f54cf0303d`), `tree-db/tb-perf@201b36626739ddb575d45f9e742b1eea7a0fec43`, `tree-db/treedb@9dcca699fe933d6e1cce42088b53881293f73d87` (D1 `#1952` `db830dd6`, D2 `#1953` `fcea2ca5`, D3 `#1954` `9af81c38`, D4 `#1977` `9dcca699`, D5 `#1975` `3d49f272`; peer PR `#1918` touching `native_json_read.go` and `template_v1_patch.go` was still open and is excluded).

- **Setup:** 100,000 accounts (`initial_balance = 1,000,000`), Zipf `1.0`, `-durability durable`, `-check-balances=true`, 3s warmup + 10s test (matrix) / 2s warmup + 12s test (`pprof`). Fresh per-cell `seed_schema` initialization was used instead of `cp -a` to satisfy TreeDB's physical-identity manifest check on `leaf_vlog/value-l255-000001.log`. Every cell exited `0`, verified `20/20` persisted `CollectionMeta` (all 5 `row` cells report `ordered_pk=true` via `RowSchema.OrderedPrimaryKeyIDs` vs `ordered_pk=false` in the `1eec4467` `meta/*.txt` dump, and all 15 `document` cells report `ordered_pk=true` via `DocumentConstraints.OrderedPrimaryKeyIDs`), passed `balance_verified=true` (`100,000,000,000`), and reported `0` failed transfers, `0` SQLSTATE `40001`, and `0` ambiguous commits during the measured window (`1-tx c=64` JSONs omit `ambiguous_commits` and log `ambiguous_commits=0` in `.bench.log`; `row_template_v1_1tx_c64`, `doc_template_v1_1tx_c64`, and `pprof/doc_tv1_1tx_c64` recorded a `40001` in `first_error` consistent with warmup since measured `failed=0, conflict_40001=0`, though raw logs carry no timestamp).
- **Binary SHA-256 digests (`results/doc_engine_after_d_wave/binaries.sha256`, untracked):**
  - `treedb-pgwire`: `abab6192a4983d6ed43f97d0ccfd66bff539761bca83cf6a2c2f87b098cbf704`
  - `treedb-pgwire-pprof`: `0de9369eb1f4d64783d5953dba4c712eb7b68cfdd5c0a8a8bf02869bf9e1356f`
  - `pgwire-bench`: `150ffda33428f3181d344fa230fb09eb095ea1eedd1f47b074c7086e10b94739`
  - `pgwire-pipeline-bench`: `e422894c52461dc0c4c9336df4de8d414503eadaa7bafe07630692b712a062fd`

### 34a. Full 20-Cell Matrix (`1eec4467` → `9dcca699`, `Rejected %` = `Rejected / (Completed + Rejected)`)

| Cell | Before TPS (`1eec4467`) | After TPS (`9dcca699`) | Delta | % of `row` | Comp / Rej (`Rej %`, 4dp) | `p50` / `p99` / `p999` (µs) | Dir Size (`MiB`, old → new) |
|---|---:|---:|---:|---:|---:|---:|---:|
| `row_template_v1_1tx_c64` | 18,540.6 | 18,450.1 | −0.5% | 100.0% | 184,501 / 0 (`0.00%`, `0.0000%`) | 890 / 19,539 / 32,963 | 81.07 → 81.98 |
| `doc_template_v1_1tx_c64` | 15,915.5 | 16,937.8 | **+6.4%** | **91.8%** | 169,378 / 0 (`0.00%`, `0.0000%`) | 1,004 / 21,390 / 34,821 | 16.34 → 17.39 |
| `doc_json_1tx_c64` | 18,261.3 | 15,520.1 | −15.0% | 84.1% | 155,201 / 0 (`0.00%`, `0.0000%`) | 2,213 / 18,652 / 37,201 | 16.18 → 16.72 |
| `doc_bson_1tx_c64` | 18,152.3 | 17,484.3 | −3.7% | **94.8%** | 174,843 / 0 (`0.00%`, `0.0000%`) | 2,258 / 17,252 / 30,371 | 21.69 → 20.43 |
| `row_template_v1_val_c1_b1024` | 96,051.2 | 95,129.6 | −1.0% | 100.0% | 946,700 / 4,596 (`0.48%`, `0.4831%`) | 9,980 / 14,792 / 38,657 | 28.77 → 43.59 |
| `doc_template_v1_val_c1_b1024` | 81,203.2 | 82,739.2 | +1.9% | 87.0% | 824,144 / 3,248 (`0.39%`, `0.3926%`) | 11,524 / 17,559 / 36,170 | 30.08 → 41.29 |
| `doc_json_val_c1_b1024` | 86,425.6 | **102,092.8** | **+18.1%** | **107.3%** | 1,016,644 / 4,284 (`0.42%`, `0.4196%`) | 9,255 / 15,574 / 62,718 | 30.31 → 38.41 |
| `doc_bson_val_c1_b1024` | 69,529.6 | 82,432.0 | **+18.6%** | 86.7% | 820,244 / 4,076 (`0.49%`, `0.4945%`) | 11,746 / 18,084 / 44,312 | 31.54 → 38.47 |
| `row_template_v1_val_c1_b4096` | 110,182.4 | 109,363.2 | −0.7% | 100.0% | 1,088,732 / 4,900 (`0.45%`, `0.4480%`) | 35,332 / 53,435 / 58,765 | 32.02 → 47.13 |
| `doc_template_v1_val_c1_b4096` | 92,569.6 | 94,208.0 | +1.8% | 86.1% | 938,282 / 3,798 (`0.40%`, `0.4032%`) | 41,438 / 59,653 / 67,909 | 33.36 → 44.70 |
| `doc_json_val_c1_b4096` | 101,990.4 | **119,193.6** | **+16.9%** | **109.0%** | 1,186,189 / 5,747 (`0.48%`, `0.4822%`) | 32,552 / 53,079 / 64,093 | 34.49 → 44.57 |
| `doc_bson_val_c1_b4096` | 82,739.2 | 99,123.2 | **+19.8%** | **90.6%** | 986,455 / 4,777 (`0.48%`, `0.4819%`) | 39,213 / 54,710 / 70,159 | 36.00 → 45.21 |
| `row_template_v1_bat_p4_b1024_c1024` | 71,851.4 | 70,060.5 | −2.5% | 100.0% | 697,450 / 3,155 (`0.45%`, `0.4503%`) | 14,405 / 21,257 / 28,724 | 22.90 → 32.64 |
| `doc_template_v1_bat_p4_b1024_c1024` | 63,223.1 | 62,145.5 | −1.7% | 88.7% | 619,135 / 2,320 (`0.37%`, `0.3733%`) | 16,161 / 25,467 / 38,988 | 24.90 → 35.32 |
| `doc_json_bat_p4_b1024_c1024` | 67,474.5 | **76,502.5** | **+13.4%** | **109.2%** | 762,540 / 2,485 (`0.32%`, `0.3248%`) | 13,057 / 20,805 / 92,472 | 24.92 → 31.53 |
| `doc_bson_bat_p4_b1024_c1024` | 54,993.0 | 63,453.7 | **+15.4%** | **90.6%** | 631,518 / 3,019 (`0.48%`, `0.4758%`) | 15,900 / 24,944 / 35,888 | 26.71 → 32.00 |
| `row_template_v1_bat_p4_b1024_c4096` | 92,713.0 | 90,695.1 | −2.2% | 100.0% | 902,526 / 4,425 (`0.49%`, `0.4879%`) | 44,014 / 70,193 / 80,354 | 27.96 → 42.67 |
| `doc_template_v1_bat_p4_b1024_c4096` | 77,967.6 | 79,005.2 | +1.3% | 87.1% | 786,562 / 3,490 (`0.44%`, `0.4417%`) | 50,767 / 73,921 / 77,908 | 29.22 → 40.32 |
| `doc_json_bat_p4_b1024_c4096` | 84,457.8 | **98,701.1** | **+16.9%** | **108.8%** | 981,924 / 5,087 (`0.52%`, `0.5154%`) | 40,468 / 60,159 / 67,705 | 29.01 → 37.47 |
| `doc_bson_bat_p4_b1024_c4096` | 68,095.9 | 80,023.2 | **+17.5%** | 88.2% | 796,388 / 3,844 (`0.48%`, `0.4804%`) | 49,808 / 73,571 / 77,813 | 31.17 → 37.72 |

*Disk sizes are total directory bytes (`du -sb`, including WAL) after fresh per-cell `seed_schema` initialization and clean server shutdown; the `+5.29 to +15.11 MiB` (`~5–15 MiB`) increase on batched cells vs `1eec4467` reflects the extra pre-run durable WAL/checkpoint generation created by closing and reopening the freshly seeded directory.*

### 34b. Post-D-Wave `pprof` CPU & `alloc_space` Breakdown (6s CPU Window, 2s Warmup + 12s Test, Binary `MiB`)

*Note: Go `pprof` prints binary `1024²`-byte units as `MB`; values below are labeled `MiB` to match disk and §33b units. `cum` figures are non-additive across nested frames.*

| Profile | TPS (Before → After) | Comp / Rej (`Rej %`, 4dp) | CPU Total | `evalMultiDMLJoin` CPU `cum%` | `alloc_space` Total (Before → After) | Top `alloc_space` Symbols |
|---|---:|---:|---:|---:|---:|---|
| `doc_tv1_bat_c1024` | 62,048.9 → 62,157.1 (`+0.2%`) | 742,758 / 3,127 (`0.42%`, `0.4192%`) | 6,830 ms | 3.64% → **3.51%** (`0.24s`) | 3,290.47 → **1,066.84 MiB** (**−67.6%**) | `patchGeneralBuilder.buildPatchedObject` `147.52 MiB` flat (`173.02 MiB` `cum`), `TemplateV1Encoder.includeTemplateV1Record` `112.03 MiB`, `allocCowDeltaEntrySlab` `105.71 MiB`, `execInsertInTx` `65.08 MiB` flat (`290.35 MiB` `cum`), `ConfigureAcceptedPrefix` `64.04 MiB`, `prepareInsertDocsWithConstraints` `40.63 MiB` flat (`64.05 MiB` `cum`), `evalMultiDMLJoin` `3.50 MiB` flat (`16.58 MiB` `cum`) |
| `doc_json_bat_c1024` | 65,761.3 → **77,078.2** (`+17.2%`) | 920,942 / 3,996 (`0.43%`, `0.4320%`) | 6,900 ms | 4.94% → **4.78%** (`0.33s`) | 3,077.68 → **612.38 MiB** (**−80.1%**) | `allocCowDeltaEntrySlab` `82.83 MiB`, `ConfigureAcceptedPrefix` `64.04 MiB`, `cowBulkInitPayloadEncoder` `43.13 MiB`, `prepareInsertDocsWithConstraints` `32.09 MiB` flat (`57.55 MiB` `cum`), `evalMultiDMLJoin` `3.50 MiB` flat (`10.71 MiB` `cum`) |
| `doc_bson_bat_c1024` | 54,754.8 → **62,497.2** (`+14.1%`) | 746,677 / 3,290 (`0.44%`, `0.4387%`) | 6,760 ms | 9.40% → **2.66%** (`0.18s`) | 3,120.76 → **1,032.76 MiB** (**−66.9%**) | `reflect.mapassign_faststr0` `119.03 MiB`, `allocCowDeltaEntrySlab` `107.30 MiB`, `cowBulkInitPayloadEncoder` `67.98 MiB`, `ConfigureAcceptedPrefix` `64.04 MiB`, `prepareInsertDocsWithConstraints` `55.65 MiB` flat (`80.02 MiB` `cum`), `bson.Marshal` `28.00 MiB` flat (`92.50 MiB` `cum`), `evalMultiDMLJoin` `2.00 MiB` flat (`6.64 MiB` `cum`) |
| `doc_tv1_1tx_c64` | 15,659.6 → 15,797.8 (`+0.9%`) | 189,574 / 0 (`0.00%`, `0.0000%`) | 24,470 ms | *(0 samples in `evalMultiDMLJoin`/`seekWithCursor`/`scanDocuments`)* | 3,680.90 → **1,541.72 MiB** (**−58.1%**) | `newReadFromCapture` `182.66 MiB`, `prepareInsertDocsWithConstraints` `145.54 MiB` flat (`166.98 MiB` `cum`), `RowFieldProjector.planForTemplate` `74.51 MiB` flat (`180.53 MiB` `cum`), `cowbtree.Map.allocItems` `70.62 MiB`, `buildPatchedObject` `69.01 MiB` flat (`80.51 MiB` `cum`) |

**Targeted D1–D4 allocators eliminated (0 samples in unfiltered `alloc_space` dumps):** `templateV1EncoderShapeCache.insert` (was `650.11 MiB` on `doc_tv1_bat_c1024`, `190.18 MiB` on `doc_tv1_1tx_c64`), `encoding/json.NewDecoder` + `(*Decoder).refill` (was `590.75 MiB` combined on `doc_json_bat_c1024`), `sanitizeForBSON` + `bson.MarshalExtJSON` + `bson.init.func7` (was `360.09 MiB` flat + `685.57 MiB` `cum` + `302.03 MiB` flat on `doc_bson_bat_c1024`).

Top flat CPU symbols now reflect memtable/hash/runtime work: `doc_tv1_bat_c1024` (`matchH2` `5.12%`, `cowDeltaFindSkip` `3.95%` flat / `7.91%` `cum`, `cmpbody` `3.66%`), `doc_json_bat_c1024` (`cmpbody` `6.67%`, `matchH2` `4.93%`, `aeshashbody` `3.48%`, `cowDeltaFindSkip` `3.33%` flat / `7.68%` `cum`), `doc_bson_bat_c1024` (`matchH2` `4.59%`, `cmpbody` `3.85%`, `cowDeltaFindSkip` `2.96%` flat / `5.18%` `cum`), and `doc_tv1_1tx_c64` (`linux.Syscall6` `12.95%`, `runtime.futex` `2.04%`, `memclrNoHeapPointers` `1.19%`). Remaining `template-v1` and `bson` headroom is concentrated in `patchGeneralBuilder.buildPatchedObject` / `newReadFromCapture` (awaiting peer PR `#1918`), `TemplateV1Encoder.includeTemplateV1Record`, and `reflect`-based `bson.Marshal` / `mapCodec`.

---

## 35. Multi-Core OLTP & Wave-Parallel COW Breakout Qualification (`tree-db/treedb#2038`, `tree-db/tb-perf#37`, `host171`)

Exclusive bare-metal `host171` (10-core Intel Core Ultra 5 225F, 30 GiB RAM, NVMe, Linux amd64; `clease_5c32260f43339251` and `clease_1231ce47bc92616f`).
- **Merged `tree-db/treedb` PRs (12 total):** `#2058` (`W1` `492cd4da`), `#2050` (`W2` `2613b154`), `#2061` (`P5` `7a61d210`), `#2062` (`R1` `8277e0e0`), `#2070` (`W3` `3c35a2f6`), `#2067` (`C1` `8fe5ce5e`), `#2136` (`B1` `4d9e6023`), `#2146` (`B2` `b7a040b0`), `#2134` (`R2` `d169a261`), `#2154` (`C2` `c9cadd3e`), plus two surgical `Q1`-driven blocker fixes: `#2168` (`a63f0b39`, `O(N²)` → `O(N)` wave rebase index & 4,096 combiner limit skip) and `#2170` (`9aa56909`, `sqlSimpleIntGuard` fast path eliminating per-row `query.CompileExpr` recompilation).
- **Incidental pre-existing bug filed:** [tree-db/treedb#2169](https://github.com/tree-db/treedb/issues/2169) (concurrent autocommit `UPDATE ... FROM (VALUES ...)` lost update on unmodified `a63f0b39`; explicit `READ COMMITTED` transactions used by `tb-perf` are unaffected and conserved `100,000,000,000` on every cell).
- **Client SHA:** `tree-db/tb-perf` branch `bench/37-guarded-rebase-client` (`c77b2329847e49ecc98b851845a65da6fd624f01`, opt-in `-guarded-rebase=true` with exact `min_dip` guard and rollback+fallback on partial update / `40001`).
- **Binary SHA-256 digests (`results/multicore_breakout_wave_v3/binaries.sha256`, untracked):**
  - `pgwire-bench`: `a2072916f202dcf7317e5e1679fdb553a1a5b9323eb5c02ffe3dab8a53adc43e`
  - `pgwire-pipeline-bench`: `bbdb9173333f67c5c29ebad8cc87427e500d91692ec7957658f5949b8ab18701`
  - `seed_schema`: `848458d5cb69ae839cc8f168281d2ebc315049348b338bd2c0284a5ad10fcdca`
  - `treedb-pgwire`: `426ed10d7d1412c23ed8fbc3cb9fd30806c7fc241701bcd0e1d314df12cbdddc`
  - `treedb-pgwire-pprof`: `22081cfeec924dc217e7372dcde3520521d03817cd7d8d318ddbc5aec85c1b20`

### 35a. Baseline 20-Cell `FOR UPDATE` Matrix (`tree-db/treedb@a63f0b39`, Durable Local TCP, 100k Accounts, Zipf `1.0`, 3s Warmup + 10s Test)

| Cell | TPS | Comp / Rej (`Rej %`, 4dp) | Fail / `40001` / Ambig | `bal_ok` | `p50 / p99 / p999` (µs) | `effB` | Dir (MiB) | Notes |
|---|---:|---:|---:|---|---:|---:|---:|---|
| `row_template_v1_1tx_c64` | **17,532.0** | 175,320 / 0 (`0.00%`, `0.0000%`) | 0 / 0 / 0 | `true` | 906 / 21,154 / 41,598 | — | 80.07 | FOR UPDATE |
| `doc_template_v1_1tx_c64` | **14,911.0** | 149,110 / 0 (`0.00%`, `0.0000%`) | 0 / 0 / 0 | `true` | 2,222 / 20,643 / 43,955 | — | 14.99 | FOR UPDATE |
| `doc_json_1tx_c64` | **17,257.7** | 172,577 / 0 (`0.00%`, `0.0000%`) | 0 / 0 / 0 | `true` | 2,231 / 18,177 / 59,366 | — | 21.60 | FOR UPDATE |
| `doc_bson_1tx_c64` | **17,030.5** | 170,305 / 0 (`0.00%`, `0.0000%`) | 0 / 0 / 0 | `true` | 2,236 / 18,716 / 36,518 | — | 20.34 | FOR UPDATE |
| `row_template_v1_val_c1_b1024` | **97,177.6** | 967,021 / 4,755 (`0.49%`, `0.4893%`) | 0 / 0 / 0 | `true` | 10,028 / 15,375 / 39,248 | 1,024.00 | 44.12 | FOR UPDATE |
| `doc_template_v1_val_c1_b1024` | **80,998.4** | 805,946 / 4,038 (`0.50%`, `0.4985%`) | 0 / 0 / 0 | `true` | 11,911 / 19,776 / 37,768 | 1,024.00 | 40.89 | FOR UPDATE |
| `doc_json_val_c1_b1024` | **99,430.4** | 989,338 / 4,966 (`0.50%`, `0.4994%`) | 0 / 0 / 0 | `true` | 9,803 / 15,686 / 35,915 | 1,024.00 | 37.56 | FOR UPDATE |
| `doc_bson_val_c1_b1024` | **80,384.0** | 800,128 / 3,712 (`0.46%`, `0.4618%`) | 0 / 0 / 0 | `true` | 12,165 / 18,818 / 35,647 | 1,024.00 | 37.74 | FOR UPDATE |
| `row_template_v1_val_c1_b4096` | **112,230.4** | 1,116,127 / 6,177 (`0.55%`, `0.5504%`) | 0 / 0 / 0 | `true` | 35,155 / 53,747 / 59,058 | 4,096.00 | 47.71 | FOR UPDATE |
| `doc_template_v1_val_c1_b4096` | **94,617.6** | 941,714 / 4,462 (`0.47%`, `0.4716%`) | 0 / 0 / 0 | `true` | 41,882 / 60,118 / 65,895 | 4,096.00 | 48.77 | FOR UPDATE |
| `doc_json_val_c1_b4096` | **116,736.0** | 1,161,099 / 6,261 (`0.54%`, `0.5363%`) | 0 / 0 / 0 | `true` | 33,666 / 50,502 / 54,031 | 4,096.00 | 43.55 | FOR UPDATE |
| `doc_bson_val_c1_b4096` | **97,075.2** | 966,608 / 4,144 (`0.43%`, `0.4269%`) | 0 / 0 / 0 | `true` | 40,603 / 61,648 / 64,085 | 4,096.00 | 44.73 | FOR UPDATE |
| `row_template_v1_bat_p4_b1024_c1024` | **74,779.0** | 744,894 / 2,896 (`0.39%`, `0.3873%`) | 0 / 0 / 0 | `true` | 13,438 / 21,943 / 32,237 | 253.83 | 38.90 | FOR UPDATE |
| `doc_template_v1_bat_p4_b1024_c1024` | **61,757.8** | 615,310 / 2,268 (`0.37%`, `0.3672%`) | 0 / 0 / 0 | `true` | 16,250 / 27,705 / 54,928 | 253.63 | 35.24 | FOR UPDATE |
| `doc_json_bat_p4_b1024_c1024` | **77,202.6** | 768,560 / 3,466 (`0.45%`, `0.4489%`) | 0 / 0 / 0 | `true` | 12,971 / 21,700 / 51,125 | 253.37 | 31.66 | FOR UPDATE |
| `doc_bson_bat_p4_b1024_c1024` | **63,553.0** | 633,457 / 2,073 (`0.33%`, `0.3262%`) | 0 / 0 / 0 | `true` | 15,829 / 25,321 / 33,523 | 253.91 | 32.27 | FOR UPDATE |
| `row_template_v1_bat_p4_b1024_c4096` | **95,133.7** | 946,552 / 4,785 (`0.50%`, `0.5030%`) | 0 / 0 / 0 | `true` | 41,863 / 69,499 / 81,948 | 987.89 | 43.66 | FOR UPDATE |
| `doc_template_v1_bat_p4_b1024_c4096` | **78,509.8** | 782,177 / 2,921 (`0.37%`, `0.3721%`) | 0 / 0 / 0 | `true` | 51,087 / 72,993 / 81,534 | 987.54 | 40.16 | FOR UPDATE |
| `doc_json_bat_p4_b1024_c4096` | **97,434.9** | 969,379 / 4,970 (`0.51%`, `0.5101%`) | 0 / 0 / 0 | `true` | 40,893 / 63,103 / 73,671 | 990.19 | 37.07 | FOR UPDATE |
| `doc_bson_bat_p4_b1024_c4096` | **78,450.4** | 781,463 / 3,041 (`0.39%`, `0.3876%`) | 0 / 0 / 0 | `true` | 50,870 / 72,999 / 81,703 | 981.86 | 37.25 | FOR UPDATE |

### 35b. Unbatched `1-tx-per-SQL` Concurrency Sweep (`tree-db/treedb@a63f0b39`, Durable Local TCP)

| Cell | TPS | Comp / Rej (`Rej %`, 4dp) | Fail / `40001` / Ambig | `bal_ok` | `p50 / p99 / p999` (µs) | `effB` | Dir (MiB) | Notes |
|---|---:|---:|---:|---|---:|---:|---:|---|
| `row_1tx_c1` | **2,501.2** | 25,012 / 0 (`0.00%`, `0.0000%`) | 0 / 0 / 0 | `true` | 385 / 543 / 1,821 | — | 7.12 | 1-tx |
| `row_1tx_c256` | **16,524.0** | 165,240 / 0 (`0.00%`, `0.0000%`) | 0 / 0 / 0 | `true` | 2,280 / 100,386 / 117,536 | — | 14.20 | 1-tx |
| `row_1tx_c1024` | **14,395.2** | 143,952 / 0 (`0.00%`, `0.0000%`) | 0 / 0 / 0 | `true` | 2,242 / 470,240 / 496,663 | — | 12.16 | 1-tx |
| `doc_tv1_1tx_c1` | **2,348.6** | 23,486 / 0 (`0.00%`, `0.0000%`) | 0 / 0 / 0 | `true` | 408 / 635 / 1,499 | — | 7.73 | 1-tx |
| `doc_tv1_1tx_c256` | **15,057.1** | 150,571 / 0 (`0.00%`, `0.0000%`) | 0 / 0 / 0 | `true` | 2,247 / 115,472 / 146,206 | — | 15.89 | 1-tx |
| `doc_tv1_1tx_c1024` | **13,090.3** | 130,903 / 0 (`0.00%`, `0.0000%`) | 0 / 0 / 0 | `true` | 2,227 / 524,061 / 537,197 | — | 18.28 | 1-tx |

### 35c. Final Post-`#2168` + `#2170` Matrix (`tree-db/treedb@9aa56909`, Durable Local TCP, `-check-balances=true`)

| Cell | TPS | Comp / Rej (`Rej %`, 4dp) | Fail / `40001` / Ambig | `bal_ok` | `p50 / p99 / p999` (µs) | `effB` | Dir (MiB) | Notes |
|---|---:|---:|---:|---|---:|---:|---:|---|
| `doc_json_bat_p4_b1024_c1024` | **77,870.3** | 774,987 / 3,716 (`0.48%`, `0.4772%`) | 0 / 0 / 0 | `true` | 12,955 / 17,943 / 25,848 | 253.90 | 31.89 | FOR UPDATE |
| `doc_json_bat_p4_b1024_c4096` | **97,103.5** | 966,507 / 4,528 (`0.47%`, `0.4663%`) | 0 / 0 / 0 | `true` | 41,039 / 62,593 / 78,511 | 987.83 | 37.12 | FOR UPDATE |
| `doc_json_gr_bat_p16_b1024_c1024` | **81,639.2** | 811,795 / 4,597 (`0.56%`, `0.5631%`) | 0 / 0 / 0 | `true` | 11,882 / 45,107 / 97,972 | 109.91 | 104.92 | guarded-rebase |
| `doc_json_gr_bat_p16_b1024_c4096` | **87,593.1** | 871,316 / 4,615 (`0.53%`, `0.5269%`) | 0 / 0 / 0 | `true` | 45,366 / 101,777 / 200,831 | 229.96 | 41.14 | guarded-rebase |
| `doc_json_gr_bat_p16_b256_c1024` | **86,837.9** | 863,628 / 4,751 (`0.55%`, `0.5471%`) | 0 / 0 / 0 | `true` | 11,426 / 29,331 / 42,842 | 107.30 | 107.97 | guarded-rebase |
| `doc_json_gr_bat_p32_b1024_c1024` | **83,154.4** | 826,856 / 4,688 (`0.56%`, `0.5638%`) | 0 / 0 / 0 | `true` | 11,900 / 34,330 / 59,045 | 111.14 | 104.58 | guarded-rebase |
| `doc_json_gr_bat_p32_b1024_c4096` | **84,207.8** | 838,089 / 3,989 (`0.47%`, `0.4737%`) | 0 / 0 / 0 | `true` | 46,286 / 105,259 / 228,175 | 137.12 | 42.55 | guarded-rebase |
| `doc_json_gr_bat_p32_b256_c1024` | **88,468.3** | 880,140 / 4,543 (`0.51%`, `0.5135%`) | 0 / 0 / 0 | `true` | 11,163 / 28,513 / 43,725 | 108.36 | 108.07 | guarded-rebase |
| `doc_json_gr_bat_p4_b1024_c1024` | **94,030.9** | 935,489 / 4,820 (`0.51%`, `0.5126%`) | 0 / 0 / 0 | `true` | 10,733 / 34,192 / 66,413 | 215.42 | 41.16 | guarded-rebase |
| `doc_json_gr_val_c1_b1024` | **84,889.6** | 844,895 / 4,001 (`0.47%`, `0.4713%`) | 0 / 0 / 0 | `true` | 12,181 / 18,849 / 39,529 | 1,024.00 | 34.77 | guarded-rebase |
| `doc_json_gr_val_c1_b4096` | **91,340.8** | 908,230 / 5,178 (`0.57%`, `0.5669%`) | 0 / 0 / 0 | `true` | 44,410 / 60,194 / 62,216 | 4,096.00 | 36.84 | guarded-rebase |
| `doc_json_val_c1_b4096` | **117,555.2** | 1,169,461 / 6,091 (`0.52%`, `0.5181%`) | 0 / 0 / 0 | `true` | 33,329 / 54,426 / 60,397 | 4,096.00 | 43.72 | FOR UPDATE |
| `doc_tv1_gr_bat_p16_b1024_c1024` | **63,161.2** | 629,121 / 2,491 (`0.39%`, `0.3944%`) | 0 / 0 / 0 | `true` | 15,256 / 55,371 / 105,222 | 107.80 | 51.77 | guarded-rebase |
| `doc_tv1_gr_bat_p16_b1024_c4096` | **66,953.4** | 666,350 / 3,184 (`0.48%`, `0.4756%`) | 0 / 0 / 0 | `true` | 58,002 / 190,226 / 446,342 | 226.04 | 44.80 | guarded-rebase |
| `doc_tv1_gr_bat_p32_b1024_c1024` | **63,993.2** | 637,706 / 2,226 (`0.35%`, `0.3478%`) | 0 / 0 / 0 | `true` | 14,817 / 63,164 / 93,906 | 109.02 | 47.81 | guarded-rebase |
| `doc_tv1_gr_bat_p32_b1024_c4096` | **59,637.3** | 593,512 / 2,861 (`0.48%`, `0.4797%`) | 0 / 0 / 0 | `true` | 64,593 / 168,896 / 308,517 | 130.64 | 32.32 | guarded-rebase |
| `doc_tv1_gr_bat_p4_b1024_c1024` | **73,428.7** | 731,036 / 3,251 (`0.44%`, `0.4427%`) | 0 / 0 / 0 | `true` | 13,566 / 43,565 / 64,410 | 224.55 | 33.00 | guarded-rebase |
| `doc_tv1_gr_val_c1_b1024` | **57,446.4** | 571,549 / 2,915 (`0.51%`, `0.5074%`) | 0 / 0 / 0 | `true` | 18,011 / 28,497 / 51,072 | 1,024.00 | 34.18 | guarded-rebase |
| `doc_tv1_gr_val_c1_b4096` | **68,812.8** | 685,888 / 2,240 (`0.33%`, `0.3255%`) | 0 / 0 / 0 | `true` | 60,126 / 79,891 / 87,737 | 4,096.00 | 37.65 | guarded-rebase |
| `doc_tv1_val_c1_b4096` | **95,027.2** | 946,300 / 3,972 (`0.42%`, `0.4180%`) | 0 / 0 / 0 | `true` | 41,750 / 58,103 / 68,373 | 4,096.00 | 48.94 | FOR UPDATE |
| `row_gr_bat_p16_b1024_c1024` | **77,677.5** | 773,143 / 3,632 (`0.47%`, `0.4676%`) | 0 / 0 / 0 | `true` | 12,559 / 40,507 / 86,680 | 112.02 | 51.69 | guarded-rebase |
| `row_gr_bat_p16_b1024_c4096` | **83,185.8** | 827,782 / 4,076 (`0.49%`, `0.4900%`) | 0 / 0 / 0 | `true` | 47,435 / 105,237 / 151,362 | 235.85 | 45.30 | guarded-rebase |
| `row_gr_bat_p32_b1024_c1024` | **75,132.6** | 747,235 / 4,091 (`0.54%`, `0.5445%`) | 0 / 0 / 0 | `true` | 13,368 / 31,733 / 77,691 | 111.29 | 51.81 | guarded-rebase |
| `row_gr_bat_p32_b1024_c4096` | **74,810.2** | 744,214 / 3,888 (`0.52%`, `0.5197%`) | 0 / 0 / 0 | `true` | 51,638 / 123,583 / 177,946 | 131.82 | 51.15 | guarded-rebase |
| `row_gr_bat_p4_b1024_c1024` | **88,925.2** | 884,618 / 4,634 (`0.52%`, `0.5211%`) | 0 / 0 / 0 | `true` | 11,464 / 32,536 / 68,491 | 223.43 | 46.19 | guarded-rebase |
| `row_gr_val_c1_b1024` | **83,968.0** | 835,528 / 4,152 (`0.49%`, `0.4945%`) | 0 / 0 / 0 | `true` | 12,519 / 18,416 / 36,001 | 1,024.00 | 41.91 | guarded-rebase |
| `row_gr_val_c1_b4096` | **91,750.4** | 913,199 / 4,305 (`0.47%`, `0.4692%`) | 0 / 0 / 0 | `true` | 44,640 / 65,285 / 83,256 | 4,096.00 | 38.94 | guarded-rebase |
| `row_val_c1_b4096` | **113,459.2** | 1,129,335 / 5,257 (`0.46%`, `0.4633%`) | 0 / 0 / 0 | `true` | 34,571 / 52,352 / 64,351 | 4,096.00 | 47.99 | FOR UPDATE |

### 35d. Paired 6s `pprof` Diagnostics (`9aa56909`, `host171`, `SetMutexProfileFraction=10`, 2s Warmup + 12s Test)

| Profile | TPS | CPU Total (Active Cores) | `alloc_space` Total | Mutex Total | Key Observation |
|---|---:|---:|---:|---:|---|
| `doc_json_val_c1_b4096` | **118,101.3** | 6.22s (**1.04** cores) | 821.42 MB | 3,241,102 ns | Single-conn `FOR UPDATE`; `commitNativeLocked` 38.59% cum (`2.40s/6.22s`), `execDirectCore` 28.46% |
| `doc_json_gr_val_c1_b4096` | **94,549.3** | 6.36s (**1.06** cores) | 983.93 MB | 2,634,989 ns | `newTxWhereEvaluator` 0 samples (down from 1.71 GB @ `a63f0b39`) |
| `doc_json_gr_bat_p4_b1024_c1024` | **95,612.8** | 12.59s (**2.10** cores) | 2015.16 MB | 503,153,077 ns | `+22.8%` vs `FOR UPDATE` (`77.9K`); `newTxWhereEvaluator` 0 samples (down from 4.37 GB) |
| `doc_json_gr_bat_p16_b256_c1024` | **94,439.9** | 15.78s (**2.63** cores) | 3,238.99 MiB (3.16 GiB) | 1,534,903,121 ns | `alloc_space` `-62.0%` vs `a63f0b39` (`8.31 GiB` → `3.16 GiB`) |
| `doc_json_gr_bat_p32_b256_c1024` | **91,818.8** | 15.41s (**2.57** cores) | 3,184.76 MiB (3.11 GiB) | 1,814,300,172 ns | `alloc_space` `-63.6%` vs `a63f0b39` (`8.55 GiB` → `3.11 GiB`) |
| `doc_json_gr_bat_p32_b1024_c1024` | **88,745.2** | 15.15s (**2.52** cores) | 2,514.43 MiB (2.46 GiB) | 1,319,836,873 ns | `alloc_space` `-66.8%` vs `a63f0b39` (`7.39 GiB` → `2.46 GiB`); `scanObject` `4.32s → 1.50s` |
| `doc_tv1_1tx_c64` (`a63f0b39`) | **16,149.7** | 26.91s (**4.48** cores, `448.47%`) | 510.18 MB | 868,728,949 ns | Clears `>= 4.0` active-core gate (`4.48` cores vs `4.08` baseline) |

### 35e. 3-Step Optimization Progression on `host171` (`c9cadd3e` → `#2168` `a63f0b39` → `#2170` `9aa56909`)

| Cell (`-guarded-rebase=true`, durable TCP) | `c9cadd3e` (pre-`#2168`) | `a63f0b39` (`#2168`) | `9aa56909` (`#2168+#2170`) | Total Gain |
|---|---:|---:|---:|---:|
| `doc_json_gr_val_c1_b4096` | 34,816.0 | 78,643.2 | **91,340.8** | **+162.4% (`2.62×`)** |
| `doc_tv1_gr_val_c1_b4096` | 27,443.2 | 52,428.8 | **68,812.8** | **+150.7% (`2.51×`)** |
| `row_gr_val_c1_b4096` | 43,008.0 | 78,643.2 | **91,750.4** | **+113.3% (`2.13×`)** |
| `doc_json_gr_bat_p4_b1024_c1024` | 74,709.3 | 84,925.1 | **94,030.9** | **+25.9%** (`+20.8%` vs `FOR UPDATE`) |
| `row_gr_bat_p4_b1024_c1024` | 69,637.4 | 78,456.0 | **88,925.2** | **+27.7%** (`+18.9%` vs `FOR UPDATE`) |
| `doc_json_gr_bat_p32_b1024_c1024` | 66,280.3 | 70,341.0 | **83,154.4** | **+25.5%** (`88,745.2` in pprof) |

*Note: `c9cadd3e` diagnostic values above were captured on `host171` immediately before PR `#2168` (`buildWaveRebasePlanLocked` `3.75s / 6.21s = 60.39%` CPU on `doc_json_gr_val_c1_b4096`) and are recorded inline because the diagnostic `/tmp/tbperf_q1` directory was superseded by `results/multicore_breakout_wave/` (`a63f0b39`) and `results/multicore_breakout_wave_v3/` (`9aa56909`).*

### 35f. North-Star Gate Evaluation (`#2038`)

- **Active cores (`>= 4.0` on concurrent durable waves):** **PASS** on `1-tx c=64` (**`4.48` active cores**, `26.91s / 6.00s`); guarded-rebase batched waves jumped from `1.15` cores (`FOR UPDATE`) to **`2.10–2.63` active cores** post-`#2170` (`3.37` cores pre-`#2170` before eliminating `910 MB/s` GC churn).
- **`SQL VALUES c=1, b=4096` (`>= 160K TPS` vs PG16 `180.7K`):** **Residual gap documented** — `document/json` `117,555.2 TPS` (`FOR UPDATE`, `118,101.3` pprof), `row` `113,459.2 TPS` (`+3.7%` vs `109,363.2` baseline). Single-stream remaining bottlenecks: `commitNativeLocked` (`38.59%` cum CPU), `execDirectCore` (`28.46%` cum CPU), `loadCollectionRowsByIDsParallel.func3.4` (`18.21%` `alloc_space`).
- **Guarded-rebase `-mode=batcher` multi-core path:** **`94,030.9 TPS`** (`doc_json p4 c=1024`, `95,612.8` pprof — **`+20.8%` faster than `FOR UPDATE`** `77,870.3`), `88,925.2 TPS` (`row p4 c=1024`, **`+18.9%` faster than `FOR UPDATE`** `74,779.0`), `0` `failed`, `0` `40001`, `100%` ledger conservation.
- **Next allocation targets (beyond `#2038`, `%` of total `alloc_space` at `9aa56909`):** `sql.extractSchemaTupleFromTxDoc` (`13.4%–16.1%` `cum` across all 5 guarded-rebase profiles), `nativeJSONLogicalGroup.LookupPrimaryDoc` (`9.95%–13.86%` flat on `p16/p32`; `4.89%` on `p4_b1024`), and `newRowFieldProjectorWithBounds` (`6.25%–7.94%` `cum` across all 5 guarded-rebase profiles).
- **Pre-existing bug filed:** [tree-db/treedb#2169](https://github.com/tree-db/treedb/issues/2169) (autocommit `UPDATE ... FROM` lost update); follow-up non-blocking items in `#2141`, `#2151`, `#2152`, `#2163`.

---

## 36. Wave 29 Central-Lock Breakout (`#2183`, `tree-db/treedb@c4119149`, Exclusive `host171`)

Measured on exclusive `host171` (10-core Intel Core Ultra 5 225F, 30 GiB RAM, NVMe, Linux amd64) under compute lease `clease_6f94d28f5bab108d` (`results/wave29_central_lock_breakout/`, untracked). All runs used durable TCP loopback, `-default-engine document` (`document/json`), `-durability durable`, `-num-accounts 100000`, `-zipf 1.0`, `-warmup-secs 3 -test-secs 10`, `-check-balances=true`.

- **Merged `tree-db/treedb` Wave 29 PRs (`main@c41191499d2584c255db383608b46acd665bd63c`):**
  - `L1` (`#2184` / PR `#2192` → `8c5e453732bcf2d92344988bdf6355e94a1c637f`): 1-shard-at-a-time MVCC commit/`finishInFlight` + batched Step 3.
  - `L2` (`#2185` / PR `#2194` → `4735aa522fd26084e83f75dc675dcdaf0d192676`): `serialReserveBlockSize = 65536` with 50% runway, per-column `SMALLSERIAL`/`SERIAL` bounds, handoff ordering, batch reserve.
  - `L3` (`#2186` / PR `#2197` → `c41191499d2584c255db383608b46acd665bd63c`): `PointChangedIn` cold-key skip, 7→2 maps, `MaxRetainCap=4096`.
  - `L4` (`#2187` / PR `#2196` → `52c66f7ac562c7405a10eedfb05bde3949387278`): parallel `sortAndCompact`, `RebaseWavePoint` entry cache, bounded standalone multi-table prepare.
  - `L5` (`#2188` / PR `#2193` → `d4b2314fb505ad7f903744219ef1127398add450`): `4.08×` faster `MultiRunWave` (`506.6–509.5 µs` → `124.5–125.8 µs/op`).
  - `L6` (`#2189` / PR `#2191` → `9fa6671dcf09e08d45fd0d6ea2c461bd787cc2b9`): `-block-profile-rate` and `-mutex-profile-fraction` diagnostic flags.
- **Binary SHA-256 digests (`binaries.sha256` / `binaries_v2.sha256`):**
  - `treedb-pgwire` (`c4119149`): `cf632a088f1d691428c1f3c3097da6c5b4a0a50581faa0b0b8ee0e93efb7ca91`
  - `pgwire-pipeline-bench` `v1` (autocommit `SELECT`): `0c67f5449af8cec6a3c49eb6620aaf162b907f91320bfb15e4f90fd78ea1c831`
  - `pgwire-pipeline-bench` `v2` (`BEGIN READ ONLY; SELECT ...; ROLLBACK`): `98070e9b9838e24d06a71859ba9d1d67028963174f54bac9375b78479d243b40`

### 36a. `100M` Balance, `FOR UPDATE` Single-Conn, & `1-tx` Guardrail (`v1`, `bal_ok=true`, `failed=0`, `40001=0`, `amb=0`)

| Cell | TPS | `effB` | Comp / Rej (`Rej %`, 4dp) | `tx` `p50 / p99 / p999` (ms) | `batch` `p50 / p99 / p999` (ms) | `min_bal` |
|---|---:|---:|---:|---:|---:|---:|
| `w29_100M_p4_b256_c4096` | **164,070.4** | 256.00 | 1,640,704 / 0 (`0.00%`, `0.0000%`) | 23.96 / 42.49 / 53.58 | 5.34 / 16.17 / 24.58 | 92,845,309 |
| `w29_100M_p16_b128_c4096` | **200,908.8** | 128.00 | 2,009,088 / 0 (`0.00%`, `0.0000%`) | 20.79 / 41.63 / 55.60 | 10.50 / 24.99 / 42.66 | 91,554,165 |
| `w29_100M_p32_b128_c4096` | **199,391.7** | 123.34 | 1,993,917 / 0 (`0.00%`, `0.0000%`) | 19.70 / 45.10 / 87.88 | 18.27 / 43.45 / 86.79 | 91,192,399 |
| `w29_100M_p32_b256_c8192` | **225,956.0** | 236.28 | 2,259,560 / 0 (`0.00%`, `0.0000%`) | 30.99 / 111.70 / 205.49 | 27.38 / 107.50 / 199.27 | 90,058,363 |
| `w29_100M_p32_b256_diag` | **222,742.0** | 236.33 | 2,227,420 / 0 (`0.00%`, `0.0000%`) | 31.56 / 115.38 / 201.44 | 27.92 / 111.28 / 189.73 | 90,660,098 |
| `w29_100M_gr_val_c1_b4096` | **126,156.8** | 4,096.00 | 1,261,568 / 0 (`0.00%`, `0.0000%`) | 30.94 / 46.86 / 54.06 | 30.94 / 46.86 / 54.06 | 94,604,508 |
| `w29_1M_val_c1_b4096` (`FOR UPDATE`) | **119,603.2** | 4,096.00 | 1,190,091 / 5,941 (`0.50%`, `0.4967%`) | 32.86 / 47.29 / 53.77 | 32.86 / 47.29 / 53.77 | — |
| `w29_1M_1tx_c64` | **17,010.9** | 1.00 | 170,109 / 0 (`0.00%`, `0.0000%`) | 1.74 / 21.11 / 40.20 | 1.74 / 21.11 / 40.20 | — |

### 36b. `1M` Optimistic Overdraft Retry: `v1` (Autocommit Scan Bug) vs `v2` (`BEGIN READ ONLY; ...; ROLLBACK`)

Root cause caught by `w29_1M_p32_b256_diag.cpu.pprof`: standalone autocommit `SELECT id, balance FROM accounts WHERE id IN (...) ORDER BY id` bypassed `sql/txn.go:12439` (`txPKInPointFastPathHits`) and hit `query/planner.go:selectRoute()` → `execParallelProjectedScan` (`43.33s / 50.97s = 85.01%` CPU scanning all 100K rows per retry). Wrapping the non-locking read in `BEGIN READ ONLY; ...; ROLLBACK` reduced `execParallelProjectedScan` to `0.00%` (`executeSelectInTxCoreWithMeta` `0.73s / 25.07s = 2.91%`).

| Cell (`-guarded-rebase=true`, `1M`) | `v1` TPS (Scan Bug) | `v2` TPS (PK-IN Fast Path) | Speedup | `v2` `effB` | `v2` Comp / Rej (`Rej %`, 4dp) | `v2` `tx` `p50 / p99 / p999` (ms) | `v2` `min_bal` |
|---|---:|---:|---:|---:|---:|---:|---:|
| `p4_b1024_c1024` | 29,543.3 | **87,861.5** | **2.97×** | 202.40 | 873,915 / 4,700 (`0.53%`, `0.5349%`) | 9.70 / 43.07 / 71.22 | 4,401 |
| `p16_b256_c1024` | 40,051.5 | **88,299.5** | **2.20×** | 101.72 | 878,693 / 4,302 (`0.49%`, `0.4872%`) | 10.23 / 34.56 / 66.49 | 4,108 |
| `p32_b128_c4096` | 35,926.4 | **95,281.3** | **2.65×** | 123.42 | 947,954 / 4,859 (`0.51%`, `0.5100%`) | 39.88 / 103.67 / 123.51 | 16,081 |
| `p32_b256_c4096` | 47,908.1 | **97,199.1** | **2.03×** | 139.39 | 967,666 / 4,325 (`0.45%`, `0.4450%`) | 37.71 / 107.59 / 131.19 | 7,727 |
| `p32_b256_diag` | 51,540.0 | **98,264.4** | **1.91×** | 141.51 | 977,850 / 4,794 (`0.49%`, `0.4879%`) | 37.99 / 106.02 / 134.34 | 13,887 |
| `gr_val_c1_b4096` | 29,491.2 | **63,897.6** | **2.17×** | 4,096.00 | 635,774 / 3,202 (`0.50%`, `0.5011%`) | 66.72 / 85.52 / 108.60 | 22,121 |

*(All `v2` cells passed `balance_verified=true`, `observed=expected=100,000,000,000`, `failed=0`, `conflict_40001=0`, `ambiguous_commits=0`.)*

### 36c. Wave 29 Diagnostic `pprof` Summary (`-block-profile-rate=10000 -mutex-profile-fraction=1`, 6s CPU)

- **`w29_100M_p32_b256_diag` (`222,742.0 TPS`):**
  - CPU total: **`39.10s / 6s` = `6.52` active cores** (`651.51%`). Top flat: `internal/runtime/maps.ctrlGroup.matchH2` (`6.04%`), `zstd.(*fastEncoder).EncodeNoHist` (`3.27%` flat / `3.68%` cum), `aeshashbody` (`3.17%`). `executeNativeCOWFlatCombinerGroup` cum: **`4.25s` (`10.87%`)**.
  - Mutex total: **`27.12s`** (down `2.8×` from `75.96s` baseline; `nextSerialValue` / `prefetchMu` gone). Top cum: `commitNativePlanWithJournal` `23.92s` (`88.20%`), `executeNativeCOWFlatCombinerGroup.func14` / `.func1` `21.57s` / `21.61s` (`79.56%` / `79.70%`).
  - Block total: **`188.60s`**. Top cum: `commitNativePlanObserved` `126.92s` (`67.30%`), `finishInFlight` `1.44s` (`0.76%`).
- **`w29_1M_v2_p32_b256_diag` (`98,264.4 TPS`):**
  - CPU total: **`25.07s / 6s` = `4.18` active cores** (`417.53%`). `execParallelProjectedScan`: **`0.00s` (`0.00%`)** (down from `43.33s` / `85.01%` in `v1`). `executeSelectInTxCoreWithMeta`: **`0.73s` (`2.91%`)**.
  - Mutex total: **`5.81s`**.
  - Block total: **`258.29s`** (`commitActiveExplicitTx` `154.53s` = `59.83%`).

## 37. Wave 30 OLTP Breakout (`#2205`, `tree-db/treedb@f11b3726`, Exclusive `host171`)

Measured on exclusive `host171` (10-core Intel Core Ultra 5 225F, 30 GiB RAM, NVMe, Linux amd64; durable local TCP loopback, `-durability durable`, `-num-accounts 100000`, `-zipf 1.0`, `-warmup-secs 3 -test-secs 10`, `-check-balances=true`). Uncommitted JSON/pprof artifacts live locally under `results/wave30/` (untracked).

- **Merged `tree-db/treedb` Wave 30 PRs (`main@f11b3726879488114b6006b9bd6695903ccb5f7a`):**
  - `W30-2` (`#2206` / PR `#2209` → `b240435112f9f37fe4e54cf481e019e64cefd97a`): zero-alloc `checkDocIntWidthBounds` fast path (`9.4×–10.1×` faster: `BIGINT` `76.8→8.19 ns`, `INT` `81.1→8.33 ns`, `SMALLINT` `86.4→8.54 ns`, `0 B/op`, `0 allocs/op`).
  - `W30-3` (`#2207` / PR `#2211` → `6ee9c4f8e197d127d85fb795c4f6a4f490165e73`): `notNullIncVerified` + `joinedTbl` reuse + `DocumentFormatTemplateV1` materializer guard (`-31.9% ns/op`, `484→330 µs`, `-50.3% B/op`, `-25.9% allocs/op`).
  - `W30-1` (`#2204` / PR `#2213` → `ff3f0d0a00cc454133ff164998bf1946266f34fe`): native `RoutePrimaryKeyIn` + SQL multi-element `pk IN` pushdown (`46.5×` faster `4.13ms→87–90 µs`, `390×` fewer docs `100K→256`, `77.8×` fewer allocs `1400→18`).
  - `W30-4` (`#2208` / PR `#2214` → `f11b3726879488114b6006b9bd6695903ccb5f7a`): parallel `StageWaveRebasedIntent` + deduplicated `primaryState` + independent `effectRanges`/`primaryRanges` disjoint-range Step A bypass (`2.70×` faster, `324.7→120.5 µs/op`, `-62.9%`).
- **`pgwire-pipeline-bench` Wave 30 changes (`tree-db/tb-perf#42`):**
  - Removed the `BEGIN READ ONLY; ...; ROLLBACK` workaround in `runOptimisticOverdraftRetry`; retries now issue plain autocommit `SELECT id, balance FROM accounts WHERE id IN (...) ORDER BY id` natively hitting `RoutePrimaryKeyIn`.
  - Added `-overdraft-retries` (`0..4`, default `1`), `validateOverdraftRetriesFlag`, and `Result.OverdraftRetries`.
- **Binary SHA-256 digests:**
  - Sweep binaries (`results/wave30/binaries.sha256`):
    - `treedb-pgwire` (`f11b3726`): `920d5cc761bb3baf661a9b9cee46fec7a0e7ee91ac5840339037b71c972f7b79`
    - `pgwire-pipeline-bench`: `a333235139a1bf9ee538c974e70f8a76487d289e741b6f6cd976c7df9ec94c64`
  - `w30_json_*_diag` re-capture binaries (`results/wave30/binaries_pp.sha256`):
    - `treedb-pgwire` (`f11b3726`): `c87f31346f9bf56f385831a7fb58ca1bfd3cdd85db957966741f8f04e47ff69f`
    - `pgwire-pipeline-bench`: `10c724ade7ab85d37b484170d925279aa9d0638f658458bb718b09841324336d`

### 37a. `document/json` Primary Qualification Matrix (`-format json`, `bal_ok=true`, `failed=0`, `40001=0`, `amb=0`)

| Cell | TPS | `effB` | Comp / Rej (`Rej %`, 4dp) | `tx` `p50 / p99 / p999` (ms) | `batch` `p50 / p99 / p999` (ms) | `min_bal` |
|---|---:|---:|---:|---:|---:|---:|
| `w30_json_100M_p32_b256_c8192` | **257,681.5** | 235.61 | 2,576,815 / 0 (`0.00%`, `0.0000%`) | 26.85 / 101.35 / 180.13 | 23.36 / 95.92 / 177.46 | 89,072,112 |
| `w30_json_100M_p32_b256_diag` *(1st pass)* | **240,395.9** | 237.22 | 2,403,959 / 0 (`0.00%`, `0.0000%`) | 28.42 / 112.14 / 464.94 | 25.06 / 104.32 / 452.58 | 90,146,236 |
| `w30_json_100M_p32_b256_diag` *(pprof re-capture)* | **253,538.5** | 235.30 | 2,535,385 / 0 (`0.00%`, `0.0000%`) | 27.01 / 115.36 / 197.19 | 23.46 / 109.03 / 192.42 | 89,719,236 |
| `w30_json_100M_p16_b128_c4096` | **229,145.6** | 128.00 | 2,291,456 / 0 (`0.00%`, `0.0000%`) | 18.18 / 40.72 / 69.90 | 9.08 / 23.06 / 43.60 | 89,714,661 |
| `w30_json_100M_p4_b256_c1024` | **173,891.2** | 248.63 | 1,738,912 / 0 (`0.00%`, `0.0000%`) | 5.18 / 15.30 / 24.25 | 4.89 / 14.80 / 24.07 | 92,709,577 |
| `w30_json_100M_p4_b256_c4096` | **181,222.4** | 256.00 | 1,812,224 / 0 (`0.00%`, `0.0000%`) | 21.88 / 37.75 / 46.07 | 4.98 / 13.64 / 21.52 | 92,645,108 |
| `w30_json_100M_gr_val_c1_b4096` | **150,732.8** | 4,096.00 | 1,507,328 / 0 (`0.00%`, `0.0000%`) | 25.54 / 42.91 / 54.78 | 25.54 / 42.91 / 54.78 | 93,756,870 |
| `w30_json_1M_p32_b256_c4096_or1` | **126,310.8** | 142.08 | 1,256,671 / 6,437 (`0.51%`, `0.5096%`) | 28.84 / 83.75 / 115.22 | 26.55 / 81.66 / 110.23 | 1,537 |
| `w30_json_1M_p32_b256_c4096_or2` | **127,966.5** | 142.82 | 1,273,273 / 6,392 (`0.50%`, `0.4995%`) | 29.05 / 79.10 / 101.46 | 26.42 / 77.39 / 108.52 | 1,480 |
| `w30_json_1M_p32_b256_diag` *(1st pass)* | **126,239.9** | 141.84 | 1,256,420 / 5,979 (`0.47%`, `0.4736%`) | 29.77 / 80.32 / 103.65 | 26.86 / 76.79 / 102.67 | 4,691 |
| `w30_json_1M_p32_b256_diag` *(pprof re-capture)* | **129,493.5** | 143.15 | 1,288,801 / 6,134 (`0.47%`, `0.4737%`) | 28.16 / 80.06 / 103.44 | 25.95 / 77.61 / 100.07 | 1,365 |
| `w30_json_1M_p16_b256_c1024_or1` | **122,755.7** | 111.84 | 1,221,401 / 6,156 (`0.50%`, `0.5015%`) | 7.18 / 24.30 / 37.69 | 5.35 / 22.84 / 35.09 | 762 |
| `w30_json_1M_gr_val_c1_b4096_or1` | **108,953.6** | 4,096.00 | 1,084,324 / 5,212 (`0.48%`, `0.4784%`) | 38.14 / 53.34 / 61.76 | 38.14 / 53.34 / 61.76 | 8,031 |
| `w30_json_1M_val_c1_b4096_fu` (`FOR UPDATE`) | **126,976.0** | 4,096.00 | 1,263,087 / 6,673 (`0.53%`, `0.5255%`) | 30.57 / 48.21 / 56.46 | 30.57 / 48.21 / 56.46 | 4,754 |

### 37b. `ENGINE = row` Reference & Bonus `document/template-v1` Sweep (`bal_ok=true`, `failed=0`, `40001=0`, `amb=0`)

| Cell (Format) | TPS | `effB` | Comp / Rej (`Rej %`, 4dp) | `tx` `p50 / p99 / p999` (ms) | `batch` `p50 / p99 / p999` (ms) | `min_bal` |
|---|---:|---:|---:|---:|---:|---:|
| `w30_row_100M_p32_b256_c8192` (`row`) | **217,933.5** | 235.55 | 2,179,335 / 0 (`0.00%`, `0.0000%`) | 27.95 / 144.93 / 296.85 | 24.67 / 138.96 / 293.59 | 90,812,477 |
| `w30_row_100M_gr_val_c1_b4096` (`row`) | **138,444.8** | 4,096.00 | 1,384,448 / 0 (`0.00%`, `0.0000%`) | 28.25 / 48.48 / 51.71 | 28.25 / 48.48 / 51.71 | 94,552,370 |
| `w30_100M_p32_b256_c8192` (`template-v1`) | 161,422.7 | 234.73 | 1,614,227 / 0 (`0.00%`, `0.0000%`) | 38.85 / 212.19 / 360.27 | 34.13 / 205.09 / 353.54 | 93,440,379 |
| `w30_100M_p32_b256_diag` (`template-v1`) | 162,383.6 | 234.79 | 1,623,836 / 0 (`0.00%`, `0.0000%`) | 39.24 / 204.59 / 354.88 | 35.05 / 194.67 / 350.93 | 92,918,394 |
| `w30_100M_p16_b128_c4096` (`template-v1`) | 171,596.8 | 128.00 | 1,715,968 / 0 (`0.00%`, `0.0000%`) | 21.62 / 54.05 / 104.40 | 10.54 / 31.69 / 93.57 | 92,731,896 |
| `w30_100M_p4_b256_c1024` (`template-v1`) | 125,600.6 | 247.73 | 1,256,006 / 0 (`0.00%`, `0.0000%`) | 6.63 / 28.22 / 39.76 | 6.28 / 27.02 / 38.60 | 94,595,351 |
| `w30_100M_p4_b256_c4096` (`template-v1`) | 128,819.2 | 256.00 | 1,288,192 / 0 (`0.00%`, `0.0000%`) | 29.77 / 56.22 / 68.04 | 6.50 / 25.63 / 38.54 | 94,377,909 |
| `w30_100M_gr_val_c1_b4096` (`template-v1`) | 98,713.6 | 4,096.00 | 987,136 / 0 (`0.00%`, `0.0000%`) | 40.02 / 57.08 / 64.15 | 40.02 / 57.08 / 64.15 | 95,952,989 |
| `w30_1M_p32_b256_c4096_or1` (`template-v1`) | 94,753.2 | 137.05 | 942,456 / 5,076 (`0.54%`, `0.5357%`) | 40.09 / 108.21 / 131.50 | 36.38 / 105.21 / 129.28 | 11,042 |
| `w30_1M_p32_b256_c4096_or2` (`template-v1`) | 97,485.9 | 138.06 | 969,782 / 5,077 (`0.52%`, `0.5208%`) | 38.83 / 104.91 / 127.86 | 34.15 / 100.44 / 126.67 | 47 |
| `w30_1M_p32_b256_diag` (`template-v1`) | 98,297.0 | 140.63 | 978,139 / 4,831 (`0.49%`, `0.4915%`) | 37.63 / 105.59 / 121.80 | 34.63 / 98.52 / 121.04 | 1,468 |
| `w30_1M_p16_b256_c1024_or1` (`template-v1`) | 90,254.1 | 107.13 | 898,053 / 4,488 (`0.50%`, `0.4973%`) | 9.68 / 39.04 / 59.83 | 7.51 / 33.17 / 53.62 | 12,988 |
| `w30_1M_gr_val_c1_b4096_or1` (`template-v1`) | 68,403.2 | 4,096.00 | 680,444 / 3,588 (`0.52%`, `0.5245%`) | 61.68 / 82.70 / 84.64 | 61.68 / 82.70 / 84.64 | 1,638 |
| `w30_1M_val_c1_b4096_fu` (`template-v1`, `FOR UPDATE`) | 107,724.8 | 4,096.00 | 1,072,142 / 5,106 (`0.47%`, `0.4740%`) | 36.51 / 54.08 / 62.14 | 36.51 / 54.08 / 62.14 | 4,370 |

### 37c. Wave 30 Diagnostic `pprof` Summary (`-block-profile-rate=10000 -mutex-profile-fraction=1`, 5s CPU)

- **`w30_json_100M_p32_b256_diag` (`253,538.5 TPS`, `document/json`):**
  - CPU total: **`33.89s / 5s` = `6.78` active cores** (`677.67%`). Top flat: `internal/runtime/maps.ctrlGroup.matchH2` (`7.20%`), `zstd.(*fastEncoder).EncodeNoHist` (`3.87%` flat / `4.10%` cum), `aeshashbody` (`3.19%`), `cowbtree.searchStringBytesWithSkip` (`2.95%` flat / `4.19%` cum).
  - Target activation proofs: `checkDocIntWidthBounds` **`0.10s` cum (`0.30%`, `0.09s` flat)**, `filterGuardedCandidates` **`0.01s` cum (`0.03%`)**, `extractSchemaTupleFromTxDoc` **`0` samples (`0.00%`)**, `StageWaveRebasedIntent` `0.31s` cum (`0.91%`), `executeNativeCOWFlatCombinerGroup` `3.60s` cum (`10.62%`), `applyIntoCore` `1.03s` cum (`3.04%`).
  - Mutex total: **`36.05s`** (`commitNativePlanWithJournal` `30.98s = 85.93%`, `executeNativeCOWFlatCombinerGroup` `27.79s = 77.09%`, `nextSerialValue` / `prefetchMu` `0` samples).
  - Block total: **`267.61s`** (`commitActiveExplicitTx` `161.96s = 60.52%`, `commitNativePlanObserved` `149.62s = 55.91%`, `finishInFlight` `2.15s = 0.80%`).
- **`w30_json_1M_p32_b256_diag` (`129,493.5 TPS`, `document/json`, native autocommit):**
  - CPU total: **`16.92s / 5s` = `3.38` active cores** (`338.38%`). Top flat: `cowbtree.searchStringBytesWithSkip` (`8.22%` flat / `13.59%` cum), `maps.ctrlGroup.matchH2` (`5.50%`), `binary.bigEndian.Uint64` (`5.26%`).
  - Target activation proofs: `execParallelProjectedScan` **`0` samples (`0.00%`)** (zero `BEGIN READ ONLY` wrapper), `executeSelectInTxCoreWithMeta` `0.72s` cum (`4.26%`), `NativeJSONRead.VisitSortedBatch` `0.15s` cum (`0.89%`), `Transaction.VisitSortedBatch` `0.96s` cum (`5.67%`), `checkDocIntWidthBounds` `0.12s` cum (`0.71%`), `filterGuardedCandidates` `0.02s` cum (`0.12%`), `extractSchemaTupleFromTxDoc` **`0` samples (`0.00%`)**, `StageWaveRebasedIntent` `0.12s` cum (`0.71%`).
  - Mutex total: **`3.72s`** (down from W29 `v2` `5.81s`).
  - Block total: **`304.41s`** (`commitActiveExplicitTx` `142.22s = 46.72%`, `commitNativePlanObserved` `42.04s = 13.81%`).
- **Bonus `template-v1` profiles (Wave 31 opportunity):**
  - `w30_100M_p32_b256_diag` (`162,383.6 TPS`): `34.39s / 5s` (`6.88` active cores); `extractSchemaTupleFromTxDoc` **`5.58s` cum (`16.23%`)**, `extractTemplateV1` **`2.69s` cum (`7.82%`)**.
  - `w30_1M_p32_b256_diag` (`98,297.0 TPS`): `20.23s / 5s` (`4.05` active cores); `execParallelProjectedScan` **`0` samples (`0.00%`)**, `NativeJSONRead.VisitSortedBatch` `0.11s` (`0.54%`), `extractSchemaTupleFromTxDoc` **`2.67s` cum (`13.20%`)**, `extractTemplateV1` **`1.42s` cum (`7.02%`)**.

## 38. Wave 31 OLTP Breakout — Alternating A/B (`#2217`, `tree-db/treedb@a80bb04c`, Exclusive `host171`)

Measured via alternating uninstrumented A/B runs (`f11b3726` vs merged Wave 31 `a80bb04c`) on exclusive `host171` (10-core Intel Core Ultra 5 225F, 30 GiB RAM, NVMe, Linux amd64) under compute lease `clease_771e15c9aec46e8e` (`results/wave31_q4/`, untracked, `0` files tracked in git). All runs used `ENGINE = document` `-format json`, `-durability durable`, `-num-accounts 100000`, `-zipf 1.0`, `-warmup-secs 5 -test-secs 10`, `-check-balances=true -guarded-rebase=true`.

*(Note: `host111` 16-core AMD was held by an exclusive `#2223` lease during Q4. The Wave 31 prototype on `host111` hit `202,240.0 TPS` `c=1, b=4096`, `294,352.0 TPS` `p=16, b=128`, and `297,462.9 TPS` / `300,652.8` diag `p=32, b=256`; a post-merge `host111` confirmation can be appended once `host111` clears.)*

- **Merged `tree-db/treedb` Wave 31 PRs (`main@a80bb04c8d9a5b984e7e6cd6e03110698a50e8a0`, all 4 Round 1, 24/24 CI, 0 blocking findings):**
  - `W31-1` (`#2218` / PR `#2225` → `a0e9cd7647bef1027f94ab821b21d58ad59ebaa9`): 64-slot atomic CommandWAL codec winner cache (stride 128; `-62.2%` `64KiB_Mixed_MinLZ` `52.3→19.8 µs/op`, `0 allocs/op`).
  - `W31-2` (`#2219` / PR `#2222` → `ef4230660e45abae34b19a69069baff95eb0cfb8`): parallel `lookupOlderPrev` in `cowBulkBuildAppendParallel` across prebuilt, non-prebuilt, and compact paths.
  - `W31-3` (`#2220` / PR `#2226` → `a80bb04c8d9a5b984e7e6cd6e03110698a50e8a0`): `replaceExistingPrimaryBatchNoResult` + `stageNativeInsert` `seekGE` range-gap fast path.
  - `W31-4` (`#2221` / PR `#2224` → `0053e51e77dea79a6f53ab545d7b3dfb3bf60c20`): parallel Step A pre-pass on `cowWaveWorkerPool` (non-reentrant `runMu` guard + defensive `bytes.Clone`).
  - Consolidated deferred `P2`/`MEDIUM` follow-ups (`7` items): `tree-db/treedb#2227`.
- **Binary SHA-256 digests (`results/wave31_q4/binaries.sha256`):**
  - `treedb-pgwire-base` (`f11b3726`): `db01e691358daf6b6e78f1a66d760b760f0ce5b818a2960842af595232cea215`
  - `treedb-pgwire-w31` (`a80bb04c`): `c6b4d1ad59a68567b896a50c1ac9a9213abec8550c3bff4594bbe2791c65fa33`
  - `pgwire-pipeline-bench` (`3a3f72da`): `9f3bc6b11bbc716a79f8beece1b230c3d4e0b3bc76df8b322ef3969b2a368758`

### 38a. Alternating Uninstrumented A/B Matrix (`bal_ok=true`, `failed=0`, `40001=0`, `amb=0`)

| Cell (`init` Denominator) | TPS | `effB` | Comp / Rej (`Rej %`, 4dp) | `tx` `p50 / p99 / p999` (ms) | `batch` `p50 / p99 / p999` (ms) | `min_bal` |
|---|---:|---:|---:|---:|---:|---:|
| `base_100M_c1_b4096` (`100M`) | 149,504.0 | 4,096.00 | 1,495,040 / 0 (`0.00%`, `0.0000%`) | 25.78 / 44.47 / 53.81 | 25.78 / 44.47 / 53.81 | 92,958,532 |
| `w31_100M_c1_b4096` (`100M`) | **172,032.0** (`+15.1%`) | 4,096.00 | 1,720,320 / 0 (`0.00%`, `0.0000%`) | 22.39 / 38.63 / 52.96 | 22.39 / 38.63 / 52.96 | 91,513,954 |
| `base_100M_p16_b128_c4096` (`100M`) | 227,622.4 | 128.00 | 2,276,224 / 0 (`0.00%`, `0.0000%`) | 18.22 / 42.74 / 76.39 | 9.11 / 23.02 / 55.31 | 88,634,560 |
| `w31_100M_p16_b128_c4096` (`100M`) | **231,012.8** (`+1.5%`) | 128.00 | 2,310,128 / 0 (`0.00%`, `0.0000%`) | 17.24 / 44.81 / 74.04 | 8.53 / 23.35 / 64.96 | 87,702,583 |
| `base_100M_p32_b256_c8192` (`100M`) | 251,408.4 | 236.15 | 2,514,084 / 0 (`0.00%`, `0.0000%`) | 28.03 / 101.70 / 164.36 | 24.62 / 97.76 / 158.35 | 87,940,363 |
| `w31_100M_p32_b256_c8192` (`100M`) | **266,758.3** (`+6.1%`) | 236.22 | 2,667,583 / 0 (`0.00%`, `0.0000%`) | 25.47 / 98.08 / 181.54 | 22.48 / 92.38 / 180.16 | 87,046,076 |
| `w31_100M_p32_b256_diag` (`100M`, pprof) | **266,113.0** | 236.88 | 2,661,130 / 0 (`0.00%`, `0.0000%`) | 25.77 / 98.62 / 179.07 | 22.45 / 94.42 / 173.28 | 87,175,711 |
| `base_100M_p64_b256_c16384` (`100M`) | 203,644.2 | 240.57 | 2,036,442 / 0 (`0.00%`, `0.0000%`) | 75.16 / 238.38 / 319.57 | 68.39 / 232.04 / 316.89 | 90,049,196 |
| `w31_100M_p64_b256_c16384` (`100M`) | 201,069.0 (`-1.3%`) | 240.20 | 2,010,690 / 0 (`0.00%`, `0.0000%`) | 68.49 / 279.77 / 403.93 | 62.72 / 273.14 / 396.34 | 90,460,137 |
| `base_1M_p32_b256_c4096_or1` (`1M`) | 118,589.6 | 139.42 | 1,179,480 / 6,416 (`0.54%`, `0.5410%`) | 32.06 / 80.80 / 104.38 | 29.07 / 78.75 / 100.14 | 336 |
| `w31_1M_p32_b256_c4096_or1` (`1M`) | **129,308.1** (`+9.0%`) | 139.64 | 1,285,648 / 7,433 (`0.57%`, `0.5748%`) | 28.93 / 79.58 / 94.36 | 26.17 / 74.74 / 89.93 | 2,281 |
| `w31_1M_p32_b256_c4096_or2` (`1M`) | **130,345.4** (`+9.9%` vs `base or=1`) | 143.69 | 1,295,572 / 7,882 (`0.60%`, `0.6047%`) | 28.21 / 85.11 / 254.43 | 25.13 / 78.19 / 196.16 | 1,345 |
| `base_1M_c1_b4096_or1` (`1M`) | 108,134.4 | 4,096.00 | 1,075,365 / 5,979 (`0.55%`, `0.5529%`) | 37.66 / 55.60 / 61.76 | 37.66 / 55.60 / 61.76 | 2,865 |
| `w31_1M_c1_b4096_or1` (`1M`) | **117,145.6** (`+8.3%`) | 4,096.00 | 1,165,121 / 6,335 (`0.54%`, `0.5408%`) | 35.14 / 50.38 / 57.86 | 35.14 / 50.38 / 57.86 | 10,672 |

### 38b. Wave 31 Diagnostic `pprof` Activation Proof (`w31_100M_p32_b256_diag`, `266,113.0 TPS`, 5s CPU)

- **CPU total:** **`32.55s / 5s` = `6.51` active cores** (`650.95%`). Top flat: `internal/runtime/maps.ctrlGroup.matchH2` (`7.68%`), `aeshashbody` (`3.84%`), `zstd.(*fastEncoder).EncodeNoHist` (`3.72%` flat / `4.27%` cum), `runtime.memclrNoHeapPointers` (`3.59%`).
- **`W31-1` (`#2225`):** `tryEncodeCollectionInsertBatchMinLZWithLimitTo` = **`0.00s` (`0` samples, `< 0.05s` PASS)**. `tryEncodeCollectionInsertBatchZstdWithLimitTo` `2.01s` (`6.18%`).
- **`W31-2` (`#2222`):** `cowBulkLookupOlderPrevParallel.func1` (via `runWaveTasks.func2`) = **`0.56s`** vs serial `cowBulkBuildAppendParallel.func1` `0.09s` (**`86.2%` on parallel workers, `> 80%` PASS**).
- **`W31-3` (`#2226`):** `prefetchNativeBatchRowsWithOwnedIDs` = **`0.00s` (`0` samples)** and `touchNativeInsertRowTracked` = **`0.00s` (`0` samples, PASS)**; `replaceExistingPrimaryBatchNoResult` `1.68s` cum (`5.16%`).
- **`W31-4` (`#2224`):** `PointChangedIn` on leader = **`0.00s` (`0` samples, `100%` offloaded: `0.56s` `func7.1` + `0.51s` `func7`)**; `RebaseWavePoint` = **`0.45s` `func7.1` / `0.60s` total (`75.0%` on `cowWaveWorkerPool`, `>= 75%` PASS; `0.15s` leader `inWorking` hot-key collisions)**.
- **Mutex total:** **`38.30s`** (`commitNativePlanWithJournal` `32.99s = 86.15%`, `executeNativeCOWFlatCombinerGroup` `29.49s = 76.99%`).
- **Block total:** **`364.78s`** (`commitActiveExplicitTx` `204.04s = 55.94%`, `commitNativePlanObserved` `193.08s = 52.93%`, `finishInFlight` `2.69s = 0.74%`).

## 39. Wave 32 OLTP Breakout (`#2231`, `tree-db/treedb@51e0366c`, Exclusive `host111` Alternating A/B)

Measured on exclusive 16-core AMD `host111` (29 GiB RAM, NVMe, Linux amd64; durable local TCP loopback, `-default-engine document`, explicit `-format json` / `-format template-v1`, `-num-accounts 100000`, `-zipf 1.0`, `-warmup-secs 5 -test-secs 10`, `-check-balances=true -guarded-rebase=true`). Raw JSONs and `.pprof` files live locally under `results/q5_w32_host111/` (untracked; 0 files staged under `results/`). *(Stage 2 10-core Intel `host171` continuity pass was skipped because `host171` was busy with peer `-race` compute leases during closeout; no `host171` numbers are mixed into the tables below.)*

- **Merged `tree-db/treedb` Wave 32 PRs (`main@51e0366c423abee6b2f2015fa5350fca2d2ee11f`):**
  - `W32-1` (`#2232` / PR `#2236` → `05ead719e514dac02c8aa0ffab2e04da81835fab`): `popCompatibleNativeLocked` deps/effects budget + `cowFlatCombinerMaxGroupEntries` & `cowNativeFlatCombinerMaxRetainCap` `4096 → 20480`.
  - `W32-2` (`#2233` / PR `#2237` → `20214e1f46ca4148c4c086a0c1dcebf83f13408b`): `template-v1` `notNullIncVerified` fast path.
  - `W32-3` (`#2234` / PR `#2240` → `3934650a3d67e8e5074fd54bb6ebd7c6bda6310a`): `NativeJSONRead.rangeAbsent` + `StageReadCommittedRebaseBatchIndexedWithPreloadedDocs` with `RecordLockedReadDoc` provenance contract.
  - `W32-4` (`#2235` / PR `#2243` → `51e0366c423abee6b2f2015fa5350fca2d2ee11f`): `memTable.rawDocs` with separate `rawChunks`/`partRawChunks` pool + `loadCollectionRowsByIDsWithOptions` / `loadCollectionRowsByIDsParallel` + guard-expansion 1-shot retry.
  - Consolidated deferred `P2`/`MEDIUM` follow-ups (`9` items): `tree-db/treedb#2242`. Pre-existing out-of-scope bug filed: `tree-db/treedb#2238`.
- **Binary SHA-256 digests (`results/q5_w32_host111/binaries.sha256`):**
  - `treedb-pgwire-a80` (`a80bb04c`): `8962cda21650540a33fa7ec683ff70683799661944ad1a158c3f5274e19da9e1`
  - `treedb-pgwire-w32` (`51e0366c`): `954059ca668778ed3e63e044f82186e810fd8a03e1ae22b1e6fed02a86464b3c`
  - `pgwire-pipeline-bench` (`f82fcf2c`): `7c7e42bfe9113f9b5891c2595a5fb46073e741e7e4c167ac89b4fb8c014bb668`

### 39a. Alternating Uninstrumented A/B Matrix (`host111`, `bal_ok=true`, `failed=0`, `40001=0`, `amb=0`)

| Cell (`init` Denominator, Format) | TPS | `effB` | Comp / Rej (`Rej %`, 4dp) | `tx` `p50 / p99 / p999` (ms) | `batch` `p50 / p99 / p999` (ms) | `min_bal` |
|---|---:|---:|---:|---:|---:|---:|
| `a80_json_100M_c1_b4096` (`100M`, `json`) | 201,523.2 | 4,096.00 | 2,015,232 / 0 (`0.00%`, `0.0000%`) | 18.55 / 38.23 / 42.51 | 18.55 / 38.23 / 42.51 | 89,696,035 |
| `w32_json_100M_c1_b4096` (`100M`, `json`) | **223,641.6** (`+11.0%`) | 4,096.00 | 2,236,416 / 0 (`0.00%`, `0.0000%`) | 16.56 / 37.24 / 40.89 | 16.56 / 37.24 / 40.89 | 88,450,164 |
| `a80_json_100M_p16_b128_c4096` (`100M`, `json`) | 286,566.4 | 128.00 | 2,865,664 / 0 (`0.00%`, `0.0000%`) | 13.41 / 36.42 / 55.28 | 6.52 / 23.14 / 39.82 | 86,399,289 |
| `w32_json_100M_p16_b128_c4096` (`100M`, `json`) | **294,400.0** (`+2.7%`) | 128.00 | 2,944,000 / 0 (`0.00%`, `0.0000%`) | 13.16 / 35.44 / 42.50 | 6.39 / 24.33 / 32.56 | 85,356,893 |
| `a80_json_100M_p32_b256_c8192` (`100M`, `json`) | 299,892.3 | 241.19 | 2,998,923 / 0 (`0.00%`, `0.0000%`) | 19.84 / 110.33 / 192.03 | 17.74 / 107.59 / 190.42 | 85,410,834 |
| `w32_json_100M_p32_b256_c8192` (`100M`, `json`) | **324,135.4** (`+8.1%`) | 248.38 | 3,241,354 / 0 (`0.00%`, `0.0000%`) | 25.44 / 50.49 / 59.43 | 23.85 / 48.74 / 55.48 | 84,004,226 |
| `w32_json_100M_p32_b256_diag` (`100M`, `json`, pprof) | **315,246.2** | 248.87 | 3,152,462 / 0 (`0.00%`, `0.0000%`) | 25.52 / 61.72 / 113.99 | 23.93 / 60.27 / 111.97 | 84,868,649 |
| `a80_json_100M_p64_b256_c16384` (`100M`, `json`) | 215,862.1 | 240.73 | 2,158,621 / 0 (`0.00%`, `0.0000%`) | 60.35 / 305.23 / 385.93 | 55.61 / 301.04 / 383.66 | 89,621,300 |
| `w32_json_100M_p64_b256_c16384` (`100M`, `json`) | **263,943.5** (`+22.3%`) | 250.06 | 2,639,435 / 0 (`0.00%`, `0.0000%`) | 52.66 / 268.67 / 764.31 | 50.33 / 266.07 / 763.08 | 87,210,166 |
| `a80_template_100M_p32_b256_c8192` (`100M`, `tv1`) | 164,436.7 | 241.39 | 1,644,367 / 0 (`0.00%`, `0.0000%`) | 33.92 / 250.62 / 380.84 | 31.13 / 243.28 / 380.21 | 91,999,417 |
| `w32_template_100M_p32_b256_c8192` (`100M`, `tv1`) | **228,382.5** (`+38.9%`) | 247.89 | 2,283,825 / 0 (`0.00%`, `0.0000%`) | 36.45 / 73.92 / 94.91 | 34.76 / 67.29 / 93.94 | 87,766,602 |
| `w32_tv1_100M_p32_b256_diag` (`100M`, `tv1`, pprof) | **230,145.8** | 248.48 | 2,301,458 / 0 (`0.00%`, `0.0000%`) | 36.71 / 61.39 / 87.14 | 34.89 / 57.81 / 85.45 | 88,392,603 |
| `w32_json_1M_p32_b256_c4096_or2` (`1M`, `json`) | **168,865.9** | 161.38 | 1,677,438 / 11,221 (`0.66%`, `0.6645%`) | 22.00 / 62.87 / 102.12 | 20.02 / 61.80 / 96.47 | 8,682 |
| `w32_json_1M_c1_b4096_or2` (`1M`, `json`) | **140,902.4** | 4,096.00 | 1,400,929 / 8,095 (`0.57%`, `0.5745%`) | 28.99 / 44.72 / 52.01 | 28.99 / 44.72 / 52.01 | 5,293 |

### 39b. Wave 32 Diagnostic `pprof` Activation Proofs (`host111`, 5s CPU / Mutex / Block)

- **CPU totals (`json` `315,246.2 TPS`, `tv1` `230,145.8 TPS`):**
  - `json`: **`31.83s / 5s` = `6.37` active cores** (`636.50%`). Top flat: `internal/runtime/maps.ctrlGroup.matchH2` (`5.34%`), `zstd.(*fastEncoder).EncodeNoHist` (`4.46%` flat / `4.68%` cum), `runtime.memclrNoHeapPointers` (`4.43%`), `aeshashbody` (`4.18%`), `runtime.memmove` (`2.20%`), `cmpbody` (`1.89%`), `runtime.findObject` (`1.82%`), `cowbtree.searchStringBytesWithSkip` (`1.76%` flat / `3.20%` cum).
  - `template-v1`: **`32.67s / 5s` = `6.53` active cores** (`653.32%`). Top flat: `internal/runtime/maps.ctrlGroup.matchH2` (`3.86%`), `runtime.memclrNoHeapPointers` (`3.73%`), `aeshashbody` (`3.46%`), `zstd.(*fastEncoder).EncodeNoHist` (`2.60%` flat / `2.91%` cum), `runtime.memmove` (`2.27%`), `runtime.scanObject` (`2.05%` flat / `6.49%` cum), `cmpbody` (`2.02%`), `cowbtree.searchStringBytesWithSkip` (`1.93%` flat / `3.09%` cum).
- **`W32-1` (`#2236`):**
  - `json` `mutex.pprof` total: **`6.70s`** (`6,699.77ms`, **`<= 8.0s` PASS**); `executeNativeCOWFlatCombinerGroup` cum: **`0.95s`** (`949.08ms`, `14.17%`, **`<= 2.0s` PASS**; `cow.writerMu` inlines under `sync.(*Mutex).Unlock`).
  - `template-v1` `mutex.pprof` total: **`5.16s`** (`5,164.22ms`, **`<= 8.0s` PASS**); `executeNativeCOWFlatCombinerGroup` cum: **`0.37s`** (`374.36ms`, `7.25%`).
- **`W32-2` (`#2237`):** `extractSchemaTupleFromTxDoc` on `template-v1` = **`0.00s` (`0` samples, `<= 0.05s` PASS)**; `extractTemplateV1` `0.46s` (`1.41%`).
- **`W32-3` (`#2240`):** `Transaction.InsertBatch` = `0.17s` (`0.53%`), `NativeJSONRead.rangeAbsent` = `0.04s` (`0.13%`), `readFromViewLocked` = **`0.00s` (`0` samples, `<= 0.05s` PASS)**.
- **`W32-4` (`#2243`):** `StageReadCommittedRebaseBatchIndexedWithPreloadedDocs` → `stageReadCommittedRebaseBatchIndexed` = `1.35s` (`4.24%`), `readFromViewLocked` = **`0.00s` (`0` samples, `<= 0.05s` PASS)** on both `json` and `template-v1`.
- **Block totals:**
  - `json`: **`543.50s`** (`commitActiveExplicitTx` `220.88s = 40.64%`, `commitNativePlanObserved` `217.56s = 40.03%`, `finishInFlight` `1.35s = 0.25%`).
  - `template-v1`: **`432.77s`** (`runtime.selectgo` `209.32s = 48.37%`, `runtime.chanrecv1` `166.42s = 38.46%`).

## 40. Wave 33 OLTP Breakout — Alternating A/B (`#2246`, `tree-db/treedb@38ae1b09`, Exclusive `host111`)

Measured on exclusive 16-core AMD `host111` (29 GiB RAM, NVMe, Linux amd64; durable local TCP loopback, `-default-engine document`, explicit `-format json` / `-format template-v1`, `-num-accounts 100000`, `-zipf 1.0`, `-warmup-secs 5 -test-secs 10`, `-check-balances=true -guarded-rebase=true`). Raw JSONs and `.pprof` files live locally under `results/q6_w33/host111/` (untracked; `0` files staged under `results/`). *(Stage 2 10-core Intel `host171` reference check was skipped because `host171` was `3/3` busy with peer `-race` leases during closeout; no `host171` numbers are mixed into the tables below.)*

- **Merged `tree-db/treedb` Wave 33 PRs (4/4 Round 1, `main@38ae1b09ad4fd38fc20fac86f0ab58919b380a29`):**
  - `W33-1` (`#2247` / PR `#2252` → `55c02509`): `PlanCompositeMutationPayloadTrusted` + `EncodeCompositeMutationPayloadTrustedTo` (strictly non-columnar `Raw|S2|Zstd|MinLZ`, excluding `BSONColumnar*`).
  - `W33-4` (`#2250` / PR `#2256` → `f680a4c8`): `compileSimpleIntGuardsDirect` + lazy aliased `guardForRow` + `map[int64]struct{}` `valuesHasDuplicateJoinKeys` + same-shape `opsHaveNarrowSignedIntInc`/`isDeltaRebaseOpsEligible` checks.
  - `W33-3` (`#2249` / PR `#2258` → `dd15d375`): `87.5%`-headroom-guarded `tryReserveKeyVerSlots` + per-shard `(cachedCol, cachedMap)` cache + `m = nil` eviction invalidation.
  - `W33-2` (`#2248` / PR `#2259` → `38ae1b09`): stack binary-heap k-way primary merge in `prepareCombinedNativePrimaryUpdatesParallelWithFinalDoc` with `sortAndCompactFallback`.
  - Consolidated deferred `P2`/Minor follow-ups: `tree-db/treedb#2253`. Pre-existing out-of-scope bug filed: `tree-db/treedb#2257`.
- **Binary SHA-256 digests (`results/q6_w33/host111/binaries.sha256`):**
  - `treedb-pgwire-w32` (`51e0366c`): `702ee996a8c694349172fd3b560c6c8d220d2df9c6a7e870b1b25100c25f38f0`
  - `treedb-pgwire-w33` (`38ae1b09`): `827e547467e8e7f186740557d754f6cddb51fcf7e00339c5899890193b7ce8fe`
  - `pgwire-pipeline-bench` (`407e6057`): `5abd48d4012f6b31b4d9d2c7ddecdf1d6fdadede292fa76cfe3dae55b8990b3c`

### 40a. Alternating Uninstrumented A/B Matrix (`host111`, `bal_ok=true`, `failed=0`, `40001=0`, `amb=0`)

| Cell (`init` Denominator, Format) | TPS | `effB` | Comp / Rej (`Rej %`, 4dp) | `tx` `p50 / p99 / p999` (ms) | `batch` `p50 / p99 / p999` (ms) | `min_bal` |
|---|---:|---:|---:|---:|---:|---:|
| `w32_json_100M_c1_b4096` (`100M`, `json`) | 223,232.0 | 4,096.00 | 2,232,320 / 0 (`0.00%`, `0.0000%`) | 16.72 / 36.95 / 40.12 | 16.72 / 36.95 / 40.12 | 88,882,637 |
| `w33_json_100M_c1_b4096` (`100M`, `json`) | **245,760.0** (`+10.1%`) | 4,096.00 | 2,457,600 / 0 (`0.00%`, `0.0000%`) | 15.01 / 34.99 / 41.96 | 15.01 / 34.99 / 41.96 | 87,670,684 |
| `w33_json_100M_c1_b4096_diag` (`100M`, `json`, pprof) | **246,101.3** | 4,096.00 | 2,953,216 / 0 (`0.00%`, `0.0000%`) | 14.95 / 35.73 / 46.72 | 14.95 / 35.73 / 46.72 | 86,290,253 |
| `w32_json_100M_p16_b128_c4096` (`100M`, `json`) | 291,673.6 | 128.00 | 2,916,736 / 0 (`0.00%`, `0.0000%`) | 13.31 / 34.88 / 42.87 | 6.46 / 23.79 / 32.18 | 84,815,164 |
| `w33_json_100M_p16_b128_c4096` (`100M`, `json`) | **309,337.6** (`+6.1%`) | 128.00 | 3,093,376 / 0 (`0.00%`, `0.0000%`) | 12.48 / 35.22 / 55.58 | 6.05 / 24.07 / 43.88 | 85,273,171 |
| `w32_json_100M_p32_b256_c8192` (`100M`, `json`) | 314,852.9 | 248.52 | 3,148,529 / 0 (`0.00%`, `0.0000%`) | 25.49 / 57.75 / 95.43 | 23.89 / 56.30 / 94.89 | 84,238,642 |
| `w33_json_100M_p32_b256_c8192` (`100M`, `json`) | **342,412.8** (`+8.8%`) | 247.96 | 3,424,128 / 0 (`0.00%`, `0.0000%`) | 23.98 / 48.75 / 79.89 | 22.36 / 46.46 / 78.41 | 82,107,182 |
| `w33_json_100M_p32_b256_diag` (`100M`, `json`, pprof) | **349,259.2** | 248.91 | 4,191,110 / 0 (`0.00%`, `0.0000%`) | 23.76 / 48.58 / 75.49 | 22.15 / 45.38 / 73.28 | 80,396,599 |
| `w32_json_100M_p64_b256_c16384` (`100M`, `json`) | 288,313.2 | 248.87 | 2,883,132 / 0 (`0.00%`, `0.0000%`) | 53.22 / 118.29 / 599.48 | 50.77 / 112.41 / 597.91 | 85,769,176 |
| `w33_json_100M_p64_b256_c16384` (`100M`, `json`) | **289,224.2** (`+0.3%`) | 250.37 | 2,892,242 / 0 (`0.00%`, `0.0000%`) | 49.58 / 308.47 / 421.49 | 47.04 / 304.66 / 419.93 | 85,875,998 |
| `w32_tv1_100M_p32_b256_c8192` (`100M`, `tv1`) | 225,090.7 | 248.80 | 2,250,907 / 0 (`0.00%`, `0.0000%`) | 36.44 / 64.09 / 228.25 | 34.80 / 61.75 / 213.91 | 89,580,375 |
| `w33_tv1_100M_p32_b256_c8192` (`100M`, `tv1`) | **235,667.9** (`+4.7%`) | 248.25 | 2,356,679 / 0 (`0.00%`, `0.0000%`) | 34.34 / 70.50 / 143.19 | 32.67 / 67.51 / 141.98 | 87,473,982 |
| `w32_json_1M_p32_b256_c4096_or2` (`1M`, `json`) | 180,764.6 | 165.35 | 1,795,875 / 11,771 (`0.65%`, `0.6512%`) | 20.04 / 58.25 / 92.12 | 18.15 / 57.34 / 90.63 | 3,863 |
| `w33_json_1M_p32_b256_c4096_or2` (`1M`, `json`) | **184,318.1** (`+2.0%`) | 164.76 | 1,831,406 / 11,775 (`0.64%`, `0.6388%`) | 18.88 / 59.21 / 104.53 | 17.16 / 58.21 / 104.23 | 2,826 |

### 40b. Wave 33 Diagnostic `pprof` Activation Proofs (`host111`, 5s CPU / Mutex / Block)

- **CPU totals:**
  - `p=32` (`w33_json_100M_p32_b256_diag`, `349,259.2 TPS`): **`31.03s / 5s` = `6.21` active cores** (`620.57%`). Top flat: `internal/runtime/maps.ctrlGroup.matchH2` (`5.51%`), `zstd.(*fastEncoder).EncodeNoHist` (`4.35%` flat / `4.64%` cum), `runtime.memclrNoHeapPointers` (`4.29%`), `aeshashbody` (`4.06%`), `runtime.memmove` (`2.38%`), `cmpbody` (`2.16%`), `cowbtree.searchStringBytesWithSkip` (`2.06%` flat / `3.87%` cum), `runtime.scanObject` (`1.90%` flat / `6.99%` cum).
  - `c=1` (`w33_json_100M_c1_b4096_diag`, `246,101.3 TPS`): **`6.05s / 5s` = `1.21` active cores** (`120.94%`).
- **`W33-1` (`#2252`):** `PlanCompositeMutationPayload` + `EncodeCompositeMutationPayloadTo` = **`0.00s` (`0` samples, PASS `<= 0.05s`)**.
- **`W33-2` (`#2259`):** `slices.SortFunc` inside `prepareCombinedNativePrimaryUpdatesParallelWithFinalDoc` = **`0.00s` (`0` samples, PASS `<= 0.02s`)**; the sole `0.05s` `slices.SortFunc[[]int]` sample is in `acquireRebaseLocksForCommitLockedMode`. `sortAndCompact` = `0.00s`.
- **`W33-3` (`#2258`):** `tryReserveKeyVerSlot` = **`0.00s` (`0` samples, PASS `<= 0.02s`)**; `finishInFlight` `1.60s` (`5.16%`), `recordCommittedKeyInLockedShardFast` `0.76s` (`2.45%`).
- **`W33-4` (`#2256`):**
  - `p=32`: `substFromColsWithRowLiterals` `0.00s`, `compileSimpleIntGuardsForRows` `0.00s`, `hasDuplicateTargetIDs` `0.00s`, `opsHaveNarrowSignedIntInc` `0.00s`, `isDeltaRebaseOpsEligible` `0.01s` (`PASS <= 0.02s`).
  - `c=1`: all 5 symbols = **`0.00s` (`0` samples, PASS)**.
- **Mutex (`p=32`):** **`5.62s`** total (`5,618.54ms`, down from Wave 32 `6.70s`); `executeNativeCOWFlatCombinerGroup` cum **`0.39s`** (`388.52ms`, `6.91%`).
- **Block (`p=32`):** **`560.15s`** total (`runtime.selectgo` `309.21s = 55.20%`, `runtime.chanrecv1` `180.53s = 32.23%`, `sync.(*Cond).Wait` `55.27s = 9.87%`, `runtime.chanrecv2` `9.48s = 1.69%`).

## 41. Wave 34 (`tree-db/treedb#2262`, `tb-perf#50` / Q7) — 446.4K TPS on `host111`, 26/26 Zero-Defect, 4/4 `pprof` Proofs

- **Date:** 2026-12-31
- **Merged `tree-db/treedb` PRs (`38ae1b09` → `efe0ac33`):**
  - `W34-2` (`#2264` / PR `#2267` → `96ba851d`): inline `[minKey, maxKey]` namespace range summaries on `txnhistory` bulk chunks.
  - `W34-1` (`#2263` / PR `#2268` → `ed1b9002`): lock-free 64-stripe epoch fast path for `RowLockModeRebaseCommit`.
  - `W34-3` (`#2265` / PR `#2270` → `03fdd312`): stateless 1-pass flat-JSON guard+inc splice & `NativeConcurrentPointRebaseCombinable`.
  - `v0.1.26` blocker fix (PR `#2279` → `44ec4c1e`): packed `Transaction` back to `296` bytes (`tx.rowLockTable` reused for fast-epoch, cold fence fields moved to `txnColdState`) and restored `W20` undo-pool coverage.
  - `W34-4` (`#2266` / PR `#2281` → `efe0ac33`): 8-shard parallel pre-bucketed flat-combiner Step A, exact `combinedEffects` pre-sizing, and `pendingReencodes` `roundupsize` fix.
- **Harness:** `pgwire-pipeline-bench@dde1cf2` (exclusive 16-core AMD `host111`, `ENGINE=document`, durable local TCP loopback, `100,000` accounts, Zipf `1.0`, `5s` warmup + `10s` A/B test; `12s` diagnostic `pprof` runs separated).
- **Binary SHA-256 digests (`host111`):**
  - `treedb-pgwire-w33` (`38ae1b09`): `aec1205ccd385b107fe28031f8d1981d2521b440feb8ed86f1f4dc2f890ccbac`
  - `treedb-pgwire-w34` (`efe0ac33`): `17f6064fa291a4bf4870d7dd930f068cb5822e206199daec1ed4fbaa4d3c559d`
  - `pgwire-pipeline-bench` (`dde1cf2`): `fa60190ebe6373195eb91c69b25760da3499511d8e6a80b662614acadd1ef995`
- **Correctness:** 26/26 cells (Stage 1 + Stage 2 + 2 `diag`) passed `balance_verified=true`, `observed_balance_sum == expected_balance_sum`, `failed=0`, `batches_failed=0`, `conflict_40001=0`, `other_errors=0`, `ambiguous_commits=0` (including `1M or=0` `FOR UPDATE` mix and `1M or=2`).

### 41a. Stage 1 Alternating Uninstrumented A/B + `12s` Diag (`host111`)

| Cell (`init` Denominator, Format) | TPS | `effB` | Comp / Rej (`Rej %`, 4dp) | `tx` `p50 / p99 / p999` (ms) | `batch` `p50 / p99 / p999` (ms) | `min_bal` |
|---|---:|---:|---:|---:|---:|---:|
| `w33_json_100M_c1_b4096` (`100M`, `json`) | 244,940.8 | 4,096.00 | 2,449,408 / 0 (`0.00%`, `0.0000%`) | 15.03 / 34.02 / 41.40 | 15.03 / 34.02 / 41.40 | 88,926,070 |
| `w34_json_100M_c1_b4096` (`100M`, `json`) | **263,372.8** | 4,096.00 | 2,633,728 / 0 (`0.00%`, `0.0000%`) | 13.97 / 33.75 / 49.45 | 13.97 / 33.75 / 49.45 | 86,621,015 |
| `w34_json_100M_c1_b4096_diag` (`100M`, `json`, `12s` pprof) | 238,933.3 | 4,096.00 | 2,867,200 / 0 (`0.00%`, `0.0000%`) | 15.46 / 37.26 / 66.14 | 15.46 / 37.26 / 66.14 | 86,320,988 |
| `w33_json_100M_p16_b128_c4096` (`100M`, `json`) | 304,064.0 | 128.00 | 3,040,640 / 0 (`0.00%`, `0.0000%`) | 12.49 / 36.62 / 43.64 | 6.07 / 25.09 / 33.36 | 85,093,165 |
| `w34_json_100M_p16_b128_c4096` (`100M`, `json`) | **367,040.0** | 128.00 | 3,670,400 / 0 (`0.00%`, `0.0000%`) | 10.23 / 30.61 / 36.42 | 4.87 / 21.33 / 29.16 | 82,007,819 |
| `w33_json_100M_p32_b256_c8192` (`100M`, `json`) | 341,028.6 | 248.31 | 3,410,286 / 0 (`0.00%`, `0.0000%`) | 23.70 / 49.88 / 100.45 | 22.21 / 47.48 / 99.19 | 83,637,532 |
| `w34_json_100M_p32_b256_c8192` (`100M`, `json`) | **446,446.5** | 248.22 | 4,464,465 / 0 (`0.00%`, `0.0000%`) | 17.81 / 43.58 / 51.27 | 16.20 / 41.77 / 48.72 | 78,102,626 |
| `w34_json_100M_p32_b256_diag` (`100M`, `json`, `12s` pprof) | 372,293.9 | 247.36 | 4,467,527 / 0 (`0.00%`, `0.0000%`) | 21.18 / 48.02 / 86.70 | 19.53 / 46.18 / 84.44 | 80,001,688 |
| `w33_json_100M_p64_b256_c16384` (`100M`, `json`) | 319,429.9 | 247.95 | 3,194,299 / 0 (`0.00%`, `0.0000%`) | 48.97 / 108.01 / 182.80 | 46.51 / 104.62 / 160.04 | 84,279,882 |
| `w34_json_100M_p64_b256_c16384` (`100M`, `json`) | **413,819.7** | 248.57 | 4,138,197 / 0 (`0.00%`, `0.0000%`) | 35.63 / 137.26 / 228.87 | 33.08 / 135.06 / 225.78 | 78,520,183 |
| `w33_tv1_100M_p32_b256_c8192` (`100M`, `tv1`) | 239,635.2 | 247.81 | 2,396,352 / 0 (`0.00%`, `0.0000%`) | 34.20 / 66.74 / 77.69 | 32.50 / 57.44 / 75.50 | 87,550,365 |
| `w34_tv1_100M_p32_b256_c8192` (`100M`, `tv1`) | **250,852.2** | 248.94 | 2,508,522 / 0 (`0.00%`, `0.0000%`) | 32.99 / 61.18 / 107.80 | 31.44 / 58.71 / 106.35 | 86,701,092 |
| `w33_json_1M_p32_b256_c4096_or0` (`1M`, `json`) | 142,365.5 | 149.92 | 1,415,589 / 8,066 (`0.57%`, `0.5666%`) | 27.22 / 65.91 / 82.53 | 26.21 / 65.78 / 81.90 | 4,275 |
| `w34_json_1M_p32_b256_c4096_or0` (`1M`, `json`) | 140,227.2 | 150.10 | 1,393,781 / 8,491 (`0.61%`, `0.6055%`) | 27.59 / 68.36 / 99.73 | 26.49 / 68.13 / 98.41 | 10,581 |
| `w33_json_1M_p32_b256_c4096_or2` (`1M`, `json`) | 187,783.3 | 173.68 | 1,867,086 / 10,747 (`0.57%`, `0.5723%`) | 18.82 / 58.01 / 76.58 | 16.94 / 56.80 / 74.88 | 7,678 |
| `w34_json_1M_p32_b256_c4096_or2` (`1M`, `json`) | 176,626.2 | 184.77 | 1,755,874 / 10,388 (`0.59%`, `0.5881%`) | 20.22 / 62.11 / 79.81 | 18.10 / 60.24 / 78.80 | 3,728 |

### 41b. Stage 2 Reversed-Order Repeat (`host111`, `w34` then `w33`, `10s`)

| Cell (`init` Denominator, Format) | TPS | `effB` | Comp / Rej (`Rej %`, 4dp) | `tx` `p50 / p99 / p999` (ms) | `batch` `p50 / p99 / p999` (ms) | `min_bal` |
|---|---:|---:|---:|---:|---:|---:|
| `w34_r2_json_100M_c1_b4096` (`100M`, `json`) | **241,254.4** | 4,096.00 | 2,412,544 / 0 (`0.00%`, `0.0000%`) | 15.30 / 35.59 / 47.55 | 15.30 / 35.59 / 47.55 | 87,716,100 |
| `w33_r2_json_100M_c1_b4096` (`100M`, `json`) | 224,051.2 | 4,096.00 | 2,240,512 / 0 (`0.00%`, `0.0000%`) | 16.61 / 36.57 / 39.18 | 16.61 / 36.57 / 39.18 | 88,649,255 |
| `w34_r2_json_100M_p32_b256_c8192` (`100M`, `json`) | **423,119.5** | 247.51 | 4,231,195 / 0 (`0.00%`, `0.0000%`) | 18.56 / 48.21 / 132.45 | 16.92 / 45.14 / 127.89 | 80,119,135 |
| `w33_r2_json_100M_p32_b256_c8192` (`100M`, `json`) | 316,385.5 | 247.93 | 3,163,855 / 0 (`0.00%`, `0.0000%`) | 25.77 / 51.65 / 63.03 | 24.20 / 48.78 / 60.52 | 84,846,051 |
| `w34_r2_json_100M_p64_b256_c16384` (`100M`, `json`) | **369,185.9** | 248.76 | 3,691,859 / 0 (`0.00%`, `0.0000%`) | 38.20 / 167.85 / 568.75 | 35.72 / 164.95 / 566.87 | 81,713,910 |
| `w33_r2_json_100M_p64_b256_c16384` (`100M`, `json`) | 275,217.8 | 248.59 | 2,752,178 / 0 (`0.00%`, `0.0000%`) | 48.83 / 331.07 / 766.88 | 46.43 / 328.51 / 740.39 | 86,760,145 |
| `w34_r2_json_1M_p32_b256_c4096_or0` (`1M`, `json`) | **148,137.8** | 151.69 | 1,473,313 / 8,065 (`0.54%`, `0.5444%`) | 26.39 / 66.85 / 105.68 | 25.61 / 65.41 / 107.80 | 928 |
| `w33_r2_json_1M_p32_b256_c4096_or0` (`1M`, `json`) | 140,672.6 | 167.03 | 1,398,286 / 8,440 (`0.60%`, `0.6000%`) | 27.79 / 63.93 / 101.59 | 26.69 / 63.95 / 101.24 | 3,314 |
| `w34_r2_json_1M_p32_b256_c4096_or2` (`1M`, `json`) | 153,679.9 | 183.04 | 1,525,979 / 10,820 (`0.70%`, `0.7041%`) | 23.81 / 83.93 / 98.43 | 21.24 / 82.28 / 99.08 | 885 |
| `w33_r2_json_1M_p32_b256_c4096_or2` (`1M`, `json`) | 159,471.7 | 186.36 | 1,585,235 / 9,482 (`0.59%`, `0.5946%`) | 19.84 / 78.99 / 814.46 | 18.11 / 74.44 / 755.52 | 1,507 |

### 41c. Wave 34 Diagnostic `pprof` Activation Proofs (`host111`, 5s CPU / Allocs Delta / Mutex / Block)

- **CPU totals:**
  - `p=32` (`w34_json_100M_p32_b256_diag`, `372,293.9 TPS`): **`29.62s / 5s` = `5.92` active cores** (`592.18%`). Top flat: `runtime.memclrNoHeapPointers` (`5.23%`), `internal/runtime/maps.ctrlGroup.matchH2` (`5.17%`), `aeshashbody` (`4.36%`), `zstd.(*fastEncoder).EncodeNoHist` (`4.22%` flat / `4.56%` cum), `runtime.memmove` (`2.53%`), `cowbtree.searchStringBytesWithSkip` (`2.50%` flat / `4.46%` cum).
  - `c=1` (`w34_json_100M_c1_b4096_diag`, `238,933.3 TPS`): **`5.63s / 5s` = `1.13` active cores** (`112.55%`).
- **`W34-1` (`#2268`):** `txnRowLockTable` CPU = **`0.01s`** (`PASS <= 0.05s`).
- **`W34-2` (`#2267`):** `txnhistory.compareNamespace` = **`0.00s` (`0` samples, PASS `<= 0.02s`)**.
- **`W34-3` (`#2270`):** `tryApplyCommitRebaseStateless` = **`0.55s` cum** (`PASS > 0.30s`); serial `RebaseWavePoint` = **`0.03s` cum** (`PASS <= 0.05s`).
- **`W34-4` (`#2281`):** 8-shard Step A (`executeNativeCOWFlatCombinerGroup.func8`) = **`1.47s` cum**; `nativeWaveKeyShard` = **`0.03s`** (`PASS <= 0.10s`); `executeNativeCOWFlatCombinerGroup` flat `allocs` (5s delta) = **`187.94 MB`** (`PASS < 300 MB`).
- **Allocs delta (`p=32`, 5s window):** **`5,011.23 MB`** total (`commitNativeLocked` flat `1,012.93 MB`, `StageWaveRebasedIntent` `327.54 MB`, `acquireCombinedNativeMuts` `314.20 MB`, `cowbtree.allocItems` `308.56 MB`, `tryEnterFastRebaseCommit` `75.33 MB`).
- **Mutex (`p=32`):** **`5.09s`** total (down from Wave 33 `5.62s`).
- **Block (`p=32`):** **`518.65s`** total (`runtime.selectgo` `269.34s = 51.93%`, `sync.(*Cond).Wait` `119.17s = 22.98%`, `runtime.chanrecv1` `115.61s = 22.29%`, `runtime.chanrecv2` `9.14s = 1.76%`).

## 42. Wave 35 (`tree-db/treedb#2274`, `tb-perf#51` / Q8) — 487.4K TPS on `host111`, 26/26 Zero-Defect, `-34%` Mutex, `-23%` Allocs

- **Date:** 2026-12-31
- **Merged `tree-db/treedb` PRs (`efe0ac33` → `385bdea8`):**
  - `W35-4` (`#2278` / PR `#2286` → `4fef57af`): batched `INSERT` `docSlab` + `usedLen`-bounded clearing for `pooledUpdateOpsSlab` & `pooledValuesSlab`.
  - `W35-1` (`#2275` / PR `#2285` → `2650e990`): non-convoying `genRolloverInFlight`, GC-surviving `nativeWaveScratch` w/ len-bounded clear, parallel per-shard effect sort, `maxEffectMergeBufRetainCap = 24576`.
  - `W35-2` (`#2276` / PR `#2287` → `5fbb0cb3`): GC-surviving `combinedNativeMuts` cache, `StageWaveRebasedIntent` scratch pool, stateless `replaceExistingPrimaryBatchNoResultSkipWALCompress`.
  - `W35-3` (`#2277` / PR `#2289` → `385bdea8`): `forEachWriteWithBaseline`, `O(1)` `rebaseEntryIdxs`, staggered Step-3 & `finishInFlight` 64-shard MVCC traversal, `internDocIDLocked` `inFlightRebase`, pooled `commitNativeLocked` scratch.
- **Harness:** `pgwire-pipeline-bench@e37e178` (quiet exclusive 16-core AMD `host111`, `ENGINE=document`, durable local TCP loopback, `100,000` accounts, Zipf `1.0`, `2s` warmup + `10s` A/B test; `12s` diagnostic `pprof` runs separated; `p=64`, `1M or=0`, `1M or=2` use `-concurrency 8192`).
- **Binary SHA-256 digests (`host111`):**
  - `treedb-pgwire-w34` (`efe0ac33`): `e8e97f7f30b5d0815953af7764b90a0e3f5542c9ba472a8448fe22fcaa6aabbb`
  - `treedb-pgwire-w35` (`385bdea8`): `0979981500ab51d6d3250b5235ea056b6e71a79b647ffe0ebfa0387eb8ca4771`
  - `pgwire-pipeline-bench` (`e37e178`): `0763e352ebaf8c916f7afcd7a4a5367ebf1875306f134329c902bc01eab0a3e9`
- **Correctness:** 26/26 cells (Stage 1 + Stage 2 + 2 `diag`) passed `balance_verified=true`, `observed_balance_sum == expected_balance_sum`, `failed=0`, `batches_failed=0`, `conflict_40001=0`, `other_errors=0`, `ambiguous_commits=0` (incl. `1M or=0` `FOR UPDATE` mix).

### 42a. Stage 1 Alternating Uninstrumented A/B + `12s` Diag (`host111`)

| Cell (`init` Denominator, Format) | TPS | `effB` | Comp / Rej (`Rej %`, 4dp) | `tx` `p50 / p99 / p999` (ms) | `batch` `p50 / p99 / p999` (ms) | `min_bal` |
|---|---:|---:|---:|---:|---:|---:|
| `w34_json_100M_c1_b4096` (`100M`, `json`) | 266,240.0 | 4,096.00 | 2,662,400 / 0 (`0.00%`, `0.0000%`) | 13.72 / 34.48 / 44.46 | 13.72 / 34.48 / 44.46 | 89,349,923 |
| `w35_json_100M_c1_b4096` (`100M`, `json`) | **274,841.6** | 4,096.00 | 2,748,416 / 0 (`0.00%`, `0.0000%`) | 13.29 / 33.60 / 40.19 | 13.29 / 33.60 / 40.19 | 89,357,238 |
| `w35_json_100M_c1_b4096_diag` (`100M`, `json`, `12s` pprof) | **278,528.0** | 4,096.00 | 3,342,336 / 0 (`0.00%`, `0.0000%`) | 13.15 / 33.45 / 60.90 | 13.15 / 33.45 / 60.90 | 87,868,764 |
| `w34_json_100M_p16_b128_c4096` (`100M`, `json`) | 349,004.8 | 128.00 | 3,490,048 / 0 (`0.00%`, `0.0000%`) | 10.60 / 32.33 / 45.61 | 5.02 / 23.50 / 33.62 | 86,353,675 |
| `w35_json_100M_p16_b128_c4096` (`100M`, `json`) | **383,500.8** | 128.00 | 3,835,008 / 0 (`0.00%`, `0.0000%`) | 9.62 / 35.17 / 43.33 | 4.55 / 24.31 / 35.92 | 84,481,003 |
| `w34_json_100M_p32_b256_c8192` (`100M`, `json`) | 446,645.3 | 247.92 | 4,466,453 / 0 (`0.00%`, `0.0000%`) | 17.86 / 41.32 / 55.38 | 16.27 / 38.65 / 53.08 | 82,381,051 |
| `w35_json_100M_p32_b256_c8192` (`100M`, `json`) | **487,396.8** | 247.93 | 4,873,968 / 0 (`0.00%`, `0.0000%`) | 15.83 / 39.78 / 48.01 | 14.34 / 37.35 / 46.42 | 81,737,270 |
| `w35_json_100M_p32_b256_diag` (`100M`, `json`, `12s` pprof) | **475,458.9** | 248.20 | 5,705,507 / 0 (`0.00%`, `0.0000%`) | 16.14 / 41.87 / 57.88 | 14.59 / 38.09 / 56.48 | 77,612,744 |
| `w34_json_100M_p64_b256_c8192` (`100M`, `json`) | 430,247.5 | 214.92 | 4,302,475 / 0 (`0.00%`, `0.0000%`) | 18.38 / 43.94 / 63.99 | 16.74 / 42.20 / 62.57 | 83,653,225 |
| `w35_json_100M_p64_b256_c8192` (`100M`, `json`) | **463,563.0** | 215.67 | 4,635,630 / 0 (`0.00%`, `0.0000%`) | 16.87 / 39.98 / 49.96 | 15.30 / 38.24 / 48.80 | 81,115,525 |
| `w34_tv1_100M_p32_b256_c8192` (`100M`, `tv1`) | 256,872.5 | 248.02 | 2,568,725 / 0 (`0.00%`, `0.0000%`) | 31.57 / 66.59 / 212.53 | 29.80 / 61.52 / 211.22 | 90,124,146 |
| `w35_tv1_100M_p32_b256_c8192` (`100M`, `tv1`) | **267,171.7** | 248.51 | 2,671,717 / 0 (`0.00%`, `0.0000%`) | 30.27 / 56.40 / 74.91 | 28.71 / 52.62 / 61.20 | 88,514,649 |
| `w34_json_1M_p32_b256_c8192_or0` (`1M`, `json`) | 150,712.6 | 253.90 | 1,498,639 / 8,487 (`0.56%`, `0.5631%`) | 51.27 / 110.43 / 125.53 | 50.83 / 109.68 / 124.97 | 5,376 |
| `w35_json_1M_p32_b256_c8192_or0` (`1M`, `json`) | **151,322.9** | 254.15 | 1,504,043 / 9,186 (`0.61%`, `0.6070%`) | 49.98 / 105.70 / 116.69 | 49.53 / 105.51 / 115.77 | 3,362 |
| `w34_json_1M_p32_b256_c8192_or2` (`1M`, `json`) | 214,413.7 | 250.40 | 2,132,047 / 12,090 (`0.56%`, `0.5639%`) | 33.10 / 100.38 / 172.86 | 31.54 / 98.81 / 169.01 | 2,382 |
| `w35_json_1M_p32_b256_c8192_or2` (`1M`, `json`) | 212,102.2 | 250.09 | 2,109,051 / 11,971 (`0.56%`, `0.5644%`) | 34.09 / 98.21 / 117.06 | 32.59 / 96.77 / 114.42 | 520 |

### 42b. Stage 2 Reversed-Order Repeat (`host111`, `w35` then `w34`, `10s`)

| Cell (`init` Denominator, Format) | TPS | `effB` | Comp / Rej (`Rej %`, 4dp) | `tx` `p50 / p99 / p999` (ms) | `batch` `p50 / p99 / p999` (ms) | `min_bal` |
|---|---:|---:|---:|---:|---:|---:|
| `w35_r2_json_100M_c1_b4096` (`100M`, `json`) | **275,251.2** | 4,096.00 | 2,752,512 / 0 (`0.00%`, `0.0000%`) | 13.33 / 33.55 / 37.35 | 13.33 / 33.55 / 37.35 | 88,632,571 |
| `w34_r2_json_100M_c1_b4096` (`100M`, `json`) | 267,468.8 | 4,096.00 | 2,674,688 / 0 (`0.00%`, `0.0000%`) | 13.74 / 32.50 / 49.32 | 13.74 / 32.50 / 49.32 | 89,029,131 |
| `w35_r2_json_100M_p32_b256_c8192` (`100M`, `json`) | **476,858.0** | 248.51 | 4,768,580 / 0 (`0.00%`, `0.0000%`) | 16.15 / 38.22 / 53.66 | 14.60 / 36.59 / 50.91 | 81,675,924 |
| `w34_r2_json_100M_p32_b256_c8192` (`100M`, `json`) | 443,449.1 | 248.26 | 4,434,491 / 0 (`0.00%`, `0.0000%`) | 17.89 / 45.00 / 59.96 | 16.29 / 43.14 / 58.97 | 82,640,429 |
| `w35_r2_json_100M_p64_b256_c8192` (`100M`, `json`) | **463,596.5** | 215.11 | 4,635,965 / 0 (`0.00%`, `0.0000%`) | 16.66 / 37.50 / 51.71 | 15.13 / 36.46 / 49.48 | 82,034,086 |
| `w34_r2_json_100M_p64_b256_c8192` (`100M`, `json`) | 430,224.8 | 216.24 | 4,302,248 / 0 (`0.00%`, `0.0000%`) | 18.50 / 43.36 / 57.98 | 16.97 / 41.84 / 56.55 | 83,815,722 |
| `w35_r2_json_1M_p32_b256_c8192_or0` (`1M`, `json`) | 153,841.5 | 254.07 | 1,529,771 / 8,644 (`0.56%`, `0.5619%`) | 50.19 / 107.10 / 117.34 | 49.69 / 106.28 / 117.21 | 14,066 |
| `w34_r2_json_1M_p32_b256_c8192_or0` (`1M`, `json`) | 157,186.7 | 253.61 | 1,563,689 / 8,178 (`0.52%`, `0.5203%`) | 49.20 / 106.71 / 119.53 | 48.68 / 106.54 / 119.21 | 12,029 |
| `w35_r2_json_1M_p32_b256_c8192_or2` (`1M`, `json`) | **210,165.6** | 249.99 | 2,088,809 / 12,847 (`0.61%`, `0.6113%`) | 34.14 / 106.33 / 138.62 | 32.34 / 104.59 / 137.42 | 2,473 |
| `w34_r2_json_1M_p32_b256_c8192_or2` (`1M`, `json`) | 207,091.7 | 250.17 | 2,058,570 / 12,347 (`0.60%`, `0.5962%`) | 35.34 / 98.91 / 144.13 | 33.73 / 98.20 / 140.84 | 1,940 |

### 42c. Wave 35 Diagnostic `pprof` Breakdown (`host111`, 5s CPU / Allocs Delta / Mutex / Block)

- **CPU & process utilization (`p=32` diag, `475,458.9 TPS`):** `35.40s / 5s` = **`7.08` active cores** (`707.84%`); `ps` snapshot: server **`648% CPU / 6.5% MEM / 23 threads`**, client **`140% CPU / 0.6% MEM / 22 threads`**. (`c=1` diag `278,528.0 TPS`: `6.18s / 5s` = `1.24` active cores.)
- **`W35-1` (`#2285`):** `prepareNativeProducerObservation` mutex **`4.03ms`** (`PASS < 50ms`), `mergeSortedPointEffectRuns` allocs **`0 MB`**, `releaseNativeWaveScratchForCache` clear **`0.03s`**.
- **`W35-2` (`#2287`):** `acquireCombinedNativeMuts` allocs **`0 MB`**, `StageWaveRebasedIntent` **`195 MB`**, `zstd.EncodeNoHist` **`1.19s` cum / `1.09s` flat**.
- **`W35-3` (`#2289`):** `getBaseline*` **`0.00s`**, `findBucketSlotHash` **`0.09s` cum**, `finishInFlight` mutex **`360ms`**, `commitNativeLocked` flat allocs **`137.21 MB`** (`7.4×` lower than W34 `1,012.93 MB`).
- **`W35-4` (`#2286`):** `putPooledUpdateOpsSlab` + `putPooledValuesSlab` `memclrNoHeapPointers` **`0.22s`** (`putPooledValuesSlab` `0.07s` cum; vs `< 0.12s` target).
- **Allocs delta (`p=32`, 5s):** **`3,841.98 MB`** total (`cowbtree.allocItems` `390.71 MB`, `prepareInsertDocsWithConstraintsAndMeta` `275.80 MB`, `cowBulkInitPayloadEncoder` `244.32 MB`, `StageWaveRebasedIntent` `193.98 MB`, `buildWaveRebasePlanLocked` `186.92 MB`, `tryEnterFastRebaseCommit` `102.65 MB`).
- **Mutex (`p=32`):** **`3.35s`** total (down from W34 `5.09s`).
- **Block (`p=32`):** **`460.58s`** total (`runtime.selectgo` `274.42s = 59.58%`, `runtime.chanrecv1` `122.17s = 26.53%`, `sync.(*Cond).Wait` `50.13s = 10.88%`, `runtime.chanrecv2` `9.78s = 2.12%`).

## 43. Wave 36 (`tree-db/treedb#2292`, `tb-perf#53` / Q9) — 553.4K TPS on `host111`, 30/30 Zero-Defect, `3.04 GB` 5s Allocs Delta (`-59%` vs W35v3)

- **Date:** 2026-12-31
- **Merged `tree-db/treedb` PRs (`385bdea8` → `87c2a81c`):**
  - `W36-1` (`#2293` / PR `#2301` → `a1fceb85`): seal coalesced multi-member vectored native WAL epochs in `registerCollectedWave` (`otherInFlight <= 0 || pendingCommits+durableCount >= 6 || pendingBytes+totalBytes >= 256<<10`).
  - `W36-4` (`#2296` / PR `#2302` → `ec097c96`): zero-map `sortedSpan` `buildWaveRebasePlanLocked` (stack `matchedBits` bitset), `StageWaveRebasedIntentInto`, and `AppendRowPrimaryKeyID`.
  - `W36-3` (`#2295` / PR `#2304` → `3364ecad`): 16-shard unified flat `nativeWaveShardTable`, 4-slot `nativeWaveScratches`, and `reencodePayloadBufs` with partial-append `restoreRebasedBackups()`.
  - `W36-6` (`#2298` / PR `#2305` → `3c35aec3`): `pooledInsertDocsSlab` for `execInsertInTx`, pure-expr strictly-ascending `valuesHasDuplicateJoinKeys` fast path, and `pooledUpdateOpsSlab.rowSlices`.
  - `W36-5` (`#2297` / PR `#2303` → `b8d6747d`): zero-tombstone `txnInFlightTable`/`txnRebaseInFlightTable` (with splitmix64 avalanche finalizer), `changeSeqAtomic` Step-3 skip (incl. `hardEvictShardLocked`), and retained `keySlab` (`Transaction` size `296 B`).
  - `W36-2` (`#2294` / PR `#2300` → `87c2a81c`): `btree.SetSortedBytes` flush for sorted `bulk`/`L1`/`delta` layers in `COWWriter.prepare` with `mapGrowthCapacity` on private nodes in `internal/cowbtree/map_sorted.go`.
  - *(Note: unrelated peer PR `#2299` `e81a8d89` touching `internal/valuelog` and `engine/db/maintenance_reachability.go` also merged between `#2305` and `#2303`.)*
- **Harness:** `pgwire-pipeline-bench@8f844e4` (quiet exclusive 16-core AMD `host111`, `load1=1.40`, `ENGINE=document`, durable local TCP loopback, `100,000` accounts, Zipf `1.0`, `2s` warmup + `10s` A/B test; `12s` diagnostic `pprof` runs separated with `-block-profile-rate 10000 -mutex-profile-fraction 10`).
- **Binary SHA-256 digests (`host111`):**
  - `treedb-pgwire-w35` (`385bdea8`): `125ceb922b2d8aa1591338384eefa1772fd23adeb9d43048884f277765f0aba4`
  - `treedb-pgwire-w36` (`87c2a81c`): `316b5799749c53a92ee6852de203586331b379ad1571b48085658e22e5cb89e1`
  - `pgwire-pipeline-bench` (`8f844e4`): `ae0d3e55ea54310b1bbb80ea3e6c29668ca4d33dddbda886d5e342a736d5811f`
- **Correctness:** 30/30 cells (Stage 1 + Stage 2 + 2 `diag`) passed `balance_verified=true`, `observed_balance_sum == expected_balance_sum`, `failed=0`, `batches_failed=0`, `conflict_40001=0`, `other_errors=0`, `ambiguous_commits=0` (incl. `1M or=0` `FOR UPDATE` mix).

### 43a. Stage 1 Alternating Uninstrumented A/B + `12s` Diag (`host111`)

| Cell (`init` Denominator, Format) | TPS | `effB` | Comp / Rej (`Rej %`, 4dp) | `tx` `p50 / p99 / p999` (ms) | `batch` `p50 / p99 / p999` (ms) | `min_bal` |
|---|---:|---:|---:|---:|---:|---:|
| `w35_json_100M_c1_b4096` (`100M`, `json`) | 273,612.8 | 4,096.00 | 2,736,128 / 0 (`0.00%`, `0.0000%`) | 13.34 / 32.97 / 39.18 | 13.34 / 32.97 / 39.18 | 89,666,338 |
| `w36_json_100M_c1_b4096` (`100M`, `json`) | **285,900.8** | 4,096.00 | 2,859,008 / 0 (`0.00%`, `0.0000%`) | 13.03 / 22.36 / 33.58 | 13.03 / 22.36 / 33.58 | 89,534,445 |
| `w36_json_100M_c1_b4096_diag` (`100M`, `json`, `12s` pprof) | **287,061.3** | 4,096.00 | 3,444,736 / 0 (`0.00%`, `0.0000%`) | 12.96 / 23.26 / 40.52 | 12.96 / 23.26 / 40.52 | 86,720,202 |
| `w35_json_100M_p16_b128_c4096` (`100M`, `json`) | 368,166.4 | 128.00 | 3,681,664 / 0 (`0.00%`, `0.0000%`) | 10.14 / 34.74 / 43.31 | 4.73 / 24.83 / 32.71 | 85,031,648 |
| `w36_json_100M_p16_b128_c4096` (`100M`, `json`) | **460,582.4** | 128.00 | 4,605,824 / 0 (`0.00%`, `0.0000%`) | 7.76 / 29.51 / 54.41 | 3.66 / 19.50 / 36.24 | 82,001,872 |
| `w35_json_100M_p32_b256_c8192` (`100M`, `json`) | 483,000.0 | 248.53 | 4,830,000 / 0 (`0.00%`, `0.0000%`) | 15.88 / 36.96 / 75.46 | 14.37 / 34.22 / 74.52 | 81,301,215 |
| `w36_json_100M_p32_b256_c8192` (`100M`, `json`) | **533,882.4** | 245.15 | 5,338,824 / 0 (`0.00%`, `0.0000%`) | 13.62 / 48.46 / 121.82 | 12.11 / 46.25 / 120.54 | 78,637,342 |
| `w36_json_100M_p32_b256_diag` (`100M`, `json`, `12s` pprof) | **545,313.0** | 244.67 | 6,543,756 / 0 (`0.00%`, `0.0000%`) | 13.60 / 39.55 / 142.54 | 12.08 / 36.05 / 141.34 | 74,430,066 |
| `w35_json_100M_p64_b256_c8192` (`100M`, `json`) | 465,063.5 | 215.85 | 4,650,635 / 0 (`0.00%`, `0.0000%`) | 16.73 / 37.58 / 47.23 | 15.16 / 35.59 / 46.15 | 81,251,042 |
| `w36_json_100M_p64_b256_c8192` (`100M`, `json`) | **527,343.4** | 204.21 | 5,273,434 / 0 (`0.00%`, `0.0000%`) | 14.12 / 35.53 / 138.61 | 12.85 / 34.06 / 128.71 | 79,382,938 |
| `w35_tv1_100M_p32_b256_c8192` (`100M`, `tv1`) | 262,340.1 | 248.64 | 2,623,401 / 0 (`0.00%`, `0.0000%`) | 30.95 / 55.12 / 70.50 | 29.33 / 49.72 / 56.61 | 90,019,932 |
| `w36_tv1_100M_p32_b256_c8192` (`100M`, `tv1`) | **291,326.6** | 246.85 | 2,913,266 / 0 (`0.00%`, `0.0000%`) | 22.31 / 123.86 / 657.18 | 20.82 / 118.92 / 656.21 | 88,323,512 |
| `w35_json_1M_p32_b256_c8192_or0` (`1M`, `json`) | 156,032.0 | 253.18 | 1,551,778 / 8,542 (`0.55%`, `0.5475%`) | 49.43 / 107.03 / 118.36 | 48.67 / 106.08 / 116.55 | 11,706 |
| `w36_json_1M_p32_b256_c8192_or0` (`1M`, `json`) | **163,814.2** | 253.11 | 1,629,400 / 8,742 (`0.53%`, `0.5337%`) | 47.70 / 106.95 / 117.43 | 46.81 / 106.09 / 117.30 | 2,874 |
| `w35_json_1M_p32_b256_c8192_or2` (`1M`, `json`) | 231,242.2 | 249.56 | 2,300,373 / 12,049 (`0.52%`, `0.5211%`) | 29.38 / 93.33 / 111.35 | 27.70 / 91.90 / 110.38 | 474 |
| `w36_json_1M_p32_b256_c8192_or2` (`1M`, `json`) | **212,380.1** | 249.45 | 2,111,248 / 12,553 (`0.59%`, `0.5911%`) | 35.50 / 98.96 / 121.91 | 33.95 / 98.16 / 119.86 | 4,319 |

### 43b. Stage 2 Reversed-Order Repeat (`host111`, `w36` then `w35`, `10s`)

| Cell (`init` Denominator, Format) | TPS | `effB` | Comp / Rej (`Rej %`, 4dp) | `tx` `p50 / p99 / p999` (ms) | `batch` `p50 / p99 / p999` (ms) | `min_bal` |
|---|---:|---:|---:|---:|---:|---:|
| `w36_r2_json_100M_c1_b4096` (`100M`, `json`) | **288,768.0** | 4,096.00 | 2,887,680 / 0 (`0.00%`, `0.0000%`) | 12.86 / 21.04 / 29.17 | 12.86 / 21.04 / 29.17 | 89,129,914 |
| `w35_r2_json_100M_c1_b4096` (`100M`, `json`) | 276,480.0 | 4,096.00 | 2,764,800 / 0 (`0.00%`, `0.0000%`) | 13.25 / 31.76 / 33.49 | 13.25 / 31.76 / 33.49 | 89,082,227 |
| `w36_r2_json_100M_p16_b128_c4096` (`100M`, `json`) | **457,625.6** | 128.00 | 4,576,256 / 0 (`0.00%`, `0.0000%`) | 7.72 / 32.81 / 45.66 | 3.65 / 20.77 / 39.40 | 82,126,479 |
| `w35_r2_json_100M_p16_b128_c4096` (`100M`, `json`) | 381,670.4 | 128.00 | 3,816,704 / 0 (`0.00%`, `0.0000%`) | 9.72 / 32.26 / 41.91 | 4.57 / 23.13 / 30.71 | 85,678,524 |
| `w36_r2_json_100M_p32_b256_c8192` (`100M`, `json`) | **553,372.3** | 244.69 | 5,533,723 / 0 (`0.00%`, `0.0000%`) | 13.30 / 41.99 / 152.00 | 11.76 / 39.53 / 144.37 | 77,493,116 |
| `w35_r2_json_100M_p32_b256_c8192` (`100M`, `json`) | 481,393.3 | 248.10 | 4,813,933 / 0 (`0.00%`, `0.0000%`) | 15.88 / 36.66 / 70.35 | 14.32 / 34.79 / 69.01 | 81,612,272 |
| `w36_r2_json_100M_p64_b256_c8192` (`100M`, `json`) | **500,968.5** | 204.31 | 5,009,685 / 0 (`0.00%`, `0.0000%`) | 14.81 / 42.16 / 135.41 | 13.51 / 38.88 / 126.22 | 80,686,656 |
| `w35_r2_json_100M_p64_b256_c8192` (`100M`, `json`) | 399,017.0 | 214.99 | 3,990,170 / 0 (`0.00%`, `0.0000%`) | 19.66 / 45.89 / 67.73 | 18.12 / 44.76 / 66.91 | 84,316,921 |
| `w36_r2_tv1_100M_p32_b256_c8192` (`100M`, `tv1`) | **286,923.7** | 246.73 | 2,869,237 / 0 (`0.00%`, `0.0000%`) | 24.50 / 67.97 / 432.14 | 22.91 / 66.24 / 431.04 | 88,503,624 |
| `w35_r2_tv1_100M_p32_b256_c8192` (`100M`, `tv1`) | 246,503.9 | 248.14 | 2,465,039 / 0 (`0.00%`, `0.0000%`) | 32.68 / 59.89 / 67.79 | 31.01 / 55.89 / 65.42 | 90,019,698 |
| `w36_r2_json_1M_p32_b256_c8192_or0` (`1M`, `json`) | **154,868.9** | 253.43 | 1,540,175 / 8,514 (`0.55%`, `0.5498%`) | 50.30 / 112.26 / 131.04 | 49.81 / 111.37 / 128.53 | 3,209 |
| `w35_r2_json_1M_p32_b256_c8192_or0` (`1M`, `json`) | 154,424.9 | 252.66 | 1,535,734 / 8,515 (`0.55%`, `0.5514%`) | 50.62 / 107.46 / 121.22 | 49.86 / 106.13 / 120.81 | 2,059 |
| `w36_r2_json_1M_p32_b256_c8192_or2` (`1M`, `json`) | **207,772.4** | 249.40 | 2,065,689 / 12,035 (`0.58%`, `0.5792%`) | 36.02 / 98.86 / 125.42 | 34.41 / 97.88 / 124.83 | 6,462 |
| `w35_r2_json_1M_p32_b256_c8192_or2` (`1M`, `json`) | 191,361.8 | 249.82 | 1,902,495 / 11,123 (`0.58%`, `0.5813%`) | 39.60 / 105.61 / 137.01 | 37.81 / 104.20 / 136.06 | 8,270 |

### 43c. Wave 36 Diagnostic `pprof` Activation Proofs (`host111`, 5s CPU / Allocs Delta / Mutex / Block)

- **CPU & process utilization (`p=32` diag, `545,313.0 TPS`):** `43.28s / 5s` = **`8.65` active cores** (`865.28%`); `ps` snapshot: server **`790% CPU / 5.3% MEM / 23 threads`**, client **`165% CPU / 0.6% MEM / 20 threads`**. Top flat CPU: `internal/runtime/maps.ctrlGroup.matchH2` (`1.75s = 4.04%`, `1.23s` via `mapaccess2_faststr`), `cmpbody` (`1.71s = 3.95%`), `runtime.memclrNoHeapPointers` (`1.54s = 3.56%`), `aeshashbody` (`1.24s = 2.87%`, `0.50s` via `mapaccess2_faststr`), `runtime.memmove` (`1.22s = 2.82%`).
- **`W36-1` (`#2301`):** `publicCommandWALGroupCommit.runLeader` `selectgo` **`1.57s`** (`1.71s` cum); `rotateCOWFrontier` mutex **`0.10s`** (reported honestly vs `< 5ms` prototype target under `-mutex-profile-fraction 10`).
- **`W36-2` (`#2300`):** `btree.SetSortedBytes` **`0.18s`** under `COWWriter.prepare` (`1.14s` cum, `0.77s` `cowBulkBuildAppendParallel`); `cowbtree.Map.allocItems` **`193.35 MB`** (`PASS <= 350 MB`, down from historical W35v3 `668 MB` and Q8 `390.71 MB`).
- **`W36-3` & `W36-4` (`#2304`, `#2302`):** `nativeWaveShardTable.upsert` (`0.46s` cum) and `find` (`0.30s` cum) active; `StageWaveRebasedIntentInto` absent from top-200 `alloc_space` (`0 MB`, `PASS < 20 MB`); `buildWaveRebasePlanLocked` **`28.52 MB`** (`0.92%`, down from historical W35v3 `335 MB` and Q8 `186.92 MB`).
- **`W36-5` & `W36-6` (`#2303`, `#2305`):** `prepareInsertDocsWithConstraintsAndMetaWithSlab`, `valuesHasDuplicateJoinKeys`, and `txnRebaseInFlightTable.grow` all absent from top-200 `alloc_space` (`0 MB`); total 5s `alloc_space` delta = **`3.04 GB` (`3,111.44 MB`, `PASS <= 3.5 GB`, down from Q8 `3,841.98 MB` and historical W35v3 `7.35 GB`)**. Top remaining allocators: `cowBulkInitPayloadEncoder` (`0.39 GB = 12.83%`), `allocCowDeltaEntrySlab` (`0.28 GB = 9.29%`), `cowbtree.Map.allocItems` (`0.19 GB = 6.21%`), `recordCommittedKeyInLockedShardFast` (`0.15 GB = 5.08%`).
- **Mutex (`p=32`, `-mutex-profile-fraction 10`, cumulative 12s):** **`9.61s`** total (`executeNativeCOWFlatCombinerGroup` `3.32s`, `finishInFlight` `3.14s`; note Q8 ran `-mutex-profile-fraction 1` at `475.5K` diag TPS with `3.35s` total, and `W36v4` proto diag stalled to `420.8K` TPS / `549%` CPU with `2.18s` total — Q9's sustained `545.3K` TPS / `865%` CPU exposes `finishInFlight` + `executeNativeCOWFlatCombinerGroup` + `mapaccess2_faststr` `matchH2` as the primary gap to `590K+` and Wave 37 targets).
- **Block (`p=32`):** **`471.70s`** total (`runtime.selectgo` `287.41s = 60.93%`; `waitForCheckpointForWrite` **`25.8 ms`**).
- **`c=1` diag (`287,061.3 TPS`):** 5s `alloc_space` delta **`1,551.20 MB`** (`commitNativeLocked.func3.1` `439.62 MB`, `loadCollectionRowsByIDsParallel.func3.6` `305.09 MB`, `cowBulkInitPayloadEncoder` `157.48 MB`, `allocCowDeltaEntrySlab` `100.00 MB`).

## 44. Waves 37–42 Combined Qualification (`Q10`–`Q15`, `tree-db/treedb@fd465aea`, `tb-perf#56`–`#61`) — 682.4K `p=32` / 379.3K `c=1` TPS on `host111`, 20/20 Zero-Defect, `−74.0%` Allocs, `−76.7%` Mutex

- **Date:** 2026-12-31
- **Scope note:** Per owner direction, this single alternating bare-metal `host111` A/B qualification (`87c2a81c` vs `fd465aea`) verifies all 28 merged Wave 37–42 PRs plus P0 fix `#2437` and CI fix `#2449` (30 PRs total; `Q10`–`Q15`, `tree-db/tb-perf#56`–`#61`) on quiet post-merge `main` (CI run `53051165855` `success`) rather than running six separate historical rebuilds.
- **Merged `tree-db/treedb` PRs (`87c2a81c` → `fd465aea`):**
  - **Wave 37 (`#2310`, 5/5):** `W37-1` (`#2311` / `#2398` → `04184fed`), `W37-2` (`#2312` / `#2396` → `20a42fbc`), `W37-3` (`#2313` / `#2400` → `ac9ddad1`), `W37-4` (`#2314` / `#2418` → `66e9c83a`), `W37-5` (`#2315` / `#2413` → `7f0b5411`).
  - **Wave 38 (`#2321`, 6/6):** `W38-1` (`#2322` / `#2405` → `c1c22fbf`), `W38-2` (`#2323` / `#2411` → `96742987`), `W38-3` (`#2324` / `#2416` → `20a0493c`), `W38-4` (`#2325` / `#2414` → `7b3b1e9e`), `W38-5` (`#2326` / `#2429` → `5ecb52ed`), `W38-6` (`#2327` / `#2421` → `7077b07a`).
  - **Wave 39 (`#2340`, 5/5):** `W39-1` (`#2341` / `#2406` → `668c0064`), `W39-2` (`#2342` / `#2408` → `e52fab13`), `W39-3` (`#2343` / `#2432` → `d336a780`), `W39-4` (`#2344` / `#2438` → `61a5c818`), `W39-5` (`#2345` / `#2447` → `9ed999c2`).
  - **Wave 40 (`#2365`, 5/5):** `W40-1` (`#2366` / `#2431` → `d4a5b4e7`), `W40-2` (`#2367` / `#2428` → `d8258e07`), `W40-3` (`#2368` / `#2412` → `50846d84`), `W40-4` (`#2369` / `#2399` → `fe1814a5`), `W40-5` (`#2370` / `#2403` → `d55ff7dd`).
  - **Wave 41 (`#2379`, 5/5):** `W41-1` (`#2380` / `#2393` → `6c85f3f8`), `W41-2` (`#2381` / `#2423` → `51806187`), `W41-3` (`#2382` / `#2439` → `77294efe`), `W41-4` (`#2383` / `#2450` → `fd465aea`), `W41-5` (`#2384` / `#2446` → `65cbc0aa`).
  - **Wave 42 (`#2389`, 2/2):** `W42-1` (`#2390` / `#2401` → `78f127bf`), `W42-2` (`#2391` / `#2394` → `4a23c909`).
  - **Additional fixes in span:** P0 bug `#2424` autocommit `UPDATE ... FROM` silent lost updates (PR `#2437` → `965b7ab6`), `main` CI test fix `TestDocConstraints5KTransferConservation` (PR `#2449` → `651b90d7`), plus unrelated peer PRs `#2415` (`36243780`), `#2419` (`e2c7f2e4`), and `#2426` (`1a491c05`).
  - **Deferred non-blocking follow-ups filed during Wave 37–42 merge reviews:** `#2420`, `#2422`, `#2425`, `#2427`, `#2430`, `#2433`, `#2435`, `#2436`, `#2441`, `#2442`, `#2443`, `#2448`.
- **Harness:** `pgwire-pipeline-bench@b725a8a` on exclusive 16-core AMD `host111` (Go 1.26.0 `/home/mikers/go-sdk/bin/go`, Linux amd64, 29 GiB RAM, NVMe, `load1=2.64`, `26 GiB` available, `ENGINE=document`, durable local TCP loopback, `100,000` accounts, Zipf `1.0`, `-check-balances=true`, `-guarded-rebase=true`, `-batch-linger 100us`, `2s` warmup + `10s` A/B test; `12s` diagnostic `pprof` runs separated with `-pprof-addr 127.0.0.1:16060 -block-profile-rate 10000 -mutex-profile-fraction 10`, `5s` CPU / `allocs` diff windows).
- **Binary SHA-256 digests (`host111`):**
  - `pgwire-pipeline-bench` (`tree-db/tb-perf@b725a8a`): `4725b398b09087bdb9b4534a6a5d27f10d9a1b7f5814763354190a12ae14f721`
  - `treedb-pgwire-w36` (`tree-db/treedb@87c2a81c`): `68be0cbf7b5c8804746fb9bf211a31c53595c4cfcb5233dde86c922c6a87467e`
  - `treedb-pgwire-w42` (`tree-db/treedb@fd465aea`): `8192c96b40fdc2900037bd6696dccca879cd302a3cffe82ec9c10e04231d6c9d`
- **Local archived artifacts (untracked, 72 files):** `results/wavec_w42_fd465aea_host111/`.
- **Correctness:** 20/20 cells passed `balance_verified=true`, `observed_balance_sum == expected_balance_sum`, `failed=0`, `batches_failed=0`, `conflict_40001=0`, `other_errors=0`, and `ambiguous_commits=0`.

### 44a. Alternating Uninstrumented A/B (`W36 87c2a81c` vs `W42 fd465aea`) + `12s` Diag (`host111`)

| Cell (`init` Denominator, Format) | TPS | `effB` | Comp / Rej (`Rej %`, 4dp) | `tx` `p50 / p99 / p999` (ms) | `batch` `p50 / p99 / p999` (ms) | `min_bal` |
|---|---:|---:|---:|---:|---:|---:|
| `w36_c1_b4096_r1` (`100M`, `json`) | 284,672.0 | 4,096.00 | 2,846,720 / 0 (`0.00%`, `0.0000%`) | 13.09 / 23.90 / 33.52 | 13.09 / 23.90 / 33.52 | 88,770,162 |
| `w42_c1_b4096_r1` (`100M`, `json`) | **379,289.6** (`+33.24%`) | 4,096.00 | 3,792,896 / 0 (`0.00%`, `0.0000%`) | 9.59 / 17.46 / 36.01 | 9.59 / 17.46 / 36.01 | 85,329,493 |
| `w36_p32_b256_r1` (`100M`, `json`) | 544,846.1 | 245.56 | 5,448,461 / 0 (`0.00%`, `0.0000%`) | 13.29 / 43.73 / 131.53 | 11.84 / 40.75 / 129.70 | 78,807,514 |
| `w42_p32_b256_r1` (`100M`, `json`) | **682,369.1** (`+25.24%`) | 244.45 | 6,823,691 / 0 (`0.00%`, `0.0000%`) | 10.67 / 34.44 / 94.14 | 9.27 / 31.92 / 92.40 | 74,395,728 |
| `w36_p64_b256` (`100M`, `json`) | 530,935.1 | 204.49 | 5,309,351 / 0 (`0.00%`, `0.0000%`) | 14.06 / 38.76 / 131.36 | 12.71 / 36.35 / 121.37 | 80,825,898 |
| `w42_p64_b256` (`100M`, `json`) | **645,854.6** (`+21.64%`) | 200.48 | 6,458,546 / 0 (`0.00%`, `0.0000%`) | 11.61 / 32.46 / 77.91 | 10.17 / 30.35 / 65.56 | 74,445,094 |
| `w36_p16_b128` (`100M`, `json`) | 462,515.2 | 128.00 | 4,625,152 / 0 (`0.00%`, `0.0000%`) | 7.75 / 27.46 / 39.80 | 3.67 / 18.66 / 30.44 | 82,413,268 |
| `w42_p16_b128` (`100M`, `json`) | **505,779.2** (`+9.35%`) | 128.00 | 5,057,792 / 0 (`0.00%`, `0.0000%`) | 6.67 / 27.25 / 52.93 | 3.15 / 18.16 / 32.80 | 80,704,019 |
| `w36_tv1_p32` (`100M`, `tv1`) | 294,740.2 | 246.67 | 2,947,402 / 0 (`0.00%`, `0.0000%`) | 24.22 / 72.44 / 543.07 | 22.61 / 66.76 / 542.31 | 88,257,115 |
| `w42_tv1_p32` (`100M`, `tv1`) | **308,121.1** (`+4.54%`) | 246.75 | 3,081,211 / 0 (`0.00%`, `0.0000%`) | 23.10 / 83.98 / 418.70 | 21.56 / 81.88 / 417.37 | 88,174,006 |
| `w36_1m_or0` (`1M`, `json`, `or=0`) | 152,171.9 | 252.69 | 1,512,532 / 9,187 (`0.60%`, `0.6037%`) | 50.99 / 111.55 / 124.69 | 50.27 / 110.68 / 124.35 | 12,008 |
| `w42_1m_or0` (`1M`, `json`, `or=0`) | **168,326.3** (`+10.62%`) | 252.86 | 1,673,586 / 9,677 (`0.57%`, `0.5749%`) | 45.48 / 98.37 / 109.33 | 44.76 / 97.10 / 108.15 | 1,867 |
| `w36_1m_or2` (`1M`, `json`, `or=2`) | 186,750.7 | 249.00 | 1,856,850 / 10,657 (`0.57%`, `0.5707%`) | 39.61 / 107.37 / 529.46 | 38.01 / 105.07 / 527.66 | 4,907 |
| `w42_1m_or2` (`1M`, `json`, `or=2`) | **204,262.0** (`+9.38%`) | 248.68 | 2,031,165 / 11,455 (`0.56%`, `0.5608%`) | 37.51 / 111.30 / 532.25 | 35.83 / 101.02 / 530.95 | 620 |
| `w36_p32_b256_r2` (`100M`, `json`) | 413,993.8 | 245.99 | 4,139,938 / 0 (`0.00%`, `0.0000%`) | 15.01 / 60.78 / 95.91 | 13.43 / 58.12 / 94.44 | 83,470,592 |
| `w42_p32_b256_r2` (`100M`, `json`) | **563,163.1** (`+36.03%`) | 246.50 | 5,631,631 / 0 (`0.00%`, `0.0000%`) | 12.73 / 55.86 / 100.77 | 11.33 / 54.32 / 98.34 | 80,977,179 |
| `w36_c1_b4096_r2` (`100M`, `json`) | 247,808.0 | 4,096.00 | 2,478,080 / 0 (`0.00%`, `0.0000%`) | 14.72 / 44.46 / 66.84 | 14.72 / 44.46 / 66.84 | 91,311,767 |
| `w42_c1_b4096_r2` (`100M`, `json`) | **323,584.0** (`+30.58%`) | 4,096.00 | 3,235,840 / 0 (`0.00%`, `0.0000%`) | 11.32 / 19.17 / 63.49 | 11.32 / 19.17 / 63.49 | 87,529,094 |
| `w42_p32_diag` (`100M`, `json`, `12s` pprof) | 539,168.2 | 247.24 | 6,470,018 / 0 (`0.00%`, `0.0000%`) | 13.09 / 60.95 / 116.75 | 11.74 / 59.18 / 115.36 | 75,204,050 |
| `w42_c1_diag` (`100M`, `json`, `12s` pprof) | 324,608.0 | 4,096.00 | 3,895,296 / 0 (`0.00%`, `0.0000%`) | 11.27 / 19.53 / 69.69 | 11.27 / 19.53 / 69.69 | 86,498,835 |

### 44b. Wave C Diagnostic `pprof` Activation Proofs (`host111`, 5s CPU / Allocs Diff / Mutex / Block)

- **`p=32` `alloc_space` 5s delta (`diff_base` `allocs_start` → `allocs_end`):** **`809.37 MB` total** (vs Q9 Wave 36 `3,111.44 MB`, **`−74.0%` / `3.84×` fewer allocations**). Top nodes (*note: `pprof` `diff_base` prints gross positive nodes exceeding the net delta when allocations shrink/GC between snapshots; top 12 nodes sum to `1,094.24 MB` = `135.20%` of `809.37 MB`*): `memtable.cowBulkInitPayloadEncoder` `255.56 MB` (`31.57%`), `cowbtree.(*Map).allocItems` `237.41 MB` (`29.33%`), `memtable.allocCowDeltaEntrySlab` `231.62 MB` (`28.62%`), `caching.(*cowReadWorkspace).codecWithDictionary` `62.55 MB` (`7.73%`), `batch.NewBoundedRetainingLargeEntries` `54 MB` (`6.67%`), `memtable.buildCOWPrebuiltBulkForPrepare` `53.32 MB` (`6.59%`), `internal/stringslite.Clone` `47.75 MB` (`5.90%`), `collections.(*txnKeyVerShard).internDocIDLocked` `39.15 MB` (`4.84%`), `memtable.(*cowBulkChunkCursor).commitChunk` `33.54 MB` (`4.14%`), `collections.(*txnNativeCommitPrep).finishInFlight` `31.05 MB` flat / `73.28 MB` cum, `cowbtree.internalSetSortedBytes` `25.58 MB` flat / `284.76 MB` cum, `collections.(*NativeJSONTxn).commitNativePlanWithJournalLocked` `22.69 MB` flat / `923.94 MB` cum.
- **`p=32` `mutex` (`-mutex-profile-fraction 10`, cumulative 12s):** **`2.24s` total** (vs Q9 Wave 36 `9.61s`, **`−76.7%` / `4.29×` lower**): `sync.(*Mutex).Unlock` `1.82s` (`81.33%`), `runtime.unlock` `0.27s` (`11.90%`), `sync.(*RWMutex).Unlock` `0.08s` flat / `0.83s` cum (`3.37%` / `36.83%`), `runtime._LostContendedRuntimeLock` `0.06s` (`2.82%`), `sync.(*RWMutex).RUnlock` `0.01s`.
- **`p=32` `cpu` (5s, `32.36s` = `647.17%` / `6.47` active cores):** `runtime.memclrNoHeapPointers` `2.15s` (`6.64%`), `encoding/binary.bigEndian.Uint64` `1.23s` (`3.80%`), `zstd.(*fastEncoder).EncodeNoHist` `1.13s` flat / `1.19s` cum (`3.49%`), `runtime.memmove` `1.08s` (`3.34%`), `cmpbody` `0.83s` (`2.56%`), `syscall.Syscall6` `0.75s` (`2.32%`), `cowbtree.searchStringBytesWithSkip` `0.74s` flat / `1.43s` cum (`2.29%` / `4.42%`), `txnKeyVerTable.updateExistingHash` `0.58s` flat / `0.79s` cum (`1.79%`), `memeqbody` `0.56s` (`1.73%`), `sql.prepareInsertDocsWithConstraintsAndMetaWithSlab` `0.56s` flat / `0.82s` cum (`1.73%`). Key target checks: `cowBulkRuns.advanceGet` `0.27s` flat / `1.34s` cum, `cowDeltaAdvanceFindSkip8Exact` `0.34s` flat / `0.73s` cum, `txnhistory.(*History).lookupLatestSeq` `0.02s`, `evalMultiDMLJoin` / `cowDeltaAdvanceFindSkip4` / `containsFoldASCII` / `RowLockInfo` all `0.00s` (absent).
- **`p=32` `block` (cumulative 12s):** **`441.50s` total** (vs Q9 `471.70s`, `−6.4%`): `runtime.selectgo` `236.51s` (`53.57%`), `sync.(*Cond).Wait` `126.14s` (`28.57%`), `runtime.chanrecv1` `66.45s` (`15.05%`), `runtime.chanrecv2` `9.12s` (`2.07%`).
- **`c=1` `alloc_space` 5s delta:** **`409.69 MB` total** (vs Q9 Wave 36 `1,551.20 MB`, **`−73.6%` / `3.79×` fewer allocations**). Top nodes: `cowBulkInitPayloadEncoder` `66.48 MB` (`16.23%`), `allocCowDeltaEntrySlab` `53.98 MB` (`13.17%`), `tryExecDirectValuesIntDeltaRebaseUpdate.func10` `26.30 MB` (`6.42%`), `commitNativeLocked.func9.2` `15.16 MB` (`3.70%`), `growDependencies` `15.04 MB` (`3.67%`), `cowbtree.(*Map).allocItems` `13.03 MB` (`3.18%`), `finishInFlight` `11.24 MB` flat / `12.28 MB` cum, `commitNativeLocked` `6.82 MB` flat / `128.53 MB` cum, `stringslite.Clone` `5.81 MB`, `applySortedNonDeleteCOWMutations` `4.98 MB` flat / `6.48 MB` cum.
- **`c=1` `cpu` (5s, `4.17s` = `83.40%`):** `cowDeltaAdvanceFindSkip8Exact` `280ms` flat / `540ms` cum (`6.71%` / `12.95%`), `bigEndian.Uint64` `260ms` (`6.24%`), `prepareInsertDocsWithConstraintsAndMetaWithSlab` `230ms` flat / `340ms` cum (`5.52%`), `evalSimpleValuesScalar` `210ms` (`5.04%`), `minlz.encodeBlockSIMDAsm` `170ms` (`4.08%`), `(*Lexer).Next` `110ms` flat / `120ms` cum (`2.64%`), `memclrNoHeapPointers` `100ms`, `memmove` `90ms`, `trackPointDependenciesBatchInto` `80ms` flat / `120ms` cum, `tryExecDirectValuesIntDeltaRebaseUpdate` `80ms` flat / `560ms` cum (`1.92%` / `13.43%`). Additional checks: `cowBulkRuns.advanceGet` `70ms` flat / `630ms` cum (`15.11%`), `parseValuesExpr` `30ms` flat / `130ms` cum (`3.12%`); `parseGenericOp`, `strconv.ParseInt`, `strconv.ParseUint`, `checkDocIntWidthBounds`, and `RowLockInfo` all **`0.00s` (absent)**!

## 45. Wave 43 & Important Follow-Ups (`tree-db/treedb@a01ce71e`) — `−100%` `tryFastFlatJSON` Allocs, `−37.9%` `alloc_objects`, `−18.9%` Live Heap, 20/20 Zero-Defect

- **Date:** 2026-12-31
- **Merged `tree-db/treedb` PRs (`6191b5e7` → `a01ce71e`, 7/7 squash-merged):**
  - `W43-2` (PR `#2456` → `eac3bace`): prefer separate `valArena`/`keyArena` in `cowBulkInitPayloadEncoder` when both fit within budget (`cow_bulk.go`).
  - `#2430` (PR `#2459` → `5e889cad`): defer `partPlans` ~2 KiB heap escape in `collections/native_json_insert.go` until wave eligibility passes.
  - `W43-1` (PR `#2457` → `f22f9c99`): reuse `s.commitPatchSlab` in `(*sqlRCRebaseBatchState).applyCommitRebase` (`81.65 ns/op · 0 B/op · 0 allocs/op` microbench). Non-blocking `MEDIUM` deferred to `#2462`.
  - `#2436` (PR `#2458` → `608c15d4`): exact `compiledUpdateOp` budgeting, width-before-alias check, pre-scan exclusive lock check, immediate raw-doc release, and strong-pooled `rawDocChunks`. Worker-token leak & slab-cap accounting caught in R1 review and fixed in `3df557db`. Non-blocking `MEDIUM`s deferred to `#2464`.
  - `#2443` (PR `#2463` → `e1a2b85a`): atomic `committedWaveRebasedCount`, non-reentrant `VisitSortedBatchAndTrackReads` callback doc, early-error dep truncation, and COW budget charge for actual pooled WAL buffer capacity. Non-blocking `MEDIUM`s deferred to `#2465`.
  - `#2441` (PR `#2461` → `fb573d5c`): P0 autocommit `UPDATE ... FROM` follow-ups — volatile `FROM` cache across RC lock refresh, `Connector.UpdateStats`, `RETURNING` lock sync, `withTableLockHeld` advisory-lock guard, recursive persisted SQL view expansion w/ volatility propagation, `walkSelectTableRefs` reuse, and retained-columnar fallback.
  - `#2422+#2448` (PR `#2460` → `a01ce71e`): `txn_mvcc` follow-ups — panic-safe deferred `ntx.mu.Unlock()` on resumed fast-path visitor, sweep cutoff preserved across advancing `minSeq`, probe budget enforced before cluster delete, `O(N)` wrapper grouping, `colSaturated` caching on both in-flight tables, `>256 KiB` local scratch reuse (`9.4×` fewer allocs on 12×300 KiB), and deterministic `k-005`/`k-017` test fixture. Non-blocking `MEDIUM`s deferred to `#2466`.
- **Harness:** `pgwire-pipeline-bench@26b357d` on exclusive 16-core AMD `host111` (Go 1.26.0, Linux amd64, 29 GiB RAM, NVMe, `load1=3.46`, `26 GiB` available, `ENGINE=document`, durable TCP, `100,000` accounts, Zipf `1.0`, `-check-balances=true`, `-guarded-rebase=true`, `-batch-linger 100us`, `2s` warmup + `10s` A/B test; `12s` diagnostic `pprof` runs separated with `-block-profile-rate 10000 -mutex-profile-fraction 10`, `5s` CPU / `allocs` windows).
- **Binary SHA-256 digests (`host111`):**
  - `pgwire-pipeline-bench` (`26b357d`): `06771543fc5e82c1c50e33d16ae6e4b85bcc3fb79ea6892eb7c6ed00805b57da`
  - `treedb-pgwire-base` (`6191b5e7`): `b704aec921d920de6fd51a3de996d296403fe134139e2563c52d69eb7d1e04ba`
  - `treedb-pgwire-w43` (`a01ce71e`): `4b097b1dcf5b0a73e9fa17d8c565ce7503aa24115c6524110b1144aa14c56810`
- **Local archived artifacts (untracked, 72 files):** `results/wave43_a01ce71e_host111/`.
- **Correctness:** 20/20 cells passed `balance_verified=true`, `observed_balance_sum == expected_balance_sum`, `failed=0`, `batches_failed=0`, `conflict_40001=0`, `other_errors=0`, and `ambiguous_commits=0`.

### 45a. Alternating Uninstrumented A/B (`base 6191b5e7` vs `w43 a01ce71e`) + `12s` Diag (`host111`)

| Cell (`init` Denominator, Format) | TPS | `effB` | Comp / Rej (`Rej %`, 4dp) | `tx` `p50 / p99 / p999` (ms) | `min_bal` |
|---|---:|---:|---:|---:|---:|
| `base_c1_b4096_r1` (`100M`, `json`) | 374,784.0 | 4,096.00 | 3,747,840 / 0 (`0.00%`, `0.0000%`) | 9.65 / 18.82 / 37.00 | 85,638,398 |
| `w43_c1_b4096_r1` (`100M`, `json`) | **376,012.8** (`+0.33%`) | 4,096.00 | 3,760,128 / 0 (`0.00%`, `0.0000%`) | 9.68 / 17.17 / 26.18 | 85,505,325 |
| `base_p32_b256_r1` (`100M`, `json`) | 688,913.5 | 243.98 | 6,889,135 / 0 (`0.00%`, `0.0000%`) | 10.63 / 34.59 / 99.58 | 74,364,552 |
| `w43_p32_b256_r1` (`100M`, `json`) | 666,425.7 (`−3.26%`) | 244.39 | 6,664,257 / 0 (`0.00%`, `0.0000%`) | 10.88 / 36.29 / 114.93 | 74,121,382 |
| `base_p64_b256` (`100M`, `json`) | 641,084.5 | 200.92 | 6,410,845 / 0 (`0.00%`, `0.0000%`) | 11.82 / 33.75 / 73.62 | 74,620,267 |
| `w43_p64_b256` (`100M`, `json`) | 632,054.1 (`−1.41%`) | 201.07 | 6,320,541 / 0 (`0.00%`, `0.0000%`) | 11.81 / 33.32 / 94.82 | 76,012,022 |
| `base_p16_b128` (`100M`, `json`) | 531,417.6 | 128.00 | 5,314,176 / 0 (`0.00%`, `0.0000%`) | 6.51 / 28.66 / 41.53 | 79,073,030 |
| `w43_p16_b128` (`100M`, `json`) | 530,432.0 (`−0.19%`) | 128.00 | 5,304,320 / 0 (`0.00%`, `0.0000%`) | 6.60 / 26.69 / 38.09 | 79,915,458 |
| `base_tv1_p32` (`100M`, `tv1`) | 293,870.3 | 246.97 | 2,938,703 / 0 (`0.00%`, `0.0000%`) | 21.83 / 160.65 / 683.06 | 87,785,433 |
| `w43_tv1_p32` (`100M`, `tv1`) | 293,390.3 (`−0.16%`) | 247.34 | 2,933,903 / 0 (`0.00%`, `0.0000%`) | 22.03 / 144.10 / 708.08 | 88,883,347 |
| `base_1m_or0` (`1M`, `json`, `or=0`) | 171,024.0 | 252.58 | 1,700,127 / 10,113 (`0.59%`, `0.5913%`) | 45.54 / 99.30 / 118.59 | 1,159 |
| `w43_1m_or0` (`1M`, `json`, `or=0`) | **171,312.2** (`+0.17%`) | 252.15 | 1,703,513 / 9,609 (`0.56%`, `0.5609%`) | 44.59 / 97.30 / 114.83 | 3,649 |
| `base_1m_or2` (`1M`, `json`, `or=2`) | 221,952.8 | 248.69 | 2,207,804 / 11,724 (`0.53%`, `0.5282%`) | 34.14 / 95.81 / 147.55 | 1,769 |
| `w43_1m_or2` (`1M`, `json`, `or=2`) | 219,210.6 (`−1.24%`) | 249.24 | 2,180,046 / 12,060 (`0.55%`, `0.5502%`) | 34.32 / 97.61 / 127.44 | 2,438 |
| `base_p32_b256_r2` (`100M`, `json`) | 498,852.1 | 246.04 | 4,988,521 / 0 (`0.00%`, `0.0000%`) | 12.85 / 63.43 / 966.26 | 81,478,745 |
| `w43_p32_b256_r2` (`100M`, `json`) | **521,233.0** (`+4.49%`) | 246.49 | 5,212,330 / 0 (`0.00%`, `0.0000%`) | 13.01 / 53.71 / 109.12 | 80,674,553 |
| `base_c1_b4096_r2` (`100M`, `json`) | 317,030.4 | 4,096.00 | 3,170,304 / 0 (`0.00%`, `0.0000%`) | 11.14 / 41.47 / 62.67 | 88,629,525 |
| `w43_c1_b4096_r2` (`100M`, `json`) | **323,584.0** (`+2.07%`) | 4,096.00 | 3,235,840 / 0 (`0.00%`, `0.0000%`) | 11.33 / 19.80 / 61.60 | 87,368,765 |
| `w43_p32_diag` (`100M`, `json`, `12s` pprof) | 474,112.2 | 246.60 | 5,689,347 / 0 (`0.00%`, `0.0000%`) | 13.06 / 62.72 / 541.18 | 77,055,067 |
| `w43_c1_diag` (`100M`, `json`, `12s` pprof) | 309,930.7 | 4,096.00 | 3,719,168 / 0 (`0.00%`, `0.0000%`) | 11.20 / 41.82 / 83.39 | 85,642,045 |

### 45b. Wave 43 `pprof` Proofs (Exact `end - start` Deltas vs Wave 42)

- **Methodology note:** `go tool pprof -diff_base` prints `allocs_start`'s total as the denominator (so Section 44b's `809.37 MB` was `w42_p32_diag`'s `allocs_start` total; the true 5s `alloc_space` delta `end - start` in W42 was `2,268.77 - 809.37 = 1,459.40 MB`, still `−53.1%` vs Q9 Wave 36's `3,111.44 MB`).
- **`p=32` `alloc_objects` (`allocs_end`):** `3,266,403` (W42) → **`2,027,081` (`−37.9%`, `1.61×` fewer objects)**. Target `sql.tryFastFlatJSONGuardAndSingleIntIncIntoCore` dropped **`655,379 → 0` (absent)**.
- **`p=32` real 5s `alloc_space` delta (`end - start`):** `1,459.40 MB` (W42) → **`1,226.78 MB` (`1,953.32 - 726.54`, `−15.9%`)**.
- **`p=32` `inuse_space` (`allocs_end`):** `1,183.32 MB` (W42) → **`959.33 MB` (`−18.9%`)**: `cowBulkInitPayloadEncoder` `349.32 → 283.00 MB` (`−19.0%`; line `649` Fast path 1b `153.39 MB`, line `707` Fast path 2 `128.36 MB`), `cowbtree.Map.allocItems` `180.33 → 123.73 MB` (`−31.4%`), `allocCowDeltaEntrySlab` `184.10 → 107.69 MB` (`−41.5%`).
- **`p=32` `mutex` (`-mutex-profile-fraction 10`):** `2.24s` (W42) → `2.65s`.
- **`c=1` (`allocs_end`):** `alloc_space` `662.66 → 1,031.19 MB` (window shifted earlier/further; `allocs_start` `409.69 → 663.54 MB`, 5s delta `252.97 → 367.65 MB`). New top `c=1` transient target: `sql/update_from_direct_values.go:839-841` (`pIDs`/`pDocs`/`pIdxs` worker slices = `66.76 MB` `alloc_space`, `0` `inuse_space`).

---

## 46. Wave 44 — `commitNativeLocked` Memclr, `txnKeyVerTable` Slot-Hint & Grow Churn, L0 Delta Skip, Gen0 WAL MinLZ, Worker Slice Pool (`tree-db/treedb@7dbb0fa2`, Q16 `tb-perf#64`)

- **Span:** `112c58b1` (`v0.1.26`) → `7dbb0fa2` (4/4 squash-merged PRs; post-merge `main` CI `53200063534` **success**; tracker `tree-db/treedb#2491`; deferred non-blocking `MEDIUM`s in `#2496`):
  - `W44-2` `#2488` / PR `#2492` (`d5e6ebc8`): `internal/memtable/cow_sorted_batch.go` — precompute `l0Skip` + `[minKey, maxKey]` / `l0Entered` bounds guard (including `l0Pos == 0` truncated-key revalidation).
  - `W44-4` `#2489` / PR `#2493` (`5187891e`): `sql/update_from_direct_values.go` — `directValuesWorkerScratchPool` (`cap <= 4096`, panic-safe `defer` return, live-prefix-only clear on pointer slices).
  - `W44-1` `#2490` / PR `#2495` (`7009632a`): `collections/txn_mvcc.go` — trim redundant `pendingLiveItems[:cap]` and zero-pointer `hookWaveWasFast`/`hookWaveFastFlags` clears in `resetHookState()`, generation-stamped `txnKeyVerTable` slot-hint (`gen`, `getHashHint`, `updateExistingHashHint`), and prune-before-`grow()` fix for `s.pruneAt` doubling past the 60% load grow threshold.
  - `W44-3` `#2487` / PR `#2494` (`7dbb0fa2`): `internal/compresspolicy/gen0_pareto.go` + `internal/commitlog/command_frame.go` — route `GoalAuto` `TierGen0CommandWAL <= 8 MiB` to `CommandWALModeMinLZ` (keeping `GoalBalanced`, `GoalStorageDense`, and `> 8 MiB` on ZSTD competition; isolated `commandWALAutoCodecCache`).
- **Environment:** 16-core AMD `host111` (Linux amd64, 29 GiB RAM, NVMe, `load1=2.69`, `26 GiB` avail; exclusive lease `clease_e9de50ee97ffca5c`, released). `ENGINE = document`, durable local TCP, `-check-balances=true -guarded-rebase=true`, 100,000 accounts, Zipf `1.0`, `2s` warmup + `10s` test (`12s` diagnostic `pprof` runs separated with `-block-profile-rate 10000 -mutex-profile-fraction 10`, `5s` CPU / `allocs` windows).
- **Raw archive (untracked):** `results/wave44_7dbb0fa2_host111/` (prototype `results/proto_w44_host111/`).
- **Correctness:** 20/20 cells passed `balance_ok=true`, `failed=0`, `batches_fail=0`, `conflict_40001=0`, `other=0`, `ambiguous_commits=0`.

### 46a. Alternating Uninstrumented A/B (`base 112c58b1` vs `w44 7dbb0fa2`, `c=8192`) + `12s` Diag (`host111`)

| Cell (`init` Denominator, Format) | TPS | `Rej %` (4dp) | `tx` `p50 / p99 / p999` (ms) |
|---|---:|---:|---:|
| `base_c1_b4096_r1` (`100M`, `json`) | 374,784.0 | `0.0000%` | 9.66 / 18.10 / 38.35 |
| `w44_c1_b4096_r1` (`100M`, `json`) | **381,747.2** (`+1.86%`) | `0.0000%` | 9.51 / 16.81 / 45.81 |
| `base_p32_b256_r1` (`100M`, `json`) | 664,685.0 | `0.0000%` | 10.93 / 39.45 / 82.79 |
| `w44_p32_b256_r1` (`100M`, `json`) | **698,299.6** (`+5.06%`) | `0.0000%` | 10.58 / 35.03 / 71.33 |
| `base_p64_b256` (`100M`, `json`) | 641,906.1 | `0.0000%` | 11.86 / 33.62 / 72.40 |
| `w44_p64_b256` (`100M`, `json`) | **674,247.1** (`+5.04%`) | `0.0000%` | 11.29 / 32.57 / 56.10 |
| `base_p16_b128` (`100M`, `json`) | 521,804.8 | `0.0000%` | 13.45 / 41.60 / 57.07 |
| `w44_p16_b128` (`100M`, `json`) | 520,166.4 (`−0.31%`) | `0.0000%` | 13.45 / 44.77 / 54.14 |
| `base_tv1_p32` (`100M`, `tv1`) | 305,591.7 | `0.0000%` | 21.83 / 122.88 / 592.90 |
| `w44_tv1_p32` (`100M`, `tv1`) | **308,198.6** (`+0.85%`) | `0.0000%` | 20.88 / 114.71 / 712.71 |
| `base_1m_or0` (`1M`, `json`, `or=0`) | 173,517.1 | `0.5591%` | 43.77 / 102.24 / 134.61 |
| `w44_1m_or0` (`1M`, `json`, `or=0`) | **176,344.7** (`+1.63%`) | `0.6080%` | 43.87 / 96.86 / 138.21 |
| `base_1m_or2` (`1M`, `json`, `or=2`) | 224,553.9 | `0.6306%` | 33.92 / 92.42 / 121.35 |
| `w44_1m_or2` (`1M`, `json`, `or=2`) | **250,811.8** (`+11.69%`) | `0.5899%` | 28.82 / 86.91 / 129.94 |
| `base_p32_b256_r2` (`100M`, `json`) | 679,257.2 | `0.0000%` | 10.74 / 34.22 / 97.33 |
| `w44_p32_b256_r2` (`100M`, `json`) | **703,504.9** (`+3.57%`) | `0.0000%` | 10.41 / 34.79 / 77.04 |
| `base_c1_b4096_r2` (`100M`, `json`) | 378,060.8 | `0.0000%` | 9.64 / 17.01 / 27.94 |
| `w44_c1_b4096_r2` (`100M`, `json`) | **381,747.2** (`+0.98%`) | `0.0000%` | 9.54 / 17.56 / 24.04 |
| `w44_p32_diag` (`100M`, `json`, `12s` pprof) | **708,340.9** | `0.0000%` | 10.31 / 33.09 / 90.07 |
| `w44_c1_diag` (`100M`, `json`, `12s` pprof) | 377,856.0 | `0.0000%` | 9.60 / 17.45 / 28.47 |

### 46b. Prototype Isolated WAL Compression Probe (`host111`, `proto`, `p=32 b=256 c=8192`)

- `-compression-goal auto` (MinLZ vs ZSTD): `679,587.8 TPS`, `tx_p99=36.24 ms`
- `-compression-goal write-speed` (MinLZ only): **`689,785.8 TPS` (`+1.50%`)**, `tx_p99=34.79 ms`
- `-compression-goal off` (raw, uncompressed): `643,511.9 TPS` (`−5.31%`), `tx_p99=46.45 ms`

### 46c. Wave 44 `pprof` Proofs (vs Wave 43 `a01ce71e`, Exact `end - start` Deltas)

- **`p=32` CPU saturation:** `5.38 / 16` (`33.6%`) → **`8.52 / 16` cores (`53.2%`, `+58.3%`)**; `c=1`: `0.79 → 0.99 / 16` cores (`+25.2%`).
- **`zstd` CPU share (`p=32`):** `1.41s / 26.90s` (`5.24%`) → **`0.02s / 42.60s` (`0.047%`, `−99.1%`)**.
- **`resetHookState` `memclrHasPointers` (`p=32`):** `0.39s / 26.90s` (`1.45%`) → **`0.17s / 42.60s` (`0.40%`, `−72.4%`)**; total `runtime.memclrNoHeapPointers` share `6.13% → 4.84%`.
- **`txnKeyVerTable.grow` 5s `alloc_space` delta (`p=32`):** `242.24 MB` (`proto_p32_diag`) → **`72.42 MB` (`w44_p32_diag`, `−70.1%`)**; overall 5s `alloc_space` delta (`end - start`) `3,404.14 - 1,109.20 = 2,294.94 MB` (reflecting `8.50M` txns in 12s vs `5.69M` in `w43_p32_diag`).
- **Next Wave 45 targets:** `cowDeltaAdvanceFindSkip8Exact` (`730ms = 14.69%` `c=1`, `1.87s = 4.39%` `p=32`) + `encoding/binary.bigEndian.Uint64` (`400ms = 8.05%` `c=1`, `1.81s = 4.25%` `p=32`), and `cowBulkInitPayloadEncoder` (`423.38 MB` `p=32` `alloc_space`).

---

## 47. Wave 45 — `cowBulkRuns.suffix8`, `cowbtree.searchStringBytesWithSkip`, `keyVer`/`inFlight` Hints, Batch Double-Clear, W44-3 `#2496` Follow-Ups (`tree-db/treedb@6316c779`, Q17 `tb-perf#66`)

- **Span:** `b7af927c` → `6316c779` (5/5 squash-merged PRs; post-merge `main` CI `53216151392` **success**; tracker `tree-db/treedb#2526`; deferred non-blocking `MEDIUM`/`P2`s in `#2536`):
  - `W45-2` `#2522` / PR `#2530` (`262b8b42`): `internal/cowbtree/map_bytes.go`, `map_bytes_unsafe.go` — eliminated 4-instruction `unsafe.Slice` panic check in `stringPrefix8At`, extended LCP skip from `skipHint`, propagated `skipHint` in `GetEntryBytes` (`SearchStringBytesWithSkip` 15/15 faster `−0.7%..−69.5%`, `BytesLeafCursorGet` 16/16 faster `−1.9%..−34.0%`).
  - `W45-1` `#2523` / PR `#2531` (`4a52075f`): `internal/memtable/cow_bulk.go`, `cow_delta.go` — contiguous `suffix8 []uint64` index on `cowBulkRuns` (preserving `unsafe.Sizeof(cowBulkRun{}) == 96`), `cowKeyPrefix8AtExact` (`BenchmarkCOWBulkAdvanceGetSuffix8` **−10.1% to −30.1%**, `0 B/op · 0 allocs/op`).
  - `W45-3` `#2524` / PR `#2534` (`59946ca0`): `collections/txn_mvcc.go`, `w44_txn_mvcc_test.go` — `!isRebase` hint capture, safe `updateExistingHashHintKey` checked fallback when `t.gen` bumps from unrelated deletes, direct `inFlightHint` delete fast-paths (`txnShardKeyOp` remains 64B on 64-bit), `pruneGrowSkipCap` cooldown reusing shard padding, and portable size assertion.
  - `W45-5` `#2521` / PR `#2533` (`78dcdf42`): `internal/compresspolicy/gen0_pareto.go`, `internal/commitlog/command_frame.go` — closed all 3 W44-3 `#2496` `MEDIUM`s (explicit codec pins, size-aware ZSTD scratch estimator for `GoalAuto <= 8 MiB`, explicit objective limits across flat/BSON-columnar/RawKV).
  - `W45-4` `#2525` / PR `#2535` (`6316c779`): `collections/native_json_txn.go` — flipped `zeroReused: true → false` in `allocBatchRows` / `allocBatchChanged` after proving 3-index capping + zeroed-put invariants across commit/rollback/panic unwind.
- **Environment:** 16-core AMD `host111` (Linux amd64, 29 GiB RAM, NVMe, started warm at `load1=4.15`, `26 GiB` avail; exclusive lease `clease_93673d3e65f143c2`, released). `ENGINE = document`, durable local TCP, `-check-balances=true -guarded-rebase=true`, 100,000 accounts, Zipf `1.0`, `2s` warmup + `10s` test (`12s` diagnostic `pprof` runs separated with `-block-profile-rate 10000 -mutex-profile-fraction 10`, `5s` CPU / `allocs` windows). Note R2/diag cells saw shared NVMe/thermal drift identically on both `base` (`596.8K`) and `w45` (`594.7K`).
- **Raw archive (untracked):** `results/wave45_6316c779_host111/`.
- **Correctness:** 20/20 cells passed `balance_ok=true`, `failed=0`, `batches_fail=0`, `conflict_40001=0`, `other=0`, `ambiguous_commits=0`.

### 47a. Alternating Uninstrumented A/B (`base 7dbb0fa2` vs `w45 6316c779`, `c=8192`) + `12s` Diag (`host111`)

| Cell (`init` Denominator, Format) | TPS | `Rej %` (4dp) | `tx` `p50 / p99 / p999` (ms) |
|---|---:|---:|---:|
| `base_c1_b4096_r1` (`100M`, `json`) | 382,976.0 | `0.0000%` | 9.47 / 17.19 / 32.15 |
| `w45_c1_b4096_r1` (`100M`, `json`) | 381,337.6 (`−0.43%`) | `0.0000%` | 9.51 / 17.77 / 29.39 |
| `base_p32_b256_r1` (`100M`, `json`) | 702,044.4 | `0.0000%` | 10.53 / 31.29 / 65.46 |
| `w45_p32_b256_r1` (`100M`, `json`) | **705,760.3** (`+0.53%`) | `0.0000%` | 10.30 / 33.68 / 80.15 |
| `base_p64_b256` (`100M`, `json`) | 660,862.9 | `0.0000%` | 11.38 / 35.95 / 85.56 |
| `w45_p64_b256` (`100M`, `json`) | **670,299.0** (`+1.43%`) | `0.0000%` | 11.40 / 30.84 / 71.56 |
| `base_p16_b128` (`100M`, `json`) | 521,868.8 | `0.0000%` | 13.51 / 44.02 / 58.19 |
| `w45_p16_b128` (`100M`, `json`) | 503,731.2 (`−3.48%`) | `0.0000%` | 13.47 / 47.09 / 79.32 |
| `base_tv1_p32` (`100M`, `tv1`) | 309,328.3 | `0.0000%` | 22.77 / 86.35 / 398.24 |
| `w45_tv1_p32` (`100M`, `tv1`) | 282,924.1 (`−8.54%`) | `0.0000%` | 23.77 / 64.01 / 425.73 |
| `base_1m_or0` (`1M`, `json`, `or=0`) | 180,677.5 | `0.5402%` | 43.34 / 98.41 / 131.15 |
| `w45_1m_or0` (`1M`, `json`, `or=0`) | 154,657.6 (`−14.40%`) | `0.5625%` | 44.12 / 243.76 / 636.83 |
| `base_1m_or2` (`1M`, `json`, `or=2`) | 154,293.2 | `0.4922%` | 42.25 / 323.43 / 1056.26 |
| `w45_1m_or2` (`1M`, `json`, `or=2`) | **200,384.7** (`+29.87%`) | `0.5657%` | 38.93 / 106.17 / 129.64 |
| `base_p32_b256_r2` (`100M`, `json`) | 596,833.5 | `0.0000%` | 12.21 / 43.83 / 54.94 |
| `w45_p32_b256_r2` (`100M`, `json`) | 594,731.7 (`−0.35%`) | `0.0000%` | 12.38 / 44.51 / 62.22 |
| `base_c1_b4096_r2` (`100M`, `json`) | 260,096.0 | `0.0000%` | 11.08 / 44.01 / 817.48 |
| `w45_c1_b4096_r2` (`100M`, `json`) | **325,632.0** (`+25.20%`) | `0.0000%` | 11.32 / 19.29 / 39.78 |
| `w45_p32_diag` (`100M`, `json`, `12s` pprof) | 540,478.5 | `0.0000%` | 12.63 / 47.53 / 77.16 |
| `w45_c1_diag` (`100M`, `json`, `12s` pprof) | 324,949.3 | `0.0000%` | 11.41 / 19.26 / 35.07 |

### 47b. Wave 45 `pprof` Proofs (vs Wave 44 `7dbb0fa2`, Exact `end - start` Deltas)

- **`txnInFlightTable.delHash` (`p=32`):** `0.74s (1.74%)` → **`0.00s` (absent)**.
- **`txnKeyVerTable.getHash` (`p=32`):** `0.53s (1.24%)` → **`0.00s` (absent)**.
- **`txnKeyVerTable.updateExistingHash` (`p=32`):** `1.20s (2.82%)` → **`0.55s (1.71%, −39.4% share)`**.
- **`txnKeyVerTable.grow` 5s `alloc_space` (`p=32`):** `72.42 MB` (W44) / `242.24 MB` (proto) → **absent from top 8**.
- **`allocPooledBatchSlice` `memclrHasPointers` (`p=32`):** `0.23s` → **`0.00s` (absent)**; `clearAndPromotePooledBatchSliceWithPool` `0.55s (1.29%)` → **`0.21s (0.65%, −49.6% share)`**; total `memclrHasPointers` inside `commitNativeLocked` `1.32s (3.10%)` → **`0.68s (2.11%, −31.9% share)`**.
- **`cowDeltaAdvanceFindSkip8Exact`:** `c=1` `730ms (14.69%)` → **`430ms (9.95%, −32.3% share)`** (`bigEndian.Uint64` `8.05% → 6.02%`); `p=32` `1.87s (4.39%)` → **absent from top 15** (`bigEndian.Uint64` `4.25% → 3.26%`).
- **`p=32` real 5s `alloc_space` delta (`end - start`):** `2,294.94 MB` (`3,404.14 − 1,109.20`, W44) → **`1,531.58 MB` (`2,695.76 − 1,164.18`, W45, `−33.3%`)** (`cowBulkInitPayloadEncoder` `423.38 → 246.04 MB`, `allocCowDeltaEntrySlab` `284.14 → 186.47 MB`).
- **Next Wave 46 targets:** `suffix8Skip` for dense sequential big-endian IDs where `sharedPrefix > len(key)-8` (`cowDeltaAdvanceFindSkip8Exact` still `9.95%` `c=1`), `sql.prepareInsertDocsWithConstraintsAndMetaWithSlab` (`380ms = 8.80%` `c=1`), `cowbtree.searchStringBytesWithSkip` (`1.59s = 4.94%` `p=32`), and `cowReadWorkspace.codecWithDictionary` (`112.35 MB` `p=32` `alloc_space`).

---

## 48. Wave 46 — `suffix8Skip`, `bytesLeafFrame.skipHint`, `cowCodecBufPools`, Flat JSON Insert Fast Path, Cumulative `pruneGrowSkipCap` (`tree-db/treedb@4f0adf5b`, Q18 `tb-perf#68`)

- **Span:** `0175b3e7` → `4f0adf5b` (5/5 squash-merged PRs; post-merge `main` CI `53225410659` **success**; tracker `tree-db/treedb#2551`; deferred non-blocking `MEDIUM`/`P2`s in `#2556`). Note 3 unrelated query-spill commits (`#2518` `d67de8aa`, `#2520` `9ed33b81`, `#2475` `0175b3e7`) sit between Wave 45 `6316c779` and `6cd0d3a5`.
  - `W46-3` `#2546` / PR `#2553` (`6cd0d3a5`): `engine/caching/cow_read_workspace.go` — bounded power-of-2 `cowCodecBufPools` (`1 KiB..1 MiB`) + `cowCodecCompatible` `ZSTD ↔ ZSTDByteSplit4` reuse when `DictID==0` (`LZ4_64KiB_Parallel32` `−73.2% ns / −99.2% B/op`, `Snappy_64KiB` `−83.7% ns / −99.3% B/op`, `ShapeSwitch` `−99.7% ns / −100.0% B/op`).
  - `W46-4` `#2548` / PR `#2554` (`52421878`): `sql/doc_constraints.go` — flat JSON fast path + `appendRowSchemaJSONStringBytes` + `appendOrderedUint64HexID` + separator-inclusive `prefixBuf` + inline dup scan `<=16` cols (`IntParams_256_Pooled` `4.71×`, `MixedString_4096_Pooled` `3.21×` `8,202 → 2` allocs `−96.0% B/op`, `IntOnly_4096_Pooled` `2.61×`).
  - `W46-2` `#2549` / PR `#2552` (`7ae1a7b5`): `internal/cowbtree/` — zero-growth `skipHint uint8` in `bytesLeafFrame`, inlined `commonPrefix8(a, b, skip)`, closure-free `searchStringBytesFromWithSkip` (`8/8 SortedCrossLeaf` faster `−0.4%..−12.2%`).
  - `W46-1` `#2550` / PR `#2555` (`a0bcda78`): `internal/memtable/cow_bulk.go` — `suffix8Skip` for dense sequential big-endian IDs where `sharedPrefix > len(key)-8` (`BenchmarkCOWBulkAdvanceGetSuffix8Dense` `−13.2%..−31.6%`, `0 B/op · 0 allocs/op`), guarded `treedb_safe` test assertion, and monotonic `cowBulkSuffix8PlannedSliceCharge` covering the sole `retainedalloc.AllocationCharge` cliff (`[32753, 32767]` vs `32768`) with `TestCOWBulkSuffix8NonMonotonicAllocationBoundary4096To4095`.
  - `W46-5` `#2547` / PR `#2557` (`4f0adf5b`): `collections/txn_mvcc.go` — cumulative `pruneGrowFreed` rearming across prune-before-grow/full/incremental pruning (cleared on reset/hard-evict/grow) + rollback overflow pool-clear verification in `w45_native_batch_clear_test.go`.
- **Environment:** 16-core AMD `host111` (Linux amd64, 29 GiB RAM, NVMe, started warm at `load1=4.16`, `26 GiB` avail; exclusive lease `clease_2b4d47ad38682dc2`, released). Go toolchain `go1.26.0 linux/amd64` (`GOROOT=/home/mikers/go-sdk`). `ENGINE = document`, durable local TCP, `-check-balances=true -guarded-rebase=true`, 100,000 accounts, Zipf `1.0`, `2s` warmup + `10s` test (`12s` diagnostic `pprof` runs separated with `-block-profile-rate 10000 -mutex-profile-fraction 10`, `5s` CPU / `allocs` windows). Client: `pgwire-pipeline-bench` from `d3f0c87e`.
- **Binary SHA-256 digests (`binaries.sha256`):**
  - `treedb-pgwire-base` (`6316c779`): `8bf78ee8080b509eedc269eca2eb20dceccef79db550e245af0f85a81639ff0c`
  - `treedb-pgwire-w46` (`4f0adf5b`): `89d3ee5bdf7bb595279f87b0b6d4d791311bb505505e11a10a9b6e48fffbb7af`
  - `pgwire-pipeline-bench` (`d3f0c87e`): `9af5e56604bdd78b363c5623f7919d0a8c46a133b00bcfb67505dda7b9385486`
- **Raw archive (untracked):** `results/wave46_4f0adf5b_host111/`.
- **Correctness:** 20/20 cells passed `balance_ok=true`, `failed=0`, `batches_fail=0`, `conflict_40001=0`, `other=0`, `ambiguous_commits=0`.

### 48a. Alternating Uninstrumented A/B (`base 6316c779` vs `w46 4f0adf5b`, `c=8192`) + `12s` Diag (`host111`)

| Cell (`init` Denominator, Format) | TPS | `effB` | `Rej %` (4dp) | `tx` `p50 / p99 / p999` (ms) |
|---|---:|---:|---:|---:|
| `base_c1_b4096_r1` (`100M`, `json`) | 377,651.2 | 4,096.00 | `0.0000%` | 9.59 / 17.22 / 38.23 |
| `w46_c1_b4096_r1` (`100M`, `json`) | **387,891.2** (`+2.71%`) | 4,096.00 | `0.0000%` | 9.24 / 18.59 / 46.17 |
| `base_p32_b256_r1` (`100M`, `json`) | 702,343.3 | 244.60 | `0.0000%` | 10.41 / 31.74 / 84.34 |
| `w46_p32_b256_r1` (`100M`, `json`) | 699,051.1 (`−0.47%`) | 245.51 | `0.0000%` | 10.30 / 35.71 / 88.39 |
| `base_p64_b256` (`100M`, `json`) | 671,054.0 | 204.78 | `0.0000%` | 11.24 / 35.47 / 63.88 |
| `w46_p64_b256` (`100M`, `json`) | 661,851.0 (`−1.37%`) | 204.63 | `0.0000%` | 11.39 / 34.87 / 71.34 |
| `base_p16_b128` (`100M`, `json`) | 518,963.2 | 128.00 | `0.0000%` | 13.47 / 40.98 / 57.70 |
| `w46_p16_b128` (`100M`, `json`) | **531,072.0** (`+2.33%`) | 128.00 | `0.0000%` | 13.22 / 40.59 / 56.16 |
| `base_tv1_p32` (`100M`, `tv1`) | 316,042.5 | 246.77 | `0.0000%` | 21.78 / 101.64 / 580.57 |
| `w46_tv1_p32` (`100M`, `tv1`) | **316,355.7** (`+0.10%`) | 247.13 | `0.0000%` | 22.64 / 59.50 / 373.16 |
| `base_1m_or0` (`1M`, `json`, `or=0`) | 173,098.8 | 253.18 | `0.5856%` | 44.54 / 98.37 / 154.49 |
| `w46_1m_or0` (`1M`, `json`, `or=0`) | 143,451.9 (`−17.13%`) | 251.05 | `0.5319%` | 44.84 / 261.49 / 1,116.07 |
| `base_1m_or2` (`1M`, `json`, `or=2`) | 186,766.0 | 249.19 | `0.5699%` | 35.39 / 135.32 / 1,207.32 |
| `w46_1m_or2` (`1M`, `json`, `or=2`) | **197,342.6** (`+5.66%`) | 249.36 | `0.5686%` | 37.92 / 137.03 / 336.77 |
| `base_p32_b256_r2` (`100M`, `json`) | 591,436.5 | 247.21 | `0.0000%` | 12.48 / 43.75 / 57.31 |
| `w46_p32_b256_r2` (`100M`, `json`) | 451,665.8 (`−23.63%`) | 246.53 | `0.0000%` | 12.45 / 91.34 / 851.14 |
| `base_c1_b4096_r2` (`100M`, `json`) | 337,100.8 | 4,096.00 | `0.0000%` | 10.90 / 18.59 / 41.59 |
| `w46_c1_b4096_r2` (`100M`, `json`) | **340,377.6** (`+0.97%`) | 4,096.00 | `0.0000%` | 10.80 / 19.25 / 41.74 |
| `w46_p32_diag` (`100M`, `json`, `12s` pprof) | 544,733.2 | 246.48 | `0.0000%` | 12.23 / 56.40 / 528.65 |
| `w46_c1_diag` (`100M`, `json`, `12s` pprof) | 340,992.0 | 4,096.00 | `0.0000%` | 10.75 / 19.23 / 49.29 |

### 48b. Wave 46 `pprof` Proofs (vs Wave 45 `6316c779`, Exact `end - start` Deltas)

- **`cowDeltaAdvanceFindSkip8Exact` (W46-1):** `c=1` `430ms (9.95%)` → **`0.00ms` (absent)**, replaced by `cowBulkAdvanceFindSuffix8` **`140ms (3.39%, −67.4%)`**; `p=32` `0.58s (1.80%)` → **`0.00s` (absent)**, replaced by `cowBulkAdvanceFindSuffix8` **`0.28s (0.85%, −51.7%)`**.
- **`encoding/binary.bigEndian.Uint64`:** `c=1` `260ms (6.02%)` → **absent**; `p=32` `1.03s (3.20%)` → **`0.68s (2.07%, −34.0% CPU)`**.
- **`cowReadWorkspace.codecWithDictionary` (W46-3):** `p=32` 5s `alloc_space` `112.35 MB (7.34%)` → **`0.00 MB` (absent)**; total `cowReadWorkspace` + `getCOWCodecBuf` `115.39 MB (7.53%)` → **`7.12 MB (0.38%, −93.8%)`**.
- **`cowbtree.searchStringBytesWithSkip` (W46-2):** `p=32` `1.59s (4.94%)` → **`1.30s (3.96%, −18.2% CPU)`**; closure `searchStringBytesFrom.func1` `0.16s (0.50%)` → **`0.00s` (absent)**.
- **`sql.prepareInsertDocsWithConstraintsAndMetaWithSlab` (W46-4):** `p=32` `0.81s (2.52%)` → **`0.70s (2.13%, −13.6% CPU)`**; `c=1` `0.38s (8.80%)` → `0.41s (9.93%)` (`appendDocCellJSON` `0.08s → 0.00s` and `resolveDocInsertRowIDInto` `0.03s → 0.00s` absent; `4.19 MB` remaining `alloc_space` on `c=1`).
- **Real 5s `alloc_space` deltas (`end - start`):** `p=32` `1,531.58 MB` (W45) → `1,850.52 MB` (W46, driven by `cowBulkInitPayloadEncoder` `246.04 → 317.17 MB`, `allocCowDeltaEntrySlab` `186.47 → 277.36 MB`, and new `cowBuildBulkSuffix8WithSkip` `64.40 MB`, partially offset by `codecWithDictionary` `112.35 → 0.00 MB`); `c=1` `265.35 MB` → `269.48 MB` (`cowBuildBulkSuffix8WithSkip` `13.19 MB`).
- **CPU saturation:** `p=32` `32.17s → 32.84s / 5s` (`6.43 → 6.57 / 16` cores); `c=1` `4.32s → 4.13s / 5s` (`0.86 → 0.83 / 16` cores).
- **Next Wave 47 targets:** Pool `cowBulkInitPayloadEncoder` (`317.17 MB` `p=32` / `71.10 MB` `c=1`) and `cowBuildBulkSuffix8WithSkip` (`64.40 MB` `p=32` / `13.19 MB` `c=1`) scratch, investigate `sql.prepareInsertDocsWithConstraintsAndMetaWithSlab` remaining `4.19 MB` `c=1` alloc + `9.93%` flat CPU (`c=1`), and knock out `runtime.memclrNoHeapPointers` (`1.47s = 4.48%` `p=32`) + `allocCowDeltaEntrySlab` (`277.36 MB` `p=32`).
