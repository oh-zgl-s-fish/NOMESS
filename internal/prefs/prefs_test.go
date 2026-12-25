package prefs

import (
	"encoding/json"
	"errors"
	"testing"
)

func dataMap(t *testing.T, mutate func(map[string]any)) []byte {
	t.Helper()
	b, err := json.Marshal(DefaultData())
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	mutate(m)
	out, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestDefaultDataIsValidAndStable(t *testing.T) {
	d, err := ParseData([]byte(DefaultDataJSON()))
	if err != nil {
		t.Fatalf("default data invalid: %v", err)
	}
	if d.SchemaVersion != 1 || d.Theme.Mode != "light" || d.Theme.Background.Value != "ikb" {
		t.Fatalf("unexpected default: %+v", d)
	}
	if d.Home.Mode != "design" {
		t.Fatalf("home.mode=%q, want design", d.Home.Mode)
	}
	if len(d.Home.Components) != len(componentMetas) {
		t.Fatalf("components=%d, want registry %d", len(d.Home.Components), len(componentMetas))
	}
	if d.Library.DefaultViewID != "all" || len(d.Views) != 1 {
		t.Fatalf("default view/library unexpected: %+v %+v", d.Views, d.Library)
	}
}

func TestStrictProfileUnknownFieldsAndTypes(t *testing.T) {
	cases := []struct {
		name string
		raw  []byte
		rule string
	}{
		{"top unknown", dataMap(t, func(m map[string]any) { m["css"] = "body{}" }), "invalid_json"},
		{"nested unknown", dataMap(t, func(m map[string]any) {
			m["theme"].(map[string]any)["raw_css"] = "x"
		}), "invalid_json"},
		{"theme null", dataMap(t, func(m map[string]any) { m["theme"] = nil }), "null_not_allowed"},
		{"missing schema", dataMap(t, func(m map[string]any) { delete(m, "schema_version") }), "schema_version_required"},
		{"wrong type", dataMap(t, func(m map[string]any) { m["theme"].(map[string]any)["font_scale"] = "100" }), "invalid_json"},
	}
	for _, tc := range cases {
		_, err := ParseData(tc.raw)
		var ve *ValidationError
		if !errors.As(err, &ve) || ve.Rule != tc.rule {
			t.Fatalf("%s: err=%v rule=%v want %s", tc.name, err, ve, tc.rule)
		}
	}
}

func TestHomeModeDefaultsAndValidates(t *testing.T) {
	// Older profile data without home.mode must parse as the design default.
	raw := dataMap(t, func(m map[string]any) {
		home := m["home"].(map[string]any)
		delete(home, "mode")
	})
	d, err := ParseData(raw)
	if err != nil {
		t.Fatalf("missing mode should default: %v", err)
	}
	if d.Home.Mode != "design" {
		t.Fatalf("home.mode=%q, want design", d.Home.Mode)
	}
	for _, mode := range []string{"design", "components"} {
		raw = dataMap(t, func(m map[string]any) {
			m["home"].(map[string]any)["mode"] = mode
		})
		if _, err := ParseData(raw); err != nil {
			t.Fatalf("mode %q rejected: %v", mode, err)
		}
	}
	raw = dataMap(t, func(m map[string]any) {
		m["home"].(map[string]any)["mode"] = "raw-css"
	})
	_, err = ParseData(raw)
	var ve *ValidationError
	if !errors.As(err, &ve) || ve.Rule != "invalid_home_mode" || ve.Field != "home.mode" {
		t.Fatalf("invalid mode err=%v", err)
	}
}

func TestProfileContrastAndFontMinimums(t *testing.T) {
	_, err := ParseData(dataMap(t, func(m map[string]any) {
		th := m["theme"].(map[string]any)
		th["background"] = map[string]any{"type": "solid", "value": "#808080", "asset": ""}
	}))
	var ve *ValidationError
	if !errors.As(err, &ve) || ve.Rule != "contrast" || ve.Field != "theme.background.value" {
		t.Fatalf("contrast err=%v", err)
	}
	_, err = ParseData(dataMap(t, func(m map[string]any) {
		m["theme"].(map[string]any)["font_small_px"] = 10
	}))
	if !errors.As(err, &ve) || ve.Rule != "font_size_min" || ve.Field != "theme.font_small_px" {
		t.Fatalf("font err=%v", err)
	}
	_, err = ParseData(dataMap(t, func(m map[string]any) {
		m["theme"].(map[string]any)["font_scale"] = 89
	}))
	if !errors.As(err, &ve) || ve.Rule != "font_scale_range" {
		t.Fatalf("scale err=%v", err)
	}
}

func TestProfileReferenceAndEnumValidation(t *testing.T) {
	_, err := ParseData(dataMap(t, func(m map[string]any) {
		m["library"].(map[string]any)["default_view_id"] = "missing"
	}))
	var ve *ValidationError
	if !errors.As(err, &ve) || ve.Rule != "unknown_view" {
		t.Fatalf("view ref err=%v", err)
	}
	_, err = ParseData(dataMap(t, func(m map[string]any) {
		comps := m["home"].(map[string]any)["components"].([]any)
		comps[0].(map[string]any)["id"] = "invented"
	}))
	if !errors.As(err, &ve) || ve.Rule != "unknown_component" {
		t.Fatalf("component err=%v", err)
	}
	_, err = ParseData(dataMap(t, func(m map[string]any) {
		m["theme"].(map[string]any)["background"] = map[string]any{"type": "solid", "value": "#000000", "asset": ""}
		m["theme"].(map[string]any)["mode"] = "system"
	}))
	if !errors.As(err, &ve) || ve.Rule != "system_mode_custom_background" {
		t.Fatalf("system solid err=%v", err)
	}
}
