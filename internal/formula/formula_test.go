package formula

import (
	"errors"
	"strings"
	"testing"
	"time"
)

var ring = map[string]interface{}{
	"item_name": "solitaire SS  ring", "brand": "AURUM", "category": "Rings", "weight": 5.5, "mrp": 1299.0, "sale_price": "999",
	"colour": "Rose Gold", "size": "", "code": "RNG-114-RG", "launch_date": "2026-12-01", "metal purity": "18K", "certified": true, "note": "it's \"new\"",
}

func get(name string) Value { return ValueOf(ring[strings.ToLower(name)]) }

func TestFormulas(t *testing.T) {
	now = func() time.Time { return time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC) }
	defer func() { now = time.Now }()
	for src, want := range map[string]string{
		// The three in the product paper.
		`IF category = "Rings" AND weight > 5 THEN "Statement" ELSE "Everyday"`: "Statement",
		`title(brand & " " & trim(item_name)) & " - " & colour`:                 "Aurum Solitaire Ss Ring - Rose Gold",
		`round(mrp * 0.9, -1)`: "1170",
		// Choosing.
		`IF(weight > 10, "Heavy", IF(weight > 5, "Medium", "Light"))`:               "Medium",
		`IF (weight > 5) AND (category = "rings") THEN "a" ELSE "b"`:                "a",
		`IF weight > 10 THEN "Heavy" ELSE IF weight > 5 THEN "Medium" ELSE "Light"`: "Medium",
		`CASE WHEN weight > 10 THEN 'Heavy' WHEN weight > 5 THEN 'Medium' END`:      "Medium",
		`IF category = "Chains" THEN "x"`:                                           "",
		`first(size, colour, "Multi")`:                                              "Rose Gold",
		`switch(category, "Chains", "C", "Rings", "R", "Other")`:                    "R",
		`switch(category, "Chains", "C", "Other")`:                                  "Other",
		// Comparing, without regard to capitals.
		`category IN ("chains", "RINGS")`:                          "Yes",
		`category NOT IN ("chains", "RINGS")`:                      "No",
		`colour CONTAINS "gold"`:                                   "Yes",
		`colour NOT CONTAINS "silver" AND colour ENDS WITH "GOLD"`: "Yes",
		`code STARTS WITH "rng-"`:                                  "Yes",
		`contains(colour, "gold") AND starts with(code, "rng-")`:   "Yes",
		`starts(code, "x") OR ends(colour, "silver")`:              "No",
		`code LIKE "RNG-%-__"`:                                     "Yes",
		`code LIKE "RNG-%-_"`:                                      "No",
		`weight BETWEEN 5 AND 6 AND mrp <> 1300`:                   "Yes",
		`size BETWEEN 5 AND 6`:                                     "No",
		`size IS EMPTY AND colour IS NOT EMPTY`:                    "Yes",
		`size > 5 OR size < 5`:                                     "No",
		`size = "" AND NOT colour = ""`:                            "Yes",
		`certified = "yes" AND certified`:                          "Yes",
		`launch_date < today() AND launch_date >= "2026-12-01"`:    "Yes",
		// Numbers: a text that is a number counts; an empty one stays empty.
		`sale_price * 2 + 1`:         "1999",
		`2 + 3 * 4 - 10 / 4`:         "11.5",
		`-(2 + 3) % 3`:               "-2",
		`mrp - size`:                 "",
		`roundup(mrp, 100) - 1`:      "1299",
		`roundup(1300, 100)`:         "1300",
		`rounddown(mrp, 50)`:         "1250",
		`round(2.675, 2)`:            "2.68",
		`round(-2.675, 2)`:           "-2.68",
		`decimals(weight, 2) & " g"`: "5.50 g",
		`min(mrp, sale_price, size)`: "999",
		`max(mrp, sale_price)`:       "1299",
		`0.1 + 0.2`:                  "0.3",
		`days(launch_date, today())`: "15",
		`number(colour)`:             "",
		// Text.
		`join(" · ", brand, size, colour)`:                 "AURUM · Rose Gold",
		`replace(item_name, "SS", "Stainless Steel")`:      "solitaire Stainless Steel  ring",
		`left(code, 3) & mid(code, 5, 3) & right(code, 2)`: "RNG114RG",
		`left(code, 99)`:  "RNG-114-RG",
		`right(code, 99)`: "RNG-114-RG",
		`part(code, "-", 2) & "/" & part(colour, " ", 2)`: "114/Gold",
		`[Metal Purity] & ' ' & note & " ""ok"""`:         `18K it's "new" "ok"`,
		`"a" || 'b' & length("héllo")`:                    "ab5",
		`upper("ring’s") & lower("ÉTÉ")`:                  "RING’Sété",
	} {
		f, err := Parse(src)
		if err != nil {
			t.Errorf("%s\n  was refused: %v", src, err)
			continue
		}
		v, err := f.Run(get)
		if err != nil {
			t.Errorf("%s\n  failed: %v", src, err)
			continue
		}
		if v.String() != want {
			t.Errorf("%s\n  = %q, want %q", src, v.String(), want)
		}
	}
}

// A wrong formula cannot be saved; the message says what and where.
// The owner's Unbxd habit (635.3): logic written the way Python reads gives
// the same answers, with no Python behind it.
func TestPythonSpellings(t *testing.T) {
	for src, want := range map[string]string{
		`colour.upper()`:                                 "ROSE GOLD",
		`item_name.title().strip()`:                      "Solitaire Ss Ring",
		`item_name.replace("SS", "Stainless Steel")`:     "solitaire Stainless Steel  ring",
		`code.startswith("rng") and code.endswith("RG")`: "Yes",
		`brand + " " + colour`:                           "AURUM Rose Gold",
		`colour + size`:                                  "Rose Gold",
		`mrp + 1`:                                        "1300",
		`sale_price + 1`:                                 "1000",
		`"Statement" if weight > 5 else "Everyday"`:      "Statement",
		`"gold" in colour`:                               "Yes",
		`"silver" not in colour`:                         "Yes",
		`category in ("Chains", "Rings")`:                "Yes",
		`len(code)`:                                      "10",
		`str(weight) + " g"`:                             "5.5 g",
		`int(weight)`:                                    "5",
		`float(sale_price) * 2`:                          "1998",
		`size is None`:                                   "Yes",
		`colour is not None`:                             "Yes",
		`return brand.title()`:                           "Aurum",
		`if category == "Chains": return "C"`:            "",
		"# what the tag says\nif category == \"Chains\":\n    return \"Chain\"\nelif weight > 5:\n    return \"Statement\"\nelse:\n    return \"Everyday\"": "Statement",
		"if category == \"Chains\":\n    return \"Chain\"\nif colour.endswith(\"gold\"):\n    return colour.upper()\nreturn \"Other\"":                      "ROSE GOLD",
		"if category != \"Rings\":\n    return \"x\"\nreturn \"Ring\" if weight > 9 else \"Small ring\"":                                                    "Small ring",
	} {
		f, err := Parse(src)
		if err != nil {
			t.Errorf("%s\n  was refused: %v", src, err)
			continue
		}
		v, err := f.Run(get)
		if err != nil || v.String() != want {
			t.Errorf("%s\n  = %q, %v; want %q", src, v.String(), err, want)
		}
	}
	for src, want := range map[string]struct {
		says string
		at   int
	}{
		`colour.shout()`:     {"After a dot write", 6},
		`colour.upper`:       {"Write upper() with its brackets", 7},
		`colour.upper(1)`:    {"upper is written name.upper()", 7},
		`if size: "x"`:       {"", -1}, // a colon then a value is fine
		`channel.key & "x"`:  {"in [brackets]", 7},
		`category IN "Ring"`: {"IN needs (", 12},
	} {
		_, err := Parse(src)
		if want.at < 0 {
			if err != nil {
				t.Errorf("%s was refused: %v", src, err)
			}
			continue
		}
		var e *Error
		if !errors.As(err, &e) || !strings.Contains(e.Message, want.says) || e.Offset != want.at {
			t.Errorf("%s\n  says %v, want %q at %d", src, err, want.says, want.at)
		}
	}
}

func TestWrongFormulasAreExplained(t *testing.T) {
	for src, want := range map[string]struct {
		says string
		at   int
	}{
		``:                                    {"Write a formula", 0},
		`titel(brand)`:                        {"Did you mean title?", 0},
		`brand & `:                            {"stops too early", 8},
		`brand colour`:                        {"missing before “colour”", 6},
		`"Rings`:                              {"add the second quote", 0},
		`(weight + 1`:                         {"not closed", 0},
		`IF (weight > 1 THEN 2`:               {"not closed", 3},
		`[metal`:                              {"add ]", 0},
		`IF weight > 5 "x"`:                   {"IF needs THEN", 14},
		`round(mrp, 1, 2)`:                    {"is written round(", 0},
		`size IS "S"`:                         {"EMPTY or NOT EMPTY", 8},
		`category IN "Rings"`:                 {"IN needs (", 12},
		`1.2.3`:                               {"not a number", 0},
		`brand; colour`:                       {"not used in a formula", 5},
		`AND brand`:                           {"value is missing before “AND”", 0},
		`contains(colour)`:                    {"“CONTAINS” needs two values", 0},
		`CONTAINS "gold"`:                     {"value is missing before “CONTAINS”", 0},
		strings.Repeat("(", 60) + "1":         {"at most 40", 40},
		"1" + strings.Repeat("+1", 300):       {"at most 400 steps", 400},
		`"` + strings.Repeat("x", 4100) + `"`: {"at most 4000", 4000},
	} {
		_, err := Parse(src)
		var e *Error
		if !errors.As(err, &e) {
			t.Errorf("%s\n  was accepted", clip(src, 60))
			continue
		}
		if !strings.Contains(e.Message, want.says) || e.Offset != want.at {
			t.Errorf("%s\n  says %q at %d, want %q at %d", clip(src, 60), e.Message, e.Offset, want.says, want.at)
		}
	}
}

// What cannot be known until it runs is an error for that record, not a crash
// and not a wrong value.
func TestFailuresWhileRunning(t *testing.T) {
	for src, want := range map[string]string{
		`mrp / 0`:               "divides by zero",
		`mrp % 0`:               "divides by zero",
		`colour * 2`:            "not a number",
		`days(colour, today())`: "not a date",
		`left(code, -1)`:        "out of range",
		`roundup(mrp, 0)`:       "more than zero",
		`round(mrp, 99)`:        "from -12 to 6",
	} {
		f, err := Parse(src)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		if v, err := f.Run(get); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s = %q, %v; want an error with %q", src, v.String(), err, want)
		}
	}
	// A formula cannot build a huge text, whatever it is fed.
	long := func(string) Value { return TextValue(strings.Repeat("a", 15000)) }
	for _, src := range []string{`a & a`, `replace(a, "a", a)`, `join("", a, a)`} {
		f, err := Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Run(long); err == nil || !strings.Contains(err.Error(), "longer than") {
			t.Errorf("%s built a text past the limit: %v", src, err)
		}
	}
}

func TestNamesAndHelp(t *testing.T) {
	f, err := Parse(`IF Category = "Rings" THEN [Metal Purity] & category ELSE size`)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, n := range f.Names() {
		got = append(got, n.Name)
	}
	if strings.Join(got, "|") != "Category|Metal Purity|size" {
		t.Fatalf("names = %v", got)
	}
	// Every example in the help is a formula that can be read.
	for _, fn := range Functions() {
		if _, err := Parse(fn.Example); err != nil {
			t.Errorf("the help example %s is refused: %v", fn.Example, err)
		}
		if fn.Does == "" || fn.Group == "" {
			t.Errorf("%s has no help", fn.Name)
		}
	}
}

// Whatever is typed, reading it ends with a formula or an explanation.
func FuzzParse(f *testing.F) {
	for _, s := range []string{`IF a THEN b`, `a & "b`, `((((`, `a LIKE "%%%%"`, `-1`, `IF(`, `IF (IF (IF (a`, `CASE WHEN`, "\x00", `“a” & ‘b’`} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, src string) {
		parsed, err := Parse(src)
		if err != nil {
			var e *Error
			if !errors.As(err, &e) {
				t.Fatalf("%q: %v is not explained", src, err)
			}
			return
		}
		_, _ = parsed.Run(get)
	})
}
