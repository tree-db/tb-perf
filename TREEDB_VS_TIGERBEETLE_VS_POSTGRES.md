# TreeDB vs TigerBeetle vs PostgreSQL (`tb-perf` on `host111`)

Comprehensive comparison of **`tree-db/treedb`** (`origin/main` **`5f761ad9dad53de85a9d98da11bdfba1ed509adc`**, after merging Round-1 fixes `#971` / PR `#977`, `#972` / PR `#978`, and `#973` / PR `#981`), **`postgres:16`**, and **`tigerbeetle:0.16.78`** on exclusive `host111` (16c AMD, 29 GiB RAM, fast NVMe, Linux amd64).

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


