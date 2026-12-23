package main

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

const (
	outcomeCompleted uint8 = iota + 1
	outcomeRejected
	outcomeFailed
	outcomeCanceled
)

var errBatcherClosed = errors.New("micro-batcher closed")

type batchReq struct {
	tx       transfer
	done     chan struct{} // buffered size 1, reused per caller goroutine
	outcome  uint8
	err      error
	ambig    bool
	measured bool
}

type batchRunFunc func(c *pgConn, batch []transfer, checkBalances bool) (completed, rejected uint64, acceptedMask []bool, ambiguous bool, err error)

type batcherMetrics struct {
	measure            *atomic.Bool
	stop               *atomic.Bool
	completed          *atomic.Uint64
	rejected           *atomic.Uint64
	failed             *atomic.Uint64
	conflict40001      *atomic.Uint64
	backpressureErrors *atomic.Uint64
	otherErrors        *atomic.Uint64
	ambiguousCommits   *atomic.Uint64
	reconnectErrors    *atomic.Uint64
	batchesCompleted   *atomic.Uint64
	batchesFailed      *atomic.Uint64
	recordErr          func(error)
}

type batcherConfig struct {
	poolConns     int
	batchSize     int
	maxCallers    int
	linger        time.Duration
	checkBalances bool
	dial          func() (*pgConn, error)
	runBatch      batchRunFunc
	metrics       batcherMetrics
}

// microBatcher coalesces single-transfer submissions from c caller goroutines
// onto poolConns persistent backend PG-wire connections executing runValuesBatchWithMask.
//
// Full batches flush immediately without waiting for linger (work-conserving).
// Only one flusher collects at a time (collectMu) so partial batches coalesce
// across concurrent arrivals instead of fragmenting across poolConns.
type microBatcher struct {
	poolConns     int
	batchSize     int
	linger        time.Duration
	checkBalances bool
	dial          func() (*pgConn, error)
	runBatch      batchRunFunc
	metrics       batcherMetrics

	mu        sync.Mutex
	closed    bool
	q         chan *batchReq
	collectMu sync.Mutex

	connsMu     sync.Mutex
	activeConns []*pgConn

	latBatchPerFlusher [][]uint64
}

func newMicroBatcher(cfg batcherConfig) *microBatcher {
	if cfg.runBatch == nil {
		cfg.runBatch = runValuesBatchWithMask
	}
	qCap := cfg.maxCallers
	if cfg.batchSize > qCap {
		qCap = cfg.batchSize
	}
	if qCap < 1 {
		qCap = 1
	}
	return &microBatcher{
		poolConns:          cfg.poolConns,
		batchSize:          cfg.batchSize,
		linger:             cfg.linger,
		checkBalances:      cfg.checkBalances,
		dial:               cfg.dial,
		runBatch:           cfg.runBatch,
		metrics:            cfg.metrics,
		q:                  make(chan *batchReq, qCap),
		activeConns:        make([]*pgConn, cfg.poolConns),
		latBatchPerFlusher: make([][]uint64, cfg.poolConns),
	}
}

// submit enqueues req and blocks until its containing batch completes or the batcher closes.
// Callers reuse req (including its buffered done channel) across operations.
func (b *microBatcher) submit(req *batchReq) {
	req.outcome = 0
	req.err = nil
	req.ambig = false
	req.measured = false

	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		req.outcome = outcomeCanceled
		req.err = errBatcherClosed
		return
	}
	// q capacity >= maxCallers guarantees enqueue never blocks while holding mu.
	b.q <- req
	b.mu.Unlock()

	<-req.done
}

// close prevents new submissions and wakes flushers to drain any already-enqueued requests.
func (b *microBatcher) close() {
	b.mu.Lock()
	if !b.closed {
		b.closed = true
		close(b.q)
	}
	b.mu.Unlock()
}

// forceCloseConns forcibly closes all active backend sockets to unblock wedged I/O during shutdown.
func (b *microBatcher) forceCloseConns() {
	b.connsMu.Lock()
	for _, c := range b.activeConns {
		if c != nil {
			_ = c.conn.Close()
		}
	}
	b.connsMu.Unlock()
}

func (b *microBatcher) setActiveConn(slot int, c *pgConn) {
	b.connsMu.Lock()
	b.activeConns[slot] = c
	b.connsMu.Unlock()
}

func (b *microBatcher) collectBatch(dst []*batchReq, timer *time.Timer) ([]*batchReq, bool) {
	dst = dst[:0]
	b.collectMu.Lock()
	defer b.collectMu.Unlock()

	req, ok := <-b.q
	if !ok {
		return dst, false
	}
	dst = append(dst, req)

	// Drain any immediately queued requests without arming the linger timer.
	for len(dst) < b.batchSize {
		select {
		case req, ok = <-b.q:
			if !ok {
				return dst, true
			}
			dst = append(dst, req)
		default:
			goto maybeWait
		}
	}
	return dst, true

maybeWait:
	if b.linger <= 0 || timer == nil {
		return dst, true
	}
	timer.Reset(b.linger)
	for len(dst) < b.batchSize {
		select {
		case req, ok = <-b.q:
			if !ok {
				timer.Stop()
				return dst, true
			}
			dst = append(dst, req)
		case <-timer.C:
			return dst, true
		}
	}
	timer.Stop()
	return dst, true
}

func (b *microBatcher) runFlusher(slot int, readyCh chan<- error, startCh <-chan struct{}, wg *sync.WaitGroup) {
	defer wg.Done()

	var c *pgConn
	if b.dial != nil {
		nc, err := b.dial()
		if err != nil {
			b.metrics.recordErr(err)
			readyCh <- fmt.Errorf("pool flusher %d connect failed: %w", slot, err)
			return
		}
		c = nc
		b.setActiveConn(slot, c)
	}
	defer func() {
		b.setActiveConn(slot, nil)
		if c != nil {
			c.close()
		}
	}()

	readyCh <- nil
	<-startCh

	var timer *time.Timer
	if b.linger > 0 {
		timer = time.NewTimer(time.Hour)
		timer.Stop()
		defer timer.Stop()
	}

	reqBuf := make([]*batchReq, 0, b.batchSize)
	txBuf := make([]transfer, 0, b.batchSize)
	localBatch := make([]uint64, 0, 1024)
	defer func() {
		b.latBatchPerFlusher[slot] = localBatch
	}()

	for {
		batch, ok := b.collectBatch(reqBuf, timer)
		if !ok {
			return
		}
		reqBuf = batch

		if b.dial != nil && (c == nil || c.broken) {
			if b.metrics.stop.Load() {
				b.cancelBatch(batch)
				continue
			}
			nc, derr := b.dial()
			if derr != nil {
				b.failBatch(batch, derr, false)
				if b.metrics.measure.Load() {
					b.metrics.reconnectErrors.Add(1)
				}
				if !b.metrics.stop.Load() {
					time.Sleep(10 * time.Millisecond)
				}
				continue
			}
			b.connsMu.Lock()
			if b.metrics.stop.Load() {
				b.connsMu.Unlock()
				nc.close()
				b.cancelBatch(batch)
				continue
			}
			c = nc
			b.activeConns[slot] = c
			b.connsMu.Unlock()
		}

		txBuf = txBuf[:0]
		for _, req := range batch {
			txBuf = append(txBuf, req.tx)
		}

		t0 := time.Now()
		comp, rej, mask, ambig, berr := b.runBatch(c, txBuf, b.checkBalances)
		batchLatUS := uint64(time.Since(t0).Microseconds())

		if berr != nil {
			b.failBatch(batch, berr, ambig)
			if b.dial != nil {
				var derr error
				c, derr = rollbackOrReconnect(c, slot, b.activeConns, &b.connsMu, b.metrics.stop, b.dial)
				if derr != nil {
					b.metrics.recordErr(derr)
					if b.metrics.measure.Load() {
						b.metrics.reconnectErrors.Add(1)
					}
				}
			}
			continue
		}

		measured := b.metrics.measure.Load()
		if measured {
			b.metrics.batchesCompleted.Add(1)
			b.metrics.completed.Add(comp)
			b.metrics.rejected.Add(rej)
			localBatch = append(localBatch, batchLatUS)
		}
		for i, req := range batch {
			if mask == nil || (i < len(mask) && mask[i]) {
				req.outcome = outcomeCompleted
			} else {
				req.outcome = outcomeRejected
			}
			req.measured = measured
			req.err = nil
			req.ambig = false
			req.done <- struct{}{}
		}
	}
}

func (b *microBatcher) cancelBatch(batch []*batchReq) {
	for _, req := range batch {
		req.outcome = outcomeCanceled
		req.err = errBatcherClosed
		req.ambig = false
		req.measured = false
		req.done <- struct{}{}
	}
}

func (b *microBatcher) failBatch(batch []*batchReq, err error, ambig bool) {
	if ambig {
		b.metrics.ambiguousCommits.Add(1)
		b.metrics.recordErr(fmt.Errorf("ambiguous COMMIT outcome on wire error: %w", err))
	} else {
		b.metrics.recordErr(err)
	}
	measured := b.metrics.measure.Load()
	if measured {
		count := uint64(len(batch))
		b.metrics.batchesFailed.Add(1)
		b.metrics.failed.Add(count)
		if isConflict40001(err) {
			b.metrics.conflict40001.Add(count)
		} else if isBackpressureErr(err) {
			b.metrics.backpressureErrors.Add(count)
		} else {
			b.metrics.otherErrors.Add(count)
		}
	}
	for _, req := range batch {
		req.outcome = outcomeFailed
		req.err = err
		req.ambig = ambig
		req.measured = measured
		req.done <- struct{}{}
	}
}
