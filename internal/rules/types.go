// Package rules loads and executes YAML source rules. Site knowledge lives
// only in YAML; this package supplies generic verbs only.
package rules

import (
	"bytes"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"

	"lyra/internal/providers"
)

type Rule struct {
	Version      int                    `yaml:"version"`
	ID           string                 `yaml:"id"`
	Name         string                 `yaml:"name"`
	Enabled      bool                   `yaml:"enabled"`
	Status       string                 `yaml:"status,omitempty"`
	Anonymous    *bool                  `yaml:"anonymous,omitempty"`
	CheckedAt    string                 `yaml:"checked_at,omitempty"`
	RatePerSec   float64                `yaml:"rate_per_sec"`
	Proxy        string                 `yaml:"proxy"`
	BaseURL      string                 `yaml:"base_url"`
	AllowedHosts []string               `yaml:"allowed_hosts"`
	Headers      map[string]string      `yaml:"headers"`
	CookieRef    string                 `yaml:"cookie_ref"`
	Capabilities []string               `yaml:"capabilities,omitempty"`
	Search       []Step                 `yaml:"search"`
	Detail       []Step                 `yaml:"detail,omitempty"`
	Album        []Step                 `yaml:"album,omitempty"`
	AlbumSearch  []Step                 `yaml:"album_search,omitempty"`
	Lyrics       []Step                 `yaml:"lyrics,omitempty"`
	Cover        []Step                 `yaml:"cover,omitempty"`
	Fixtures     map[string]FixtureSpec `yaml:"fixtures,omitempty"`
	Tests        []RuleTest             `yaml:"tests,omitempty"`

	// Runtime-only fields, never decoded from YAML.
	Path   string `yaml:"-"`
	Dir    string `yaml:"-"`
	SHA    string `yaml:"-"`
	Cookie string `yaml:"-"`
}

type Step struct {
	HTTP    *HTTPConfig    `yaml:"http,omitempty"`
	Bind    *BindConfig    `yaml:"bind,omitempty"`
	When    *WhenConfig    `yaml:"when,omitempty"`
	Foreach *ForeachConfig `yaml:"foreach,omitempty"`
	Sign    *SignConfig    `yaml:"sign,omitempty"`
	Assert  *AssertConfig  `yaml:"assert,omitempty"`
	Raise   *RaiseConfig   `yaml:"raise,omitempty"`
}

type HTTPConfig struct {
	As        string            `yaml:"as"`
	Method    string            `yaml:"method,omitempty"`
	Path      string            `yaml:"path,omitempty"`
	URL       string            `yaml:"url,omitempty"`
	BaseURL   string            `yaml:"base_url,omitempty"`
	Query     map[string]any    `yaml:"query,omitempty"`
	Headers   map[string]string `yaml:"headers,omitempty"`
	Body      any               `yaml:"body,omitempty"`
	Form      map[string]any    `yaml:"form,omitempty"`
	Response  string            `yaml:"response,omitempty"` // json | text | bytes
	MaxBytes  int64             `yaml:"max_bytes,omitempty"`
	TimeoutS  float64           `yaml:"timeout_s,omitempty"`
	CacheTTLS float64           `yaml:"cache_ttl_s,omitempty"`
	NoCache   bool              `yaml:"no_cache,omitempty"`
	Assert    *AssertConfig     `yaml:"assert,omitempty"`
}

type BindConfig struct {
	From   StringList           `yaml:"from,omitempty"`
	To     string               `yaml:"to"`
	Fields map[string]FieldSpec `yaml:"fields"`
}

type FieldSpec struct {
	From       StringList  `yaml:"from,omitempty"`
	As         string      `yaml:"as,omitempty"`
	Transforms []Transform `yaml:"transforms,omitempty"`
	Const      any         `yaml:"const,omitempty"`
	Template   string      `yaml:"template,omitempty"`
}

type WhenConfig struct {
	Condition string      `yaml:"condition"`
	Then      WhenAction  `yaml:"then"`
	Else      *WhenAction `yaml:"else,omitempty"`
}

type WhenAction struct {
	Error   string `yaml:"error,omitempty"`
	Message string `yaml:"message,omitempty"`
}

type ForeachConfig struct {
	From StringList `yaml:"from"`
	As   string     `yaml:"as"`
	Do   []Step     `yaml:"do"`
	Out  string     `yaml:"out,omitempty"`
}

type SignConfig struct {
	As        string      `yaml:"as"`
	Algorithm string      `yaml:"algorithm"`
	Value     string      `yaml:"value,omitempty"`
	Key       string      `yaml:"key,omitempty"`
	Params    []SignParam `yaml:"params,omitempty"`
	Separator string      `yaml:"separator,omitempty"`
	Sort      bool        `yaml:"sort,omitempty"`
	Encoding  string      `yaml:"encoding,omitempty"`
}

type SignParam struct {
	Name  string `yaml:"name"`
	Value any    `yaml:"value"`
}

type AssertConfig struct {
	Status         int      `yaml:"status,omitempty"`
	ContentType    string   `yaml:"content_type,omitempty"`
	Magic          string   `yaml:"magic,omitempty"`
	TextStartsWith string   `yaml:"text_starts_with,omitempty"`
	TextContains   string   `yaml:"text_contains,omitempty"`
	JSONPaths      []string `yaml:"json_paths,omitempty"`
	OnFail         string   `yaml:"on_fail,omitempty"`
}

type RaiseConfig struct {
	Error   string `yaml:"error"`
	Message string `yaml:"message,omitempty"`
}

type FixtureSpec struct {
	Path        string `yaml:"path"`
	Status      int    `yaml:"status,omitempty"`
	ContentType string `yaml:"content_type,omitempty"`
}

type RuleTest struct {
	Name             string            `yaml:"name"`
	Section          string            `yaml:"section"`
	Input            map[string]any    `yaml:"input,omitempty"`
	Candidate        map[string]any    `yaml:"candidate,omitempty"`
	Fixtures         map[string]string `yaml:"fixtures,omitempty"`
	ExpectError      string            `yaml:"expect_error,omitempty"`
	ExpectCandidates *int              `yaml:"expect_candidates,omitempty"`
	ExpectLyrics     bool              `yaml:"expect_lyrics,omitempty"`
}

// StringList accepts either a scalar or a list of scalars (paths).
type StringList []string

func (s *StringList) UnmarshalYAML(n *yaml.Node) error {
	switch n.Kind {
	case yaml.ScalarNode:
		var v string
		if err := n.Decode(&v); err != nil {
			return err
		}
		*s = []string{v}
	case yaml.SequenceNode:
		var v []string
		if err := n.Decode(&v); err != nil {
			return err
		}
		*s = v
	default:
		return errors.New("expected scalar or list of scalars")
	}
	return nil
}

type replaceKV struct{ Old, New string }

// Transform accepts either a scalar op ("base64") or a single-key mapping
// ({"replace": {"a":"b"}}).
type Transform struct {
	Name         string
	Arg          any
	Replacements []replaceKV
	Pattern      string
	Group        int
	Mode         string
}

func (t *Transform) UnmarshalYAML(n *yaml.Node) error {
	switch n.Kind {
	case yaml.ScalarNode:
		t.Name = n.Value
	case yaml.MappingNode:
		if len(n.Content) != 2 {
			return errors.New("transform mapping must have exactly one op key")
		}
		t.Name = n.Content[0].Value
		arg := n.Content[1]
		switch t.Name {
		case "replace":
			if arg.Kind != yaml.MappingNode {
				return errors.New("replace expects a mapping of old: new")
			}
			for i := 0; i+1 < len(arg.Content); i += 2 {
				t.Replacements = append(t.Replacements, replaceKV{Old: arg.Content[i].Value, New: arg.Content[i+1].Value})
			}
		case "regex":
			if arg.Kind == yaml.ScalarNode {
				t.Pattern = arg.Value
			} else if arg.Kind == yaml.MappingNode {
				var raw struct {
					Pattern string `yaml:"pattern"`
					Group   int    `yaml:"group"`
				}
				if err := arg.Decode(&raw); err != nil {
					return err
				}
				t.Pattern, t.Group = raw.Pattern, raw.Group
			} else {
				return errors.New("regex expects a pattern or {pattern, group}")
			}
		case "base64":
			if arg.Kind == yaml.ScalarNode {
				t.Mode = arg.Value
			}
		case "split", "join":
			if arg.Kind != yaml.ScalarNode {
				return errors.New(t.Name + " expects a scalar separator")
			}
			t.Arg = arg.Value
		default:
			if err := arg.Decode(&t.Arg); err != nil {
				return err
			}
		}
	default:
		return errors.New("transform must be a scalar or mapping")
	}
	return nil
}

var supportedTransforms = map[string]bool{
	"trim": true, "lower": true, "upper": true, "base64": true, "base64_encode": true,
	"json": true, "json_encode": true, "urlencode": true, "strip_html": true,
	"ms_to_sec": true, "sec_to_ms": true, "clock_to_sec": true, "strip_bom": true, "replace": true,
	"default": true, "coalesce": true, "first_non_empty": true, "regex": true,
	"split": true, "join": true, "int": true, "string": true, "date": true, "bool": true,
}

var validAs = map[string]bool{"": true, "string": true, "int": true, "float": true, "list": true, "date": true, "bool": true}

func validErrorClass(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "schema_error", "risk_control", "header_error", "paywalled", "blocked", "no_result",
		"risk_or_schema", "header_or_risk", "schema_or_risk", "blocked_or_schema":
		return true
	}
	return false
}

func normalizeErrorClass(v string) providers.ErrorClass {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "risk_control", "risk_or_schema":
		return providers.ClassRisk
	case "header_error", "header_or_risk":
		return providers.ClassHeader
	case "paywalled":
		return providers.ClassPaywall
	case "blocked", "blocked_or_schema":
		return providers.ClassBlocked
	case "no_result":
		return providers.ClassNoResult
	case "schema_error", "schema_or_risk":
		return providers.ClassSchema
	default:
		return providers.ClassSchema
	}
}

// LoadFile parses one rule strictly. Any unknown field/verb/type is an error.
func LoadFile(path string) (*Rule, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var r Rule
	if err := dec.Decode(&r); err != nil {
		return nil, fmt.Errorf("yaml: %w", err)
	}
	// Reject a second YAML document; one file = one source.
	var extra any
	if err := dec.Decode(&extra); err == nil {
		return nil, errors.New("yaml: multiple documents are not allowed")
	}
	r.Path = path
	r.Dir = filepath.Dir(path)
	sum := sha256.Sum256(data)
	r.SHA = hex.EncodeToString(sum[:])
	if err := r.Validate(); err != nil {
		return nil, err
	}
	return &r, nil
}

var idRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

func (r *Rule) Validate() error {
	if r.Version != 1 {
		return fmt.Errorf("rule version must be 1 (got %d)", r.Version)
	}
	if !idRe.MatchString(r.ID) {
		return fmt.Errorf("invalid id %q", r.ID)
	}
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("name is required")
	}
	if r.RatePerSec <= 0 {
		return errors.New("rate_per_sec must be > 0")
	}
	if len(r.AllowedHosts) == 0 {
		return errors.New("allowed_hosts must not be empty")
	}
	for _, h := range r.AllowedHosts {
		h = strings.ToLower(strings.TrimSpace(h))
		if !validAllowedHost(h) {
			return fmt.Errorf("invalid allowed_hosts entry %q", h)
		}
	}
	seenCap := map[string]bool{}
	for _, c := range r.Capabilities {
		if c != "tags" && c != "cover" && c != "lyrics" {
			return fmt.Errorf("invalid capability %q", c)
		}
		if seenCap[c] {
			return fmt.Errorf("duplicate capability %q", c)
		}
		seenCap[c] = true
	}
	base := ""
	if r.BaseURL != "" {
		u, err := url.Parse(r.BaseURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
			return fmt.Errorf("invalid base_url %q", r.BaseURL)
		}
		if !r.hostAllowed(u.Hostname()) {
			return fmt.Errorf("base_url host %q is not in allowed_hosts", u.Hostname())
		}
		base = r.BaseURL
	}
	if r.Proxy != "" {
		u, err := url.Parse(r.Proxy)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return fmt.Errorf("invalid proxy URL")
		}
	}
	if len(r.Search) == 0 {
		return errors.New("search section is required")
	}
	asNames := map[string]bool{}
	for section, steps := range map[string][]Step{
		"search": r.Search, "detail": r.Detail, "album": r.Album, "album_search": r.AlbumSearch,
		"lyrics": r.Lyrics, "cover": r.Cover,
	} {
		for i, st := range steps {
			if err := validateStep(st, r, base, asNames); err != nil {
				return fmt.Errorf("%s[%d]: %w", section, i, err)
			}
		}
	}
	for as, f := range r.Fixtures {
		if as == "" {
			return errors.New("fixtures key must be an http `as` name")
		}
		if err := safeFixtureRel(f.Path); err != nil {
			return fmt.Errorf("fixtures[%s]: %w", as, err)
		}
	}
	for i, t := range r.Tests {
		if t.Section == "" {
			return fmt.Errorf("tests[%d]: section is required", i)
		}
		if !r.hasSection(t.Section) {
			return fmt.Errorf("tests[%d]: unknown section %q", i, t.Section)
		}
		if t.ExpectError != "" && !validErrorClass(t.ExpectError) {
			return fmt.Errorf("tests[%d]: unknown expect_error %q", i, t.ExpectError)
		}
		for as, p := range t.Fixtures {
			if as == "" {
				return fmt.Errorf("tests[%d]: fixture key must be an http `as` name", i)
			}
			if err := safeFixtureRel(p); err != nil {
				return fmt.Errorf("tests[%d].fixtures[%s]: %w", i, as, err)
			}
		}
	}
	return nil
}

func validAllowedHost(h string) bool {
	if h == "" || strings.ContainsAny(h, " /") || strings.Contains(h, "://") {
		return false
	}
	if strings.HasPrefix(h, "*.") {
		rest := h[2:]
		return rest != "" && !strings.Contains(rest, "*") && rest != "."
	}
	return !strings.Contains(h, "*")
}

func hostMatches(pattern, host string) bool {
	pattern, host = strings.ToLower(strings.TrimSpace(pattern)), strings.ToLower(host)
	if strings.HasPrefix(pattern, "*.") {
		return strings.HasSuffix(host, "."+pattern[2:]) && host != pattern[2:]
	}
	return pattern == host
}

func (r *Rule) hostAllowed(host string) bool {
	for _, h := range r.AllowedHosts {
		if hostMatches(h, host) {
			return true
		}
	}
	return false
}

// EffectiveCapabilities returns explicit YAML capabilities or a conservative
// inference for older rules. A rule with search is cover-capable by default
// because legacy rules returned cover_url from search; new tag-only rules must
// declare capabilities explicitly.
func (r *Rule) EffectiveCapabilities() []string {
	if len(r.Capabilities) > 0 {
		out := append([]string(nil), r.Capabilities...)
		return out
	}
	var out []string
	if len(r.Search) > 0 {
		out = append(out, "tags", "cover")
	}
	if len(r.Lyrics) > 0 {
		out = append(out, "lyrics")
	}
	if len(r.Cover) > 0 && !containsCap(out, "cover") {
		out = append(out, "cover")
	}
	return out
}

func containsCap(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

func (r *Rule) hasSection(name string) bool {
	switch name {
	case "search":
		return len(r.Search) > 0
	case "detail":
		return len(r.Detail) > 0
	case "album":
		return len(r.Album) > 0
	case "album_search":
		return len(r.AlbumSearch) > 0
	case "lyrics":
		return len(r.Lyrics) > 0
	case "cover":
		return len(r.Cover) > 0
	}
	return false
}

func validateStep(st Step, r *Rule, base string, asNames map[string]bool) error {
	n := 0
	for _, v := range []bool{st.HTTP != nil, st.Bind != nil, st.When != nil, st.Foreach != nil, st.Sign != nil, st.Assert != nil, st.Raise != nil} {
		if v {
			n++
		}
	}
	if n != 1 {
		return errors.New("step must contain exactly one verb")
	}
	switch {
	case st.HTTP != nil:
		h := st.HTTP
		if strings.TrimSpace(h.As) == "" {
			return errors.New("http.as is required")
		}
		if asNames[h.As] {
			return fmt.Errorf("duplicate http.as %q", h.As)
		}
		asNames[h.As] = true
		m := strings.ToUpper(h.Method)
		if m == "" {
			m = "GET"
		}
		switch m {
		case "GET", "POST", "PUT", "PATCH", "DELETE":
		default:
			return fmt.Errorf("unsupported method %q", h.Method)
		}
		if h.URL != "" && h.Path != "" {
			return errors.New("http.url and http.path are mutually exclusive")
		}
		if h.URL == "" && h.Path == "" {
			return errors.New("http requires url or path")
		}
		resp := strings.ToLower(h.Response)
		if resp == "" {
			resp = "json"
		}
		if resp != "json" && resp != "text" && resp != "bytes" {
			return fmt.Errorf("response must be json, text, or bytes (got %q)", h.Response)
		}
		if h.MaxBytes < 0 || h.TimeoutS < 0 || h.CacheTTLS < 0 {
			return errors.New("max_bytes/timeout_s/cache_ttl_s must be >= 0")
		}
		if h.assertUsesJSONPaths() && resp != "json" {
			return errors.New("json_paths assertion requires response: json")
		}
		if h.URL != "" {
			if strings.Contains(h.URL, "{{") {
				// Runtime-checked after template expansion.
			} else {
				u, err := url.Parse(h.URL)
				if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
					return fmt.Errorf("invalid http.url %q", h.URL)
				}
				if !r.hostAllowed(u.Hostname()) {
					return fmt.Errorf("http.url host %q is not in allowed_hosts", u.Hostname())
				}
			}
		} else {
			if h.BaseURL != "" {
				u, err := url.Parse(h.BaseURL)
				if err != nil || u.Host == "" || !r.hostAllowed(u.Hostname()) {
					return fmt.Errorf("http.base_url host is not in allowed_hosts")
				}
			} else if base == "" {
				return errors.New("relative http.path requires base_url")
			}
			if strings.Contains(h.Path, "://") {
				return fmt.Errorf("http.path must be a path, not an absolute URL: %q", h.Path)
			}
		}
		for k := range h.Headers {
			if strings.EqualFold(k, "Host") {
				return errors.New("http.headers may not override Host")
			}
		}
		for _, v := range h.Query {
			if err := checkTemplatesInValue(v); err != nil {
				return fmt.Errorf("query: %w", err)
			}
		}
		if h.Assert != nil {
			if err := validateAssert(h.Assert); err != nil {
				return err
			}
		}
	case st.Bind != nil:
		b := st.Bind
		if strings.TrimSpace(b.To) == "" {
			return errors.New("bind.to is required")
		}
		if len(b.Fields) == 0 {
			return errors.New("bind.fields is required")
		}
		for name, f := range b.Fields {
			if f.Const == nil && len(f.From) == 0 && f.Template == "" {
				return fmt.Errorf("bind.fields[%s]: one of from/const/template is required", name)
			}
			if f.Const != nil && (len(f.From) > 0 || f.Template != "") {
				return fmt.Errorf("bind.fields[%s]: from/const/template are mutually exclusive", name)
			}
			if !validAs[f.As] {
				return fmt.Errorf("bind.fields[%s]: invalid as %q", name, f.As)
			}
			if f.Template != "" {
				if err := ValidateTemplate(f.Template); err != nil {
					return fmt.Errorf("bind.fields[%s].template: %w", name, err)
				}
			}
			for _, tr := range f.Transforms {
				if err := validateTransform(tr); err != nil {
					return fmt.Errorf("bind.fields[%s]: %w", name, err)
				}
			}
		}
	case st.When != nil:
		if _, err := ParseCondition(st.When.Condition); err != nil {
			return fmt.Errorf("when.condition: %w", err)
		}
		if st.When.Then.Error == "" && st.When.Else == nil {
			return errors.New("when.then.error is required")
		}
		if st.When.Then.Error != "" && !validErrorClass(st.When.Then.Error) {
			return fmt.Errorf("unknown when.then.error %q", st.When.Then.Error)
		}
		if st.When.Else != nil {
			if st.When.Else.Error == "" || !validErrorClass(st.When.Else.Error) {
				return fmt.Errorf("invalid when.else.error %q", st.When.Else.Error)
			}
		}
	case st.Foreach != nil:
		f := st.Foreach
		if len(f.From) == 0 {
			return errors.New("foreach.from is required")
		}
		if strings.TrimSpace(f.As) == "" {
			return errors.New("foreach.as is required")
		}
		if len(f.Do) == 0 {
			return errors.New("foreach.do is required")
		}
		local := map[string]bool{}
		for as := range asNames {
			local[as] = true
		}
		for i, sub := range f.Do {
			if err := validateStep(sub, r, base, local); err != nil {
				return fmt.Errorf("foreach.do[%d]: %w", i, err)
			}
		}
	case st.Sign != nil:
		s := st.Sign
		if strings.TrimSpace(s.As) == "" {
			return errors.New("sign.as is required")
		}
		switch strings.ToLower(s.Algorithm) {
		case "md5", "sha1", "sha256", "hmac_sha1", "hmac_sha256", "base64", "urlencode", "hex":
		default:
			return fmt.Errorf("unsupported sign algorithm %q", s.Algorithm)
		}
		if s.Value != "" {
			if err := ValidateTemplate(s.Value); err != nil {
				return fmt.Errorf("sign.value: %w", err)
			}
		}
		for _, p := range s.Params {
			if err := ValidateTemplate(fmt.Sprint(p.Value)); err != nil {
				return fmt.Errorf("sign.params[%s]: %w", p.Name, err)
			}
		}
	case st.Assert != nil:
		if err := validateAssert(st.Assert); err != nil {
			return err
		}
	case st.Raise != nil:
		if !validErrorClass(st.Raise.Error) {
			return fmt.Errorf("unknown raise.error %q", st.Raise.Error)
		}
	}
	return nil
}

func (h *HTTPConfig) assertUsesJSONPaths() bool {
	return h.Assert != nil && len(h.Assert.JSONPaths) > 0
}

func validateAssert(a *AssertConfig) error {
	if a.OnFail != "" && !validErrorClass(a.OnFail) {
		return fmt.Errorf("unknown assert.on_fail %q", a.OnFail)
	}
	if a.Status < 0 || a.Status > 599 {
		return fmt.Errorf("invalid assert.status %d", a.Status)
	}
	if a.Magic != "" {
		m := strings.ToLower(strings.TrimSpace(a.Magic))
		if m != "jpeg" && m != "jpg" && m != "png" && m != "webp" && m != "gif" {
			if _, err := hex.DecodeString(m); err != nil {
				return fmt.Errorf("invalid assert.magic %q", a.Magic)
			}
		}
	}
	for _, p := range a.JSONPaths {
		if strings.TrimSpace(p) == "" {
			return errors.New("assert.json_paths contains an empty path")
		}
	}
	return nil
}

func validateTransform(t Transform) error {
	if !supportedTransforms[t.Name] {
		return fmt.Errorf("unknown transform %q", t.Name)
	}
	switch t.Name {
	case "regex":
		if t.Pattern == "" {
			return errors.New("regex requires a pattern")
		}
		if _, err := regexp.Compile(t.Pattern); err != nil {
			return fmt.Errorf("invalid regex: %w", err)
		}
	case "replace":
		if len(t.Replacements) == 0 {
			return errors.New("replace requires at least one mapping")
		}
	}
	return nil
}

func safeFixtureRel(p string) error {
	if p == "" {
		return errors.New("fixture path is empty")
	}
	if filepath.IsAbs(p) {
		return errors.New("fixture path must be relative to the rule directory")
	}
	clean := filepath.Clean(p)
	if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return errors.New("fixture path escapes the rule directory")
	}
	return nil
}

// LoadSecrets reads a simple secrets YAML: top-level cookie_ref: value or a
// nested `cookies:` mapping. Values are never logged or stored in the DB.
func LoadSecrets(path string) (map[string]string, error) {
	out := map[string]string{}
	if path == "" {
		return out, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return out, nil
		}
		return nil, err
	}
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("secrets yaml: %w", err)
	}
	if len(root.Content) == 0 || root.Content[0].Kind != yaml.MappingNode {
		return out, nil
	}
	m := root.Content[0]
	for i := 0; i+1 < len(m.Content); i += 2 {
		k := m.Content[i].Value
		v := m.Content[i+1]
		if k == "cookies" && v.Kind == yaml.MappingNode {
			for j := 0; j+1 < len(v.Content); j += 2 {
				var s string
				if v.Content[j+1].Decode(&s) == nil {
					out[v.Content[j].Value] = s
				}
			}
			continue
		}
		var s string
		if v.Decode(&s) == nil {
			out[k] = s
		}
	}
	return out, nil
}

// RuleError is an invalid source; callers must disable only this source.
type RuleError struct {
	ID   string
	Path string
	Err  error
}

func (e RuleError) Error() string {
	if e.Path != "" {
		return fmt.Sprintf("%s: %v", e.Path, e.Err)
	}
	return e.Err.Error()
}

// LoadAll loads every top-level *.yaml/*.yml in dir. Invalid files are
// returned as RuleErrors and do not prevent other sources from loading.
func LoadAll(dir, secretsFile string) ([]*Rule, []RuleError) {
	secrets, _ := LoadSecrets(secretsFile)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, []RuleError{{Path: dir, Err: err}}
	}
	var paths []string
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if ext != ".yaml" && ext != ".yml" {
			continue
		}
		paths = append(paths, filepath.Join(dir, e.Name()))
	}
	sortStrings(paths)
	var rules []*Rule
	var errs []RuleError
	seen := map[string]string{}
	for _, p := range paths {
		r, err := LoadFile(p)
		if err != nil {
			id := strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
			errs = append(errs, RuleError{ID: id, Path: p, Err: err})
			continue
		}
		if r.CookieRef != "" {
			r.Cookie = secrets[r.CookieRef]
		}
		if prev, ok := seen[r.ID]; ok {
			errs = append(errs, RuleError{ID: r.ID, Path: p, Err: fmt.Errorf("duplicate rule id %q (also %s)", r.ID, prev)})
			continue
		}
		seen[r.ID] = p
		rules = append(rules, r)
	}
	return rules, errs
}

func sortStrings(a []string) {
	for i := 1; i < len(a); i++ {
		for j := i; j > 0 && a[j] < a[j-1]; j-- {
			a[j], a[j-1] = a[j-1], a[j]
		}
	}
}

// Unused helper kept to make the primitives available to future sign shapes.
func hashParts(algo, key string, parts []string) []byte {
	joined := strings.Join(parts, "")
	switch strings.ToLower(algo) {
	case "md5":
		h := md5sum([]byte(joined))
		return h
	case "sha1":
		h := sha1.Sum([]byte(joined))
		return h[:]
	case "sha256":
		h := sha256.Sum256([]byte(joined))
		return h[:]
	case "hmac_sha256":
		h := hmac256([]byte(key), []byte(joined))
		return h
	case "hmac_sha1":
		h := hmac1([]byte(key), []byte(joined))
		return h
	}
	return nil
}
