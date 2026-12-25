package httpapi

import (
	"fmt"
	"html"
	"math"
	"strings"

	"lyra/internal/catalog"
)

// renderTrendSVG returns a small server-generated SVG from real stats_daily
// snapshots. No rows => empty string; the client must show "暂无趋势数据".
//
// The SVG intentionally has no hard-coded fill/stroke colors (except none) and
// uses semantic classes (lyra-trend-*) so the profile/CSS can theme it. Left
// axis is 0-100% coverage; right axis is daily scraped-track count bars.
func renderTrendSVG(days []catalog.StatDaily) string {
	if len(days) == 0 {
		return ""
	}
	const w, h = 760, 230
	const left, icon, top, plotW, plotH, right = 48.0, 120.0, 42.0, 568.0, 142.0, 48.0
	n := len(days)
	xAt := func(i int) float64 {
		if n == 1 {
			return icon + plotW/2
		}
		return icon + float64(i)*plotW/float64(n-1)
	}
	yLeft := func(v float64) float64 {
		if v < 0 {
			v = 0
		}
		if v > 100 {
			v = 100
		}
		return top + plotH - v/100*plotH
	}
	type series struct {
		key, label, class string
	}
	cov := []series{
		{"tag_percent", "标签覆盖", "lyra-trend-tag"},
		{"cover_percent", "封面覆盖", "lyra-trend-cover"},
		{"lyrics_percent", "歌词覆盖", "lyra-trend-lyrics"},
	}
	maxScrape := 1.0
	for _, d := range days {
		if v, ok := dayNum(d, "scraped_tracks"); ok && v > maxScrape {
			maxScrape = v
		}
	}
	yRight := func(v float64) float64 {
		if v < 0 {
			v = 0
		}
		return top + plotH - math.Min(1, v/maxScrape)*plotH
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" role="img" aria-label="最近 %d 天覆盖趋势与每日刮削条数">`, w, h, n)
	// Grid and left axis (0..100%).
	for i := 0; i <= 4; i++ {
		y := top + float64(i)*plotH/4
		fmt.Fprintf(&b, `<line class="lyra-trend-grid" x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="currentColor" stroke-opacity="0.16" stroke-width="1"/>`, icon, y, icon+plotW, y)
		fmt.Fprintf(&b, `<text class="lyra-trend-label" x="%.1f" y="%.1f" font-size="12" fill="currentColor" text-anchor="end">%.0f%%</text>`, icon-8, y+4, 100-float64(i)*25)
	}
	fmt.Fprintf(&b, `<text class="lyra-trend-axis-title" x="%.1f" y="%.1f" font-size="12" fill="currentColor" text-anchor="start">覆盖率</text>`, 4.0, top-10)
	// Right axis (daily scrape counts).
	for i := 0; i <= 4; i++ {
		v := maxScrape * float64(4-i) / 4
		y := top + float64(i)*plotH/4
		fmt.Fprintf(&b, `<text class="lyra-trend-label" x="%.1f" y="%.1f" font-size="12" fill="currentColor" text-anchor="start">%.0f</text>`, icon+plotW+8, y+4, v)
	}
	fmt.Fprintf(&b, `<text class="lyra-trend-axis-title" x="%.1f" y="%.1f" font-size="12" fill="currentColor" text-anchor="end">每日刮削</text>`, float64(w-4), top-10)
	// Bars first, so coverage lines stay readable on top.
	if n > 0 {
		step := plotW / float64(n)
		barW := math.Max(2, math.Min(14, step*0.55))
		for i, d := range days {
			v, ok := dayNum(d, "scraped_tracks")
			if !ok || v <= 0 {
				continue
			}
			x := xAt(i) - barW/2
			y := yRight(v)
			fmt.Fprintf(&b, `<rect class="lyra-trend-bar" x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="currentColor" fill-opacity="0.28"/>`, x, y, barW, top+plotH-y)
		}
	}
	// Coverage lines.
	for _, s := range cov {
		var pts []string
		for i, d := range days {
			v, ok := dayPercent(d, s.key)
			if !ok {
				continue
			}
			pts = append(pts, fmt.Sprintf("%.1f,%.1f", xAt(i), yLeft(v)))
		}
		if len(pts) > 0 {
			fmt.Fprintf(&b, `<polyline class="%s" fill="none" stroke="currentColor" stroke-width="2.4" points="%s"/>`, s.class, strings.Join(pts, " "))
		}
	}
	// Date labels (avoid crowding): first, last and every ~5th day.
	for i, d := range days {
		if i == 0 || i == n-1 || i%5 == 0 {
			fmt.Fprintf(&b, `<text class="lyra-trend-label" x="%.1f" y="%.1f" font-size="12" fill="currentColor" text-anchor="middle">%s</text>`, xAt(i), top+plotH+18, html.EscapeString(shortDay(d.Day)))
		}
	}
	// Legend: three coverage series plus daily bars.
	lx := 8.0
	legend := []struct{ label, class string }{
		{"标签覆盖", "lyra-trend-tag"}, {"封面覆盖", "lyra-trend-cover"},
		{"歌词覆盖", "lyra-trend-lyrics"}, {"每日刮削", "lyra-trend-bar"},
	}
	for _, lg := range legend {
		fmt.Fprintf(&b, `<line class="%s" x1="%.1f" y1="18" x2="%.1f" y2="18" stroke="currentColor" stroke-width="3"/>`, lg.class, lx, lx+18)
		fmt.Fprintf(&b, `<text class="lyra-trend-label" x="%.1f" y="22" font-size="12" fill="currentColor">%s</text>`, lx+24, lg.label)
		lx += 146
	}
	b.WriteString(`</svg>`)
	return b.String()
}

func dayNum(d catalog.StatDaily, key string) (float64, bool) {
	if d.Data == nil {
		return 0, false
	}
	v, ok := d.Data[key]
	if !ok {
		return 0, false
	}
	switch x := v.(type) {
	case float64:
		return x, true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	}
	return 0, false
}

// dayPercent accepts the saved percentage fields and, for tag_percent, the
// average of the per-field coverage map. It never invents a value for a
// missing key.
func dayPercent(d catalog.StatDaily, key string) (float64, bool) {
	if key != "tag_percent" {
		return dayNum(d, key)
	}
	raw, ok := d.Data["tag_percent"]
	if !ok {
		return 0, false
	}
	m, ok := raw.(map[string]any)
	if !ok || len(m) == 0 {
		return 0, false
	}
	sum, count := 0.0, 0.0
	for _, v := range m {
		switch x := v.(type) {
		case float64:
			sum += x
			count++
		case int:
			sum += float64(x)
			count++
		case int64:
			sum += float64(x)
			count++
		}
	}
	if count == 0 {
		return 0, false
	}
	return sum / count, true
}

func shortDay(day string) string {
	if len(day) >= 10 {
		return day[5:10]
	}
	return day
}
