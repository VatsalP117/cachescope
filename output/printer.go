package output

import (
	"fmt"
	"strings"

	"github.com/VatsalP117/cachescope/internal/analysis"
	"github.com/fatih/color"
)

var (
	bold   = color.New(color.Bold)
	green  = color.New(color.FgGreen, color.Bold)
	yellow = color.New(color.FgYellow, color.Bold)
	red    = color.New(color.FgRed, color.Bold)
	cyan   = color.New(color.FgCyan)
	dimmed = color.New(color.Faint)
)

// PrintReport renders the final analysis report to stdout
func PrintReport(report analysis.Report) {
	fmt.Println()
	fmt.Printf("  %s\n", bold.Sprint("URL: "+report.URL))
	fmt.Println()

	printSection("Timing Breakdown (averages)")
	printTimingRow("DNS Lookup", report.AvgDNS)
	printTimingRow("TCP Connect", report.AvgTCP)
	printTimingRow("TLS Handshake", report.AvgTLS)
	printTimingRow("TTFB", report.AvgTTFB)
	fmt.Println()

	if len(report.CacheHistory) > 0 {
		first := report.CacheHistory[0]
		printSection("CDN & Cache")

		cdnName := first.CDN.Name
		if !first.CDN.Detected {
			cdnName = dimmed.Sprint("Not detected")
		}
		fmt.Printf("  %-22s %s\n", "CDN:", cdnName)
		fmt.Printf("  %-22s %s\n", "Cache Progression:", colorCacheStatus(report.CacheProgression))
		fmt.Printf("  %-22s %s\n", "Edge Cacheable:", colorBool(first.IsEdgeCacheable))

		if first.CacheControl != "" {
			fmt.Printf("  %-22s %s\n", "Cache-Control:", dimmed.Sprint(first.CacheControl))
		}
		if first.Vary != "" {
			fmt.Printf("  %-22s %s\n", "Vary:", dimmed.Sprint(first.Vary))
		}

		for k, v := range first.AppCacheHeaders {
			fmt.Printf("  %-22s %s\n", k+":", colorCacheStatus(v))
		}
	}
	fmt.Println()

	if len(report.Results) > 1 {
		printSection("Request-by-Request")
		fmt.Printf("  %-8s %-10s %-12s %-12s\n", "Req", "Status", "TTFB", "Cache")
		fmt.Printf("  %s\n", dimmed.Sprint(strings.Repeat("─", 46)))
		for i, r := range report.Results {
			var cacheStatus string
			if i < len(report.CacheHistory) {
				cacheStatus = report.CacheHistory[i].CDN.CacheStatus
			}
			fmt.Printf("  %-8s %-10d %-12s %s\n",
				fmt.Sprintf("#%d", r.RequestNum),
				r.StatusCode,
				fmt.Sprintf("%dms", r.Timing.TTFB.Milliseconds()),
				colorCacheStatus(cacheStatus),
			)
		}
		fmt.Println()
	}

	if len(report.Warnings) > 0 {
		printSection("Warnings & Recommendations")
		for _, w := range report.Warnings {
			var icon string
			switch w.Level {
			case "error":
				icon = red.Sprint("✗")
			case "warn":
				icon = yellow.Sprint("⚠")
			case "info":
				icon = cyan.Sprint("ℹ")
			}
			fmt.Printf("  %s %s\n", icon, w.Message)
			if w.Fix != "" {
				fmt.Printf("    %s\n\n", dimmed.Sprint(wordWrap(w.Fix, 70, "    ")))
			}
		}
	} else {
		green.Println("  ✓ No issues detected — caching looks healthy!")
		fmt.Println()
	}
}

func PrintCompareReport(labelA, labelB string, reportA, reportB analysis.Report) {
	fmt.Println()
	bold.Println("  Performance Comparison")
	fmt.Println()
	fmt.Printf("  %-24s %-16s %-16s %s\n", "Metric", labelA, labelB, "Difference")
	dimmed.Printf("  %s\n", strings.Repeat("─", 68))

	printCompareRow("TTFB", reportA.AvgTTFB, reportB.AvgTTFB)
	printCompareRow("DNS", reportA.AvgDNS, reportB.AvgDNS)
	printCompareRow("TCP", reportA.AvgTCP, reportB.AvgTCP)
	printCompareRow("TLS", reportA.AvgTLS, reportB.AvgTLS)
	fmt.Println()

	if len(reportA.CacheHistory) > 0 && len(reportB.CacheHistory) > 0 {
		bold.Println("  Cache Status")
		fmt.Printf("  %-24s %s\n", labelA, colorCacheStatus(reportA.CacheProgression))
		fmt.Printf("  %-24s %s\n", labelB, colorCacheStatus(reportB.CacheProgression))
		fmt.Println()
	}
}

func printSection(title string) {
	bold.Printf("  %s\n", title)
	dimmed.Printf("  %s\n", strings.Repeat("─", 40))
}

func printTimingRow(label string, ms int) {
	bar := makeBar(ms, 1000, 20)
	col := timingColor(ms)
	fmt.Printf("  %-22s %s %s\n", label+":", col.Sprintf("%4dms", ms), dimmed.Sprint(bar))
}

func printCompareRow(label string, a, b int) {
	diff := b - a
	diffStr := fmt.Sprintf("%+dms", diff)
	var diffColored string
	if diff > 100 {
		diffColored = red.Sprint(diffStr + " slower")
	} else if diff < -100 {
		diffColored = green.Sprint(diffStr + " faster")
	} else {
		diffColored = dimmed.Sprint("similar")
	}
	fmt.Printf("  %-24s %-16s %-16s %s\n", label, fmt.Sprintf("%dms", a), fmt.Sprintf("%dms", b), diffColored)
}

func colorCacheStatus(status string) string {
	switch strings.ToUpper(status) {
	case "HIT":
		return green.Sprint(status)
	case "MISS":
		return yellow.Sprint(status)
	case "DYNAMIC", "BYPASS":
		return red.Sprint(status)
	default:
		return dimmed.Sprint(status)
	}
}

func colorBool(b bool) string {
	if b {
		return green.Sprint("Yes")
	}
	return red.Sprint("No")
}

func timingColor(ms int) *color.Color {
	if ms < 100 {
		return green
	} else if ms < 500 {
		return yellow
	}
	return red
}

func makeBar(val, max, width int) string {
	if max == 0 {
		return ""
	}
	filled := (val * width) / max
	if filled > width {
		filled = width
	}
	return strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
}

func wordWrap(text string, width int, indent string) string {
	words := strings.Fields(text)
	var lines []string
	line := ""
	for _, w := range words {
		if len(line)+len(w)+1 > width && line != "" {
			lines = append(lines, line)
			line = w
		} else {
			if line == "" {
				line = w
			} else {
				line += " " + w
			}
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n"+indent)
}
