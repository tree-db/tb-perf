package main

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"math"
	"math/rand/v2"
	"net"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
)

func TestComputeRejectedPct(t *testing.T) {
	tests := []struct {
		name      string
		completed uint64
		rejected  uint64
		want2     float64
		want4     float64
	}{
		{"zero both", 0, 0, 0, 0},
		{"no rejections", 1000, 0, 0, 0},
		{"all rejected", 0, 50, 100, 100},
		{"one third", 2, 1, 33.33, 33.3333},
		{"small pct", 9620040, 71302, 0.74, 0.7357},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got2, got4 := computeRejectedPct(tc.completed, tc.rejected)
			if got2 != tc.want2 || got4 != tc.want4 {
				t.Fatalf("computeRejectedPct(%d, %d) = (%.2f, %.4f), want (%.2f, %.4f)",
					tc.completed, tc.rejected, got2, got4, tc.want2, tc.want4)
			}
		})
	}
}

func TestEffectiveBatchSize(t *testing.T) {
	if got := effectiveBatchSize(100, 0); got != 0 {
		t.Fatalf("expected 0 when batches=0, got %v", got)
	}
	if got := effectiveBatchSize(256, 4); got != 64 {
		t.Fatalf("expected 64, got %v", got)
	}
	if got := effectiveBatchSize(100, 3); got != 33.33 {
		t.Fatalf("expected 33.33, got %v", got)
	}
}

func TestParsePGErrorAndConflict40001(t *testing.T) {
	body := []byte("SERROR\x00C40001\x00Mcould not serialize access\x00\x00")
	pe := parsePGError(body)
	if pe.Code != "40001" {
		t.Fatalf("expected code 40001, got %q", pe.Code)
	}
	if pe.Message != "could not serialize access" {
		t.Fatalf("unexpected message %q", pe.Message)
	}
	if !isConflict40001(pe) {
		t.Fatalf("expected 40001 error to be classified as conflict")
	}

	nonConflict := parsePGError([]byte("SERROR\x00C23505\x00Mduplicate key 40001\x00\x00"))
	if isConflict40001(nonConflict) {
		t.Fatalf("structured non-40001 SQLSTATE must not match conflict_40001")
	}

	if !isConflict40001(errors.New("pg error: serialization failure during commit")) {
		t.Fatalf("expected unstructured serialization failure message to match")
	}
	if isConflict40001(nil) {
		t.Fatalf("nil error must not match conflict_40001")
	}
}

func TestIsBackpressureErr(t *testing.T) {
	bp := parsePGError([]byte("SERROR\x00CXX000\x00Mimmutable memtable capacity exhausted\x00\x00"))
	if !isBackpressureErr(bp) {
		t.Fatalf("expected XX000 immutable memtable capacity exhausted to match backpressure")
	}
	if isConflict40001(bp) {
		t.Fatalf("XX000 backpressure error must not match conflict_40001")
	}
	otherXX := parsePGError([]byte("SERROR\x00CXX000\x00Minternal assertion failed\x00\x00"))
	if isBackpressureErr(otherXX) {
		t.Fatalf("unrelated XX000 error must not match backpressure")
	}
	if !isBackpressureErr(errors.New("immutable memtable capacity exhausted: retry later")) {
		t.Fatalf("expected unstructured memtable exhaustion message to match backpressure")
	}
	if isBackpressureErr(nil) {
		t.Fatalf("nil error must not match backpressure")
	}
}

func TestZipfSamplerAndGenerateBatch(t *testing.T) {
	if _, err := newZipfSampler(1, 1.0); err == nil {
		t.Fatalf("expected error for num_accounts < 2")
	}
	if _, err := newZipfSampler(10, -0.5); err == nil {
		t.Fatalf("expected error for negative zipf")
	}
	if _, err := newZipfSampler(10, math.NaN()); err == nil {
		t.Fatalf("expected error for NaN zipf")
	}

	for _, s := range []float64{0, 1.0, 1.5} {
		z, err := newZipfSampler(100, s)
		if err != nil {
			t.Fatalf("newZipfSampler(100, %v): %v", s, err)
		}
		r := rand.New(rand.NewPCG(42, 7))
		batch := generateBatch(z, r, 64, 1, 1000)
		if len(batch) != 64 {
			t.Fatalf("expected 64 transfers, got %d", len(batch))
		}
		for i, tx := range batch {
			if tx.src == tx.dst {
				t.Fatalf("transfer %d had src == dst (%d)", i, tx.src)
			}
			if tx.src < 1 || tx.src > 100 || tx.dst < 1 || tx.dst > 100 {
				t.Fatalf("transfer %d out of range: %+v", i, tx)
			}
			if tx.amt < 1 || tx.amt > 1000 {
				t.Fatalf("transfer %d amt out of range: %d", i, tx.amt)
			}
		}
	}
}

func TestSortedUniqueAccounts(t *testing.T) {
	batch := []transfer{
		{src: 5, dst: 2, amt: 10},
		{src: 2, dst: 9, amt: 5},
		{src: 5, dst: 1, amt: 3},
	}
	ids := sortedUniqueAccounts(batch)
	want := []uint64{1, 2, 5, 9}
	if len(ids) != len(want) {
		t.Fatalf("got %v, want %v", ids, want)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("got %v, want %v", ids, want)
		}
	}
}

func TestPlanBatchConservationAndCoalescing(t *testing.T) {
	balances := map[uint64]int64{
		1: 100,
		2: 50,
		3: 0,
	}
	batch := []transfer{
		{src: 3, dst: 1, amt: 10}, // rejected: acct 3 has 0
		{src: 1, dst: 3, amt: 40}, // accepted: acct 1=60, acct 3=40
		{src: 3, dst: 2, amt: 40}, // accepted: acct 3=0 (net delta 0!), acct 2=90
		{src: 2, dst: 1, amt: 95}, // rejected: acct 2 has 90 < 95
	}
	plan, err := planBatch(batch, balances)
	if err != nil {
		t.Fatalf("planBatch: %v", err)
	}
	if len(plan.accepted) != 2 || plan.rejected != 2 {
		t.Fatalf("accepted=%d rejected=%d, want 2/2", len(plan.accepted), plan.rejected)
	}
	// Net delta for account 3 is 0 so it should be omitted from deltas & sortedDeltaIDs.
	if _, exists := plan.deltas[3]; exists {
		t.Fatalf("expected zero-delta account 3 to be omitted, got %v", plan.deltas)
	}
	if plan.deltas[1] != -40 || plan.deltas[2] != 40 {
		t.Fatalf("unexpected deltas: %v", plan.deltas)
	}
	var sumDelta int64
	for _, d := range plan.deltas {
		sumDelta += d
	}
	if sumDelta != 0 {
		t.Fatalf("net delta must conserve balance (0), got %d", sumDelta)
	}
	if len(plan.sortedDeltaIDs) != 2 || plan.sortedDeltaIDs[0] != 1 || plan.sortedDeltaIDs[1] != 2 {
		t.Fatalf("unexpected sortedDeltaIDs: %v", plan.sortedDeltaIDs)
	}
}

func TestSQLBuilders(t *testing.T) {
	sel := buildSelectInSQL([]uint64{1, 5, 9})
	if sel != "SELECT id, balance FROM accounts WHERE id IN (1,5,9) ORDER BY id FOR UPDATE" {
		t.Fatalf("unexpected SELECT SQL: %s", sel)
	}
	if got := buildUpdateSQL(2, -40); got != "UPDATE accounts SET balance = balance - 40 WHERE id = 2" {
		t.Fatalf("unexpected debit UPDATE SQL: %s", got)
	}
	if got := buildUpdateSQL(3, 40); got != "UPDATE accounts SET balance = balance + 40 WHERE id = 3" {
		t.Fatalf("unexpected credit UPDATE SQL: %s", got)
	}
	ins := buildMultiRowInsertSQL([]transfer{{src: 1, dst: 2, amt: 10}, {src: 3, dst: 4, amt: 20}})
	if ins != "INSERT INTO transfers (source_id, dest_id, amount) VALUES (1,2,10),(3,4,20)" {
		t.Fatalf("unexpected multi-row INSERT SQL: %s", ins)
	}
}

func TestCoalesceBatchDeltasAndBuildUpdateFromValuesSQL(t *testing.T) {
	// Account 3 receives 40 and sends 40 -> net delta 0, must be skipped cleanly.
	// Account 1 sends 40 and sends 10 -> net delta -50.
	// Account 2 receives 40 and receives 10 -> net delta +50.
	batch := []transfer{
		{src: 1, dst: 3, amt: 40},
		{src: 3, dst: 2, amt: 40},
		{src: 1, dst: 2, amt: 10},
	}
	deltas, sortedIDs, err := coalesceBatchDeltas(batch)
	if err != nil {
		t.Fatalf("coalesceBatchDeltas: %v", err)
	}
	if _, exists := deltas[3]; exists {
		t.Fatalf("expected zero-delta account 3 to be omitted, got %v", deltas)
	}
	if len(sortedIDs) != 2 || sortedIDs[0] != 1 || sortedIDs[1] != 2 {
		t.Fatalf("unexpected sortedIDs: %v", sortedIDs)
	}
	if deltas[1] != -50 || deltas[2] != 50 {
		t.Fatalf("unexpected deltas: %v", deltas)
	}

	gotSQL := buildUpdateFromValuesSQL(sortedIDs, deltas)
	wantSQL := "UPDATE accounts SET balance = balance + v.delta FROM (VALUES (1,-50),(2,50)) AS v(id, delta) WHERE accounts.id = v.id"
	if gotSQL != wantSQL {
		t.Fatalf("buildUpdateFromValuesSQL mismatch:\ngot:  %s\nwant: %s", gotSQL, wantSQL)
	}

	// Empty or all-zero deltas must produce empty SQL.
	if empty := buildUpdateFromValuesSQL(nil, nil); empty != "" {
		t.Fatalf("expected empty SQL for nil inputs, got %q", empty)
	}
	if empty := buildUpdateFromValuesSQL([]uint64{1, 2}, map[uint64]int64{1: 0, 2: 0}); empty != "" {
		t.Fatalf("expected empty SQL for all-zero deltas, got %q", empty)
	}

	plan := planBatchResult{
		accepted:       batch,
		deltas:         deltas,
		sortedDeltaIDs: sortedIDs,
	}
	gotWrite := buildValuesBatchWriteSQL(plan)
	wantWrite := wantSQL + "; INSERT INTO transfers (source_id, dest_id, amount) VALUES (1,3,40),(3,2,40),(1,2,10)"
	if gotWrite != wantWrite {
		t.Fatalf("buildValuesBatchWriteSQL mismatch:\ngot:  %s\nwant: %s", gotWrite, wantWrite)
	}

	// Overflow test: final net delta exceeds int64 range.
	overflowBatch := []transfer{
		{src: 1, dst: 2, amt: math.MaxInt64},
		{src: 1, dst: 2, amt: 1},
	}
	if _, _, err := coalesceBatchDeltas(overflowBatch); err == nil {
		t.Fatalf("expected error when final net delta overflows int64")
	}

	// Intermediate overflow that cancels back into int64 range must succeed cleanly.
	cancelBatch := []transfer{
		{src: 1, dst: 2, amt: math.MaxInt64},
		{src: 1, dst: 2, amt: 10},
		{src: 2, dst: 1, amt: 10},
	}
	cd, cids, err := coalesceBatchDeltas(cancelBatch)
	if err != nil {
		t.Fatalf("expected canceling overflow batch to succeed, got %v", err)
	}
	if len(cids) != 2 || cd[1] != -math.MaxInt64 || cd[2] != math.MaxInt64 {
		t.Fatalf("unexpected canceling deltas: ids=%v deltas=%v", cids, cd)
	}
}

func TestResultCheckBalancesJSONSerialized(t *testing.T) {
	data, err := json.Marshal(Result{Mode: modeValues, CheckBalances: false})
	if err != nil {
		t.Fatalf("marshal Result: %v", err)
	}
	s := string(data)
	if !strings.Contains(s, `"check_balances":false`) {
		t.Fatalf("expected explicit check_balances:false in JSON, got %s", s)
	}
	if strings.Contains(s, `"guarded_rebase"`) {
		t.Fatalf("expected guarded_rebase omitted when false, got %s", s)
	}
	if !strings.Contains(s, `"observed_min_balance":0`) {
		t.Fatalf("expected explicit observed_min_balance:0 in JSON, got %s", s)
	}
	if strings.Contains(s, `"observed_account_count"`) {
		t.Fatalf("expected observed_account_count omitted when 0, got %s", s)
	}

	grData, err := json.Marshal(Result{
		Mode:                 modeBatcher,
		CheckBalances:        true,
		GuardedRebase:        true,
		PoolConns:            4,
		BatchLingerUS:        100,
		ObservedAccountCount: 1000,
		ObservedMinBalance:   42,
	})
	if err != nil {
		t.Fatalf("marshal guarded Result: %v", err)
	}
	gs := string(grData)
	for _, want := range []string{
		`"guarded_rebase":true`,
		`"observed_account_count":1000`,
		`"observed_min_balance":42`,
	} {
		if !strings.Contains(gs, want) {
			t.Fatalf("expected %s in JSON, got %s", want, gs)
		}
	}

	if got := formatModeLabel(Result{Mode: modeValues, CheckBalances: true, GuardedRebase: true}); got != "values check_balances=true guarded_rebase=true" {
		t.Fatalf("unexpected formatModeLabel(values+guarded): %q", got)
	}
	if got := formatModeLabel(Result{Mode: modeValues, CheckBalances: true, GuardedRebase: true, OverdraftRetries: 2}); got != "values check_balances=true guarded_rebase=true overdraft_retries=2" {
		t.Fatalf("unexpected formatModeLabel(values+guarded+or2): %q", got)
	}
	if got := formatModeLabel(Result{Mode: modeBatcher, CheckBalances: true, GuardedRebase: true, PoolConns: 4, BatchLingerUS: 100}); got != "batcher check_balances=true pool=4 linger=100us guarded_rebase=true" {
		t.Fatalf("unexpected formatModeLabel(batcher+guarded): %q", got)
	}
	if got := formatModeLabel(Result{Mode: modeValues, CheckBalances: true, GuardedRebase: false}); got != "values check_balances=true" {
		t.Fatalf("unexpected formatModeLabel(values): %q", got)
	}
}

func TestVerifyBalanceValue(t *testing.T) {
	obs, ok, err := verifyBalanceValue([][]string{{"1000000"}}, 1000000)
	if err != nil || !ok || obs != 1000000 {
		t.Fatalf("expected match, got obs=%d ok=%v err=%v", obs, ok, err)
	}
	obs, ok, err = verifyBalanceValue([][]string{{"999"}}, 1000)
	if err != nil || ok || obs != 999 {
		t.Fatalf("expected mismatch, got obs=%d ok=%v err=%v", obs, ok, err)
	}
	if _, ok, err := verifyBalanceValue([][]string{{"NULL"}}, 1000); err == nil || ok {
		t.Fatalf("expected error for NULL balance")
	}
	if _, ok, err := verifyBalanceValue(nil, 1000); err == nil || ok {
		t.Fatalf("expected error for empty rows")
	}
	if _, ok, err := verifyBalanceValue([][]string{{"abc"}}, 1000); err == nil || ok {
		t.Fatalf("expected error for non-integer balance")
	}
}

func TestComputeLatencyStats(t *testing.T) {
	empty := computeLatencyStats(nil)
	if empty.Count != 0 || empty.P50US != 0 {
		t.Fatalf("expected zero stats for empty slice, got %+v", empty)
	}
	in := []uint64{50, 10, 40, 20, 30}
	st := computeLatencyStats(in)
	if st.Count != 5 || st.P50US != 30 || st.P99US != 50 {
		t.Fatalf("unexpected stats: %+v", st)
	}
	// Ensure caller slice was not mutated.
	if in[0] != 50 {
		t.Fatalf("computeLatencyStats mutated input slice: %v", in)
	}
}

// --- Minimal mock PG-wire v3 server for testing multi-row and pipeline round-trips ---

func writePGFrame(w io.Writer, msgType byte, payload []byte) {
	var hdr [5]byte
	hdr[0] = msgType
	binary.BigEndian.PutUint32(hdr[1:5], uint32(4+len(payload)))
	_, _ = w.Write(hdr[:])
	if len(payload) > 0 {
		_, _ = w.Write(payload)
	}
}

func encodeDataRow(vals ...string) []byte {
	var buf []byte
	var n [2]byte
	binary.BigEndian.PutUint16(n[:], uint16(len(vals)))
	buf = append(buf, n[:]...)
	var l [4]byte
	for _, v := range vals {
		binary.BigEndian.PutUint32(l[:], uint32(len(v)))
		buf = append(buf, l[:]...)
		buf = append(buf, v...)
	}
	return buf
}

func readClientStartup(r *bufio.Reader) error {
	var lbuf [4]byte
	if _, err := io.ReadFull(r, lbuf[:]); err != nil {
		return err
	}
	length := int(binary.BigEndian.Uint32(lbuf[:]))
	body := make([]byte, length-4)
	_, err := io.ReadFull(r, body)
	return err
}

func startMockPGServer(t *testing.T) (string, func()) {
	return startMockPGServerWithCommit(t, "COMMIT", 'I')
}

func startMockPGServerWithCommit(t *testing.T, commitTag string, txState byte) (string, func()) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				r := bufio.NewReader(c)
				if err := readClientStartup(r); err != nil {
					return
				}
				// AuthOk + ReadyForQuery('I')
				writePGFrame(c, 'R', []byte{0, 0, 0, 0})
				writePGFrame(c, 'Z', []byte{'I'})
				var lastBoundStmt string
				portalStmts := make(map[string]string)

				for {
					var hdr [5]byte
					if _, err := io.ReadFull(r, hdr[:]); err != nil {
						return
					}
					mt := hdr[0]
					ln := int(binary.BigEndian.Uint32(hdr[1:5])) - 4
					payload := make([]byte, ln)
					if ln > 0 {
						if _, err := io.ReadFull(r, payload); err != nil {
							return
						}
					}
					switch mt {
					case 'X':
						return
					case 'Q':
						q := strings.TrimSuffix(string(payload), "\x00")
						if strings.HasPrefix(q, "SELECT id, balance") {
							writePGFrame(c, 'D', encodeDataRow("1", "100"))
							writePGFrame(c, 'D', encodeDataRow("2", "50"))
							writePGFrame(c, 'C', []byte("SELECT 2\x00"))
						} else {
							writePGFrame(c, 'C', []byte("OK\x00"))
						}
						writePGFrame(c, 'Z', []byte{'I'})
					case 'P':
						writePGFrame(c, '1', nil)
					case 'B':
						// Extract portal and statement names from Bind payload.
						parts := strings.SplitN(string(payload), "\x00", 3)
						if len(parts) >= 2 {
							portalStmts[parts[0]] = parts[1]
							lastBoundStmt = parts[1]
						}
						writePGFrame(c, '2', nil)
					case 'E':
						portal := strings.SplitN(string(payload), "\x00", 2)[0]
						stmt := portalStmts[portal]
						if stmt == "" {
							stmt = lastBoundStmt
						}
						switch stmt {
						case "sel_bal":
							writePGFrame(c, 'D', encodeDataRow("100"))
							writePGFrame(c, 'C', []byte("SELECT 1\x00"))
						case "tx_commit":
							writePGFrame(c, 'C', []byte(commitTag+"\x00"))
						default:
							writePGFrame(c, 'C', []byte("OK\x00"))
						}
					case 'S':
						state := byte('I')
						if lastBoundStmt == "tx_commit" {
							state = txState
						}
						writePGFrame(c, 'Z', []byte{state})
					}
				}
			}(conn)
		}
	}()
	return ln.Addr().String(), func() {
		_ = ln.Close()
		<-done
	}
}

func TestRunMultiRowAndPipelineBatchesAgainstMock(t *testing.T) {
	addr, stop := startMockPGServer(t)
	defer stop()

	batch := []transfer{
		{src: 1, dst: 2, amt: 30},
		{src: 2, dst: 1, amt: 200}, // rejected (acct 2 has 50+30=80 in multi-row, 100+30=130 in pipeline)
	}

	c1, err := dialPG(addr, "postgres", "postgres")
	if err != nil {
		t.Fatalf("dial multi-row: %v", err)
	}
	defer c1.close()
	comp, rej, ambig, err := runMultiRowBatch(c1, batch)
	if err != nil || ambig || comp != 1 || rej != 1 {
		t.Fatalf("runMultiRowBatch = (comp=%d rej=%d ambig=%v err=%v), want (1, 1, false, nil)",
			comp, rej, ambig, err)
	}

	c2, err := dialPG(addr, "postgres", "postgres")
	if err != nil {
		t.Fatalf("dial pipeline: %v", err)
	}
	defer c2.close()
	comp, rej, ambig, err = runPipelineBatch(c2, batch)
	if err != nil || ambig || comp != 1 || rej != 1 {
		t.Fatalf("runPipelineBatch = (comp=%d rej=%d ambig=%v err=%v), want (1, 1, false, nil)",
			comp, rej, ambig, err)
	}
}

func TestRunPipelineBatchRejectsNonCommitOrNonIdle(t *testing.T) {
	batch := []transfer{{src: 1, dst: 2, amt: 10}}

	addrRB, stopRB := startMockPGServerWithCommit(t, "ROLLBACK", 'I')
	defer stopRB()
	c1, err := dialPG(addrRB, "postgres", "postgres")
	if err != nil {
		t.Fatalf("dial rollback mock: %v", err)
	}
	defer c1.close()
	if _, _, _, err := runPipelineBatch(c1, batch); err == nil {
		t.Fatalf("expected error when pipeline commit returns ROLLBACK tag")
	}

	addrT, stopT := startMockPGServerWithCommit(t, "COMMIT", 'T')
	defer stopT()
	c2, err := dialPG(addrT, "postgres", "postgres")
	if err != nil {
		t.Fatalf("dial non-idle mock: %v", err)
	}
	defer c2.close()
	if _, _, ambig, err := runPipelineBatch(c2, batch); err == nil || !ambig {
		t.Fatalf("expected ambiguous error when pipeline commit returns tx_state='T', got ambig=%v err=%v", ambig, err)
	}
}

func startMockPGServerCaptureQueries(t *testing.T, errReply *pgError) (string, func() []string, func()) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	queriesCh := make(chan string, 64)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				r := bufio.NewReader(c)
				if err := readClientStartup(r); err != nil {
					return
				}
				writePGFrame(c, 'R', []byte{0, 0, 0, 0})
				writePGFrame(c, 'Z', []byte{'I'})
				for {
					var hdr [5]byte
					if _, err := io.ReadFull(r, hdr[:]); err != nil {
						return
					}
					mt := hdr[0]
					ln := int(binary.BigEndian.Uint32(hdr[1:5])) - 4
					payload := make([]byte, ln)
					if ln > 0 {
						if _, err := io.ReadFull(r, payload); err != nil {
							return
						}
					}
					switch mt {
					case 'X':
						return
					case 'Q':
						q := strings.TrimSuffix(string(payload), "\x00")
						queriesCh <- q
						if errReply != nil && strings.Contains(q, "UPDATE accounts") {
							body := append([]byte("SERROR\x00C"+errReply.Code+"\x00M"+errReply.Message+"\x00\x00"), 0)
							writePGFrame(c, 'E', body)
						} else if strings.HasPrefix(q, "SELECT id, balance") {
							writePGFrame(c, 'D', encodeDataRow("1", "100"))
							writePGFrame(c, 'D', encodeDataRow("2", "50"))
							writePGFrame(c, 'C', []byte("SELECT 2\x00"))
						} else {
							writePGFrame(c, 'C', []byte("OK\x00"))
						}
						writePGFrame(c, 'Z', []byte{'I'})
					}
				}
			}(conn)
		}
	}()
	drain := func() []string {
		var out []string
		for {
			select {
			case q := <-queriesCh:
				out = append(out, q)
			default:
				return out
			}
		}
	}
	stop := func() {
		_ = ln.Close()
		<-done
	}
	return ln.Addr().String(), drain, stop
}

func TestRunValuesBatchAgainstMock(t *testing.T) {
	addr, drain, stop := startMockPGServerCaptureQueries(t, nil)
	defer stop()

	batch := []transfer{
		{src: 1, dst: 2, amt: 30},
		{src: 2, dst: 1, amt: 200}, // rejected when checkBalances=true (acct 2 has 50+30=80)
	}

	// checkBalances=true: BEGIN, SELECT ... FOR UPDATE, UPDATE ... FROM (VALUES ...); INSERT ..., COMMIT
	c1, err := dialPG(addr, "postgres", "postgres")
	if err != nil {
		t.Fatalf("dial values (checked): %v", err)
	}
	defer c1.close()
	comp, rej, ambig, err := runValuesBatch(c1, batch, true)
	if err != nil || ambig || comp != 1 || rej != 1 {
		t.Fatalf("runValuesBatch(check=true) = (comp=%d rej=%d ambig=%v err=%v), want (1, 1, false, nil)",
			comp, rej, ambig, err)
	}
	qs := drain()
	if len(qs) != 4 {
		t.Fatalf("expected 4 queries for checked values batch, got %d: %v", len(qs), qs)
	}
	if !strings.Contains(qs[2], "UPDATE accounts SET balance = balance + v.delta FROM (VALUES (1,-30),(2,30)) AS v(id, delta) WHERE accounts.id = v.id") {
		t.Fatalf("expected UPDATE ... FROM (VALUES ...) in query[2], got %q", qs[2])
	}
	if !strings.Contains(qs[2], "INSERT INTO transfers (source_id, dest_id, amount) VALUES (1,2,30)") {
		t.Fatalf("expected multi-row INSERT in query[2], got %q", qs[2])
	}

	// checkBalances=false: single round-trip BEGIN; UPDATE ... FROM (VALUES ...); INSERT ...; COMMIT
	c2, err := dialPG(addr, "postgres", "postgres")
	if err != nil {
		t.Fatalf("dial values (unchecked): %v", err)
	}
	defer c2.close()
	comp, rej, ambig, err = runValuesBatch(c2, batch, false)
	if err != nil || ambig || comp != 2 || rej != 0 {
		t.Fatalf("runValuesBatch(check=false) = (comp=%d rej=%d ambig=%v err=%v), want (2, 0, false, nil)",
			comp, rej, ambig, err)
	}
	qs = drain()
	if len(qs) != 1 {
		t.Fatalf("expected 1 simple-query round-trip for unchecked values batch, got %d: %v", len(qs), qs)
	}
	want := "BEGIN; UPDATE accounts SET balance = balance + v.delta FROM (VALUES (1,170),(2,-170)) AS v(id, delta) WHERE accounts.id = v.id; INSERT INTO transfers (source_id, dest_id, amount) VALUES (1,2,30),(2,1,200); COMMIT"
	if qs[0] != want {
		t.Fatalf("unchecked values SQL mismatch:\ngot:  %s\nwant: %s", qs[0], want)
	}

	// Backpressure error classification over the wire.
	bpAddr, _, bpStop := startMockPGServerCaptureQueries(t, &pgError{
		Code:    "XX000",
		Message: "immutable memtable capacity exhausted",
	})
	defer bpStop()
	c3, err := dialPG(bpAddr, "postgres", "postgres")
	if err != nil {
		t.Fatalf("dial values (backpressure): %v", err)
	}
	defer c3.close()
	_, _, _, err = runValuesBatch(c3, batch, false)
	if !isBackpressureErr(err) {
		t.Fatalf("expected backpressure error, got %v", err)
	}
}

func startMockPGServerCustomQuery(t *testing.T, handler func(conn net.Conn, q string)) (string, func()) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				r := bufio.NewReader(c)
				if err := readClientStartup(r); err != nil {
					return
				}
				writePGFrame(c, 'R', []byte{0, 0, 0, 0})
				writePGFrame(c, 'Z', []byte{'I'})
				for {
					var hdr [5]byte
					if _, err := io.ReadFull(r, hdr[:]); err != nil {
						return
					}
					mt := hdr[0]
					ln := int(binary.BigEndian.Uint32(hdr[1:5])) - 4
					payload := make([]byte, ln)
					if ln > 0 {
						if _, err := io.ReadFull(r, payload); err != nil {
							return
						}
					}
					switch mt {
					case 'X':
						return
					case 'Q':
						q := strings.TrimSuffix(string(payload), "\x00")
						handler(c, q)
					}
				}
			}(conn)
		}
	}()
	return ln.Addr().String(), func() {
		_ = ln.Close()
		<-done
	}
}

func TestRunValuesBatchEdgeCases(t *testing.T) {
	batch := []transfer{
		{src: 1, dst: 2, amt: 30},
		{src: 2, dst: 1, amt: 200},
	}

	// 1. UPDATE affected row count mismatch in unchecked mode must fail fast.
	mismatchAddr, stopMismatch := startMockPGServerCustomQuery(t, func(c net.Conn, _ string) {
		writePGFrame(c, 'C', []byte("BEGIN\x00"))
		writePGFrame(c, 'C', []byte("UPDATE 1\x00")) // expected 2
		writePGFrame(c, 'C', []byte("INSERT 0 2\x00"))
		writePGFrame(c, 'C', []byte("COMMIT\x00"))
		writePGFrame(c, 'Z', []byte{'I'})
	})
	defer stopMismatch()
	c1, err := dialPG(mismatchAddr, "postgres", "postgres")
	if err != nil {
		t.Fatalf("dial mismatch mock: %v", err)
	}
	defer c1.close()
	if _, _, ambig, err := runValuesBatch(c1, batch, false); err == nil || ambig {
		t.Fatalf("expected non-ambiguous error on UPDATE row count mismatch, got ambig=%v err=%v", ambig, err)
	}

	// 2. ErrorResponse followed by immediate socket drop must preserve server *pgError (non-ambiguous) and mark c.broken=true.
	errDropAddr, stopErrDrop := startMockPGServerCustomQuery(t, func(c net.Conn, _ string) {
		writePGFrame(c, 'E', []byte("SERROR\x00C40001\x00Mcould not serialize access\x00\x00"))
		_ = c.Close()
	})
	defer stopErrDrop()
	c2, err := dialPG(errDropAddr, "postgres", "postgres")
	if err != nil {
		t.Fatalf("dial errDrop mock: %v", err)
	}
	defer c2.close()
	if _, _, ambig, err := runValuesBatch(c2, batch, false); err == nil || ambig || !isConflict40001(err) || !c2.broken {
		t.Fatalf("expected non-ambiguous 40001 with c.broken=true, got ambig=%v broken=%v err=%v", ambig, c2.broken, err)
	}

	// 3. CommandComplete(COMMIT) followed by immediate socket drop before ReadyForQuery counts as completed while marking c.broken=true.
	commitDropAddr, stopCommitDrop := startMockPGServerCustomQuery(t, func(c net.Conn, _ string) {
		writePGFrame(c, 'C', []byte("BEGIN\x00"))
		writePGFrame(c, 'C', []byte("UPDATE 2\x00"))
		writePGFrame(c, 'C', []byte("INSERT 0 2\x00"))
		writePGFrame(c, 'C', []byte("COMMIT\x00"))
		_ = c.Close()
	})
	defer stopCommitDrop()
	c3, err := dialPG(commitDropAddr, "postgres", "postgres")
	if err != nil {
		t.Fatalf("dial commitDrop mock: %v", err)
	}
	defer c3.close()
	comp, rej, ambig, err := runValuesBatch(c3, batch, false)
	if err != nil || ambig || comp != 2 || rej != 0 || !c3.broken {
		t.Fatalf("expected committed batch (comp=2, rej=0, ambig=false, err=nil, broken=true), got comp=%d rej=%d ambig=%v broken=%v err=%v",
			comp, rej, ambig, c3.broken, err)
	}
}

func TestBuildGuardedUpdateFromValuesSQL(t *testing.T) {
	got := buildGuardedUpdateFromValuesSQL([]uint64{1, 2}, map[uint64]int64{1: -30, 2: 30})
	want := "UPDATE accounts SET balance = balance + v.delta FROM (VALUES (1,-30),(2,30)) AS v(id, delta) WHERE accounts.id = v.id AND accounts.balance + v.delta >= 0"
	if got != want {
		t.Fatalf("buildGuardedUpdateFromValuesSQL mismatch:\ngot:  %s\nwant: %s", got, want)
	}
	if empty := buildGuardedUpdateFromValuesSQL(nil, nil); empty != "" {
		t.Fatalf("expected empty SQL for nil inputs, got %q", empty)
	}
	if empty := buildGuardedUpdateFromValuesSQL([]uint64{1}, map[uint64]int64{1: 0}); empty != "" {
		t.Fatalf("expected empty SQL for zero delta, got %q", empty)
	}

	// 2-column path when no kept account dips below its net delta.
	gd2, err := coalesceGuardedBatchDeltas([]transfer{{src: 1, dst: 2, amt: 30}})
	if err != nil || gd2.needMinDip || gd2.forceFallback {
		t.Fatalf("expected 2-col guarded deltas, got gd=%+v err=%v", gd2, err)
	}
	if s := buildGuardedUpdateSQL(gd2); s != want {
		t.Fatalf("buildGuardedUpdateSQL(2-col) mismatch:\ngot:  %s\nwant: %s", s, want)
	}

	// 3-column path when delta == 0 but minDip < 0 (must keep zero-delta row).
	gd3, err := coalesceGuardedBatchDeltas([]transfer{{src: 1, dst: 2, amt: 50}, {src: 2, dst: 1, amt: 50}})
	if err != nil || !gd3.needMinDip || gd3.forceFallback {
		t.Fatalf("expected 3-col guarded deltas, got gd=%+v err=%v", gd3, err)
	}
	want3 := "UPDATE accounts SET balance = balance + v.delta FROM (VALUES (1,0,-50)) AS v(id, delta, min_dip) WHERE accounts.id = v.id AND accounts.balance + v.min_dip >= 0"
	if s := buildGuardedUpdateSQL(gd3); s != want3 {
		t.Fatalf("buildGuardedUpdateSQL(3-col) mismatch:\ngot:  %s\nwant: %s", s, want3)
	}

	// Self-transfer still checks debit before credit (minDip == -amt, netDelta == 0).
	gdSelf, err := coalesceGuardedBatchDeltas([]transfer{{src: 1, dst: 1, amt: 25}})
	if err != nil || !gdSelf.needMinDip || gdSelf.minDips[1] != -25 || gdSelf.deltas[1] != 0 {
		t.Fatalf("unexpected self-transfer guarded deltas: %+v err=%v", gdSelf, err)
	}

	// Zero-amount batch produces empty sortedIDs -> fallback.
	gdZero, err := coalesceGuardedBatchDeltas([]transfer{{src: 1, dst: 2, amt: 0}})
	if err != nil || len(gdZero.sortedIDs) != 0 || buildGuardedUpdateSQL(gdZero) != "" {
		t.Fatalf("expected empty guarded deltas for zero-amount transfer, got %+v err=%v", gdZero, err)
	}

	// Intermediate minDip below MinInt64 with canceling net delta sets forceFallback.
	gdOvf, err := coalesceGuardedBatchDeltas([]transfer{
		{src: 1, dst: 2, amt: math.MaxInt64},
		{src: 1, dst: 2, amt: 10},
		{src: 2, dst: 1, amt: 10},
	})
	if err != nil || !gdOvf.forceFallback || buildGuardedUpdateSQL(gdOvf) != "" {
		t.Fatalf("expected forceFallback for minDip overflow, got %+v err=%v", gdOvf, err)
	}
}

func TestValidateGuardedRebaseFlags(t *testing.T) {
	// When guarded-rebase=false, all existing combinations stay valid.
	for _, m := range []string{modeMultiRow, modePipeline, modeValues, modeBatcher} {
		for _, cb := range []bool{false, true} {
			if err := validateGuardedRebaseFlags(m, cb, false); err != nil {
				t.Fatalf("guarded-rebase=false must allow mode=%s check-balances=%v, got %v", m, cb, err)
			}
		}
	}
	// When guarded-rebase=true, only values/batcher with check-balances=true are allowed.
	for _, m := range []string{modeValues, modeBatcher} {
		if err := validateGuardedRebaseFlags(m, true, true); err != nil {
			t.Fatalf("expected mode=%s check-balances=true guarded-rebase=true to be allowed, got %v", m, err)
		}
		if err := validateGuardedRebaseFlags(m, false, true); err == nil {
			t.Fatalf("expected mode=%s check-balances=false guarded-rebase=true to be rejected", m)
		}
	}
	for _, m := range []string{modeMultiRow, modePipeline} {
		if err := validateGuardedRebaseFlags(m, true, true); err == nil {
			t.Fatalf("expected mode=%s guarded-rebase=true to be rejected", m)
		}
	}
}

func TestVerifyLedgerRow(t *testing.T) {
	ls, ok, err := verifyLedgerRow([][]string{{"100", "0", "1000000"}}, 100, 1000000, true)
	if err != nil || !ok || ls.Count != 100 || ls.MinBalance != 0 || ls.SumBalance != 1000000 {
		t.Fatalf("expected valid ledger, got ls=%+v ok=%v err=%v", ls, ok, err)
	}
	if _, ok, err := verifyLedgerRow([][]string{{"99", "10", "1000000"}}, 100, 1000000, true); err != nil || ok {
		t.Fatalf("expected count mismatch to fail, got ok=%v err=%v", ok, err)
	}
	if _, ok, err := verifyLedgerRow([][]string{{"100", "-1", "1000000"}}, 100, 1000000, true); err != nil || ok {
		t.Fatalf("expected negative min_balance to fail when requireNonNegative=true, got ok=%v err=%v", ok, err)
	}
	if _, ok, err := verifyLedgerRow([][]string{{"100", "-1", "1000000"}}, 100, 1000000, false); err != nil || !ok {
		t.Fatalf("expected negative min_balance to pass when requireNonNegative=false, got ok=%v err=%v", ok, err)
	}
	if _, ok, err := verifyLedgerRow([][]string{{"100", "0", "999999"}}, 100, 1000000, true); err != nil || ok {
		t.Fatalf("expected sum mismatch to fail, got ok=%v err=%v", ok, err)
	}
	if _, ok, err := verifyLedgerRow([][]string{{"100", "NULL", "1000000"}}, 100, 1000000, true); err == nil || ok {
		t.Fatalf("expected NULL min_balance to error")
	}
	if _, ok, err := verifyLedgerRow([][]string{{"100", "0"}}, 100, 1000000, true); err == nil || ok {
		t.Fatalf("expected wrong column count to error")
	}
	if _, ok, err := verifyLedgerRow([][]string{{"100", "abc", "1000000"}}, 100, 1000000, true); err == nil || ok {
		t.Fatalf("expected parse error for non-integer min_balance")
	}
}

func parseValuesDeltaPairs(q string) []struct {
	id    uint64
	delta int64
} {
	const startTok = "FROM (VALUES "
	const endTok = ") AS v(id, delta)"
	si := strings.Index(q, startTok)
	ei := strings.Index(q, endTok)
	if si < 0 || ei < 0 || ei <= si+len(startTok) {
		return nil
	}
	inner := q[si+len(startTok) : ei]
	inner = strings.TrimPrefix(inner, "(")
	inner = strings.TrimSuffix(inner, ")")
	var out []struct {
		id    uint64
		delta int64
	}
	for _, tuple := range strings.Split(inner, "),(") {
		parts := strings.Split(tuple, ",")
		if len(parts) != 2 {
			continue
		}
		id, err1 := strconv.ParseUint(strings.TrimSpace(parts[0]), 10, 64)
		d, err2 := strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64)
		if err1 == nil && err2 == nil {
			out = append(out, struct {
				id    uint64
				delta int64
			}{id: id, delta: d})
		}
	}
	return out
}

func parseValuesDeltaMinDipTriples(q string) []struct {
	id     uint64
	delta  int64
	minDip int64
} {
	const startTok = "FROM (VALUES "
	const endTok = ") AS v(id, delta, min_dip)"
	si := strings.Index(q, startTok)
	ei := strings.Index(q, endTok)
	if si < 0 || ei < 0 || ei <= si+len(startTok) {
		return nil
	}
	inner := q[si+len(startTok) : ei]
	inner = strings.TrimPrefix(inner, "(")
	inner = strings.TrimSuffix(inner, ")")
	var out []struct {
		id     uint64
		delta  int64
		minDip int64
	}
	for _, tuple := range strings.Split(inner, "),(") {
		parts := strings.Split(tuple, ",")
		if len(parts) != 3 {
			continue
		}
		id, err1 := strconv.ParseUint(strings.TrimSpace(parts[0]), 10, 64)
		d, err2 := strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64)
		md, err3 := strconv.ParseInt(strings.TrimSpace(parts[2]), 10, 64)
		if err1 == nil && err2 == nil && err3 == nil {
			out = append(out, struct {
				id     uint64
				delta  int64
				minDip int64
			}{id: id, delta: d, minDip: md})
		}
	}
	return out
}

func TestRunGuardedRebaseBatch_AllPassAndOverdraftRollbackFallback(t *testing.T) {
	newStatefulServer := func(t *testing.T, initBal map[uint64]int64, failFirstCommit40001 bool, concurrentAdjustOn40001 map[uint64]int64) (string, func() []string, func() map[uint64]int64, func()) {
		t.Helper()
		var mu sync.Mutex
		queries := make([]string, 0, 16)
		committed := make(map[uint64]int64, len(initBal))
		for k, v := range initBal {
			committed[k] = v
		}
		var staged map[uint64]int64
		failedOnce40001 := false

		addr, stop := startMockPGServerCustomQuery(t, func(c net.Conn, q string) {
			mu.Lock()
			defer mu.Unlock()
			queries = append(queries, q)
			switch {
			case q == "BEGIN":
				staged = make(map[uint64]int64)
				writePGFrame(c, 'C', []byte("BEGIN\x00"))
				writePGFrame(c, 'Z', []byte{'T'})
			case q == "ROLLBACK":
				staged = nil
				writePGFrame(c, 'C', []byte("ROLLBACK\x00"))
				writePGFrame(c, 'Z', []byte{'I'})
			case strings.HasPrefix(q, "SELECT id, balance"):
				ids := make([]uint64, 0, len(committed))
				for id := range committed {
					ids = append(ids, id)
				}
				slices.Sort(ids)
				for _, id := range ids {
					writePGFrame(c, 'D', encodeDataRow(strconv.FormatUint(id, 10), strconv.FormatInt(committed[id], 10)))
				}
				writePGFrame(c, 'C', []byte("SELECT "+strconv.Itoa(len(ids))+"\x00"))
				if strings.Contains(q, "FOR UPDATE") {
					writePGFrame(c, 'Z', []byte{'T'})
				} else {
					writePGFrame(c, 'Z', []byte{'I'})
				}
			case strings.Contains(q, "UPDATE accounts") && strings.Contains(q, "AND accounts.balance + v.min_dip >= 0"):
				triples := parseValuesDeltaMinDipTriples(q)
				var updated int64
				for _, tr := range triples {
					if committed[tr.id]+tr.minDip >= 0 {
						staged[tr.id] += tr.delta
						updated++
					}
				}
				writePGFrame(c, 'C', []byte("UPDATE "+strconv.FormatInt(updated, 10)+"\x00"))
				writePGFrame(c, 'Z', []byte{'T'})
			case strings.Contains(q, "UPDATE accounts") && strings.Contains(q, "AND accounts.balance + v.delta >= 0"):
				pairs := parseValuesDeltaPairs(q)
				var updated int64
				for _, p := range pairs {
					if committed[p.id]+p.delta >= 0 {
						staged[p.id] += p.delta
						updated++
					}
				}
				writePGFrame(c, 'C', []byte("UPDATE "+strconv.FormatInt(updated, 10)+"\x00"))
				writePGFrame(c, 'Z', []byte{'T'})
			case strings.Contains(q, "UPDATE accounts") && strings.Contains(q, "INSERT INTO transfers"):
				pairs := parseValuesDeltaPairs(q)
				for _, p := range pairs {
					staged[p.id] += p.delta
				}
				writePGFrame(c, 'C', []byte("UPDATE "+strconv.Itoa(len(pairs))+"\x00"))
				writePGFrame(c, 'C', []byte("INSERT 0 1\x00"))
				writePGFrame(c, 'Z', []byte{'T'})
			case strings.HasPrefix(q, "INSERT INTO transfers"):
				writePGFrame(c, 'C', []byte("INSERT 0 2\x00"))
				writePGFrame(c, 'Z', []byte{'T'})
			case q == "COMMIT":
				if failFirstCommit40001 && !failedOnce40001 {
					failedOnce40001 = true
					staged = nil
					for id, adj := range concurrentAdjustOn40001 {
						committed[id] += adj
					}
					writePGFrame(c, 'E', []byte("SERROR\x00C40001\x00Mcould not serialize access\x00\x00"))
					writePGFrame(c, 'Z', []byte{'E'})
					return
				}
				for id, d := range staged {
					committed[id] += d
				}
				staged = nil
				writePGFrame(c, 'C', []byte("COMMIT\x00"))
				writePGFrame(c, 'Z', []byte{'I'})
			default:
				writePGFrame(c, 'C', []byte("OK\x00"))
				writePGFrame(c, 'Z', []byte{'T'})
			}
		})
		getQueries := func() []string {
			mu.Lock()
			defer mu.Unlock()
			out := make([]string, len(queries))
			copy(out, queries)
			return out
		}
		getBalances := func() map[uint64]int64 {
			mu.Lock()
			defer mu.Unlock()
			out := make(map[uint64]int64, len(committed))
			for k, v := range committed {
				out[k] = v
			}
			return out
		}
		return addr, getQueries, getBalances, stop
	}

	t.Run("all_pass_two_col_no_select_for_update", func(t *testing.T) {
		addr, getQueries, getBalances, stop := newStatefulServer(t, map[uint64]int64{1: 100, 2: 100}, false, nil)
		defer stop()

		batch := []transfer{
			{src: 1, dst: 2, amt: 30},
		}
		c, err := dialPG(addr, "postgres", "postgres")
		if err != nil {
			t.Fatalf("dial: %v", err)
		}
		defer c.close()

		comp, rej, mask, ambig, err := runGuardedRebaseBatchWithMask(c, batch)
		if err != nil || ambig || comp != 1 || rej != 0 || mask != nil {
			t.Fatalf("got (comp=%d rej=%d mask=%v ambig=%v err=%v), want (1, 0, nil, false, nil)",
				comp, rej, mask, ambig, err)
		}
		qs := getQueries()
		if len(qs) != 4 {
			t.Fatalf("expected 4 queries, got %d: %v", len(qs), qs)
		}
		wantUpd := "UPDATE accounts SET balance = balance + v.delta FROM (VALUES (1,-30),(2,30)) AS v(id, delta) WHERE accounts.id = v.id AND accounts.balance + v.delta >= 0"
		if qs[1] != wantUpd {
			t.Fatalf("query[1] mismatch:\ngot:  %s\nwant: %s", qs[1], wantUpd)
		}
		bals := getBalances()
		if bals[1] != 70 || bals[2] != 130 || bals[1]+bals[2] != 200 {
			t.Fatalf("expected conserved balances {1:70, 2:130}, got %v", bals)
		}
	})

	t.Run("all_pass_no_select_for_update", func(t *testing.T) {
		addr, getQueries, getBalances, stop := newStatefulServer(t, map[uint64]int64{1: 100, 2: 100}, false, nil)
		defer stop()

		batch := []transfer{
			{src: 1, dst: 2, amt: 30},
			{src: 2, dst: 1, amt: 50},
		}
		c, err := dialPG(addr, "postgres", "postgres")
		if err != nil {
			t.Fatalf("dial: %v", err)
		}
		defer c.close()

		comp, rej, mask, ambig, err := runGuardedRebaseBatchWithMask(c, batch)
		if err != nil || ambig || comp != 2 || rej != 0 || mask != nil {
			t.Fatalf("got (comp=%d rej=%d mask=%v ambig=%v err=%v), want (2, 0, nil, false, nil)",
				comp, rej, mask, ambig, err)
		}
		qs := getQueries()
		if len(qs) != 4 {
			t.Fatalf("expected 4 queries (BEGIN, guarded UPDATE, INSERT, COMMIT), got %d: %v", len(qs), qs)
		}
		if qs[0] != "BEGIN" {
			t.Fatalf("query[0] = %q, want BEGIN", qs[0])
		}
		wantUpd := "UPDATE accounts SET balance = balance + v.delta FROM (VALUES (1,20,-30),(2,-20,-20)) AS v(id, delta, min_dip) WHERE accounts.id = v.id AND accounts.balance + v.min_dip >= 0"
		if qs[1] != wantUpd {
			t.Fatalf("query[1] mismatch:\ngot:  %s\nwant: %s", qs[1], wantUpd)
		}
		wantIns := "INSERT INTO transfers (source_id, dest_id, amount) VALUES (1,2,30),(2,1,50)"
		if qs[2] != wantIns {
			t.Fatalf("query[2] mismatch:\ngot:  %s\nwant: %s", qs[2], wantIns)
		}
		if qs[3] != "COMMIT" {
			t.Fatalf("query[3] = %q, want COMMIT", qs[3])
		}
		for _, q := range qs {
			if strings.Contains(q, "FOR UPDATE") {
				t.Fatalf("fast path must not run SELECT ... FOR UPDATE, saw %q", q)
			}
		}
		bals := getBalances()
		if bals[1] != 120 || bals[2] != 80 || bals[1]+bals[2] != 200 {
			t.Fatalf("expected conserved balances {1:120, 2:80}, got %v", bals)
		}
	})

	t.Run("overdraft_rollback_and_fallback", func(t *testing.T) {
		addr, getQueries, getBalances, stop := newStatefulServer(t, map[uint64]int64{1: 100, 2: 50}, false, nil)
		defer stop()

		// Net deltas: 1: +170 (minDip -30), 2: -170 (minDip -170). Acct 2 only has 50 -> updates 1 of 2 rows.
		batch := []transfer{
			{src: 1, dst: 2, amt: 30},
			{src: 2, dst: 1, amt: 200},
		}
		c, err := dialPG(addr, "postgres", "postgres")
		if err != nil {
			t.Fatalf("dial: %v", err)
		}
		defer c.close()

		comp, rej, mask, ambig, err := runGuardedRebaseBatchWithMask(c, batch)
		if err != nil || ambig || comp != 1 || rej != 1 {
			t.Fatalf("got (comp=%d rej=%d ambig=%v err=%v), want (1, 1, false, nil)", comp, rej, ambig, err)
		}
		if len(mask) != 2 || !mask[0] || mask[1] {
			t.Fatalf("unexpected acceptedMask %v, want [true false]", mask)
		}
		qs := getQueries()
		if len(qs) != 8 {
			t.Fatalf("expected 8 queries (BEGIN, guarded UPDATE, ROLLBACK, autocommit SELECT, BEGIN, retry guarded UPDATE, INSERT, COMMIT), got %d: %v", len(qs), qs)
		}
		if qs[0] != "BEGIN" || !strings.Contains(qs[1], "AND accounts.balance + v.min_dip >= 0") || qs[2] != "ROLLBACK" {
			t.Fatalf("expected immediate ROLLBACK after partial guarded UPDATE, got first 3 queries: %v", qs[:3])
		}
		if !strings.HasPrefix(qs[3], "SELECT id, balance FROM accounts") || strings.Contains(qs[3], "FOR UPDATE") {
			t.Fatalf("expected autocommit non-locking SELECT before retry, got %q", qs[3])
		}
		if qs[4] != "BEGIN" || !strings.Contains(qs[5], "AND accounts.balance + v.delta >= 0") || !strings.HasPrefix(qs[6], "INSERT INTO transfers") || qs[7] != "COMMIT" {
			t.Fatalf("unexpected optimistic retry queries: %v", qs[4:])
		}
		for _, q := range qs {
			if strings.Contains(q, "FOR UPDATE") {
				t.Fatalf("optimistic overdraft retry must not emit FOR UPDATE, saw %q", q)
			}
		}
		bals := getBalances()
		if bals[1] != 70 || bals[2] != 80 || bals[1]+bals[2] != 150 {
			t.Fatalf("expected conserved balances {1:70, 2:80}, got %v", bals)
		}
	})

	t.Run("commit_40001_rollback_and_fallback", func(t *testing.T) {
		// Initially {1:100, 2:200} passes guarded UPDATE (1:+170/-30, 2:-170/-170).
		// On first COMMIT, a concurrent tx drains acct 2 by 150 (simulated) and returns 40001.
		// Fallback re-reads {1:250, 2:50}, rejects tx 2 (2->1 amt 200), commits tx 1 (1->2 amt 30).
		addr, getQueries, getBalances, stop := newStatefulServer(
			t,
			map[uint64]int64{1: 100, 2: 200},
			true,
			map[uint64]int64{1: 150, 2: -150},
		)
		defer stop()

		batch := []transfer{
			{src: 1, dst: 2, amt: 30},
			{src: 2, dst: 1, amt: 200},
		}
		c, err := dialPG(addr, "postgres", "postgres")
		if err != nil {
			t.Fatalf("dial: %v", err)
		}
		defer c.close()

		comp, rej, mask, ambig, err := runGuardedRebaseBatchWithMask(c, batch)
		if err != nil || ambig || comp != 1 || rej != 1 {
			t.Fatalf("got (comp=%d rej=%d ambig=%v err=%v), want (1, 1, false, nil)", comp, rej, ambig, err)
		}
		if len(mask) != 2 || !mask[0] || mask[1] {
			t.Fatalf("unexpected acceptedMask %v, want [true false]", mask)
		}
		qs := getQueries()
		if len(qs) != 9 {
			t.Fatalf("expected 9 queries (guarded tx + 40001 ROLLBACK + fallback tx), got %d: %v", len(qs), qs)
		}
		if qs[0] != "BEGIN" || !strings.Contains(qs[1], "AND accounts.balance + v.min_dip >= 0") || !strings.HasPrefix(qs[2], "INSERT INTO transfers") || qs[3] != "COMMIT" || qs[4] != "ROLLBACK" {
			t.Fatalf("unexpected guarded+40001 rollback sequence: %v", qs[:5])
		}
		if qs[5] != "BEGIN" || !strings.Contains(qs[6], "FOR UPDATE") || !strings.Contains(qs[7], "INSERT INTO transfers") || qs[8] != "COMMIT" {
			t.Fatalf("unexpected fallback sequence: %v", qs[5:])
		}
		bals := getBalances()
		if bals[1] != 220 || bals[2] != 80 || bals[1]+bals[2] != 300 {
			t.Fatalf("expected conserved balances {1:220, 2:80}, got %v", bals)
		}
	})

	t.Run("batcher_wiring_guarded_rebase", func(t *testing.T) {
		addr, _, getBalances, stop := newStatefulServer(t, map[uint64]int64{1: 100, 2: 50}, false, nil)
		defer stop()

		metrics, measure, _, getErr := newTestBatcherState()
		measure.Store(true)
		b := newMicroBatcher(batcherConfig{
			poolConns:     1,
			batchSize:     2,
			maxCallers:    2,
			linger:        0,
			checkBalances: true,
			dial: func() (*pgConn, error) {
				return dialPG(addr, "postgres", "postgres")
			},
			runBatch: func(c *pgConn, batch []transfer, _ bool) (uint64, uint64, []bool, bool, error) {
				return runGuardedRebaseBatchWithMask(c, batch)
			},
			metrics: metrics,
		})
		reqs := []*batchReq{
			{tx: transfer{src: 1, dst: 2, amt: 30}, done: make(chan struct{}, 1)},
			{tx: transfer{src: 2, dst: 1, amt: 200}, done: make(chan struct{}, 1)},
		}
		b.q <- reqs[0]
		b.q <- reqs[1]

		stopFlushers := startBatcherFlushers(b)
		<-reqs[0].done
		<-reqs[1].done
		stopFlushers()

		if errStr := getErr(); errStr != "" {
			t.Fatalf("unexpected batcher error: %s", errStr)
		}
		if reqs[0].outcome != outcomeCompleted || reqs[1].outcome != outcomeRejected {
			t.Fatalf("unexpected outcomes: req0=%d req1=%d, want completed/rejected", reqs[0].outcome, reqs[1].outcome)
		}
		if metrics.completed.Load() != 1 || metrics.rejected.Load() != 1 || metrics.failed.Load() != 0 {
			t.Fatalf("unexpected metrics: comp=%d rej=%d fail=%d",
				metrics.completed.Load(), metrics.rejected.Load(), metrics.failed.Load())
		}
		bals := getBalances()
		if bals[1] != 70 || bals[2] != 80 || bals[1]+bals[2] != 150 {
			t.Fatalf("expected conserved balances {1:70, 2:80}, got %v", bals)
		}
	})

	t.Run("zero_net_delta_falls_back", func(t *testing.T) {
		addr, getQueries, getBalances, stop := newStatefulServer(t, map[uint64]int64{1: 0, 2: 0}, false, nil)
		defer stop()

		batch := []transfer{
			{src: 1, dst: 2, amt: 50},
			{src: 2, dst: 1, amt: 50},
		}
		c, err := dialPG(addr, "postgres", "postgres")
		if err != nil {
			t.Fatalf("dial: %v", err)
		}
		defer c.close()

		comp, rej, mask, ambig, err := runGuardedRebaseBatchWithMask(c, batch)
		if err != nil || ambig || comp != 0 || rej != 2 {
			t.Fatalf("got (comp=%d rej=%d ambig=%v err=%v), want (0, 2, false, nil)", comp, rej, ambig, err)
		}
		if len(mask) != 2 || mask[0] || mask[1] {
			t.Fatalf("unexpected mask %v, want [false false]", mask)
		}
		qs := getQueries()
		if len(qs) != 4 ||
			qs[0] != "BEGIN" ||
			qs[1] != "UPDATE accounts SET balance = balance + v.delta FROM (VALUES (1,0,-50)) AS v(id, delta, min_dip) WHERE accounts.id = v.id AND accounts.balance + v.min_dip >= 0" ||
			qs[2] != "ROLLBACK" ||
			!strings.HasPrefix(qs[3], "SELECT id, balance FROM accounts") ||
			strings.Contains(qs[3], "FOR UPDATE") {
			t.Fatalf("expected zero-net-delta 3-col guard rollback + autocommit non-locking SELECT all-rejected short-circuit, got %v", qs)
		}
		bals := getBalances()
		if bals[1] != 0 || bals[2] != 0 {
			t.Fatalf("expected unchanged zero balances, got %v", bals)
		}
	})

	t.Run("transient_intrabatch_dip_rolls_back_and_falls_back", func(t *testing.T) {
		t.Run("net_delta_positive_min_dip_negative", func(t *testing.T) {
			// acct 3 starts at 0, dips to -50 in tx 1, then receives +60 in tx 2 (netDelta=+10, minDip=-50).
			// Sequential planBatch rejects tx 1 and accepts tx 2.
			addr, getQueries, getBalances, stop := newStatefulServer(t, map[uint64]int64{1: 0, 2: 100, 3: 0}, false, nil)
			defer stop()

			batch := []transfer{
				{src: 3, dst: 1, amt: 50},
				{src: 2, dst: 3, amt: 60},
			}
			c, err := dialPG(addr, "postgres", "postgres")
			if err != nil {
				t.Fatalf("dial: %v", err)
			}
			defer c.close()

			comp, rej, mask, ambig, err := runGuardedRebaseBatchWithMask(c, batch)
			if err != nil || ambig || comp != 1 || rej != 1 {
				t.Fatalf("got (comp=%d rej=%d ambig=%v err=%v), want (1, 1, false, nil)", comp, rej, ambig, err)
			}
			if len(mask) != 2 || mask[0] || !mask[1] {
				t.Fatalf("unexpected acceptedMask %v, want [false true]", mask)
			}
			qs := getQueries()
			wantUpd := "UPDATE accounts SET balance = balance + v.delta FROM (VALUES (1,50,0),(2,-60,-60),(3,10,-50)) AS v(id, delta, min_dip) WHERE accounts.id = v.id AND accounts.balance + v.min_dip >= 0"
			if len(qs) != 8 || qs[0] != "BEGIN" || qs[1] != wantUpd || qs[2] != "ROLLBACK" ||
				!strings.HasPrefix(qs[3], "SELECT id, balance FROM accounts") || strings.Contains(qs[3], "FOR UPDATE") ||
				qs[4] != "BEGIN" || !strings.Contains(qs[5], "AND accounts.balance + v.delta >= 0") || !strings.HasPrefix(qs[6], "INSERT INTO transfers") || qs[7] != "COMMIT" {
				t.Fatalf("unexpected query sequence:\n%v", qs)
			}
			bals := getBalances()
			if bals[1] != 0 || bals[2] != 40 || bals[3] != 60 || bals[1]+bals[2]+bals[3] != 100 {
				t.Fatalf("expected conserved balances {1:0, 2:40, 3:60}, got %v", bals)
			}
		})

		t.Run("net_delta_zero_min_dip_negative", func(t *testing.T) {
			// acct 3 starts at 0, dips to -50 in tx 1, then receives +50 in tx 2 (netDelta=0, minDip=-50).
			// 3-column guard must include (3,0,-50) so it rejects tx 1 and falls back to accept only tx 2.
			addr, getQueries, getBalances, stop := newStatefulServer(t, map[uint64]int64{1: 0, 2: 100, 3: 0}, false, nil)
			defer stop()

			batch := []transfer{
				{src: 3, dst: 1, amt: 50},
				{src: 2, dst: 3, amt: 50},
			}
			c, err := dialPG(addr, "postgres", "postgres")
			if err != nil {
				t.Fatalf("dial: %v", err)
			}
			defer c.close()

			comp, rej, mask, ambig, err := runGuardedRebaseBatchWithMask(c, batch)
			if err != nil || ambig || comp != 1 || rej != 1 {
				t.Fatalf("got (comp=%d rej=%d ambig=%v err=%v), want (1, 1, false, nil)", comp, rej, ambig, err)
			}
			if len(mask) != 2 || mask[0] || !mask[1] {
				t.Fatalf("unexpected acceptedMask %v, want [false true]", mask)
			}
			qs := getQueries()
			wantUpd := "UPDATE accounts SET balance = balance + v.delta FROM (VALUES (1,50,0),(2,-50,-50),(3,0,-50)) AS v(id, delta, min_dip) WHERE accounts.id = v.id AND accounts.balance + v.min_dip >= 0"
			if len(qs) != 8 || qs[0] != "BEGIN" || qs[1] != wantUpd || qs[2] != "ROLLBACK" ||
				!strings.HasPrefix(qs[3], "SELECT id, balance FROM accounts") || strings.Contains(qs[3], "FOR UPDATE") ||
				qs[4] != "BEGIN" || !strings.Contains(qs[5], "AND accounts.balance + v.delta >= 0") || !strings.HasPrefix(qs[6], "INSERT INTO transfers") || qs[7] != "COMMIT" {
				t.Fatalf("unexpected query sequence:\n%v", qs)
			}
			bals := getBalances()
			if bals[1] != 0 || bals[2] != 50 || bals[3] != 50 || bals[1]+bals[2]+bals[3] != 100 {
				t.Fatalf("expected conserved balances {1:0, 2:50, 3:50}, got %v", bals)
			}
		})

		t.Run("net_delta_zero_sufficient_balance_fast_path", func(t *testing.T) {
			// {1:100, 2:0} on [1->2 50, 2->1 50]: minDip[1]=-50 < netDelta[1]=0,
			// balance[1]+(-50)=50 >= 0 passes on the 3-column fast path with no fallback.
			addr, getQueries, getBalances, stop := newStatefulServer(t, map[uint64]int64{1: 100, 2: 0}, false, nil)
			defer stop()

			batch := []transfer{
				{src: 1, dst: 2, amt: 50},
				{src: 2, dst: 1, amt: 50},
			}
			c, err := dialPG(addr, "postgres", "postgres")
			if err != nil {
				t.Fatalf("dial: %v", err)
			}
			defer c.close()

			comp, rej, mask, ambig, err := runGuardedRebaseBatchWithMask(c, batch)
			if err != nil || ambig || comp != 2 || rej != 0 || mask != nil {
				t.Fatalf("got (comp=%d rej=%d mask=%v ambig=%v err=%v), want (2, 0, nil, false, nil)", comp, rej, mask, ambig, err)
			}
			qs := getQueries()
			wantUpd := "UPDATE accounts SET balance = balance + v.delta FROM (VALUES (1,0,-50)) AS v(id, delta, min_dip) WHERE accounts.id = v.id AND accounts.balance + v.min_dip >= 0"
			if len(qs) != 4 || qs[0] != "BEGIN" || qs[1] != wantUpd || !strings.HasPrefix(qs[2], "INSERT INTO transfers") || qs[3] != "COMMIT" {
				t.Fatalf("expected 3-col fast path with no fallback, got %v", qs)
			}
			for _, q := range qs {
				if strings.Contains(q, "FOR UPDATE") {
					t.Fatalf("fast path must not run SELECT ... FOR UPDATE, saw %q", q)
				}
			}
			bals := getBalances()
			if bals[1] != 100 || bals[2] != 0 {
				t.Fatalf("expected conserved balances {1:100, 2:0}, got %v", bals)
			}
		})
	})

	t.Run("optimistic_retry_concurrent_balance_drop_falls_back_to_for_update", func(t *testing.T) {
		var mu sync.Mutex
		var queries []string
		committed := map[uint64]int64{1: 100, 2: 50}
		staged := map[uint64]int64(nil)
		drainedOnRetry := false
		addr, stop := startMockPGServerCustomQuery(t, func(c net.Conn, q string) {
			mu.Lock()
			defer mu.Unlock()
			queries = append(queries, q)
			switch {
			case q == "BEGIN":
				staged = make(map[uint64]int64)
				writePGFrame(c, 'C', []byte("BEGIN\x00"))
				writePGFrame(c, 'Z', []byte{'T'})
			case q == "ROLLBACK":
				staged = nil
				writePGFrame(c, 'C', []byte("ROLLBACK\x00"))
				writePGFrame(c, 'Z', []byte{'I'})
			case strings.HasPrefix(q, "SELECT id, balance"):
				for _, id := range []uint64{1, 2} {
					writePGFrame(c, 'D', encodeDataRow(strconv.FormatUint(id, 10), strconv.FormatInt(committed[id], 10)))
				}
				writePGFrame(c, 'C', []byte("SELECT 2\x00"))
				if strings.Contains(q, "FOR UPDATE") {
					writePGFrame(c, 'Z', []byte{'T'})
				} else {
					writePGFrame(c, 'Z', []byte{'I'})
				}
				if !strings.Contains(q, "FOR UPDATE") && !drainedOnRetry {
					// Simulate concurrent debit draining account 1 right after optimistic read.
					drainedOnRetry = true
					committed[1] = 10
				}
			case strings.Contains(q, "UPDATE accounts") && strings.Contains(q, "AND accounts.balance + v.min_dip >= 0"):
				triples := parseValuesDeltaMinDipTriples(q)
				var updated int64
				for _, tr := range triples {
					if committed[tr.id]+tr.minDip >= 0 {
						staged[tr.id] += tr.delta
						updated++
					}
				}
				writePGFrame(c, 'C', []byte("UPDATE "+strconv.FormatInt(updated, 10)+"\x00"))
				writePGFrame(c, 'Z', []byte{'T'})
			case strings.Contains(q, "UPDATE accounts") && strings.Contains(q, "AND accounts.balance + v.delta >= 0"):
				pairs := parseValuesDeltaPairs(q)
				var updated int64
				for _, p := range pairs {
					if committed[p.id]+p.delta >= 0 {
						staged[p.id] += p.delta
						updated++
					}
				}
				writePGFrame(c, 'C', []byte("UPDATE "+strconv.FormatInt(updated, 10)+"\x00"))
				writePGFrame(c, 'Z', []byte{'T'})
			case strings.Contains(q, "UPDATE accounts") && strings.Contains(q, "INSERT INTO transfers"):
				for _, p := range parseValuesDeltaPairs(q) {
					staged[p.id] += p.delta
				}
				writePGFrame(c, 'C', []byte("UPDATE 0\x00"))
				writePGFrame(c, 'C', []byte("INSERT 0 0\x00"))
				writePGFrame(c, 'Z', []byte{'T'})
			case q == "COMMIT":
				for id, d := range staged {
					committed[id] += d
				}
				staged = nil
				writePGFrame(c, 'C', []byte("COMMIT\x00"))
				writePGFrame(c, 'Z', []byte{'I'})
			default:
				t.Errorf("unexpected query: %s", q)
			}
		})
		defer stop()

		batch := []transfer{
			{src: 1, dst: 2, amt: 30},
			{src: 2, dst: 1, amt: 200},
		}
		c, err := dialPG(addr, "postgres", "postgres")
		if err != nil {
			t.Fatalf("dial: %v", err)
		}
		defer c.close()

		comp, rej, mask, ambig, err := runGuardedRebaseBatchWithMask(c, batch)
		if err != nil || ambig || comp != 0 || rej != 2 {
			t.Fatalf("got (comp=%d rej=%d ambig=%v err=%v), want (0, 2, false, nil)", comp, rej, ambig, err)
		}
		if len(mask) != 2 || mask[0] || mask[1] {
			t.Fatalf("unexpected mask %v, want [false false]", mask)
		}
		mu.Lock()
		qs := append([]string(nil), queries...)
		mu.Unlock()
		if len(qs) != 10 || !strings.HasPrefix(qs[3], "SELECT id, balance") || strings.Contains(qs[3], "FOR UPDATE") ||
			qs[6] != "ROLLBACK" || qs[7] != "BEGIN" || !strings.Contains(qs[8], "FOR UPDATE") || qs[9] != "COMMIT" {
			t.Fatalf("expected optimistic retry drop -> FOR UPDATE fallback, got %d queries:\n%v", len(qs), qs)
		}
	})

	t.Run("optimistic_retry_socket_drop_after_commit_ambiguous", func(t *testing.T) {
		addr, stop := startMockPGServerCustomQuery(t, func(c net.Conn, q string) {
			switch {
			case q == "BEGIN":
				writePGFrame(c, 'C', []byte("BEGIN\x00"))
				writePGFrame(c, 'Z', []byte{'T'})
			case q == "ROLLBACK":
				writePGFrame(c, 'C', []byte("ROLLBACK\x00"))
				writePGFrame(c, 'Z', []byte{'I'})
			case strings.HasPrefix(q, "SELECT id, balance"):
				writePGFrame(c, 'D', encodeDataRow("1", "100"))
				writePGFrame(c, 'D', encodeDataRow("2", "50"))
				writePGFrame(c, 'C', []byte("SELECT 2\x00"))
				if strings.Contains(q, "FOR UPDATE") {
					writePGFrame(c, 'Z', []byte{'T'})
				} else {
					writePGFrame(c, 'Z', []byte{'I'})
				}
			case strings.Contains(q, "AND accounts.balance + v.min_dip >= 0"):
				writePGFrame(c, 'C', []byte("UPDATE 1\x00"))
				writePGFrame(c, 'Z', []byte{'T'})
			case strings.Contains(q, "AND accounts.balance + v.delta >= 0"):
				writePGFrame(c, 'C', []byte("UPDATE 2\x00"))
				writePGFrame(c, 'Z', []byte{'T'})
			case strings.HasPrefix(q, "INSERT INTO transfers"):
				writePGFrame(c, 'C', []byte("INSERT 0 1\x00"))
				writePGFrame(c, 'Z', []byte{'T'})
			case q == "COMMIT":
				// Drop TCP socket without CommandComplete/ReadyForQuery to simulate ambiguity.
				_ = c.Close()
			default:
				t.Errorf("unexpected query: %s", q)
			}
		})
		defer stop()

		batch := []transfer{
			{src: 1, dst: 2, amt: 30},
			{src: 2, dst: 1, amt: 200},
		}
		c, err := dialPG(addr, "postgres", "postgres")
		if err != nil {
			t.Fatalf("dial: %v", err)
		}
		defer c.close()

		_, _, _, ambig, err := runGuardedRebaseBatchWithMask(c, batch)
		if err == nil || !ambig {
			t.Fatalf("expected ambiguous=true error on socket drop after retry COMMIT, got ambig=%v err=%v", ambig, err)
		}
	})
}

func TestOverdraftRetriesFlagAndLoop(t *testing.T) {
	t.Run("flag_validation", func(t *testing.T) {
		for _, tc := range []struct {
			gr      bool
			retries int
			wantErr bool
		}{
			{false, 1, false},
			{false, 0, true},
			{false, 2, true},
			{true, -1, true},
			{true, 0, false},
			{true, 1, false},
			{true, 4, false},
			{true, 5, true},
		} {
			err := validateOverdraftRetriesFlag(tc.gr, tc.retries)
			if (err != nil) != tc.wantErr {
				t.Fatalf("validateOverdraftRetriesFlag(%v, %d) err=%v, wantErr=%v", tc.gr, tc.retries, err, tc.wantErr)
			}
		}
	})

	t.Run("zero_skips_optimistic_retry", func(t *testing.T) {
		var mu sync.Mutex
		var qs []string
		addr, stop := startMockPGServerCustomQuery(t, func(c net.Conn, q string) {
			mu.Lock()
			qs = append(qs, q)
			mu.Unlock()
			switch {
			case q == "BEGIN":
				writePGFrame(c, 'C', []byte("BEGIN\x00"))
				writePGFrame(c, 'Z', []byte{'T'})
			case q == "ROLLBACK":
				writePGFrame(c, 'C', []byte("ROLLBACK\x00"))
				writePGFrame(c, 'Z', []byte{'I'})
			case strings.Contains(q, "AND accounts.balance + v.min_dip >= 0"):
				writePGFrame(c, 'C', []byte("UPDATE 1\x00"))
				writePGFrame(c, 'Z', []byte{'T'})
			case strings.HasPrefix(q, "SELECT id, balance") && strings.Contains(q, "FOR UPDATE"):
				writePGFrame(c, 'D', encodeDataRow("1", "100"))
				writePGFrame(c, 'D', encodeDataRow("2", "50"))
				writePGFrame(c, 'C', []byte("SELECT 2\x00"))
				writePGFrame(c, 'Z', []byte{'T'})
			case strings.Contains(q, "UPDATE accounts") && strings.Contains(q, "INSERT INTO transfers"):
				writePGFrame(c, 'C', []byte("UPDATE 2\x00"))
				writePGFrame(c, 'C', []byte("INSERT 0 1\x00"))
				writePGFrame(c, 'Z', []byte{'T'})
			case q == "COMMIT":
				writePGFrame(c, 'C', []byte("COMMIT\x00"))
				writePGFrame(c, 'Z', []byte{'I'})
			default:
				t.Errorf("unexpected query: %s", q)
			}
		})
		defer stop()
		c, err := dialPG(addr, "postgres", "postgres")
		if err != nil {
			t.Fatalf("dial: %v", err)
		}
		defer c.close()
		comp, rej, mask, ambig, err := runGuardedRebaseBatchWithMaskRetries(c, []transfer{{1, 2, 30}, {2, 1, 200}}, 0)
		if err != nil || ambig || comp != 1 || rej != 1 || !mask[0] || mask[1] {
			t.Fatalf("got (%d,%d,%v,%v,%v)", comp, rej, mask, ambig, err)
		}
		mu.Lock()
		defer mu.Unlock()
		if len(qs) != 7 || !strings.Contains(qs[4], "FOR UPDATE") {
			t.Fatalf("expected direct FOR UPDATE fallback, got %v", qs)
		}
	})

	t.Run("two_retries_second_succeeds", func(t *testing.T) {
		var mu sync.Mutex
		var qs []string
		optReads := 0
		bal1 := int64(100)
		addr, stop := startMockPGServerCustomQuery(t, func(c net.Conn, q string) {
			mu.Lock()
			defer mu.Unlock()
			qs = append(qs, q)
			switch {
			case q == "BEGIN":
				writePGFrame(c, 'C', []byte("BEGIN\x00"))
				writePGFrame(c, 'Z', []byte{'T'})
			case q == "ROLLBACK":
				writePGFrame(c, 'C', []byte("ROLLBACK\x00"))
				writePGFrame(c, 'Z', []byte{'I'})
			case strings.Contains(q, "AND accounts.balance + v.min_dip >= 0"):
				writePGFrame(c, 'C', []byte("UPDATE 1\x00"))
				writePGFrame(c, 'Z', []byte{'T'})
			case strings.HasPrefix(q, "SELECT id, balance") && !strings.Contains(q, "FOR UPDATE"):
				optReads++
				writePGFrame(c, 'D', encodeDataRow("1", strconv.FormatInt(bal1, 10)))
				writePGFrame(c, 'D', encodeDataRow("2", "50"))
				writePGFrame(c, 'C', []byte("SELECT 2\x00"))
				writePGFrame(c, 'Z', []byte{'I'})
				if optReads == 1 {
					bal1 = 20 // concurrent drop causes retry 1 UPDATE to fail
				}
			case strings.Contains(q, "AND accounts.balance + v.delta >= 0"):
				pairs := parseValuesDeltaPairs(q)
				var upd int64
				for _, p := range pairs {
					if (p.id == 1 && bal1+p.delta >= 0) || (p.id == 2 && 50+p.delta >= 0) {
						upd++
					}
				}
				writePGFrame(c, 'C', []byte("UPDATE "+strconv.FormatInt(upd, 10)+"\x00"))
				writePGFrame(c, 'Z', []byte{'T'})
			case strings.HasPrefix(q, "INSERT INTO transfers"):
				writePGFrame(c, 'C', []byte("INSERT 0 1\x00"))
				writePGFrame(c, 'Z', []byte{'T'})
			case q == "COMMIT":
				writePGFrame(c, 'C', []byte("COMMIT\x00"))
				writePGFrame(c, 'Z', []byte{'I'})
			default:
				t.Errorf("unexpected query: %s", q)
			}
		})
		defer stop()
		c, err := dialPG(addr, "postgres", "postgres")
		if err != nil {
			t.Fatalf("dial: %v", err)
		}
		defer c.close()
		// Retry 1 sees {1:100,2:50}, accepts 1->2 30; concurrent drop to 20 causes UPDATE 1/2 -> ROLLBACK.
		// Retry 2 sees {1:20,2:50}, rejects both (1->2 30 and 2->1 200) -> 0/2 with zero FOR UPDATE!
		comp, rej, mask, ambig, err := runGuardedRebaseBatchWithMaskRetries(c, []transfer{{1, 2, 30}, {2, 1, 200}}, 2)
		if err != nil || ambig || comp != 0 || rej != 2 || mask[0] || mask[1] {
			t.Fatalf("got (%d,%d,%v,%v,%v), want (0,2,[false false],false,nil)", comp, rej, mask, ambig, err)
		}
		mu.Lock()
		defer mu.Unlock()
		if optReads != 2 {
			t.Fatalf("expected 2 optimistic reads, got %d: %v", optReads, qs)
		}
		for _, q := range qs {
			if strings.Contains(q, "FOR UPDATE") {
				t.Fatalf("must not fall back to FOR UPDATE, saw %q", q)
			}
		}
	})

	t.Run("two_retries_immediate_40001_fallback", func(t *testing.T) {
		var mu sync.Mutex
		var qs []string
		optReads := 0
		addr, stop := startMockPGServerCustomQuery(t, func(c net.Conn, q string) {
			mu.Lock()
			defer mu.Unlock()
			qs = append(qs, q)
			switch {
			case q == "BEGIN":
				writePGFrame(c, 'C', []byte("BEGIN\x00"))
				writePGFrame(c, 'Z', []byte{'T'})
			case q == "ROLLBACK":
				writePGFrame(c, 'C', []byte("ROLLBACK\x00"))
				writePGFrame(c, 'Z', []byte{'I'})
			case strings.Contains(q, "AND accounts.balance + v.min_dip >= 0"):
				writePGFrame(c, 'C', []byte("UPDATE 1\x00"))
				writePGFrame(c, 'Z', []byte{'T'})
			case strings.HasPrefix(q, "SELECT id, balance") && !strings.Contains(q, "FOR UPDATE"):
				optReads++
				writePGFrame(c, 'D', encodeDataRow("1", "100"))
				writePGFrame(c, 'D', encodeDataRow("2", "50"))
				writePGFrame(c, 'C', []byte("SELECT 2\x00"))
				writePGFrame(c, 'Z', []byte{'I'})
			case strings.Contains(q, "AND accounts.balance + v.delta >= 0"):
				writePGFrame(c, 'E', []byte("SERROR\x00C40001\x00Mcould not serialize access\x00\x00"))
				writePGFrame(c, 'Z', []byte{'E'})
			case strings.HasPrefix(q, "SELECT id, balance") && strings.Contains(q, "FOR UPDATE"):
				writePGFrame(c, 'D', encodeDataRow("1", "100"))
				writePGFrame(c, 'D', encodeDataRow("2", "50"))
				writePGFrame(c, 'C', []byte("SELECT 2\x00"))
				writePGFrame(c, 'Z', []byte{'T'})
			case strings.Contains(q, "UPDATE accounts") && strings.Contains(q, "INSERT INTO transfers"):
				writePGFrame(c, 'C', []byte("UPDATE 2\x00"))
				writePGFrame(c, 'C', []byte("INSERT 0 1\x00"))
				writePGFrame(c, 'Z', []byte{'T'})
			case q == "COMMIT":
				writePGFrame(c, 'C', []byte("COMMIT\x00"))
				writePGFrame(c, 'Z', []byte{'I'})
			default:
				t.Errorf("unexpected query: %s", q)
			}
		})
		defer stop()
		c, err := dialPG(addr, "postgres", "postgres")
		if err != nil {
			t.Fatalf("dial: %v", err)
		}
		defer c.close()
		comp, rej, _, ambig, err := runGuardedRebaseBatchWithMaskRetries(c, []transfer{{1, 2, 30}, {2, 1, 200}}, 2)
		if err != nil || ambig || comp != 1 || rej != 1 {
			t.Fatalf("got (%d,%d,%v,%v)", comp, rej, ambig, err)
		}
		mu.Lock()
		defer mu.Unlock()
		if optReads != 1 {
			t.Fatalf("40001 must fall back immediately without second optimistic read, got %d reads: %v", optReads, qs)
		}
	})
}
