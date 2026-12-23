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
	"strings"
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
	if !strings.Contains(string(data), `"check_balances":false`) {
		t.Fatalf("expected explicit check_balances:false in JSON, got %s", string(data))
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
