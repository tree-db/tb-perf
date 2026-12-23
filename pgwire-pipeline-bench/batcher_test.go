package main

import (
	"encoding/json"
	"errors"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func newTestBatcherState() (batcherMetrics, *atomic.Bool, *atomic.Bool, func() string) {
	var measure, stop atomic.Bool
	var completed, rejected, failed atomic.Uint64
	var conflict40001, backpressureErrors, otherErrors, ambiguousCommits, reconnectErrors atomic.Uint64
	var batchesCompleted, batchesFailed atomic.Uint64
	var errMu sync.Mutex
	var firstErr string
	recordErr := func(err error) {
		errMu.Lock()
		if firstErr == "" && err != nil {
			firstErr = err.Error()
		}
		errMu.Unlock()
	}
	getErr := func() string {
		errMu.Lock()
		defer errMu.Unlock()
		return firstErr
	}
	return batcherMetrics{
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
	}, &measure, &stop, getErr
}

func startBatcherFlushers(b *microBatcher) (closeFn func()) {
	readyCh := make(chan error, b.poolConns)
	startCh := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(b.poolConns)
	for s := 0; s < b.poolConns; s++ {
		go b.runFlusher(s, readyCh, startCh, &wg)
	}
	for i := 0; i < b.poolConns; i++ {
		if err := <-readyCh; err != nil {
			b.metrics.stop.Store(true)
			b.close()
			close(startCh)
			wg.Wait()
			panic(err)
		}
	}
	close(startCh)
	return func() {
		b.metrics.stop.Store(true)
		b.close()
		wg.Wait()
	}
}

func TestPlanBatchAcceptedMask(t *testing.T) {
	balances := map[uint64]int64{1: 100, 2: 10, 3: 50}
	batch := []transfer{
		{src: 1, dst: 2, amt: 60},  // idx 0: accepted (1=40, 2=70)
		{src: 1, dst: 3, amt: 50},  // idx 1: rejected (1 has 40 < 50)
		{src: 2, dst: 3, amt: 70},  // idx 2: accepted (2=0, 3=120)
		{src: 3, dst: 1, amt: 999}, // idx 3: rejected (3 has 120 < 999)
	}
	plan, err := planBatch(batch, balances)
	if err != nil {
		t.Fatalf("planBatch: %v", err)
	}
	wantMask := []bool{true, false, true, false}
	if len(plan.acceptedMask) != len(wantMask) {
		t.Fatalf("acceptedMask len=%d, want %d", len(plan.acceptedMask), len(wantMask))
	}
	for i, want := range wantMask {
		if plan.acceptedMask[i] != want {
			t.Fatalf("acceptedMask[%d]=%v, want %v", i, plan.acceptedMask[i], want)
		}
	}
	if len(plan.accepted) != 2 || plan.rejected != 2 {
		t.Fatalf("accepted=%d rejected=%d, want 2/2", len(plan.accepted), plan.rejected)
	}
}

func TestResultBatcherFieldsAndModeLabel(t *testing.T) {
	if got := computeResultCheckBalances(modeBatcher, false); got {
		t.Fatalf("modeBatcher with -check-balances=false must report CheckBalances=false")
	}
	if got := computeResultCheckBalances(modeBatcher, true); !got {
		t.Fatalf("modeBatcher with -check-balances=true must report CheckBalances=true")
	}
	if got := computeResultCheckBalances(modeValues, false); got {
		t.Fatalf("modeValues with -check-balances=false must report CheckBalances=false")
	}
	if got := computeResultCheckBalances(modePipeline, false); !got {
		t.Fatalf("modePipeline must always report CheckBalances=true")
	}
	if got := computeResultCheckBalances(modeMultiRow, false); !got {
		t.Fatalf("modeMultiRow must always report CheckBalances=true")
	}

	batcherRes := Result{
		Mode:          modeBatcher,
		CheckBalances: false,
		PoolConns:     8,
		BatchLingerUS: 100,
	}
	data, err := json.Marshal(batcherRes)
	if err != nil {
		t.Fatalf("marshal batcher Result: %v", err)
	}
	s := string(data)
	for _, want := range []string{`"check_balances":false`, `"pool_conns":8`, `"batch_linger_us":100`} {
		if !strings.Contains(s, want) {
			t.Fatalf("expected %s in JSON %s", want, s)
		}
	}
	var decoded Result
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal batcher Result: %v", err)
	}
	if decoded.PoolConns != 8 || decoded.BatchLingerUS != 100 || decoded.CheckBalances {
		t.Fatalf("unexpected decoded batcher fields: %+v", decoded)
	}

	// Existing modes omit pool_conns and batch_linger_us when zero.
	valuesData, err := json.Marshal(Result{Mode: modeValues, CheckBalances: false})
	if err != nil {
		t.Fatalf("marshal values Result: %v", err)
	}
	if strings.Contains(string(valuesData), "pool_conns") || strings.Contains(string(valuesData), "batch_linger_us") {
		t.Fatalf("expected batcher-only fields omitted for values mode, got %s", string(valuesData))
	}

	if lbl := formatModeLabel(batcherRes); lbl != "batcher check_balances=false pool=8 linger=100us" {
		t.Fatalf("unexpected batcher modeLabel: %q", lbl)
	}
	if lbl := formatModeLabel(Result{Mode: modeValues, CheckBalances: false}); lbl != "values check_balances=false" {
		t.Fatalf("unexpected values modeLabel: %q", lbl)
	}
	if lbl := formatModeLabel(Result{Mode: modePipeline, CheckBalances: true}); lbl != "pipeline" {
		t.Fatalf("unexpected pipeline modeLabel: %q", lbl)
	}
}

func TestMicroBatcherImmediateFlushWithoutLinger(t *testing.T) {
	const (
		numCallers = 64
		poolConns  = 2
		batchSize  = 16
		linger     = 50 * time.Millisecond
	)
	metrics, measure, _, _ := newTestBatcherState()
	measure.Store(true)

	b := newMicroBatcher(batcherConfig{
		poolConns:     poolConns,
		batchSize:     batchSize,
		maxCallers:    numCallers,
		linger:        linger,
		checkBalances: true,
		runBatch: func(_ *pgConn, batch []transfer, _ bool) (uint64, uint64, []bool, bool, error) {
			mask := make([]bool, len(batch))
			for i := range mask {
				mask[i] = true
			}
			return uint64(len(batch)), 0, mask, false, nil
		},
		metrics: metrics,
	})
	// Pre-fill the queue with all 64 requests BEFORE releasing flushers so
	// immediate work-conserving flush is tested deterministically.
	reqs := make([]*batchReq, numCallers)
	for i := range reqs {
		reqs[i] = &batchReq{
			tx:   transfer{src: uint64(i + 1), dst: uint64(i + 2), amt: 1},
			done: make(chan struct{}, 1),
		}
		b.q <- reqs[i]
	}

	t0 := time.Now()
	stopFlushers := startBatcherFlushers(b)
	for i, req := range reqs {
		<-req.done
		if req.outcome != outcomeCompleted || !req.measured {
			t.Fatalf("req %d unexpected outcome=%d measured=%v err=%v", i, req.outcome, req.measured, req.err)
		}
	}
	elapsed := time.Since(t0)
	stopFlushers()

	if elapsed >= 25*time.Millisecond {
		t.Fatalf("full batches waited for linger! elapsed=%v (linger=%v)", elapsed, linger)
	}
	comp := metrics.completed.Load()
	bc := metrics.batchesCompleted.Load()
	if comp != numCallers || bc != numCallers/batchSize {
		t.Fatalf("completed=%d batches=%d, want %d/%d", comp, bc, numCallers, numCallers/batchSize)
	}
	if eff := effectiveBatchSize(comp, bc); eff != float64(batchSize) {
		t.Fatalf("effectiveBatchSize=%v, want %d", eff, batchSize)
	}
}

func TestMicroBatcherPartialBatchLingerAndZeroLinger(t *testing.T) {
	t.Run("partial_linger_coalesces", func(t *testing.T) {
		const (
			numCallers = 3
			linger     = 35 * time.Millisecond
		)
		metrics, measure, _, _ := newTestBatcherState()
		measure.Store(true)

		b := newMicroBatcher(batcherConfig{
			poolConns:     2,
			batchSize:     16,
			maxCallers:    numCallers,
			linger:        linger,
			checkBalances: false,
			runBatch: func(_ *pgConn, batch []transfer, _ bool) (uint64, uint64, []bool, bool, error) {
				return uint64(len(batch)), 0, nil, false, nil
			},
			metrics: metrics,
		})
		stopFlushers := startBatcherFlushers(b)
		defer stopFlushers()

		var wg sync.WaitGroup
		wg.Add(numCallers)
		t0 := time.Now()
		for i := 0; i < numCallers; i++ {
			go func(id int) {
				defer wg.Done()
				req := &batchReq{
					tx:   transfer{src: uint64(id + 1), dst: uint64(id + 10), amt: 5},
					done: make(chan struct{}, 1),
				}
				b.submit(req)
				if req.outcome != outcomeCompleted {
					t.Errorf("caller %d outcome=%d err=%v", id, req.outcome, req.err)
				}
			}(i)
		}
		wg.Wait()
		elapsed := time.Since(t0)

		if elapsed < 25*time.Millisecond {
			t.Fatalf("partial batch flushed too early: elapsed=%v linger=%v", elapsed, linger)
		}
		if bc := metrics.batchesCompleted.Load(); bc != 1 {
			t.Fatalf("expected 3 partial arrivals to coalesce into 1 batch, got %d", bc)
		}
		if comp := metrics.completed.Load(); comp != numCallers {
			t.Fatalf("completed=%d, want %d", comp, numCallers)
		}
	})

	t.Run("zero_linger_flushes_immediately", func(t *testing.T) {
		metrics, measure, _, _ := newTestBatcherState()
		measure.Store(true)

		b := newMicroBatcher(batcherConfig{
			poolConns:     1,
			batchSize:     16,
			maxCallers:    1,
			linger:        0,
			checkBalances: false,
			runBatch: func(_ *pgConn, batch []transfer, _ bool) (uint64, uint64, []bool, bool, error) {
				return uint64(len(batch)), 0, nil, false, nil
			},
			metrics: metrics,
		})
		stopFlushers := startBatcherFlushers(b)
		defer stopFlushers()

		req := &batchReq{tx: transfer{src: 1, dst: 2, amt: 5}, done: make(chan struct{}, 1)}
		t0 := time.Now()
		b.submit(req)
		elapsed := time.Since(t0)
		if req.outcome != outcomeCompleted || elapsed >= 25*time.Millisecond {
			t.Fatalf("zero-linger submit: outcome=%d elapsed=%v", req.outcome, elapsed)
		}
	})
}

func TestMicroBatcherMixedOutcomeAttributionAgainstMockPG(t *testing.T) {
	var qCount atomic.Int64
	addr, stopServer := startMockPGServerCustomQuery(t, func(c net.Conn, q string) {
		qCount.Add(1)
		switch {
		case strings.HasPrefix(q, "SELECT id, balance"):
			writePGFrame(c, 'D', encodeDataRow("1", "100"))
			writePGFrame(c, 'D', encodeDataRow("2", "10"))
			writePGFrame(c, 'D', encodeDataRow("3", "500"))
			writePGFrame(c, 'C', []byte("SELECT 3\x00"))
		default:
			writePGFrame(c, 'C', []byte("COMMIT\x00"))
		}
		writePGFrame(c, 'Z', []byte{'I'})
	})
	defer stopServer()

	dial := func() (*pgConn, error) { return dialPG(addr, "postgres", "postgres") }

	t.Run("checked_mixed_completed_and_rejected", func(t *testing.T) {
		qCount.Store(0)
		metrics, measure, _, _ := newTestBatcherState()
		measure.Store(true)

		b := newMicroBatcher(batcherConfig{
			poolConns:     1,
			batchSize:     3,
			maxCallers:    3,
			linger:        100 * time.Millisecond,
			checkBalances: true,
			dial:          dial,
			runBatch:      runValuesBatchWithMask,
			metrics:       metrics,
		})
		// Enqueue deterministically in order so caller 1 is the insufficient-funds transfer.
		txs := []transfer{
			{src: 1, dst: 3, amt: 50}, // accepted (acct 1 has 100)
			{src: 2, dst: 3, amt: 50}, // rejected (acct 2 has 10 < 50)
			{src: 3, dst: 1, amt: 25}, // accepted (acct 3 has 500)
		}
		reqs := make([]*batchReq, len(txs))
		for i, tx := range txs {
			reqs[i] = &batchReq{tx: tx, done: make(chan struct{}, 1)}
			b.q <- reqs[i]
		}
		stopFlushers := startBatcherFlushers(b)
		for _, req := range reqs {
			<-req.done
		}
		stopFlushers()

		wantOutcomes := []uint8{outcomeCompleted, outcomeRejected, outcomeCompleted}
		for i, want := range wantOutcomes {
			if reqs[i].outcome != want || !reqs[i].measured {
				t.Fatalf("caller %d outcome=%d measured=%v, want %d/true", i, reqs[i].outcome, reqs[i].measured, want)
			}
		}
		comp := metrics.completed.Load()
		rej := metrics.rejected.Load()
		pct2, pct4 := computeRejectedPct(comp, rej)
		if comp != 2 || rej != 1 || pct2 != 33.33 || pct4 != 33.3333 {
			t.Fatalf("comp=%d rej=%d pct2=%.2f pct4=%.4f, want 2/1/33.33/33.3333", comp, rej, pct2, pct4)
		}
		if qCount.Load() != 4 {
			t.Fatalf("checked batch expected 4 simple queries (BEGIN/SELECT/UPDATE+INSERT/COMMIT), got %d", qCount.Load())
		}
	})

	t.Run("checked_all_rejected", func(t *testing.T) {
		metrics, measure, _, _ := newTestBatcherState()
		measure.Store(true)

		b := newMicroBatcher(batcherConfig{
			poolConns:     1,
			batchSize:     2,
			maxCallers:    2,
			linger:        50 * time.Millisecond,
			checkBalances: true,
			dial:          dial,
			runBatch:      runValuesBatchWithMask,
			metrics:       metrics,
		})
		reqs := []*batchReq{
			{tx: transfer{src: 2, dst: 1, amt: 999}, done: make(chan struct{}, 1)},
			{tx: transfer{src: 2, dst: 3, amt: 500}, done: make(chan struct{}, 1)},
		}
		for _, req := range reqs {
			b.q <- req
		}
		stopFlushers := startBatcherFlushers(b)
		for _, req := range reqs {
			<-req.done
		}
		stopFlushers()

		for i, req := range reqs {
			if req.outcome != outcomeRejected {
				t.Fatalf("caller %d outcome=%d, want outcomeRejected", i, req.outcome)
			}
		}
		pct2, pct4 := computeRejectedPct(metrics.completed.Load(), metrics.rejected.Load())
		if pct2 != 100 || pct4 != 100 {
			t.Fatalf("expected 100%% rejected, got %.2f%% / %.4f%%", pct2, pct4)
		}
	})

	t.Run("unchecked_single_roundtrip", func(t *testing.T) {
		qCount.Store(0)
		metrics, measure, _, _ := newTestBatcherState()
		measure.Store(true)

		b := newMicroBatcher(batcherConfig{
			poolConns:     1,
			batchSize:     3,
			maxCallers:    3,
			linger:        50 * time.Millisecond,
			checkBalances: false,
			dial:          dial,
			runBatch:      runValuesBatchWithMask,
			metrics:       metrics,
		})
		reqs := []*batchReq{
			{tx: transfer{src: 1, dst: 3, amt: 50}, done: make(chan struct{}, 1)},
			{tx: transfer{src: 2, dst: 3, amt: 50}, done: make(chan struct{}, 1)},
			{tx: transfer{src: 3, dst: 1, amt: 25}, done: make(chan struct{}, 1)},
		}
		for _, req := range reqs {
			b.q <- req
		}
		stopFlushers := startBatcherFlushers(b)
		for _, req := range reqs {
			<-req.done
		}
		stopFlushers()

		for i, req := range reqs {
			if req.outcome != outcomeCompleted {
				t.Fatalf("caller %d outcome=%d, want outcomeCompleted", i, req.outcome)
			}
		}
		if metrics.completed.Load() != 3 || metrics.rejected.Load() != 0 {
			t.Fatalf("comp=%d rej=%d, want 3/0", metrics.completed.Load(), metrics.rejected.Load())
		}
		if qCount.Load() != 1 {
			t.Fatalf("unchecked batch expected 1 simple query round-trip, got %d", qCount.Load())
		}
	})
}

func TestMicroBatcherErrorAndAmbiguousCommitFanOut(t *testing.T) {
	cases := []struct {
		name      string
		err       error
		ambig     bool
		want40001 uint64
		wantBP    uint64
		wantOther uint64
		wantAmbig uint64
	}{
		{
			name:      "conflict_40001",
			err:       &pgError{Code: "40001", Message: "could not serialize access"},
			want40001: 4,
		},
		{
			name:   "backpressure_XX000",
			err:    &pgError{Code: "XX000", Message: "immutable memtable capacity exhausted"},
			wantBP: 4,
		},
		{
			name:      "ambiguous_commit_drop",
			err:       errors.New("unexpected EOF"),
			ambig:     true,
			wantOther: 4,
			wantAmbig: 1,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			metrics, measure, _, getErr := newTestBatcherState()
			measure.Store(true)

			b := newMicroBatcher(batcherConfig{
				poolConns:  1,
				batchSize:  4,
				maxCallers: 4,
				linger:     50 * time.Millisecond,
				runBatch: func(_ *pgConn, _ []transfer, _ bool) (uint64, uint64, []bool, bool, error) {
					return 0, 0, nil, tc.ambig, tc.err
				},
				metrics: metrics,
			})
			reqs := make([]*batchReq, 4)
			for i := range reqs {
				reqs[i] = &batchReq{
					tx:   transfer{src: uint64(i + 1), dst: uint64(i + 2), amt: 1},
					done: make(chan struct{}, 1),
				}
				b.q <- reqs[i]
			}
			stopFlushers := startBatcherFlushers(b)
			for i, req := range reqs {
				<-req.done
				if req.outcome != outcomeFailed || !req.measured || req.ambig != tc.ambig || req.err != tc.err {
					t.Fatalf("req %d got outcome=%d measured=%v ambig=%v err=%v",
						i, req.outcome, req.measured, req.ambig, req.err)
				}
			}
			stopFlushers()

			if metrics.batchesFailed.Load() != 1 || metrics.failed.Load() != 4 {
				t.Fatalf("batchesFailed=%d failed=%d, want 1/4", metrics.batchesFailed.Load(), metrics.failed.Load())
			}
			if metrics.conflict40001.Load() != tc.want40001 ||
				metrics.backpressureErrors.Load() != tc.wantBP ||
				metrics.otherErrors.Load() != tc.wantOther ||
				metrics.ambiguousCommits.Load() != tc.wantAmbig {
				t.Fatalf("counts mismatch: 40001=%d bp=%d other=%d ambig=%d",
					metrics.conflict40001.Load(), metrics.backpressureErrors.Load(),
					metrics.otherErrors.Load(), metrics.ambiguousCommits.Load())
			}
			if tc.ambig && !strings.Contains(getErr(), "ambiguous COMMIT") {
				t.Fatalf("expected ambiguous COMMIT firstError, got %q", getErr())
			}
		})
	}
}

func TestMicroBatcherReconnectOnBrokenConn(t *testing.T) {
	var dropFirst atomic.Bool
	dropFirst.Store(true)
	addr, stopServer := startMockPGServerCustomQuery(t, func(c net.Conn, q string) {
		if dropFirst.CompareAndSwap(true, false) {
			_ = c.Close()
			return
		}
		writePGFrame(c, 'C', []byte("BEGIN\x00"))
		writePGFrame(c, 'C', []byte("UPDATE 2\x00"))
		writePGFrame(c, 'C', []byte("INSERT 0 2\x00"))
		writePGFrame(c, 'C', []byte("COMMIT\x00"))
		writePGFrame(c, 'Z', []byte{'I'})
	})
	defer stopServer()

	var dials atomic.Int64
	dial := func() (*pgConn, error) {
		dials.Add(1)
		return dialPG(addr, "postgres", "postgres")
	}

	metrics, measure, _, _ := newTestBatcherState()
	measure.Store(true)
	b := newMicroBatcher(batcherConfig{
		poolConns:     1,
		batchSize:     1,
		maxCallers:    1,
		linger:        0,
		checkBalances: false,
		dial:          dial,
		runBatch:      runValuesBatchWithMask,
		metrics:       metrics,
	})
	stopFlushers := startBatcherFlushers(b)
	defer stopFlushers()

	req := &batchReq{tx: transfer{src: 1, dst: 2, amt: 10}, done: make(chan struct{}, 1)}
	b.submit(req)
	if req.outcome != outcomeFailed || !req.ambig {
		t.Fatalf("first submit expected failed+ambig on dropped socket, got outcome=%d ambig=%v err=%v",
			req.outcome, req.ambig, req.err)
	}
	b.submit(req)
	if req.outcome != outcomeCompleted || req.ambig || req.err != nil {
		t.Fatalf("second submit after reconnect expected completed, got outcome=%d ambig=%v err=%v",
			req.outcome, req.ambig, req.err)
	}
	if dials.Load() < 2 {
		t.Fatalf("expected reconnect dial, got dials=%d", dials.Load())
	}
	if metrics.ambiguousCommits.Load() != 1 || metrics.batchesCompleted.Load() != 1 {
		t.Fatalf("ambig=%d batchesCompleted=%d, want 1/1",
			metrics.ambiguousCommits.Load(), metrics.batchesCompleted.Load())
	}
}

func TestMicroBatcherReconnectErrorCountedInRollbackOrReconnect(t *testing.T) {
	var dropFirst atomic.Bool
	dropFirst.Store(true)
	addr, stopServer := startMockPGServerCustomQuery(t, func(c net.Conn, _ string) {
		if dropFirst.CompareAndSwap(true, false) {
			_ = c.Close()
			return
		}
		writePGFrame(c, 'C', []byte("BEGIN\x00"))
		writePGFrame(c, 'C', []byte("UPDATE 2\x00"))
		writePGFrame(c, 'C', []byte("INSERT 0 2\x00"))
		writePGFrame(c, 'C', []byte("COMMIT\x00"))
		writePGFrame(c, 'Z', []byte{'I'})
	})
	defer stopServer()

	// Dial 1: initial connect (succeeds, then server drops socket on query 1).
	// Dial 2: inside rollbackOrReconnect (fails).
	// Dial 3: top of next flusher iteration (succeeds and commits).
	var dials atomic.Int64
	dial := func() (*pgConn, error) {
		if dials.Add(1) == 2 {
			return nil, errors.New("transient dial failure")
		}
		return dialPG(addr, "postgres", "postgres")
	}

	metrics, measure, _, _ := newTestBatcherState()
	measure.Store(true)
	b := newMicroBatcher(batcherConfig{
		poolConns:     1,
		batchSize:     1,
		maxCallers:    1,
		linger:        0,
		checkBalances: false,
		dial:          dial,
		runBatch:      runValuesBatchWithMask,
		metrics:       metrics,
	})
	stopFlushers := startBatcherFlushers(b)
	defer stopFlushers()

	req := &batchReq{tx: transfer{src: 1, dst: 2, amt: 10}, done: make(chan struct{}, 1)}
	b.submit(req)
	if req.outcome != outcomeFailed || !req.ambig {
		t.Fatalf("first submit expected failed+ambig, got outcome=%d ambig=%v err=%v",
			req.outcome, req.ambig, req.err)
	}
	b.submit(req)
	if req.outcome != outcomeCompleted || req.ambig || req.err != nil {
		t.Fatalf("second submit expected completed after dial 3, got outcome=%d ambig=%v err=%v",
			req.outcome, req.ambig, req.err)
	}
	if dials.Load() != 3 {
		t.Fatalf("dials=%d, want 3", dials.Load())
	}
	if got := metrics.reconnectErrors.Load(); got != 1 {
		t.Fatalf("reconnectErrors=%d, want 1 (failed dial inside rollbackOrReconnect)", got)
	}
	if metrics.ambiguousCommits.Load() != 1 || metrics.batchesCompleted.Load() != 1 {
		t.Fatalf("ambig=%d batchesCompleted=%d, want 1/1",
			metrics.ambiguousCommits.Load(), metrics.batchesCompleted.Load())
	}
}

func TestMicroBatcherRaceShutdownDrain(t *testing.T) {
	const (
		numCallers = 256
		poolConns  = 4
		batchSize  = 32
	)
	addr, stopServer := startMockPGServerCustomQuery(t, func(c net.Conn, q string) {
		switch {
		case strings.HasPrefix(q, "SELECT id, balance"):
			writePGFrame(c, 'D', encodeDataRow("1", "100000"))
			writePGFrame(c, 'D', encodeDataRow("2", "0"))
			writePGFrame(c, 'C', []byte("SELECT 2\x00"))
		default:
			writePGFrame(c, 'C', []byte("COMMIT\x00"))
		}
		writePGFrame(c, 'Z', []byte{'I'})
	})
	defer stopServer()

	metrics, measure, stop, _ := newTestBatcherState()
	b := newMicroBatcher(batcherConfig{
		poolConns:     poolConns,
		batchSize:     batchSize,
		maxCallers:    numCallers,
		linger:        2 * time.Millisecond,
		checkBalances: true,
		dial:          func() (*pgConn, error) { return dialPG(addr, "postgres", "postgres") },
		runBatch:      runValuesBatchWithMask,
		metrics:       metrics,
	})

	readyCh := make(chan error, poolConns)
	startCh := make(chan struct{})
	var flusherWG, callerWG sync.WaitGroup
	flusherWG.Add(poolConns)
	for s := 0; s < poolConns; s++ {
		go b.runFlusher(s, readyCh, startCh, &flusherWG)
	}
	for i := 0; i < poolConns; i++ {
		if err := <-readyCh; err != nil {
			t.Fatalf("flusher startup: %v", err)
		}
	}

	var callerComp, callerRej, callerFail atomic.Uint64
	callerWG.Add(numCallers)
	for w := 0; w < numCallers; w++ {
		go func(id int) {
			defer callerWG.Done()
			<-startCh
			req := &batchReq{done: make(chan struct{}, 1)}
			for !stop.Load() {
				if id%4 == 0 {
					req.tx = transfer{src: 2, dst: 1, amt: 10} // rejected (balance 0)
				} else {
					req.tx = transfer{src: 1, dst: 2, amt: 1} // accepted
				}
				b.submit(req)
				if !req.measured {
					continue
				}
				switch req.outcome {
				case outcomeCompleted:
					callerComp.Add(1)
				case outcomeRejected:
					callerRej.Add(1)
				case outcomeFailed:
					callerFail.Add(1)
				}
			}
		}(w)
	}

	close(startCh)
	time.Sleep(25 * time.Millisecond)
	measure.Store(true)
	time.Sleep(120 * time.Millisecond)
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
	case <-time.After(5 * time.Second):
		b.forceCloseConns()
		t.Fatal("batcher shutdown hung with c=256 pool=4")
	}

	if metrics.completed.Load() != callerComp.Load() {
		t.Fatalf("completed mismatch: flusher=%d callers=%d", metrics.completed.Load(), callerComp.Load())
	}
	if metrics.rejected.Load() != callerRej.Load() {
		t.Fatalf("rejected mismatch: flusher=%d callers=%d", metrics.rejected.Load(), callerRej.Load())
	}
	if metrics.failed.Load() != callerFail.Load() || metrics.failed.Load() != 0 {
		t.Fatalf("failed mismatch: flusher=%d callers=%d", metrics.failed.Load(), callerFail.Load())
	}
	if metrics.batchesCompleted.Load() == 0 {
		t.Fatalf("expected non-zero completed batches")
	}

	// Post-close submit must immediately return outcomeCanceled without blocking.
	late := &batchReq{done: make(chan struct{}, 1)}
	b.submit(late)
	if late.outcome != outcomeCanceled {
		t.Fatalf("post-close submit outcome=%d, want outcomeCanceled", late.outcome)
	}
}
