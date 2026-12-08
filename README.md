# httpprobe

[![CI](https://github.com/rfc1180/httpprobe/actions/workflows/ci.yml/badge.svg)](https://github.com/rfc1180/httpprobe/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Zero-dependency Go CLI for concurrent HTTP/API latency profiling (DNS, TLS, TTFB, p50/p95/p99) and CI SLA gates.

```text
$ httpprobe -n 20 -c 4 --max-p95 300 https://example.com
Target:   https://example.com (20 requests, concurrency 4)
Status:   200 OK (20/20 succeeded, 0 errors)
Latency:  min=41ms  p50=58ms  p95=94ms  p99=112ms  max=118ms  avg_ttfb=52ms
SLA Gate: PASS (p95 94ms <= 300ms)
```

## Features

- **Zero dependencies** — single Go binary using only the standard library (`net/http/httptrace`).
- **Real percentiles** — reports `min`, `p50`, `p95`, `p99`, `max`, and average TTFB.
- **CI SLA gate** — pass `--max-p95 250` to fail builds when tail latency regresses.
- **JSON output** — `--json` for dashboards, cron checks, and GitHub Actions.

## Install

Download a prebuilt binary for macOS or Linux from [GitHub Releases](https://github.com/rfc1180/httpprobe/releases/latest), or install with Go:

```bash
# Homebrew (macOS / Linux)
brew install rfc1180/tap/httpprobe

# Or Go
go install github.com/rfc1180/httpprobe@latest
```

## Quick Start

```bash
# Run 20 probes with concurrency 4 and fail if p95 > 300ms
httpprobe -n 20 -c 4 --max-p95 300 https://api.x.ai/v1/models

# Machine-readable JSON output
httpprobe -n 10 --json https://example.com
```

## Related

- [certwatch](https://github.com/rfc1180/certwatch) — bulk TLS/SSL certificate & expiry monitor
- [hookbox](https://github.com/rfc1180/hookbox) — local webhook catcher, inspector & replayer

## License

MIT
