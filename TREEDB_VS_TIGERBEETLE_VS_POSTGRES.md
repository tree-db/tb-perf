# TreeDB (`origin/main`) vs TigerBeetle vs PostgreSQL (`tb-perf`)

Comparative double-entry bookkeeping benchmark report using [`softwaremill/tb-perf`](https://github.com/softwaremill/tb-perf) (`9ea633f`) against:

- **TreeDB `origin/main`:** `21869ef` (`perf(valuelog): damp sealed lazy-mmap evict/madvise thrash storm (#962) (#963)`)
  - **Embedded Go KV harness:** [`treedb-tbperf/main.go`](treedb-tbperf/main.go) (`ProfileCommandWALDurable` with fsync and `ProfileCommandWALRelaxed` without fsync)
  - **PG-wire v3 SQL server:** `cmd/treedb-pgwire` (`-default-engine row`, `-durability durable` and `-durability relaxed`)
- **TigerBeetle:** `ghcr.io/tigerbeetle/tigerbeetle:0.16.78` via `tb-perf` `coordinator`/`client` (`tigerbeetle-unofficial = "=0.14.28"`)
- **PostgreSQL:** `postgres:16` (`synchronous_commit=on`, `max_connections=200`, `shared_buffers=256MB`) via both `tb-perf` `coordinator`/`client` (`standard`, `atomic`, `batched`) and [`pgwire-bench/main.go`](pgwire-bench/main.go)

---

## Test Environment & Caveats

- **Host:** `host111` (`mikers@192.168.0.111`), 16c AMD, 29 GiB RAM, fast NVMe, Ubuntu (GCC 15.2.0, Go 1.26.0, Rust 1.98.1, Docker 29.8.2, Zig 0.14.1)
- **Lease:** Shared non-exclusive lease `clease_63ad0f9bb0da5ae6` (2 slots; `host171` held an exclusive benchmark lease at start). Background load on `host111` was light (`load1 ≈ 1.9–4.1`, `21–27 GiB` RAM available).
- **Important architectural parity note:**
  - **PostgreSQL (`tb-perf`)** and **TigerBeetle (`tb-perf`)** run inside local Docker containers with client-to-server IPC/loopback networking.
  - **TreeDB (`treedb-tbperf`)** runs **embedded in-process** (matching TreeDB's primary deployment model), using the exact same Zipfian account distribution (`zipf=1.0`), double-entry balance checks, transfer audit log writes, and `fsync` durability (`ProfileCommandWALDurable`).
  - **TreeDB PG-wire (`treedb-pgwire`)** vs **`postgres:16` (`pgwire-bench`)** is a **100% apples-to-apples TCP loopback SQL-over-PG-wire** comparison using the exact same client binary and SQL statements (`BEGIN; SELECT balance ... FOR UPDATE; UPDATE ...; INSERT INTO transfers ...; COMMIT;`).
- **Runs:** Each point is a single quick iteration (`runs=1`) as requested for fast cross-DB iteration (`warmup=5s`, `test=10s` for `c=4`; `warmup=5s`, `test=15s` for `c=64/512/4096`). For publication-grade claims, re-run with an exclusive host lease, `warmup=30s+`, `test=60s+`, and `runs=3`.

---

## Summary Headline

At peak tested concurrency (**`c=4096`**, 100k accounts, `zipf=1.0`, full `fsync` durability), for these tested configurations (see topology & write-work notes above):

- **TreeDB `durable_batched` (embedded, fsync):** **646,089.5 TPS** (`p50=5.04 ms`, `p99=12.77 ms`)
  - **11.8×** TigerBeetle (`54,862.5 TPS`, `p50=18.53 ms`, `p99=293.61 ms`) — embedded Go KV vs Dockerized VSR server
  - **64.2×** PostgreSQL `batched` (`10,063.5 TPS`, `p50=366.4 ms`, `p99=597.5 ms`) — embedded Go KV vs Dockerized PG server; **write-work caveat:** `treedb-tbperf` writes one audit record per successful transfer and coalesces account balance updates to one final `Set` per touched account per batch, whereas PostgreSQL's `batch_transfers` executes two `UPDATE` statements plus one `INSERT` inside a per-transfer PL/pgSQL subtransaction.
- **TreeDB `relaxed_batched` (embedded, WAL on, no fsync):** **938,710.3 TPS** (`p50=3.59 ms`, `p99=7.82 ms`)

---

## 1. Sanity Benchmarks (`c=4`, 1,000 accounts, `zipf=1.0`, 5s warmup / 10s test)

| Engine / Mode | Durability | TPS | Completed | Rejected | Rejected % | Failed | p50 | p95 | p99 | p999 | Avg Batch | Balance OK |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| TigerBeetle | fsync (VSR 1r) | **213.9** | 2,139 | 0 | 0.00% | 0 | 12.56 ms | 14.87 ms | 28.37 ms | 47.55 ms | — | ✅ |
| PostgreSQL `standard` (`FOR UPDATE`) | `synchronous_commit=on` | **1,284.8** | 12,848 | 0 | 0.00% | 0 | 1.64 ms | 3.32 ms | 5.83 ms | 13.67 ms | — | ✅ |
| PostgreSQL `atomic` | `synchronous_commit=on` | **1,362.8** | 13,628 | 0 | 0.00% | 0 | 1.64 ms | 2.97 ms | 4.73 ms | 12.34 ms | — | ✅ |
| PostgreSQL `batched` (`batch_transfers`) | `synchronous_commit=on` | **1,382.3** | 13,823 | 0 | 0.00% | 0 | 1.51 ms | 1.97 ms | 3.37 ms | 9.04 ms | — | ✅ |
| TreeDB `durable_single` (embedded) | `ProfileCommandWALDurable` | **1,664.8** | 16,648 | 0 | 0.00% | 0 | 1.94 ms | 5.48 ms | 7.62 ms | 17.88 ms | — | ✅ |
| TreeDB `durable_batched` (embedded, v2) | `ProfileCommandWALDurable` | **2,729.8** | 27,298 | 0 | 0.00% | 0 | 1.45 ms | 1.48 ms | 1.52 ms | 9.33 ms | 2.0 | ✅ |
| TreeDB `relaxed_batched` (embedded, v2) | `ProfileCommandWALRelaxed` | **148,868.2** | 1,463,519 | 25,163 | 1.69% | 0 | 8 µs | 66 µs | 71 µs | 228 µs | 1.3 | ✅ |

> **Note:** Rejected % is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values for `c=4` are `0.0000%` for all rows except `relaxed_batched` at `1.6903%`).
>
> **Note:** An initial `relaxed_batched` run (`v1`, `90,793.9 TPS`) caught a balance mismatch (`total=963,093,635` vs `1,000,000,000`) caused by buffer aliasing in `treedb-tbperf/main.go` (reusing stack buffers `kbuf`/`vbuf`/`tk`/`tv` across `b.Set` calls in the same batch). Allocating fresh slices per `b.Set` resolved it completely (`v2`, `balance_ok=true`, zero errors across all subsequent runs).

---

## 2. Concurrency Scaling Sweep (`100,000` accounts, `zipf=1.0`, 5s warmup / 15s test)

### `c=64`

| Engine / Mode | TPS | Completed | Rejected | Rejected % | Failed | p50 | p95 | p99 | p999 | Avg Batch | Disk | Balance OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| PostgreSQL `atomic` | **2,004.6** | 30,069 | 0 | 0.00% | 0 | 3.12 ms | 176.7 ms | 500.3 ms | 989.9 ms | — | — | ✅ |
| TigerBeetle | **2,970.4** | 44,556 | 0 | 0.00% | 0 | 14.16 ms | 19.37 ms | 19.87 ms | 19.99 ms | — | — | ⚠️* |
| PostgreSQL `batched` | **8,858.8** | 132,882 | 0 | 0.00% | 0 | 5.52 ms | 9.99 ms | 14.77 ms | 38.19 ms | — | — | ✅ |
| **TreeDB `durable_batched` (fsync)** | **39,369.1** | 589,079 | 1,457 | 0.25% | 0 | **1.53 ms** | **1.74 ms** | **4.37 ms** | **12.97 ms** | 32.3 | 128.6 MB | ✅ |
| **TreeDB `relaxed_batched` (WAL, no fsync)** | **227,572.2** | 3,391,518 | 22,065 | 0.65% | 0 | **203 µs** | **772 µs** | **2.17 ms** | **3.76 ms** | 12.7 | 824.5 MB | ✅ |

*Note: Rejected % is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values are `0.0000%`, `0.0000%`, `0.0000%`, `0.2467%`, and `0.6464%`).*

*\*`tbperf_tigerbeetle_data` Docker volume was not wiped between `c=4` (1k accounts) and `c=64` (100k accounts), so total balance was `101e9` instead of `100e9` (exact `+1e9` leftover from the sanity run). Volume was wiped cleanly before `c=512` and `c=4096`.*

### `c=512`

| Engine / Mode | TPS | Completed | Rejected | Rejected % | Failed | p50 | p95 | p99 | p999 | Avg Batch | Disk | Balance OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| TigerBeetle | **11,194.5** | 167,918 | 0 | 0.00% | 0 | 32.42 ms | 49.79 ms | 443.97 ms | 494.40 ms | — | — | ✅ |
| PostgreSQL `batched` | **21,316.4** | 319,127 | 619 | 0.19% | 0 | 19.30 ms | 29.63 ms | 50.43 ms | 72.54 ms | — | — | ✅ |
| **TreeDB `durable_batched` (fsync)** | **128,181.8** | 1,911,720 | 11,007 | 0.57% | 0 | **4.17 ms** | **5.57 ms** | **8.28 ms** | **13.80 ms** | 494.3 | 128.5 MB | ✅ |
| **TreeDB `relaxed_batched` (WAL, no fsync)** | **657,329.7** | 9,789,762 | 70,184 | 0.71% | 0 | **645 µs** | **883 µs** | **1.46 ms** | **4.38 ms** | 415.9 | 608.3 MB | ✅ |

*Note: Rejected % is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values are `0.0000%`, `0.1936%`, `0.5725%`, and `0.7118%`).*

### `c=4096`

| Engine / Mode | TPS | Completed | Rejected | Rejected % | Failed | p50 | p95 | p99 | p999 | Avg Batch | Disk | Balance OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| PostgreSQL `batched` | **10,063.5** | 150,953 | 0 | 0.00% | 0 | 366.4 ms | 552.3 ms | 597.5 ms | 894.6 ms | — | — | ✅ |
| TigerBeetle | **54,862.5** | 819,024 | 3,913 | 0.48% | 0 | 18.53 ms | 268.04 ms | 293.61 ms | 299.36 ms | — | — | ✅ |
| **TreeDB `durable_batched` (fsync)** | **646,089.5** | 9,620,040 | 71,302 | 0.74% | 0 | **5.04 ms** | **8.36 ms** | **12.77 ms** | **25.50 ms** | 4,019.6 | 352.8 MB | ✅ |
| **TreeDB `relaxed_batched` (WAL, no fsync)** | **938,710.3** | 13,977,074 | 103,581 | 0.74% | 0 | **3.59 ms** | **5.83 ms** | **7.82 ms** | **17.98 ms** | 3,243.6 | 460.6 MB | ✅ |

*Note: Rejected % is calculated as `Rejected / (Completed + Rejected)` (rounded to two decimal places; exact values are `0.0000%`, `0.4755%`, `0.7357%`, and `0.7356%`).*

### Throughput Scaling Overview (Durable Modes, TPS)

| Concurrency | PostgreSQL `batched` | TigerBeetle | TreeDB `durable_batched` | TreeDB / TB | TreeDB / PG |
|---:|---:|---:|---:|---:|---:|
| `c=4` (1k accts) | 1,382 | 214 | 2,730 | **12.8×** | **2.0×** |
| `c=64` (100k accts) | 8,859 | 2,970 | 39,369 | **13.3×** | **4.4×** |
| `c=512` (100k accts) | 21,316 | 11,195 | 128,182 | **11.5×** | **6.0×** |
| `c=4096` (100k accts) | 10,064 | 54,862 | 646,090 | **11.8×** | **64.2×** |

---

## 3. PG-Wire Interface Matrix (`treedb-pgwire` vs `postgres:16`)

### 3a. Apples-to-Apples Plain SQL over TCP Loopback (`pgwire-bench`)

Exact same zero-dependency Go PG-wire v3 client executing `BEGIN; SELECT balance FROM accounts WHERE id = $first FOR UPDATE; SELECT balance FROM accounts WHERE id = $second FOR UPDATE; UPDATE ...; UPDATE ...; INSERT INTO transfers ...; COMMIT;` (7 round-trips per transfer):

| Backend | Concurrency | Accounts | TPS | Completed | Failed / Aborts* | p50 | p95 | p99 | p999 | Balance OK |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `treedb-pgwire` (`durable`, row engine) | 4 | 1k | **209.4** | 2,094 | 371 | 16.10 ms | 27.33 ms | 33.92 ms | 43.88 ms | ✅ |
| `postgres:16` (`synchronous_commit=on`) | 4 | 1k | **2,168.7** | 21,687 | 0 | 1.45 ms | 3.63 ms | 5.08 ms | 13.23 ms | ✅ |
| `treedb-pgwire` (`relaxed`, row engine) | 4 | 1k | **6,043.0** | 60,430 | 10,878 | 527 µs | 789 µs | 1.26 ms | 6.55 ms | ✅ |
| `treedb-pgwire` (`durable`, row engine) | 64 | 100k | **245.5** | 3,683 | 2,197 | 144.2 ms | 219.9 ms | 263.7 ms | 363.7 ms | ✅ |
| `postgres:16` (`synchronous_commit=on`) | 64 | 100k | **2,113.7** | 31,705 | 0 | 4.16 ms | 190.8 ms | 541.4 ms | 958.7 ms | ✅ |
| `treedb-pgwire` (`relaxed`, row engine) | 64 | 100k | **5,605.5** | 84,083 | 50,453 | 6.72 ms | 10.72 ms | 16.30 ms | 52.60 ms | ✅ |

*\*`pgwire-bench` aggregates all failed attempts into `failed`; the baseline runs recorded `first_error: pg error: collections: transaction write conflict`.*

**Key findings for `treedb-pgwire`:**
1. **Aggregate balance preservation under contention:** Every single run (`c=4` and `c=64`, both `durable` and `relaxed`) preserved `SUM(balance) == num_accounts * initial_balance` (`balance_ok=true`). *(Note: verifying `SUM(balance)` alone does not reconcile individual account deltas against committed `transfers` rows.)*
2. **Tail latency at `c=64` (outcome qualification):** Latency histograms record completed transfers (and insufficient-balance rejections) only — failed/aborted write-conflict attempts are **excluded** from the quoted percentiles. `treedb-pgwire` `durable` recorded `2,197` write-conflict aborts (`37.4%` of attempts) vs `0` for `postgres:16`, so its lower `p99` (`263.7 ms` vs `541.4 ms`) and `p999` (`363.7 ms` vs `958.7 ms`) apply only to **committed** transfers; future runs should report latency segmented by outcome (committed vs aborted).
3. **Throughput gap vs native embedded TreeDB:** Under `treedb-pgwire` `durable`, throughput flatlined at `209–245 TPS` due to:
   - Per-transaction `fsync` serialization behind `m.txnCommitMu` (`collections/txn_mvcc.go:1376-1377`) preventing `engine/kv/command_wal_group_commit.go` from batching across sessions.
   - An extra standalone `fdatasync` per `BIGSERIAL` `INSERT` inside `sql/dml.go:2950-2982, 3089-3147` (`2.10×` `fdatasync/tx` confirmed via `strace`).
   - Optimistic `collections: transaction write conflict` aborts (`15–37%` of attempts under Zipfian hot-account contention across a 7-roundtrip `BEGIN..COMMIT` window).

### 3b. Compatibility Test: `tb-perf` Rust Client (`tokio-postgres`) vs `treedb-pgwire`

Tested the unmodified `tb-perf` Rust client (`./target/release/client`) and `scripts/init-postgresql.sql` against `treedb-pgwire`:

- **Connection & pooling (`deadpool-postgres` + `tokio-postgres`):** ✅ Connected cleanly, pre-warmed pool, issued `BEGIN; SET TRANSACTION ISOLATION LEVEL READ COMMITTED; SELECT transfer(...); COMMIT`.
- **DDL (`scripts/init-postgresql.sql`):**
  - `CREATE TABLE accounts`: ✅ `CREATE TABLE`
  - `CREATE TABLE transfers`: ✅ `CREATE TABLE`
  - `CREATE INDEX` (×3): ✅ `CREATE INDEX`
  - `CREATE OR REPLACE FUNCTION transfer(...) / transfer_atomic(...) / batch_transfers(...)`: ❌ `ERROR: treedb/sql: unsupported SQL construct: CREATE FUNCTION ... LANGUAGE plpgsql is not supported`
- **Workload execution:** ❌ `ERROR: query: unsupported plan: unsupported function "TRANSFER"` (because PL/pgSQL procedures could not be created).

---

## Artifacts

All raw JSON outputs are saved locally in [`results/`](results/):

- **TreeDB embedded (`treedb-tbperf`):** `sanity-treedb-*.json`, `c64-treedb-*.json`, `c512-treedb-*.json`, `c4096-treedb-*.json`
- **PostgreSQL (`tb-perf` coordinator):** `run_20261222_193234` (`c=4` standard), `run_20261222_193546` (`c=4` atomic), `run_20261222_193616` (`c=4` batched), `run_20261222_194053` (`c=64` atomic), `run_20261222_194133` (`c=64` batched), `run_20261222_194409` (`c=512` batched), `run_20261222_194648` (`c=4096` batched)
- **TigerBeetle (`tb-perf` coordinator):** `run_20261222_193704` (`c=4`), `run_20261222_193952` (`c=64`), `run_20261222_194310` (`c=512`), `run_20261222_194548` (`c=4096`)
- **PG-wire SQL (`pgwire-bench`):** `pgwire-sanity-treedb-*.json`, `pgwire-treedb-*.json`, `pgwire-sanity-postgres16-c4.json`, `pgwire-postgres16-c64.json`
