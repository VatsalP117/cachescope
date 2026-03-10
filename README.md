# CacheScope

A CLI tool that automatically analyzes web performance and caching behavior so developers can understand and debug CDN and latency issues quickly.

## Install

```bash
# Clone the repo
git clone https://github.com/VatsalP117/cachescope
cd cachescope

# Install dependencies
go mod tidy

# Build and install to PATH
go install .

# Or just build locally
go build -o cachescope .
```

**Requirements:** Go 1.21+, `curl` (pre-installed on macOS)

## Usage

### Analyze a single URL
```bash
cachescope analyze https://example.com

# Send more requests for better cache pattern detection
cachescope analyze https://example.com --requests 5
```

### Compare two URLs (local vs prod, old vs new)
```bash
cachescope compare http://localhost:3000 https://myprod.com
```

## Example Output

```
  URL: https://example.com

  Timing Breakdown (averages)
  ────────────────────────────────────────
  DNS Lookup:            4ms ░░░░░░░░░░░░░░░░░░░░
  TCP Connect:          70ms █░░░░░░░░░░░░░░░░░░░
  TLS Handshake:       120ms ██░░░░░░░░░░░░░░░░░░
  TTFB:                494ms █████████░░░░░░░░░░░

  CDN & Cache
  ────────────────────────────────────────
  CDN:                   Cloudflare
  Cache Progression:     MISS → HIT → HIT
  Edge Cacheable:        Yes
  Cache-Control:         public, max-age=3600

  Warnings & Recommendations
  ────────────────────────────────────────
  ℹ TLS handshake is 24% of TTFB (120ms of 494ms)
    High TLS overhead often indicates geographic distance from server.
```

## What CacheScope Detects

| CDN           | Header Used          |
|---------------|----------------------|
| Cloudflare    | `cf-cache-status`    |
| Vercel        | `x-vercel-cache`     |
| AWS CloudFront| `x-cache`            |
| Fastly        | `x-cache` + `x-served-by` |

## Project Structure

```
cachescope/
├── main.go                      # Entry point
├── cmd/
│   ├── root.go                  # CLI root (Cobra)
│   ├── analyze.go               # `analyze` subcommand
│   └── compare.go               # `compare` subcommand
├── internal/
│   ├── measurement/
│   │   └── curl.go              # Executes curl, parses timing
│   ├── cache/
│   │   └── detect.go            # CDN & header detection
│   └── analysis/
│       └── warnings.go          # Intelligent warnings engine
└── output/
    └── printer.go               # Colored terminal output
```
