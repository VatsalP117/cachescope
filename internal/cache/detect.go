package cache

import (
	"strings"

	"github.com/VatsalP117/cachescope/internal/measurement"
)

// CDNInfo describes which CDN we detected and what the cache did
type CDNInfo struct {
	Name        string // "Cloudflare", "Vercel", "AWS CloudFront", etc.
	CacheStatus string // "HIT", "MISS", "DYNAMIC", "BYPASS", "UNKNOWN"
	Detected    bool
}

// CacheAnalysis is the full picture of caching for one request
type CacheAnalysis struct {
	CDN             CDNInfo
	CacheControl    string            // Raw Cache-Control header value
	Vary            string            // Raw Vary header value
	HasSetCookie    bool              // Whether response sets cookies (blocks CDN caching)
	IsEdgeCacheable bool              // Our verdict: can a CDN cache this?
	AppCacheHeaders map[string]string // Framework-specific cache headers (Next.js, etc.)
}

// Analyze takes a single request result and extracts all cache intelligence
func Analyze(result measurement.Result) CacheAnalysis {
	h := result.Headers

	analysis := CacheAnalysis{
		AppCacheHeaders: make(map[string]string),
	}

	// --- Detect CDN and its cache status ---
	// Each CDN uses different header names to report cache behavior.
	// We check them in order of specificity.

	// Cloudflare: uses "cf-cache-status" header
	// Values: HIT, MISS, DYNAMIC, BYPASS, EXPIRED, STALE, REVALIDATED
	if status, ok := h["cf-cache-status"]; ok {
		analysis.CDN = CDNInfo{
			Name:        "Cloudflare",
			CacheStatus: strings.ToUpper(status),
			Detected:    true,
		}
	}

	// Vercel: uses "x-vercel-cache" header
	// Values: HIT, MISS, BYPASS, STALE
	if status, ok := h["x-vercel-cache"]; ok {
		analysis.CDN = CDNInfo{
			Name:        "Vercel Edge Network",
			CacheStatus: strings.ToUpper(status),
			Detected:    true,
		}
	}

	// AWS CloudFront: uses "x-cache" header
	// Values: "Hit from cloudfront", "Miss from cloudfront"
	if status, ok := h["x-cache"]; ok {
		cacheStatus := "MISS"
		if strings.Contains(strings.ToLower(status), "hit") {
			cacheStatus = "HIT"
		}
		analysis.CDN = CDNInfo{
			Name:        "AWS CloudFront",
			CacheStatus: cacheStatus,
			Detected:    true,
		}
	}

	// Fastly: uses "x-cache" and "x-served-by" headers
	if _, ok := h["x-served-by"]; ok {
		if status, ok := h["x-cache"]; ok {
			analysis.CDN = CDNInfo{
				Name:        "Fastly",
				CacheStatus: strings.ToUpper(strings.Split(status, " ")[0]),
				Detected:    true,
			}
		}
	}

	// If no CDN detected, mark as unknown
	if !analysis.CDN.Detected {
		analysis.CDN = CDNInfo{
			Name:        "Unknown / No CDN",
			CacheStatus: "UNKNOWN",
			Detected:    false,
		}
	}

	// --- Extract Cache-Control header ---
	// Cache-Control is the primary mechanism for controlling caching behavior.
	// It can appear in both request and response headers.
	// Example values: "public, max-age=3600", "private", "no-store"
	if cc, ok := h["cache-control"]; ok {
		analysis.CacheControl = cc
	}

	// --- Extract Vary header ---
	// Vary tells caches: "Only reuse this response if these request headers match."
	// Vary: Cookie means: each unique set of cookies = different cache entry.
	// Vary: Accept-Encoding is normal (gzip vs brotli).
	// Vary: * means: never cache this.
	if vary, ok := h["vary"]; ok {
		analysis.Vary = vary
	}

	// --- Detect Set-Cookie ---
	// If a response sets a cookie, most CDNs will NOT cache it by default.
	// Because caching a Set-Cookie response could leak user-specific data.
	if _, ok := h["set-cookie"]; ok {
		analysis.HasSetCookie = true
	}

	// --- Framework-specific cache headers ---
	// Next.js adds "x-nextjs-cache" to show its internal cache behavior
	if v, ok := h["x-nextjs-cache"]; ok {
		analysis.AppCacheHeaders["Next.js Cache"] = strings.ToUpper(v)
	}

	// Next.js also uses x-cache for some versions
	if v, ok := h["x-cache"]; ok && !analysis.CDN.Detected {
		analysis.AppCacheHeaders["App Cache"] = v
	}

	// --- Determine edge cacheability ---
	// A response is edge-cacheable if ALL of these are true:
	// 1. Cache-Control doesn't say private or no-store
	// 2. No Set-Cookie header
	// 3. Vary doesn't include Cookie or *
	cc := strings.ToLower(analysis.CacheControl)
	vary := strings.ToLower(analysis.Vary)

	isPrivate := strings.Contains(cc, "private")
	isNoStore := strings.Contains(cc, "no-store")
	varyHasCookie := strings.Contains(vary, "cookie")
	varyIsWildcard := strings.TrimSpace(vary) == "*"

	analysis.IsEdgeCacheable = !isPrivate && !isNoStore && !analysis.HasSetCookie && !varyHasCookie && !varyIsWildcard

	return analysis
}
