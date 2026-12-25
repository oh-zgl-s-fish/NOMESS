package prefs

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

type Data struct {
	SchemaVersion int     `json:"schema_version"`
	Theme         Theme   `json:"theme"`
	Home          Home    `json:"home"`
	Views         []View  `json:"views"`
	Library       Library `json:"library"`
	Track         Track   `json:"track"`
}

type Theme struct {
	Preset      string     `json:"preset"`
	Mode        string     `json:"mode"`
	Primary     string     `json:"primary"`
	Accent      string     `json:"accent"`
	Background  Background `json:"background"`
	Glass       Glass      `json:"glass"`
	Density     string     `json:"density"`
	FontScale   int        `json:"font_scale"`
	FontBodyPx  int        `json:"font_body_px"`
	FontSmallPx int        `json:"font_small_px"`
	LineHeight  float64    `json:"line_height"`
	Radius      string     `json:"radius"`
	DisplayName string     `json:"display_name"`
	Avatar      string     `json:"avatar"`
}

type Background struct {
	Type  string `json:"type"`
	Value string `json:"value"`
	Asset string `json:"asset"`
}

type Glass struct {
	Strength float64  `json:"strength"`
	Targets  []string `json:"targets"`
}

type Home struct {
	Mode           string      `json:"mode"`
	Components     []Component `json:"components"`
	RefreshSeconds int         `json:"refresh_seconds"`
}

type Component struct {
	ID        string `json:"id"`
	Visible   bool   `json:"visible"`
	Span      int    `json:"span"`
	Title     string `json:"title"`
	TimeRange int    `json:"time_range"`
	TopN      int    `json:"top_n"`
	Source    string `json:"source"`
	ViewID    string `json:"view_id"`
}

type View struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Root      int64    `json:"root"`
	Dir       string   `json:"dir"`
	Filter    string   `json:"filter"`
	Q         string   `json:"q"`
	Sort      string   `json:"sort"`
	Order     string   `json:"order"`
	PageSize  int      `json:"page_size"`
	Columns   []string `json:"columns"`
	Layout    string   `json:"layout"`
	CoverSize string   `json:"cover_size"`
	Density   string   `json:"density"`
	Pinned    bool     `json:"pinned"`
}

type Library struct {
	DefaultViewID string `json:"default_view_id"`
	RememberLast  bool   `json:"remember_last"`
}

type Track struct {
	Collapsed   []string `json:"collapsed"`
	Order       []string `json:"order"`
	Advanced    bool     `json:"advanced"`
	CoverSize   string   `json:"cover_size"`
	LyricsSize  string   `json:"lyrics_size"`
	EditorWidth string   `json:"editor_width"`
}

func defaultComponent(m ComponentMeta) Component {
	return Component{ID: m.ID, Visible: m.DefaultVisible, Span: m.DefaultSpan}
}

// DefaultData is the IKB light-glass default. Every component and section is
// present so the API response is predictable.
func DefaultData() Data {
	comps := make([]Component, 0, len(componentMetas))
	for _, m := range componentMetas {
		c := defaultComponent(m)
		switch m.ID {
		case "trend":
			c.TimeRange = 30
		case "recent_runs", "review", "missing_cover_dirs":
			c.TopN = 5
		}
		comps = append(comps, c)
	}
	return Data{
		SchemaVersion: 1,
		Theme: Theme{
			Preset: "default", Mode: "light", Primary: "#002FA7", Accent: "#4B78F5",
			Background: Background{Type: "preset", Value: "ikb", Asset: ""},
			Glass:      Glass{Strength: 0.55, Targets: []string{"topbar", "summary", "kpi", "overlays"}},
			Density:    "comfortable", FontScale: 100, FontBodyPx: 14, FontSmallPx: 12,
			LineHeight: 1.5, Radius: "card", DisplayName: "", Avatar: "",
		},
		Home: Home{Mode: "design", Components: comps, RefreshSeconds: 0},
		Views: []View{{
			ID: "all", Name: "全部曲目", Root: 0, Dir: "", Filter: "all", Q: "",
			Sort: "rel_path", Order: "asc", PageSize: 100,
			Columns: []string{"title", "artist", "album", "duration", "cover", "lyrics", "state"},
			Layout:  "list", CoverSize: "sm", Density: "comfortable", Pinned: true,
		}},
		Library: Library{DefaultViewID: "all", RememberLast: true},
		Track: Track{
			Collapsed: []string{}, Order: []string{"tags", "cover", "lyrics", "candidates", "history", "files"},
			Advanced: false, CoverSize: "md", LyricsSize: "md", EditorWidth: "normal",
		},
	}
}

func DefaultDataJSON() string {
	b, _ := json.Marshal(DefaultData())
	return string(b)
}

func MarshalData(d Data) (string, error) {
	b, err := json.Marshal(d)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// ParseData strictly decodes profile data. Unknown fields are rejected at every
// level, JSON null is never accepted, schema_version is required, and missing
// optional presentation blocks default to the default profile. The returned
// value is normalized and structurally validated; asset existence and image
// contrast are checked by the manager with the actual profile assets.
func ParseData(raw []byte) (Data, error) {
	if len(raw) > MaxProfileDataBytes {
		return Data{}, invalidf("data_too_large", "", "profile data exceeds %d bytes", MaxProfileDataBytes)
	}
	if containsNull(raw) {
		return Data{}, invalidf("null_not_allowed", "", "profile data must not contain null")
	}
	type rawData struct {
		SchemaVersion *int            `json:"schema_version"`
		Theme         json.RawMessage `json:"theme"`
		Home          json.RawMessage `json:"home"`
		Views         json.RawMessage `json:"views"`
		Library       json.RawMessage `json:"library"`
		Track         json.RawMessage `json:"track"`
	}
	var rd rawData
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&rd); err != nil {
		return Data{}, invalidf("invalid_json", "", "invalid profile data: %v", err)
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return Data{}, invalidf("invalid_json", "", "profile data must contain one JSON object")
	}
	if rd.SchemaVersion == nil {
		return Data{}, invalidf("schema_version_required", "schema_version", "schema_version is required")
	}
	if *rd.SchemaVersion != 1 {
		return Data{}, invalidf("schema_version_unsupported", "schema_version", "schema_version must be 1")
	}
	d := DefaultData()
	for _, item := range []struct {
		raw json.RawMessage
		dst any
	}{
		{rd.Theme, &d.Theme}, {rd.Home, &d.Home}, {rd.Views, &d.Views},
		{rd.Library, &d.Library}, {rd.Track, &d.Track},
	} {
		if item.raw == nil {
			continue
		}
		if err := decodeStrict(item.raw, item.dst); err != nil {
			return Data{}, invalidf("invalid_json", "", "invalid profile block: %v", err)
		}
	}
	if err := normalizeData(&d); err != nil {
		return Data{}, err
	}
	if err := ValidateData(d, ValidateOptions{}); err != nil {
		return Data{}, err
	}
	return d, nil
}

func decodeStrict(raw []byte, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return fmt.Errorf("must contain one JSON value")
	}
	return nil
}

func containsNull(raw []byte) bool {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return false // the strict decoder will report the syntax error
	}
	return hasNull(v)
}

func hasNull(v any) bool {
	switch x := v.(type) {
	case nil:
		return true
	case []any:
		for _, e := range x {
			if hasNull(e) {
				return true
			}
		}
	case map[string]any:
		for _, e := range x {
			if hasNull(e) {
				return true
			}
		}
	}
	return false
}

func normalizeData(d *Data) error {
	// Components: reject unknown/duplicate ids, fill span defaults, then append
	// registry components the caller omitted. Order remains array order.
	seen := map[string]bool{}
	out := make([]Component, 0, len(componentMetas))
	for _, c := range d.Home.Components {
		meta, ok := validComponent(c.ID)
		if !ok {
			return invalidf("unknown_component", "home.components[].id", "unknown home component %q", c.ID)
		}
		if seen[c.ID] {
			return invalidf("duplicate_component", "home.components[].id", "duplicate home component %q", c.ID)
		}
		seen[c.ID] = true
		if c.Span == 0 {
			c.Span = meta.DefaultSpan
		}
		out = append(out, c)
	}
	for _, meta := range componentMetas {
		if !seen[meta.ID] {
			out = append(out, defaultComponent(meta))
		}
	}
	d.Home.Components = out

	// Track section order: reject unknown/duplicate ids, append omissions.
	seen = map[string]bool{}
	order := make([]string, 0, len(sectionIDs))
	for _, id := range d.Track.Order {
		if !contains(sectionIDs, id) {
			return invalidf("unknown_section", "track.order", "unknown track section %q", id)
		}
		if seen[id] {
			return invalidf("duplicate_section", "track.order", "duplicate track section %q", id)
		}
		seen[id] = true
		order = append(order, id)
	}
	for _, id := range sectionIDs {
		if !seen[id] {
			order = append(order, id)
		}
	}
	d.Track.Order = order
	seen = map[string]bool{}
	for _, id := range d.Track.Collapsed {
		if !contains(sectionIDs, id) {
			return invalidf("unknown_section", "track.collapsed", "unknown track section %q", id)
		}
		if seen[id] {
			return invalidf("duplicate_section", "track.collapsed", "duplicate track section %q", id)
		}
		seen[id] = true
	}
	if d.Track.Collapsed == nil {
		d.Track.Collapsed = []string{}
	}
	if d.Views == nil {
		d.Views = []View{}
	}
	return nil
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

func validProfileName(name string) bool {
	return strings.TrimSpace(name) != "" && len([]rune(name)) <= 80 && !strings.ContainsFunc(name, isControl)
}

func isControl(r rune) bool {
	return r < 0x20 || r == 0x7f
}
