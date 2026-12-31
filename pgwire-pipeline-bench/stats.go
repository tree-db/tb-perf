package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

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
	cp := make([]uint64, len(samples))
	copy(cp, samples)
	slices.Sort(cp)
	return LatencyStats{
		Count:  len(cp),
		P50US:  percentile(cp, 50),
		P95US:  percentile(cp, 95),
		P99US:  percentile(cp, 99),
		P999US: percentile(cp, 99.9),
	}
}

// computeRejectedPct returns Rejected / (Completed + Rejected) * 100
// rounded to 2 decimal places and 4 decimal places.
func computeRejectedPct(completed, rejected uint64) (pct2, pct4 float64) {
	denom := completed + rejected
	if denom == 0 {
		return 0, 0
	}
	raw := float64(rejected) / float64(denom) * 100.0
	return math.Round(raw*100) / 100, math.Round(raw*10000) / 10000
}

func effectiveBatchSize(totalTransfers, batches uint64) float64 {
	if batches == 0 {
		return 0
	}
	return math.Round((float64(totalTransfers)/float64(batches))*100) / 100
}

func verifyBalanceValue(rows [][]string, expected int64) (observed int64, ok bool, err error) {
	if len(rows) != 1 || len(rows[0]) != 1 {
		return 0, false, fmt.Errorf("balance verify returned unexpected shape: %d rows", len(rows))
	}
	raw := strings.TrimSpace(rows[0][0])
	if raw == "" || strings.EqualFold(raw, "null") {
		return 0, false, fmt.Errorf("balance verify returned NULL/empty sum")
	}
	parsed, perr := strconv.ParseInt(raw, 10, 64)
	if perr != nil {
		return 0, false, fmt.Errorf("balance verify parse %q failed: %w", raw, perr)
	}
	return parsed, parsed == expected, nil
}

type Result struct {
	Label                string       `json:"label"`
	Mode                 string       `json:"mode"`
	CheckBalances        bool         `json:"check_balances"`
	GuardedRebase        bool         `json:"guarded_rebase,omitempty"`
	OverdraftRetries     int          `json:"overdraft_retries,omitempty"`
	Addr                 string       `json:"addr"`
	BatchSize            int          `json:"batch_size"`
	EffectiveBatchSize   float64      `json:"effective_batch_size"`
	Concurrency          int          `json:"concurrency"`
	PoolConns            int          `json:"pool_conns,omitempty"`
	BatchLingerUS        int64        `json:"batch_linger_us,omitempty"`
	NumAccounts          uint64       `json:"num_accounts"`
	Zipf                 float64      `json:"zipf"`
	WarmupSecs           int          `json:"warmup_secs"`
	TestSecs             int          `json:"test_secs"`
	TPS                  float64      `json:"tps"`
	Completed            uint64       `json:"completed"`
	Rejected             uint64       `json:"rejected"`
	RejectedPct          float64      `json:"rejected_pct"`
	RejectedPctExact     float64      `json:"rejected_pct_exact"`
	Failed               uint64       `json:"failed"`
	Conflict40001        uint64       `json:"conflict_40001"`
	BackpressureErrors   uint64       `json:"backpressure_errors,omitempty"`
	OtherErrors          uint64       `json:"other_errors"`
	AmbiguousCommits     uint64       `json:"ambiguous_commits"`
	ReconnectErrors      uint64       `json:"reconnect_errors,omitempty"`
	BatchesCompleted     uint64       `json:"batches_completed"`
	BatchesFailed        uint64       `json:"batches_failed"`
	LatencyP50US         uint64       `json:"latency_p50_us"`
	LatencyP95US         uint64       `json:"latency_p95_us"`
	LatencyP99US         uint64       `json:"latency_p99_us"`
	LatencyP999US        uint64       `json:"latency_p999_us"`
	LatencyPerTransfer   LatencyStats `json:"latency_per_transfer"`
	LatencyPerBatch      LatencyStats `json:"latency_per_batch"`
	LatencyCommitted     LatencyStats `json:"latency_committed"`
	LatencyRejected      LatencyStats `json:"latency_rejected"`
	LatencyFailed        LatencyStats `json:"latency_failed"`
	BalanceVerified      bool         `json:"balance_verified"`
	ObservedBalanceSum   int64        `json:"observed_balance_sum"`
	ExpectedBalanceSum   int64        `json:"expected_balance_sum"`
	ObservedAccountCount int64        `json:"observed_account_count,omitempty"`
	ObservedMinBalance   int64        `json:"observed_min_balance"`
	FirstError           string       `json:"first_error,omitempty"`
}
