package main

import (
	"fmt"
	"testing"
)

func TestParsePGErrorAndIsConflict40001(t *testing.T) {
	body := []byte("SERROR\x00C40001\x00Mcould not serialize access due to concurrent update\x00\x00")
	pe := parsePGError(body)
	if pe.Code != "40001" {
		t.Fatalf("expected code 40001, got %q", pe.Code)
	}
	if !isConflict40001(pe) {
		t.Fatalf("expected isConflict40001=true for %v", pe)
	}

	wrapped := fmt.Errorf("tx aborted: %w", pe)
	if !isConflict40001(wrapped) {
		t.Fatalf("expected isConflict40001=true for wrapped error %v", wrapped)
	}

	other := parsePGError([]byte("SERROR\x00C23505\x00Mduplicate key 40001\x00\x00"))
	if isConflict40001(other) {
		t.Fatalf("expected isConflict40001=false when SQLSTATE is %q", other.Code)
	}

	fallback := fmt.Errorf("pg error: serialization failure in commit")
	if !isConflict40001(fallback) {
		t.Fatalf("expected fallback text match for %v", fallback)
	}
}

func TestComputeLatencyStats(t *testing.T) {
	empty := computeLatencyStats(nil)
	if empty.Count != 0 || empty.P50US != 0 {
		t.Fatalf("expected zero stats for empty slice, got %+v", empty)
	}

	samples := []uint64{1000, 100, 500, 200, 900, 300, 400, 800, 700, 600}
	st := computeLatencyStats(samples)
	if st.Count != 10 || st.P50US != 500 || st.P95US != 1000 || st.P99US != 1000 || st.P999US != 1000 {
		t.Fatalf("unexpected stats: %+v", st)
	}
}
