// Package formula is the small language people write rules in: which value a
// property gets, and which records a workflow is for. It reads like Excel and
// SQL together:
//
//	IF category = "Rings" AND weight > 5 THEN "Statement" ELSE "Everyday"
//	title(brand & " " & item_name) & " - " & colour
//	round(mrp * 0.9, -1)
//
// A formula can read the fields it is given and return one value, nothing
// else. It has no loops, so it always ends, and its size is limited when it is
// read, so a saved formula can never grow at run time.
package formula

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The limits of one formula.
const (
	MaxSource = 4000  // characters written
	MaxSteps  = 400   // operations, functions and values in it
	MaxDepth  = 40    // brackets inside brackets
	MaxText   = 20000 // characters in any text it makes
)

// Error is what is wrong with a formula, in plain words, and where.
type Error struct {
	Message string `json:"message"`
	Offset  int    `json:"offset"` // characters from the start
	Length  int    `json:"length"`
}

func (e *Error) Error() string { return e.Message }

// Kind is what a value is.
type Kind int

const (
	Empty Kind = iota
	Text
	Number
	Bool
)

// Value is one value a formula reads or makes.
type Value struct {
	Kind Kind
	S    string
	N    float64
	B    bool
}

// TextValue is a text as a value; a blank one is Empty.
func TextValue(s string) Value {
	if strings.TrimSpace(s) == "" {
		return Value{}
	}
	return Value{Kind: Text, S: s}
}

// NumberValue is a number as a value.
func NumberValue(n float64) Value { return Value{Kind: Number, N: n} }

// BoolValue is a yes or no as a value.
func BoolValue(b bool) Value { return Value{Kind: Bool, B: b} }

// ValueOf is a stored field as a value: what JSON gives.
func ValueOf(v interface{}) Value {
	switch x := v.(type) {
	case nil:
		return Value{}
	case string:
		return TextValue(x)
	case float64:
		return NumberValue(x)
	case int:
		return NumberValue(float64(x))
	case int64:
		return NumberValue(float64(x))
	case bool:
		return BoolValue(x)
	}
	return TextValue(fmt.Sprint(v))
}

// String is the value as it is written to a field.
func (v Value) String() string {
	switch v.Kind {
	case Text:
		return v.S
	case Number:
		n := math.Round(v.N*1e6) / 1e6
		if n == 0 {
			n = 0 // never "-0"
		}
		return strconv.FormatFloat(n, 'f', -1, 64)
	case Bool:
		if v.B {
			return "Yes"
		}
		return "No"
	}
	return ""
}

// Truth is the value as a yes or no: how a condition reads it.
func (v Value) Truth() bool {
	switch v.Kind {
	case Bool:
		return v.B
	case Number:
		return v.N != 0
	case Text:
		switch strings.ToLower(strings.TrimSpace(v.S)) {
		case "yes", "true", "y", "1":
			return true
		}
	}
	return false
}

// number reads a value as a number; a text that is one counts.
func (v Value) number() (float64, bool) {
	switch v.Kind {
	case Number:
		return v.N, true
	case Text:
		n, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(v.S), ",", ""), 64)
		if err != nil || math.IsInf(n, 0) || math.IsNaN(n) {
			return 0, false
		}
		return n, true
	}
	return 0, false
}

// words is a text that is not a number, which + joins instead of adding.
func (v Value) words() bool {
	_, isNumber := v.number()
	return v.Kind == Text && !isNumber
}

// Lookup gives a formula a field's value. Names arrive as they were written.
type Lookup func(name string) Value

// Formula is a formula that has been read and is safe to run.
type Formula struct {
	root  node
	names []Name
}

// Name is one field a formula reads.
type Name struct {
	Name   string `json:"name"`
	Offset int    `json:"offset"`
	Length int    `json:"length"`
}

// Names are the fields it reads, each once, in order.
func (f *Formula) Names() []Name { return f.names }

// Run works the formula out.
func (f *Formula) Run(get Lookup) (Value, error) {
	v, err := f.root.eval(get)
	if err != nil {
		return Value{}, err
	}
	if v.Kind == Text && strings.TrimSpace(v.S) == "" {
		return Value{}, nil
	}
	return v, nil
}

// Parse reads a formula. The error is always an *Error.
func Parse(source string) (*Formula, error) {
	if strings.TrimSpace(source) == "" {
		return nil, &Error{Message: "Write a formula."}
	}
	if n := utf8.RuneCountInString(source); n > MaxSource {
		return nil, &Error{Message: fmt.Sprintf("The formula is %d characters; it can be at most %d.", n, MaxSource), Offset: MaxSource}
	}
	tokens, err := scan([]rune(source))
	if err != nil {
		return nil, err
	}
	p := &parser{tokens: tokens}
	root, err := p.expression(0)
	if err != nil {
		return nil, err
	}
	if t := p.peek(); t.kind != tokenEnd {
		return nil, errorAt(t, fmt.Sprintf("Something is missing before %s: an &, an operator or a comma.", t.show()))
	}
	f := &Formula{root: root}
	seen := map[string]bool{}
	for _, n := range p.names {
		if k := strings.ToLower(n.Name); !seen[k] {
			seen[k] = true
			f.names = append(f.names, n)
		}
	}
	return f, nil
}

// ---- reading the characters ------------------------------------------------

type tokenKind int

const (
	tokenEnd tokenKind = iota
	tokenNumber
	tokenText
	tokenName   // a field or function name
	tokenQuoted // a field in [square brackets]
	tokenWord   // IF, AND, ...
	tokenSign
)

type token struct {
	kind   tokenKind
	text   string // a word in upper case, a sign, or the text itself
	number float64
	at     int
	length int
}

func (t token) show() string {
	switch t.kind {
	case tokenEnd:
		return "the end"
	case tokenText:
		return fmt.Sprintf("%q", clip(t.text, 30))
	}
	return "“" + clip(t.text, 30) + "”"
}

func clip(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "..."
}

func errorAt(t token, msg string) *Error { return &Error{Message: msg, Offset: t.at, Length: t.length} }

var words = map[string]bool{"IF": true, "THEN": true, "ELSE": true, "AND": true, "OR": true, "NOT": true, "IN": true, "IS": true, "EMPTY": true,
	"CONTAINS": true, "STARTS": true, "ENDS": true, "WITH": true, "BETWEEN": true, "LIKE": true, "TRUE": true, "FALSE": true, "CASE": true, "WHEN": true, "END": true, "NULL": true,
	"ELIF": true, "RETURN": true} // Python's if/elif/else and return (635.3)

var closingQuote = map[rune]rune{'"': '"', '\'': '\'', '“': '”', '‘': '’'}

func scan(src []rune) ([]token, error) {
	var out []token
	for i := 0; i < len(src); {
		c := src[i]
		closing, quote := closingQuote[c]
		switch {
		case unicode.IsSpace(c):
			i++
		case c == '#': // a note, as Python writes one, to the end of the line
			for i < len(src) && src[i] != '\n' {
				i++
			}
		case c >= '0' && c <= '9' || (c == '.' && i+1 < len(src) && src[i+1] >= '0' && src[i+1] <= '9'):
			start := i
			for i < len(src) && (src[i] >= '0' && src[i] <= '9' || src[i] == '.') {
				i++
			}
			text := string(src[start:i])
			n, err := strconv.ParseFloat(text, 64)
			if err != nil {
				return nil, &Error{Message: fmt.Sprintf("“%s” is not a number.", clip(text, 30)), Offset: start, Length: i - start}
			}
			out = append(out, token{kind: tokenNumber, text: text, number: n, at: start, length: i - start})
		case quote:
			start := i
			var b strings.Builder
			for i++; ; i++ {
				if i >= len(src) {
					return nil, &Error{Message: "This text is not closed: add the second quote.", Offset: start, Length: len(src) - start}
				}
				if src[i] == closing {
					if i+1 < len(src) && src[i+1] == closing { // "" is one quote
						b.WriteRune(closing)
						i++
						continue
					}
					i++
					break
				}
				b.WriteRune(src[i])
			}
			out = append(out, token{kind: tokenText, text: b.String(), at: start, length: i - start})
		case c == '[':
			start := i
			for i < len(src) && src[i] != ']' {
				i++
			}
			if i >= len(src) {
				return nil, &Error{Message: "This name is not closed: add ].", Offset: start, Length: len(src) - start}
			}
			name := strings.TrimSpace(string(src[start+1 : i]))
			i++
			if name == "" {
				return nil, &Error{Message: "Write a name between [ and ].", Offset: start, Length: i - start}
			}
			out = append(out, token{kind: tokenQuoted, text: name, at: start, length: i - start})
		case unicode.IsLetter(c) || c == '_':
			start := i
			for i < len(src) && (unicode.IsLetter(src[i]) || unicode.IsDigit(src[i]) || unicode.IsMark(src[i]) || src[i] == '_') {
				i++
			}
			text := string(src[start:i])
			if up := strings.ToUpper(text); words[up] {
				out = append(out, token{kind: tokenWord, text: up, at: start, length: i - start})
			} else {
				out = append(out, token{kind: tokenName, text: text, at: start, length: i - start})
			}
		default:
			two := ""
			if i+1 < len(src) {
				two = string(src[i : i+2])
			}
			switch two {
			case "<>", "!=", "<=", ">=", "||", "==":
				sign := map[string]string{"!=": "<>", "||": "&", "==": "="}[two]
				if sign == "" {
					sign = two
				}
				out = append(out, token{kind: tokenSign, text: sign, at: i, length: 2})
				i += 2
				continue
			}
			if !strings.ContainsRune("=<>+-*/%&(),:", c) && (c != '.' || i+1 >= len(src) || !unicode.IsLetter(src[i+1])) {
				return nil, &Error{Message: fmt.Sprintf("“%c” is not used in a formula.", c), Offset: i, Length: 1}
			}
			out = append(out, token{kind: tokenSign, text: string(c), at: i, length: 1})
			i++
		}
	}
	return append(out, token{kind: tokenEnd, at: len(src)}), nil
}

// ---- reading the meaning ---------------------------------------------------

type parser struct {
	tokens []token
	at     int
	steps  int
	depth  int
	names  []Name
}

func (p *parser) peek() token { return p.tokens[p.at] }
func (p *parser) next() token {
	t := p.tokens[p.at]
	if t.kind != tokenEnd {
		p.at++
	}
	return t
}
func (p *parser) is(text string) bool {
	t := p.peek()
	return (t.kind == tokenWord || t.kind == tokenSign) && t.text == text
}
func (p *parser) take(text string) bool {
	if p.is(text) {
		p.at++
		return true
	}
	return false
}
func (p *parser) need(text, why string) error {
	if p.take(text) {
		return nil
	}
	t := p.peek()
	return errorAt(t, fmt.Sprintf("%s needs %s before %s.", why, text, t.show()))
}

// step counts one operation, function or value.
func (p *parser) step(t token) error {
	if p.steps++; p.steps > MaxSteps {
		return errorAt(t, fmt.Sprintf("The formula is too long: at most %d steps. Split it into two rules.", MaxSteps))
	}
	return nil
}

// How tightly each operator holds, loosest first.
const (
	levelOr = iota + 1
	levelAnd
	levelNot
	levelCompare
	levelJoin
	levelAdd
	levelMultiply
	levelSign
)

func levelOf(t token) int {
	switch t.kind {
	case tokenWord:
		switch t.text {
		case "OR":
			return levelOr
		case "AND":
			return levelAnd
		case "IN", "IS", "CONTAINS", "STARTS", "ENDS", "BETWEEN", "LIKE", "NOT":
			return levelCompare
		}
	case tokenSign:
		switch t.text {
		case "=", "<>", "<", ">", "<=", ">=":
			return levelCompare
		case "&":
			return levelJoin
		case "+", "-":
			return levelAdd
		case "*", "/", "%":
			return levelMultiply
		}
	}
	return 0
}

// expression reads one value with every operator that holds it tighter than
// above.
func (p *parser) expression(above int) (node, error) {
	if p.depth++; p.depth > MaxDepth {
		return nil, errorAt(p.peek(), fmt.Sprintf("Too many brackets inside brackets: at most %d.", MaxDepth))
	}
	defer func() { p.depth-- }()
	left, err := p.start()
	if err != nil {
		return nil, err
	}
	if left, err = p.methods(left); err != nil {
		return nil, err
	}
	return p.after(left, above)
}

// Python's way of calling a function on a value (635.3): colour.upper() is
// upper(colour). startswith and endswith are STARTS WITH and ENDS WITH.
var pythonMethods = map[string]string{"upper": "upper", "lower": "lower", "title": "title", "strip": "trim", "replace": "replace", "startswith": "STARTS", "endswith": "ENDS"}

func (p *parser) methods(left node) (node, error) {
	for p.is(".") {
		dot := p.next()
		t := p.next()
		if err := p.step(t); err != nil {
			return nil, err
		}
		name := strings.ToLower(t.text)
		does, ok := pythonMethods[name]
		if t.kind != tokenName || !ok {
			return nil, errorAt(dot, "After a dot write upper(), lower(), title(), strip(), replace(), startswith() or endswith(). A name with a dot is written in [brackets].")
		}
		if !p.is("(") {
			return nil, errorAt(t, fmt.Sprintf("Write %s() with its brackets.", name))
		}
		p.next()
		args, err := p.list(name)
		if err != nil {
			return nil, err
		}
		if does == "STARTS" || does == "ENDS" {
			if len(args) != 1 {
				return nil, errorAt(t, fmt.Sprintf("%s needs one value: what to look for.", name))
			}
			left = &pair{op: does, a: left, b: args[0]}
			continue
		}
		fn := functions[does]
		if args = append([]node{left}, args...); len(args) < fn.min || (fn.max >= 0 && len(args) > fn.max) {
			example := "name." + name + "()"
			if name == "replace" {
				example = `name.replace("SS", "Stainless Steel")`
			}
			return nil, errorAt(t, fmt.Sprintf("%s is written %s.", name, example))
		}
		left = &call{name: does, fn: fn, args: args}
	}
	return left, nil
}

// ternary reads Python's "Ring" if category = "Rings" else "Other". An IF
// that has no ELSE after its condition is the next line of an if block
// instead, so the reading goes back to where it was.
func (p *parser) ternary(yes node) (node, bool, error) {
	at, steps, names := p.at, p.steps, len(p.names)
	p.next()
	cond, err := p.expression(0)
	if err == nil && p.take("ELSE") {
		no, err := p.expression(0)
		if err != nil {
			return nil, true, err
		}
		return &choose{cond: cond, yes: yes, no: no}, true, nil
	}
	p.at, p.steps, p.names = at, steps, p.names[:names]
	return yes, false, nil
}

// after reads the operators that follow a value already read.
func (p *parser) after(left node, above int) (node, error) {
	for {
		t := p.peek()
		level := levelOf(t)
		if level == 0 && above == 0 && t.kind == tokenWord && t.text == "IF" {
			n, took, err := p.ternary(left)
			if err != nil || !took {
				return n, err
			}
			left = n
			continue
		}
		if level == 0 || level <= above {
			return left, nil
		}
		if err := p.step(t); err != nil {
			return nil, err
		}
		p.next()
		if level != levelCompare {
			right, err := p.expression(level)
			if err != nil {
				return nil, err
			}
			left = &pair{op: t.text, a: left, b: right}
			continue
		}
		var err error
		if left, err = p.comparison(left, t); err != nil {
			return nil, err
		}
	}
}

// comparison reads what follows a comparing word or sign.
func (p *parser) comparison(left node, t token) (node, error) {
	not := false
	if t.text == "NOT" { // a NOT IN (...), a NOT LIKE ...
		not = true
		t = p.next()
		if t.kind != tokenWord || levelOf(t) != levelCompare || t.text == "IS" || t.text == "NOT" {
			return nil, errorAt(t, "After NOT write IN, CONTAINS, STARTS WITH, ENDS WITH, BETWEEN or LIKE.")
		}
	}
	var out node
	switch t.text {
	case "IS":
		if p.take("NOT") {
			not = true
		}
		if none := p.peek(); none.kind == tokenName && strings.EqualFold(none.text, "none") { // Python's is None
			p.next()
		} else if !p.take("EMPTY") && !p.take("NULL") {
			return nil, errorAt(p.peek(), "After IS write EMPTY or NOT EMPTY.")
		}
		out = &emptyTest{a: left}
	case "IN":
		if c, ok := left.(*constant); ok && c.v.Kind == Text && !p.is("(") { // Python's "gold" in colour
			right, err := p.expression(levelCompare)
			if err != nil {
				return nil, err
			}
			out = &pair{op: "CONTAINS", a: right, b: left}
			break
		}
		if err := p.need("(", "IN"); err != nil {
			return nil, err
		}
		list, err := p.list("IN")
		if err != nil {
			return nil, err
		}
		out = &inList{a: left, list: list}
	case "BETWEEN":
		lo, err := p.expression(levelCompare)
		if err != nil {
			return nil, err
		}
		if err := p.need("AND", "BETWEEN"); err != nil {
			return nil, err
		}
		hi, err := p.expression(levelCompare)
		if err != nil {
			return nil, err
		}
		out = &between{a: left, lo: lo, hi: hi}
	default:
		if t.text == "STARTS" || t.text == "ENDS" {
			if err := p.need("WITH", t.text); err != nil {
				return nil, err
			}
		}
		right, err := p.expression(levelCompare)
		if err != nil {
			return nil, err
		}
		out = &pair{op: t.text, a: left, b: right}
	}
	if not {
		out = &notTest{a: out}
	}
	return out, nil
}

// list reads values up to the closing bracket; the opening one is taken.
func (p *parser) list(why string) ([]node, error) {
	var out []node
	if p.take(")") {
		return out, nil
	}
	for {
		n, err := p.expression(0)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
		if p.take(")") {
			return out, nil
		}
		if !p.take(",") {
			t := p.peek()
			return nil, errorAt(t, fmt.Sprintf("%s needs a comma or ) before %s.", why, t.show()))
		}
	}
}

// start reads a value, or anything that begins one.
func (p *parser) start() (node, error) {
	t := p.next()
	if err := p.step(t); err != nil {
		return nil, err
	}
	switch t.kind {
	case tokenNumber:
		return &constant{NumberValue(t.number)}, nil
	case tokenText:
		if t.text == "" {
			return &constant{}, nil
		}
		return &constant{Value{Kind: Text, S: t.text}}, nil
	case tokenQuoted:
		p.names = append(p.names, Name{Name: t.text, Offset: t.at, Length: t.length})
		return &field{t.text}, nil
	case tokenName:
		if p.is("(") {
			return p.call(t)
		}
		p.names = append(p.names, Name{Name: t.text, Offset: t.at, Length: t.length})
		return &field{t.text}, nil
	case tokenSign:
		switch t.text {
		case "(":
			n, err := p.expression(0)
			if err != nil {
				return nil, err
			}
			if !p.take(")") {
				return nil, errorAt(t, "This bracket is not closed: add ).")
			}
			return n, nil
		case "-":
			n, err := p.expression(levelSign)
			if err != nil {
				return nil, err
			}
			return &pair{op: "-", a: &constant{NumberValue(0)}, b: n}, nil
		}
	case tokenWord:
		switch t.text {
		case "TRUE", "FALSE":
			return &constant{BoolValue(t.text == "TRUE")}, nil
		case "EMPTY", "NULL":
			return &constant{}, nil
		case "NOT":
			n, err := p.expression(levelNot)
			if err != nil {
				return nil, err
			}
			return &notTest{a: n}, nil
		case "CONTAINS", "STARTS", "ENDS": // contains(name, "x"), as a spreadsheet user types it
			if t.text != "CONTAINS" {
				p.take("WITH")
			}
			if p.take("(") {
				args, err := p.list(t.show())
				if err != nil {
					return nil, err
				}
				if len(args) != 2 {
					return nil, errorAt(t, fmt.Sprintf("%s needs two values in its brackets: where to look, then what to look for.", t.show()))
				}
				return &pair{op: t.text, a: args[0], b: args[1]}, nil
			}
		case "IF":
			return p.choice(t)
		case "RETURN": // Python's return gives the value that follows it
			return p.expression(0)
		case "CASE":
			return p.cases(t)
		}
	case tokenEnd:
		return nil, errorAt(t, "The formula stops too early: a value is missing at the end.")
	}
	return nil, errorAt(t, fmt.Sprintf("A value is missing before %s.", t.show()))
}

// choice reads IF a THEN b ELSE c, and Excel's IF(a, b, c).
func (p *parser) choice(t token) (node, error) {
	var cond node
	var err error
	if open := p.peek(); p.take("(") {
		if cond, err = p.expression(0); err != nil {
			return nil, err
		}
		if p.take(",") {
			rest, err := p.list("IF")
			if err != nil {
				return nil, err
			}
			if len(rest) == 0 || len(rest) > 2 {
				return nil, errorAt(t, "IF is written IF(condition, value, other value).")
			}
			n := &choose{cond: cond, yes: rest[0], no: &constant{}}
			if len(rest) == 2 {
				n.no = rest[1]
			}
			return n, nil
		}
		if !p.take(")") {
			return nil, errorAt(open, "This bracket is not closed: add ).")
		}
		cond, err = p.after(cond, 0) // the bracket began a longer condition
	} else {
		cond, err = p.expression(0)
	}
	if err != nil {
		return nil, err
	}
	// Python writes the THEN as a colon, and the lines after it may follow
	// with elif, else:, another if, or a last return (635.3).
	python := p.take(":")
	if !python {
		if err := p.need("THEN", "IF"); err != nil {
			return nil, err
		}
	}
	yes, err := p.expression(0)
	if err != nil {
		return nil, err
	}
	n := &choose{cond: cond, yes: yes, no: &constant{}}
	switch {
	case p.take("ELIF"):
		n.no, err = p.choice(t)
	case p.take("ELSE"):
		p.take(":")
		n.no, err = p.expression(0)
	case python && (p.is("IF") || p.is("RETURN")):
		n.no, err = p.expression(0)
	}
	if err != nil {
		return nil, err
	}
	return n, nil
}

// cases reads CASE WHEN a THEN b WHEN c THEN d ELSE e END.
func (p *parser) cases(t token) (node, error) {
	type when struct{ cond, yes node }
	var all []when
	for p.take("WHEN") {
		cond, err := p.expression(0)
		if err != nil {
			return nil, err
		}
		if err := p.need("THEN", "WHEN"); err != nil {
			return nil, err
		}
		yes, err := p.expression(0)
		if err != nil {
			return nil, err
		}
		all = append(all, when{cond, yes})
	}
	if len(all) == 0 {
		return nil, errorAt(t, "After CASE write WHEN.")
	}
	var last node = &constant{}
	if p.take("ELSE") {
		var err error
		if last, err = p.expression(0); err != nil {
			return nil, err
		}
	}
	if err := p.need("END", "CASE"); err != nil {
		return nil, err
	}
	for i := len(all) - 1; i >= 0; i-- {
		last = &choose{cond: all[i].cond, yes: all[i].yes, no: last}
	}
	return last, nil
}

// Python's names for functions there already are (635.3). str(x) is x as text.
var pythonFunctions = map[string]string{"len": "length", "float": "number", "int": "rounddown", "str": "str"}

func (p *parser) call(t token) (node, error) {
	name := strings.ToLower(t.text)
	if as := pythonFunctions[name]; as == "str" {
		p.next()
		args, err := p.list(name)
		if err != nil {
			return nil, err
		}
		if len(args) != 1 {
			return nil, errorAt(t, "str is written str(weight).")
		}
		return &pair{op: "&", a: args[0], b: &constant{}}, nil
	} else if as != "" {
		name = as
	}
	fn, ok := functions[name]
	if !ok {
		msg := fmt.Sprintf("There is no function “%s”.", clip(t.text, 30))
		if near := Nearest(name, functionNames()); near != "" {
			msg += fmt.Sprintf(" Did you mean %s?", near)
		}
		return nil, errorAt(t, msg)
	}
	p.next()
	args, err := p.list(name)
	if err != nil {
		return nil, err
	}
	if len(args) < fn.min || (fn.max >= 0 && len(args) > fn.max) {
		return nil, errorAt(t, fmt.Sprintf("%s is written %s.", name, fn.Example))
	}
	return &call{name: name, fn: fn, args: args}, nil
}

// Nearest is the known name closest to one that was mistyped, or "".
func Nearest(name string, known []string) string {
	best, bestAt := "", 3 // at most two letters wrong
	name = strings.ToLower(name)
	for _, k := range known {
		if d := distance(name, strings.ToLower(k), bestAt); d < bestAt && d < utf8.RuneCountInString(name) {
			best, bestAt = k, d
		}
	}
	return best
}

func distance(a, b string, stop int) int {
	x, y := []rune(a), []rune(b)
	if len(x)-len(y) >= stop || len(y)-len(x) >= stop {
		return stop
	}
	row := make([]int, len(y)+1)
	for j := range row {
		row[j] = j
	}
	for i := 1; i <= len(x); i++ {
		diagonal := row[0]
		row[0] = i
		for j := 1; j <= len(y); j++ {
			cost := diagonal
			if x[i-1] != y[j-1] {
				cost++
			}
			diagonal = row[j]
			row[j] = min(cost, row[j]+1, row[j-1]+1)
		}
	}
	return row[len(y)]
}

func functionNames() []string {
	out := make([]string, 0, len(functions))
	for n := range functions {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}
