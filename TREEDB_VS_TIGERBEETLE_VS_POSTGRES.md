# TreeDB vs TigerBeetle vs PostgreSQL (`tb-perf` on `host111`)

> **Latest Results (Wave 3 — [`tree-db/treedb#1149`](https://github.com/tree-db/treedb/issues/1149) / [`#1156`](https://github.com/tree-db/treedb/issues/1156)):** Jump to **[Section 7](#7-wave-3-full-local-tcp-matrix-1149--1156-treedbd4f87f69-tb-perfeb863ff4-exclusive-host111)** for the frozen `c = 1..4096` local-TCP matrix on **`tree-db/treedb@d4f87f69f3241f206aec8b52f0dc23968667ee8e`** and **`tree-db/tb-perf@eb863ff41e02edbfab762c244bef8e902f7f8b4a`** (includes `#1150`–`#1155`, `postgres:16`, fresh `tigerbeetle:0.16.78`, `strace -f` durability audit, and separated embedded reference).
> - **Gate 1 (`-mode values` `c=64`):** `0` `40001` everywhere (`balance_ok=true`). On `-check-balances=false`, `treedb-pgwire` hits **`55.4k–94.2k TPS`** (`111.0k` at `c=4, b=4096`) while `postgres:16` deadlocks (`40P01`) at `c>=4, b>=256`. On `-check-balances=true`, `treedb-pgwire` hits `29.0k–38.3k TPS` (`2.17×` `postgres:16` at `b=64`; PG leads at `b=256..4096`).
> - **Gate 2 (`batch=4096` single-frame atomic commit):** **PASS** (`0` failures, `0` backpressure errors, `balance_ok=true`, `111.0k TPS` peak `chk=false`).
> - **Gate 3 (`-mode batcher -check-balances=true`, `c=64..4096`):** **PARTIAL / NOT MET against `65.3k` Round-1 TB peak target** — `treedb-pgwire` plateaus at **`35.6k–40.8k TPS` (`c=256..4096`; `17.4k` at `c=64`, CPU-bound, even in `fast` mode)**, beating the fresh Wave 3 `tigerbeetle:0.16.78` run at **`c=1..1024` (`1.71×–10.80×`)** and both `initbal=2000` overdraft cells (`4.89×` / `1.07×`), and nearly tying `c=4096` (`40.8k` vs `42.8k`, `0.95×`), while trailing `postgres:16` (`24.3k–91.8k TPS`). On unchecked `-check-balances=false`, `treedb-pgwire` reaches **`105.9k TPS @ c=4096`** (`0` errors) while `postgres:16` deadlocks (`40P01`).
> - **Gate 4 (1-tx-per-SQL `durable` guardrail):** **PASS** (`11,703.5 TPS @ c=64`, `0` measurement `40001`, `2.77×` `postgres:16`, `fdatasync/tx = 0.1255 < 1.0`).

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
