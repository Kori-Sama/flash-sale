package main

import "testing"

func TestParseAcquireResult(t *testing.T) {
	queued, reason := parseAcquireResult([]any{int64(1), "QUEUED"})
	if !queued || reason != "QUEUED" {
		t.Fatalf("unexpected result: queued=%v reason=%s", queued, reason)
	}
	rejected, reason := parseAcquireResult([]any{int64(0), "SOLD_OUT"})
	if rejected || reason != "SOLD_OUT" {
		t.Fatalf("unexpected result: queued=%v reason=%s", rejected, reason)
	}
}

