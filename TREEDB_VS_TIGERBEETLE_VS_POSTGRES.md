# TreeDB vs TigerBeetle vs PostgreSQL (`tb-perf` on `host111`)

Latest durable transfer benchmark comparing `treedb-pgwire`, `postgres:16`, and `tigerbeetle:0.16.78` over local TCP loopback on `host111` (`tree-db/treedb@c2fb9234`, `tree-db/tb-perf@a6134f92`). For the full Wave 1–27 archive, see [`docs/history/WAVE_LOG.md`](docs/history/WAVE_LOG.md) and [`docs/history/PIPELINED_DURABLE_BENCH.md`](docs/history/PIPELINED_DURABLE_BENCH.md).

## Summary

Over local TCP with durability (`fsync`) and balance checks enabled, `treedb-pgwire` reaches **120,096.6 TPS** in the client-batched pool workload (`p4, b1024, c=4096`) and **127,385.6 TPS** in the single-connection SQL `VALUES` batch workload (`c=1, b=4096`). Both clear `tigerbeetle:0.16.78` (fresh **64,170.6 TPS**, Round-1 peak **65,282.3 TPS**) and `postgres:16` at concurrency 4096 (**74,728.0 TPS**).

| Workload (Durable Local TCP, Balance Checks On) | `treedb-pgwire` | `postgres:16` | `tigerbeetle:0.16.78` | `treedb` vs PG16 / TB |
|---|---:|---:|---:|---|
| Client batcher `p4, b1024, c=1024` | **100,615.3 TPS** (`p99 17.21 ms`) | 90,686.1 TPS (`p99 31.26 ms`) | — | **1.11×** PG16 |
| Client batcher `p4, b1024, c=4096` | **120,096.6 TPS** (`p99 55.50 ms`) | 74,728.0 TPS (`p99 68.03 ms`) | 64,170.6 TPS (`p99 289.78 ms`) | **1.61×** PG16 / **1.87×** fresh TB (`1.84×` R1 peak) |
| SQL `VALUES` `c=1, b=4096` | 127,385.6 TPS (`p99 48.65 ms`) | **131,891.2 TPS** (`p99 47.54 ms`) | — | 0.97× PG16 / **1.99×** fresh TB |
| SQL `VALUES` `c=64, b=4096` | **121,651.2 TPS** (`p99 2,222.78 ms`) | 34,816.0 TPS (`p99 8,151.54 ms`) | — | **3.49×** PG16 |

## Test Setup & Caveats

- **Hardware:** `host111` (16-core AMD, 29 GiB RAM, NVMe, Linux amd64), run under exclusive compute leases (`results/wave27_1845/`, 94/94 valid JSON files, untracked).
- **Workload:** 100,000 accounts with `initial_balance = 1,000,000` (expected sum `100,000,000,000`), Zipfian exponent `1.0`, transfer amount `1..1,000`.
- **Headline comparison:** All three engines run as standalone server processes over local TCP loopback. `treedb-pgwire` and `postgres:16` (`synchronous_commit=on`) share the exact same Go `pgwire-pipeline-bench` client and SQL; `tigerbeetle:0.16.78` uses the native `tb-perf` Rust coordinator with wiped data volumes before every run.
- **Durability:** TigerBeetle only supports durable mode (`O_DIRECT`, `io_uring`, VSR); non-durable tiers (`fast`, `relaxed`) apply only to TreeDB and PostgreSQL.
- **Correctness check:** `pgwire-bench` and `pgwire-pipeline-bench` verify aggregate balance conservation (`SUM(balance) == 100,000,000,000`), not per-account delta replay. Every run reported below passed balance verification with `0` failed transfers, `0` SQLSTATE `40001` conflicts, and `0` ambiguous commits (TigerBeetle reports `failed=0`, `dropped=0`).
- **Rejection denominator:** `Rejected %` is `Rejected / (Completed + Rejected)`, rounded to two decimal places in tables with exact four-decimal values noted beneath each table. Under Zipf `1.0`, rejections occur when hot account `#1` hits insufficient balance (and in `treedb-tbperf`, `samplePair` resamples only `dst` on `dst == src`, introducing a mild debit bias).
- **Frozen sources:** `tree-db/treedb@c2fb92342c6c195a059e2e3d75d9ae4054556dbc`, `tree-db/tb-perf@a6134f92abdef9298df204e27e3615b4a473f411`. Binary SHA-256 digests (`results/wave27_1845/binaries.sha256`):
  - `treedb-pgwire`: `d7e18f37dc2c70faed6f3796fecdf2ad30927b1ec5f3aaa08dcc46edcd4b591b`
  - `treedb-pgwire-pprof`: `cd4d344797f4c793ebffddd0cdb00682a40ad55c698c9aa261d441bdff5b6719`
  - `pgwire-bench`: `81c273afb5f8d0e627a39b9b5e5be50f84c14e5b7a636214e4980c828c79059c`
  - `pgwire-pipeline-bench`: `dffea474c43ed112ccbc622300909b9700b2d589b4bb76c713f0d45b06337752`
  - `treedb-tbperf`: `43b0f01fd5690c724e0e8114aac5b8a5a9d3d17c2438824474fe4cefc637a667`

## Local-TCP Sweeps

All latencies are end-to-end milliseconds (`p50 / p99 / p999`). `effB` is the measured average transfers per SQL batch (pool size `p`, max batch `b`, concurrency `c`).

### Client Batcher (`-mode batcher -check-balances=true`, Durable)

| Engine & Config | `c` | TPS | `effB` | Completed | Rejected | Rej % | p50 / p99 / p999 (ms) |
|---|---:|---:|---:|---:|---:|---:|---:|
| `treedb-pgwire` `p4, b1024` | 1 | 488.3 | 1.0 | 4,883 | 0 | 0.00% | 2.02 / 2.33 / 7.59 |
| `treedb-pgwire` `p4, b1024` | 4 | 1,885.2 | 4.0 | 18,852 | 0 | 0.00% | 2.09 / 2.49 / 6.01 |
| `treedb-pgwire` `p4, b1024` | 16 | 6,876.8 | 16.0 | 68,768 | 0 | 0.00% | 2.28 / 2.82 / 6.52 |
| `treedb-pgwire` `p4, b1024` | 64 | 22,176.1 | 62.8 | 221,270 | 491 | 0.22% | 2.79 / 3.72 / 10.70 |
| `treedb-pgwire` `p4, b1024` | 256 | 62,344.3 | 128.8 | 620,377 | 3,066 | 0.49% | 4.12 / 6.61 / 15.07 |
| `treedb-pgwire` `p4, b1024` | 1024 | 100,615.3 | 255.9 | 1,001,103 | 5,050 | 0.50% | 9.96 / 17.21 / 36.59 |
| `treedb-pgwire` `p4, b1024` | 4096 | **120,096.6** | 1,020.4 | 1,194,512 | 6,454 | 0.54% | 33.38 / 55.50 / 56.88 |
| `treedb-pgwire` `p1, b1024` | 1024 | 114,854.7 | 915.9 | 1,142,007 | 6,540 | 0.57% | 8.36 / 16.96 / 31.18 |
| `treedb-pgwire` `p4, b256` | 1024 | 104,753.2 | 255.4 | 1,042,018 | 5,514 | 0.53% | 9.59 / 13.63 / 27.06 |
| `treedb-pgwire` `p4, b256, init=2k` | 1024 | 111,916.9 | 255.4 | 970,366 | 148,803 | 13.30% | 8.95 / 15.36 / 25.60 |
| `treedb-pgwire` `p4, b4096` | 4096 | 114,132.2 | 1,021.8 | 1,134,951 | 6,371 | 0.56% | 35.37 / 55.95 / 57.86 |
| `postgres:16` `p4, b1024` | 1024 | 90,686.1 | 255.8 | 901,857 | 5,004 | 0.55% | 9.00 / 31.26 / 48.72 |
| `postgres:16` `p4, b1024` | 4096 | 74,728.0 | 1,008.5 | 743,829 | 3,451 | 0.46% | 54.12 / 68.03 / 81.46 |
| `postgres:16` `p4, b4096` | 4096 | 78,136.5 | 1,016.1 | 777,110 | 4,255 | 0.54% | 53.63 / 69.75 / 84.38 |
| `tigerbeetle:0.16.78` *(fresh)* | 4096 | 64,170.6 | — | 638,070 | 3,636 | 0.57% | 18.38 / 289.78 / 298.98 |

> Exact 4dp `Rejected %`: `treedb` `p4, b1024` `c=1..16` `0.0000%`, `c=64` `0.2214%`, `c=256` `0.4918%`, `c=1024` `0.5019%`, `c=4096` `0.5374%`; `p1, b1024 c=1024` `0.5694%`; `p4, b256 c=1024` `0.5264%`; `init=2k c=1024` `13.2958%`; `p4, b4096 c=4096` `0.5582%`; `postgres:16` `c=1024` `0.5518%`, `c=4096` `0.4618%`, `b4096 c=4096` `0.5446%`; `tigerbeetle` `c=4096` `0.5666%` (from `results/wave27_1845/stage2_tb/tb_c4096/run_20261228_113742/results.json`). Every row had `0` failed, `0` `40001`, and `0` ambiguous commits.

### SQL `VALUES` Batching (`-mode values -check-balances=true`, Durable & Fast)

| Engine & Tier | `c` | `b` | TPS | Completed | Rejected | Rej % | p50 / p99 / p999 (ms) |
|---|---:|---:|---:|---:|---:|---:|---:|
| `treedb-pgwire` durable | 1 | 256 | 82,457.6 | 820,523 | 4,053 | 0.49% | 2.94 / 4.16 / 17.65 |
| `treedb-pgwire` durable | 1 | 1024 | 117,452.8 | 1,168,197 | 6,331 | 0.54% | 8.26 / 11.73 / 29.47 |
| `treedb-pgwire` durable | 1 | 4096 | **127,385.6** | 1,266,838 | 7,018 | 0.55% | 30.74 / 48.65 / 53.05 |
| `treedb-pgwire` durable | 4 | 1024 | 121,958.4 | 1,212,817 | 6,767 | 0.55% | 32.83 / 54.37 / 65.88 |
| `treedb-pgwire` durable | 4 | 4096 | 125,747.2 | 1,249,879 | 7,593 | 0.60% | 128.30 / 153.08 / 161.08 |
| `treedb-pgwire` durable | 16 | 1024 | 120,012.8 | 1,192,682 | 7,446 | 0.62% | 134.77 / 160.37 / 162.03 |
| `treedb-pgwire` durable | 16 | 4096 | 123,699.2 | 1,229,363 | 7,629 | 0.62% | 525.14 / 572.64 / 575.12 |
| `treedb-pgwire` durable | 64 | 1024 | 116,633.6 | 1,160,529 | 5,807 | 0.50% | 557.17 / 586.48 / 597.23 |
| `treedb-pgwire` durable | 64 | 4096 | 121,651.2 | 1,209,941 | 6,571 | 0.54% | 2,146.24 / 2,222.78 / 2,224.35 |
| `treedb-pgwire` fast *(ref)* | 1 | 1024 | 117,555.2 | 1,168,998 | 6,554 | 0.56% | 8.18 / 13.23 / 26.95 |
| `postgres:16` durable | 1 | 1024 | 84,377.6 | 839,265 | 4,511 | 0.53% | 11.61 / 25.37 / 27.11 |
| `postgres:16` durable | 1 | 4096 | 131,891.2 | 1,312,130 | 6,782 | 0.51% | 29.13 / 47.54 / 59.84 |
| `postgres:16` durable | 64 | 1024 | 40,857.6 | 407,058 | 1,518 | 0.37% | 1,679.32 / 1,822.19 / 2,130.76 |
| `postgres:16` durable | 64 | 4096 | 34,816.0 | 346,981 | 1,179 | 0.34% | 5,863.67 / 8,151.54 / 8,151.54 |

> Exact 4dp `Rejected %`: `treedb` durable `(1,256)` `0.4915%`, `(1,1024)` `0.5390%`, `(1,4096)` `0.5509%`, `(4,1024)` `0.5549%`, `(4,4096)` `0.6038%`, `(16,1024)` `0.6204%`, `(16,4096)` `0.6167%`, `(64,1024)` `0.4979%`, `(64,4096)` `0.5402%`; fast `(1,1024)` `0.5575%`; `postgres:16` `(1,1024)` `0.5346%`, `(1,4096)` `0.5142%`, `(64,1024)` `0.3715%`, `(64,4096)` `0.3386%`.

### Single-Transfer Transactions (`pgwire-bench`, 1-tx-per-SQL)

| Tier & Workload | `c` | TPS | Completed | Rejected | Rej % | p50 / p99 / p999 (ms) |
|---|---:|---:|---:|---:|---:|---:|
| `treedb-pgwire` durable | 1 | 1,098.9 | 8,791 | 0 | 0.00% | 0.89 / 1.15 / 3.88 |
| `treedb-pgwire` durable | 4 | 2,234.0 | 17,872 | 0 | 0.00% | 1.76 / 4.05 / 17.01 |
| `treedb-pgwire` durable | 16 | 8,662.6 | 69,301 | 0 | 0.00% | 1.81 / 4.38 / 17.11 |
| `treedb-pgwire` durable | 64 | 26,975.4 | 215,790 | 13 | 0.01% | 1.87 / 7.86 / 19.70 |
| `treedb-pgwire` durable | 256 | **27,747.9** | 221,817 | 166 | 0.07% | 6.40 / 54.31 / 62.35 |
| `treedb-pgwire` durable | 512 | 26,107.6 | 208,861 | 0 | 0.00% | 6.90 / 101.66 / 133.03 |
| `treedb-pgwire` durable `init=2k` | 64 | 12,210.5 | 89,460 | 8,224 | 8.42% | 4.42 / 7.75 / 21.31 |
| `treedb-pgwire` fast *(ref)* | 1 | 8,774.6 | 70,197 | 0 | 0.00% | 0.11 / 0.20 / 0.35 |
| `treedb-pgwire` fast *(ref)* | 16 | **33,294.0** | 265,862 | 490 | 0.18% | 0.21 / 2.29 / 3.65 |
| `treedb-pgwire` fast *(ref)* | 64 | 32,405.8 | 259,063 | 183 | 0.07% | 0.21 / 12.97 / 19.23 |
| `treedb-pgwire` fast *(ref)* | 512 | 27,158.2 | 217,266 | 0 | 0.00% | 0.21 / 127.95 / 134.20 |

> Exact 4dp `Rejected %` (computed from `completed` and `rejected`): durable `c=1..16, c=512` `0.0000%`, `c=64` `0.0060%`, `c=256` `0.0748%`, `init=2k c=64` `8.4190%`; fast `c=1, c=512` `0.0000%`, `c=16` `0.1840%`, `c=64` `0.0706%`. For reference, the last `postgres:16` 1-tx durable `c=64` run on `host111` (Wave 3) measured 4,225.9 TPS.

### Unchecked Upper Bounds (`-check-balances=false`, Not Apples-to-Apples)

> These rows skip per-transfer balance sufficiency checks and represent storage/protocol upper bounds only. **TigerBeetle always checks balances**; do not compare these numbers directly against TigerBeetle.

| Mode & Config (`treedb-pgwire` durable) | TPS | Completed | p50 / p99 / p999 (ms) |
|---|---:|---:|---:|
| `values` `c=4, b=1024` | **224,768.0** | 2,247,680 | 17.40 / 37.87 / 39.79 |
| `values` `c=4, b=4096` | 217,907.2 | 2,179,072 | 72.44 / 94.34 / 96.03 |
| `batcher` `p4, b1024, c=4096` | 219,507.9 | 2,195,079 | 17.90 / 40.05 / 42.67 |
| `batcher` `p4, b1024, c=1024` | 183,882.6 | 1,838,826 | 5.27 / 10.18 / 27.64 |

## Durability Audit (`strace -f`)

Each `strace -f` run traces the live `treedb-pgwire` server process for a 6-second measured window (2-second warmup) to verify real `fdatasync` / `fsync` group-commit coalescing on durable mode.

| Workload | TPS | Completed / Rejected | `fdatasync` (avg µs) | `fsync` | `fdatasync/op` (Completed / Total) | Coalescing Factor |
|---|---:|---|---:|---:|---:|---:|
| `1-tx` durable `c=64` | 19,698.0 | 118,188 / 0 (`0.0000%`) | 7,238 (`984 µs`) | 59 | `0.0612` / `0.0612` | **16.3×** comp / **16.3×** total |
| `batcher` durable `c=1024` | 102,083.2 | 609,836 / 2,663 (`0.4348%`) | 3,637 (`29 µs`) | 39 | `0.0060` / `0.0059` | **167.7×** comp / **168.4×** total |

## Optimization Progression

Selected milestones from Round-1 baseline through Wave 27 on `host111` (except `#1019` on `host171`). Full per-wave tables and PR lists live in [`docs/history/WAVE_LOG.md`](docs/history/WAVE_LOG.md).

| Milestone (`treedb` SHA) | Key Change | `batcher` `c=4096` | `values` `c=1, b=4096` | `1-tx` `c=64` |
|---|---|---:|---:|---:|
| Baseline (`21869ef`) | Pre-optimization (15%–37% failed)* | — | — | 245.5 |
| Round 1 (`5f761ad9`) | Sharded `BIGSERIAL`, group commit, `FOR UPDATE` refresh | — | — | 1,902.6 mean |
| Round 4 (`8892a6fd`) | Active-`minStartSeq` pruning, lock-free `COWBudget` | — | — | 3,219.5 |
| `#1019` (`25dbdf04`, `host171`) | General MVCC Early Lock Release (ELR) | — | — | 7,625.4 mean |
| Wave 3 (`d4f87f69`) | Pessimistic row locks, delta rebase, `CompositeMutationV1` | 40,787.4 | 37,683.2 | 11,703.5 |
| Wave 8 (`6a11f34d`) | FIFO `txnRowLockTable` wakeups (`p999` `-128.65×`) | 105,712.8 | 121,651.2 | 18,706.4 |
| Wave 14 (`fbec23b1`) | Native SQL batching & WAL path trims | 112,054.7 | 123,289.6 | 26,932.5 |
| Wave 17 (`65f08dd6`) | Zero-copy native publication & borrowed materializers | 112,801.1 | 124,108.8 | 27,172.5 |
| Wave 21 (`dd583b81`) | COW memtable & commit-path allocation cuts | 117,566.9 | 125,337.6 | 27,187.9 |
| Wave 24 (`844ce4fc`) | Batcher & MVCC hot-path refinements | 117,708.5 | 126,976.0 | 27,036.1 |
| Wave 26 (`f72716f7`) | Pre-Wave-27 baseline | 120,190.3 | 126,566.4 | 27,122.4 |
| **Wave 27 (`c2fb9234`)** | Pooled `*cowNativeOwner`, prefix-skip search, inline lock/custody | **120,096.6** | **127,385.6** | **26,975.4** |

*\*Pre-PR baseline `pgwire-bench` did not segment `conflict_40001` from other errors.*

## Separate Reference: Embedded `treedb-tbperf` (In-Process, No TCP)

Measured directly in-process via `treedb-tbperf` on `host111` (`c=4..4096`, `batch_max=8190` for batched modes). **Not apples-to-apples with TCP client/server numbers above.**

| Mode | `c` | TPS | Completed | Rejected | Rej % | p50 / p99 / p999 (ms) | Avg Batch | Disk (MB) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| `durable_single` | 4 | 2,593.1 | 20,745 | 0 | 0.00% | 1.46 / 4.35 / 9.37 | 0.0 | 54.9 |
| `durable_single` | 64 | 4,351.5 | 34,812 | 0 | 0.00% | 1.47 / 92.72 / 101.20 | 0.0 | 122.0 |
| `durable_single` | 512 | 4,329.0 | 34,632 | 0 | 0.00% | 1.47 / 774.75 / 794.13 | 0.0 | 122.0 |
| `durable_single` | 4096 | 3,414.1 | 27,313 | 0 | 0.00% | 1.62 / 8,694.80 / 8,760.06 | 0.0 | 63.3 |
| `durable_batched` | 4 | 2,739.1 | 21,913 | 0 | 0.00% | 1.45 / 1.54 / 4.70 | 2.0 | 12.9 |
| `durable_batched` | 64 | 41,035.0 | 327,959 | 321 | 0.10% | 1.55 / 1.82 / 9.49 | 32.6 | 134.7 |
| `durable_batched` | 512 | 321,384.8 | 2,556,592 | 14,486 | 0.56% | 1.52 / 2.97 / 4.75 | 501.3 | 67.7 |
| `durable_batched` | 4096 | **667,996.6** | 5,308,106 | 35,867 | 0.67% | 5.78 / 12.95 / 19.75 | 4,060.8 | 223.5 |
| `relaxed_batched` | 4 | 82,023.2 | 653,490 | 2,696 | 0.41% | 0.06 / 0.09 / 0.16 | 1.5 | 395.3 |
| `relaxed_batched` | 64 | 490,713.5 | 3,899,389 | 26,319 | 0.67% | 0.13 / 0.19 / 1.22 | 34.7 | 797.4 |
| `relaxed_batched` | 512 | 797,339.2 | 6,335,539 | 43,175 | 0.68% | 0.60 / 1.21 / 5.97 | 419.1 | 419.7 |
| `relaxed_batched` | 4096 | **1,033,902.4** | 8,209,596 | 61,623 | 0.75% | 3.69 / 8.75 / 15.80 | 2,996.8 | 282.7 |

> Exact 4dp `Rejected %`: `durable_single` `c=4..4096` `0.0000%`; `durable_batched` `c=4` `0.0000%`, `c=64` `0.0978%`, `c=512` `0.5634%`, `c=4096` `0.6712%`; `relaxed_batched` `c=4` `0.4109%`, `c=64` `0.6704%`, `c=512` `0.6769%`, `c=4096` `0.7450%`. IEEE-754 half-to-even rounding applies to TPS (`1,033,902.375 → 1,033,902.4`).

<details>
<summary><strong>Wave 27 <code>pprof</code> &amp; <code>semantic_pending</code> Diagnostics (<code>P1</code>–<code>P4</code>, vs Wave 26)</strong></summary>

Merged Wave 27 PRs in `tree-db/treedb`: `#1850` (pooled `*cowNativeOwner` + `semantic_*` counters, `e5b01ba9`), `#1851` (prefix-compare + bounded 8B LCP skip in `cowbtree.searchStringBytes`, `18d99435`), and `#1852` (inline `[4]*Transaction` row lock holders + `[2]` `nativeMutationCustody`, `c2fb9234`).

| Profile | TPS (W26 → W27) | `alloc_space` (MiB) | `KiB/op` | `alloc_objects` | Mutex Total (`-unit=ns`) | `gcBgMarkWorker` `cum%` |
|---|---|---:|---:|---:|---:|---:|
| `P1` (`values c=1, b=1024, chk=true`) | 115,712.0 → 115,916.8 (+0.18%) | 546.06 → 795.28* | 0.48 → 0.70 | 145,473 → 343,328* | 4,963,147 → 8,686,672 ns | 1.97% → 4.79% |
| `P2` (`batcher p4, b1024, c=1024, chk=true`) | 100,644.5 → 99,418.4 (-1.22%) | 800.77 → 808.20 | 0.81 → 0.83 | 498,424 → 480,033 (-3.69%) | 4,673,456 → 5,233,899 ns | 2.66% → 4.05% |
| `P3` (`values c=4, b=4096, chk=false`) | 217,497.6 → 220,774.4 (+1.51%) | 894.68 → 882.65 | 0.42 → 0.41 | 177,906 → 169,250 (-4.87%) | 20,545,033 → 21,811,556 ns | 2.09% → 1.58% |
| `P4` (`1-tx-per-SQL c=64`) | 27,300.7 → 26,964.3 (-1.23%) | 841.10 → 829.58 | 3.15 → 3.15 | 2,690,870 → 2,298,277 (-14.59%) | 1,811,030,999 → 1,703,635,472 ns (-5.93%) | 1.21% → 1.53% |

*\*`P1` allocation jump tracks COW rollover timing at capture (`allocCowDeltaEntrySlab` `91.21 → 137.90 MiB`, `cowBulkInitPayloadEncoder` `65.64 → 101.43 MiB`, neither modified in Wave 27).*

**Target symbol deltas:** `cmpbody` fell across all four profiles (`P1` `0.34s → 0.23s` `-32.4%`, `P2` `0.57s → 0.28s` `-50.9%`, `P3` `0.66s → 0.50s` `-24.2%`, `P4` `0.55s → 0.27s` `-50.9%`); `searchStringBytes` cum shifted `P1` `0.12s → 0.17s`, `P2` `0.44s → 0.28s` (`-36.4%`), `P3` `0.11s → 0.19s`, `P4` `0.37s → 0.32s` (`-13.5%`). In `P4`, `SetNativeSemanticPublication` dropped `154,032 → 38,732` (`-74.85%`), `newNativeMutationCustody` `147,463 → 21,433` (`-85.47%`), and `collectBlockersLocked` `131,073 → 0` (`-100.00%`).

**`semantic_pending` audit (new `#1850` counters):**

| Profile | `semantic_enqueued_total` | `semantic_completed_total` | `semantic_pending` | `semantic_failed` | `external_leases` | `external_bytes` (MiB) | `logical_seq - history_floor` | `active_cuts` |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| `P1` | 3,956 | 3,956 | 0 | 0 | 641 | 598.20 | 37 (`2,057 - 2,020`) | 1 |
| `P2` | 10,485 | 10,485 | 0 | 0 | 2,718 | 604.30 | 116 (`5,650 - 5,534`) | 1 |
| `P3` | 3,105 | 3,105 | 0 | 0 | 625 | 597.64 | 13 (`1,616 - 1,603`) | 1 |
| `P4` | 475,089 | 475,089 | 0 | 0 | 50,207 | 724.39 | 21,826 (`353,351 - 331,525`) | 1 |

`semanticCleanupLoop` is completely drained on every profile (`semantic_pending=0`, `semantic_failed=0`), ruling out a cleanup FIFO backlog. However, `P4` holds `50,207` active `external_leases` (`724.39 MiB`), making lease-retention ownership (alongside `cow_batch.go`'s remaining `38,732` `SetNativeSemanticPublication` objects) the primary Wave 28 target.

</details>

## `ENGINE = document` vs `ENGINE = row` (Same-Host `host171`)

Measured on exclusive `host171` (10-core Intel Core Ultra 5 225F, 30 GiB RAM, NVMe, Linux amd64) with `tree-db/tb-perf@201b366` (`-durability durable -check-balances=true`, 100,000 accounts, `initial_balance = 1,000,000`, Zipf `1.0`, 3s warmup + 10s test). Absolute numbers are **not** directly comparable to `host111` tables above; the `ENGINE = row` column below was measured in the same `9dcca699` `host171` run, while parenthetical `vs <before>` baselines are from the prior `1eec4467` `host171` pass.

**Setup note:** Before PR `#1937`, `treedb-pgwire -default-engine=document -format=...` left plain `CREATE TABLE` SQL unchanged (`protocol/pgwire/server.go:4075`), and `sql/ddl.go:1358-1362` promoted typed tables without an explicit `ENGINE =` clause to `ENGINE = row`. Both passes below created tables with explicit `ENGINE = row` or `ENGINE = document WITH (document_format = 'template-v1'|'json'|'bson')` using the exact unmodified column/constraint DDL, seeded 100,000 accounts, ran unmodified clients (`-init=false`), and verified persisted `CollectionMeta` post-run.

**Post-D-wave (`tree-db/treedb@9dcca699`, `#1951` PRs `#1952`/`#1953`/`#1954`/`#1975`/`#1977`):** Building on PR `#1938` (`1eec4467`, which delivered `308.9×–614.9×` speedups by extending ordered-PK fast paths to `DocumentConstraints`), the D-wave closed the remaining `template-v1`/`json`/`bson` allocation and CPU gaps: pooled shape-cache lookup without per-doc backfill (`#1952`), direct-encoded `DocumentConstraints` INSERTs (`#1953`), stack-scratch flat JSON `UPDATE` splice + zero-alloc `sanitizeForBSON` (`#1954`), target-only `_doc` omission including `RETURNING` (`#1977`), and fail-closed direct PK point `SELECT` (`#1975`). Peer PR `#1918` (`native_json_read.go`, `template_v1_patch.go`) was still open and is excluded from `9dcca699`.

**`document/json` now beats `ENGINE = row` by +7.3%–+9.2% on all four batched workloads** (reaching **119,193.6 TPS** durable local TCP from a single `c=1` connection), while **`document/bson`** jumped **+15.4%–+19.8%** (to **86.7%–90.6%** of `row`) and **`document/template-v1`** `1-tx c=64` rose **+6.4%** (to **91.8%** of `row`). Total 6s `alloc_space` dropped **−58.1% to −80.1%** across all four profiled workloads.

| Workload (Durable Local TCP, `host171`) | `row` / `template-v1` | `document` / `template-v1` | `document` / `json` | `document` / `bson` |
|---|---:|---:|---:|---:|
| `1-tx` `c=64` | **18,450.1 TPS** (`81.98 MiB`) | 16,937.8 TPS (`+6.4%` vs `15,915.5`; **91.8%** of row) | 15,520.1 TPS (`−15.0%` vs `18,261.3`; 84.1% of row) | 17,484.3 TPS (`−3.7%` vs `18,152.3`; **94.8%** of row) |
| `values` `c=1, b=1024` | 95,129.6 TPS (`43.59 MiB`) | 82,739.2 TPS (`+1.9%` vs `81,203.2`; 87.0% of row) | **102,092.8 TPS** (`+18.1%` vs `86,425.6`; **107.3%** of row) | 82,432.0 TPS (`+18.6%` vs `69,529.6`; 86.7% of row) |
| `values` `c=1, b=4096` | 109,363.2 TPS (`47.13 MiB`) | 94,208.0 TPS (`+1.8%` vs `92,569.6`; 86.1% of row) | **119,193.6 TPS** (`+16.9%` vs `101,990.4`; **109.0%** of row) | 99,123.2 TPS (`+19.8%` vs `82,739.2`; 90.6% of row) |
| `batcher` `p4, b1024, c=1024` | 70,060.5 TPS (`32.64 MiB`) | 62,145.5 TPS (`−1.7%` vs `63,223.1`; 88.7% of row) | **76,502.5 TPS** (`+13.4%` vs `67,474.5`; **109.2%** of row) | 63,453.7 TPS (`+15.4%` vs `54,993.0`; 90.6% of row) |
| `batcher` `p4, b1024, c=4096` | 90,695.1 TPS (`42.67 MiB`) | 79,005.2 TPS (`+1.3%` vs `77,967.6`; 87.1% of row) | **98,701.1 TPS** (`+16.9%` vs `84,457.8`; **108.8%** of row) | 80,023.2 TPS (`+17.5%` vs `68,095.9`; 88.2% of row) |

*Note: Disk sizes above are total directory bytes (`du -sb`, including WAL) from fresh per-cell `seed_schema` initialization required by TreeDB's physical-identity manifest check; they are `+5.29 to +15.11 MiB` (`~5–15 MiB`) higher than `1eec4467` on batched cells due to the extra pre-run durable WAL/checkpoint generation. `doc_json_1tx_c64` (`15,520.1 TPS`, `p50=2,213 µs` vs `1,004 µs` on `template-v1`) reflects single-run `1-tx` contention/variance on `json`.*

Every post-D-wave cell exited `0`, verified persisted `CollectionMeta` (`20/20` match; `meta_dump` reports `ordered_pk=true` for all 5 `row` cells via `RowSchema.OrderedPrimaryKeyIDs` and all 15 `document` cells via `DocumentConstraints.OrderedPrimaryKeyIDs`), passed `balance_verified=true` (`100,000,000,000`), and reported `0` failed transfers, `0` SQLSTATE `40001`, and `0` ambiguous commits during the measured window (`first_error` on `row_template_v1_1tx_c64` and `doc_template_v1_1tx_c64` recorded a `40001` consistent with warmup since measured `failed=0, conflict_40001=0`, though raw logs carry no timestamp; the four `1-tx c=64` JSONs omit `ambiguous_commits` and log `ambiguous_commits=0` in `.bench.log`). `Rejected %` (`Rejected / (Completed + Rejected)`) was `0.00%` (`0.0000%`) across all four `1-tx c=64` cells and `0.32%–0.52%` (`0.3248%–0.5154%`) across all 16 batched cells (exact 4dp per cell in Section 34a of `docs/history/WAVE_LOG.md`).

**What moved in `pprof` (paired 6s captures on `host171`, binary `MiB`, printed as `MB` by Go `pprof`):** Every targeted D1–D4 allocator hit **0 samples** in unfiltered profiles (`templateV1EncoderShapeCache.insert`, `encoding/json.NewDecoder`/`(*Decoder).refill`, `sanitizeForBSON`, `bson.MarshalExtJSON`, and `bson.init.func7`), while `evalMultiDMLJoin` `alloc_space` `cum` fell **−96.8% to −99.4%** (`518.15 → 16.58 MiB` on `tv1_bat`, `563.85 → 10.71 MiB` on `json_bat`, `1,038.41 → 6.64 MiB` on `bson_bat`). Total 6s `alloc_space` dropped from `3,290.47 → 1,066.84 MiB` (`tv1_bat`, **−67.6%**), `3,077.68 → 612.38 MiB` (`json_bat`, **−80.1%**), `3,120.76 → 1,032.76 MiB` (`bson_bat`, **−66.9%**), and `3,680.90 → 1,541.72 MiB` (`tv1_1tx`, **−58.1%**). Remaining top `template-v1` allocators are `patchGeneralBuilder.buildPatchedObject` (`147.52 MiB` flat / `173.02 MiB` `cum` on `tv1_bat`) and `newReadFromCapture` (`182.66 MiB` flat on `tv1_1tx`), both awaiting peer PR `#1918`.

Full 20-cell matrices, latencies, disk sizes, `CollectionMeta` checks, binary SHA-256 digests, and `pprof` top tables are archived in Section 32 (baseline `306cee70`), Section 33 (post-PR-#1938 `1eec4467`), and Section 34 (post-D-wave `9dcca699`) of [`docs/history/WAVE_LOG.md`](docs/history/WAVE_LOG.md).

## Multi-Core OLTP & Wave-Parallel Breakout (`#2038`, `host171`, `tree-db/treedb@9aa56909`)

Measured on exclusive `host171` (10-core Intel Core Ultra 5 225F, 30 GiB RAM, NVMe, Linux amd64) after landing all 10 `#2038` implementation PRs (`#2050`, `#2058`, `#2061`, `#2062`, `#2067`, `#2070`, `#2134`, `#2136`, `#2146`, `#2154`) plus two profiling-driven fixes: `#2168` (`a63f0b39`, `O(N²)` → `O(N)` wave rebase index and 4,096 combiner limit skip) and `#2170` (`9aa56909`, `sqlSimpleIntGuard` fast path removing per-row `query.CompileExpr` recompilation).

| Workload (Durable Local TCP, `host171`, `-check-balances=true`) | `row` (`FOR UPDATE`) | `doc/json` (`FOR UPDATE`) | `row` (`-guarded-rebase=true`) | `doc/json` (`-guarded-rebase=true`) | `doc/tv1` (`-guarded-rebase=true`) |
|---|---:|---:|---:|---:|---:|
| `batcher` `p4, b1024, c=1024` | 74,779.0 TPS* | 77,870.3 TPS | **88,925.2 TPS** (`+18.9%`) | **94,030.9 TPS** (`+20.8%`) | **73,428.7 TPS** (`+18.9%` vs `doc/tv1` `FOR UPDATE` `61,757.8`*) |
| `batcher` `p16, b256, c=1024` | — | — | — | 86,837.9 TPS (`94,439.9` pprof, `2.63` cores) | — |
| `batcher` `p32, b256, c=1024` | — | — | — | 88,468.3 TPS (`91,818.8` pprof, `2.57` cores) | — |
| `batcher` `p32, b1024, c=1024` | — | — | 75,132.6 TPS | 83,154.4 TPS (`88,745.2` pprof, `2.52` cores) | 63,993.2 TPS |
| `values` `c=1, b=1024` | 97,177.6 TPS* | 99,430.4 TPS* | 83,968.0 TPS | 84,889.6 TPS | 57,446.4 TPS |
| `values` `c=1, b=4096` | **113,459.2 TPS** (`+3.7%` vs `9dcca699`) | **117,555.2 TPS** (`118,101.3` pprof) | 91,750.4 TPS (`2.13×` vs `c9cadd3e`†) | 91,340.8 TPS (`2.62×` vs `c9cadd3e`†) | 68,812.8 TPS (`2.51×` vs `c9cadd3e`†) |

*\*Asterisked `FOR UPDATE` cells (including `doc/tv1` `FOR UPDATE` `batcher p4, b1024, c=1024` at `61,757.8 TPS`) are from the `a63f0b39` 20-cell baseline run in Section 35a of `docs/history/WAVE_LOG.md`; all other cells are from `9aa56909` (Section 35c). †Pre-`#2168` `c9cadd3e` numbers are recorded inline from the diagnostic `host171` pass captured immediately before PR `#2168` (Section 35e). Every cell passed `balance_verified=true` (`SUM(balance) == 100,000,000,000`), `failed=0`, `conflict_40001=0`, and `ambiguous_commits=0`.*

- **Hardware utilization (`CPU_s / 6.00s` on 10-core `host171`):** `doc_tv1_1tx_c64` reached **`4.48` active cores** (raw `pprof` `448.47%`), and `-guarded-rebase=true` batched waves scaled from **`1.15` active cores** (`FOR UPDATE`) to **`2.10–2.63` active cores** post-`#2170` (`3.37` cores pre-`#2170` before removing GC overhead).
- **Profiling wins (`#2168` + `#2170`, binary `MiB`/`GiB` units):** `buildWaveRebasePlanLocked` dropped from **`60.39%` CPU (`3.75s / 6.21s`)** in the pre-`#2168` diagnostic `doc_json_gr_val_c1_b4096` profile to `<= 0.60%` at `a63f0b39` and `0` samples at `9aa56909`. Across the five guarded-rebase profiles, `sql.newTxWhereEvaluator` + `query.CompileExpr` dropped from **`1.67–5.46 GiB / 6s` (`61.7%–69.5%` of `alloc_space`)** to **`0` samples** — cutting total `alloc_space` by **`−62.0%` to `−68.7%`** (`p16_b256`: `8.31 → 3.16 GiB`, `−62.0%`; `p32_b256`: `8.55 → 3.11 GiB`, `−63.6%`; `p32_b1024`: `7.39 → 2.46 GiB`, `−66.8%`; `val_c1_b4096`: `2.71 → 0.96 GiB`, `−64.6%`; `p4_b1024`: `6.29 → 1.97 GiB`, `−68.7%`).
- **Remaining single-stream and allocation headroom:** Single-connection `SQL VALUES c=1, b=4096` (`117,555.2 TPS` `document/json`, `113,459.2 TPS` `row`) trails the `postgres:16` `host171` reference (`180,683.6 TPS`, Section 35f), with single-stream time concentrated in `commitNativeLocked` (`38.59%` cum CPU) and `execDirectCore` (`28.46%` cum CPU). On `9aa56909` guarded-rebase `alloc_space` (`%` of total `alloc_space`), the largest remaining contributors are `sql.extractSchemaTupleFromTxDoc` (`13.4%–16.1%` `cum` across all five guarded-rebase profiles), `nativeJSONLogicalGroup.LookupPrimaryDoc` (`9.95%–13.86%` flat on `p16/p32`; `4.89%` on `p4_b1024`), and `newRowFieldProjectorWithBounds` (`6.25%–7.94%` `cum` across all five guarded-rebase profiles).
- **Separate concurrency issue:** `tree-db/treedb#2169` tracks a pre-existing lost update in concurrent autocommit `UPDATE ... FROM` statements reproduced on unmodified `a63f0b39`; explicit `READ COMMITTED` transactions used by `tb-perf` are unaffected.

Full 20-cell `FOR UPDATE`, `1-tx` concurrency sweep, post-`#2170` 28-cell matrix, `pprof` CPU/mutex/`alloc_space` digests, and binary SHA-256 hashes are archived in Section 35 of [`docs/history/WAVE_LOG.md`](docs/history/WAVE_LOG.md).

## Wave 29 Central-Lock Breakout (`#2183`, `host171`, `tree-db/treedb@c4119149`)

Measured on exclusive `host171` (10-core Intel Core Ultra 5 225F, 30 GiB RAM, NVMe, Linux amd64; durable local TCP loopback, `ENGINE = document` / `json`, `-check-balances=true`, 100,000 accounts, Zipf `1.0`, 3s warmup + 10s test) after merging all six Wave 29 `tree-db/treedb` PRs: `L1` (`#2192` `8c5e4537`, 1-shard MVCC commit + batched Step 3), `L2` (`#2194` `4735aa52`, 65,536-ID serial block reserve + per-column bounds), `L3` (`#2197` `c4119149`, `PointChangedIn` cold-key skip + map pooling), `L4` (`#2196` `52c66f7a`, parallel `sortAndCompact` + `RebaseWavePoint` entry cache), `L5` (`#2193` `d4b2314f`, `4.08×` faster `MultiRunWave`), and `L6` (`#2191` `9fa6671d`, `-block-profile-rate` & `-mutex-profile-fraction` flags).

- **Non-negative `100M` balance (`0.0000%` rejected, `-guarded-rebase=true`) broke through to `225,956.0 TPS` (`3.46×` Round-1 TigerBeetle peak `65,282.3`, `3.52×` fresh TigerBeetle `64,170.6`)** — scaling to **`6.52` active cores** (`39.10s / 6.00s` CPU, flat profile with top node `maps.ctrlGroup.matchH2` at `6.04%`).
- **`1M` balance (`~0.49%` rejected, `-guarded-rebase=true`)** caught an autocommit planner gap during initial `v1` qualification: standalone autocommit `SELECT id, balance FROM accounts WHERE id IN (...) ORDER BY id` missed TreeDB's transactional PK-IN point-lookup fast path (`sql/txn.go:12439`) and fell through to `query/planner.go:selectRoute()` → `RouteParallelProjectedScan` (`85.01%` CPU in full 100K-row scan!). Wrapping the non-locking retry read in `BEGIN READ ONLY; ...; ROLLBACK` (still strictly outside the retry write tx, zero `FOR UPDATE`, zero MVCC read deps carried over) cut `execParallelProjectedScan` from **`85.01%` → `0.00%`** (`executeSelectInTxCoreWithMeta` `2.91%`), boosting `1M` cells **`2.03×–2.97×`** to **`97,199.1 TPS`** (`p32, b256, c=4096`; `98,264.4 TPS` diagnostic) and slashing `p99` by `3.6×–5.2×`.

| Workload (`host171`, `document/json`, Durable TCP, `bal_ok=true`) | `init` | TPS | `effB` | Rej % (4dp) | `tx` `p50 / p99 / p999` (ms) | Notes |
|---|---:|---:|---:|---:|---:|---|
| `batcher` `p4, b256, c=4096` (`-guarded-rebase=true`) | `100M` | **164,070.4** | 256.00 | 0.00% (`0.0000%`) | 23.96 / 42.49 / 53.58 | `failed=0, 40001=0, amb=0` |
| `batcher` `p16, b128, c=4096` (`-guarded-rebase=true`) | `100M` | **200,908.8** | 128.00 | 0.00% (`0.0000%`) | 20.79 / 41.63 / 55.60 | `+39.9%` vs pre-W29 |
| `batcher` `p32, b128, c=4096` (`-guarded-rebase=true`) | `100M` | **199,391.7** | 123.34 | 0.00% (`0.0000%`) | 19.70 / 45.10 / 87.88 | `batch p99=43.45 ms` |
| `batcher` `p32, b256, c=8192` (`-guarded-rebase=true`) | `100M` | **225,956.0** | 236.28 | 0.00% (`0.0000%`) | 30.99 / 111.70 / 205.49 | **`3.46×` R1 TB peak** (`222,742.0` diag) |
| `values` `c=1, b=4096` (`-guarded-rebase=true`) | `100M` | **126,156.8** | 4,096.00 | 0.00% (`0.0000%`) | 30.94 / 46.86 / 54.06 | Single-stream zero-overdraft |
| `batcher` `p4, b1024, c=1024` (`-guarded-rebase=true`, `v2`) | `1M` | **87,861.5** | 202.40 | 0.53% (`0.5349%`) | 9.70 / 43.07 / 71.22 | `v1` scan bug: `29,543.3` (`2.97×`) |
| `batcher` `p16, b256, c=1024` (`-guarded-rebase=true`, `v2`) | `1M` | **88,299.5** | 101.72 | 0.49% (`0.4872%`) | 10.23 / 34.56 / 66.49 | `v1` scan bug: `40,051.5` (`2.20×`) |
| `batcher` `p32, b128, c=4096` (`-guarded-rebase=true`, `v2`) | `1M` | **95,281.3** | 123.42 | 0.51% (`0.5100%`) | 39.88 / 103.67 / 123.51 | `v1` scan bug: `35,926.4` (`2.65×`) |
| `batcher` `p32, b256, c=4096` (`-guarded-rebase=true`, `v2`) | `1M` | **97,199.1** | 139.39 | 0.45% (`0.4450%`) | 37.71 / 107.59 / 131.19 | `v1`: `47,908.1` (`2.03×`; `98,264.4` diag) |
| `values` `c=1, b=4096` (`-guarded-rebase=true`, `v2`) | `1M` | **63,897.6** | 4,096.00 | 0.50% (`0.5011%`) | 66.72 / 85.52 / 108.60 | `v1`: `29,491.2` (`2.17×`); `~100%` retry rate |
| `values` `c=1, b=4096` (`FOR UPDATE`) | `1M` | **119,603.2** | 4,096.00 | 0.50% (`0.4967%`) | 32.86 / 47.29 / 53.77 | `+1.7%` vs Q1 `117,555.2` |
| `1-tx` `c=64` | `1M` | **17,010.9** | 1.00 | 0.00% (`0.0000%`) | 1.74 / 21.11 / 40.20 | Guardrail (`failed=0, 40001=0`) |

- **Wave 30 decision data (`100M` `p32, b256` diagnostic `pprof`, `-block-profile-rate=10000 -mutex-profile-fraction=1`):**
  - `executeNativeCOWFlatCombinerGroup` is **no longer a single-core CPU bottleneck** (`4.25s / 39.10s = 10.87%` cum CPU across `6.52` active cores).
  - Total `mutex.pprof` delay dropped **`2.8×`** from `75.96s` baseline to **`27.12s`** (`nextSerialValue` / `prefetchMu` completely eliminated; `finishInFlight` only `1.44s = 0.76%` of `block.pprof`). However, **`executeNativeCOWFlatCombinerGroup.func14` / `.func1` still accounts for `21.57s / 27.12s` (`79.56%`)** of remaining mutex delay (and `commitNativePlanObserved` holds `126.92s / 188.60s = 67.30%` of `block.pprof` waiting on combiner queue + WAL `fsync`), making flat-combiner lock/queue decoupling the primary Wave 30 target.
  - On `1M` (`v2`, `p32, b256`), `execParallelProjectedScan` is `0%`, `mutex.pprof` is `5.81s`, and `commitActiveExplicitTx` holds `154.53s / 258.29s` (`59.83%`) of `block.pprof`. The remaining gap vs `100M` (`97.2K` vs `226.0K`) reflects overdraft retry frequency (`1 - (1 - 0.0049)^139 ≈ 49.5%` of batches contain ≥1 overdraft on hot account `#1`, paying an extra `ROLLBACK` + read + retry tx).

Full `v1` vs `v2` tables, exact latencies, balance verification checks, binary SHA-256 digests, and `pprof` digests are archived in Section 36 of [`docs/history/WAVE_LOG.md`](docs/history/WAVE_LOG.md).

## Wave 30 OLTP Breakout (`#2205`, `host171`, `tree-db/treedb@f11b3726`)

Measured on exclusive `host171` (10-core Intel Core Ultra 5 225F, 30 GiB RAM, NVMe, Linux amd64; durable local TCP loopback, `-check-balances=true`, 100,000 accounts, Zipf `1.0`, 3s warmup + 10s test) after merging all four Wave 30 `tree-db/treedb` PRs: `W30-2` (`#2209` `b2404351`, zero-alloc `checkDocIntWidthBounds` fast path, `9.4×–10.1×` faster), `W30-3` (`#2211` `6ee9c4f8`, `notNullIncVerified` + `joinedTbl` reuse + `template-v1` materializer guard, `-31.9% ns/op`), `W30-1` (`#2213` `ff3f0d0a`, native `RoutePrimaryKeyIn` autocommit multi-element `pk IN` pushdown, `46.5×` faster), and `W30-4` (`#2214` `f11b3726`, parallel `StageWaveRebasedIntent` + deduplicated `primaryState` + disjoint-range Step A bypass, `2.70×` faster). **Hardware note:** absolute `host171` (10-core Intel) numbers below are kept strictly separated from the `host111` (16-core AMD) `postgres:16` / `tigerbeetle:0.16.78` baselines at the top of this file.

- **All Wave 30 North-Star Gates passed** with `failed=0`, `conflict_40001=0`, `ambiguous_commits=0`, and `balance_verified=true` on every cell:
  - `100M` `document/json` peak (`p32, b256, c=8192`, `0.0000%` rej): **`257,681.5 TPS`** (`PASS >= 255K`; **`+14.0%`** vs W29 `225,956.0`; **`3.95×`** `host111` R1 TB peak `65,282.3`, **`4.02×`** fresh TB `64,170.6`).
  - `100M` `document/json` single-conn `VALUES` (`c=1, b=4096`): **`150,732.8 TPS`** (`PASS >= 142K`; **`+19.5%`** vs W29 `126,156.8`).
  - `1M` `document/json` **native autocommit** PK-IN (no `BEGIN READ ONLY` wrapper; `-overdraft-retries=1` / `2`): **`126,310.8 TPS`** (`or=1`, `PASS >= 105K`, **`+30.0%`** vs W29 `v2` `97,199.1`, **`2.64×`** vs W29 `v1` `47,908.1`) and **`127,966.5 TPS`** (`or=2`, **`+31.7%`** vs W29 `v2`).
  - `ENGINE = row` reference (`100M`, `-guarded-rebase=true`): **`217,933.5 TPS`** (`p32, b256, c=8192`) and **`138,444.8 TPS`** (`c=1, b=4096`) — `document/json` leads `row` by **`+18.2%`** and **`+8.9%`**.

| Workload (`host171`, Durable TCP, `bal_ok=true`) | Engine / Format | `init` | TPS | `effB` | Rej % (4dp) | `tx` `p50 / p99 / p999` (ms) | Notes |
|---|---:|---:|---:|---:|---:|---:|---|
| `batcher` `p32, b256, c=8192` (`-guarded-rebase=true`) | `document/json` | `100M` | **257,681.5** | 235.61 | 0.00% (`0.0000%`) | 26.85 / 101.35 / 180.13 | **`+14.0%` vs W29** (`253,538.5` pprof diag) |
| `batcher` `p16, b128, c=4096` (`-guarded-rebase=true`) | `document/json` | `100M` | **229,145.6** | 128.00 | 0.00% (`0.0000%`) | 18.18 / 40.72 / 69.90 | `+14.1%` vs W29 `200,908.8` |
| `batcher` `p4, b256, c=1024` (`-guarded-rebase=true`) | `document/json` | `100M` | **173,891.2** | 248.63 | 0.00% (`0.0000%`) | 5.18 / 15.30 / 24.25 | `batch p99=14.80 ms` |
| `batcher` `p4, b256, c=4096` (`-guarded-rebase=true`) | `document/json` | `100M` | **181,222.4** | 256.00 | 0.00% (`0.0000%`) | 21.88 / 37.75 / 46.07 | `+10.5%` vs W29 `164,070.4` |
| `values` `c=1, b=4096` (`-guarded-rebase=true`) | `document/json` | `100M` | **150,732.8** | 4,096.00 | 0.00% (`0.0000%`) | 25.54 / 42.91 / 54.78 | **`+19.5%` vs W29 `126,156.8`** |
| `batcher` `p32, b256, c=4096` (`or=1`, native autocommit) | `document/json` | `1M` | **126,310.8** | 142.08 | 0.51% (`0.5096%`) | 28.84 / 83.75 / 115.22 | **`+30.0%` vs W29 `v2`** (`129,493.5` pprof diag) |
| `batcher` `p32, b256, c=4096` (`or=2`, native autocommit) | `document/json` | `1M` | **127,966.5** | 142.82 | 0.50% (`0.4995%`) | 29.05 / 79.10 / 101.46 | **`+31.7%` vs W29 `v2`** (`p99 -4.65 ms` vs `or=1`) |
| `batcher` `p16, b256, c=1024` (`or=1`, native autocommit) | `document/json` | `1M` | **122,755.7** | 111.84 | 0.50% (`0.5015%`) | 7.18 / 24.30 / 37.69 | **`+39.0%` vs W29 `v2` `88,299.5`** |
| `values` `c=1, b=4096` (`or=1`, native autocommit) | `document/json` | `1M` | **108,953.6** | 4,096.00 | 0.48% (`0.4784%`) | 38.14 / 53.34 / 61.76 | **`+70.5%` vs W29 `v2` `63,897.6`** |
| `values` `c=1, b=4096` (`FOR UPDATE`) | `document/json` | `1M` | **126,976.0** | 4,096.00 | 0.53% (`0.5255%`) | 30.57 / 48.21 / 56.46 | `+6.2%` vs W29 `119,603.2` |
| `batcher` `p32, b256, c=8192` (`-guarded-rebase=true`) | `row` | `100M` | **217,933.5** | 235.55 | 0.00% (`0.0000%`) | 27.95 / 144.93 / 296.85 | `doc/json` leads `+18.2%` |
| `values` `c=1, b=4096` (`-guarded-rebase=true`) | `row` | `100M` | **138,444.8** | 4,096.00 | 0.00% (`0.0000%`) | 28.25 / 48.48 / 51.71 | `doc/json` leads `+8.9%` |

- **5s diagnostic `pprof` activation proofs (`document/json`, `-block-profile-rate=10000 -mutex-profile-fraction=1`):**
  - `100M` (`253,538.5 TPS`): **`6.78` active cores** (`33.89s / 5s`, up from W29 `6.52`). Target symbols collapsed: `checkDocIntWidthBounds` **`0.10s` (`0.30%`)**, `filterGuardedCandidates` **`0.01s` (`0.03%`)**, `extractSchemaTupleFromTxDoc` **`0` samples (`0.00%`)**, `StageWaveRebasedIntent` `0.31s` (`0.91%`), `executeNativeCOWFlatCombinerGroup` `3.60s` (`10.62%`). Top flat: `maps.ctrlGroup.matchH2` (`7.20%`), `zstd.(*fastEncoder).EncodeNoHist` (`3.87%`), `aeshashbody` (`3.19%`), `cowbtree.searchStringBytesWithSkip` (`2.95%`). `mutex.pprof` total `36.05s` (`executeNativeCOWFlatCombinerGroup` `27.79s = 77.09%`); `block.pprof` total `267.61s` (`commitNativePlanObserved` `149.62s = 55.91%`, `finishInFlight` `2.15s = 0.80%`).
  - `1M` native autocommit (`129,493.5 TPS`): **`3.38` active cores** (`16.92s / 5s`). **`execParallelProjectedScan`: `0` samples (`0.00%`)** without any `BEGIN READ ONLY` wrapper (`executeSelectInTxCoreWithMeta` `0.72s = 4.26%`, `NativeJSONRead.VisitSortedBatch` `0.15s = 0.89%`). `checkDocIntWidthBounds` `0.12s` (`0.71%`), `filterGuardedCandidates` `0.02s` (`0.12%`), `extractSchemaTupleFromTxDoc` **`0` samples**. `mutex.pprof` total **`3.72s`** (down from W29 `v2` `5.81s`).
- **Wave 31 lead (`document/template-v1` bonus reference):** An accidental default-format (`-format template-v1`) sweep hit `161,422.7 TPS` (`100M p32, b256, c=8192`) and `94,753.2 / 97,485.9 TPS` (`1M or=1/2`). Its `5s` CPU profile showed `notNullIncVerified` skipped `extractSchemaTupleFromTxDoc` only on `document/json`, leaving `16.23%` (`5.58s / 34.39s`) in `extractSchemaTupleFromTxDoc` plus `7.82%` (`2.69s`) in `extractTemplateV1` — a clear Wave 31 parity target.

Full Wave 30 tables (`document/json`, `ENGINE = row`, bonus `document/template-v1`), exact 4dp rejection ratios, latencies, balance checks, binary SHA-256 digests, and `pprof` breakdowns are archived in Section 37 of [`docs/history/WAVE_LOG.md`](docs/history/WAVE_LOG.md).

## Wave 31 OLTP Breakout (`#2217`, `host171` Alternating A/B, `tree-db/treedb@a80bb04c`)

Measured via alternating uninstrumented A/B runs (`f11b3726` vs merged Wave 31 `a80bb04c`) on exclusive `host171` (10-core Intel Core Ultra 5 225F, 30 GiB RAM, NVMe, Linux amd64; `ENGINE = document` `-format json`, durable local TCP loopback, `-check-balances=true -guarded-rebase=true`, 100,000 accounts, Zipf `1.0`, 5s warmup + 10s test) after merging all four Wave 31 `tree-db/treedb` PRs: `W31-1` (`#2225` `a0e9cd76`, 64-slot CommandWAL codec winner cache, `-62.2%` `64KiB_Mixed_MinLZ`), `W31-2` (`#2222` `ef423066`, parallel `lookupOlderPrev` in `cowBulkBuildAppendParallel`), `W31-3` (`#2226` `a80bb04c`, `replaceExistingPrimaryBatchNoResult` + `stageNativeInsert` `seekGE` range-gap fast path), and `W31-4` (`#2224` `0053e51e`, parallel Step A pre-pass on `cowWaveWorkerPool`). **Hardware & denominator note:** `host171` (10-core Intel) numbers below are strictly separated from `host111` (16-core AMD) `postgres:16` / `tigerbeetle:0.16.78` baselines, and `100M` (`0.0000%` rej) vs `1M` (`~0.54%–0.60%` rej) initial-balance denominators are kept explicitly labeled. *(16-core `host111` was held by an exclusive `#2223` lease during Q4; for reference, the Wave 31 prototype on `host111` reached `202,240.0 TPS` `c=1, b=4096`, `294,352.0 TPS` `p=16, b=128`, and `297,462.9 TPS` / `300,652.8` diag `p=32, b=256`.)*

| Workload (`host171`, `document/json`, Durable TCP, `bal_ok=true`) | `init` | W30 Base (`f11b3726`) | W31 (`a80bb04c`) | Delta | Rej % (4dp) | W31 `tx` `p50 / p99 / p999` (ms) |
|---|---:|---:|---:|---:|---:|---:|
| `values` `c=1, b=4096` | `100M` | 149,504.0 | **172,032.0** | **`+15.1%`** | `0.0000%` | 22.39 / 38.63 / 52.96 |
| `batcher` `p=16, b=128, c=4096` | `100M` | 227,622.4 | **231,012.8** | `+1.5%` | `0.0000%` | 17.24 / 44.81 / 74.04 |
| `batcher` `p=32, b=256, c=8192` | `100M` | 251,408.4 | **266,758.3** | **`+6.1%`** | `0.0000%` | 25.47 / 98.08 / 181.54 |
| `batcher` `p=64, b=256, c=16384` | `100M` | 203,644.2 | 201,069.0 | `-1.3%` | `0.0000%` | 68.49 / 279.77 / 403.93 |
| `batcher` `p=32, b=256, c=4096` (`or=1`, native autocommit) | `1M` | 118,589.6 | **129,308.1** | **`+9.0%`** | `0.5748%` | 28.93 / 79.58 / 94.36 |
| `batcher` `p=32, b=256, c=4096` (`or=2`, native autocommit) | `1M` | — | **130,345.4** | `+9.9%` vs `or=1` | `0.6047%` | 28.21 / 85.11 / 254.43 |
| `values` `c=1, b=4096` (`or=1`, native autocommit) | `1M` | 108,134.4 | **117,145.6** | **`+8.3%`** | `0.5408%` | 35.14 / 50.38 / 57.86 |

*(Every cell passed `balance_verified=true`, `failed=0`, `conflict_40001=0`, and `ambiguous_commits=0`. `100M c=1, b=4096` cleared the `host171` `>= 165K` target at `172.0K TPS`; `100M p=32, b=256` hit `266.8K TPS` (`266.1K` diag) on 10-core Intel `host171`.)*

- **5s diagnostic `pprof` activation proof (`w31_100M_p32_b256_diag`, `266,113.0 TPS`, `6.51` active cores = `32.55s / 5s`, `-block-profile-rate=10000 -mutex-profile-fraction=1`) — 4/4 PRs verified active:**
  - **`W31-1`:** `tryEncodeCollectionInsertBatchMinLZWithLimitTo` = **`0.00s` (`0` samples, `< 0.05s` PASS)**.
  - **`W31-2`:** `cowBulkLookupOlderPrevParallel.func1` (on `cowWaveWorkerPool`) = **`0.56s`** vs serial `cowBulkBuildAppendParallel.func1` `0.09s` (**`86.2%` on workers, `> 80%` PASS**).
  - **`W31-3`:** `prefetchNativeBatchRowsWithOwnedIDs` = **`0.00s` (`0` samples)** and `touchNativeInsertRowTracked` = **`0.00s` (`0` samples, PASS)**.
  - **`W31-4`:** `PointChangedIn` on leader = **`0.00s` (`0` samples, 100% offloaded: `0.56s` `func7.1` + `0.51s` `func7`)**, and `RebaseWavePoint` = **`0.45s / 0.60s` (`75.0%` on `cowWaveWorkerPool`, `>= 75%` PASS)**.
  - `mutex.pprof` total `38.30s` (`executeNativeCOWFlatCombinerGroup` `29.49s = 76.99%`); `block.pprof` total `364.78s` (`commitActiveExplicitTx` `204.04s = 55.94%`, `commitNativePlanObserved` `193.08s = 52.93%`, `finishInFlight` `2.69s = 0.74%`).

Full Wave 31 alternating A/B tables, exact latencies, `min_balance`, binary SHA-256 digests, and `pprof` breakdowns are archived in Section 38 of [`docs/history/WAVE_LOG.md`](docs/history/WAVE_LOG.md).

## Wave 32 OLTP Breakout (`#2231`, `host111` Alternating A/B, `tree-db/treedb@51e0366c`)

Measured via alternating uninstrumented A/B runs (`a80bb04c` vs merged Wave 32 `51e0366c`) on exclusive 16-core AMD `host111` (`ENGINE = document`, explicit `-format json` and `-format template-v1`, durable local TCP loopback, `-check-balances=true -guarded-rebase=true`, 100,000 accounts, Zipf `1.0`, 5s warmup + 10s test) after merging all four Wave 32 `tree-db/treedb` PRs: `W32-1` (`#2236` `05ead719`, flat-combiner deps/effects budget + retain cap `4096 → 20480`), `W32-2` (`#2237` `20214e1f`, `template-v1` `notNullIncVerified`), `W32-3` (`#2240` `3934650a`, `NativeJSONRead.rangeAbsent` + `StageReadCommittedRebaseBatchIndexedWithPreloadedDocs`), and `W32-4` (`#2243` `51e0366c`, raw-doc capture & parallel ID lookup with pooled `rawChunks`). **Hardware & denominator note:** All values below are from 16-core AMD `host111` (Stage 2 10-core Intel `host171` continuity pass was skipped because `host171` was busy with peer `-race` runs). `100M` (`0.0000%` rejected) and `1M` (`0.57%–0.66%` rejected) initial-balance denominators are explicitly separated; `postgres:16` `c=1, b=4096` same-host `host111` baseline is `131,891.2 TPS` (separate `host171` `postgres:16` reference is `180,683.6 TPS`).

| Workload (`host111`, `document`, Durable TCP, `bal_ok=true`) | Format | `init` | W31 Base (`a80bb04c`) | W32 (`51e0366c`) | Delta | Rej % (4dp) | W32 `tx` `p50 / p99 / p999` (ms) |
|---|---|---:|---:|---:|---:|---:|---:|
| `values` `c=1, b=4096` | `json` | `100M` | 201,523.2 | **223,641.6** | **`+11.0%`** | `0.0000%` | 16.56 / 37.24 / 40.89 |
| `batcher` `p=16, b=128, c=4096` | `json` | `100M` | 286,566.4 | **294,400.0** | `+2.7%` | `0.0000%` | 13.16 / 35.44 / 42.50 |
| `batcher` `p=32, b=256, c=8192` | `json` | `100M` | 299,892.3 | **324,135.4** | **`+8.1%`** | `0.0000%` | 25.44 / 50.49 / 59.43 |
| `batcher` `p=64, b=256, c=16384` | `json` | `100M` | 215,862.1 | **263,943.5** | **`+22.3%`** | `0.0000%` | 52.66 / 268.67 / 764.31 |
| `batcher` `p=32, b=256, c=8192` | `template-v1` | `100M` | 164,436.7 | **228,382.5** | **`+38.9%`** | `0.0000%` | 36.45 / 73.92 / 94.91 |
| `batcher` `p=32, b=256, c=4096` (`or=2`, native autocommit) | `json` | `1M` | — | **168,865.9** | — | `0.6645%` | 22.00 / 62.87 / 102.12 |
| `values` `c=1, b=4096` (`or=2`, native autocommit) | `json` | `1M` | — | **140,902.4** | — | `0.5745%` | 28.99 / 44.72 / 52.01 |

*(Every cell passed `balance_verified=true`, `failed=0`, `conflict_40001=0`, and `ambiguous_commits=0`. `host111` gates: `c=1, b=4096` `223.6K` PASS `>= 208K` [`1.70×` same-host `host111` PG16 `131.9K`, `+23.8%` vs separate `host171` PG16 `180.7K`]; `p=32, b=256` `324.1K` & `p99=50.49 ms` PASS `>= 308K & p99 <= 70 ms` [`p99` `2.19×` lower than W31 `110.33 ms`, `4.97×` R1 TB peak `65.3K`]; `template-v1` `228.4K` PASS `>= 225K` [`p99` `3.39×` lower than W31 `250.62 ms`]; `p=64, b=256` `263.9K` `+22.3%` below the `>= 275K` prototype target.)*

- **5s diagnostic `pprof` activation proofs (`host111`, `-block-profile-rate=10000 -mutex-profile-fraction=1`, `json` `315,246.2 TPS` / `6.37` cores, `template-v1` `230,145.8 TPS` / `6.53` cores) — 4/4 PRs verified active:**
  - **`W32-1`:** `mutex.pprof` total **`6.70s`** on `json` and **`5.16s`** on `template-v1` (PASS `<= 8.0s`). `executeNativeCOWFlatCombinerGroup` cum mutex delay **`0.95s`** (`14.17%`) on `json` and **`0.37s`** (`7.25%`) on `template-v1` (`PASS <= 2.0s`; `cow.writerMu` inlines under `sync.(*Mutex).Unlock`).
  - **`W32-2`:** `extractSchemaTupleFromTxDoc` = **`0.00s` (`0` samples, PASS `<= 0.05s`)** on `template-v1` (`extractTemplateV1` `0.46s = 1.41%`).
  - **`W32-3`:** `Transaction.InsertBatch` `readFromViewLocked` = **`0.00s` (`0` samples, PASS `<= 0.05s`)** on `json` (`NativeJSONRead.rangeAbsent` `0.04s = 0.13%`).
  - **`W32-4`:** `StageReadCommittedRebaseBatchIndexedWithPreloadedDocs` → `stageReadCommittedRebaseBatchIndexed` (`1.35s = 4.24%`), `readFromViewLocked` = **`0.00s` (`0` samples, PASS `<= 0.05s`)** on both `json` and `template-v1`.

Full Wave 32 alternating A/B tables, exact latencies, `min_balance`, binary SHA-256 digests, and `pprof` breakdowns are archived in Section 39 of [`docs/history/WAVE_LOG.md`](docs/history/WAVE_LOG.md).

## Wave 35 OLTP Breakout (`#2274`, `host111` Alternating A/B, `tree-db/treedb@385bdea8`)

Measured via alternating uninstrumented A/B runs (`efe0ac33` vs merged Wave 35 `385bdea8`) on quiet exclusive 16-core AMD `host111` (`ENGINE = document`, explicit `-format json` and `-format template-v1`, durable local TCP loopback, `-check-balances=true -guarded-rebase=true`, 100,000 accounts, Zipf `1.0`, `2s` warmup + `10s` test; `12s` diagnostic `pprof` runs reported separately below) after merging all four Wave 35 `tree-db/treedb` PRs: `W35-1` (`#2285` `2650e990`, non-convoying `genRolloverInFlight`, GC-surviving `nativeWaveScratch` w/ len-bounded clear, parallel per-shard effect sort, `maxEffectMergeBufRetainCap = 24576`), `W35-2` (`#2287` `5fbb0cb3`, GC-surviving `combinedNativeMuts` cache, `StageWaveRebasedIntent` scratch pool, stateless `replaceExistingPrimaryBatchNoResultSkipWALCompress`), `W35-3` (`#2289` `385bdea8`, `forEachWriteWithBaseline`, `O(1)` `rebaseEntryIdxs`, staggered Step-3 & `finishInFlight` 64-shard MVCC traversal, `internDocIDLocked` `inFlightRebase`, pooled `commitNativeLocked` scratch), and `W35-4` (`#2286` `4fef57af`, batched `INSERT` `docSlab` + `usedLen`-bounded clearing for `pooledUpdateOpsSlab` and `pooledValuesSlab`). **Hardware & denominator note:** All values below are from 16-core AMD `host111` (`Stage 1` alternating `w34`/`w35` + `Stage 2` reversed-order `w35`/`w34` repeat; `p=64`, `1M or=0`, and `1M or=2` use `-concurrency 8192` per Q8 spec — **not** directly comparable to Q7's `-concurrency 16384`/`4096` columns). `100M` (`0.0000%` rejected) and `1M` (`0.5203%–0.6113%` rejected) initial-balance denominators are separated; any TigerBeetle (`65,282.3` R1 peak / `64,170.6` fresh on `host111`, `1M`) or PostgreSQL (`131,891.2` on `host111`, `1M`, `0.5142%` rej; `180,683.6` on `host171`) figures cited in notes are unmatched historical references.

| Workload (`host111`, `document`, Durable TCP, `bal_ok=true`, Stage 1 `10s`) | Format | `init` | W34 Base (`efe0ac33`) | W35 (`385bdea8`) | Delta | Rej % (4dp) | W35 `tx` `p50 / p99 / p999` (ms) |
|---|---|---:|---:|---:|---:|---:|---:|
| `values` `c=1, b=4096` | `json` | `100M` | 266,240.0 | **274,841.6** | **`+3.2%`** | `0.0000%` | 13.29 / 33.60 / 40.19 |
| `batcher` `p=16, b=128, c=4096` | `json` | `100M` | 349,004.8 | **383,500.8** | **`+9.9%`** | `0.0000%` | 9.62 / 35.17 / 43.33 |
| `batcher` `p=32, b=256, c=8192` | `json` | `100M` | 446,645.3 | **487,396.8** | **`+9.1%`** | `0.0000%` | 15.83 / 39.78 / 48.01 |
| `batcher` `p=64, b=256, c=8192` | `json` | `100M` | 430,247.5 | **463,563.0** | **`+7.7%`** | `0.0000%` | 16.87 / 39.98 / 49.96 |
| `batcher` `p=32, b=256, c=8192` | `template-v1` | `100M` | 256,872.5 | **267,171.7** | **`+4.0%`** | `0.0000%` | 30.27 / 56.40 / 74.91 |
| `batcher` `p=32, b=256, c=8192` (`or=0`, `FOR UPDATE` mix) | `json` | `1M` | 150,712.6 | **151,322.9** | `+0.4%` | `0.6070%` | 49.98 / 105.70 / 116.69 |
| `batcher` `p=32, b=256, c=8192` (`or=2`, native autocommit) | `json` | `1M` | 214,413.7 | 212,102.2 | `-1.1%` | `0.5644%` | 34.09 / 98.21 / 117.06 |

*(26/26 cells across Stage 1, Stage 2 reversed-order repeat, and `12s` diagnostic `pprof` passed `balance_verified=true`, `observed_balance_sum == expected_balance_sum`, `failed=0`, `batches_failed=0`, `conflict_40001=0`, `other_errors=0`, and `ambiguous_commits=0`, including **`1M or=0` `FOR UPDATE` mix**. Stage 2 reversed-order repeat confirmed the gains: `c=1` `267.5K -> 275.3K` `+2.9%` [`278.5K` diag], `p=32` `443.4K -> 476.9K` `+7.5%` w/ `p99 45.00 -> 38.22ms`, `p=64` `430.2K -> 463.6K` `+7.8%` w/ `p99 43.36 -> 37.50ms`, `1M or=0` `157.2K -> 153.8K` `-2.1%`, `1M or=2` `207.1K -> 210.2K` `+1.5%`. Honest target variance: `p=32` landed `0.5%` shy of `490K` [`487.4K` S1 / `476.9K` S2], `p=64` `1.4%` shy of `470K` [`463.6K` S1 & S2], and `1M or=0`/`or=2` ran at parity `~151K–154K` / `~210K–212K` vs Wave 36's prototype jump to `~590K` `p=32`.)*

- **5s diagnostic `pprof` checks (`host111`, `-block-profile-rate=10000 -mutex-profile-fraction=1`, `12s` test window, `p=32` `475,458.9 TPS` / `7.08` active cores, `ps` server `648%` / client `140%`; `c=1` `278,528.0 TPS` / `1.24` active cores):**
  - **`W35-1` (`#2285`):** `prepareNativeProducerObservation` mutex **`4.03 ms`** (`PASS < 50 ms`), `mergeSortedPointEffectRuns` allocs **`0 MB`** (`PASS == 0 MB`), `releaseNativeWaveScratchForCache` clear **`0.03s`** (`PASS < 0.06s`).
  - **`W35-2` (`#2287`):** `acquireCombinedNativeMuts` allocs **`0 MB`** (`PASS == 0 MB`), `StageWaveRebasedIntent` allocs **`195 MB`** (`PASS < 450 MB`), `zstd.EncodeNoHist` **`1.19s` cum / `1.09s` flat** (down from W34 `1.35s / 1.25s` at `+27.7%` higher diag TPS).
  - **`W35-3` (`#2289`):** `getBaseline*` **`0.00s` (`0` samples, PASS `<= 0.05s`)**, `findBucketSlotHash` **`0.09s` cum** (`PASS < 0.25s`), `finishInFlight` mutex **`360 ms`** (`PASS < 500 ms`), `commitNativeLocked` flat allocs **`137.21 MB`** (`PASS < 400 MB`, `7.4×` lower than W34 `1,012.93 MB`).
  - **`W35-4` (`#2286`):** `putPooledUpdateOpsSlab` + `putPooledValuesSlab` `memclrNoHeapPointers` **`0.22s`** (reported honestly vs `< 0.12s` target; `putPooledValuesSlab` `0.07s` cum).
  - **Allocs / Mutex / Block (`p=32`, 5s delta):** total `alloc_space` **`3,841.98 MB`** (down from W34 `5,011.23 MB`); mutex **`3.35s`** (down from W34 `5.09s`); block **`460.58s`** (down from W34 `518.65s`).

Full Wave 35 Stage 1, Stage 2 reversed-order repeat, exact latencies, `observed_min_balance`, binary SHA-256 digests, and `pprof` breakdowns are archived in Section 42 of [`docs/history/WAVE_LOG.md`](docs/history/WAVE_LOG.md).

## Wave 36 OLTP Breakout (`#2292`, `host111` Alternating A/B, `tree-db/treedb@87c2a81c`)

Measured via alternating uninstrumented A/B runs (`385bdea8` vs merged Wave 36 `87c2a81c`) on quiet exclusive 16-core AMD `host111` (`ENGINE = document`, explicit `-format json` and `-format template-v1`, durable local TCP loopback, `-check-balances=true -guarded-rebase=true`, 100,000 accounts, Zipf `1.0`, `2s` warmup + `10s` test; `12s` diagnostic `pprof` runs reported separately below) after merging all six Wave 36 `tree-db/treedb` PRs: `W36-1` (`#2301` `a1fceb85`, sealed coalesced multi-member vectored native WAL epochs), `W36-2` (`#2300` `87c2a81c`, `btree.SetSortedBytes` flush for sorted `bulk`/`L1`/`delta` layers w/ `mapGrowthCapacity`), `W36-3` (`#2304` `3364ecad`, 16-shard unified flat `nativeWaveShardTable`, 4-slot `nativeWaveScratches`, `reencodePayloadBufs`), `W36-4` (`#2302` `ec097c96`, zero-map `sortedSpan` `buildWaveRebasePlanLocked`, `StageWaveRebasedIntentInto`, `AppendRowPrimaryKeyID`), `W36-5` (`#2303` `b8d6747d`, zero-tombstone in-flight tables w/ splitmix64 avalanche, `changeSeqAtomic` Step-3 skip, retained `keySlab`, `Transaction` size `296 B`), and `W36-6` (`#2305` `3c35aec3`, `pooledInsertDocsSlab`, pure-expr strictly-ascending `valuesHasDuplicateJoinKeys`, `pooledUpdateOpsSlab.rowSlices`). *(Unrelated peer PR `#2299` `e81a8d89` on `internal/valuelog` + `maintenance_reachability.go` also merged inside the `385bdea8..87c2a81c` span.)* **Hardware & denominator note:** All values below are from 16-core AMD `host111` (`Stage 1` alternating `w35`/`w36` + `Stage 2` reversed-order `w36`/`w35` repeat). `100M` (`0.0000%` rejected) and `1M` (`0.5211%–0.5911%` rejected) initial-balance denominators are separated; `host111` PG16 (`131.9K`, `1M`) and TB (`65.3K` R1 peak / `64.2K` fresh, `1M`) figures are unmatched historical references.

| Workload (`host111`, `document`, Durable TCP, `bal_ok=true`, Stage 1 `10s`) | Format | `init` | W35 Base (`385bdea8`) | W36 (`87c2a81c`) | Delta (S1 / S2) | Rej % (4dp) | W36 `tx` `p50 / p99 / p999` (ms) |
|---|---|---:|---:|---:|---:|---:|---:|
| `values` `c=1, b=4096` | `json` | `100M` | 273,612.8 | **285,900.8** *(S2: **288,768.0**)* | `+4.5%` / `+4.4%` | `0.0000%` | 13.03 / 22.36 / 33.58 |
| `batcher` `p=16, b=128, c=4096` | `json` | `100M` | 368,166.4 | **460,582.4** *(S2: **457,625.6**)* | **`+25.1%`** / `+19.9%` | `0.0000%` | 7.76 / 29.51 / 54.41 |
| `batcher` `p=32, b=256, c=8192` | `json` | `100M` | 483,000.0 | **533,882.4** *(S2: **553,372.3**)* | **`+10.5%`** / **`+15.0%`** | `0.0000%` | 13.62 / 48.46 / 121.82 |
| `batcher` `p=64, b=256, c=8192` | `json` | `100M` | 465,063.5 | **527,343.4** *(S2: **500,968.5**)* | **`+13.4%`** / **`+25.6%`** | `0.0000%` | 14.12 / 35.53 / 138.61 |
| `batcher` `p=32, b=256, c=8192` | `template-v1` | `100M` | 262,340.1 | **291,326.6** *(S2: **286,923.7**)* | **`+11.0%`** / `+16.4%` | `0.0000%` | 22.31 / 123.86 / 657.18 |
| `batcher` `p=32, b=256, c=8192` (`or=0`, `FOR UPDATE` mix) | `json` | `1M` | 156,032.0 | **163,814.2** *(S2: **154,868.9**)* | `+5.0%` / `+0.3%` | `0.5337%` | 47.70 / 106.95 / 117.43 |
| `batcher` `p=32, b=256, c=8192` (`or=2`, native autocommit) | `json` | `1M` | 231,242.2 | 212,380.1 *(S2: **207,772.4**)* | `-8.2%` / `+8.6%` | `0.5911%` | 35.50 / 98.96 / 121.91 |

*(30/30 cells across Stage 1, Stage 2 reversed-order repeat, and `12s` diagnostic `pprof` passed `balance_verified=true`, `observed_balance_sum == expected_balance_sum`, `failed=0`, `batches_failed=0`, `conflict_40001=0`, `other_errors=0`, and `ambiguous_commits=0`, including **`1M or=0` `FOR UPDATE` mix**. Targets vs `tb-perf#53`: **`p=16` `460.6K` (`PASS >= 450K`, `p999 54.41ms <= 55ms`)**, **`c=1` `285.9K` S1 / `288.8K` S2 (`PASS S2 >= 288K`, `p99 21.04–22.36ms <= 26ms`)**, **`tv1` `291.3K` (`PASS >= 285K`)**, **`1M or=0` `163.8K` S1 (`PASS >= 155K`, `0` `40001`s)**, **`1M or=2` `212.4K` S1 / `207.8K` S2 (`PASS >= 205K`, `0` `40001`s)**; honest gap on **`p=32` (`533.9K` S1 / `553.4K` S2 / `545.3K` diag vs `>= 575K` proto target)** and **`p=64` (`527.3K` S1 / `501.0K` S2 vs `>= 555K` proto target)** — see `mutex.pprof` and `matchH2` notes in Section 43c for Wave 37 investigation.)*

- **5s diagnostic `pprof` checks (`host111`, `-block-profile-rate=10000 -mutex-profile-fraction=10`, `12s` test window, `p=32` `545,313.0 TPS` / `8.65` active cores, `ps` server `790%` / client `165%`; `c=1` `287,061.3 TPS`):**
  - **`W36-1` (`#2301`):** `runLeader` `selectgo` **`1.57s`** (`1.71s` cum); `rotateCOWFrontier` mutex **`0.10s`** (reported honestly vs `< 5ms` prototype target under `-mutex-profile-fraction 10`).
  - **`W36-2` (`#2300`):** `btree.SetSortedBytes` **`0.18s`** under `COWWriter.prepare` (`1.14s` cum); `cowbtree.Map.allocItems` **`193.35 MB`** (`PASS <= 350 MB`).
  - **`W36-3` & `W36-4` (`#2304`, `#2302`):** `nativeWaveShardTable.{upsert,find}` active (`0.46s` / `0.30s` cum); `StageWaveRebasedIntentInto` **`0 MB` (absent from top-200)**; `buildWaveRebasePlanLocked` **`28.52 MB`** (`0.92%`, down from historical W35v3 `335 MB` / Q8 `186.92 MB`).
  - **`W36-5` & `W36-6` (`#2303`, `#2305`):** `prepareInsertDocsWithConstraintsAndMetaWithSlab`, `valuesHasDuplicateJoinKeys`, and `txnRebaseInFlightTable.grow` all **`0 MB` (absent from top-200)**; total 5s `alloc_space` delta = **`3.04 GB` (`3,111.44 MB`, `PASS <= 3.5 GB`, `-59%` vs historical W35v3 `7.35 GB`)**.
  - **Mutex (`p=32`, `-mutex-profile-fraction 10`, cumulative 12s):** **`9.61s`** total (`executeNativeCOWFlatCombinerGroup` `3.32s`, `finishInFlight` `3.14s` — not directly matched to Q8's `-mutex-profile-fraction 1` `3.35s` or W36v4 diag's `420.8K` TPS `2.18s`). Top CPU: `matchH2` (`1.75s`, `1.23s` `mapaccess2_faststr`), `cmpbody` (`1.71s`), `memclrNoHeapPointers` (`1.54s`), `aeshashbody` (`1.24s`).

Full Wave 36 Stage 1, Stage 2 reversed-order repeat, exact latencies, `observed_min_balance`, binary SHA-256 digests, and `pprof` breakdowns are archived in Section 43 of [`docs/history/WAVE_LOG.md`](docs/history/WAVE_LOG.md).

## Waves 37–42 Combined Qualification (`Q10`–`Q15`, `host111` Alternating A/B, `tree-db/treedb@fd465aea`)

Measured via alternating uninstrumented A/B runs comparing pre-Wave-37 (`87c2a81c`, Wave 36) against merged Wave 37–42 `main` (`fd465aea`, 28 Wave 37–42 PRs plus P0 fix `#2437` and CI fix `#2449`, 30 PRs total; post-merge CI run `53051165855` green) on 16-core AMD `host111` (Linux amd64, 29 GiB RAM, NVMe, `load1=2.64`, `26 GiB` available; `ENGINE = document`, explicit `-format json` and `-format template-v1`, durable local TCP loopback, `-check-balances=true -guarded-rebase=true`, 100,000 accounts, Zipf `1.0`, `2s` warmup + `10s` test; `12s` diagnostic `pprof` runs separated with `-pprof-addr 127.0.0.1:16060 -block-profile-rate 10000 -mutex-profile-fraction 10` and `5s` CPU / `allocs` diff windows). Per owner request, this combined `87c2a81c → fd465aea` alternating gate qualifies `Q10`–`Q15` (`tree-db/tb-perf#56`–`#61`) in a single matched run rather than six separate historical rebuilds.

**Hardware & denominator note:** All values below are from 16-core AMD `host111`. `100M` initial balance (`0.0000%` rejected) and `1M` initial balance (`0.5608%–0.6037%` rejected) denominators are separated. TigerBeetle (`64,170.6 TPS` fresh / `65,282.3 TPS` Round-1 peak on `host111`, `1M`) and PostgreSQL (`131,891.2 TPS` on `host111`, `1M`, `0.5142%` rej) figures referenced in notes are unmatched historical baselines. Unrelated peer PRs `#2415` (`36243780`), `#2419` (`e2c7f2e4`), and `#2426` (`1a491c05`), plus P0 autocommit lost-update fix `#2437` (`965b7ab6`, fixing `#2424`) and CI test repair `#2449` (`651b90d7`), also landed inside the `87c2a81c..fd465aea` span.

| Workload (`host111`, `document`, Durable TCP, `bal_ok=true`, `10s`) | Format | `init` | W36 Base (`87c2a81c`) | W42 (`fd465aea`) | Delta (`×`) | Rej % (4dp) | W42 `tx` `p50 / p99 / p999` (ms) |
|---|---|---:|---:|---:|---:|---:|---:|
| `values` `c=1, b=4096` (R1) | `json` | `100M` | 284,672.0 | **379,289.6** | **`+33.24%` (`1.33×`)** | `0.0000%` | 9.59 / 17.46 / 36.01 |
| `batcher` `p=32, b=256, c=8192` (R1) | `json` | `100M` | 544,846.1 | **682,369.1** | **`+25.24%` (`1.25×`)** | `0.0000%` | 10.67 / 34.44 / 94.14 |
| `batcher` `p=64, b=256, c=8192` | `json` | `100M` | 530,935.1 | **645,854.6** | **`+21.64%` (`1.22×`)** | `0.0000%` | 11.61 / 32.46 / 77.91 |
| `batcher` `p=16, b=128, c=4096` | `json` | `100M` | 462,515.2 | **505,779.2** | **`+9.35%` (`1.09×`)** | `0.0000%` | 6.67 / 27.25 / 52.93 |
| `batcher` `p=32, b=256, c=8192` | `template-v1` | `100M` | 294,740.2 | **308,121.1** | **`+4.54%` (`1.05×`)** | `0.0000%` | 23.10 / 83.98 / 418.70 |
| `batcher` `p=32, b=256, c=8192` (`or=0`) | `json` | `1M` | 152,171.9 | **168,326.3** | **`+10.62%` (`1.11×`)** | `0.5749%` | 45.48 / 98.37 / 109.33 |
| `batcher` `p=32, b=256, c=8192` (`or=2`) | `json` | `1M` | 186,750.7 | **204,262.0** | **`+9.38%` (`1.09×`)** | `0.5608%` | 37.51 / 111.30 / 532.25 |
| `batcher` `p=32, b=256, c=8192` (R2) | `json` | `100M` | 413,993.8 | **563,163.1** | **`+36.03%` (`1.36×`)** | `0.0000%` | 12.73 / 55.86 / 100.77 |
| `values` `c=1, b=4096` (R2) | `json` | `100M` | 247,808.0 | **323,584.0** | **`+30.58%` (`1.31×`)** | `0.0000%` | 11.32 / 19.17 / 63.49 |

*(20/20 cells — 18 alternating A/B + `w42_p32_diag` `539,168.2 TPS` and `w42_c1_diag` `324,608.0 TPS` — passed `balance_verified=true`, `observed_balance_sum == expected_balance_sum`, `failed=0`, `batches_failed=0`, `conflict_40001=0`, `other_errors=0`, and `ambiguous_commits=0`. Against unmatched historical `host111` TigerBeetle baselines, `p=32` R1 (`682.4K TPS`) is **`10.63×`** fresh TB (`64.2K`) / **`10.45×`** R1 peak (`65.3K`), and single-connection `c=1, b=4096` R1 (`379.3K TPS`) is **`5.91×`** fresh TB / **`5.81×`** R1 peak [`2.88×` unmatched `host111` PG16 `131.9K`].)*

- **5s diagnostic `pprof` activation proofs (`w42_p32_diag` `539,168.2 TPS` / `6.47` active cores = `32.36s / 5s`, `w42_c1_diag` `324,608.0 TPS` / `0.83` active cores = `4.17s / 5s`, `-mutex-profile-fraction 10`, vs Q9 Wave 36):**
  - **`p=32` `alloc_space` 5s delta:** `3,111.44 MB` (Q9) → **`809.37 MB` (`−74.0%`, `3.84×` fewer allocations)**. Top remaining sites (note `pprof` `diff_base` gross positive nodes exceed net delta when allocations shrink/GC between snapshots): `cowBulkInitPayloadEncoder` `255.56 MB`, `cowbtree.Map.allocItems` `237.41 MB`, `allocCowDeltaEntrySlab` `231.62 MB`, `codecWithDictionary` `62.55 MB`, `NewBoundedRetainingLargeEntries` `54 MB`, `buildCOWPrebuiltBulkForPrepare` `53.32 MB`.
  - **`p=32` `mutex` delay (`-mutex-profile-fraction 10`):** `9.61s` (Q9) → **`2.24s` (`−76.7%`, `4.29×` lower)** (`sync.(*Mutex).Unlock` `1.82s`, `runtime.unlock` `0.27s`, `RWMutex.Unlock` `0.08s` flat / `0.83s` cum). `block` delay: `471.70s` → **`441.50s` (`−6.4%`)**.
  - **`c=1` `alloc_space` 5s delta:** `1,551.20 MB` (Q9) → **`409.69 MB` (`−73.6%`, `3.79×` fewer allocations)**. Top remaining: `cowBulkInitPayloadEncoder` `66.48 MB`, `allocCowDeltaEntrySlab` `53.98 MB`, `tryExecDirectValuesIntDeltaRebaseUpdate.func10` `26.30 MB`.
  - **Eliminated targets (`0.00s`, absent in `pprof`):** `parseGenericOp`, `strconv.ParseInt`, `strconv.ParseUint`, `checkDocIntWidthBounds`, and `RowLockInfo` in `c=1`; `evalMultiDMLJoin`, `cowDeltaAdvanceFindSkip4`, `containsFoldASCII`, and `RowLockInfo` in `p=32`.

Full 20-cell table (including W36 latencies and `observed_min_balance`), binary SHA-256 digests, all 30 merged PR SHAs, deferred follow-up issues, and complete `pprof` top tables are archived in Section 44 of [`docs/history/WAVE_LOG.md`](docs/history/WAVE_LOG.md).

## Wave 43 & Waves 37–42 Follow-Ups (`host111` Alternating A/B, `tree-db/treedb@a01ce71e`)

Measured via alternating uninstrumented A/B runs comparing pre-Wave-43 (`6191b5e7`) against merged Wave 43 `main` (`a01ce71e`, 7 merged PRs: `W43-2` `#2456` `eac3bace`, `#2430` `#2459` `5e889cad`, `W43-1` `#2457` `f22f9c99`, `#2436` `#2458` `608c15d4`, `#2443` `#2463` `e1a2b85a`, `#2441` `#2461` `fb573d5c`, and `#2422+#2448` `#2460` `a01ce71e`) on 16-core AMD `host111` (Linux amd64, 29 GiB RAM, NVMe, `load1=3.46`, `26 GiB` available; `ENGINE = document`, durable local TCP, `-check-balances=true -guarded-rebase=true`, 100,000 accounts, Zipf `1.0`, `2s` warmup + `10s` test; `12s` diagnostic `pprof` runs separated with `-block-profile-rate 10000 -mutex-profile-fraction 10`, `5s` CPU / `allocs` windows).

**Correctness:** 20/20 cells passed `balance_verified=true`, `observed_balance_sum == expected_balance_sum`, `failed=0`, `batches_failed=0`, `conflict_40001=0`, `other_errors=0`, and `ambiguous_commits=0`.

| Workload (`host111`, `document`, Durable TCP, `bal_ok=true`, `10s`) | Format | `init` | Base (`6191b5e7`) | W43 (`a01ce71e`) | Delta | Rej % (4dp) | `tx` `p99` Base → W43 (ms) |
|---|---|---:|---:|---:|---:|---:|---:|
| `values` `c=1, b=4096` (R1) | `json` | `100M` | 374,784.0 | **376,012.8** | `+0.33%` | `0.0000%` | 18.82 → **17.17** (`p999` 37.00 → **26.18**) |
| `batcher` `p=32, b=256, c=8192` (R1) | `json` | `100M` | 688,913.5 | 666,425.7 | `−3.26%` | `0.0000%` | 34.59 → 36.29 |
| `batcher` `p=64, b=256, c=8192` | `json` | `100M` | 641,084.5 | 632,054.1 | `−1.41%` | `0.0000%` | 33.75 → **33.32** |
| `batcher` `p=16, b=128, c=4096` | `json` | `100M` | 531,417.6 | 530,432.0 | `−0.19%` | `0.0000%` | 28.66 → **26.69** |
| `batcher` `p=32, b=256, c=8192` | `template-v1` | `100M` | 293,870.3 | 293,390.3 | `−0.16%` | `0.0000%` | 160.65 → **144.10** |
| `batcher` `p=32, b=256, c=8192` (`or=0`) | `json` | `1M` | 171,024.0 | **171,312.2** | `+0.17%` | `0.5609%` | 99.30 → **97.30** |
| `batcher` `p=32, b=256, c=8192` (`or=2`) | `json` | `1M` | 221,952.8 | 219,210.6 | `−1.24%` | `0.5502%` | 95.81 → 97.61 (`p999` 147.55 → **127.44**) |
| `batcher` `p=32, b=256, c=8192` (R2) | `json` | `100M` | 498,852.1 | **521,233.0** | **`+4.49%`** | `0.0000%` | 63.43 → **53.71** (`p999` 966.26 → **109.12**) |
| `values` `c=1, b=4096` (R2) | `json` | `100M` | 317,030.4 | **323,584.0** | **`+2.07%`** | `0.0000%` | 41.47 → **19.80** |

- **Verified `pprof` wins (`w43_p32_diag` `474,112.2 TPS` vs `w42_p32_diag` `539,168.2 TPS`, exact `end - start` deltas):**
  - **`sql.tryFastFlatJSONGuardAndSingleIntIncIntoCore` (`W43-1` `#2457`):** **`655,379` `alloc_objects` (`20.06%` of total) → `0` (absent, `−100.0%`)**; total `p=32` `alloc_objects` dropped `3,266,403 →` **`2,027,081` (`−37.9%`, `1.61×` fewer objects)**.
  - **Real 5s `alloc_space` delta (`end - start`, correcting `pprof -diff_base`'s start-total display):** `1,459.40 MB` (`2,268.77 - 809.37`) → **`1,226.78 MB` (`1,953.32 - 726.54`, `−15.9%`)**.
  - **Live heap (`inuse_space` at `t=10s`):** `1,183.32 MB` → **`959.33 MB` (`−18.9%`)** — `cowBulkInitPayloadEncoder` `349.32 → 283.00 MB` (`−19.0%`), `cowbtree.Map.allocItems` `180.33 → 123.73 MB` (`−31.4%`), `allocCowDeltaEntrySlab` `184.10 → 107.69 MB` (`−41.5%`).
  - **Tail latency:** `p99` improved on **7/9 cells** (up to `−52.3%` on `c=1 R2`, `−15.3%` / `p999 −88.7%` on `p=32 R2`, `−29.2%` `p999` on `c=1 R1`), while raw steady-state TPS moved within the NVMe run-to-run variance band (`−3.26%` to `+4.49%`).
  - **Next concrete Wave 44 targets:** `sql/update_from_direct_values.go:839-841` (`pIDs`/`pDocs`/`pIdxs` worker slice allocations = `66.76 MB` in `c=1` `alloc_space`), and `cow_bulk.go:649` Fast path 1b (still combined on `<= 32 KiB` batches due to `retainedalloc.AllocationCharge`'s `+16` power-of-2 rounding boundary).

Full 20-cell table, binary SHA-256 digests, merged PR map, deferred non-blocking follow-ups (`#2462`, `#2464`, `#2465`, `#2466`), and `pprof` breakdowns are archived in Section 45 of [`docs/history/WAVE_LOG.md`](docs/history/WAVE_LOG.md).

## Wave 44 (`host111` Alternating A/B, `tree-db/treedb@7dbb0fa2`)

Measured via alternating uninstrumented A/B runs comparing `v0.1.26` (`112c58b1`) against merged Wave 44 `main` (`7dbb0fa2`, 4 merged PRs: `W44-2` `#2492` `d5e6ebc8`, `W44-4` `#2493` `5187891e`, `W44-1` `#2495` `7009632a`, `W44-3` `#2494` `7dbb0fa2`; `main` CI `53200063534` **success**) on 16-core AMD `host111` (Linux amd64, 29 GiB RAM, NVMe, `ENGINE = document`, durable local TCP, `-check-balances=true -guarded-rebase=true`, 100,000 accounts, Zipf `1.0`, `2s` warmup + `10s` test; `12s` diagnostic `pprof` runs separated).

**Correctness:** 20/20 cells passed `balance_ok=true`, `failed=0`, `batches_fail=0`, `conflict_40001=0`, `other=0`, and `ambiguous_commits=0`.

| Workload (`host111`, `document`, Durable TCP, `bal_ok=true`, `10s`) | Format | `init` | Base (`112c58b1`) | W44 (`7dbb0fa2`) | Delta | Rej % (4dp) | `tx` `p99` Base → W44 (ms) |
|---|---|---:|---:|---:|---:|---:|---:|
| `values` `c=1, b=4096` (R1) | `json` | `100M` | 374,784.0 | **381,747.2** | `+1.86%` | `0.0000%` | 18.10 → **16.81** |
| `batcher` `p=32, b=256, c=8192` (R1) | `json` | `100M` | 664,685.0 | **698,299.6** | **`+5.06%`** | `0.0000%` | 39.45 → **35.03** |
| `batcher` `p=64, b=256, c=8192` | `json` | `100M` | 641,906.1 | **674,247.1** | **`+5.04%`** | `0.0000%` | 33.62 → **32.57** |
| `batcher` `p=16, b=128, c=8192` | `json` | `100M` | 521,804.8 | 520,166.4 | `−0.31%` | `0.0000%` | 41.60 → 44.77 |
| `batcher` `p=32, b=256, c=8192` | `template-v1` | `100M` | 305,591.7 | **308,198.6** | `+0.85%` | `0.0000%` | 122.88 → **114.71** |
| `batcher` `p=32, b=256, c=8192` (`or=0`) | `json` | `1M` | 173,517.1 | **176,344.7** | `+1.63%` | `0.6080%` | 102.24 → **96.86** |
| `batcher` `p=32, b=256, c=8192` (`or=2`) | `json` | `1M` | 224,553.9 | **250,811.8** | **`+11.69%`** | `0.5899%` | 92.42 → **86.91** |
| `batcher` `p=32, b=256, c=8192` (R2) | `json` | `100M` | 679,257.2 | **703,504.9** | **`+3.57%`** | `0.0000%` | 34.22 → 34.79 (`p999` 97.33 → **77.04**) |
| `values` `c=1, b=4096` (R2) | `json` | `100M` | 378,060.8 | **381,747.2** | `+0.98%` | `0.0000%` | 17.01 → 17.56 (`p999` 27.94 → **24.04**) |

- **`w44_p32_diag` peak (`12s` under `pprof`):** **`708,340.9 TPS`** (`p50=10.31 ms`, `p99=33.09 ms`, `0.0000%` rej); `p=32` CPU saturation `5.38 → 8.52 / 16` cores (`+58.3%`); `zstd` CPU share `5.24% → 0.047%` (`−99.1%`); `resetHookState` `memclrHasPointers` `1.45% → 0.40%` (`−72.4%`); `txnKeyVerTable.grow` `242.24 MB` (`proto`) → `72.42 MB` (`−70.1%`).
- Full 20-cell table, isolated `-compression-goal` probe (`auto` `679.6K` vs `write-speed`/MinLZ `689.8K` vs `off`/raw `643.5K`), and deferred non-blocking `MEDIUM`s (`#2496`) are archived in Section 46 of [`docs/history/WAVE_LOG.md`](docs/history/WAVE_LOG.md).

## Wave 45 (`host111` Alternating A/B, `tree-db/treedb@6316c779`)

Measured via alternating uninstrumented A/B runs comparing Wave 44 (`7dbb0fa2`) against merged Wave 45 `main` (`6316c779`, 5 merged PRs: `W45-2` `#2530` `262b8b42`, `W45-1` `#2531` `4a52075f`, `W45-3` `#2534` `59946ca0`, `W45-5` `#2533` `78dcdf42`, `W45-4` `#2535` `6316c779`; `main` CI `53216151392` **success**) on 16-core AMD `host111` (started warm at `load1=4.15`, `ENGINE = document`, durable local TCP, `-check-balances=true -guarded-rebase=true`, 100,000 accounts, Zipf `1.0`, `2s` warmup + `10s` test; `12s` diagnostic `pprof` runs separated).

**Correctness:** 20/20 cells passed `balance_ok=true`, `failed=0`, `batches_fail=0`, `conflict_40001=0`, `other=0`, and `ambiguous_commits=0`.

| Workload (`host111`, `document`, Durable TCP, `bal_ok=true`, `10s`) | Format | `init` | Base (`7dbb0fa2`) | W45 (`6316c779`) | Delta | Rej % (4dp) | `tx` `p99` Base → W45 (ms) |
|---|---|---:|---:|---:|---:|---:|---:|
| `values` `c=1, b=4096` (R1) | `json` | `100M` | 382,976.0 | 381,337.6 | `−0.43%` | `0.0000%` | 17.19 → 17.77 (`p999` 32.15 → **29.39**) |
| `batcher` `p=32, b=256, c=8192` (R1) | `json` | `100M` | 702,044.4 | **705,760.3** | `+0.53%` | `0.0000%` | 31.29 → 33.68 |
| `batcher` `p=64, b=256, c=8192` | `json` | `100M` | 660,862.9 | **670,299.0** | `+1.43%` | `0.0000%` | 35.95 → **30.84** |
| `batcher` `p=16, b=128, c=8192` | `json` | `100M` | 521,868.8 | 503,731.2 | `−3.48%` | `0.0000%` | 44.02 → 47.09 |
| `batcher` `p=32, b=256, c=8192` | `template-v1` | `100M` | 309,328.3 | 282,924.1 | `−8.54%` | `0.0000%` | 86.35 → **64.01** |
| `batcher` `p=32, b=256, c=8192` (`or=0`) | `json` | `1M` | 180,677.5 | 154,657.6 | `−14.40%` | `0.5625%` | 98.41 → 243.76 |
| `batcher` `p=32, b=256, c=8192` (`or=2`) | `json` | `1M` | 154,293.2 | **200,384.7** | **`+29.87%`** | `0.5657%` | 323.43 → **106.17** |
| `batcher` `p=32, b=256, c=8192` (R2) | `json` | `100M` | 596,833.5 | 594,731.7 | `−0.35%` | `0.0000%` | 43.83 → 44.51 |
| `values` `c=1, b=4096` (R2) | `json` | `100M` | 260,096.0 | **325,632.0** | **`+25.20%`** | `0.0000%` | 44.01 → **19.29** (`p999` 817.48 → **39.78**) |

- **Verified `pprof` wins (`w45_p32_diag` / `w45_c1_diag` vs Wave 44 `7dbb0fa2`):** `txnInFlightTable.delHash` `0.74s → 0.00s` (absent), `txnKeyVerTable.getHash` `0.53s → 0.00s` (absent), `txnKeyVerTable.updateExistingHash` `2.82% → 1.71%` (`−39.4%` share), `txnKeyVerTable.grow` `72.42 MB` → absent from top 8, `allocPooledBatchSlice` `0.23s → 0.00s` (absent), `clearAndPromotePooledBatchSliceWithPool` `1.29% → 0.65%` (`−49.6%` share), `cowDeltaAdvanceFindSkip8Exact` `14.69% → 9.95%` on `c=1` (`−32.3%` share; absent from top 15 on `p=32`), and real 5s `p=32` `alloc_space` delta (`end - start`) `2,294.94 → 1,531.58 MB` (`−33.3%`).
- Full 20-cell table, microbenchmarks, thermal-drift caveat (`load1=4.15`, both engines dropped identically on R2), and deferred non-blocking `MEDIUM`/`P2`s (`#2536`) are archived in Section 47 of [`docs/history/WAVE_LOG.md`](docs/history/WAVE_LOG.md).

## Wave 46 (`host111` Alternating A/B, `tree-db/treedb@4f0adf5b`)

Measured via alternating uninstrumented A/B runs comparing Wave 45 (`6316c779`) against merged Wave 46 `main` (`4f0adf5b`, 5 merged PRs: `W46-3` `#2553` `6cd0d3a5`, `W46-4` `#2554` `52421878`, `W46-2` `#2552` `7ae1a7b5`, `W46-1` `#2555` `a0bcda78`, `W46-5` `#2557` `4f0adf5b`; `main` CI `53225410659` **success**) on 16-core AMD `host111` (started warm at `load1=4.16`, `ENGINE = document`, durable local TCP, `-check-balances=true -guarded-rebase=true`, 100,000 accounts, Zipf `1.0`, `2s` warmup + `10s` test; `12s` diagnostic `pprof` runs separated). Note 3 unrelated query-spill commits (`#2518`, `#2520`, `#2475`) sit between `6316c779` and `6cd0d3a5`.

**Correctness:** 20/20 cells passed `balance_ok=true`, `failed=0`, `batches_fail=0`, `conflict_40001=0`, `other=0`, and `ambiguous_commits=0`.

| Workload (`host111`, `document`, Durable TCP, `bal_ok=true`, `10s`) | Format | `init` | Base (`6316c779`) | W46 (`4f0adf5b`) | Delta | Rej % (4dp) | `tx` `p99` Base → W46 (ms) |
|---|---|---:|---:|---:|---:|---:|---:|
| `values` `c=1, b=4096` (R1) | `json` | `100M` | 377,651.2 | **387,891.2** | **`+2.71%`** | `0.0000%` | 17.22 → 18.59 (`p50` 9.59 → **9.24**) |
| `batcher` `p=32, b=256, c=8192` (R1) | `json` | `100M` | 702,343.3 | 699,051.1 | `−0.47%` | `0.0000%` | 31.74 → 35.71 (`p50` 10.41 → **10.30**) |
| `batcher` `p=64, b=256, c=8192` | `json` | `100M` | 671,054.0 | 661,851.0 | `−1.37%` | `0.0000%` | 35.47 → **34.87** |
| `batcher` `p=16, b=128, c=8192` | `json` | `100M` | 518,963.2 | **531,072.0** | **`+2.33%`** | `0.0000%` | 40.98 → **40.59** (`p999` 57.70 → **56.16**) |
| `batcher` `p=32, b=256, c=8192` | `template-v1` | `100M` | 316,042.5 | **316,355.7** | `+0.10%` | `0.0000%` | 101.64 → **59.50** (`p999` 580.57 → **373.16**) |
| `batcher` `p=32, b=256, c=8192` (`or=0`) | `json` | `1M` | 173,098.8 | 143,451.9 | `−17.13%` | `0.5319%` | 98.37 → 261.49 (`p999` 154.49 → 1,116.07) |
| `batcher` `p=32, b=256, c=8192` (`or=2`) | `json` | `1M` | 186,766.0 | **197,342.6** | **`+5.66%`** | `0.5686%` | 135.32 → 137.03 (`p999` 1,207.32 → **336.77**) |
| `batcher` `p=32, b=256, c=8192` (R2) | `json` | `100M` | 591,436.5 | 451,665.8* | `−23.63%` | `0.0000%` | 43.75 → 91.34 (`p999` 57.31 → 851.14) |
| `values` `c=1, b=4096` (R2) | `json` | `100M` | 337,100.8 | **340,377.6** | `+0.97%` | `0.0000%` | 18.59 → 19.25 (`p50` 10.90 → **10.80**) |

*\*Shared NVMe/thermal tail spike on warm `host111` (`load1=4.16`, `p50` unchanged `12.48 → 12.45 ms`, `p999 57.31 → 851.14 ms`); similar ~1s `p999` spikes appeared on both `w46_1m_or0` (`1,116.07 ms`) and `base_1m_or2` (`1,207.32 ms`).*

- **Verified `pprof` wins (`w46_p32_diag` / `w46_c1_diag` vs Wave 45 `6316c779`):** `cowDeltaAdvanceFindSkip8Exact` `430ms (9.95%) → 0.00ms` (absent) on `c=1` and `0.58s (1.80%) → 0.00s` (absent) on `p=32`, replaced by `cowBulkAdvanceFindSuffix8` (`140ms = 3.39%` `c=1`, `0.28s = 0.85%` `p=32`); `bigEndian.Uint64` `6.02% → absent` on `c=1` and `1.03s → 0.68s` (`−34.0%` CPU) on `p=32`; `cowReadWorkspace.codecWithDictionary` `112.35 MB → 0.00 MB` (absent; total `cowReadWorkspace` + `getCOWCodecBuf` `115.39 → 7.12 MB`, **`−93.8%`**); `cowbtree.searchStringBytesWithSkip` `1.59s → 1.30s` (`−18.2%` CPU) with `searchStringBytesFrom.func1` `0.16s → 0.00s` (absent); `sql.prepareInsertDocsWithConstraintsAndMetaWithSlab` `0.81s → 0.70s` (`−13.6%` CPU) on `p=32` (`appendDocCellJSON` `0.08s → 0.00s` and `resolveDocInsertRowIDInto` `0.03s → 0.00s` on `c=1`). Real 5s `alloc_space` deltas (`end - start`): `p=32` `1,531.58 → 1,850.52 MB` (`cowBuildBulkSuffix8WithSkip` adds `64.40 MB` alongside `cowBulkInitPayloadEncoder` `317.17 MB` and `allocCowDeltaEntrySlab` `277.36 MB`), `c=1` `265.35 → 269.48 MB` (`cowBuildBulkSuffix8WithSkip` `13.19 MB`).
- Full 20-cell table, binary SHA-256 digests, and deferred non-blocking `MEDIUM`/`P2`s (`#2556`) are archived in Section 48 of [`docs/history/WAVE_LOG.md`](docs/history/WAVE_LOG.md).

---

*Maintenance convention: on each new verification wave, update the numbers in this file in place and append the detailed wave dump to [`docs/history/WAVE_LOG.md`](docs/history/WAVE_LOG.md).*
