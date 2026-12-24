//go:build nutria_experimental_jsonpath

package compiler

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	jpPathLimit  = 4096
	jpPlanLimit  = 256
	jpDepthLimit = 64
	jpIndexLimit = int64(9007199254740991)
)

type jsonPath struct {
	root     bool
	segments []jpSegment
	singular bool
	cost     int
}
type jpSegment struct {
	descendant bool
	selectors  []jpSelector
}
type jpSelector struct {
	kind                    byte // n=name, i=index, *=wildcard, :=slice, ?=filter
	name                    string
	index, start, end, step int64
	startSet, endSet        bool
	filter                  *jpExpr
}
type jpExpr struct {
	op          string
	left, right *jpExpr
	path        *jsonPath
	literal     any
}
type jpParseError struct {
	message string
	limit   bool
}
type jpParser struct {
	s               string
	i, nodes, depth int
}

func parseJSONPath(s string) (plan *jsonPath, err *jpParseError) {
	defer func() {
		if x := recover(); x != nil {
			if e, ok := x.(*jpParseError); ok {
				plan, err = nil, e
			} else {
				panic(x)
			}
		}
	}()
	p := &jpParser{s: s}
	if len(s) > jpPathLimit {
		p.limit("path exceeds 4096 bytes")
	}
	if !utf8.ValidString(s) {
		p.bad("invalid UTF-8")
	}
	// Keep a tiny substring of a large guest string from retaining its backing allocation.
	p.s = strings.Clone(s)
	plan = p.path(false)
	if p.i != len(s) {
		p.bad("unexpected trailing input")
	}
	plan.cost = p.nodes + len(s)
	return plan, nil
}
func (p *jpParser) bad(msg string) {
	panic(&jpParseError{fmt.Sprintf("JSONPath at byte %d: %s", p.i, msg), false})
}
func (p *jpParser) limit(msg string) { panic(&jpParseError{msg, true}) }
func (p *jpParser) node() {
	p.nodes++
	if p.nodes > jpPlanLimit {
		p.limit("JSONPath plan exceeds 256 nodes")
	}
}
func (p *jpParser) enter() {
	p.depth++
	if p.depth > jpDepthLimit {
		p.limit("JSONPath expression nesting limit exceeded")
	}
}
func (p *jpParser) leave() { p.depth-- }
func (p *jpParser) peek() byte {
	if p.i == len(p.s) {
		return 0
	}
	return p.s[p.i]
}
func (p *jpParser) ws() {
	for p.i < len(p.s) && strings.ContainsRune(" \t\r\n", rune(p.s[p.i])) {
		p.i++
	}
}
func (p *jpParser) take(s string) bool {
	if strings.HasPrefix(p.s[p.i:], s) {
		p.i += len(s)
		return true
	}
	return false
}
func (p *jpParser) need(s string) {
	if !p.take(s) {
		p.bad("expected " + s)
	}
}
func jpDigit(c byte) bool { return c >= '0' && c <= '9' }
func jpNameFirst(r rune) bool {
	return r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= 0x80
}
func (p *jpParser) name() string {
	start := p.i
	r, n := utf8.DecodeRuneInString(p.s[p.i:])
	if n == 0 || !jpNameFirst(r) {
		p.bad("expected member name")
	}
	p.i += n
	for p.i < len(p.s) {
		r, n = utf8.DecodeRuneInString(p.s[p.i:])
		if !jpNameFirst(r) && !(r >= '0' && r <= '9') {
			break
		}
		p.i += n
	}
	return p.s[start:p.i]
}
func (p *jpParser) path(relative bool) *jsonPath {
	p.enter()
	defer p.leave()
	p.node()
	q := &jsonPath{singular: true}
	if p.take("$") {
		q.root = true
	} else if !relative || !p.take("@") {
		p.bad("expected root identifier")
	}
	for {
		saved := p.i
		p.ws()
		var seg jpSegment
		if p.take("..") {
			seg.descendant = true
			q.singular = false
		} else if p.take(".") {
			if p.take("*") {
				seg.selectors = []jpSelector{{kind: '*'}}
				q.singular = false
			} else {
				seg.selectors = []jpSelector{{kind: 'n', name: p.name()}}
			}
		} else if p.peek() != '[' {
			p.i = saved
			break
		}
		if len(seg.selectors) == 0 {
			if p.take("[") {
				inside := p.i
				p.ws()
				for {
					seg.selectors = append(seg.selectors, p.selector())
					p.ws()
					if p.take("]") {
						if strings.ContainsRune(" \t\r\n", rune(p.s[inside])) || strings.ContainsRune(" \t\r\n", rune(p.s[p.i-2])) {
							q.singular = false
						}
						break
					}
					p.need(",")
					p.ws()
				}
			} else if seg.descendant {
				if p.take("*") {
					seg.selectors = []jpSelector{{kind: '*'}}
				} else {
					seg.selectors = []jpSelector{{kind: 'n', name: p.name()}}
				}
			}
		}
		p.node()
		if len(seg.selectors) != 1 || seg.selectors[0].kind != 'n' && seg.selectors[0].kind != 'i' {
			q.singular = false
		}
		q.segments = append(q.segments, seg)
	}
	return q
}
func (p *jpParser) selector() jpSelector {
	p.node()
	switch p.peek() {
	case '\'', '"':
		return jpSelector{kind: 'n', name: p.quoted()}
	case '*':
		p.i++
		return jpSelector{kind: '*'}
	case '?':
		p.i++
		p.ws()
		e := p.or()
		p.logical(e)
		return jpSelector{kind: '?', filter: e}
	}
	s := jpSelector{kind: ':', step: 1}
	if p.peek() != ':' {
		s.start = p.integer()
		s.startSet = true
	}
	p.ws()
	if !p.take(":") {
		if !s.startSet {
			p.bad("expected selector")
		}
		return jpSelector{kind: 'i', index: s.start}
	}
	p.ws()
	if p.peek() != ':' && p.peek() != ']' && p.peek() != ',' {
		s.end = p.integer()
		s.endSet = true
		p.ws()
	}
	if p.take(":") {
		p.ws()
		if p.peek() != ']' && p.peek() != ',' {
			s.step = p.integer()
		}
	}
	return s
}
func (p *jpParser) integer() int64 {
	start := p.i
	p.take("-")
	if !jpDigit(p.peek()) {
		p.bad("expected integer")
	}
	if p.take("0") {
		if p.i-start != 1 || jpDigit(p.peek()) {
			p.bad("invalid selector integer")
		}
	} else {
		for jpDigit(p.peek()) {
			p.i++
		}
	}
	n, err := strconv.ParseInt(p.s[start:p.i], 10, 64)
	if err != nil || n > jpIndexLimit || n < -jpIndexLimit {
		p.bad("selector integer outside interoperable range")
	}
	return n
}
func (p *jpParser) hex() rune {
	if len(p.s)-p.i < 4 {
		p.bad("incomplete Unicode escape")
	}
	for _, c := range p.s[p.i : p.i+4] {
		if !strings.ContainsRune("0123456789abcdefABCDEF", c) {
			p.bad("invalid Unicode escape")
		}
	}
	v, err := strconv.ParseUint(p.s[p.i:p.i+4], 16, 16)
	if err != nil {
		p.bad("invalid Unicode escape")
	}
	p.i += 4
	return rune(v)
}
func (p *jpParser) quoted() string {
	q := p.peek()
	p.i++
	var out strings.Builder
	for p.i < len(p.s) {
		c := p.peek()
		p.i++
		if c == q {
			return out.String()
		}
		if c < 0x20 {
			p.bad("unescaped control character")
		}
		if c != '\\' {
			out.WriteByte(c)
			continue
		}
		if p.i == len(p.s) {
			p.bad("incomplete escape")
		}
		c = p.peek()
		p.i++
		switch c {
		case q, '\\', '/':
			out.WriteByte(c)
		case 'b':
			out.WriteByte('\b')
		case 'f':
			out.WriteByte('\f')
		case 'n':
			out.WriteByte('\n')
		case 'r':
			out.WriteByte('\r')
		case 't':
			out.WriteByte('\t')
		case 'u':
			r := p.hex()
			if r >= 0xd800 && r <= 0xdbff {
				p.need("\\u")
				low := p.hex()
				if low < 0xdc00 || low > 0xdfff {
					p.bad("invalid surrogate pair")
				}
				r = 0x10000 + (r-0xd800)*1024 + low - 0xdc00
			} else if r >= 0xdc00 && r <= 0xdfff {
				p.bad("unpaired low surrogate")
			}
			out.WriteRune(r)
		default:
			p.bad("invalid string escape")
		}
	}
	p.bad("unterminated string")
	return ""
}
func (p *jpParser) expr(op string, a, b *jpExpr) *jpExpr {
	p.node()
	return &jpExpr{op: op, left: a, right: b}
}
func (p *jpParser) logical(e *jpExpr) {
	switch e.op {
	case "query", "!", "&&", "||", "==", "!=", "<", "<=", ">", ">=":
		return
	}
	p.bad("filter requires an existence test or comparison")
}
func (p *jpParser) value(e *jpExpr) {
	switch e.op {
	case "literal", "length", "count", "value":
		return
	case "query":
		if e.path.singular {
			return
		}
	}
	p.bad("comparison requires a literal, singular query, or ValueType function")
}
func (p *jpParser) or() *jpExpr {
	a := p.and()
	for {
		p.ws()
		if !p.take("||") {
			return a
		}
		p.ws()
		b := p.and()
		p.logical(a)
		p.logical(b)
		a = p.expr("||", a, b)
	}
}
func (p *jpParser) and() *jpExpr {
	a := p.test()
	for {
		p.ws()
		if !p.take("&&") {
			return a
		}
		p.ws()
		b := p.test()
		p.logical(a)
		p.logical(b)
		a = p.expr("&&", a, b)
	}
}
func (p *jpParser) test() *jpExpr {
	p.enter()
	defer p.leave()
	p.ws()
	if p.take("!") {
		p.ws()
		// Negation is permitted for a query test or parenthesized expression.
		var a *jpExpr
		if p.take("(") {
			p.ws()
			a = p.or()
			p.logical(a)
			p.ws()
			p.need(")")
		} else {
			a = p.operand()
			if a.op != "query" {
				p.bad("negation requires a query test or parentheses")
			}
		}
		return p.expr("!", a, nil)
	}
	if p.take("(") {
		p.ws()
		a := p.or()
		p.logical(a)
		p.ws()
		p.need(")")
		return a
	}
	a := p.operand()
	p.ws()
	for _, op := range []string{"==", "!=", "<=", ">=", "<", ">"} {
		if p.take(op) {
			p.ws()
			b := p.operand()
			p.value(a)
			p.value(b)
			return p.expr(op, a, b)
		}
	}
	return a
}
func (p *jpParser) operand() *jpExpr {
	p.enter()
	defer p.leave()
	p.ws()
	p.node()
	switch p.peek() {
	case '$', '@':
		return &jpExpr{op: "query", path: p.path(true)}
	case '\'', '"':
		return &jpExpr{op: "literal", literal: p.quoted()}
	}
	for _, kw := range []string{"true", "false", "null"} {
		if p.take(kw) {
			var v any
			if kw != "null" {
				v = kw == "true"
			}
			return &jpExpr{op: "literal", literal: v}
		}
	}
	if p.peek() == '-' || jpDigit(p.peek()) {
		start := p.i
		for p.i < len(p.s) && strings.ContainsRune("-+0123456789.eE", rune(p.peek())) {
			p.i++
		}
		s := p.s[start:p.i]
		if !json.Valid([]byte(s)) {
			p.bad("invalid number")
		}
		if !strings.ContainsAny(s, ".eE") {
			n, err := strconv.ParseInt(s, 10, 64)
			if err != nil {
				p.bad("integer literal out of range")
			}
			return &jpExpr{op: "literal", literal: n}
		}
		n, err := strconv.ParseFloat(s, 64)
		if err != nil {
			p.bad("float literal out of range")
		}
		return &jpExpr{op: "literal", literal: n}
	}
	start := p.i
	for p.peek() >= 'a' && p.peek() <= 'z' {
		p.i++
	}
	name := p.s[start:p.i]
	switch name {
	case "count", "value", "length":
		p.need("(")
		p.ws()
		a := p.operand()
		p.ws()
		p.need(")")
		if name == "length" {
			p.value(a)
		} else if a.op != "query" {
			p.bad(name + " requires a node query")
		}
		return &jpExpr{op: name, left: a}
	case "match", "search":
		p.bad(name + " is not supported (I-Regexp deferred)")
	default:
		p.bad("expected filter operand or supported function")
	}
	return nil
}
