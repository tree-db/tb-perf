package main

import (
	"fmt"
	"math"
	"math/big"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
)

type transfer struct {
	src uint64
	dst uint64
	amt int64
}

type zipfSampler struct {
	cdf []float64
}

func newZipfSampler(n uint64, s float64) (*zipfSampler, error) {
	if n < 2 {
		return nil, fmt.Errorf("num_accounts must be >= 2, got %d", n)
	}
	if s < 0 || math.IsNaN(s) || math.IsInf(s, 0) {
		return nil, fmt.Errorf("zipf must be finite and >= 0, got %v", s)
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

func generateBatch(sampler *zipfSampler, r *rand.Rand, batchSize int, minAmt, maxAmt int64) []transfer {
	span := maxAmt - minAmt + 1
	batch := make([]transfer, batchSize)
	for i := range batch {
		src, dst := sampler.samplePair(r)
		amt := minAmt + r.Int64N(span)
		batch[i] = transfer{src: src, dst: dst, amt: amt}
	}
	return batch
}

// sortedUniqueAccounts returns all distinct account IDs touched by batch in ascending order.
// Ascending lock order prevents deadlocks across concurrent workers.
func sortedUniqueAccounts(batch []transfer) []uint64 {
	if len(batch) == 0 {
		return nil
	}
	ids := make([]uint64, 0, len(batch)*2)
	for _, t := range batch {
		ids = append(ids, t.src, t.dst)
	}
	slices.Sort(ids)
	out := ids[:1]
	for _, id := range ids[1:] {
		if id != out[len(out)-1] {
			out = append(out, id)
		}
	}
	return out
}

type planBatchResult struct {
	accepted       []transfer
	acceptedMask   []bool
	rejected       uint64
	deltas         map[uint64]int64
	sortedDeltaIDs []uint64
}

// planBatch evaluates batch transfers sequentially against the locked snapshot balances,
// rejecting any transfer where the source account lacks sufficient funds and coalescing
// net balance deltas per touched account (skipping zero-delta accounts).
func planBatch(batch []transfer, balances map[uint64]int64) (planBatchResult, error) {
	res := planBatchResult{
		accepted:     make([]transfer, 0, len(batch)),
		acceptedMask: make([]bool, len(batch)),
		deltas:       make(map[uint64]int64, len(batch)),
	}
	working := make(map[uint64]int64, len(balances))
	for id, bal := range balances {
		working[id] = bal
	}
	for i, t := range batch {
		srcBal, ok := working[t.src]
		if !ok {
			return planBatchResult{}, fmt.Errorf("missing locked balance for source account %d", t.src)
		}
		dstBal, ok := working[t.dst]
		if !ok {
			return planBatchResult{}, fmt.Errorf("missing locked balance for dest account %d", t.dst)
		}
		if srcBal < t.amt {
			res.rejected++
			continue
		}
		working[t.src] = srcBal - t.amt
		working[t.dst] = dstBal + t.amt
		res.deltas[t.src] -= t.amt
		res.deltas[t.dst] += t.amt
		res.accepted = append(res.accepted, t)
		res.acceptedMask[i] = true
	}
	for id, d := range res.deltas {
		if d != 0 {
			res.sortedDeltaIDs = append(res.sortedDeltaIDs, id)
		} else {
			delete(res.deltas, id)
		}
	}
	slices.Sort(res.sortedDeltaIDs)
	return res, nil
}

func buildSelectInSQLWithLock(ids []uint64, forUpdate bool) string {
	var sb strings.Builder
	sb.Grow(64 + len(ids)*10)
	sb.WriteString("SELECT id, balance FROM accounts WHERE id IN (")
	for i, id := range ids {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString(strconv.FormatUint(id, 10))
	}
	if forUpdate {
		sb.WriteString(") ORDER BY id FOR UPDATE")
	} else {
		sb.WriteString(") ORDER BY id")
	}
	return sb.String()
}

func buildSelectInSQL(ids []uint64) string {
	return buildSelectInSQLWithLock(ids, true)
}

func buildSelectInNoLockSQL(ids []uint64) string {
	return buildSelectInSQLWithLock(ids, false)
}

// coalesceBatchDeltas aggregates net balance deltas per touched account across batch
// without checking balances, deleting zero-delta accounts and returning sorted IDs.
// It uses arbitrary-precision big.Int accumulation to avoid intermediate int64 wraparound
// and returns an error if any final net delta overflows int64.
// Coalescing guarantees each account appears at most once in UPDATE ... FROM (VALUES ...),
// matching PostgreSQL's first-match semantics and preserving exact conservation of funds.
func coalesceBatchDeltas(batch []transfer) (map[uint64]int64, []uint64, error) {
	accum := make(map[uint64]*big.Int, len(batch))
	for _, t := range batch {
		src := accum[t.src]
		if src == nil {
			src = new(big.Int)
			accum[t.src] = src
		}
		src.Sub(src, big.NewInt(t.amt))

		dst := accum[t.dst]
		if dst == nil {
			dst = new(big.Int)
			accum[t.dst] = dst
		}
		dst.Add(dst, big.NewInt(t.amt))
	}
	deltas := make(map[uint64]int64, len(accum))
	sortedIDs := make([]uint64, 0, len(accum))
	for id, d := range accum {
		if d.Sign() == 0 {
			continue
		}
		if !d.IsInt64() {
			return nil, nil, fmt.Errorf("net delta for account %d overflows int64: %s", id, d.String())
		}
		deltas[id] = d.Int64()
		sortedIDs = append(sortedIDs, id)
	}
	slices.Sort(sortedIDs)
	return deltas, sortedIDs, nil
}

func buildUpdateSQL(id uint64, delta int64) string {
	if delta < 0 {
		return fmt.Sprintf("UPDATE accounts SET balance = balance - %d WHERE id = %d", -delta, id)
	}
	return fmt.Sprintf("UPDATE accounts SET balance = balance + %d WHERE id = %d", delta, id)
}

// buildUpdateFromValuesSQL builds a single PK-point-lookup UPDATE ... FROM (VALUES ...)
// statement for unique sorted (id, net_delta) pairs, omitting zero-delta entries.
func buildUpdateFromValuesSQL(sortedIDs []uint64, deltas map[uint64]int64) string {
	if len(sortedIDs) == 0 {
		return ""
	}
	var sb strings.Builder
	sb.Grow(128 + len(sortedIDs)*18)
	sb.WriteString("UPDATE accounts SET balance = balance + v.delta FROM (VALUES ")
	wrote := false
	for _, id := range sortedIDs {
		d := deltas[id]
		if d == 0 {
			continue
		}
		if wrote {
			sb.WriteByte(',')
		}
		sb.WriteByte('(')
		sb.WriteString(strconv.FormatUint(id, 10))
		sb.WriteByte(',')
		sb.WriteString(strconv.FormatInt(d, 10))
		sb.WriteByte(')')
		wrote = true
	}
	if !wrote {
		return ""
	}
	sb.WriteString(") AS v(id, delta) WHERE accounts.id = v.id")
	return sb.String()
}

// buildGuardedUpdateFromValuesSQL builds a single PK-point-lookup
// UPDATE ... FROM (VALUES ...) statement guarded by accounts.balance + v.delta >= 0
// for unique sorted (id, net_delta) pairs, omitting zero-delta entries.
func buildGuardedUpdateFromValuesSQL(sortedIDs []uint64, deltas map[uint64]int64) string {
	base := buildUpdateFromValuesSQL(sortedIDs, deltas)
	if base == "" {
		return ""
	}
	return base + " AND accounts.balance + v.delta >= 0"
}

type guardedBatchDeltas struct {
	deltas        map[uint64]int64
	minDips       map[uint64]int64
	sortedIDs     []uint64
	needMinDip    bool
	forceFallback bool
}

// coalesceGuardedBatchDeltas computes per-account sequential prefix sums (netDelta, minDip)
// across batch, where minDip = min(0, min_i runningDelta_i) evaluated on every debit before
// any subsequent credit (matching planBatch's exact sequential check, including self-transfers).
// Accounts with netDelta != 0 || minDip < 0 are kept sorted by ID.
// needMinDip is true iff any kept account has minDip < 0 && minDip < netDelta.
// forceFallback is true if an intermediate minDip overflows int64 (caller must fall back to
// SELECT ... FOR UPDATE for exact planBatch equivalence).
func coalesceGuardedBatchDeltas(batch []transfer) (guardedBatchDeltas, error) {
	type acctState struct {
		running *big.Int
		minDip  *big.Int
	}
	accum := make(map[uint64]*acctState, len(batch))
	get := func(id uint64) *acctState {
		st := accum[id]
		if st == nil {
			st = &acctState{running: new(big.Int), minDip: new(big.Int)}
			accum[id] = st
		}
		return st
	}
	for _, t := range batch {
		src := get(t.src)
		src.running.Sub(src.running, big.NewInt(t.amt))
		if src.running.Cmp(src.minDip) < 0 {
			src.minDip.Set(src.running)
		}

		dst := get(t.dst)
		dst.running.Add(dst.running, big.NewInt(t.amt))
		if dst.running.Cmp(dst.minDip) < 0 {
			dst.minDip.Set(dst.running)
		}
	}
	out := guardedBatchDeltas{
		deltas:    make(map[uint64]int64, len(accum)),
		minDips:   make(map[uint64]int64, len(accum)),
		sortedIDs: make([]uint64, 0, len(accum)),
	}
	for id, st := range accum {
		if st.running.Sign() == 0 && st.minDip.Sign() >= 0 {
			continue
		}
		if !st.running.IsInt64() {
			return guardedBatchDeltas{}, fmt.Errorf("net delta for account %d overflows int64: %s", id, st.running.String())
		}
		if !st.minDip.IsInt64() {
			out.forceFallback = true
			continue
		}
		d := st.running.Int64()
		md := st.minDip.Int64()
		if d == 0 && md >= 0 {
			continue
		}
		if md < 0 && md < d {
			out.needMinDip = true
		}
		out.deltas[id] = d
		out.minDips[id] = md
		out.sortedIDs = append(out.sortedIDs, id)
	}
	if out.forceFallback {
		return guardedBatchDeltas{forceFallback: true}, nil
	}
	slices.Sort(out.sortedIDs)
	return out, nil
}

// buildGuardedUpdateSQL builds either the 2-column (id, delta) guarded UPDATE when
// no kept account dips below its net delta, or the 3-column (id, delta, min_dip)
// guarded UPDATE (including delta == 0 rows with min_dip < 0) so that the guard
// matches sequential planBatch overdraft semantics exactly.
func buildGuardedUpdateSQL(gd guardedBatchDeltas) string {
	if len(gd.sortedIDs) == 0 || gd.forceFallback {
		return ""
	}
	if !gd.needMinDip {
		return buildGuardedUpdateFromValuesSQL(gd.sortedIDs, gd.deltas)
	}
	var sb strings.Builder
	sb.Grow(160 + len(gd.sortedIDs)*24)
	sb.WriteString("UPDATE accounts SET balance = balance + v.delta FROM (VALUES ")
	for i, id := range gd.sortedIDs {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteByte('(')
		sb.WriteString(strconv.FormatUint(id, 10))
		sb.WriteByte(',')
		sb.WriteString(strconv.FormatInt(gd.deltas[id], 10))
		sb.WriteByte(',')
		sb.WriteString(strconv.FormatInt(gd.minDips[id], 10))
		sb.WriteByte(')')
	}
	sb.WriteString(") AS v(id, delta, min_dip) WHERE accounts.id = v.id AND accounts.balance + v.min_dip >= 0")
	return sb.String()
}

func buildMultiRowInsertSQL(accepted []transfer) string {
	var sb strings.Builder
	sb.Grow(64 + len(accepted)*24)
	sb.WriteString("INSERT INTO transfers (source_id, dest_id, amount) VALUES ")
	for i, t := range accepted {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteByte('(')
		sb.WriteString(strconv.FormatUint(t.src, 10))
		sb.WriteByte(',')
		sb.WriteString(strconv.FormatUint(t.dst, 10))
		sb.WriteByte(',')
		sb.WriteString(strconv.FormatInt(t.amt, 10))
		sb.WriteByte(')')
	}
	return sb.String()
}

func buildBatchWriteSQL(plan planBatchResult) string {
	var sb strings.Builder
	sb.Grow(len(plan.sortedDeltaIDs)*64 + len(plan.accepted)*24 + 64)
	wrote := false
	for _, id := range plan.sortedDeltaIDs {
		if wrote {
			sb.WriteString("; ")
		}
		sb.WriteString(buildUpdateSQL(id, plan.deltas[id]))
		wrote = true
	}
	if len(plan.accepted) > 0 {
		if wrote {
			sb.WriteString("; ")
		}
		sb.WriteString(buildMultiRowInsertSQL(plan.accepted))
	}
	return sb.String()
}

func buildValuesBatchWriteSQL(plan planBatchResult) string {
	var sb strings.Builder
	wrote := false
	if upd := buildUpdateFromValuesSQL(plan.sortedDeltaIDs, plan.deltas); upd != "" {
		sb.WriteString(upd)
		wrote = true
	}
	if len(plan.accepted) > 0 {
		if wrote {
			sb.WriteString("; ")
		}
		sb.WriteString(buildMultiRowInsertSQL(plan.accepted))
	}
	return sb.String()
}

func parseIDBalanceRows(rows [][]string) (map[uint64]int64, error) {
	out := make(map[uint64]int64, len(rows))
	for _, row := range rows {
		if len(row) < 2 {
			return nil, fmt.Errorf("expected 2 columns (id, balance), got %d", len(row))
		}
		id, err := strconv.ParseUint(strings.TrimSpace(row[0]), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("parse account id %q: %w", row[0], err)
		}
		bal, err := strconv.ParseInt(strings.TrimSpace(row[1]), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("parse balance for id %d (%q): %w", id, row[1], err)
		}
		out[id] = bal
	}
	return out, nil
}
