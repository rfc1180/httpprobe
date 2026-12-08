package main

import (
	"crypto/tls"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptrace"
	"os"
	"sort"
	"sync"
	"time"
)

type Sample struct {
	StatusCode int     `json:"status_code"`
	DNSMs      float64 `json:"dns_ms"`
	TLSMs      float64 `json:"tls_ms"`
	TTFBMs     float64 `json:"ttfb_ms"`
	TotalMs    float64 `json:"total_ms"`
	Err        string  `json:"error,omitempty"`
}

type Summary struct {
	URL         string  `json:"url"`
	Requests    int     `json:"requests"`
	Concurrency int     `json:"concurrency"`
	Success     int     `json:"success"`
	Errors      int     `json:"errors"`
	MinMs       float64 `json:"min_ms"`
	P50Ms       float64 `json:"p50_ms"`
	P95Ms       float64 `json:"p95_ms"`
	P99Ms       float64 `json:"p99_ms"`
	MaxMs       float64 `json:"max_ms"`
	AvgTTFBMs   float64 `json:"avg_ttfb_ms"`
}

func probeOnce(client *http.Client, method, targetURL string) Sample {
	var dnsStart, tlsStart, reqStart time.Time
	var dnsDur, tlsDur, ttfbDur time.Duration

	req, err := http.NewRequest(method, targetURL, nil)
	if err != nil {
		return Sample{Err: err.Error()}
	}
	req.Header.Set("User-Agent", "httpprobe/0.1.0")

	trace := &httptrace.ClientTrace{
		DNSStart: func(_ httptrace.DNSStartInfo) { dnsStart = time.Now() },
		DNSDone: func(_ httptrace.DNSDoneInfo) {
			if !dnsStart.IsZero() {
				dnsDur = time.Since(dnsStart)
			}
		},
		TLSHandshakeStart: func() { tlsStart = time.Now() },
		TLSHandshakeDone: func(_ tls.ConnectionState, _ error) {
			if !tlsStart.IsZero() {
				tlsDur = time.Since(tlsStart)
			}
		},
		GotFirstResponseByte: func() {
			ttfbDur = time.Since(reqStart)
		},
	}

	req = req.WithContext(httptrace.WithClientTrace(req.Context(), trace))
	reqStart = time.Now()
	resp, err := client.Do(req)
	if err != nil {
		return Sample{TotalMs: ms(time.Since(reqStart)), Err: err.Error()}
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	totalDur := time.Since(reqStart)

	return Sample{
		StatusCode: resp.StatusCode,
		DNSMs:      ms(dnsDur),
		TLSMs:      ms(tlsDur),
		TTFBMs:     ms(ttfbDur),
		TotalMs:    ms(totalDur),
	}
}

func ms(d time.Duration) float64 {
	return math.Round(float64(d.Microseconds())/10.0) / 100.0
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(math.Ceil((p/100.0)*float64(len(sorted)))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

func summarize(targetURL string, total, concurrency int, samples []Sample) Summary {
	s := Summary{URL: targetURL, Requests: total, Concurrency: concurrency}
	totals := make([]float64, 0, len(samples))
	var ttfbSum float64

	for _, sm := range samples {
		if sm.Err != "" || sm.StatusCode >= 500 || sm.StatusCode == 0 {
			s.Errors++
			continue
		}
		s.Success++
		totals = append(totals, sm.TotalMs)
		ttfbSum += sm.TTFBMs
	}

	sort.Float64s(totals)
	if len(totals) > 0 {
		s.MinMs = totals[0]
		s.P50Ms = percentile(totals, 50)
		s.P95Ms = percentile(totals, 95)
		s.P99Ms = percentile(totals, 99)
		s.MaxMs = totals[len(totals)-1]
		s.AvgTTFBMs = math.Round((ttfbSum/float64(len(totals)))*100) / 100
	}
	return s
}

func runProbe(targetURL, method string, count, concurrency int, timeout time.Duration) Summary {
	if concurrency < 1 {
		concurrency = 1
	}
	if count < 1 {
		count = 1
	}
	if concurrency > count {
		concurrency = count
	}

	client := &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			DisableKeepAlives: true,
		},
	}

	jobs := make(chan int, count)
	for i := 0; i < count; i++ {
		jobs <- i
	}
	close(jobs)

	samples := make([]Sample, count)
	var wg sync.WaitGroup
	for w := 0; w < concurrency; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobs {
				samples[idx] = probeOnce(client, method, targetURL)
			}
		}()
	}
	wg.Wait()
	return summarize(targetURL, count, concurrency, samples)
}

func main() {
	method := flag.String("method", "GET", "HTTP method")
	count := flag.Int("n", 10, "Number of requests")
	concurrency := flag.Int("c", 2, "Concurrency level")
	timeout := flag.Duration("timeout", 10*time.Second, "Per-request timeout")
	maxP95 := flag.Float64("max-p95", 0, "Fail with exit code 1 if p95 latency (ms) exceeds this threshold")
	asJSON := flag.Bool("json", false, "Output JSON")
	flag.Parse()

	if flag.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "Usage: httpprobe [flags] <url>")
		flag.PrintDefaults()
		os.Exit(2)
	}

	targetURL := flag.Arg(0)
	summary := runProbe(targetURL, *method, *count, *concurrency, *timeout)

	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(summary)
	} else {
		fmt.Printf("httpprobe %s (%d reqs, concurrency %d)\n", summary.URL, summary.Requests, summary.Concurrency)
		fmt.Printf("  success: %d/%d  errors: %d\n", summary.Success, summary.Requests, summary.Errors)
		fmt.Printf("  latency: min=%.2fms  p50=%.2fms  p95=%.2fms  p99=%.2fms  max=%.2fms\n",
			summary.MinMs, summary.P50Ms, summary.P95Ms, summary.P99Ms, summary.MaxMs)
		fmt.Printf("  avg TTFB: %.2fms\n", summary.AvgTTFBMs)
	}

	if summary.Errors > 0 || (*maxP95 > 0 && summary.P95Ms > *maxP95) {
		os.Exit(1)
	}
}
