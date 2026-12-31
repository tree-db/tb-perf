package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	modeMultiRow = "multi-row"
	modePipeline = "pipeline"
	modeValues   = "values"
	modeBatcher  = "batcher"
)

func computeResultCheckBalances(mode string, checkBalances bool) bool {
	return checkBalances || (mode != modeValues && mode != modeBatcher)
}

func validateGuardedRebaseFlags(mode string, checkBalances, guardedRebase bool) error {
	if !guardedRebase {
		return nil
	}
	if mode != modeValues && mode != modeBatcher {
		return fmt.Errorf("invalid -guarded-rebase=true with -mode %q: only supported for %q and %q", mode, modeValues, modeBatcher)
	}
	if !checkBalances {
		return fmt.Errorf("invalid -guarded-rebase=true with -check-balances=false: requires -check-balances=true")
	}
	return nil
}

func validateOverdraftRetriesFlag(guardedRebase bool, retries int) error {
	if retries < 0 || retries > 4 {
		return fmt.Errorf("invalid -overdraft-retries %d: must be in 0..4", retries)
	}
	if !guardedRebase && retries != 1 {
		return fmt.Errorf("invalid -overdraft-retries %d with -guarded-rebase=false: requires -guarded-rebase=true", retries)
	}
	return nil
}

type ledgerStats struct {
	Count      int64
	MinBalance int64
	SumBalance int64
	CountOK    bool
	MinOK      bool
	SumOK      bool
}

func verifyLedgerRow(rows [][]string, expectedCount, expectedSum int64, requireNonNegative bool) (ledgerStats, bool, error) {
	if len(rows) != 1 || len(rows[0]) != 3 {
		return ledgerStats{}, false, fmt.Errorf("ledger verify returned unexpected shape: %d rows", len(rows))
	}
	parseField := func(idx int, name string) (int64, error) {
		raw := strings.TrimSpace(rows[0][idx])
		if raw == "" || strings.EqualFold(raw, "null") {
			return 0, fmt.Errorf("ledger verify returned NULL/empty %s", name)
		}
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("ledger verify parse %s %q failed: %w", name, raw, err)
		}
		return v, nil
	}
	cnt, err := parseField(0, "count")
	if err != nil {
		return ledgerStats{}, false, err
	}
	minBal, err := parseField(1, "min_balance")
	if err != nil {
		return ledgerStats{}, false, err
	}
	sumBal, err := parseField(2, "sum_balance")
	if err != nil {
		return ledgerStats{}, false, err
	}
	ls := ledgerStats{
		Count:      cnt,
		MinBalance: minBal,
		SumBalance: sumBal,
		CountOK:    cnt == expectedCount,
		MinOK:      minBal >= 0,
		SumOK:      sumBal == expectedSum,
	}
	ok := ls.CountOK && ls.SumOK && (!requireNonNegative || ls.MinOK)
	return ls, ok, nil
}

func formatModeLabel(res Result) string {
	var s string
	switch res.Mode {
	case modeValues:
		s = fmt.Sprintf("%s check_balances=%v", res.Mode, res.CheckBalances)
	case modeBatcher:
		s = fmt.Sprintf("%s check_balances=%v pool=%d linger=%dus", res.Mode, res.CheckBalances, res.PoolConns, res.BatchLingerUS)
	default:
		s = res.Mode
	}
	if res.GuardedRebase {
		s += " guarded_rebase=true"
		if res.OverdraftRetries > 0 {
			s += fmt.Sprintf(" overdraft_retries=%d", res.OverdraftRetries)
		}
	}
	return s
}

func rollbackOrReconnect(c *pgConn, slot int, activeConns []*pgConn, connsMu *sync.Mutex, stop *atomic.Bool, dial func() (*pgConn, error)) (*pgConn, error) {
	if c == nil || c.broken {
		connsMu.Lock()
		activeConns[slot] = nil
		connsMu.Unlock()
		if !stop.Load() {
			nc, derr := dial()
			if derr != nil {
				return nil, derr
			}
			connsMu.Lock()
			if stop.Load() {
				connsMu.Unlock()
				nc.close()
				return nil, nil
			}
			activeConns[slot] = nc
			connsMu.Unlock()
			return nc, nil
		}
		return nil, nil
	}
	if _, rerr := c.query("ROLLBACK"); rerr != nil && c.broken {
		connsMu.Lock()
		activeConns[slot] = nil
		connsMu.Unlock()
		return nil, nil
	}
	return c, nil
}

func preparePipelineStmts(c *pgConn) error {
	if c.prepared {
		return nil
	}
	// Set deadline before buffering extended-query messages so bufio flushes cannot block indefinitely.
	_ = c.conn.SetDeadline(time.Now().Add(30 * time.Second))
	defer c.conn.SetDeadline(time.Time{})
	if err := c.writeParse("tx_begin", "BEGIN"); err != nil {
		return err
	}
	if err := c.writeParse("tx_commit", "COMMIT"); err != nil {
		return err
	}
	if err := c.writeParse("sel_bal", "SELECT balance FROM accounts WHERE id = $1 FOR UPDATE"); err != nil {
		return err
	}
	if err := c.writeParse("upd_bal_add", "UPDATE accounts SET balance = balance + $1 WHERE id = $2"); err != nil {
		return err
	}
	if err := c.writeParse("upd_bal_sub", "UPDATE accounts SET balance = balance - $1 WHERE id = $2"); err != nil {
		return err
	}
	if err := c.writeParse("ins_tx", "INSERT INTO transfers (source_id, dest_id, amount) VALUES ($1, $2, $3)"); err != nil {
		return err
	}
	if err := c.writeSync(); err != nil {
		return err
	}
	if _, err := c.flushSync(); err != nil {
		return err
	}
	c.prepared = true
	return nil
}

func runMultiRowBatch(c *pgConn, batch []transfer) (completed, rejected uint64, ambiguous bool, err error) {
	ids := sortedUniqueAccounts(batch)
	if _, err = c.query("BEGIN"); err != nil {
		return 0, 0, false, err
	}
	rows, err := c.query(buildSelectInSQL(ids))
	if err != nil {
		return 0, 0, false, err
	}
	balances, err := parseIDBalanceRows(rows)
	if err != nil {
		return 0, 0, false, err
	}
	plan, err := planBatch(batch, balances)
	if err != nil {
		return 0, 0, false, err
	}
	if writeSQL := buildBatchWriteSQL(plan); writeSQL != "" {
		if _, err = c.query(writeSQL); err != nil {
			return 0, 0, false, err
		}
	}
	if _, err = c.query("COMMIT"); err != nil {
		return 0, 0, c.broken, err
	}
	return uint64(len(plan.accepted)), plan.rejected, false, nil
}

func runValuesBatch(c *pgConn, batch []transfer, checkBalances bool) (completed, rejected uint64, ambiguous bool, err error) {
	comp, rej, _, ambig, err := runValuesBatchWithMask(c, batch, checkBalances)
	return comp, rej, ambig, err
}

func runValuesBatchWithMask(c *pgConn, batch []transfer, checkBalances bool) (completed, rejected uint64, acceptedMask []bool, ambiguous bool, err error) {
	if !checkBalances {
		deltas, sortedIDs, cerr := coalesceBatchDeltas(batch)
		if cerr != nil {
			return 0, 0, nil, false, cerr
		}
		plan := planBatchResult{
			accepted:       batch,
			deltas:         deltas,
			sortedDeltaIDs: sortedIDs,
		}
		writeSQL := buildValuesBatchWriteSQL(plan)
		if writeSQL == "" {
			return 0, 0, nil, false, nil
		}
		qr, qerr := c.queryDetailed("BEGIN; " + writeSQL + "; COMMIT")
		if qerr != nil {
			// If the server sent CommandComplete(COMMIT) and no ErrorResponse before the socket
			// dropped prior to ReadyForQuery, treat the batch as committed while c.broken stays true.
			if !isServerPGError(qerr) && hasCommitTag(qr.tags) {
				if len(sortedIDs) > 0 {
					if updated, ok := parseUpdateTagCount(qr.tags); ok && updated != uint64(len(sortedIDs)) {
						return 0, 0, nil, false, fmt.Errorf("values UPDATE affected %d rows, expected %d (ensure all accounts exist via -init=true)", updated, len(sortedIDs))
					}
				}
				return uint64(len(batch)), 0, nil, false, nil
			}
			ambig := c.broken && !isServerPGError(qerr)
			return 0, 0, nil, ambig, qerr
		}
		if len(sortedIDs) > 0 {
			if updated, ok := parseUpdateTagCount(qr.tags); ok && updated != uint64(len(sortedIDs)) {
				return 0, 0, nil, false, fmt.Errorf("values UPDATE affected %d rows, expected %d (ensure all accounts exist via -init=true)", updated, len(sortedIDs))
			}
		}
		return uint64(len(batch)), 0, nil, false, nil
	}

	ids := sortedUniqueAccounts(batch)
	if _, err = c.query("BEGIN"); err != nil {
		return 0, 0, nil, false, err
	}
	rows, err := c.query(buildSelectInSQL(ids))
	if err != nil {
		return 0, 0, nil, false, err
	}
	balances, err := parseIDBalanceRows(rows)
	if err != nil {
		return 0, 0, nil, false, err
	}
	plan, err := planBatch(batch, balances)
	if err != nil {
		return 0, 0, nil, false, err
	}
	if writeSQL := buildValuesBatchWriteSQL(plan); writeSQL != "" {
		if _, err = c.query(writeSQL); err != nil {
			return 0, 0, nil, false, err
		}
	}
	if qr, qerr := c.queryDetailed("COMMIT"); qerr != nil {
		if !isServerPGError(qerr) && hasCommitTag(qr.tags) {
			return uint64(len(plan.accepted)), plan.rejected, plan.acceptedMask, false, nil
		}
		return 0, 0, nil, c.broken && !isServerPGError(qerr), qerr
	}
	return uint64(len(plan.accepted)), plan.rejected, plan.acceptedMask, false, nil
}

// runOptimisticOverdraftRetry runs after ROLLBACK of a partial guarded UPDATE.
// It performs up to maxRetries standalone autocommit non-locking SELECTs
// (strictly outside BEGIN and without FOR UPDATE so retry reads do not attach
// MVCC lock/read dependencies on hot accounts, natively hitting TreeDB's
// RoutePrimaryKeyIn point-lookup route), filters overdrafts against the full
// original batch via planBatch, and retries the accepted subset with the full
// guarded UPDATE (preserving 3-col min_dip).
// It falls back immediately to SELECT ... FOR UPDATE on SQLSTATE 40001,
// forceFallback, or after maxRetries optimistic attempts still hit overdraft.
func runOptimisticOverdraftRetry(c *pgConn, batch []transfer, maxRetries int) (completed, rejected uint64, acceptedMask []bool, ambiguous bool, err error) {
	if maxRetries <= 0 {
		return runValuesBatchWithMask(c, batch, true)
	}
	ids := sortedUniqueAccounts(batch)
	selectSQL := buildSelectInNoLockSQL(ids)
	for attempt := 0; attempt < maxRetries; attempt++ {
		qr, qerr := c.queryDetailed(selectSQL)
		if qerr != nil {
			if !c.broken && (qr.txState == 'T' || qr.txState == 'E') {
				_, _ = c.query("ROLLBACK")
			}
			return 0, 0, nil, false, qerr
		}
		balances, perr := parseIDBalanceRows(qr.rows)
		if perr != nil {
			return 0, 0, nil, false, perr
		}
		plan, perr := planBatch(batch, balances)
		if perr != nil {
			return 0, 0, nil, false, perr
		}
		if len(plan.accepted) == 0 {
			return 0, plan.rejected, plan.acceptedMask, false, nil
		}
		gd, cerr := coalesceGuardedBatchDeltas(plan.accepted)
		if cerr != nil {
			return 0, 0, nil, false, cerr
		}
		if gd.forceFallback || len(gd.sortedIDs) == 0 {
			return runValuesBatchWithMask(c, batch, true)
		}
		expectedUpdated := uint64(len(gd.sortedIDs))
		guardedUpdateSQL := buildGuardedUpdateSQL(gd)

		if _, err = c.query("BEGIN"); err != nil {
			return 0, 0, nil, false, err
		}
		uqr, uerr := c.queryDetailed(guardedUpdateSQL)
		if uerr != nil {
			if isServerPGError(uerr) && isConflict40001(uerr) && !c.broken {
				if _, rerr := c.query("ROLLBACK"); rerr != nil {
					return 0, 0, nil, false, rerr
				}
				return runValuesBatchWithMask(c, batch, true)
			}
			return 0, 0, nil, false, uerr
		}
		updated, ok := parseUpdateTagCount(uqr.tags)
		if !ok {
			if _, rerr := c.query("ROLLBACK"); rerr != nil {
				return 0, 0, nil, false, fmt.Errorf("optimistic retry UPDATE missing row count tag (tags=%v) and ROLLBACK failed: %w", uqr.tags, rerr)
			}
			return 0, 0, nil, false, fmt.Errorf("optimistic retry UPDATE missing row count tag (tags=%v)", uqr.tags)
		}
		if updated > expectedUpdated {
			if _, rerr := c.query("ROLLBACK"); rerr != nil {
				return 0, 0, nil, false, fmt.Errorf("optimistic retry UPDATE affected %d rows > %d expected and ROLLBACK failed: %w", updated, expectedUpdated, rerr)
			}
			return 0, 0, nil, false, fmt.Errorf("optimistic retry UPDATE affected %d rows > %d expected", updated, expectedUpdated)
		}
		if updated < expectedUpdated {
			if _, rerr := c.query("ROLLBACK"); rerr != nil {
				return 0, 0, nil, false, rerr
			}
			continue
		}
		if _, err = c.query(buildMultiRowInsertSQL(plan.accepted)); err != nil {
			return 0, 0, nil, false, err
		}
		if cqr, cerr := c.queryDetailed("COMMIT"); cerr != nil {
			if !isServerPGError(cerr) && hasCommitTag(cqr.tags) {
				return uint64(len(plan.accepted)), plan.rejected, plan.acceptedMask, false, nil
			}
			if isServerPGError(cerr) && isConflict40001(cerr) && !c.broken {
				if _, rerr := c.query("ROLLBACK"); rerr != nil {
					return 0, 0, nil, false, rerr
				}
				return runValuesBatchWithMask(c, batch, true)
			}
			return 0, 0, nil, c.broken && !isServerPGError(cerr), cerr
		}
		return uint64(len(plan.accepted)), plan.rejected, plan.acceptedMask, false, nil
	}
	return runValuesBatchWithMask(c, batch, true)
}

// runGuardedRebaseBatchWithMask executes a coalesced batch without a preliminary
// SELECT ... FOR UPDATE round-trip by guarding UPDATE ... FROM (VALUES ...) with
// accounts.balance + v.delta >= 0 (2-column) or accounts.balance + v.min_dip >= 0
// (3-column whenever any kept account dips sequentially below its net delta).
// If updatedRows < len(sortedIDs), it rolls back and runs up to default (1)
// autocommit non-locking optimistic retry before falling back to SELECT ... FOR UPDATE.
func runGuardedRebaseBatchWithMask(c *pgConn, batch []transfer) (completed, rejected uint64, acceptedMask []bool, ambiguous bool, err error) {
	return runGuardedRebaseBatchWithMaskRetries(c, batch, 1)
}

func runGuardedRebaseBatchWithMaskRetries(c *pgConn, batch []transfer, overdraftRetries int) (completed, rejected uint64, acceptedMask []bool, ambiguous bool, err error) {
	if len(batch) == 0 {
		return 0, 0, nil, false, nil
	}
	gd, cerr := coalesceGuardedBatchDeltas(batch)
	if cerr != nil {
		return 0, 0, nil, false, cerr
	}
	if gd.forceFallback || len(gd.sortedIDs) == 0 {
		return runValuesBatchWithMask(c, batch, true)
	}
	expectedUpdated := uint64(len(gd.sortedIDs))
	guardedUpdateSQL := buildGuardedUpdateSQL(gd)

	if _, err = c.query("BEGIN"); err != nil {
		return 0, 0, nil, false, err
	}
	uqr, uerr := c.queryDetailed(guardedUpdateSQL)
	if uerr != nil {
		if isServerPGError(uerr) && isConflict40001(uerr) && !c.broken {
			if _, rerr := c.query("ROLLBACK"); rerr != nil {
				return 0, 0, nil, false, rerr
			}
			return runValuesBatchWithMask(c, batch, true)
		}
		return 0, 0, nil, false, uerr
	}
	updated, ok := parseUpdateTagCount(uqr.tags)
	if !ok {
		if _, rerr := c.query("ROLLBACK"); rerr != nil {
			return 0, 0, nil, false, fmt.Errorf("guarded UPDATE missing row count tag (tags=%v) and ROLLBACK failed: %w", uqr.tags, rerr)
		}
		return 0, 0, nil, false, fmt.Errorf("guarded UPDATE missing row count tag (tags=%v)", uqr.tags)
	}
	if updated > expectedUpdated {
		if _, rerr := c.query("ROLLBACK"); rerr != nil {
			return 0, 0, nil, false, fmt.Errorf("guarded UPDATE affected %d rows > %d expected and ROLLBACK failed: %w", updated, expectedUpdated, rerr)
		}
		return 0, 0, nil, false, fmt.Errorf("guarded UPDATE affected %d rows > %d expected", updated, expectedUpdated)
	}
	if updated < expectedUpdated {
		if _, rerr := c.query("ROLLBACK"); rerr != nil {
			return 0, 0, nil, false, rerr
		}
		return runOptimisticOverdraftRetry(c, batch, overdraftRetries)
	}
	if _, err = c.query(buildMultiRowInsertSQL(batch)); err != nil {
		return 0, 0, nil, false, err
	}
	if qr, qerr := c.queryDetailed("COMMIT"); qerr != nil {
		if !isServerPGError(qerr) && hasCommitTag(qr.tags) {
			return uint64(len(batch)), 0, nil, false, nil
		}
		if isServerPGError(qerr) && isConflict40001(qerr) && !c.broken {
			if _, rerr := c.query("ROLLBACK"); rerr != nil {
				return 0, 0, nil, false, rerr
			}
			return runValuesBatchWithMask(c, batch, true)
		}
		return 0, 0, nil, c.broken && !isServerPGError(qerr), qerr
	}
	return uint64(len(batch)), 0, nil, false, nil
}

func runPipelineBatch(c *pgConn, batch []transfer) (completed, rejected uint64, ambiguous bool, err error) {
	if err = preparePipelineStmts(c); err != nil {
		return 0, 0, false, err
	}
	ids := sortedUniqueAccounts(batch)

	// Round 1: BEGIN + pipelined SELECT ... FOR UPDATE for all unique sorted accounts.
	_ = c.conn.SetDeadline(time.Now().Add(30 * time.Second))
	if err = c.writeBind("", "tx_begin", nil); err != nil {
		_ = c.conn.SetDeadline(time.Time{})
		return 0, 0, false, err
	}
	if err = c.writeExecute("", 0); err != nil {
		_ = c.conn.SetDeadline(time.Time{})
		return 0, 0, false, err
	}
	for _, id := range ids {
		if err = c.writeBind("", "sel_bal", []string{strconv.FormatUint(id, 10)}); err != nil {
			_ = c.conn.SetDeadline(time.Time{})
			return 0, 0, false, err
		}
		if err = c.writeExecute("", 0); err != nil {
			_ = c.conn.SetDeadline(time.Time{})
			return 0, 0, false, err
		}
	}
	if err = c.writeSync(); err != nil {
		_ = c.conn.SetDeadline(time.Time{})
		return 0, 0, false, err
	}
	res1, err := c.flushSync()
	_ = c.conn.SetDeadline(time.Time{})
	if err != nil {
		return 0, 0, false, err
	}
	if len(res1) != len(ids)+1 {
		return 0, 0, false, fmt.Errorf("pipeline lock round returned %d results, expected %d", len(res1), len(ids)+1)
	}
	balances := make(map[uint64]int64, len(ids))
	for i, id := range ids {
		rows := res1[i+1]
		if len(rows) == 0 || len(rows[0]) == 0 {
			return 0, 0, false, fmt.Errorf("missing balance row for account %d", id)
		}
		bal, perr := strconv.ParseInt(strings.TrimSpace(rows[0][0]), 10, 64)
		if perr != nil {
			return 0, 0, false, fmt.Errorf("parse balance for account %d (%q): %w", id, rows[0][0], perr)
		}
		balances[id] = bal
	}

	plan, err := planBatch(batch, balances)
	if err != nil {
		return 0, 0, false, err
	}

	// Round 2: pipelined coalesced UPDATEs + INSERT transfers + COMMIT (1 Sync / 1 fsync epoch).
	_ = c.conn.SetDeadline(time.Now().Add(30 * time.Second))
	defer c.conn.SetDeadline(time.Time{})
	for _, id := range plan.sortedDeltaIDs {
		d := plan.deltas[id]
		stmt := "upd_bal_add"
		mag := d
		if d < 0 {
			stmt = "upd_bal_sub"
			mag = -d
		}
		if err = c.writeBind("", stmt, []string{strconv.FormatInt(mag, 10), strconv.FormatUint(id, 10)}); err != nil {
			return 0, 0, false, err
		}
		if err = c.writeExecute("", 0); err != nil {
			return 0, 0, false, err
		}
	}
	for _, t := range plan.accepted {
		if err = c.writeBind("", "ins_tx", []string{
			strconv.FormatUint(t.src, 10),
			strconv.FormatUint(t.dst, 10),
			strconv.FormatInt(t.amt, 10),
		}); err != nil {
			return 0, 0, false, err
		}
		if err = c.writeExecute("", 0); err != nil {
			return 0, 0, false, err
		}
	}
	if err = c.writeBind("", "tx_commit", nil); err != nil {
		return 0, 0, false, err
	}
	if err = c.writeExecute("", 0); err != nil {
		return 0, 0, false, err
	}
	if err = c.writeSync(); err != nil {
		return 0, 0, false, err
	}
	res2, err := c.flushSyncDetailed()
	if err != nil {
		return 0, 0, c.broken, err
	}
	if len(res2.tags) == 0 || !strings.EqualFold(strings.TrimSpace(res2.tags[len(res2.tags)-1]), "COMMIT") {
		lastTag := ""
		if len(res2.tags) > 0 {
			lastTag = res2.tags[len(res2.tags)-1]
		}
		return 0, 0, false, fmt.Errorf("pipeline commit did not return COMMIT tag (got %q, tx_state=%q)", lastTag, string(res2.txState))
	}
	if res2.txState != 'I' {
		return 0, 0, true, fmt.Errorf("pipeline commit ended with non-idle tx_state=%q", string(res2.txState))
	}
	return uint64(len(plan.accepted)), plan.rejected, false, nil
}

func main() {
	addr := flag.String("addr", "127.0.0.1:15432", "PG wire host:port")
	user := flag.String("user", "postgres", "PG user")
	db := flag.String("db", "postgres", "PG database")
	label := flag.String("label", "treedb_pgwire_pipeline", "Label for output")
	mode := flag.String("mode", modeMultiRow, "Batch mode: multi-row | pipeline | values | batcher")
	checkBalances := flag.Bool("check-balances", true, "Check source balances with SELECT ... FOR UPDATE before writes (applies to -mode values and -mode batcher)")
	guardedRebase := flag.Bool("guarded-rebase", false, "Use guarded UPDATE ... WHERE balance + delta >= 0 fast path with rollback + SELECT ... FOR UPDATE fallback on overdraft or 40001 (requires -mode values|batcher and -check-balances=true)")
	overdraftRetries := flag.Int("overdraft-retries", 1, "Max autocommit non-locking optimistic overdraft retry attempts before SELECT ... FOR UPDATE fallback (0..4, requires -guarded-rebase=true when != 1)")
	batchSize := flag.Int("batch-size", 64, "Transfers per batched transaction/pipeline")
	concurrency := flag.Int("concurrency", 4, "Concurrent connections/workers (caller goroutines in -mode batcher)")
	poolConns := flag.Int("pool-conns", 4, "Persistent backend SQL connections for -mode batcher")
	batchLinger := flag.Duration("batch-linger", 100*time.Microsecond, "Max linger wait for partial batches in -mode batcher (0 disables linger)")
	numAccounts := flag.Uint64("num-accounts", 1000, "Number of accounts")
	zipf := flag.Float64("zipf", 1.0, "Zipfian exponent")
	initialBalance := flag.Int64("initial-balance", 1000000, "Initial balance")
	minAmount := flag.Int64("min-amount", 1, "Min amount")
	maxAmount := flag.Int64("max-amount", 1000, "Max amount")
	warmupSecs := flag.Int("warmup-secs", 5, "Warmup seconds")
	testSecs := flag.Int("test-secs", 10, "Measurement seconds")
	initSchema := flag.Bool("init", true, "Create schema and seed accounts")
	resetSchema := flag.Bool("reset", false, "Allow dropping existing accounts/transfers tables during -init")
	output := flag.String("output", "", "JSON output path")
	flag.Parse()

	if *mode != modeMultiRow && *mode != modePipeline && *mode != modeValues && *mode != modeBatcher {
		fmt.Fprintf(os.Stderr, "invalid -mode %q: must be %q, %q, %q, or %q\n", *mode, modeMultiRow, modePipeline, modeValues, modeBatcher)
		os.Exit(1)
	}
	if err := validateGuardedRebaseFlags(*mode, *checkBalances, *guardedRebase); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
	if err := validateOverdraftRetriesFlag(*guardedRebase, *overdraftRetries); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
	if *batchSize <= 0 {
		fmt.Fprintf(os.Stderr, "invalid -batch-size %d: must be >= 1\n", *batchSize)
		os.Exit(1)
	}
	if *concurrency <= 0 {
		fmt.Fprintf(os.Stderr, "invalid -concurrency %d: must be >= 1\n", *concurrency)
		os.Exit(1)
	}
	if *poolConns < 1 {
		fmt.Fprintf(os.Stderr, "invalid -pool-conns %d: must be >= 1\n", *poolConns)
		os.Exit(1)
	}
	if *batchLinger < 0 {
		fmt.Fprintf(os.Stderr, "invalid -batch-linger %s: must be >= 0\n", *batchLinger)
		os.Exit(1)
	}
	if *numAccounts < 2 {
		fmt.Fprintf(os.Stderr, "invalid -num-accounts %d: must be >= 2\n", *numAccounts)
		os.Exit(1)
	}
	if *testSecs <= 0 {
		fmt.Fprintf(os.Stderr, "invalid -test-secs %d: must be >= 1\n", *testSecs)
		os.Exit(1)
	}
	if *warmupSecs < 0 {
		fmt.Fprintf(os.Stderr, "invalid -warmup-secs %d: must be >= 0\n", *warmupSecs)
		os.Exit(1)
	}
	if *minAmount <= 0 || *maxAmount < *minAmount || *maxAmount-*minAmount == math.MaxInt64 {
		fmt.Fprintf(os.Stderr, "invalid amount range [%d, %d]: require 0 < min <= max and max-min < MaxInt64\n", *minAmount, *maxAmount)
		os.Exit(1)
	}
	if *zipf < 0 || math.IsNaN(*zipf) || math.IsInf(*zipf, 0) {
		fmt.Fprintf(os.Stderr, "invalid -zipf %v: must be finite and >= 0\n", *zipf)
		os.Exit(1)
	}
	if *initialBalance < 0 || uint64(*initialBalance) > math.MaxInt64 / *numAccounts {
		fmt.Fprintf(os.Stderr, "invalid -initial-balance %d for -num-accounts %d: total exceeds MaxInt64 or is negative\n", *initialBalance, *numAccounts)
		os.Exit(1)
	}
	sampler, err := newZipfSampler(*numAccounts, *zipf)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid Zipf configuration: %v\n", err)
		os.Exit(1)
	}

	if *initSchema {
		c, err := dialPG(*addr, *user, *db)
		if err != nil {
			fmt.Fprintf(os.Stderr, "dial init failed: %v\n", err)
			os.Exit(1)
		}
		if *resetSchema {
			if _, err := c.query("DROP TABLE IF EXISTS transfers"); err != nil {
				c.close()
				fmt.Fprintf(os.Stderr, "drop transfers failed: %v\n", err)
				os.Exit(1)
			}
			if _, err := c.query("DROP TABLE IF EXISTS accounts"); err != nil {
				c.close()
				fmt.Fprintf(os.Stderr, "drop accounts failed: %v\n", err)
				os.Exit(1)
			}
		}
		if _, err := c.query("CREATE TABLE accounts (id BIGINT PRIMARY KEY, balance BIGINT NOT NULL DEFAULT 0)"); err != nil {
			c.close()
			fmt.Fprintf(os.Stderr, "create accounts failed (pass -reset to drop existing tables): %v\n", err)
			os.Exit(1)
		}
		if _, err := c.query("CREATE TABLE transfers (id BIGSERIAL PRIMARY KEY, source_id BIGINT NOT NULL, dest_id BIGINT NOT NULL, amount BIGINT NOT NULL)"); err != nil {
			c.close()
			fmt.Fprintf(os.Stderr, "create transfers failed (pass -reset to drop existing tables): %v\n", err)
			os.Exit(1)
		}
		const chunk = 500
		for start := uint64(1); start <= *numAccounts; start += chunk {
			end := min(start+chunk-1, *numAccounts)
			var sb strings.Builder
			sb.WriteString("INSERT INTO accounts (id, balance) VALUES ")
			for id := start; id <= end; id++ {
				if id > start {
					sb.WriteByte(',')
				}
				fmt.Fprintf(&sb, "(%d,%d)", id, *initialBalance)
			}
			if _, err := c.query(sb.String()); err != nil {
				c.close()
				fmt.Fprintf(os.Stderr, "seed accounts failed at %d: %v\n", start, err)
				os.Exit(1)
			}
		}
		c.close()
	}

	var stop, measure atomic.Bool
	var completed, rejected, failed atomic.Uint64
	var conflict40001, backpressureErrors, otherErrors, ambiguousCommits, reconnectErrors atomic.Uint64
	var batchesCompleted, batchesFailed atomic.Uint64
	var firstErrMu sync.Mutex
	var firstErr string
	recordErr := func(err error) {
		firstErrMu.Lock()
		if firstErr == "" && err != nil {
			firstErr = err.Error()
		}
		firstErrMu.Unlock()
	}

	var latBatchPerWorker [][]uint64
	latCompPerWorker := make([][]uint64, *concurrency)
	latRejPerWorker := make([][]uint64, *concurrency)
	latFailPerWorker := make([][]uint64, *concurrency)

	dial := func() (*pgConn, error) {
		return dialPG(*addr, *user, *db)
	}

	if *mode == modeBatcher {
		runBatchFn := runValuesBatchWithMask
		if *guardedRebase {
			or := *overdraftRetries
			runBatchFn = func(c *pgConn, batch []transfer, _ bool) (uint64, uint64, []bool, bool, error) {
				return runGuardedRebaseBatchWithMaskRetries(c, batch, or)
			}
		}
		b := newMicroBatcher(batcherConfig{
			poolConns:     *poolConns,
			batchSize:     *batchSize,
			maxCallers:    *concurrency,
			linger:        *batchLinger,
			checkBalances: *checkBalances,
			dial:          dial,
			runBatch:      runBatchFn,
			metrics: batcherMetrics{
				measure:            &measure,
				stop:               &stop,
				completed:          &completed,
				rejected:           &rejected,
				failed:             &failed,
				conflict40001:      &conflict40001,
				backpressureErrors: &backpressureErrors,
				otherErrors:        &otherErrors,
				ambiguousCommits:   &ambiguousCommits,
				reconnectErrors:    &reconnectErrors,
				batchesCompleted:   &batchesCompleted,
				batchesFailed:      &batchesFailed,
				recordErr:          recordErr,
			},
		})

		readyCh := make(chan error, *poolConns)
		startCh := make(chan struct{})
		var flusherWG, callerWG sync.WaitGroup
		flusherWG.Add(*poolConns)
		for s := 0; s < *poolConns; s++ {
			go b.runFlusher(s, readyCh, startCh, &flusherWG)
		}

		var startupErr error
		for i := 0; i < *poolConns; i++ {
			if err := <-readyCh; err != nil && startupErr == nil {
				startupErr = err
			}
		}
		if startupErr != nil {
			stop.Store(true)
			b.close()
			close(startCh)
			flusherWG.Wait()
			fmt.Fprintf(os.Stderr, "startup aborted: %v\n", startupErr)
			os.Exit(1)
		}

		callerWG.Add(*concurrency)
		for w := 0; w < *concurrency; w++ {
			go func(workerID int) {
				defer callerWG.Done()
				<-startCh
				if stop.Load() {
					return
				}
				r := rand.New(rand.NewPCG(uint64(time.Now().UnixNano())+uint64(workerID)*1315423911, uint64(workerID+1)))
				req := &batchReq{done: make(chan struct{}, 1)}
				span := *maxAmount - *minAmount + 1
				localComp := make([]uint64, 0, 1024)
				localRej := make([]uint64, 0, 256)
				localFail := make([]uint64, 0, 256)
				defer func() {
					latCompPerWorker[workerID] = localComp
					latRejPerWorker[workerID] = localRej
					latFailPerWorker[workerID] = localFail
				}()
				for !stop.Load() {
					src, dst := sampler.samplePair(r)
					req.tx = transfer{src: src, dst: dst, amt: *minAmount + r.Int64N(span)}
					t0 := time.Now()
					b.submit(req)
					if !req.measured {
						continue
					}
					latUS := uint64(time.Since(t0).Microseconds())
					switch req.outcome {
					case outcomeCompleted:
						localComp = append(localComp, latUS)
					case outcomeRejected:
						localRej = append(localRej, latUS)
					case outcomeFailed:
						localFail = append(localFail, latUS)
					}
				}
			}(w)
		}

		close(startCh)
		time.Sleep(time.Duration(*warmupSecs) * time.Second)
		measure.Store(true)
		time.Sleep(time.Duration(*testSecs) * time.Second)
		measure.Store(false)
		stop.Store(true)
		b.close()

		doneCh := make(chan struct{})
		go func() {
			callerWG.Wait()
			flusherWG.Wait()
			close(doneCh)
		}()
		select {
		case <-doneCh:
		case <-time.After(10 * time.Second):
			b.forceCloseConns()
			<-doneCh
		}
		latBatchPerWorker = b.latBatchPerFlusher
	} else {
		latBatchPerWorker = make([][]uint64, *concurrency)
		var connsMu sync.Mutex
		activeConns := make([]*pgConn, *concurrency)
		readyCh := make(chan error, *concurrency)
		startCh := make(chan struct{})
		var wg sync.WaitGroup
		wg.Add(*concurrency)

		runBatch := runMultiRowBatch
		switch *mode {
		case modePipeline:
			runBatch = runPipelineBatch
		case modeValues:
			cb := *checkBalances
			gr := *guardedRebase
			or := *overdraftRetries
			runBatch = func(c *pgConn, batch []transfer) (uint64, uint64, bool, error) {
				if gr {
					comp, rej, _, ambig, err := runGuardedRebaseBatchWithMaskRetries(c, batch, or)
					return comp, rej, ambig, err
				}
				return runValuesBatch(c, batch, cb)
			}
		}

		for w := 0; w < *concurrency; w++ {
			go func(workerID int) {
				defer wg.Done()
				c, err := dial()
				if err != nil {
					recordErr(err)
					readyCh <- fmt.Errorf("worker %d connect failed: %w", workerID, err)
					return
				}
				connsMu.Lock()
				activeConns[workerID] = c
				connsMu.Unlock()
				defer func() {
					connsMu.Lock()
					activeConns[workerID] = nil
					connsMu.Unlock()
					if c != nil {
						c.close()
					}
				}()
				readyCh <- nil
				<-startCh
				if stop.Load() {
					return
				}

				r := rand.New(rand.NewPCG(uint64(time.Now().UnixNano())+uint64(workerID)*1315423911, uint64(workerID+1)))
				localBatch := make([]uint64, 0, 1024)
				localComp := make([]uint64, 0, 8192)
				localRej := make([]uint64, 0, 1024)
				localFail := make([]uint64, 0, 1024)
				defer func() {
					latBatchPerWorker[workerID] = localBatch
					latCompPerWorker[workerID] = localComp
					latRejPerWorker[workerID] = localRej
					latFailPerWorker[workerID] = localFail
				}()

				recordFailure := func(err error, count uint64, ambiguous bool, latUS uint64) {
					if ambiguous {
						ambiguousCommits.Add(1)
						recordErr(fmt.Errorf("ambiguous COMMIT outcome on wire error: %w", err))
					} else {
						recordErr(err)
					}
					if !measure.Load() {
						return
					}
					batchesFailed.Add(1)
					failed.Add(count)
					if isConflict40001(err) {
						conflict40001.Add(count)
					} else if isBackpressureErr(err) {
						backpressureErrors.Add(count)
					} else {
						otherErrors.Add(count)
					}
					for i := uint64(0); i < count; i++ {
						localFail = append(localFail, latUS)
					}
				}

				for !stop.Load() {
					if c == nil || c.broken {
						nc, derr := dial()
						if derr != nil {
							recordErr(derr)
							if measure.Load() {
								reconnectErrors.Add(1)
							}
							time.Sleep(10 * time.Millisecond)
							continue
						}
						c = nc
						connsMu.Lock()
						if stop.Load() {
							connsMu.Unlock()
							c.close()
							return
						}
						activeConns[workerID] = c
						connsMu.Unlock()
					}

					batch := generateBatch(sampler, r, *batchSize, *minAmount, *maxAmount)
					t0 := time.Now()
					comp, rej, ambig, berr := runBatch(c, batch)
					latUS := uint64(time.Since(t0).Microseconds())
					if berr != nil {
						recordFailure(berr, uint64(*batchSize), ambig, latUS)
						var derr error
						c, derr = rollbackOrReconnect(c, workerID, activeConns, &connsMu, &stop, dial)
						if derr != nil {
							recordErr(derr)
							if measure.Load() {
								reconnectErrors.Add(1)
							}
						}
						continue
					}
					if measure.Load() {
						batchesCompleted.Add(1)
						completed.Add(comp)
						rejected.Add(rej)
						localBatch = append(localBatch, latUS)
						for i := uint64(0); i < comp; i++ {
							localComp = append(localComp, latUS)
						}
						for i := uint64(0); i < rej; i++ {
							localRej = append(localRej, latUS)
						}
					}
				}
			}(w)
		}

		var startupErr error
		for i := 0; i < *concurrency; i++ {
			if err := <-readyCh; err != nil && startupErr == nil {
				startupErr = err
			}
		}
		if startupErr != nil {
			stop.Store(true)
			close(startCh)
			wg.Wait()
			fmt.Fprintf(os.Stderr, "startup aborted: %v\n", startupErr)
			os.Exit(1)
		}
		close(startCh)

		time.Sleep(time.Duration(*warmupSecs) * time.Second)
		measure.Store(true)
		time.Sleep(time.Duration(*testSecs) * time.Second)
		measure.Store(false)
		stop.Store(true)
		doneCh := make(chan struct{})
		go func() {
			wg.Wait()
			close(doneCh)
		}()
		select {
		case <-doneCh:
		case <-time.After(10 * time.Second):
			connsMu.Lock()
			for _, c := range activeConns {
				if c != nil {
					_ = c.conn.Close()
				}
			}
			connsMu.Unlock()
			<-doneCh
		}
	}

	var latsBatch, latsComp, latsRej, latsFail []uint64
	for _, l := range latBatchPerWorker {
		latsBatch = append(latsBatch, l...)
	}
	for _, l := range latCompPerWorker {
		latsComp = append(latsComp, l...)
	}
	for _, l := range latRejPerWorker {
		latsRej = append(latsRej, l...)
	}
	for _, l := range latFailPerWorker {
		latsFail = append(latsFail, l...)
	}
	latsTransfer := make([]uint64, 0, len(latsComp)+len(latsRej))
	latsTransfer = append(latsTransfer, latsComp...)
	latsTransfer = append(latsTransfer, latsRej...)

	transferStats := computeLatencyStats(latsTransfer)
	batchStats := computeLatencyStats(latsBatch)
	compStats := computeLatencyStats(latsComp)
	rejStats := computeLatencyStats(latsRej)
	failStats := computeLatencyStats(latsFail)

	expected := int64(*numAccounts) * *initialBalance
	expectedCount := int64(*numAccounts)
	requireNonNegative := computeResultCheckBalances(*mode, *checkBalances)
	var observed int64
	var ledger ledgerStats
	balanceOK := false
	vc, err := dialPG(*addr, *user, *db)
	if err != nil {
		recordErr(fmt.Errorf("balance verify dial failed: %w", err))
	} else {
		rows, qerr := vc.query("SELECT COUNT(*), MIN(balance), SUM(balance) FROM accounts")
		vc.close()
		if qerr != nil {
			recordErr(fmt.Errorf("balance verify query failed: %w", qerr))
		} else {
			ls, ok, verr := verifyLedgerRow(rows, expectedCount, expected, requireNonNegative)
			if verr != nil {
				recordErr(verr)
			} else if !ok {
				recordErr(fmt.Errorf("ledger conservation failed: count=%d (exp=%d) min_balance=%d (require_non_neg=%v) sum=%d (exp=%d)",
					ls.Count, expectedCount, ls.MinBalance, requireNonNegative, ls.SumBalance, expected))
			}
			ledger = ls
			observed = ls.SumBalance
			balanceOK = ok
		}
	}

	comp := completed.Load()
	rej := rejected.Load()
	fail := failed.Load()
	bc := batchesCompleted.Load()
	bf := batchesFailed.Load()
	rejPct, rejPctExact := computeRejectedPct(comp, rej)
	tps := float64(comp+rej) / float64(*testSecs)

	var poolConnsOut int
	var batchLingerUSOut int64
	if *mode == modeBatcher {
		poolConnsOut = *poolConns
		batchLingerUSOut = batchLinger.Microseconds()
	}

	var overdraftRetriesOut int
	if *guardedRebase {
		overdraftRetriesOut = *overdraftRetries
	}
	res := Result{
		Label:                *label,
		Mode:                 *mode,
		CheckBalances:        computeResultCheckBalances(*mode, *checkBalances),
		GuardedRebase:        *guardedRebase,
		OverdraftRetries:     overdraftRetriesOut,
		Addr:                 *addr,
		BatchSize:            *batchSize,
		EffectiveBatchSize:   effectiveBatchSize(comp+rej, bc),
		Concurrency:          *concurrency,
		PoolConns:            poolConnsOut,
		BatchLingerUS:        batchLingerUSOut,
		NumAccounts:          *numAccounts,
		Zipf:                 *zipf,
		WarmupSecs:           *warmupSecs,
		TestSecs:             *testSecs,
		TPS:                  tps,
		Completed:            comp,
		Rejected:             rej,
		RejectedPct:          rejPct,
		RejectedPctExact:     rejPctExact,
		Failed:               fail,
		Conflict40001:        conflict40001.Load(),
		BackpressureErrors:   backpressureErrors.Load(),
		OtherErrors:          otherErrors.Load(),
		AmbiguousCommits:     ambiguousCommits.Load(),
		ReconnectErrors:      reconnectErrors.Load(),
		BatchesCompleted:     bc,
		BatchesFailed:        bf,
		LatencyP50US:         transferStats.P50US,
		LatencyP95US:         transferStats.P95US,
		LatencyP99US:         transferStats.P99US,
		LatencyP999US:        transferStats.P999US,
		LatencyPerTransfer:   transferStats,
		LatencyPerBatch:      batchStats,
		LatencyCommitted:     compStats,
		LatencyRejected:      rejStats,
		LatencyFailed:        failStats,
		BalanceVerified:      balanceOK,
		ObservedBalanceSum:   observed,
		ExpectedBalanceSum:   expected,
		ObservedAccountCount: ledger.Count,
		ObservedMinBalance:   ledger.MinBalance,
		FirstError:           firstErr,
	}

	modeLabel := formatModeLabel(res)
	fmt.Printf("[%s mode=%s batch=%d eff=%.2f c=%d] %.1f TPS | completed=%d rejected=%d (%.2f%%, exact %.4f%%) failed=%d (conflict_40001=%d backpressure=%d other=%d) ambiguous_commits=%d batches_ok=%d batches_fail=%d | tx_p50=%dus tx_p95=%dus tx_p99=%dus tx_p999=%dus | batch_p50=%dus batch_p95=%dus batch_p99=%dus batch_p999=%dus | balance_ok=%v (obs=%d exp=%d count=%d min=%d)\n",
		res.Label, modeLabel, res.BatchSize, res.EffectiveBatchSize, res.Concurrency,
		res.TPS, res.Completed, res.Rejected, res.RejectedPct, res.RejectedPctExact,
		res.Failed, res.Conflict40001, res.BackpressureErrors, res.OtherErrors, res.AmbiguousCommits,
		res.BatchesCompleted, res.BatchesFailed,
		res.LatencyPerTransfer.P50US, res.LatencyPerTransfer.P95US, res.LatencyPerTransfer.P99US, res.LatencyPerTransfer.P999US,
		res.LatencyPerBatch.P50US, res.LatencyPerBatch.P95US, res.LatencyPerBatch.P99US, res.LatencyPerBatch.P999US,
		res.BalanceVerified, res.ObservedBalanceSum, res.ExpectedBalanceSum, ledger.Count, ledger.MinBalance)
	if res.FirstError != "" {
		fmt.Printf("  first_error: %s\n", res.FirstError)
	}

	if *output != "" {
		if err := os.MkdirAll(filepath.Dir(*output), 0o755); err != nil {
			fmt.Fprintf(os.Stderr, "mkdir for %s failed: %v\n", *output, err)
			os.Exit(1)
		}
		data, err := json.MarshalIndent(res, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "marshal json for %s failed: %v\n", *output, err)
			os.Exit(1)
		}
		if err := os.WriteFile(*output, data, 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "write json to %s failed: %v\n", *output, err)
			os.Exit(1)
		}
	}
	if !res.BalanceVerified {
		fmt.Fprintf(os.Stderr, "balance verification FAILED: observed=%d expected=%d count=%d (exp=%d) min_balance=%d err=%s\n",
			res.ObservedBalanceSum, res.ExpectedBalanceSum, ledger.Count, expectedCount, ledger.MinBalance, res.FirstError)
		os.Exit(1)
	}
}
