// Working a formula out: the operators and the functions.

package formula

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type node interface {
	eval(get Lookup) (Value, error)
}

type constant struct{ v Value }

func (n *constant) eval(Lookup) (Value, error) { return n.v, nil }

type field struct{ name string }

func (n *field) eval(get Lookup) (Value, error) { return get(n.name), nil }

type notTest struct{ a node }

func (n *notTest) eval(get Lookup) (Value, error) {
	v, err := n.a.eval(get)
	return BoolValue(!v.Truth()), err
}

type emptyTest struct{ a node }

func (n *emptyTest) eval(get Lookup) (Value, error) {
	v, err := n.a.eval(get)
	return BoolValue(v.Kind == Empty), err
}

// between reads its first value once, so BETWEEN inside BETWEEN stays cheap.
type between struct{ a, lo, hi node }

func (n *between) eval(get Lookup) (Value, error) {
	var v [3]Value
	for i, part := range []node{n.a, n.lo, n.hi} {
		var err error
		if v[i], err = part.eval(get); err != nil {
			return Value{}, err
		}
		if v[i].Kind == Empty {
			return BoolValue(false), nil
		}
	}
	low, _ := compare(v[0], v[1])
	high, _ := compare(v[0], v[2])
	return BoolValue(low >= 0 && high <= 0), nil
}

type inList struct {
	a    node
	list []node
}

func (n *inList) eval(get Lookup) (Value, error) {
	v, err := n.a.eval(get)
	if err != nil {
		return Value{}, err
	}
	for _, item := range n.list {
		w, err := item.eval(get)
		if err != nil {
			return Value{}, err
		}
		if c, _ := compare(v, w); c == 0 {
			return BoolValue(true), nil
		}
	}
	return BoolValue(false), nil
}

type choose struct{ cond, yes, no node }

func (n *choose) eval(get Lookup) (Value, error) {
	c, err := n.cond.eval(get)
	if err != nil {
		return Value{}, err
	}
	if c.Truth() {
		return n.yes.eval(get)
	}
	return n.no.eval(get)
}

type pair struct {
	op   string
	a, b node
}

func (n *pair) eval(get Lookup) (Value, error) {
	a, err := n.a.eval(get)
	if err != nil {
		return Value{}, err
	}
	// AND and OR stop as soon as the answer is known.
	if n.op == "AND" && !a.Truth() {
		return BoolValue(false), nil
	}
	if n.op == "OR" && a.Truth() {
		return BoolValue(true), nil
	}
	b, err := n.b.eval(get)
	if err != nil {
		return Value{}, err
	}
	switch n.op {
	case "AND", "OR":
		return BoolValue(b.Truth()), nil
	case "&":
		return made(a.String() + b.String())
	case "+": // two numbers add; a word on either side joins, as Python's + does (635.3)
		if a.words() || b.words() {
			return made(a.String() + b.String())
		}
		return arithmetic(n.op, a, b)
	case "-", "*", "/", "%":
		return arithmetic(n.op, a, b)
	case "CONTAINS":
		return BoolValue(b.Kind != Empty && strings.Contains(fold(a), fold(b))), nil
	case "STARTS":
		return BoolValue(b.Kind != Empty && strings.HasPrefix(fold(a), fold(b))), nil
	case "ENDS":
		return BoolValue(b.Kind != Empty && strings.HasSuffix(fold(a), fold(b))), nil
	case "LIKE":
		return BoolValue(like([]rune(fold(a)), []rune(fold(b)))), nil
	}
	c, ordered := compare(a, b)
	switch n.op {
	case "=":
		return BoolValue(c == 0), nil
	case "<>":
		return BoolValue(c != 0), nil
	case "<":
		return BoolValue(ordered && c < 0), nil
	case ">":
		return BoolValue(ordered && c > 0), nil
	case "<=":
		return BoolValue(ordered && c <= 0), nil
	case ">=":
		return BoolValue(ordered && c >= 0), nil
	}
	return Value{}, fmt.Errorf("unknown operator %s", n.op)
}

func fold(v Value) string { return strings.ToLower(strings.TrimSpace(v.String())) }

// compare orders two values: as numbers when both are numbers, else as text
// without regard to capitals. Dates are written year first, so they order too.
// An empty value equals only an empty one and is neither more nor less than
// anything; a yes or no has no order either.
func compare(a, b Value) (c int, ordered bool) {
	if a.Kind == Empty || b.Kind == Empty {
		if a.Kind == b.Kind {
			return 0, false
		}
		return 1, false
	}
	if a.Kind == Bool || b.Kind == Bool {
		if a.Truth() == b.Truth() {
			return 0, false
		}
		return 1, false
	}
	if x, ok := a.number(); ok {
		if y, ok := b.number(); ok {
			switch {
			case math.Abs(x-y) < 1e-9:
				return 0, true
			case x < y:
				return -1, true
			}
			return 1, true
		}
	}
	return strings.Compare(fold(a), fold(b)), true
}

// like matches SQL's pattern: % is any text, _ is one character. It goes back
// only to the last %, so no pattern is slow.
func like(text, pattern []rune) bool {
	t, p, star, mark := 0, 0, -1, 0
	for t < len(text) {
		switch {
		case p < len(pattern) && pattern[p] == '%':
			star, mark = p, t
			p++
		case p < len(pattern) && (pattern[p] == '_' || pattern[p] == text[t]):
			p++
			t++
		case star >= 0:
			mark++
			p, t = star+1, mark
		default:
			return false
		}
	}
	for p < len(pattern) && pattern[p] == '%' {
		p++
	}
	return p == len(pattern)
}

// arithmetic works on numbers. With an empty side the answer is empty, not
// zero: a price that is not there must not become a price of nothing.
func arithmetic(op string, a, b Value) (Value, error) {
	if a.Kind == Empty || b.Kind == Empty {
		return Value{}, nil
	}
	x, err := asNumber(a)
	if err != nil {
		return Value{}, err
	}
	y, err := asNumber(b)
	if err != nil {
		return Value{}, err
	}
	switch op {
	case "+":
		return finite(x + y)
	case "-":
		return finite(x - y)
	case "*":
		return finite(x * y)
	}
	if y == 0 {
		return Value{}, fmt.Errorf("it divides by zero")
	}
	if op == "%" {
		return finite(math.Mod(x, y))
	}
	return finite(x / y)
}

func finite(n float64) (Value, error) {
	if math.IsInf(n, 0) || math.IsNaN(n) {
		return Value{}, fmt.Errorf("the number is too large")
	}
	return NumberValue(n), nil
}

func asNumber(v Value) (float64, error) {
	n, ok := v.number()
	if !ok {
		return 0, fmt.Errorf("%q is not a number", clip(v.String(), 40))
	}
	return n, nil
}

// made is a text a formula made, held to the length limit.
func made(s string) (Value, error) {
	if len(s) > MaxText && utf8.RuneCountInString(s) > MaxText {
		return Value{}, fmt.Errorf("the text is longer than %d characters", MaxText)
	}
	if s == "" {
		return Value{}, nil
	}
	return Value{Kind: Text, S: s}, nil
}

// ---- functions -------------------------------------------------------------

// Function is one function as the help lists it.
type Function struct {
	Name    string `json:"name"`
	Group   string `json:"group"`
	Example string `json:"example"`
	Does    string `json:"does"`
	min     int
	max     int // -1: any number
	run     func(args []Value) (Value, error)
}

type call struct {
	name string
	fn   *Function
	args []node
}

func (n *call) eval(get Lookup) (Value, error) {
	args := make([]Value, len(n.args))
	for i, a := range n.args {
		v, err := a.eval(get)
		if err != nil {
			return Value{}, err
		}
		args[i] = v
	}
	v, err := n.fn.run(args)
	if err != nil {
		return Value{}, fmt.Errorf("%s: %w", n.name, err)
	}
	return v, nil
}

// Functions lists every function, in the order the help shows them.
func Functions() []Function {
	out := make([]Function, 0, len(functionList))
	for _, f := range functionList {
		out = append(out, *f)
	}
	return out
}

var functions = map[string]*Function{}

func init() {
	for _, f := range functionList {
		functions[f.Name] = f
	}
}

// now is replaced by a test.
var now = time.Now

func textOf(f func(string) string) func([]Value) (Value, error) {
	return func(a []Value) (Value, error) { return made(f(a[0].String())) }
}

// numberOf runs a function of one number and an optional second one; an empty
// first value stays empty.
func numberOf(f func(x, y float64) (float64, error), y float64) func([]Value) (Value, error) {
	return func(a []Value) (Value, error) {
		if a[0].Kind == Empty {
			return Value{}, nil
		}
		x, err := asNumber(a[0])
		if err != nil {
			return Value{}, err
		}
		second := y
		if len(a) > 1 && a[1].Kind != Empty {
			if second, err = asNumber(a[1]); err != nil {
				return Value{}, err
			}
		}
		n, err := f(x, second)
		if err != nil {
			return Value{}, err
		}
		return finite(n)
	}
}

// count reads how many characters, or which word, is meant.
func count(v Value) (int, error) {
	n, err := asNumber(v)
	if err != nil {
		return 0, err
	}
	if n < 0 || n > MaxText {
		return 0, fmt.Errorf("%s is out of range", v.String())
	}
	return int(n), nil
}

// nearest rounds half away from zero, as a bill does; the small push keeps
// 2.675 from rounding down because of how computers hold it.
func nearest(x, digits float64) (float64, error) {
	if digits < -12 || digits > 6 {
		return 0, fmt.Errorf("the second number is from -12 to 6")
	}
	scale := math.Pow(10, math.Trunc(digits))
	return math.Round(x*scale+math.Copysign(1e-9, x)) / scale, nil
}

func toStep(round func(float64) float64, push float64) func(x, step float64) (float64, error) {
	return func(x, step float64) (float64, error) {
		if step <= 0 {
			return 0, fmt.Errorf("the second number must be more than zero")
		}
		return round(x/step+push) * step, nil
	}
}

func titleCase(s string) string {
	var b strings.Builder
	start := true
	for _, r := range s {
		if start {
			b.WriteRune(unicode.ToUpper(r))
		} else {
			b.WriteRune(unicode.ToLower(r))
		}
		start = !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '\'' && r != '’' && !unicode.IsMark(r)
	}
	return b.String()
}

func dateOf(v Value) (time.Time, error) {
	s := strings.TrimSpace(v.String())
	if len(s) > 10 {
		s = s[:10]
	}
	d, err := time.Parse("2006-01-02", s)
	if err != nil {
		return d, fmt.Errorf("%q is not a date like 2026-12-31", clip(v.String(), 20))
	}
	return d, nil
}

// slice is n characters of a text from a place counted from 0.
func slice(v Value, at, n int) (Value, error) {
	r := []rune(v.String())
	at = min(max(at, 0), len(r))
	return made(string(r[at:min(at+n, len(r))]))
}

var functionList = []*Function{
	{Name: "title", Group: "Text", Example: `title(name)`, Does: "Each Word With A Capital", min: 1, max: 1, run: textOf(titleCase)},
	{Name: "upper", Group: "Text", Example: `upper(brand)`, Does: "ALL CAPITALS", min: 1, max: 1, run: textOf(strings.ToUpper)},
	{Name: "lower", Group: "Text", Example: `lower(brand)`, Does: "all small letters", min: 1, max: 1, run: textOf(strings.ToLower)},
	{Name: "trim", Group: "Text", Example: `trim(name)`, Does: "No spaces at the ends, one between words", min: 1, max: 1,
		run: textOf(func(s string) string { return strings.Join(strings.Fields(s), " ") })},
	{Name: "join", Group: "Text", Example: `join(", ", brand, colour, size)`, Does: "Puts values together, skipping empty ones", min: 2, max: -1, run: joinText},
	{Name: "replace", Group: "Text", Example: `replace(name, "SS", "Stainless Steel")`, Does: "Swaps one text for another", min: 3, max: 3, run: replaceText},
	{Name: "left", Group: "Text", Example: `left(code, 3)`, Does: "The first characters", min: 2, max: 2,
		run: func(a []Value) (Value, error) {
			n, err := count(a[1])
			if err != nil {
				return Value{}, err
			}
			return slice(a[0], 0, n)
		}},
	{Name: "right", Group: "Text", Example: `right(code, 4)`, Does: "The last characters", min: 2, max: 2,
		run: func(a []Value) (Value, error) {
			n, err := count(a[1])
			if err != nil {
				return Value{}, err
			}
			return slice(a[0], utf8.RuneCountInString(a[0].String())-n, n)
		}},
	{Name: "mid", Group: "Text", Example: `mid(code, 4, 2)`, Does: "Characters from a place: 2 from the 4th", min: 3, max: 3,
		run: func(a []Value) (Value, error) {
			at, err := count(a[1])
			if err != nil {
				return Value{}, err
			}
			n, err := count(a[2])
			if err != nil {
				return Value{}, err
			}
			return slice(a[0], at-1, n)
		}},
	{Name: "part", Group: "Text", Example: `part(code, "-", 2)`, Does: "One piece of a text: the 2nd between dashes", min: 3, max: 3, run: partOfText},
	{Name: "length", Group: "Text", Example: `length(name)`, Does: "How many characters", min: 1, max: 1,
		run: func(a []Value) (Value, error) {
			return NumberValue(float64(utf8.RuneCountInString(a[0].String()))), nil
		}},
	{Name: "first", Group: "Choose", Example: `first(colour, base_colour, "Multi")`, Does: "The first one that is not empty", min: 1, max: -1,
		run: func(a []Value) (Value, error) {
			for _, v := range a {
				if v.Kind != Empty {
					return v, nil
				}
			}
			return Value{}, nil
		}},
	{Name: "switch", Group: "Choose", Example: `switch(size, "S", "Small", "L", "Large", size)`, Does: "Turns one value into another; the last one is for the rest", min: 3, max: -1, run: switchValue},
	{Name: "round", Group: "Numbers", Example: `round(mrp * 0.9, -1)`, Does: "To 2 decimals with 2, to tens with -1", min: 1, max: 2, run: numberOf(nearest, 0)},
	{Name: "roundup", Group: "Numbers", Example: `roundup(mrp, 100) - 1`, Does: "Up to the next 100; less 1 ends in 99", min: 1, max: 2, run: numberOf(toStep(math.Ceil, -1e-9), 1)},
	{Name: "rounddown", Group: "Numbers", Example: `rounddown(mrp, 50)`, Does: "Down to the 50 before it", min: 1, max: 2, run: numberOf(toStep(math.Floor, 1e-9), 1)},
	{Name: "number", Group: "Numbers", Example: `number(weight)`, Does: "Reads a text as a number, empty if it is not one", min: 1, max: 1,
		run: func(a []Value) (Value, error) {
			if n, ok := a[0].number(); ok {
				return NumberValue(n), nil
			}
			return Value{}, nil
		}},
	{Name: "decimals", Group: "Numbers", Example: `decimals(weight, 2)`, Does: "Always shows 2 decimals: 5.00", min: 2, max: 2, run: fixedDecimals},
	{Name: "min", Group: "Numbers", Example: `min(mrp, sale_price)`, Does: "The smallest", min: 1, max: -1, run: pick(func(a, b float64) bool { return a < b })},
	{Name: "max", Group: "Numbers", Example: `max(sale_price, floor_price)`, Does: "The largest", min: 1, max: -1, run: pick(func(a, b float64) bool { return a > b })},
	{Name: "today", Group: "Dates", Example: `today()`, Does: "Today as 2026-12-31", min: 0, max: 0,
		run: func([]Value) (Value, error) { return made(now().Format("2006-01-02")) }},
	{Name: "days", Group: "Dates", Example: `days(launch_date, today())`, Does: "Days from one date to another", min: 2, max: 2, run: daysBetween},
}

func joinText(a []Value) (Value, error) {
	var parts []string
	for _, v := range a[1:] {
		if v.Kind != Empty {
			parts = append(parts, v.String())
		}
	}
	return made(strings.Join(parts, a[0].String()))
}

func replaceText(a []Value) (Value, error) {
	text, find, with := a[0].String(), a[1].String(), a[2].String()
	if find == "" {
		return a[0], nil
	}
	if strings.Count(text, find)*len(with) > 4*MaxText { // before it is built, not after
		return Value{}, fmt.Errorf("the text is longer than %d characters", MaxText)
	}
	return made(strings.ReplaceAll(text, find, with))
}

func partOfText(a []Value) (Value, error) {
	n, err := count(a[2])
	if err != nil {
		return Value{}, err
	}
	var parts []string
	if sep := a[1].String(); strings.TrimSpace(sep) == "" {
		parts = strings.Fields(a[0].String())
	} else {
		parts = strings.Split(a[0].String(), sep)
	}
	if n < 1 || n > len(parts) {
		return Value{}, nil
	}
	return made(strings.TrimSpace(parts[n-1]))
}

func switchValue(a []Value) (Value, error) {
	i := 1
	for ; i+1 < len(a); i += 2 {
		if c, _ := compare(a[0], a[i]); c == 0 {
			return a[i+1], nil
		}
	}
	if i < len(a) {
		return a[i], nil
	}
	return Value{}, nil
}

func fixedDecimals(a []Value) (Value, error) {
	if a[0].Kind == Empty {
		return Value{}, nil
	}
	x, err := asNumber(a[0])
	if err != nil {
		return Value{}, err
	}
	d, err := count(a[1])
	if err != nil || d > 6 {
		return Value{}, fmt.Errorf("the second number is from 0 to 6")
	}
	x, _ = nearest(x, float64(d))
	return made(strconv.FormatFloat(x, 'f', d, 64))
}

func daysBetween(a []Value) (Value, error) {
	if a[0].Kind == Empty || a[1].Kind == Empty {
		return Value{}, nil
	}
	from, err := dateOf(a[0])
	if err != nil {
		return Value{}, err
	}
	to, err := dateOf(a[1])
	if err != nil {
		return Value{}, err
	}
	return NumberValue(math.Round(to.Sub(from).Hours() / 24)), nil
}

// pick is the smallest or largest of its numbers, ignoring empty ones.
func pick(better func(a, b float64) bool) func([]Value) (Value, error) {
	return func(args []Value) (Value, error) {
		var best float64
		found := false
		for _, v := range args {
			if v.Kind == Empty {
				continue
			}
			n, err := asNumber(v)
			if err != nil {
				return Value{}, err
			}
			if !found || better(n, best) {
				best, found = n, true
			}
		}
		if !found {
			return Value{}, nil
		}
		return NumberValue(best), nil
	}
}
