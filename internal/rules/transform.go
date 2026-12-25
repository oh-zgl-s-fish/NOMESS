package rules

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"math"
	"regexp"
	"strings"
	"time"
)

func ApplyTransforms(v any, ts []Transform, env map[string]any) (any, error) {
	var err error
	for _, t := range ts {
		v, err = ApplyTransform(v, t, env)
		if err != nil {
			return nil, err
		}
	}
	return v, nil
}

func ApplyTransform(v any, t Transform, env map[string]any) (any, error) {
	switch t.Name {
	case "trim":
		return strings.TrimSpace(mustString(v)), nil
	case "lower":
		return strings.ToLower(mustString(v)), nil
	case "upper":
		return strings.ToUpper(mustString(v)), nil
	case "strip_bom":
		return strings.TrimPrefix(mustString(v), "\ufeff"), nil
	case "base64", "base64_encode":
		s := mustString(v)
		if t.Name == "base64_encode" || t.Mode == "encode" {
			return base64.StdEncoding.EncodeToString([]byte(s)), nil
		}
		for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
			if b, err := enc.DecodeString(strings.TrimSpace(s)); err == nil {
				return string(b), nil
			}
		}
		return nil, fmt.Errorf("base64: invalid input")
	case "json":
		var x any
		if err := json.Unmarshal([]byte(mustString(v)), &x); err != nil {
			return nil, fmt.Errorf("json: %w", err)
		}
		return x, nil
	case "json_encode":
		b, err := json.Marshal(v)
		if err != nil {
			return nil, fmt.Errorf("json_encode: %w", err)
		}
		return string(b), nil
	case "urlencode":
		return urlQueryEscape(mustString(v)), nil
	case "strip_html":
		return html.UnescapeString(stripHTMLRe.ReplaceAllString(mustString(v), "")), nil
	case "ms_to_sec":
		f, ok := toFloat(v)
		if !ok {
			return nil, fmt.Errorf("ms_to_sec: not numeric")
		}
		return int64(f / 1000), nil
	case "sec_to_ms":
		f, ok := toFloat(v)
		if !ok {
			return nil, fmt.Errorf("sec_to_ms: not numeric")
		}
		return int64(math.Round(f * 1000)), nil
	case "clock_to_sec":
		return clockToSec(mustString(v))
	case "replace":
		s := mustString(v)
		for _, r := range t.Replacements {
			s = strings.ReplaceAll(s, r.Old, r.New)
		}
		return s, nil
	case "default":
		if isZeroValue(v) {
			return t.Arg, nil
		}
		return v, nil
	case "coalesce", "first_non_empty":
		if !isZeroValue(v) {
			return v, nil
		}
		arg, ok := t.Arg.(string)
		if !ok || arg == "" {
			return v, nil
		}
		if x, ok := GetPath(env, arg); ok {
			return x, nil
		}
		return v, nil
	case "regex":
		re, err := regexp.Compile(t.Pattern)
		if err != nil {
			return nil, err
		}
		m := re.FindStringSubmatch(mustString(v))
		if m == nil {
			return "", nil
		}
		g := t.Group
		if g < 0 || g >= len(m) {
			return "", nil
		}
		return m[g], nil
	case "split":
		sep := mustString(t.Arg)
		if sep == "" {
			return []string{mustString(v)}, nil
		}
		return strings.Split(mustString(v), sep), nil
	case "join":
		sep := mustString(t.Arg)
		xs, err := toList(v)
		if err != nil {
			return nil, err
		}
		return strings.Join(xs, sep), nil
	case "int":
		n, err := toInt(v)
		if err != nil {
			return nil, err
		}
		return n, nil
	case "string":
		return mustString(v), nil
	case "bool":
		return toBool(v)
	case "date":
		return toDate(v, mustString(t.Arg))
	}
	return nil, fmt.Errorf("unknown transform %q", t.Name)
}

var stripHTMLRe = regexp.MustCompile(`(?s)<[^>]*>`)

func isZeroValue(v any) bool {
	if v == nil {
		return true
	}
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x) == ""
	case []any:
		return len(x) == 0
	case []string:
		return len(x) == 0
	}
	return false
}

func mustString(v any) string {
	s, err := stringify(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return s
}

func toInt(v any) (int64, error) {
	switch x := v.(type) {
	case int:
		return int64(x), nil
	case int64:
		return x, nil
	case int32:
		return int64(x), nil
	case float64:
		return int64(x), nil
	case float32:
		return int64(x), nil
	case uint64:
		return int64(x), nil
	case json.Number:
		return x.Int64()
	case string:
		s := strings.TrimSpace(x)
		var n int64
		if _, err := fmt.Sscan(s, &n); err != nil {
			return 0, fmt.Errorf("int: %w", err)
		}
		return n, nil
	case bool:
		if x {
			return 1, nil
		}
		return 0, nil
	}
	return 0, fmt.Errorf("int: unsupported value %T", v)
}

func toBool(v any) (bool, error) {
	switch x := v.(type) {
	case bool:
		return x, nil
	case string:
		switch strings.ToLower(strings.TrimSpace(x)) {
		case "true", "1", "yes":
			return true, nil
		case "false", "0", "no", "":
			return false, nil
		}
	case float64:
		return x != 0, nil
	case int:
		return x != 0, nil
	case int64:
		return x != 0, nil
	}
	return false, fmt.Errorf("bool: unsupported value %T", v)
}

func toList(v any) ([]string, error) {
	switch x := v.(type) {
	case nil:
		return []string{}, nil
	case []string:
		return append([]string(nil), x...), nil
	case []any:
		out := make([]string, 0, len(x))
		for _, e := range x {
			out = append(out, mustString(e))
		}
		return out, nil
	case []map[string]any:
		out := make([]string, 0, len(x))
		for _, e := range x {
			out = append(out, mustString(e))
		}
		return out, nil
	default:
		// as:list on a scalar (e.g. a source that returns one artist string)
		return []string{mustString(x)}, nil
	}
}

func clockToSec(s string) (int64, error) {
	s = strings.TrimSpace(s)
	parts := strings.Split(s, ":")
	if len(parts) != 2 && len(parts) != 3 {
		return 0, fmt.Errorf("clock_to_sec: invalid clock %q", s)
	}
	var total int64
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			return 0, fmt.Errorf("clock_to_sec: invalid clock %q", s)
		}
		var n int64
		if _, err := fmt.Sscan(p, &n); err != nil || n < 0 {
			return 0, fmt.Errorf("clock_to_sec: invalid clock %q", s)
		}
		total = total*60 + n
	}
	return total, nil
}

func toDate(v any, layout string) (string, error) {
	if s, ok := v.(string); ok {
		s = strings.TrimSpace(s)
		if s == "" {
			return "", nil
		}
		// Already a date/time string: take the first 10 chars when plausible.
		if len(s) >= 10 && s[4] == '-' && s[7] == '-' {
			if _, err := time.Parse("2006-01-02", s[:10]); err == nil {
				return s[:10], nil
			}
		}
		for _, l := range []string{"2006-01-02 15:04:05", "2006-01-02T15:04:05Z07:00", "2006/01/02", "20060102"} {
			if t, err := time.Parse(l, s); err == nil {
				return t.Format("2006-01-02"), nil
			}
		}
		if layout != "" {
			if t, err := time.Parse(layout, s); err == nil {
				return t.Format("2006-01-02"), nil
			}
		}
		if n, err := toInt(s); err == nil {
			return epochDate(n), nil
		}
		return "", fmt.Errorf("date: cannot parse %q", s)
	}
	f, ok := toFloat(v)
	if !ok {
		return "", fmt.Errorf("date: unsupported value %T", v)
	}
	return epochDate(int64(f)), nil
}

func epochDate(n int64) string {
	if n > 1e12 {
		return time.UnixMilli(n).UTC().Format("2006-01-02")
	}
	return time.Unix(n, 0).UTC().Format("2006-01-02")
}

func evalAs(v any, as string) (any, error) {
	switch as {
	case "", "string":
		return mustString(v), nil
	case "int":
		n, err := toInt(v)
		if err != nil {
			return nil, err
		}
		return n, nil
	case "float":
		f, ok := toFloat(v)
		if !ok {
			return nil, fmt.Errorf("float: not numeric")
		}
		return f, nil
	case "list":
		xs, err := toList(v)
		if err != nil {
			return nil, err
		}
		out := make([]any, 0, len(xs))
		for _, x := range xs {
			out = append(out, x)
		}
		return out, nil
	case "date":
		return toDate(v, "")
	case "bool":
		return toBool(v)
	}
	return nil, fmt.Errorf("unknown as type %q", as)
}

// urlQueryEscape is kept in one place so transform tests can pin behavior.
func urlQueryEscape(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_' || c == '.' || c == '~' {
			b.WriteByte(c)
		} else {
			b.WriteByte('%')
			b.WriteByte(hex[c>>4])
			b.WriteByte(hex[c&0x0f])
		}
	}
	return b.String()
}
