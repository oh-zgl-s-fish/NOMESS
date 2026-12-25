package prefs

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	_ "golang.org/x/image/webp"
)

type ValidationError struct {
	Rule    string `json:"rule"`
	Field   string `json:"field,omitempty"`
	Message string `json:"message"`
}

func (e *ValidationError) Error() string { return e.Message }

func invalidf(rule, field, format string, args ...any) *ValidationError {
	return &ValidationError{Rule: rule, Field: field, Message: fmt.Sprintf(format, args...)}
}

type AssetData struct {
	Present bool
	Bytes   []byte
	SHA256  string
}

type ValidateOptions struct {
	CheckAssetRefs bool
	Assets         map[string]AssetData
}

var (
	sourcePattern = regexp.MustCompile(`^[a-z0-9_-]{1,64}$`)
	viewIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,39}$`)
)

func validControlFree(s string, max int) bool {
	return utf8.ValidString(s) && len([]rune(s)) <= max && !strings.ContainsFunc(s, isControl)
}

func validViewDir(dir string) bool {
	if dir == "" {
		return true
	}
	if strings.HasPrefix(dir, "/") || strings.Contains(dir, "\\") || strings.ContainsRune(dir, 0) {
		return false
	}
	for _, part := range strings.Split(dir, "/") {
		if part == ".." || part == "." {
			return false
		}
	}
	return true
}

func ValidateData(d Data, opts ValidateOptions) error {
	if d.SchemaVersion != 1 {
		return invalidf("schema_version_unsupported", "schema_version", "schema_version must be 1")
	}
	t := d.Theme
	if !contains([]string{"default", "dark", "system", "compact", "bigscreen", "custom"}, t.Preset) {
		return invalidf("invalid_theme_preset", "theme.preset", "unknown theme preset %q", t.Preset)
	}
	if !contains([]string{"light", "dark", "system"}, t.Mode) {
		return invalidf("invalid_theme_mode", "theme.mode", "theme.mode must be light, dark, or system")
	}
	if _, _, _, ok := parseHex(t.Primary); !ok {
		return invalidf("invalid_color", "theme.primary", "theme.primary must be #RGB or #RRGGBB")
	}
	if _, _, _, ok := parseHex(t.Accent); !ok {
		return invalidf("invalid_color", "theme.accent", "theme.accent must be #RGB or #RRGGBB")
	}
	if !contains([]string{"comfortable", "compact"}, t.Density) {
		return invalidf("invalid_density", "theme.density", "theme.density must be comfortable or compact")
	}
	if t.FontScale < 90 || t.FontScale > 120 {
		return invalidf("font_scale_range", "theme.font_scale", "theme.font_scale must be 90..120")
	}
	if t.FontBodyPx < 12 || t.FontBodyPx > 24 {
		return invalidf("font_size_min", "theme.font_body_px", "theme.font_body_px must be 12..24 (minimum 12px)")
	}
	if t.FontSmallPx < 11 || t.FontSmallPx > 18 {
		return invalidf("font_size_min", "theme.font_small_px", "theme.font_small_px must be 11..18 (minimum 11px)")
	}
	if t.FontSmallPx > t.FontBodyPx {
		return invalidf("font_size_order", "theme.font_small_px", "theme.font_small_px must be <= theme.font_body_px")
	}
	if t.LineHeight < 1.2 || t.LineHeight > 2.0 {
		return invalidf("line_height_range", "theme.line_height", "theme.line_height must be 1.2..2.0")
	}
	if !contains([]string{"card", "dialog", "pill"}, t.Radius) {
		return invalidf("invalid_radius", "theme.radius", "theme.radius must be card, dialog, or pill")
	}
	if !validControlFree(t.DisplayName, 80) {
		return invalidf("invalid_display_name", "theme.display_name", "theme.display_name must be <=80 characters with no control characters")
	}
	if t.Avatar != "" && t.Avatar != "avatar" {
		return invalidf("invalid_avatar", "theme.avatar", "theme.avatar must be \"\" or \"avatar\"")
	}
	if t.Glass.Strength < 0 || t.Glass.Strength > 1 {
		return invalidf("invalid_glass_strength", "theme.glass.strength", "theme.glass.strength must be 0..1")
	}
	seenTarget := map[string]bool{}
	for _, target := range t.Glass.Targets {
		if !contains(glassTargets, target) {
			return invalidf("invalid_glass_target", "theme.glass.targets", "unknown glass target %q", target)
		}
		if seenTarget[target] {
			return invalidf("duplicate_glass_target", "theme.glass.targets", "duplicate glass target %q", target)
		}
		seenTarget[target] = true
	}
	if err := validateBackground(t, opts); err != nil {
		return err
	}
	if t.Avatar == "avatar" && opts.CheckAssetRefs {
		if a, ok := opts.Assets["avatar"]; !ok || !a.Present {
			return invalidf("avatar_asset_missing", "theme.avatar", "theme.avatar references a missing avatar asset")
		}
	}

	if !contains([]string{"design", "components"}, d.Home.Mode) {
		return invalidf("invalid_home_mode", "home.mode", "home.mode must be design or components")
	}
	if d.Home.RefreshSeconds != 0 && d.Home.RefreshSeconds != 30 && d.Home.RefreshSeconds != 60 {
		return invalidf("invalid_refresh", "home.refresh_seconds", "home.refresh_seconds must be 0, 30, or 60")
	}
	views := map[string]bool{}
	if len(d.Views) > 50 {
		return invalidf("too_many_views", "views", "at most 50 saved views are allowed")
	}
	for i, v := range d.Views {
		field := fmt.Sprintf("views[%d]", i)
		if !viewIDPattern.MatchString(v.ID) {
			return invalidf("invalid_view_id", field+".id", "view id must match [a-z0-9][a-z0-9_-]{0,39}")
		}
		if views[v.ID] {
			return invalidf("duplicate_view_id", field+".id", "duplicate view id %q", v.ID)
		}
		views[v.ID] = true
		if !validControlFree(v.Name, 80) || strings.TrimSpace(v.Name) == "" {
			return invalidf("invalid_view_name", field+".name", "view name must be 1..80 characters with no control characters")
		}
		if v.Root < 0 {
			return invalidf("invalid_root", field+".root", "view root must be >= 0")
		}
		if !validViewDir(v.Dir) {
			return invalidf("invalid_view_dir", field+".dir", "view dir must be relative with no .. or backslash")
		}
		if !contains(viewFilters, v.Filter) {
			return invalidf("invalid_view_filter", field+".filter", "unknown view filter %q", v.Filter)
		}
		if len([]rune(v.Q)) > 200 || strings.ContainsFunc(v.Q, isControl) {
			return invalidf("invalid_view_q", field+".q", "view q must be <=200 characters with no control characters")
		}
		if !contains(viewSorts, v.Sort) {
			return invalidf("invalid_view_sort", field+".sort", "unknown view sort %q", v.Sort)
		}
		if v.Order != "asc" && v.Order != "desc" {
			return invalidf("invalid_view_order", field+".order", "view order must be asc or desc")
		}
		if v.PageSize < 10 || v.PageSize > 200 {
			return invalidf("invalid_view_page_size", field+".page_size", "view page_size must be 10..200")
		}
		if !contains([]string{"list", "grid"}, v.Layout) {
			return invalidf("invalid_view_layout", field+".layout", "view layout must be list or grid")
		}
		if !contains([]string{"sm", "md", "lg"}, v.CoverSize) {
			return invalidf("invalid_view_cover_size", field+".cover_size", "view cover_size must be sm, md, or lg")
		}
		if !contains([]string{"comfortable", "compact"}, v.Density) {
			return invalidf("invalid_view_density", field+".density", "view density must be comfortable or compact")
		}
		seenCol := map[string]bool{}
		for _, col := range v.Columns {
			if !contains(viewColumns, col) {
				return invalidf("invalid_view_column", field+".columns", "unknown view column %q", col)
			}
			if seenCol[col] {
				return invalidf("duplicate_view_column", field+".columns", "duplicate view column %q", col)
			}
			seenCol[col] = true
		}
	}
	if d.Library.DefaultViewID != "" && !views[d.Library.DefaultViewID] {
		return invalidf("unknown_view", "library.default_view_id", "library.default_view_id does not reference a saved view")
	}
	if d.Track.Advanced {
		// boolean only; no validation needed
	}
	if !contains([]string{"sm", "md", "lg"}, d.Track.CoverSize) {
		return invalidf("invalid_track_cover_size", "track.cover_size", "track.cover_size must be sm, md, or lg")
	}
	if !contains([]string{"sm", "md", "lg"}, d.Track.LyricsSize) {
		return invalidf("invalid_track_lyrics_size", "track.lyrics_size", "track.lyrics_size must be sm, md, or lg")
	}
	if !contains([]string{"normal", "wide"}, d.Track.EditorWidth) {
		return invalidf("invalid_track_editor_width", "track.editor_width", "track.editor_width must be normal or wide")
	}
	for _, c := range d.Home.Components {
		field := "home.components"
		if _, ok := validComponent(c.ID); !ok {
			return invalidf("unknown_component", field, "unknown home component %q", c.ID)
		}
		if c.Span < 1 || c.Span > 3 {
			return invalidf("invalid_component_span", field, "component span must be 1..3")
		}
		if !validControlFree(c.Title, 80) {
			return invalidf("invalid_component_title", field, "component title must be <=80 characters with no control characters")
		}
		if c.TimeRange != 0 && c.TimeRange != 7 && c.TimeRange != 30 && c.TimeRange != 90 {
			return invalidf("invalid_time_range", field, "component time_range must be 0, 7, 30, or 90")
		}
		if c.TopN < 0 || c.TopN > 20 {
			return invalidf("invalid_top_n", field, "component top_n must be 0..20")
		}
		if c.Source != "" && !sourcePattern.MatchString(c.Source) {
			return invalidf("invalid_source", field, "component source must match [a-z0-9_-]{1,64}")
		}
		if c.ViewID != "" && !views[c.ViewID] {
			return invalidf("unknown_view", field, "component view_id does not reference a saved view")
		}
	}
	return nil
}

func validateBackground(t Theme, opts ValidateOptions) error {
	b := t.Background
	switch b.Type {
	case "solid":
		if b.Asset != "" {
			return invalidf("invalid_background", "theme.background.asset", "solid background must not carry an asset")
		}
		if _, _, _, ok := parseHex(b.Value); !ok {
			return invalidf("invalid_color", "theme.background.value", "solid background value must be #RGB or #RRGGBB")
		}
		if t.Mode == "system" {
			return invalidf("system_mode_custom_background", "theme.background", "system mode needs a background with separate light/dark variants; solid is not allowed")
		}
		return checkStopsContrast([]string{b.Value}, t.Mode, "theme.background.value")
	case "gradient":
		if b.Asset != "" {
			return invalidf("invalid_background", "theme.background.asset", "gradient background must not carry an asset")
		}
		ch, ok := findBackground(backgroundGradients, b.Value)
		if !ok {
			return invalidf("unknown_background", "theme.background.value", "unknown gradient background id %q", b.Value)
		}
		return checkChoiceContrast(ch, t.Mode, "theme.background.value")
	case "preset":
		if b.Asset != "" {
			return invalidf("invalid_background", "theme.background.asset", "preset background must not carry an asset")
		}
		ch, ok := findBackground(backgroundPresets, b.Value)
		if !ok {
			return invalidf("unknown_background", "theme.background.value", "unknown preset background id %q", b.Value)
		}
		return checkChoiceContrast(ch, t.Mode, "theme.background.value")
	case "image":
		if b.Value != "" {
			return invalidf("invalid_background", "theme.background.value", "image background must have an empty value")
		}
		if b.Asset != "background" {
			return invalidf("invalid_background", "theme.background.asset", "image background asset must be \"background\"")
		}
		if t.Mode == "system" {
			return invalidf("system_mode_custom_background", "theme.background", "system mode needs a background with separate light/dark variants; image is not allowed")
		}
		if !opts.CheckAssetRefs {
			return nil
		}
		a, ok := opts.Assets["background"]
		if !ok || !a.Present || len(a.Bytes) == 0 {
			return invalidf("background_asset_missing", "theme.background.asset", "image background references a missing background asset")
		}
		avg, err := averageColor(a.Bytes)
		if err != nil {
			return invalidf("background_image_invalid", "theme.background.asset", "background image cannot be decoded: %v", err)
		}
		return checkStopsContrast([]string{avg}, t.Mode, "theme.background.asset")
	default:
		return invalidf("invalid_background_type", "theme.background.type", "background type must be solid, gradient, preset, or image")
	}
}

func findBackground(xs []BackgroundChoice, id string) (BackgroundChoice, bool) {
	for _, x := range xs {
		if x.ID == id {
			return x, true
		}
	}
	return BackgroundChoice{}, false
}

func checkChoiceContrast(ch BackgroundChoice, mode, field string) error {
	if mode == "light" {
		return checkStopsContrast(ch.Light, "light", field)
	}
	if mode == "dark" {
		return checkStopsContrast(ch.Dark, "dark", field)
	}
	if err := checkStopsContrast(ch.Light, "light", field); err != nil {
		return err
	}
	return checkStopsContrast(ch.Dark, "dark", field)
}

func checkStopsContrast(stops []string, mode, field string) error {
	ink, muted := "#0A1230", "#56627C"
	if mode == "dark" {
		ink, muted = "#F1F4FF", "#AFBBD8"
	}
	for _, stop := range stops {
		for _, pair := range []struct {
			label, color string
		}{{"body", ink}, {"small", muted}} {
			ratio, ok := contrastRatio(stop, pair.color)
			if !ok {
				return invalidf("invalid_color", field, "background stop %q is not a colour", stop)
			}
			if ratio < 4.5 {
				return invalidf("contrast", field, "%s text %s on background %s has %.2f:1 contrast, requires >=4.5:1", pair.label, pair.color, stop, ratio)
			}
		}
	}
	return nil
}

func parseHex(s string) (r, g, b uint8, ok bool) {
	if s == "" || s[0] != '#' || (len(s) != 4 && len(s) != 7) {
		return 0, 0, 0, false
	}
	if len(s) == 4 {
		s = "#" + string([]byte{s[1], s[1], s[2], s[2], s[3], s[3]})
	}
	v, err := strconv.ParseUint(s[1:], 16, 24)
	if err != nil {
		return 0, 0, 0, false
	}
	return uint8(v >> 16), uint8(v >> 8), uint8(v), true
}

func linear(c uint8) float64 {
	x := float64(c) / 255
	if x <= 0.03928 {
		return x / 12.92
	}
	return math.Pow((x+0.055)/1.055, 2.4)
}

func luminance(r, g, b uint8) float64 {
	return 0.2126*linear(r) + 0.7152*linear(g) + 0.0722*linear(b)
}

func contrastRatio(a, b string) (float64, bool) {
	ar, ag, ab, ok := parseHex(a)
	if !ok {
		return 0, false
	}
	br, bg, bb, ok := parseHex(b)
	if !ok {
		return 0, false
	}
	l1, l2 := luminance(ar, ag, ab), luminance(br, bg, bb)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05), true
}

// averageColor samples a decoded image (alpha composited over white) and
// returns the average sRGB colour. It guards pixel count before decoding.
func averageColor(data []byte) (string, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 12000 || cfg.Height > 12000 || int64(cfg.Width)*int64(cfg.Height) > 36_000_000 {
		return "", fmt.Errorf("image dimensions are not supported")
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	b := img.Bounds()
	var sr, sg, sb, n float64
	stepX := max(1, (b.Dx()*b.Dy())/250000)
	stepY := stepX
	for y := b.Min.Y; y < b.Max.Y; y += stepY {
		for x := b.Min.X; x < b.Max.X; x += stepX {
			r, g, bl, a := img.At(x, y).RGBA()
			af := float64(a) / 65535
			cr := float64(r) / 257
			cg := float64(g) / 257
			cb := float64(bl) / 257
			sr += cr*af + 255*(1-af)
			sg += cg*af + 255*(1-af)
			sb += cb*af + 255*(1-af)
			n++
		}
	}
	if n == 0 {
		return "", fmt.Errorf("image has no pixels")
	}
	return fmt.Sprintf("#%02X%02X%02X", uint8(sr/n+0.5), uint8(sg/n+0.5), uint8(sb/n+0.5)), nil
}
