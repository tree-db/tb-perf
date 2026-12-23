# Pipelined / Batched Durable TCP Benchmark (`pgwire-pipeline-bench`)

This document describes the standalone **batched / pipelined durable TCP** benchmark harness ([`pgwire-pipeline-bench/`](pgwire-pipeline-bench/)) added for [`tree-db/treedb#1024`](https://github.com/tree-db/treedb/issues/1024) (parent tracker [`tree-db/treedb#1019`](https://github.com/tree-db/treedb/issues/1019)).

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

`pgwire-pipeline-bench` is a zero-dependency Go PG-wire v3 client supporting three modes via `-mode`:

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

---

## Output Metrics & Verification

Every run prints a single summary line to stdout and optionally writes structured JSON via `-output <path>`:

- **Throughput & batching:** `tps`, `batch_size`, `effective_batch_size` (`(completed + rejected) / batches_completed`), `batches_completed`, `batches_failed`.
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
   - TigerBeetle issues 1 RPC per batch (up to 8,190 transfers).
3. **Coalesced balance updates:** Both modes coalesce net account deltas within a batch (emitting at most one `UPDATE` per touched account per batch) while still inserting **one row per accepted transfer** into `transfers`. This mirrors `treedb-tbperf`'s write coalescing, whereas `tb-perf`'s PL/pgSQL `batch_transfers` executes two `UPDATE`s plus one `INSERT` per transfer inside a subtransaction.
4. **Durability guarantees:** Benchmarks in this class assume durable WAL/commit on both servers (`treedb-pgwire -durability durable`, `postgres:16` with `synchronous_commit=on`). Single-node local durability is not equivalent to TigerBeetle's multi-replica Viewstamped Replication (VSR) consensus when comparing across engines.
5. **Authentication:** The minimal wire client supports trust / passwordless local TCP connections only.
