package measurement

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// Timing holds the breakdown of every network phase for a single HTTP request.
// These map directly to what curl measures under the hood.
type Timing struct {
	DNSLookup    time.Duration // How long DNS resolution took
	TCPConnect   time.Duration // Time to complete the TCP 3-way handshake
	TLSHandshake time.Duration // Time to negotiate TLS (0 if HTTP)
	ServerTime   time.Duration // Time the server spent processing (TTFB - network)
	TTFB         time.Duration // Time To First Byte — the key performance metric
	TotalTime    time.Duration // Full request including download
}

// Result is one complete request: its timing + all response headers
type Result struct {
	Timing      Timing
	Headers     map[string]string
	StatusCode  int
	RequestNum  int
	URL         string
	Error       error
}

// curlTimeFormat is the format string we pass to curl's -w flag.
// curl will substitute real values and print them line by line.
// We parse this output to build a Timing struct.
const curlTimeFormat = `
dns:%{time_namelookup}
tcp:%{time_connect}
tls:%{time_appconnect}
pretransfer:%{time_pretransfer}
ttfb:%{time_starttransfer}
total:%{time_total}
http_code:%{http_code}
`

// Run executes a single curl request to the given URL and returns a Result.
// -s         = silent (no progress bar)
// -I         = HEAD request (headers only, no body — faster)
// -L         = follow redirects
// -w         = write-out format (our timing format above)
// -D -       = dump headers to stdout
// --max-time = timeout after 15 seconds
func Run(url string, requestNum int) Result {
	args := []string{
		"-s",
		"-L",
		"-w", curlTimeFormat,
		"-D", "-",
		"--max-time", "15",
		url,
	}

	cmd := exec.Command("curl", args...)
	output, err := cmd.Output()
	if err != nil {
		return Result{URL: url, RequestNum: requestNum, Error: fmt.Errorf("curl failed: %w", err)}
	}

	return parseOutput(string(output), url, requestNum)
}

// RunMultiple fires off N sequential requests and returns all results.
// Sequential (not concurrent) so we can observe cache warm-up behavior:
// Request 1 = MISS, Request 2 = HIT is the pattern we want to detect.
func RunMultiple(url string, count int) []Result {
	results := make([]Result, 0, count)
	for i := 1; i <= count; i++ {
		results = append(results, Run(url, i))
	}
	return results
}

// parseOutput splits curl's combined header+timing output into structured data.
// curl with -D - prints headers first, then our timing block.
func parseOutput(raw string, url string, requestNum int) Result {
	result := Result{
		URL:        url,
		RequestNum: requestNum,
		Headers:    make(map[string]string),
	}

	lines := strings.Split(raw, "\n")

	// We use a simple state machine: first we're in "headers" mode,
	// then we switch to "timing" mode when we see our custom prefix.
	inHeaders := true

	// curl can follow redirects — skip intermediate response headers.
	// We only want the FINAL response headers.
	var headerLines []string
	var timingLines []string

	for _, line := range lines {
		line = strings.TrimRight(line, "\r")

		if strings.HasPrefix(line, "dns:") ||
			strings.HasPrefix(line, "tcp:") ||
			strings.HasPrefix(line, "tls:") ||
			strings.HasPrefix(line, "ttfb:") ||
			strings.HasPrefix(line, "total:") ||
			strings.HasPrefix(line, "pretransfer:") ||
			strings.HasPrefix(line, "http_code:") {
			inHeaders = false
			timingLines = append(timingLines, line)
			continue
		}

		if inHeaders {
			// When curl follows a redirect, we get multiple HTTP response blocks.
			// Reset headers when we see a new HTTP/x.x status line.
			if strings.HasPrefix(line, "HTTP/") {
				headerLines = []string{line}
			} else {
				headerLines = append(headerLines, line)
			}
		}
	}

	// Parse response headers into our map
	for _, line := range headerLines {
		if strings.HasPrefix(line, "HTTP/") {
			// e.g. "HTTP/2 200" → status code 200
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				code, err := strconv.Atoi(parts[1])
				if err == nil {
					result.StatusCode = code
				}
			}
			continue
		}

		// Normal header: "Content-Type: text/html"
		if idx := strings.Index(line, ":"); idx != -1 {
			key := strings.TrimSpace(strings.ToLower(line[:idx]))
			val := strings.TrimSpace(line[idx+1:])
			result.Headers[key] = val
		}
	}

	// Parse timing values
	// curl returns times in seconds as floats, e.g. "0.045123"
	// We convert to milliseconds for human readability.
	timingMap := make(map[string]float64)
	for _, line := range timingLines {
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
		if err != nil {
			continue
		}
		timingMap[key] = val
	}

	toMs := func(seconds float64) time.Duration {
		return time.Duration(seconds*1000) * time.Millisecond
	}

	// curl reports cumulative times from request start.
	// We calculate deltas to get each phase's individual duration.
	dns := timingMap["dns"]
	tcp := timingMap["tcp"]
	tls := timingMap["tls"]
	pretransfer := timingMap["pretransfer"]
	ttfb := timingMap["ttfb"]
	total := timingMap["total"]

	result.Timing = Timing{
		DNSLookup:    toMs(dns),
		TCPConnect:   toMs(tcp - dns),                // TCP phase starts after DNS
		TLSHandshake: toMs(tls - tcp),                // TLS phase starts after TCP
		ServerTime:   toMs(ttfb - pretransfer),       // Server processing = TTFB minus network setup
		TTFB:         toMs(ttfb),
		TotalTime:    toMs(total),
	}

	// Parse http_code from timing block (more reliable than from headers)
	if code, ok := timingMap["http_code"]; ok && result.StatusCode == 0 {
		result.StatusCode = int(code)
	}

	return result
}
