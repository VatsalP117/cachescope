package analysis

import (
	"fmt"
	"strings"

	"github.com/VatsalP117/cachescope/internal/cache"
	"github.com/VatsalP117/cachescope/internal/measurement"
)

// Warning represents a detected issue with caching or performance
type Warning struct {
	Level   string // "error", "warn", "info"
	Message string
	Fix     string // Actionable suggestion
}

// Report is the final assembled analysis for a URL
type Report struct {
	URL              string
	Results          []measurement.Result
	CacheHistory     []cache.CacheAnalysis // One per request
	Warnings         []Warning
	AvgTTFB          int // milliseconds
	AvgDNS           int
	AvgTCP           int
	AvgTLS           int
	CacheProgression string // e.g. "MISS → HIT → HIT"
}

// Build assembles the full report from raw measurement results
func Build(url string, results []measurement.Result) Report {
	report := Report{
		URL:     url,
		Results: results,
	}

	// Analyze cache for each request
	for _, r := range results {
		report.CacheHistory = append(report.CacheHistory, cache.Analyze(r))
	}

	// Calculate averages
	report.AvgTTFB = avgMs(results, func(r measurement.Result) int { return int(r.Timing.TTFB.Milliseconds()) })
	report.AvgDNS = avgMs(results, func(r measurement.Result) int { return int(r.Timing.DNSLookup.Milliseconds()) })
	report.AvgTCP = avgMs(results, func(r measurement.Result) int { return int(r.Timing.TCPConnect.Milliseconds()) })
	report.AvgTLS = avgMs(results, func(r measurement.Result) int { return int(r.Timing.TLSHandshake.Milliseconds()) })

	// Build cache progression string: "MISS → HIT → HIT"
	statuses := make([]string, 0, len(report.CacheHistory))
	for _, c := range report.CacheHistory {
		statuses = append(statuses, c.CDN.CacheStatus)
	}
	report.CacheProgression = strings.Join(statuses, " → ")

	// Generate warnings based on what we found
	report.Warnings = generateWarnings(report)

	return report
}

// generateWarnings is the "intelligence" layer.
// It looks at what we measured and explains WHY caching might be broken.
func generateWarnings(r Report) []Warning {
	var warnings []Warning

	if len(r.CacheHistory) == 0 {
		return warnings
	}

	first := r.CacheHistory[0]
	last := r.CacheHistory[len(r.CacheHistory)-1]

	// --- Warning: Set-Cookie is blocking CDN caching ---
	if first.HasSetCookie {
		warnings = append(warnings, Warning{
			Level:   "error",
			Message: "Response sets a cookie (Set-Cookie header detected)",
			Fix:     "CDNs refuse to cache responses with Set-Cookie to avoid leaking user data. Move session cookies to an API route, or configure your CDN to strip Set-Cookie on cacheable paths.",
		})
	}

	// --- Warning: Cache-Control says private ---
	if strings.Contains(strings.ToLower(first.CacheControl), "private") {
		warnings = append(warnings, Warning{
			Level:   "error",
			Message: fmt.Sprintf("Cache-Control: %s — marked private", first.CacheControl),
			Fix:     "Change to 'public, max-age=N' to allow CDN caching. Use 'private' only for authenticated, user-specific responses.",
		})
	}

	// --- Warning: Cache-Control says no-store ---
	if strings.Contains(strings.ToLower(first.CacheControl), "no-store") {
		warnings = append(warnings, Warning{
			Level:   "error",
			Message: fmt.Sprintf("Cache-Control: %s — caching completely disabled", first.CacheControl),
			Fix:     "Remove 'no-store' unless this response contains sensitive data that must never be stored anywhere.",
		})
	}

	// --- Warning: Missing Cache-Control header entirely ---
	if first.CacheControl == "" {
		warnings = append(warnings, Warning{
			Level:   "warn",
			Message: "No Cache-Control header found",
			Fix:     "Without Cache-Control, caching behavior is undefined and CDNs may not cache at all. Add 'Cache-Control: public, max-age=3600, stale-while-revalidate=86400'",
		})
	}

	// --- Warning: Vary: Cookie detected ---
	if strings.Contains(strings.ToLower(first.Vary), "cookie") {
		warnings = append(warnings, Warning{
			Level:   "error",
			Message: fmt.Sprintf("Vary: %s — cookie-based variation disables caching", first.Vary),
			Fix:     "Vary: Cookie means the CDN creates a separate cache entry per unique cookie. For public pages, remove Cookie from Vary. For auth-gated pages, use a different caching strategy.",
		})
	}

	// --- Warning: Vary: * detected ---
	if strings.TrimSpace(first.Vary) == "*" {
		warnings = append(warnings, Warning{
			Level:   "error",
			Message: "Vary: * — response can never be served from cache",
			Fix:     "Vary: * is the nuclear option that disables caching entirely. Replace with specific headers like Vary: Accept-Encoding.",
		})
	}

	// --- Warning: CDN is not caching (DYNAMIC/MISS on all requests) ---
	if last.CDN.Detected && (last.CDN.CacheStatus == "DYNAMIC" || last.CDN.CacheStatus == "MISS") && len(r.Results) > 1 {
		warnings = append(warnings, Warning{
			Level:   "warn",
			Message: fmt.Sprintf("CDN (%s) is not caching this response — status stayed %s", last.CDN.Name, last.CDN.CacheStatus),
			Fix:     "Check the above headers — one of them is likely preventing caching. DYNAMIC usually means the CDN decided not to cache based on headers.",
		})
	}

	// --- Info: High TTFB ---
	if r.AvgTTFB > 800 {
		warnings = append(warnings, Warning{
			Level:   "warn",
			Message: fmt.Sprintf("High TTFB: %dms average — users experience slow page loads", r.AvgTTFB),
			Fix:     "If TTFB is high and CDN is not caching, your server is processing every request. Fix caching, or optimize server-side processing.",
		})
	}

	// --- Info: TLS is a large chunk of TTFB ---
	if r.AvgTLS > 0 && r.AvgTTFB > 0 {
		tlsPercent := (r.AvgTLS * 100) / r.AvgTTFB
		if tlsPercent > 40 {
			warnings = append(warnings, Warning{
				Level:   "info",
				Message: fmt.Sprintf("TLS handshake is %d%% of TTFB (%dms of %dms)", tlsPercent, r.AvgTLS, r.AvgTTFB),
				Fix:     "High TLS overhead often indicates geographic distance from server. A CDN with edge presence near your users would eliminate this.",
			})
		}
	}

	return warnings
}

func avgMs(results []measurement.Result, fn func(measurement.Result) int) int {
	if len(results) == 0 {
		return 0
	}
	total := 0
	for _, r := range results {
		total += fn(r)
	}
	return total / len(results)
}
