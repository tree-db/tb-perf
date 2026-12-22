package main

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Minimal PostgreSQL wire protocol v3 client (trust/no-auth or passwordless local)
type pgConn struct {
	conn   net.Conn
	br     *bufio.Reader
	broken bool
}

func dialPG(addr, user, db string) (*pgConn, error) {
	conn, err := net.DialTimeout("tcp", addr, 10*time.Second)
	if err != nil {
		return nil, err
	}
	c := &pgConn{conn: conn, br: bufio.NewReaderSize(conn, 64*1024)}
	if err := c.startup(user, db); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return c, nil
}

func (c *pgConn) close() {
	if !c.broken {
		_ = c.conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
		_, _ = c.conn.Write([]byte{'X', 0, 0, 0, 4})
	}
	c.broken = true
	_ = c.conn.Close()
}

func (c *pgConn) failIO(err error) error {
	c.broken = true
	_ = c.conn.Close()
	return err
}

func (c *pgConn) readMsg() (byte, []byte, error) {
	var hdr [5]byte
	if _, err := io.ReadFull(c.br, hdr[:]); err != nil {
		return 0, nil, err
	}
	msgType := hdr[0]
	length := int(binary.BigEndian.Uint32(hdr[1:5]))
	if length < 4 {
		return 0, nil, fmt.Errorf("invalid pg msg length %d", length)
	}
	body := make([]byte, length-4)
	if len(body) > 0 {
		if _, err := io.ReadFull(c.br, body); err != nil {
			return 0, nil, err
		}
	}
	return msgType, body, nil
}

func (c *pgConn) startup(user, db string) error {
	_ = c.conn.SetDeadline(time.Now().Add(10 * time.Second))
	defer c.conn.SetDeadline(time.Time{})
	var payload []byte
	var ver [4]byte
	binary.BigEndian.PutUint32(ver[:], 196608) // v3.0
	payload = append(payload, ver[:]...)
	payload = append(payload, "user\x00"...)
	payload = append(payload, user...)
	payload = append(payload, 0)
	payload = append(payload, "database\x00"...)
	payload = append(payload, db...)
	payload = append(payload, 0, 0)

	var frame [4]byte
	binary.BigEndian.PutUint32(frame[:], uint32(4+len(payload)))
	if _, err := c.conn.Write(append(frame[:], payload...)); err != nil {
		return err
	}
	for {
		mt, body, err := c.readMsg()
		if err != nil {
			return err
		}
		switch mt {
		case 'R':
			if len(body) >= 4 {
				authType := binary.BigEndian.Uint32(body[:4])
				if authType == 0 {
					continue
				}
				return fmt.Errorf("unsupported auth type %d", authType)
			}
		case 'Z':
			return nil
		case 'E':
			return fmt.Errorf("startup error: %s", parsePGError(body))
		default:
			// Ignore S, K, N, etc.
		}
	}
}

type pgError struct {
	Code    string
	Message string
}

func (e *pgError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("pg error (%s): %s", e.Code, e.Message)
	}
	return fmt.Sprintf("pg error: %s", e.Message)
}

func isConflict40001(err error) bool {
	if err == nil {
		return false
	}
	var pe *pgError
	if errors.As(err, &pe) {
		if pe.Code == "40001" {
			return true
		}
		if pe.Code != "" {
			return false
		}
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "40001") || strings.Contains(msg, "serialization failure") || strings.Contains(msg, "could not serialize")
}

func parsePGError(body []byte) *pgError {
	pe := &pgError{}
	i := 0
	for i < len(body) && body[i] != 0 {
		t := body[i]
		i++
		end := i
		for end < len(body) && body[end] != 0 {
			end++
		}
		val := string(body[i:end])
		switch t {
		case 'C':
			pe.Code = val
		case 'M':
			pe.Message = val
		}
		i = end + 1
	}
	if pe.Message == "" {
		pe.Message = string(body)
	}
	return pe
}

func (c *pgConn) query(sql string) ([][]string, error) {
	if c.broken {
		return nil, fmt.Errorf("connection closed after prior wire error")
	}
	_ = c.conn.SetDeadline(time.Now().Add(30 * time.Second))
	defer c.conn.SetDeadline(time.Time{})
	length := uint32(4 + len(sql) + 1)
	buf := make([]byte, 1+length)
	buf[0] = 'Q'
	binary.BigEndian.PutUint32(buf[1:5], length)
	copy(buf[5:], sql)
	buf[len(buf)-1] = 0
	if _, err := c.conn.Write(buf); err != nil {
		return nil, c.failIO(err)
	}

	var rows [][]string
	var firstErr error
	for {
		mt, body, err := c.readMsg()
		if err != nil {
			return nil, c.failIO(err)
		}
		switch mt {
		case 'D':
			if len(body) < 2 {
				continue
			}
			ncols := int(binary.BigEndian.Uint16(body[:2]))
			row := make([]string, ncols)
			off := 2
			for col := 0; col < ncols; col++ {
				if off+4 > len(body) {
					break
				}
				flen := int(int32(binary.BigEndian.Uint32(body[off : off+4])))
				off += 4
				if flen >= 0 && off+flen <= len(body) {
					row[col] = string(body[off : off+flen])
					off += flen
				}
			}
			rows = append(rows, row)
		case 'E':
			if firstErr == nil {
				firstErr = parsePGError(body)
			}
		case 'Z':
			return rows, firstErr
		default:
			// Ignore T, C, N, I, etc.
		}
	}
}

type zipfSampler struct {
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
	return &zipfSampler{cdf: cdf}, nil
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

type LatencyStats struct {
	Count  int    `json:"count"`
	P50US  uint64 `json:"p50_us"`
	P95US  uint64 `json:"p95_us"`
	P99US  uint64 `json:"p99_us"`
	P999US uint64 `json:"p999_us"`
}

func computeLatencyStats(samples []uint64) LatencyStats {
	if len(samples) == 0 {
		return LatencyStats{}
	}
	slices.Sort(samples)
	return LatencyStats{
		Count:  len(samples),
		P50US:  percentile(samples, 50),
		P95US:  percentile(samples, 95),
		P99US:  percentile(samples, 99),
		P999US: percentile(samples, 99.9),
	}
}

type Result struct {
	Label              string       `json:"label"`
	Addr               string       `json:"addr"`
	Concurrency        int          `json:"concurrency"`
	NumAccounts        uint64       `json:"num_accounts"`
	Zipf               float64      `json:"zipf"`
	WarmupSecs         int          `json:"warmup_secs"`
	TestSecs           int          `json:"test_secs"`
	TPS                float64      `json:"tps"`
	Completed          uint64       `json:"completed"`
	Rejected           uint64       `json:"rejected"`
	RejectedPct        float64      `json:"rejected_pct"`
	Failed             uint64       `json:"failed"`
	Conflict40001      uint64       `json:"conflict_40001"`
	OtherFailed        uint64       `json:"other_failed"`
	LatencyP50US       uint64       `json:"latency_p50_us"`
	LatencyP95US       uint64       `json:"latency_p95_us"`
	LatencyP99US       uint64       `json:"latency_p99_us"`
	LatencyP999US      uint64       `json:"latency_p999_us"`
	LatencyCommitted   LatencyStats `json:"latency_committed"`
	LatencyRejected    LatencyStats `json:"latency_rejected"`
	LatencyFailed      LatencyStats `json:"latency_failed"`
	BalanceVerified    bool         `json:"balance_verified"`
	ObservedBalanceSum int64        `json:"observed_balance_sum"`
	ExpectedBalanceSum int64        `json:"expected_balance_sum"`
	FirstError         string       `json:"first_error,omitempty"`
	AmbiguousCommits   uint64       `json:"ambiguous_commits,omitempty"`
}

func main() {
	addr := flag.String("addr", "127.0.0.1:15432", "PG wire host:port")
	user := flag.String("user", "postgres", "PG user")
	db := flag.String("db", "postgres", "PG database")
	label := flag.String("label", "treedb_pgwire", "Label for output")
	concurrency := flag.Int("concurrency", 4, "Concurrent connections/workers")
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
				fmt.Fprintf(os.Stderr, "seed accounts failed at %d: %v\n", start, err)
				os.Exit(1)
			}
		}
		c.close()
	}

	var stop, measure atomic.Bool
	var completed, rejected, failed, conflict40001, otherFailed, ambiguousCommits atomic.Uint64
	var firstErrMu sync.Mutex
	var firstErr string
	recordErr := func(err error) {
		firstErrMu.Lock()
		if firstErr == "" && err != nil {
			firstErr = err.Error()
		}
		firstErrMu.Unlock()
	}

	latCompPerWorker := make([][]uint64, *concurrency)
	latRejPerWorker := make([][]uint64, *concurrency)
	latFailPerWorker := make([][]uint64, *concurrency)
	connsMu := sync.Mutex{}
	activeConns := make([]*pgConn, *concurrency)
	readyCh := make(chan error, *concurrency)
	startCh := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(*concurrency)

	for w := 0; w < *concurrency; w++ {
		go func(workerID int) {
			defer wg.Done()
			c, err := dialPG(*addr, *user, *db)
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
			span := *maxAmount - *minAmount + 1
			localLatComp := make([]uint64, 0, 8192)
			localLatRej := make([]uint64, 0, 256)
			localLatFail := make([]uint64, 0, 256)
			recordFailure := func(err error, t0 time.Time) {
				if err != nil {
					recordErr(err)
				}
				if measure.Load() {
					failed.Add(1)
					if isConflict40001(err) {
						conflict40001.Add(1)
					} else {
						otherFailed.Add(1)
					}
					if !t0.IsZero() {
						localLatFail = append(localLatFail, uint64(time.Since(t0).Microseconds()))
					}
				}
			}

			rollbackOrReconnect := func() {
				if c == nil || c.broken {
					c = nil
					connsMu.Lock()
					activeConns[workerID] = nil
					connsMu.Unlock()
					if !stop.Load() {
						if nc, derr := dialPG(*addr, *user, *db); derr == nil {
							c = nc
							connsMu.Lock()
							activeConns[workerID] = c
							connsMu.Unlock()
						}
					}
					return
				}
				if _, rerr := c.query("ROLLBACK"); rerr != nil && c.broken {
					c = nil
					connsMu.Lock()
					activeConns[workerID] = nil
					connsMu.Unlock()
				}
			}

			for !stop.Load() {
				if c == nil || c.broken {
					nc, derr := dialPG(*addr, *user, *db)
					if derr != nil {
						recordFailure(derr, time.Time{})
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
				src, dst := sampler.samplePair(r)
				amt := *minAmount + r.Int64N(span)
				first, second := src, dst
				if dst < src {
					first, second = dst, src
				}

				t0 := time.Now()
				_, err := c.query("BEGIN")
				if err != nil {
					rollbackOrReconnect()
					recordFailure(err, t0)
					continue
				}

				r1, err1 := c.query(fmt.Sprintf("SELECT balance FROM accounts WHERE id = %d FOR UPDATE", first))
				if err1 != nil || len(r1) == 0 {
					rollbackOrReconnect()
					recordFailure(err1, t0)
					continue
				}
				r2, err2 := c.query(fmt.Sprintf("SELECT balance FROM accounts WHERE id = %d FOR UPDATE", second))
				if err2 != nil || len(r2) == 0 {
					rollbackOrReconnect()
					recordFailure(err2, t0)
					continue
				}

				var srcBal int64
				if src == first {
					srcBal, _ = strconv.ParseInt(strings.TrimSpace(r1[0][0]), 10, 64)
				} else {
					srcBal, _ = strconv.ParseInt(strings.TrimSpace(r2[0][0]), 10, 64)
				}

				if srcBal < amt {
					rollbackOrReconnect()
					latUS := uint64(time.Since(t0).Microseconds())
					if measure.Load() {
						rejected.Add(1)
						localLatRej = append(localLatRej, latUS)
					}
					continue
				}

				if _, u1 := c.query(fmt.Sprintf("UPDATE accounts SET balance = balance - %d WHERE id = %d", amt, src)); u1 != nil {
					rollbackOrReconnect()
					recordFailure(u1, t0)
					continue
				}
				if _, u2 := c.query(fmt.Sprintf("UPDATE accounts SET balance = balance + %d WHERE id = %d", amt, dst)); u2 != nil {
					rollbackOrReconnect()
					recordFailure(u2, t0)
					continue
				}
				if _, i1 := c.query(fmt.Sprintf("INSERT INTO transfers (source_id, dest_id, amount) VALUES (%d, %d, %d)", src, dst, amt)); i1 != nil {
					rollbackOrReconnect()
					recordFailure(i1, t0)
					continue
				}

				if _, err := c.query("COMMIT"); err != nil {
					var recErr error
					if c.broken {
						ambiguousCommits.Add(1)
						recErr = fmt.Errorf("ambiguous COMMIT outcome on wire error: %w", err)
					} else {
						recErr = err
					}
					rollbackOrReconnect()
					recordFailure(recErr, t0)
					continue
				}
				latUS := uint64(time.Since(t0).Microseconds())
				if measure.Load() {
					completed.Add(1)
					localLatComp = append(localLatComp, latUS)
				}
			}
			latCompPerWorker[workerID] = localLatComp
			latRejPerWorker[workerID] = localLatRej
			latFailPerWorker[workerID] = localLatFail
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
	// End the measurement window before stopping/draining in-flight work.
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

	var latsComp, latsRej, latsFail []uint64
	for _, l := range latCompPerWorker {
		latsComp = append(latsComp, l...)
	}
	for _, l := range latRejPerWorker {
		latsRej = append(latsRej, l...)
	}
	for _, l := range latFailPerWorker {
		latsFail = append(latsFail, l...)
	}
	lats := make([]uint64, 0, len(latsComp)+len(latsRej))
	lats = append(lats, latsComp...)
	lats = append(lats, latsRej...)
	slices.Sort(lats)
	compStats := computeLatencyStats(latsComp)
	rejStats := computeLatencyStats(latsRej)
	failStats := computeLatencyStats(latsFail)

	// Verify aggregate balance sum (requires a single non-NULL parseable row).
	expected := int64(*numAccounts) * *initialBalance
	var observed int64
	balanceOK := false
	vc, err := dialPG(*addr, *user, *db)
	if err != nil {
		recordErr(fmt.Errorf("balance verify dial failed: %w", err))
	} else {
		rows, qerr := vc.query("SELECT SUM(balance) FROM accounts")
		vc.close()
		if qerr != nil {
			recordErr(fmt.Errorf("balance verify query failed: %w", qerr))
		} else if len(rows) != 1 || len(rows[0]) != 1 {
			recordErr(fmt.Errorf("balance verify returned unexpected shape: %d rows", len(rows)))
		} else {
			raw := strings.TrimSpace(rows[0][0])
			if raw == "" || strings.EqualFold(raw, "null") {
				recordErr(fmt.Errorf("balance verify returned NULL/empty sum"))
			} else if parsed, perr := strconv.ParseInt(raw, 10, 64); perr != nil {
				recordErr(fmt.Errorf("balance verify parse %q failed: %w", raw, perr))
			} else {
				observed = parsed
				balanceOK = observed == expected
			}
		}
	}

	comp := completed.Load()
	rej := rejected.Load()
	fail := failed.Load()
	c40001 := conflict40001.Load()
	otherFail := otherFailed.Load()
	var rejPct float64
	if comp+rej > 0 {
		rejPct = float64(rej) / float64(comp+rej) * 100.0
	}
	tps := float64(comp+rej) / float64(*testSecs)
	res := Result{
		Label:              *label,
		Addr:               *addr,
		Concurrency:        *concurrency,
		NumAccounts:        *numAccounts,
		Zipf:               *zipf,
		WarmupSecs:         *warmupSecs,
		TestSecs:           *testSecs,
		TPS:                tps,
		Completed:          comp,
		Rejected:           rej,
		RejectedPct:        rejPct,
		Failed:             fail,
		Conflict40001:      c40001,
		OtherFailed:        otherFail,
		LatencyP50US:       percentile(lats, 50),
		LatencyP95US:       percentile(lats, 95),
		LatencyP99US:       percentile(lats, 99),
		LatencyP999US:      percentile(lats, 99.9),
		LatencyCommitted:   compStats,
		LatencyRejected:    rejStats,
		LatencyFailed:      failStats,
		BalanceVerified:    balanceOK,
		ObservedBalanceSum: observed,
		ExpectedBalanceSum: expected,
		FirstError:         firstErr,
		AmbiguousCommits:   ambiguousCommits.Load(),
	}

	fmt.Printf("[%s c=%d] %.1f TPS | completed=%d rejected=%d (%.2f%%, exact %.4f%%) failed=%d (conflict_40001=%d other=%d) ambiguous_commits=%d | p50=%dus p95=%dus p99=%dus p999=%dus | comp_p50=%dus rej_p50=%dus fail_p50=%dus | balance_ok=%v (obs=%d exp=%d)\n",
		res.Label, res.Concurrency, res.TPS, res.Completed, res.Rejected, res.RejectedPct, res.RejectedPct, res.Failed, res.Conflict40001, res.OtherFailed, res.AmbiguousCommits,
		res.LatencyP50US, res.LatencyP95US, res.LatencyP99US, res.LatencyP999US,
		res.LatencyCommitted.P50US, res.LatencyRejected.P50US, res.LatencyFailed.P50US,
		res.BalanceVerified, res.ObservedBalanceSum, res.ExpectedBalanceSum)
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
		fmt.Fprintf(os.Stderr, "balance verification FAILED: observed=%d expected=%d err=%s\n",
			res.ObservedBalanceSum, res.ExpectedBalanceSum, res.FirstError)
		os.Exit(1)
	}
}
