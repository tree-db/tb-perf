package main

import (
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	treedb "treedb.dev"
)

type transferStatus uint8

const (
	statusSuccess transferStatus = iota
	statusInsufficientBalance
	statusAccountNotFound
	statusFailed
)

type transferReq struct {
	source uint64
	dest   uint64
	amount int64
	resp   chan transferStatus
}

// ConfigSummary mirrors tb-perf coordinator/src/results.rs
type ConfigSummary struct {
	DatabaseType       string  `json:"database_type"`
	TestMode           string  `json:"test_mode"`
	NumAccounts        uint64  `json:"num_accounts"`
	InitialBalance     int64   `json:"initial_balance"`
	WarmupDurationSecs int     `json:"warmup_duration_secs"`
	TestDurationSecs   int     `json:"test_duration_secs"`
	NumRuns            int     `json:"num_runs"`
	Concurrency        int     `json:"concurrency"`
	ZipfianExponent    float64 `json:"zipfian_exponent"`
	ExecutorMode       string  `json:"executor_mode"`
	BatchMax           int     `json:"batch_max,omitempty"`
}

type RunResult struct {
	RunID              int     `json:"run_id"`
	DurationSecs       float64 `json:"duration_secs"`
	ThroughputTPS      float64 `json:"throughput_tps"`
	LatencyP50US       uint64  `json:"latency_p50_us"`
	LatencyP95US       uint64  `json:"latency_p95_us"`
	LatencyP99US       uint64  `json:"latency_p99_us"`
	LatencyP999US      uint64  `json:"latency_p999_us"`
	CompletedTransfers uint64  `json:"completed_transfers"`
	RejectedTransfers  uint64  `json:"rejected_transfers"`
	FailedTransfers    uint64  `json:"failed_transfers"`
	DroppedTransfers   uint64  `json:"dropped_transfers"`
	BalanceVerified    bool    `json:"balance_verified"`
	TotalBatches       uint64  `json:"total_batches,omitempty"`
	AvgBatchSize       float64 `json:"avg_batch_size,omitempty"`
	DiskBytes          int64   `json:"disk_bytes"`
}

type AggregateStats struct {
	Mean   float64 `json:"mean"`
	StdDev float64 `json:"stddev"`
	CV     float64 `json:"cv"`
	Min    float64 `json:"min"`
	Max    float64 `json:"max"`
}

type AggregateResults struct {
	Throughput     AggregateStats `json:"throughput"`
	LatencyP50     AggregateStats `json:"latency_p50"`
	LatencyP95     AggregateStats `json:"latency_p95"`
	LatencyP99     AggregateStats `json:"latency_p99"`
	LatencyP999    AggregateStats `json:"latency_p999"`
	TotalCompleted uint64         `json:"total_completed"`
	TotalRejected  uint64         `json:"total_rejected"`
	TotalFailed    uint64         `json:"total_failed"`
	TotalDropped   uint64         `json:"total_dropped"`
	ErrorRate      float64        `json:"error_rate"`
}

type TestResults struct {
	ConfigSummary ConfigSummary     `json:"config_summary"`
	Runs          []RunResult       `json:"runs"`
	Aggregate     *AggregateResults `json:"aggregate"`
	Warnings      []string          `json:"warnings"`
	Errors        []string          `json:"errors"`
}

type zipfSampler struct {
	n   uint64
	cdf []float64
}

func newZipfSampler(n uint64, s float64) (*zipfSampler, error) {
	if n < 2 {
		return nil, fmt.Errorf("num_accounts must be >= 2, got %d", n)
	}
	cdf := make([]float64, n)
	var sum float64
	if s == 0 {
		for i := uint64(0); i < n; i++ {
			sum += 1.0
			cdf[i] = sum
		}
	} else {
		for i := uint64(1); i <= n; i++ {
			sum += 1.0 / math.Pow(float64(i), s)
			cdf[i-1] = sum
		}
	}
	inv := 1.0 / sum
	for i := range cdf {
		cdf[i] *= inv
	}
	cdf[len(cdf)-1] = 1.0
	if cdf[0] >= 1.0 {
		return nil, fmt.Errorf("degenerate Zipfian CDF for num_accounts=%d zipf=%v: fewer than 2 reachable accounts", n, s)
	}
	return &zipfSampler{n: n, cdf: cdf}, nil
}

func (z *zipfSampler) sample(r *rand.Rand) uint64 {
	u := r.Float64()
	lo, hi := 0, len(z.cdf)-1
	for lo < hi {
		mid := lo + (hi-lo)/2
		if z.cdf[mid] < u {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return uint64(lo + 1)
}

func (z *zipfSampler) sampleExcluding(r *rand.Rand, excl uint64) uint64 {
	var pExcl float64
	if excl == 1 {
		pExcl = z.cdf[0]
	} else {
		pExcl = z.cdf[excl-1] - z.cdf[excl-2]
	}
	target := r.Float64() * (1.0 - pExcl)
	var before float64
	if excl > 1 {
		before = z.cdf[excl-2]
	}
	if target < before {
		lo, hi := 0, int(excl-2)
		for lo < hi {
			mid := lo + (hi-lo)/2
			if z.cdf[mid] < target {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		return uint64(lo + 1)
	}
	shifted := target + pExcl
	lo, hi := int(excl), len(z.cdf)-1
	for lo < hi {
		mid := lo + (hi-lo)/2
		if z.cdf[mid] < shifted {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return uint64(lo + 1)
}

func (z *zipfSampler) samplePair(r *rand.Rand) (uint64, uint64) {
	src := z.sample(r)
	for attempts := 0; attempts < 64; attempts++ {
		if dst := z.sample(r); dst != src {
			return src, dst
		}
	}
	return src, z.sampleExcluding(r, src)
}

func accountKey(buf []byte, id uint64) []byte {
	buf[0] = 'a'
	binary.BigEndian.PutUint64(buf[1:9], id)
	return buf[:9]
}

func transferKey(buf []byte, id uint64) []byte {
	buf[0] = 't'
	binary.BigEndian.PutUint64(buf[1:9], id)
	return buf[:9]
}

func encodeBalance(buf []byte, bal int64) []byte {
	binary.BigEndian.PutUint64(buf[:8], uint64(bal))
	return buf[:8]
}

func decodeBalance(b []byte) (int64, bool) {
	if len(b) < 8 {
		return 0, false
	}
	return int64(binary.BigEndian.Uint64(b[:8])), true
}

func encodeTransferVal(buf []byte, src, dst uint64, amount int64, ts int64) []byte {
	binary.BigEndian.PutUint64(buf[0:8], src)
	binary.BigEndian.PutUint64(buf[8:16], dst)
	binary.BigEndian.PutUint64(buf[16:24], uint64(amount))
	binary.BigEndian.PutUint64(buf[24:32], uint64(ts))
	return buf[:32]
}

func openTreeDB(parentDir, mode string) (*treedb.DB, string, error) {
	var opts treedb.Options
	switch mode {
	case "durable_single", "durable_batched":
		// Profile assigned after creating unique directory.
	case "relaxed_batched", "relaxed_single":
		// Profile assigned after creating unique directory.
	default:
		return nil, "", fmt.Errorf("unknown mode: %s", mode)
	}
	if err := os.MkdirAll(parentDir, 0o755); err != nil {
		return nil, "", err
	}
	runDir, err := os.MkdirTemp(parentDir, "run-*")
	if err != nil {
		return nil, "", err
	}
	switch mode {
	case "durable_single", "durable_batched":
		opts = treedb.OptionsFor(treedb.ProfileCommandWALDurable, runDir)
	case "relaxed_batched", "relaxed_single":
		opts = treedb.OptionsFor(treedb.ProfileCommandWALRelaxed, runDir)
	}
	db, err := treedb.Open(opts)
	if err != nil {
		_ = os.RemoveAll(runDir)
		return nil, "", err
	}
	return db, runDir, nil
}

func initAccounts(db *treedb.DB, numAccounts uint64, initialBalance int64) error {
	const chunk = 8192
	var kbuf [9]byte
	var vbuf [8]byte
	encodeBalance(vbuf[:], initialBalance)

	for start := uint64(1); start <= numAccounts; start += chunk {
		end := min(start+chunk-1, numAccounts)
		b := db.NewBatch()
		for id := start; id <= end; id++ {
			if err := b.Set(append([]byte(nil), accountKey(kbuf[:], id)...), append([]byte(nil), vbuf[:]...)); err != nil {
				_ = b.Close()
				return err
			}
		}
		if err := b.WriteSync(); err != nil {
			_ = b.Close()
			return err
		}
		if err := b.Close(); err != nil {
			return err
		}
	}
	return nil
}

func verifyTotalBalance(db *treedb.DB, numAccounts uint64, expected int64) (bool, int64, uint64, error) {
	it, err := db.Iterator([]byte{'a'}, []byte{'b'})
	if err != nil {
		return false, 0, 0, err
	}
	defer it.Close()

	var total int64
	var count uint64
	for it.Valid() {
		bal, ok := decodeBalance(it.Value())
		if !ok {
			return false, 0, count, fmt.Errorf("corrupt account value at key %x", it.Key())
		}
		if bal < 0 {
			return false, total, count, fmt.Errorf("negative balance %d at key %x", bal, it.Key())
		}
		if total > math.MaxInt64-bal {
			return false, total, count, fmt.Errorf("balance sum overflow at key %x (total=%d bal=%d)", it.Key(), total, bal)
		}
		total += bal
		count++
		it.Next()
	}
	if err := it.Error(); err != nil {
		return false, total, count, err
	}
	return count == numAccounts && total == expected, total, count, nil
}

func dirSizeBytes(dir string) int64 {
	var total int64
	_ = filepath.WalkDir(dir, func(_ string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, err := d.Info(); err == nil {
			total += info.Size()
		}
		return nil
	})
	return total
}

func aggregateStats(vals []float64) AggregateStats {
	if len(vals) == 0 {
		return AggregateStats{}
	}
	var sum float64
	minV, maxV := vals[0], vals[0]
	for _, v := range vals {
		sum += v
		if v < minV {
			minV = v
		}
		if v > maxV {
			maxV = v
		}
	}
	mean := sum / float64(len(vals))
	var variance float64
	for _, v := range vals {
		d := v - mean
		variance += d * d
	}
	stddev := math.Sqrt(variance / float64(len(vals)))
	cv := 0.0
	if mean > 0 {
		cv = stddev / mean
	}
	return AggregateStats{
		Mean:   mean,
		StdDev: stddev,
		CV:     cv,
		Min:    minV,
		Max:    maxV,
	}
}

func percentile(sorted []uint64, p float64) uint64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(math.Ceil(p/100.0*float64(len(sorted)))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

const lockStripes = 65536

func runSingleMode(
	db *treedb.DB,
	mode string,
	sampler *zipfSampler,
	concurrency int,
	minAmount, maxAmount int64,
	warmupDur, testDur time.Duration,
) (completed, rejected, failed uint64, latencies []uint64, err error) {
	locks := make([]sync.Mutex, lockStripes)
	var stop atomic.Bool
	var measure atomic.Bool
	var nextTXID atomic.Uint64
	var completedCount, rejectedCount, failedCount atomic.Uint64

	syncWrite := mode == "durable_single"

	latPerWorker := make([][]uint64, concurrency)
	var wg sync.WaitGroup
	wg.Add(concurrency)

	for w := 0; w < concurrency; w++ {
		go func(workerID int) {
			defer wg.Done()
			r := rand.New(rand.NewPCG(uint64(time.Now().UnixNano())+uint64(workerID)*1315423911, uint64(workerID+1)))
			var k1 [9]byte
			var k2 [9]byte
			var tk [9]byte
			var v1 [8]byte
			var v2 [8]byte
			var tv [32]byte
			amountSpan := maxAmount - minAmount + 1
			localLat := make([]uint64, 0, 16384)

			for !stop.Load() {
				src, dst := sampler.samplePair(r)
				amt := minAmount + r.Int64N(amountSpan)

				s1 := src & (lockStripes - 1)
				s2 := dst & (lockStripes - 1)
				t0 := time.Now()
				if s1 == s2 {
					locks[s1].Lock()
				} else if s1 < s2 {
					locks[s1].Lock()
					locks[s2].Lock()
				} else {
					locks[s2].Lock()
					locks[s1].Lock()
				}

				srcKey := accountKey(k1[:], src)
				dstKey := accountKey(k2[:], dst)
				sbBytes, errS := db.Get(srcKey)
				dbBytes, errD := db.Get(dstKey)
				var st transferStatus
				if errS != nil || errD != nil {
					st = statusFailed
				} else {
					sb, okS := decodeBalance(sbBytes)
					dbal, okD := decodeBalance(dbBytes)
					if !okS || !okD {
						st = statusAccountNotFound
					} else if sb < amt || dbal > math.MaxInt64-amt {
						if sb < amt {
							st = statusInsufficientBalance
						} else {
							st = statusFailed
						}
					} else {
						txID := nextTXID.Add(1)
						b := db.NewBatch()
						if err := b.Set(srcKey, encodeBalance(v1[:], sb-amt)); err != nil {
							_ = b.Close()
							st = statusFailed
						} else if err := b.Set(dstKey, encodeBalance(v2[:], dbal+amt)); err != nil {
							_ = b.Close()
							st = statusFailed
						} else if err := b.Set(transferKey(tk[:], txID), encodeTransferVal(tv[:], src, dst, amt, time.Now().UnixNano())); err != nil {
							_ = b.Close()
							st = statusFailed
						} else {
							var werr error
							if syncWrite {
								werr = b.WriteSync()
							} else {
								werr = b.Write()
							}
							_ = b.Close()
							if werr != nil {
								st = statusFailed
							} else {
								st = statusSuccess
							}
						}
					}
				}

				if s1 == s2 {
					locks[s1].Unlock()
				} else if s1 < s2 {
					locks[s2].Unlock()
					locks[s1].Unlock()
				} else {
					locks[s1].Unlock()
					locks[s2].Unlock()
				}
				latUS := uint64(time.Since(t0).Microseconds())

				if measure.Load() {
					switch st {
					case statusSuccess:
						completedCount.Add(1)
						localLat = append(localLat, latUS)
					case statusInsufficientBalance:
						rejectedCount.Add(1)
						localLat = append(localLat, latUS)
					default:
						failedCount.Add(1)
					}
				}
			}
			latPerWorker[workerID] = localLat
		}(w)
	}

	time.Sleep(warmupDur)
	measure.Store(true)
	time.Sleep(testDur)
	// End the measurement window before draining in-flight workers.
	measure.Store(false)
	stop.Store(true)
	wg.Wait()

	totalLen := 0
	for _, l := range latPerWorker {
		totalLen += len(l)
	}
	latencies = make([]uint64, 0, totalLen)
	for _, l := range latPerWorker {
		latencies = append(latencies, l...)
	}
	return completedCount.Load(), rejectedCount.Load(), failedCount.Load(), latencies, nil
}

func runBatchedMode(
	db *treedb.DB,
	mode string,
	sampler *zipfSampler,
	concurrency int,
	batchMax int,
	minAmount, maxAmount int64,
	warmupDur, testDur time.Duration,
) (completed, rejected, failed, totalBatches, totalBatchItems uint64, latencies []uint64, err error) {
	syncWrite := mode == "durable_batched"
	reqCh := make(chan transferReq, batchMax*2)
	var stop atomic.Bool
	var measure atomic.Bool
	var completedCount, rejectedCount, failedCount atomic.Uint64
	var batchCount, batchItemCount atomic.Uint64

	var procWG sync.WaitGroup
	procWG.Add(1)
	go func() {
		defer procWG.Done()
		batchReqs := make([]transferReq, 0, batchMax)
		statuses := make([]transferStatus, 0, batchMax)
		touched := make(map[uint64]int64, batchMax)
		var nextTXID uint64
		var kbuf [9]byte

		for {
			req, ok := <-reqCh
			if !ok {
				return
			}
			batchReqs = batchReqs[:0]
			batchReqs = append(batchReqs, req)
		drain:
			for len(batchReqs) < batchMax {
				select {
				case r, ok := <-reqCh:
					if !ok {
						break drain
					}
					batchReqs = append(batchReqs, r)
				default:
					break drain
				}
			}

			clear(touched)
			statuses = statuses[:0]
			b := db.NewBatch()
			dirty := false
			nowNS := time.Now().UnixNano()

			for _, r := range batchReqs {
				srcBal, hasSrc := touched[r.source]
				if !hasSrc {
					val, gerr := db.Get(accountKey(kbuf[:], r.source))
					if gerr != nil {
						statuses = append(statuses, statusFailed)
						continue
					}
					bal, decOK := decodeBalance(val)
					if !decOK {
						statuses = append(statuses, statusAccountNotFound)
						continue
					}
					srcBal = bal
				}

				if srcBal < r.amount {
					statuses = append(statuses, statusInsufficientBalance)
					continue
				}

				dstBal, hasDst := touched[r.dest]
				if !hasDst {
					val, gerr := db.Get(accountKey(kbuf[:], r.dest))
					if gerr != nil {
						statuses = append(statuses, statusFailed)
						continue
					}
					bal, decOK := decodeBalance(val)
					if !decOK {
						statuses = append(statuses, statusAccountNotFound)
						continue
					}
					dstBal = bal
				}

				if dstBal > math.MaxInt64-r.amount {
					statuses = append(statuses, statusFailed)
					continue
				}
				newSrc := srcBal - r.amount
				newDst := dstBal + r.amount
				nextTXID++
				var tkLocal [9]byte
				var tvLocal [32]byte
				if err := b.Set(transferKey(tkLocal[:], nextTXID), encodeTransferVal(tvLocal[:], r.source, r.dest, r.amount, nowNS)); err != nil {
					statuses = append(statuses, statusFailed)
					continue
				}
				touched[r.source] = newSrc
				touched[r.dest] = newDst
				dirty = true
				statuses = append(statuses, statusSuccess)
			}

			var writeErr error
			if dirty {
				for accID, bal := range touched {
					ak := make([]byte, 9)
					av := make([]byte, 8)
					accountKey(ak, accID)
					encodeBalance(av, bal)
					if err := b.Set(ak, av); err != nil {
						writeErr = err
						break
					}
				}
				if writeErr == nil {
					if syncWrite {
						writeErr = b.WriteSync()
					} else {
						writeErr = b.Write()
					}
				}
			}
			_ = b.Close()

			if writeErr != nil {
				for i := range batchReqs {
					batchReqs[i].resp <- statusFailed
				}
			} else {
				for i := range batchReqs {
					batchReqs[i].resp <- statuses[i]
				}
			}

			if measure.Load() {
				batchCount.Add(1)
				batchItemCount.Add(uint64(len(batchReqs)))
			}
		}
	}()

	latPerWorker := make([][]uint64, concurrency)
	var wg sync.WaitGroup
	wg.Add(concurrency)
	for w := 0; w < concurrency; w++ {
		go func(workerID int) {
			defer wg.Done()
			r := rand.New(rand.NewPCG(uint64(time.Now().UnixNano())+uint64(workerID)*2654435761, uint64(workerID+1)))
			respCh := make(chan transferStatus, 1)
			amountSpan := maxAmount - minAmount + 1
			localLat := make([]uint64, 0, 16384)

			for !stop.Load() {
				src, dst := sampler.samplePair(r)
				amt := minAmount + r.Int64N(amountSpan)
				t0 := time.Now()
				reqCh <- transferReq{source: src, dest: dst, amount: amt, resp: respCh}
				st := <-respCh
				latUS := uint64(time.Since(t0).Microseconds())

				if measure.Load() {
					switch st {
					case statusSuccess:
						completedCount.Add(1)
						localLat = append(localLat, latUS)
					case statusInsufficientBalance:
						rejectedCount.Add(1)
						localLat = append(localLat, latUS)
					default:
						failedCount.Add(1)
					}
				}
			}
			latPerWorker[workerID] = localLat
		}(w)
	}

	time.Sleep(warmupDur)
	measure.Store(true)
	time.Sleep(testDur)
	// End the measurement window before draining in-flight requests/batches.
	measure.Store(false)
	stop.Store(true)
	wg.Wait()
	close(reqCh)
	procWG.Wait()

	totalLen := 0
	for _, l := range latPerWorker {
		totalLen += len(l)
	}
	latencies = make([]uint64, 0, totalLen)
	for _, l := range latPerWorker {
		latencies = append(latencies, l...)
	}
	return completedCount.Load(), rejectedCount.Load(), failedCount.Load(), batchCount.Load(), batchItemCount.Load(), latencies, nil
}

func main() {
	dir := flag.String("dir", "/tmp/treedb-tbperf-data", "TreeDB data directory")
	mode := flag.String("mode", "durable_batched", "durable_single | durable_batched | relaxed_batched | relaxed_single")
	concurrency := flag.Int("concurrency", 4, "Concurrent workers")
	numAccounts := flag.Uint64("num-accounts", 1000, "Number of accounts")
	zipfExp := flag.Float64("zipf", 1.0, "Zipfian exponent")
	initialBalance := flag.Int64("initial-balance", 1000000, "Initial balance per account")
	minAmount := flag.Int64("min-amount", 1, "Min transfer amount")
	maxAmount := flag.Int64("max-amount", 1000, "Max transfer amount")
	warmupSecs := flag.Int("warmup-secs", 5, "Warmup duration in seconds")
	testSecs := flag.Int("test-secs", 10, "Measurement duration in seconds")
	runs := flag.Int("runs", 1, "Number of runs")
	batchMax := flag.Int("batch-max", 8190, "Maximum batch size for batched mode")
	output := flag.String("output", "", "Optional JSON output path")
	flag.Parse()

	if *concurrency <= 0 {
		fmt.Fprintf(os.Stderr, "invalid -concurrency %d: must be >= 1\n", *concurrency)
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
	if *zipfExp < 0 || math.IsNaN(*zipfExp) || math.IsInf(*zipfExp, 0) {
		fmt.Fprintf(os.Stderr, "invalid -zipf %v: must be finite and >= 0\n", *zipfExp)
		os.Exit(1)
	}
	if *runs < 1 {
		fmt.Fprintf(os.Stderr, "invalid -runs %d: must be >= 1\n", *runs)
		os.Exit(1)
	}
	if (*mode == "durable_batched" || *mode == "relaxed_batched") && *batchMax < 1 {
		fmt.Fprintf(os.Stderr, "invalid -batch-max %d: must be >= 1 for batched mode\n", *batchMax)
		os.Exit(1)
	}
	if *initialBalance < 0 || uint64(*initialBalance) > math.MaxInt64 / *numAccounts {
		fmt.Fprintf(os.Stderr, "invalid -initial-balance %d for -num-accounts %d: total exceeds MaxInt64 or is negative\n", *initialBalance, *numAccounts)
		os.Exit(1)
	}

	sampler, err := newZipfSampler(*numAccounts, *zipfExp)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid Zipf configuration: %v\n", err)
		os.Exit(1)
	}
	warmupDur := time.Duration(*warmupSecs) * time.Second
	testDur := time.Duration(*testSecs) * time.Second
	expectedTotal := int64(*numAccounts) * *initialBalance

	results := TestResults{
		ConfigSummary: ConfigSummary{
			DatabaseType:       "TreeDB_" + *mode,
			TestMode:           "max_throughput",
			NumAccounts:        *numAccounts,
			InitialBalance:     *initialBalance,
			WarmupDurationSecs: *warmupSecs,
			TestDurationSecs:   *testSecs,
			NumRuns:            *runs,
			Concurrency:        *concurrency,
			ZipfianExponent:    *zipfExp,
			ExecutorMode:       *mode,
		},
		Runs:     make([]RunResult, 0, *runs),
		Warnings: []string{},
		Errors:   []string{},
	}
	if *mode == "durable_batched" || *mode == "relaxed_batched" {
		results.ConfigSummary.BatchMax = *batchMax
	}

	var tpsList, p50List, p95List, p99List, p999List []float64
	var sumCompleted, sumRejected, sumFailed uint64
	anyBalanceFailed := false

	for runID := 1; runID <= *runs; runID++ {
		db, runDir, err := openTreeDB(*dir, *mode)
		if err != nil {
			fmt.Fprintf(os.Stderr, "openTreeDB failed: %v\n", err)
			os.Exit(1)
		}
		if err := initAccounts(db, *numAccounts, *initialBalance); err != nil {
			_ = db.Close()
			_ = os.RemoveAll(runDir)
			fmt.Fprintf(os.Stderr, "initAccounts failed: %v\n", err)
			os.Exit(1)
		}

		t0 := time.Now()
		var completed, rejected, failed, batches, batchItems uint64
		var latencies []uint64
		switch *mode {
		case "durable_single", "relaxed_single":
			completed, rejected, failed, latencies, err = runSingleMode(db, *mode, sampler, *concurrency, *minAmount, *maxAmount, warmupDur, testDur)
		case "durable_batched", "relaxed_batched":
			completed, rejected, failed, batches, batchItems, latencies, err = runBatchedMode(db, *mode, sampler, *concurrency, *batchMax, *minAmount, *maxAmount, warmupDur, testDur)
		}
		elapsed := time.Since(t0).Seconds()
		if err != nil {
			_ = db.Close()
			_ = os.RemoveAll(runDir)
			fmt.Fprintf(os.Stderr, "workload failed: %v\n", err)
			os.Exit(1)
		}

		ok, totalBal, accCount, verr := verifyTotalBalance(db, *numAccounts, expectedTotal)
		if verr != nil || !ok {
			anyBalanceFailed = true
			results.Errors = append(results.Errors, fmt.Sprintf("Balance verification failed run %d: ok=%v total=%d expected=%d count=%d err=%v", runID, ok, totalBal, expectedTotal, accCount, verr))
		}
		diskBytes := dirSizeBytes(runDir)
		_ = db.Close()
		_ = os.RemoveAll(runDir)

		slices.Sort(latencies)
		p50 := percentile(latencies, 50)
		p95 := percentile(latencies, 95)
		p99 := percentile(latencies, 99)
		p999 := percentile(latencies, 99.9)
		tps := float64(completed+rejected) / testDur.Seconds()
		avgBatch := 0.0
		if batches > 0 {
			avgBatch = float64(batchItems) / float64(batches)
		}

		rr := RunResult{
			RunID:              runID,
			DurationSecs:       elapsed,
			ThroughputTPS:      tps,
			LatencyP50US:       p50,
			LatencyP95US:       p95,
			LatencyP99US:       p99,
			LatencyP999US:      p999,
			CompletedTransfers: completed,
			RejectedTransfers:  rejected,
			FailedTransfers:    failed,
			DroppedTransfers:   0,
			BalanceVerified:    ok && verr == nil,
			TotalBatches:       batches,
			AvgBatchSize:       avgBatch,
			DiskBytes:          diskBytes,
		}
		results.Runs = append(results.Runs, rr)
		tpsList = append(tpsList, tps)
		p50List = append(p50List, float64(p50))
		p95List = append(p95List, float64(p95))
		p99List = append(p99List, float64(p99))
		p999List = append(p999List, float64(p999))
		sumCompleted += completed
		sumRejected += rejected
		sumFailed += failed

		fmt.Printf("[TreeDB %s] run %d/%d: %.1f TPS | completed=%d rejected=%d failed=%d | p50=%dus p95=%dus p99=%dus p999=%dus | avg_batch=%.1f | balance_ok=%v | disk=%.1fMB\n",
			*mode, runID, *runs, tps, completed, rejected, failed, p50, p95, p99, p999, avgBatch, rr.BalanceVerified, float64(diskBytes)/(1024*1024))
	}

	totalReqs := sumCompleted + sumRejected + sumFailed
	errRate := 0.0
	if totalReqs > 0 {
		errRate = float64(sumFailed) / float64(totalReqs)
	}
	results.Aggregate = &AggregateResults{
		Throughput:     aggregateStats(tpsList),
		LatencyP50:     aggregateStats(p50List),
		LatencyP95:     aggregateStats(p95List),
		LatencyP99:     aggregateStats(p99List),
		LatencyP999:    aggregateStats(p999List),
		TotalCompleted: sumCompleted,
		TotalRejected:  sumRejected,
		TotalFailed:    sumFailed,
		TotalDropped:   0,
		ErrorRate:      errRate,
	}

	if *output != "" {
		if err := os.MkdirAll(filepath.Dir(*output), 0o755); err != nil {
			fmt.Fprintf(os.Stderr, "mkdir failed: %v\n", err)
			os.Exit(1)
		}
		data, _ := json.MarshalIndent(results, "", "  ")
		if err := os.WriteFile(*output, data, 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "write json failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Saved JSON to %s\n", *output)
	}
	if anyBalanceFailed {
		fmt.Fprintf(os.Stderr, "balance verification FAILED on one or more runs (see JSON errors)\n")
		os.Exit(1)
	}
}
