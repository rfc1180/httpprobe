package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestPercentile(t *testing.T) {
	vals := []float64{10, 20, 30, 40, 50, 60, 70, 80, 90, 100}
	if got := percentile(vals, 50); got != 50 {
		t.Fatalf("p50 = %v, want 50", got)
	}
	if got := percentile(vals, 95); got != 100 {
		t.Fatalf("p95 = %v, want 100", got)
	}
}

func TestRunProbeAgainstLocalServer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	summary := runProbe(srv.URL, "GET", 6, 2, 5*time.Second)
	if summary.Success != 6 || summary.Errors != 0 {
		t.Fatalf("unexpected counts: success=%d errors=%d", summary.Success, summary.Errors)
	}
	if summary.P95Ms < summary.MinMs {
		t.Fatalf("p95 (%v) < min (%v)", summary.P95Ms, summary.MinMs)
	}
}
