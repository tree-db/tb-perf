# Pipelined / Batched Durable TCP Benchmark (`pgwire-pipeline-bench`)

This document describes the standalone **batched / pipelined durable TCP** benchmark harness ([`pgwire-pipeline-bench/`](pgwire-pipeline-bench/)) added for [`tree-db/treedb#1024`](https://github.com/tree-db/treedb/issues/1024) (parent tracker [`tree-db/treedb#1019`](https://github.com/tree-db/treedb/issues/1019)) and extended with `-mode batcher` in [`tree-db/treedb#1155`](https://github.com/tree-db/treedb/issues/1155) ([`tree-db/tb-perf#6`](https://github.com/tree-db/tb-perf/pull/6)).

For the latest frozen Wave 17 `host111` results (`tree-db/treedb#1622` / `#1627`, `treedb@65f08dd6`, `tb-perf@47562ff8`, `c = 1..4096`, 93 verified JSONs + verified `tb_c4096.log`, `treedb-pgwire` vs `postgres:16` vs `tigerbeetle:0.16.78`, **`112.8k` ATH checked headline (`1.50×` PG16 / `2.48×` fresh TB `45.4k`)** / **`203.5k` unchecked batcher ATH** / **`100.4k` `values fast c=1, b=256` ATH** / **`27.2k` durable (`6.43×` PG16) & `33.4k` fast 1-tx-per-SQL**, **`P4` `alloc_objects` `-44.0%` (`12.9 objs/op`, `3.91 KiB/op`, `0.80%` GC!)**, **`slices.Clone`/`CaptureNativeSemanticState`/`acquireBorrowedMaterializer`/`buildDirectBufferedPrimaryRootEntriesInto` ALL → `0` (`ABSENT`)**, `acquireExternal` **`-76.5%`**, `P3` `alloc_space` **`-10.8%`**, `strace -f` durability audit, and separated embedded reference `668.3k` durable / `1.04M` relaxed batched), see **[`TREEDB_VS_TIGERBEETLE_VS_POSTGRES.md` Section 21](TREEDB_VS_TIGERBEETLE_VS_POSTGRES.md#21-wave-17-full-local-tcp-matrix-1622--1627-treedb65f08dd6-tb-perf47562ff8-exclusive-host111)** (Wave 16 baseline in **[Section 20](TREEDB_VS_TIGERBEETLE_VS_POSTGRES.md#20-wave-16-full-local-tcp-matrix-1606--1611-treedb15b26c8e-tb-perfa4ba3fd9-exclusive-host111)**, Wave 15 baseline in **[Section 19](TREEDB_VS_TIGERBEETLE_VS_POSTGRES.md#19-wave-15-full-local-tcp-matrix-1571--1576-treedb190298cb-tb-perf3e90df2b-exclusive-host111)**, Wave 14 baseline in **[Section 18](TREEDB_VS_TIGERBEETLE_VS_POSTGRES.md#18-wave-14-full-local-tcp-matrix-1553--1558-treedbfbec23b1-tb-perf5f3932d8-exclusive-host111)**, Wave 13 baseline in **[Section 17](TREEDB_VS_TIGERBEETLE_VS_POSTGRES.md#17-wave-13-full-local-tcp-matrix-1536--1541-treedbb6346dcf-tb-perf87a1aba2-exclusive-host111)**, Wave 12 baseline in **[Section 16](TREEDB_VS_TIGERBEETLE_VS_POSTGRES.md#16-wave-12-full-local-tcp-matrix-1508--1513-treedbe10ff455-tb-perf123df55a-exclusive-host111)**, Wave 11 baseline in **[Section 15](TREEDB_VS_TIGERBEETLE_VS_POSTGRES.md#15-wave-11-full-local-tcp-matrix-1487--1492-treedb8e60714f-tb-perf923a2b58-exclusive-host111)**, Wave 10 baseline in **[Section 14](TREEDB_VS_TIGERBEETLE_VS_POSTGRES.md#14-wave-10-full-local-tcp-matrix-1465--1471-treedb65e5f126-tb-perf53093180-exclusive-host111)**, Wave 9 baseline in **[Section 13](TREEDB_VS_TIGERBEETLE_VS_POSTGRES.md#13-wave-9-full-local-tcp-matrix-1430--1437-treedbbb83d9d5-tb-perf19c875a5-exclusive-host111)**, Wave 8 baseline in **[Section 12](TREEDB_VS_TIGERBEETLE_VS_POSTGRES.md#12-wave-8-full-local-tcp-matrix-1406--1414-treedb6a11f34d-tb-perf23b7abb4-exclusive-host111)**, Wave 7 baseline in **[Section 11](TREEDB_VS_TIGERBEETLE_VS_POSTGRES.md#11-wave-7-full-local-tcp-matrix-1380--1387-treedb9948ac79-tb-perf61d2337d-exclusive-host111)**, Wave 6 baseline in **[Section 10](TREEDB_VS_TIGERBEETLE_VS_POSTGRES.md#10-wave-6-full-local-tcp-matrix-1337--1344-treedb9929a2df-tb-perf56474af3-exclusive-host111)**, Wave 5 baseline in **[Section 9](TREEDB_VS_TIGERBEETLE_VS_POSTGRES.md#9-wave-5-full-local-tcp-matrix-1286--1293-treedb9aa60429-tb-perf5be2d929-exclusive-host111)**, Wave 4 baseline in **[Section 8](TREEDB_VS_TIGERBEETLE_VS_POSTGRES.md#8-wave-4-full-local-tcp-matrix-1256--1263-treedb21f040fb-tb-perf3570619-exclusive-host111)**, Wave 3 baseline in **[Section 7](TREEDB_VS_TIGERBEETLE_VS_POSTGRES.md#7-wave-3-full-local-tcp-matrix-1149--1156-treedbd4f87f69-tb-perfeb863ff4-exclusive-host111)**).

It exists so that `tb-perf` keeps **apples-to-apples** comparisons strictly separated instead of mixing single-statement TCP transactions with batched RPC engines.

---

## Benchmark Classes

| Class | Harness | Transport | Transfers per Sync Epoch | Typical Comparable |
|---|---|---|---:|---|
| **1. 1-tx-per-SQL durable TCP** | [`pgwire-bench/`](pgwire-bench/) | TCP loopback (PG-wire v3, simple query) | `1` (7 RTTs/tx) | `treedb-pgwire` vs `postgres:16` |
| **2. Batched / pipelined durable TCP** | [`pgwire-pipeline-bench/`](pgwire-pipeline-bench/) | TCP loopback (PG-wire v3, simple multi-row or extended-query pipeline) | `batch_size` (e.g. `16`, `64`, `256`, `1024`) | `treedb-pgwire` vs `postgres:16` (amortized like TigerBeetle RPC batching) |
| **3. Embedded Go KV** | [`treedb-tbperf/`](treedb-tbperf/) | In-process (no TCP) | adaptive batch (up to `c`) | Embedded TreeDB ceiling (`ProfileCommandWALDurable` / `ProfileCommandWALRelaxed`) |
| **Reference: Batched VSR RPC** | `tb-perf` Rust client | TCP loopback (TigerBeetle RPC) | up to `8,190` transfers/RPC | `tigerbeetle:0.16.78` (`16k–65k TPS` at `c=256..4096`) |

> **Why this matters:** TigerBeetle's `tb-perf` client packs up to **8,190 transfers per RPC**, amortizing consensus and `fdatasync` across thousands of transfers. A 1-tx-per-SQL PG-wire client pays one sync epoch per transfer (~3.2k TPS on `treedb-pgwire` / ~2.1k TPS on `postgres:16`). Comparing those directly conflates client batching with engine durability overhead. `pgwire-pipeline-bench` gives both `treedb-pgwire` and `postgres:16` an explicit, identically measured batched/pipelined TCP mode.

---

## Modes

`pgwire-pipeline-bench` is a zero-dependency Go PG-wire v3 client supporting four modes via `-mode`:

### 1. `multi-row` (default)
- Uses the PG-wire v3 simple query (`Q`) protocol.
- Executes each batch of `B = -batch-size` transfers inside a single `BEGIN; ...; COMMIT;` transaction:
  1. `BEGIN`
  2. `SELECT id, balance FROM accounts WHERE id IN (<sorted unique IDs>) ORDER BY id FOR UPDATE`
  3. Evaluates transfers sequentially in memory against locked balances: rejects any transfer where `src_balance < amount`, and coalesces net balance deltas per touched account (omitting zero-delta accounts).
  4. Sends coalesced `UPDATE accounts SET balance = balance ± delta WHERE id = ...` statements plus a single multi-row `INSERT INTO transfers (source_id, dest_id, amount) VALUES (...),(...)` for all accepted transfers.
  5. `COMMIT` (one durable sync epoch for the entire batch).

### 2. `pipeline`
- Uses the PG-wire v3 **extended-query protocol** (`Parse`, `Bind`, `Execute`, `Sync`) with prepared statements (`tx_begin`, `tx_commit`, `sel_bal`, `upd_bal_add`, `upd_bal_sub`, `ins_tx`).
- Executes each batch in **2 pipelined `Sync` round-trips** inside a single explicit transaction:
  1. **Round 1:** Pipelines `BEGIN` + `sel_bal` for every unique sorted account ID + `Sync`. Because `BEGIN` executes first inside the pipeline, both `postgres:16` and `treedb-pgwire` promote the implicit transaction into an explicit transaction that remains open after `Sync`.
  2. Evaluates transfers sequentially in memory against locked balances (preserving exact non-negative balance semantics without risking a blind debit/credit split).
  3. **Round 2:** Pipelines all coalesced `upd_bal_add`/`upd_bal_sub` + `ins_tx` + `COMMIT` + `Sync` (one durable sync epoch for the entire batch).

### 3. `values` (PK point-lookup `UPDATE ... FROM (VALUES ...)`)
- Uses the PG-wire v3 simple query (`Q`) protocol to unlock the `125.7×` PK-point-lookup fast path merged in [`tree-db/treedb#1093`](https://github.com/tree-db/treedb/pull/1093).
- Coalesces every batch into **unique sorted `(acct_id, net_delta)`** pairs (omitting zero-delta accounts). Because PostgreSQL `UPDATE ... FROM` has first-match semantics on duplicate join keys, client-side coalescing guarantees exact conservation of funds on both `treedb-pgwire` and `postgres:16`.
- Supports `-check-balances=true|false` (default `true`):
  - **`-check-balances=true` (3 DML statements/batch):**
    1. `BEGIN`
    2. `SELECT id, balance FROM accounts WHERE id IN (<sorted unique IDs>) ORDER BY id FOR UPDATE`
    3. `UPDATE accounts SET balance = balance + v.delta FROM (VALUES (id1,d1),(id2,d2),...) AS v(id, delta) WHERE accounts.id = v.id; INSERT INTO transfers (source_id, dest_id, amount) VALUES (...),(...)`
    4. `COMMIT`
    (Reduces statement count from `O(batch_size)` individual `UPDATE`s to **3 SQL statements total** regardless of batch size.)
  - **`-check-balances=false` (2 DML statements in 1 round-trip):**
    1. `BEGIN; UPDATE accounts SET balance = balance + v.delta FROM (VALUES (id1,d1),(id2,d2),...) AS v(id, delta) WHERE accounts.id = v.id; INSERT INTO transfers (source_id, dest_id, amount) VALUES (...),(...); COMMIT`
    (Pure delta-batched throughput testing against TigerBeetle RPC batching without a read-modify-write pre-check.)

### 4. `batcher` (concurrent client-side micro-batcher)
- Models `c = 1..4096` concurrent caller goroutines (`-concurrency`) coalesced onto `-pool-conns` (default `4`, `>= 1`) persistent backend PG-wire connections executing the exact same engine-neutral `values` SQL (`BEGIN; ...; UPDATE accounts ... FROM (VALUES ...); INSERT INTO transfers ... VALUES ...; COMMIT`) against both `treedb-pgwire` and `postgres:16`.
- Existing `-mode values`, `-mode pipeline`, and `-mode multi-row` remain completely unchanged so pure server-side `c > 1` conflict resolution can be measured separately from client-side micro-batching.
- **Flags:**
  - `-concurrency`: number of independent caller goroutines (each samples 1 transfer per op, reuses a pre-allocated request/completion struct with zero channel-per-op allocations, and blocks until its containing batch commits).
  - `-pool-conns`: number of persistent backend SQL connection flushers draining the batcher queue (default `4`, validated `>= 1`).
  - `-batch-size`: maximum caller requests coalesced into one `values` transaction (default `64`, e.g. `256` / `1024` / `4096`, validated `>= 1`).
  - `-batch-linger`: maximum linger wait for a **partial** batch (default `100us`, validated `>= 0`).
    - **Work-conserving immediate flush:** full batches (`len(batch) == batch_size`) flush immediately with zero timer sleep. When `-batch-linger=0`, partial batches also flush immediately.
    - A single collector lock ensures arriving requests coalesce into one partial batch rather than fragmenting across `-pool-conns`.
- **Timing boundary & per-caller attribution:**
  - Caller latency (`latency_per_transfer`, `latency_committed`, `latency_rejected`, `latency_failed`) measures true end-to-end duration from `t0` **before enqueue** into the micro-batcher until `tDone` **after durable batch `COMMIT` ACK** (never dividing batch time away and never including post-failure `ROLLBACK`/reconnect).
  - `latency_per_batch` records backend transaction execution time per flushed batch.
  - With `-check-balances=true` (**TigerBeetle overdraft parity**), `planBatch` records a per-item `acceptedMask` so mixed `completed` and `rejected` transfers within the same committed batch attribute accurately to each caller and match `rejected_pct` / `rejected_pct_exact`.
  - With `-check-balances=false` (**unchecked ledger upper bound**), the `SELECT ... FOR UPDATE` pre-check is skipped; JSON explicitly reports `"check_balances":false` alongside `pool_conns` and `batch_linger_us` (`omitempty`).
  - On batch failure, the flusher fans out the error and classification (`conflict_40001`, `backpressure_errors`, `other_errors`, `ambiguous_commits`) to all callers in the batch and then runs `ROLLBACK`/reconnect.
- **Shutdown hygiene:** Once `stop` is set, callers stop submitting and the queue closes so flushers drain already-enqueued requests (or cancel them cleanly if the backend socket broke during shutdown) before `SELECT SUM(balance) FROM accounts` verifies conservation.

---

## Output Metrics & Verification

Every run prints a single summary line to stdout and optionally writes structured JSON via `-output <path>`:

- **Throughput & batching:** `tps`, `batch_size`, `effective_batch_size` (`(completed + rejected) / batches_completed`), `pool_conns` (batcher mode, `omitempty`), `batch_linger_us` (batcher mode, `omitempty`), `batches_completed`, `batches_failed`.
- **Outcome accounting:**
  - `completed` (accepted transfers committed)
  - `rejected` (transfers rejected for insufficient funds)
  - `rejected_pct` (`rejected / (completed + rejected) * 100`, rounded to 2 decimal places)
  - `rejected_pct_exact` (rounded to 4 decimal places)
  - `failed` (transfers in failed batches)
  - `conflict_40001` (serialization / write-conflict failures, SQLSTATE `40001` or fallback message match)
  - `backpressure_errors` (retryable `XX000` / `immutable memtable capacity exhausted` backpressure errors, surfaced cleanly without corrupting `balance_verified`)
  - `other_errors` (all remaining failures)
  - `ambiguous_commits` (batches whose `COMMIT` failed on a broken wire connection)
- **Latency (microseconds):**
  - `latency_p50_us`, `latency_p95_us`, `latency_p99_us`, `latency_p999_us` (per-transfer)
  - `latency_per_transfer`: `{count, p50_us, p95_us, p99_us, p999_us}`
  - `latency_per_batch`: `{count, p50_us, p95_us, p99_us, p999_us}`
  - `latency_committed`, `latency_rejected`, `latency_failed`: outcome-segmented per-transfer latencies
- **Invariant check:** Programmatically executes `SELECT SUM(balance) FROM accounts` after measurement and exits non-zero if `balance_verified` is `false` (`observed_balance_sum != num_accounts * initial_balance`).

---

## Reproducible Commands

Build the binary:

```bash
cd pgwire-pipeline-bench
go build -o pgwire-pipeline-bench .
```

### Against `treedb-pgwire` (durable)

```bash
# Multi-row SQL batch (batch=64, c=64, 100k accounts, zipf=1.0)
./pgwire-pipeline-bench \
  -addr 127.0.0.1:15432 \
  -label treedb_pgwire_durable_multirow_b64 \
  -mode multi-row \
  -batch-size 64 \
  -concurrency 64 \
  -num-accounts 100000 \
  -zipf 1.0 \
  -warmup-secs 5 \
  -test-secs 15 \
  -reset \
  -output results/treedb_multirow_b64_c64.json

# Extended-query pipeline (batch=256, c=64, 100k accounts, zipf=1.0)
./pgwire-pipeline-bench \
  -addr 127.0.0.1:15432 \
  -label treedb_pgwire_durable_pipeline_b256 \
  -mode pipeline \
  -batch-size 256 \
  -concurrency 64 \
  -num-accounts 100000 \
  -zipf 1.0 \
  -warmup-secs 5 \
  -test-secs 15 \
  -reset \
  -output results/treedb_pipeline_b256_c64.json

# UPDATE ... FROM (VALUES ...) with balance checks (3 DML statements/batch)
./pgwire-pipeline-bench \
  -addr 127.0.0.1:15432 \
  -label treedb_pgwire_durable_values_checked_b64 \
  -mode values \
  -check-balances=true \
  -batch-size 64 \
  -concurrency 64 \
  -num-accounts 100000 \
  -zipf 1.0 \
  -warmup-secs 5 \
  -test-secs 15 \
  -reset \
  -output results/treedb_values_checked_b64_c64.json

# UPDATE ... FROM (VALUES ...) pure 2-statement delta batch (1 round-trip)
./pgwire-pipeline-bench \
  -addr 127.0.0.1:15432 \
  -label treedb_pgwire_durable_values_unchecked_b256 \
  -mode values \
  -check-balances=false \
  -batch-size 256 \
  -concurrency 64 \
  -num-accounts 100000 \
  -zipf 1.0 \
  -warmup-secs 5 \
  -test-secs 15 \
  -reset \
  -output results/treedb_values_unchecked_b256_c64.json

# Pooled client-side micro-batcher with balance checks (TigerBeetle overdraft parity)
./pgwire-pipeline-bench \
  -addr 127.0.0.1:15432 \
  -label treedb_pgwire_durable_batcher_checked_p4_b1024 \
  -mode batcher \
  -check-balances=true \
  -pool-conns 4 \
  -batch-linger 100us \
  -batch-size 1024 \
  -concurrency 512 \
  -num-accounts 100000 \
  -zipf 1.0 \
  -warmup-secs 5 \
  -test-secs 15 \
  -reset \
  -output results/treedb_batcher_checked_p4_b1024_c512.json

# Pooled client-side micro-batcher without balance checks (unchecked ledger upper bound)
./pgwire-pipeline-bench \
  -addr 127.0.0.1:15432 \
  -label treedb_pgwire_durable_batcher_unchecked_p4_b1024 \
  -mode batcher \
  -check-balances=false \
  -pool-conns 4 \
  -batch-linger 100us \
  -batch-size 1024 \
  -concurrency 512 \
  -num-accounts 100000 \
  -zipf 1.0 \
  -warmup-secs 5 \
  -test-secs 15 \
  -reset \
  -output results/treedb_batcher_unchecked_p4_b1024_c512.json
```

### Against `postgres:16` (`synchronous_commit=on`)

```bash
# Multi-row SQL batch (batch=64, c=64, 100k accounts, zipf=1.0)
./pgwire-pipeline-bench \
  -addr 127.0.0.1:5432 \
  -label postgres16_durable_multirow_b64 \
  -mode multi-row \
  -batch-size 64 \
  -concurrency 64 \
  -num-accounts 100000 \
  -zipf 1.0 \
  -warmup-secs 5 \
  -test-secs 15 \
  -reset \
  -output results/pg16_multirow_b64_c64.json

# Extended-query pipeline (batch=256, c=64, 100k accounts, zipf=1.0)
./pgwire-pipeline-bench \
  -addr 127.0.0.1:5432 \
  -label postgres16_durable_pipeline_b256 \
  -mode pipeline \
  -batch-size 256 \
  -concurrency 64 \
  -num-accounts 100000 \
  -zipf 1.0 \
  -warmup-secs 5 \
  -test-secs 15 \
  -reset \
  -output results/pg16_pipeline_b256_c64.json

# UPDATE ... FROM (VALUES ...) with balance checks (3 DML statements/batch)
./pgwire-pipeline-bench \
  -addr 127.0.0.1:5432 \
  -label postgres16_durable_values_checked_b64 \
  -mode values \
  -check-balances=true \
  -batch-size 64 \
  -concurrency 64 \
  -num-accounts 100000 \
  -zipf 1.0 \
  -warmup-secs 5 \
  -test-secs 15 \
  -reset \
  -output results/pg16_values_checked_b64_c64.json

# UPDATE ... FROM (VALUES ...) pure 2-statement delta batch (1 round-trip)
./pgwire-pipeline-bench \
  -addr 127.0.0.1:5432 \
  -label postgres16_durable_values_unchecked_b256 \
  -mode values \
  -check-balances=false \
  -batch-size 256 \
  -concurrency 64 \
  -num-accounts 100000 \
  -zipf 1.0 \
  -warmup-secs 5 \
  -test-secs 15 \
  -reset \
  -output results/pg16_values_unchecked_b256_c64.json
```

Sweep `-batch-size` across `16`, `64`, `256`, `1024` to characterize the sync-amortization vs lock-contention curve.

---

## Honest Caveats

1. **Batch size & contention:** Larger batches amortize `fsync` and RTTs better, but hold `FOR UPDATE` row locks across more accounts simultaneously. Under heavy Zipfian skew (`zipf=1.0`), high `-batch-size` + high `-concurrency` increases `conflict_40001` aborts / lock wait time. Always report `effective_batch_size`, `failed`, `conflict_40001`, and `rejected_pct` alongside `tps`.
2. **Wire round-trips:**
   - `multi-row` issues 3–4 simple-query round-trips per batch (3 when all transfers are rejected: `BEGIN`, `SELECT ... IN (...) ORDER BY id FOR UPDATE`, `COMMIT`; 4 when writes exist: adds the coalesced `UPDATE`s + multi-row `INSERT`).
   - `pipeline` issues 2 `Sync` round-trips per batch (after one-time `Parse` setup per connection).
   - `values` issues 3–4 simple-query round-trips with `-check-balances=true` (3 DML statements total: 1 `SELECT ... FOR UPDATE`, 1 `UPDATE ... FROM (VALUES ...)`, 1 multi-row `INSERT`), or **1 round-trip** with `-check-balances=false` (`BEGIN; UPDATE ... FROM (VALUES ...); INSERT ...; COMMIT`).
   - `batcher` issues the exact same `values` SQL and round-trips per flushed batch over `-pool-conns` persistent connections, while timing each caller from enqueue through durable `COMMIT` ACK.
   - TigerBeetle issues 1 RPC per batch (up to 8,190 transfers).
3. **Coalesced balance updates:** Both modes coalesce net account deltas within a batch (emitting at most one `UPDATE` per touched account per batch) while still inserting **one row per accepted transfer** into `transfers`. This mirrors `treedb-tbperf`'s write coalescing, whereas `tb-perf`'s PL/pgSQL `batch_transfers` executes two `UPDATE`s plus one `INSERT` per transfer inside a subtransaction.
4. **Durability guarantees:** Benchmarks in this class assume durable WAL/commit on both servers (`treedb-pgwire -durability durable`, `postgres:16` with `synchronous_commit=on`). Single-node local durability is not equivalent to TigerBeetle's multi-replica Viewstamped Replication (VSR) consensus when comparing across engines.
5. **Authentication:** The minimal wire client supports trust / passwordless local TCP connections only.
