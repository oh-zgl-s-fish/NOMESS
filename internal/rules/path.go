package rules

import (
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

type pathSeg struct {
	key      string
	idx      int
	isIndex  bool
	wildcard bool
}

func parsePath(p string) ([]pathSeg, error) {
	p = strings.TrimSpace(p)
	if p == "" {
		return nil, fmt.Errorf("empty path")
	}
	var segs []pathSeg
	i := 0
	for i < len(p) {
		for i < len(p) && p[i] == '.' {
			i++
		}
		if i >= len(p) {
			break
		}
		start := i
		for i < len(p) && p[i] != '.' && p[i] != '[' {
			i++
		}
		key := p[start:i]
		if key == "" && (i >= len(p) || p[i] != '[') {
			return nil, fmt.Errorf("empty path segment in %q", p)
		}
		seg := pathSeg{key: key}
		for i < len(p) && p[i] == '[' {
			j := strings.IndexByte(p[i:], ']')
			if j < 0 {
				return nil, fmt.Errorf("unclosed bracket in %q", p)
			}
			j += i
			inner := p[i+1 : j]
			if inner == "*" {
				seg.wildcard = true
			} else {
				n, err := strconv.Atoi(inner)
				if err != nil || n < 0 {
					return nil, fmt.Errorf("invalid index [%s] in %q", inner, p)
				}
				seg.idx = n
				seg.isIndex = true
			}
			i = j + 1
		}
		segs = append(segs, seg)
		if i < len(p) && p[i] != '.' {
			return nil, fmt.Errorf("unexpected character in path %q", p)
		}
	}
	if len(segs) == 0 {
		return nil, fmt.Errorf("empty path")
	}
	return segs, nil
}

// GetPath resolves the whitelisted path syntax (field, [index], [*]). A
// wildcard returns []any even if only one value matched.
func GetPath(root any, path string) (any, bool) {
	segs, err := parsePath(path)
	if err != nil {
		return nil, false
	}
	cur := []any{root}
	multi := false
	for _, seg := range segs {
		var next []any
		for _, v := range cur {
			if seg.key != "" {
				mv, ok := asMap(v)
				if !ok {
					continue
				}
				v, ok = mv[seg.key]
				if !ok {
					continue
				}
			}
			if seg.wildcard {
				multi = true
				if arr, ok := v.([]any); ok {
					next = append(next, arr...)
					continue
				}
				if s, ok := v.([]string); ok {
					for _, x := range s {
						next = append(next, x)
					}
					continue
				}
				next = append(next, v)
				continue
			}
			if seg.isIndex {
				if arr, ok := v.([]any); ok {
					if seg.idx >= 0 && seg.idx < len(arr) {
						next = append(next, arr[seg.idx])
					}
					continue
				}
				if arr, ok := v.([]string); ok {
					if seg.idx >= 0 && seg.idx < len(arr) {
						next = append(next, arr[seg.idx])
					}
					continue
				}
				continue
			}
			next = append(next, v)
		}
		cur = next
		if len(cur) == 0 {
			return nil, false
		}
	}
	if multi || len(cur) > 1 {
		return cur, true
	}
	return cur[0], true
}

func asMap(v any) (map[string]any, bool) {
	switch m := v.(type) {
	case map[string]any:
		return m, true
	case map[string]string:
		out := make(map[string]any, len(m))
		for k, v := range m {
			out[k] = v
		}
		return out, true
	case map[any]any:
		out := make(map[string]any, len(m))
		for k, v := range m {
			out[fmt.Sprint(k)] = v
		}
		return out, true
	}
	return nil, false
}

var templateRe = regexp.MustCompile(`\{\{\s*([^{}]+?)\s*\}\}`)

// ValidateTemplate refuses unbalanced braces and non-path expressions.
func ValidateTemplate(tpl string) error {
	if strings.Count(tpl, "{{") != strings.Count(tpl, "}}") {
		return fmt.Errorf("unbalanced template braces")
	}
	matches := templateRe.FindAllStringSubmatchIndex(tpl, -1)
	for _, m := range matches {
		expr := strings.TrimSpace(tpl[m[2]:m[3]])
		if _, err := parsePath(expr); err != nil {
			return fmt.Errorf("invalid template expression %q", expr)
		}
	}
	// Anything left between a "{{" that was not a valid match is suspicious.
	left := templateRe.ReplaceAllString(tpl, "")
	if strings.Contains(left, "{{") || strings.Contains(left, "}}") {
		return fmt.Errorf("invalid or nested template expression")
	}
	return nil
}

func RenderTemplate(tpl string, ctx map[string]any) (string, error) {
	if err := ValidateTemplate(tpl); err != nil {
		return "", err
	}
	var firstErr error
	out := templateRe.ReplaceAllStringFunc(tpl, func(s string) string {
		if firstErr != nil {
			return ""
		}
		m := templateRe.FindStringSubmatch(s)
		if len(m) < 2 {
			return ""
		}
		v, ok := GetPath(ctx, strings.TrimSpace(m[1]))
		if !ok {
			firstErr = fmt.Errorf("template variable not found: %s", strings.TrimSpace(m[1]))
			return ""
		}
		sv, err := stringify(v)
		if err != nil {
			firstErr = err
			return ""
		}
		return sv
	})
	if firstErr != nil {
		return "", firstErr
	}
	return out, nil
}

func checkTemplatesInValue(v any) error {
	switch x := v.(type) {
	case string:
		// Values are rendered as templates at runtime; a plain literal is fine.
		if strings.Contains(x, "{{") || strings.Contains(x, "}}") {
			return ValidateTemplate(x)
		}
	case []any:
		for _, e := range x {
			if err := checkTemplatesInValue(e); err != nil {
				return err
			}
		}
	case map[string]any:
		for _, e := range x {
			if err := checkTemplatesInValue(e); err != nil {
				return err
			}
		}
	}
	return nil
}

func stringify(v any) (string, error) {
	switch x := v.(type) {
	case nil:
		return "", nil
	case string:
		return x, nil
	case []byte:
		return string(x), nil
	case bool:
		if x {
			return "true", nil
		}
		return "false", nil
	case float64:
		if x == float64(int64(x)) {
			return strconv.FormatInt(int64(x), 10), nil
		}
		return strconv.FormatFloat(x, 'f', -1, 64), nil
	case float32:
		return strconv.FormatFloat(float64(x), 'f', -1, 32), nil
	case int:
		return strconv.Itoa(x), nil
	case int64:
		return strconv.FormatInt(x, 10), nil
	case int32:
		return strconv.FormatInt(int64(x), 10), nil
	case uint64:
		return strconv.FormatUint(x, 10), nil
	case []any:
		parts := make([]string, 0, len(x))
		for _, e := range x {
			sv, err := stringify(e)
			if err != nil {
				return "", err
			}
			parts = append(parts, sv)
		}
		return strings.Join(parts, ","), nil
	case []string:
		return strings.Join(x, ","), nil
	default:
		return fmt.Sprint(x), nil
	}
}

// --- condition expression parser -----------------------------------------

type condToken struct {
	kind string // ident, number, string, op, lparen, rparen, bool, null, and, or, not
	text string
	num  float64
	b    bool
}

func tokenizeCondition(s string) ([]condToken, error) {
	var out []condToken
	i := 0
	for i < len(s) {
		c := s[i]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			i++
			continue
		}
		switch c {
		case '(':
			out = append(out, condToken{kind: "lparen", text: "("})
			i++
		case ')':
			out = append(out, condToken{kind: "rparen", text: ")"})
			i++
		default:
			if c == '=' || c == '!' || c == '<' || c == '>' {
				op := string(c)
				if i+1 < len(s) && s[i+1] == '=' {
					op += "="
					i += 2
				} else {
					if c == '=' || c == '!' {
						return nil, fmt.Errorf("unsupported operator %q (use == or !=)", string(c))
					}
					i++
				}
				if op != "==" && op != "!=" && op != "<=" && op != ">=" && op != "<" && op != ">" {
					return nil, fmt.Errorf("unsupported operator %q", op)
				}
				out = append(out, condToken{kind: "op", text: op})
				continue
			}
			if c == '\'' || c == '"' {
				q := c
				i++
				var b strings.Builder
				for i < len(s) && s[i] != q {
					if s[i] == '\\' && i+1 < len(s) {
						i++
					}
					b.WriteByte(s[i])
					i++
				}
				if i >= len(s) {
					return nil, fmt.Errorf("unterminated string literal")
				}
				i++
				out = append(out, condToken{kind: "string", text: b.String()})
				continue
			}
			if (c == '-' || c == '+') && i+1 < len(s) && (unicode.IsDigit(rune(s[i+1])) || s[i+1] == '.') {
				start := i
				i++
				for i < len(s) && (unicode.IsDigit(rune(s[i])) || s[i] == '.') {
					i++
				}
				n, err := strconv.ParseFloat(s[start:i], 64)
				if err != nil {
					return nil, fmt.Errorf("invalid number %q", s[start:i])
				}
				out = append(out, condToken{kind: "number", text: s[start:i], num: n})
				continue
			}
			if unicode.IsDigit(rune(c)) {
				start := i
				for i < len(s) && (unicode.IsDigit(rune(s[i])) || s[i] == '.') {
					i++
				}
				n, err := strconv.ParseFloat(s[start:i], 64)
				if err != nil {
					return nil, fmt.Errorf("invalid number %q", s[start:i])
				}
				out = append(out, condToken{kind: "number", text: s[start:i], num: n})
				continue
			}
			// Identifiers/paths; stop at operators/parens/space.
			start := i
			for i < len(s) {
				c2 := s[i]
				if c2 == ' ' || c2 == '\t' || c2 == '\n' || c2 == '\r' || c2 == '(' || c2 == ')' || c2 == '=' || c2 == '!' || c2 == '<' || c2 == '>' {
					break
				}
				i++
			}
			word := s[start:i]
			if word == "" {
				return nil, fmt.Errorf("unexpected character %q", string(c))
			}
			lower := strings.ToLower(word)
			switch lower {
			case "and":
				out = append(out, condToken{kind: "and", text: word})
			case "or":
				out = append(out, condToken{kind: "or", text: word})
			case "not":
				out = append(out, condToken{kind: "not", text: word})
			case "true":
				out = append(out, condToken{kind: "bool", text: word, b: true})
			case "false":
				out = append(out, condToken{kind: "bool", text: word, b: false})
			case "null", "nil":
				out = append(out, condToken{kind: "null", text: word})
			default:
				if _, err := parsePath(word); err != nil {
					return nil, fmt.Errorf("invalid identifier %q: %w", word, err)
				}
				out = append(out, condToken{kind: "ident", text: word})
			}
		}
	}
	return out, nil
}

type condNode struct {
	op    string // or, and, not, cmp
	left  *condNode
	right *condNode
	path  string
	lit   *condToken
	cmp   string
}

type condParser struct {
	toks []condToken
	pos  int
}

func ParseCondition(s string) (*condNode, error) {
	if strings.TrimSpace(s) == "" {
		return nil, fmt.Errorf("empty condition")
	}
	toks, err := tokenizeCondition(s)
	if err != nil {
		return nil, err
	}
	p := &condParser{toks: toks}
	n, err := p.parseOr()
	if err != nil {
		return nil, err
	}
	if p.pos != len(p.toks) {
		return nil, fmt.Errorf("unexpected token %q", p.toks[p.pos].text)
	}
	return n, nil
}

func (p *condParser) peek() *condToken {
	if p.pos >= len(p.toks) {
		return nil
	}
	return &p.toks[p.pos]
}
func (p *condParser) take() condToken {
	t := p.toks[p.pos]
	p.pos++
	return t
}

func (p *condParser) parseOr() (*condNode, error) {
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}
	for p.peek() != nil && p.peek().kind == "or" {
		p.take()
		right, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		left = &condNode{op: "or", left: left, right: right}
	}
	return left, nil
}

func (p *condParser) parseAnd() (*condNode, error) {
	left, err := p.parseNot()
	if err != nil {
		return nil, err
	}
	for p.peek() != nil && p.peek().kind == "and" {
		p.take()
		right, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		left = &condNode{op: "and", left: left, right: right}
	}
	return left, nil
}

func (p *condParser) parseNot() (*condNode, error) {
	if p.peek() != nil && p.peek().kind == "not" {
		p.take()
		child, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		return &condNode{op: "not", left: child}, nil
	}
	return p.parsePrimary()
}

func (p *condParser) parsePrimary() (*condNode, error) {
	t := p.peek()
	if t == nil {
		return nil, fmt.Errorf("unexpected end of condition")
	}
	if t.kind == "lparen" {
		p.take()
		n, err := p.parseOr()
		if err != nil {
			return nil, err
		}
		if p.peek() == nil || p.peek().kind != "rparen" {
			return nil, fmt.Errorf("missing closing parenthesis")
		}
		p.take()
		return n, nil
	}
	operand := func() (*condNode, error) {
		tt := p.peek()
		if tt == nil {
			return nil, fmt.Errorf("expected operand")
		}
		switch tt.kind {
		case "ident":
			p.take()
			return &condNode{op: "operand", path: tt.text}, nil
		case "number", "string", "bool", "null":
			p.take()
			c := *tt
			return &condNode{op: "operand", lit: &c}, nil
		default:
			return nil, fmt.Errorf("expected operand, got %q", tt.text)
		}
	}
	left, err := operand()
	if err != nil {
		return nil, err
	}
	if p.peek() != nil && p.peek().kind == "op" {
		op := p.take().text
		right, err := operand()
		if err != nil {
			return nil, err
		}
		return &condNode{op: "cmp", left: left, right: right, cmp: op}, nil
	}
	return left, nil
}

// EvalCondition evaluates the parsed AST. Missing paths act as zero values of
// the other operand's type for comparisons, so absent optional counters like
// subcode do not read as a risk-control condition.
func EvalCondition(n *condNode, env map[string]any) (bool, error) {
	if n == nil {
		return false, fmt.Errorf("nil condition")
	}
	switch n.op {
	case "or":
		l, err := EvalCondition(n.left, env)
		if err != nil {
			return false, err
		}
		if l {
			return true, nil
		}
		return EvalCondition(n.right, env)
	case "and":
		l, err := EvalCondition(n.left, env)
		if err != nil {
			return false, err
		}
		if !l {
			return false, nil
		}
		return EvalCondition(n.right, env)
	case "not":
		l, err := EvalCondition(n.left, env)
		if err != nil {
			return false, err
		}
		return !l, nil
	case "operand":
		v, _ := condOperand(n, env)
		return truthy(v), nil
	case "cmp":
		lv, lfound := condOperand(n.left, env)
		rv, rfound := condOperand(n.right, env)
		if !lfound {
			lv = nil
		}
		if !rfound {
			rv = nil
		}
		return compareValues(lv, rv, n.cmp), nil
	}
	return false, fmt.Errorf("unknown condition node %q", n.op)
}

func condOperand(n *condNode, env map[string]any) (any, bool) {
	if n == nil {
		return nil, false
	}
	if n.lit != nil {
		switch n.lit.kind {
		case "number":
			return n.lit.num, true
		case "string":
			return n.lit.text, true
		case "bool":
			return n.lit.b, true
		case "null":
			return nil, true
		}
	}
	if n.path != "" {
		return GetPath(env, n.path)
	}
	return nil, false
}

func truthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case string:
		return x != ""
	case float64:
		return x != 0
	case int:
		return x != 0
	case int64:
		return x != 0
	case []any:
		return len(x) > 0
	}
	return true
}

func compareValues(l, r any, op string) bool {
	if l == nil || r == nil {
		// Coerce missing/None to the other side's zero value.
		if r != nil {
			switch r.(type) {
			case string:
				l = ""
			case bool:
				l = false
			case float64, float32, int, int64, uint64:
				l = float64(0)
			}
		} else if l != nil {
			switch l.(type) {
			case string:
				r = ""
			case bool:
				r = false
			case float64, float32, int, int64, uint64:
				r = float64(0)
			}
		}
	}
	if l == nil || r == nil {
		if op == "==" {
			return l == nil && r == nil
		}
		if op == "!=" {
			return !(l == nil && r == nil)
		}
		return false
	}
	lf, lok := toFloat(l)
	rf, rok := toFloat(r)
	if lok && rok {
		switch op {
		case "==":
			return lf == rf
		case "!=":
			return lf != rf
		case "<":
			return lf < rf
		case "<=":
			return lf <= rf
		case ">":
			return lf > rf
		case ">=":
			return lf >= rf
		}
		return false
	}
	ls, lok := l.(string)
	rs, rok := r.(string)
	if lok && rok {
		switch op {
		case "==":
			return ls == rs
		case "!=":
			return ls != rs
		case "<":
			return ls < rs
		case "<=":
			return ls <= rs
		case ">":
			return ls > rs
		case ">=":
			return ls >= rs
		}
		return false
	}
	lb, lok := l.(bool)
	rb, rok := r.(bool)
	if lok && rok {
		switch op {
		case "==":
			return lb == rb
		case "!=":
			return lb != rb
		}
		return false
	}
	if op == "==" {
		return reflect.DeepEqual(l, r)
	}
	if op == "!=" {
		return !reflect.DeepEqual(l, r)
	}
	return false
}

func toFloat(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case float32:
		return float64(x), true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	case int32:
		return float64(x), true
	case uint64:
		return float64(x), true
	case uint:
		return float64(x), true
	case string:
		// Conditions compare JSON strings as strings; do not coerce arbitrary
		// string values (e.g. code "000000") to numbers.
		return 0, false
	}
	return 0, false
}
