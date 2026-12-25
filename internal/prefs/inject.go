package prefs

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"strings"

	"lyra/internal/catalog"
)

// ThemeBootstrap is the stable early-paint output. CSS is generated only from
// validated colours/numbers/enums and the server background registry.
type ThemeBootstrap struct {
	CSS           string
	HTMLAttrs     map[string]string
	BootJSON      string
	BootScriptTag string
	StyleTag      string
}

func BuildThemeBootstrap(d Data, profileID int64, backgroundAsset *catalog.ProfileAsset) ThemeBootstrap {
	css := themeCSS(d.Theme, profileID, backgroundAsset)
	boot := struct {
		ProfileID     int64 `json:"profile_id"`
		SchemaVersion int   `json:"schema_version"`
		Theme         Theme `json:"theme"`
	}{profileID, 1, d.Theme}
	b, _ := json.Marshal(boot)
	// Go's encoder HTML-escapes <, >, & by default. Keep the guarantee
	// explicit so a future json.Encoder option cannot reintroduce </script>.
	js := strings.ReplaceAll(string(b), "<", `\u003c`)
	js = strings.ReplaceAll(js, ">", `\u003e`)
	js = strings.ReplaceAll(js, "&", `\u0026`)
	bigscreen := "false"
	if d.Theme.Preset == "bigscreen" {
		bigscreen = "true"
	}
	attrs := map[string]string{
		"data-theme":         resolvedThemeAttr(d.Theme),
		"data-theme-mode":    d.Theme.Mode,
		"data-density":       d.Theme.Density,
		"data-radius":        d.Theme.Radius,
		"data-profile-id":    fmt.Sprintf("%d", profileID),
		"data-bigscreen":     bigscreen,
		"data-bg-kind":       d.Theme.Background.Type,
		"data-bg-mode":       resolvedThemeAttr(d.Theme),
		"data-glass-targets": strings.Join(d.Theme.Glass.Targets, " "),
	}
	return ThemeBootstrap{CSS: css, HTMLAttrs: attrs, BootJSON: js}
}

func resolvedThemeAttr(t Theme) string {
	if t.Mode == "dark" {
		return "dark"
	}
	return "light"
}

func themeCSS(t Theme, profileID int64, backgroundAsset *catalog.ProfileAsset) string {
	lightBG := backgroundCSS(t, "light", profileID, backgroundAsset)
	darkBG := backgroundCSS(t, "dark", profileID, backgroundAsset)
	lightVars := varsFor(t, "light", lightBG)
	darkVars := varsFor(t, "dark", darkBG)
	var b strings.Builder
	switch t.Mode {
	case "dark":
		b.WriteString(`html[data-theme="dark"]{` + darkVars + "}")
	case "system":
		b.WriteString(`html[data-theme="light"]{` + lightVars + "}")
		b.WriteString(`html[data-theme="dark"]{` + darkVars + "}")
		b.WriteString(`@media (prefers-color-scheme: dark){html[data-theme-mode="system"]{` + darkVars + "}}")
	default:
		b.WriteString(`html[data-theme="light"]{` + lightVars + "}")
	}
	return b.String()
}

func varsFor(t Theme, mode, background string) string {
	ink, muted := "#0A1230", "#56627C"
	scheme := "light"
	if mode == "dark" {
		ink, muted = "#F1F4FF", "#AFBBD8"
		scheme = "dark"
	}
	card, dialog, pill := radiusValues(t.Radius)
	scale := float64(t.FontScale) / 100
	var b strings.Builder
	fmt.Fprintf(&b, "color-scheme:%s;", scheme)
	fmt.Fprintf(&b, "--lyra-theme-primary:%s;", t.Primary)
	fmt.Fprintf(&b, "--lyra-theme-accent:%s;", t.Accent)
	fmt.Fprintf(&b, "--lyra-theme-ink:%s;", ink)
	fmt.Fprintf(&b, "--lyra-theme-muted:%s;", muted)
	fmt.Fprintf(&b, "--lyra-theme-background:%s;", background)
	fmt.Fprintf(&b, "--lyra-theme-font-scale:%.2f;", scale)
	fmt.Fprintf(&b, "--lyra-theme-font-body-px:%dpx;", t.FontBodyPx)
	fmt.Fprintf(&b, "--lyra-theme-font-small-px:%dpx;", t.FontSmallPx)
	fmt.Fprintf(&b, "--lyra-theme-line-height:%.2f;", t.LineHeight)
	fmt.Fprintf(&b, "--lyra-theme-radius-card:%dpx;", card)
	fmt.Fprintf(&b, "--lyra-theme-radius-dialog:%dpx;", dialog)
	fmt.Fprintf(&b, "--lyra-theme-radius-pill:%dpx;", pill)
	fmt.Fprintf(&b, "--lyra-theme-glass-strength:%.2f;", t.Glass.Strength)
	// Stable aliases so the existing stylesheet also picks up the profile
	// without arbitrary CSS injection.
	fmt.Fprintf(&b, "--kb:%s;--accent:%s;--accent-2:%s;", t.Primary, t.Primary, t.Accent)
	fmt.Fprintf(&b, "--ink:%s;--ink-2:%s;--muted:%s;", ink, ink, muted)
	fmt.Fprintf(&b, "--body-bg:%s;", background)
	fmt.Fprintf(&b, "--r-card:%dpx;--r-dialog:%dpx;--r-pill:%dpx;", card, dialog, pill)
	return b.String()
}

func radiusValues(r string) (card, dialog, pill int) {
	switch r {
	case "dialog":
		return 28, 28, 999
	case "pill":
		return 999, 999, 999
	default:
		return 24, 28, 999
	}
}

func backgroundCSS(t Theme, mode string, profileID int64, asset *catalog.ProfileAsset) string {
	b := t.Background
	switch b.Type {
	case "solid":
		return b.Value
	case "image":
		if asset != nil {
			if sha := safeSHASum(asset.SHA256); sha != "" {
				return fmt.Sprintf(`url("/api/profiles/%d/background?v=%s") center/cover no-repeat fixed`, profileID, sha)
			}
		}
		return fallbackPreset(mode)
	case "gradient":
		if ch, ok := findBackground(backgroundGradients, b.Value); ok {
			return gradientFor(ch, mode)
		}
	case "preset":
		if ch, ok := findBackground(backgroundPresets, b.Value); ok {
			return gradientFor(ch, mode)
		}
	}
	return fallbackPreset(mode)
}

func safeSHASum(s string) string {
	if len(s) != 64 {
		return ""
	}
	if _, err := hex.DecodeString(s); err != nil {
		return ""
	}
	return s
}

func fallbackPreset(mode string) string {
	if ch, ok := findBackground(backgroundPresets, "ikb"); ok {
		if mode == "dark" {
			return ch.Dark[0]
		}
		return ch.Light[0]
	}
	if mode == "dark" {
		return "#0A1228"
	}
	return "#F6F8FF"
}

func gradientFor(ch BackgroundChoice, mode string) string {
	colors := ch.Light
	if mode == "dark" {
		colors = ch.Dark
	}
	if len(colors) == 0 {
		return fallbackPreset(mode)
	}
	if len(colors) == 1 {
		return colors[0]
	}
	return "linear-gradient(135deg, " + strings.Join(colors, ", ") + ")"
}

// SafeThemeBootScript builds the non-executable JSON script tag with a
// per-response nonce. The JSON is already escaped by BuildThemeBootstrap.
func SafeThemeBootScript(boot ThemeBootstrap, nonce string) string {
	return `<script id="lyra-boot-profile" type="application/json" nonce="` + html.EscapeString(nonce) + `">` + boot.BootJSON + `</script>`
}

// SafeThemeStyle builds the style tag with a per-response nonce. All CSS is
// server-generated and validated; no profile string is interpolated raw.
func SafeThemeStyle(boot ThemeBootstrap, nonce string) string {
	return `<style id="lyra-theme-vars" nonce="` + html.EscapeString(nonce) + `">` + boot.CSS + `</style>`
}
