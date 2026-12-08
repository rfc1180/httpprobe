# httpprobe

Zero-dependency Go CLI for concurrent HTTP/API latency profiling (DNS, TLS, TTFB, p50/p95/p99) and CI SLA gates.

## Features

- **Zero dependencies** — single Go binary using only the standard library (`net/http/httptrace`).
- **Real percentiles** — reports `min`, `p50`, `p95`, `p99`, `max`, and average TTFB.
- **CI SLA gate** — pass `--max-p95 250` to fail builds when tail latency regresses.
- **JSON output** — `--json` for dashboards, cron checks, and GitHub Actions.

## Quick Start

```bash
go install github.com/rfc1180/httpprobe@latest

# Run 20 probes with concurrency 4 and fail if p95 > 300ms
httpprobe -n 20 -c 4 --max-p95 300 https://api.x.ai/v1/models

# Machine-readable JSON output
httpprobe -n 10 --json https://example.com
```

## License

MIT
