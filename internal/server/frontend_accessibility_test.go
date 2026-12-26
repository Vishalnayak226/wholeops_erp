package server

// Stage 47.6.3 / 47.6.4 - operator-width responsiveness and WCAG 2.2 AA,
// guarded by a test rather than by a one-time sweep (audit finding A-06/A-39).
//
// Why this exists as a test at all: an accessibility pass that is only ever
// performed is an accessibility pass that lasts until the next screen. This
// repo already answers that problem the same way three times over -
// route_capabilities_test.go parses routes.go, scope_policy_test.go parses the
// migration seeds, and the Stage 49 manifest test parses the whole surface -
// so this parses public/styles.css and public/index.html and fails the build
// when an invariant is dropped.
//
// WHAT THIS DOES NOT CLAIM. It checks the criteria that are decidable from the
// static assets: colour contrast of the design tokens, a global focus
// indicator, minimum target sizes, the reflow/drawer structure, and labelling
// in the application shell. Full WCAG 2.2 AA conformance across ~40
// dynamically-rendered screens needs axe-core driving a real browser over each
// one, which is 47.6.4's remaining work and is recorded as open in
// docs/micro_checklist.md. A green test here means the foundation holds, not
// that the product is certified.

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func readPublicAsset(t *testing.T, name string) string {
	t.Helper()
	// The test binary runs in internal/server; the assets are two levels up.
	path := filepath.Join("..", "..", "public", name)
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("could not read %s: %v", path, err)
	}
	return string(body)
}

// BLD-041: lists every lazy-loaded view chunk's filename (public/view-*.js),
// for checks that need to search wherever a given screen's code currently
// lives rather than assuming it is still in app.js.
func publicViewChunkNames(t *testing.T) []string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join("..", "..", "public", "view-*.js"))
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, len(matches))
	for i, m := range matches {
		names[i] = filepath.Base(m)
	}
	return names
}

// --- contrast (WCAG 2.1 SC 1.4.3, carried forward into 2.2) ----------------

type rgb struct{ r, g, b float64 }

func parseHex(hex string) (rgb, bool) {
	h := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	if len(h) != 6 {
		return rgb{}, false
	}
	v, err := strconv.ParseUint(h, 16, 32)
	if err != nil {
		return rgb{}, false
	}
	return rgb{
		r: float64((v >> 16) & 0xff),
		g: float64((v >> 8) & 0xff),
		b: float64(v & 0xff),
	}, true
}

// relativeLuminance is the WCAG formula, verbatim.
func relativeLuminance(c rgb) float64 {
	channel := func(v float64) float64 {
		s := v / 255.0
		if s <= 0.03928 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*channel(c.r) + 0.7152*channel(c.g) + 0.0722*channel(c.b)
}

func contrastRatio(fg, bg rgb) float64 {
	l1, l2 := relativeLuminance(fg), relativeLuminance(bg)
	if l2 > l1 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

var tokenDeclRe = regexp.MustCompile(`(--[a-z0-9-]+)\s*:\s*(#[0-9a-fA-F]{3,6}|var\(--[a-z0-9-]+\))\s*;`)

// tokenBlock pulls the colour tokens out of one `:root`-ish declaration block,
// as written: a hex value or another token's var(). Blocks are located by
// their opening selector text so each theme is read separately - a token that
// is only correct in one theme is exactly the kind of regression this catches.
func tokenBlock(t *testing.T, css, startMarker string) map[string]string {
	t.Helper()
	i := strings.Index(css, startMarker)
	if i < 0 {
		t.Fatalf("could not find the %q token block in styles.css", startMarker)
	}
	end := strings.Index(css[i:], "\n}")
	if end < 0 {
		t.Fatalf("token block %q is not closed", startMarker)
	}
	out := map[string]string{}
	for _, m := range tokenDeclRe.FindAllStringSubmatch(css[i:i+end], -1) {
		out[m[1]] = m[2]
	}
	if len(out) == 0 {
		t.Fatalf("token block %q yielded no colours", startMarker)
	}
	return out
}

// themeColours lays the blocks over each other as the browser does, the last
// one winning, then follows every var() to its colour.
func themeColours(blocks ...map[string]string) map[string]rgb {
	merged := map[string]string{}
	for _, b := range blocks {
		for k, v := range b {
			merged[k] = v
		}
	}
	out := map[string]rgb{}
	for k, v := range merged {
		for hops := 0; hops < 5 && strings.HasPrefix(v, "var("); hops++ {
			v = merged[v[len("var("):len(v)-1]]
		}
		if c, ok := parseHex(v); ok {
			out[k] = c
		}
	}
	return out
}

// TestDesignTokenContrastMeetsAA checks every foreground/background pairing the
// status vocabulary actually uses, in every light look and in dark.
//
// These pairings are not hypothetical: they are what the RF status line, the
// POS price cells and every toast render with, and an operator reads them on a
// device in a warehouse aisle - which is the worst viewing condition this
// product has.
func TestDesignTokenContrastMeetsAA(t *testing.T) {
	css := readPublicAsset(t, "styles.css")

	// Both dark blocks, not one. "system" is the default setting, so a token
	// that is correct in the explicit dark block and wrong in the media block
	// is wrong for every user who never opened the Theme list.
	soft := tokenBlock(t, css, ":root {")
	dark := tokenBlock(t, css, `:root[data-theme="dark"] {`)
	systemDark := tokenBlock(t, css, `:root:not([data-theme="light"]) {`)
	flat := tokenBlock(t, css, `:root:where([data-look="porcelain"], [data-look="indigo"]) {`)
	themes := map[string]map[string]rgb{
		"soft":        themeColours(soft),
		"ink":         themeColours(soft, tokenBlock(t, css, `:root:where([data-look="ink"]) {`)),
		"porcelain":   themeColours(soft, tokenBlock(t, css, `:root:where([data-look="porcelain"]) {`), flat),
		"indigo":      themeColours(soft, tokenBlock(t, css, `:root:where([data-look="indigo"]) {`), flat),
		"dark":        themeColours(soft, dark),
		"system-dark": themeColours(soft, systemDark),
	}

	// fg -> bg pairs that real rules put together. Normal-size text, so the
	// AA threshold is 4.5:1 (SC 1.4.3).
	pairs := []struct{ fg, bg string }{
		{"--text-main", "--panel-bg"},
		{"--text-main", "--bg-color"},
		{"--text-muted", "--panel-bg"},
		{"--danger-strong", "--danger-soft-bg"},
		{"--warning-strong", "--warning-soft-bg"},
		{"--success-strong", "--success-soft-bg"},
		{"--on-primary", "--primary-color"},
		// 560.2: text drawn straight on a panel or the page, outside a tinted chip.
		{"--accent-text", "--panel-bg"},
		{"--accent-text", "--primary-light"},
		{"--danger-color", "--panel-bg"},
		{"--warning-color", "--panel-bg"},
		{"--success-color", "--panel-bg"},
		{"--danger-color", "--surface-subtle"},
		{"--text-placeholder", "--panel-bg"},
		// 616.1: a menu's rows sit on --panel-raised, and a row under the
		// pointer on --hover-bg.
		{"--text-muted", "--panel-raised"},
		{"--accent-text", "--panel-raised"},
		{"--danger-color", "--panel-raised"},
		{"--text-main", "--hover-bg"},
		{"--text-muted", "--hover-bg"},
		// 667.1: the page and the subtle surface are grey now, not near white,
		// so words drawn straight on them are checked too.
		{"--text-muted", "--bg-color"},
		{"--text-muted", "--surface-subtle"},
		{"--accent-text", "--bg-color"},
		{"--accent-text", "--surface-subtle"},
		{"--danger-color", "--bg-color"},
		{"--warning-color", "--bg-color"},
		{"--warning-color", "--surface-subtle"},
		{"--success-color", "--bg-color"},
		{"--success-color", "--surface-subtle"},
		{"--text-main", "--nav-bg"},
		{"--text-muted", "--nav-bg"},
		{"--nav-active-text", "--nav-active-bg"},
		{"--text-main", "--header-bg"},
		{"--text-main", "--input-bg"},
		{"--text-placeholder", "--input-bg"},
		{"--text-placeholder", "--search-bg"},
	}

	// A dark block that leaves out a light colour shows that light colour, so
	// for every token paired above both blocks name their own.
	for _, p := range pairs {
		for _, token := range []string{p.fg, p.bg} {
			for theme, block := range map[string]map[string]string{"dark": dark, "system-dark": systemDark} {
				if strings.HasPrefix(soft[token], "#") && block[token] == "" {
					t.Errorf("[%s] %s is not set, so dark shows the light theme's %s", theme, token, soft[token])
				}
			}
		}
	}

	for theme, tokens := range themes {
		for _, p := range pairs {
			fg, okFg := tokens[p.fg]
			bg, okBg := tokens[p.bg]
			if !okFg || !okBg {
				// A token missing from a theme block is itself the bug the
				// stylesheet's own "no literal colours below the token blocks"
				// rule exists to prevent.
				t.Errorf("[%s] %s on %s: one of the tokens is not defined in this theme (fg=%v bg=%v)", theme, p.fg, p.bg, okFg, okBg)
				continue
			}
			if ratio := contrastRatio(fg, bg); ratio < 4.5 {
				t.Errorf("[%s] %s on %s has contrast %.2f:1, below the WCAG AA minimum of 4.5:1 for normal text. "+
					"An operator reads this on a device in an aisle; adjust the token, not the place it is used.",
					theme, p.fg, p.bg, ratio)
			}
		}
	}
}

// TestThemeChoicesAgree (667.1): the Theme list in index.html, app.js,
// theme-boot.js, the server and styles.css each name the looks. One missing
// from any of them would be refused on save, or flash another look on load.
func TestThemeChoicesAgree(t *testing.T) {
	css, app := readPublicAsset(t, "styles.css"), readPublicAsset(t, "app.js")
	boot, html := readPublicAsset(t, "theme-boot.js"), readPublicAsset(t, "index.html")

	looks := regexp.MustCompile(`LIGHT_LOOKS = \[([^\]]+)\]`).FindStringSubmatch(app)
	if looks == nil {
		t.Fatal("app.js no longer declares LIGHT_LOOKS")
	}
	names := regexp.MustCompile(`[a-z]+`).FindAllString(looks[1], -1)

	if want := "/^(" + strings.Join(names, "|") + ")$/"; !strings.Contains(boot, want) {
		t.Errorf("theme-boot.js does not test for %s, so a look app.js offers flashes another one on load", want)
	}
	var listed []string
	for _, m := range regexp.MustCompile(`data-theme-choice="([a-z]+)"`).FindAllStringSubmatch(html, -1) {
		listed = append(listed, m[1])
	}
	if got, want := strings.Join(listed, " "), strings.Join(append(append([]string{}, names...), "dark"), " "); got != want {
		t.Errorf("the Theme list in index.html offers %q, app.js knows %q", got, want)
	}
	for _, name := range append([]string{"dark", "light", "system"}, names...) {
		if !allowedThemes[name] {
			t.Errorf("the server refuses to save the theme %q", name)
		}
	}
	if len(allowedThemes) != len(names)+3 {
		t.Errorf("the server allows %d themes, app.js knows %d", len(allowedThemes), len(names)+3)
	}
	// The first look is :root itself; every other one has its own block.
	for _, name := range names[1:] {
		if !strings.Contains(css, `:root:where([data-look="`+name+`"]) {`) {
			t.Errorf("styles.css has no colours for the look %q", name)
		}
	}
	// Each miniature in the list shows its look's own colours (674.1), so a look
	// that is recoloured takes its picture along.
	block := func(open string) map[string]string {
		_, rest, found := strings.Cut(css, "\n"+open+" {")
		if !found {
			t.Fatalf("styles.css has no %s block", open)
		}
		rest, _, _ = strings.Cut(rest, "}")
		vars := map[string]string{}
		for _, m := range regexp.MustCompile(`(--[a-z0-9-]+):\s*([^;]+);`).FindAllStringSubmatch(rest, -1) {
			vars[m[1]] = m[2]
		}
		return vars
	}
	base := block(":root")
	for _, name := range append(append([]string{}, names...), "dark") {
		own := base
		if name == "dark" {
			own = block(`:root[data-theme="dark"]`)
		} else if name != names[0] {
			own = block(`:root:where([data-look="` + name + `"])`)
		}
		colour := func(token string) string {
			v := own[token]
			if v == "" {
				v = base[token]
			}
			if ref := regexp.MustCompile(`^var\((--[a-z-]+)\)$`).FindStringSubmatch(v); ref != nil {
				if v = own[ref[1]]; v == "" {
					v = base[ref[1]]
				}
			}
			return v
		}
		tile := block(`.theme-pick[data-theme-choice="` + name + `"]`)
		for part, token := range map[string]string{"--look-page": "--bg-color", "--look-menu": "--nav-bg", "--look-panel": "--panel-bg", "--look-ink": "--primary-color"} {
			if want := colour(token); tile[part] == "" || tile[part] != want {
				t.Errorf("the %s miniature has %s %q, the theme's %s is %q", name, part, tile[part], token, want)
			}
		}
	}
	// With "reduce motion" on, any transition longer than 0s left the menu icons
	// painted in the old theme's colour after 5 of 24 switches in Edge.
	if !strings.Contains(css, "transition-duration: 0s !important") {
		t.Error("styles.css no longer turns transitions off for reduced motion, so a switch can leave the old theme's icons on screen")
	}
}

// TestNoHoverSinksToThePage walks every stylesheet in public/ (616.1). In the
// dark theme --bg-color is darker than the panel a row sits on, so a hover or
// open-row rule painted with it turned the row into a hole instead of lifting
// it: the sidebar, the menus, table rows, buttons. Such a rule uses --hover-bg,
// which is the same colour in light and a lighter one in dark.
func TestNoHoverSinksToThePage(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "public", "*.css"))
	if err != nil || len(files) == 0 {
		t.Fatalf("public/*.css: %d files, %v", len(files), err)
	}
	comment := regexp.MustCompile(`(?s)/\*.*?\*/`)
	rule := regexp.MustCompile(`([^{}]+)\{([^{}]*)\}`)
	sinks := regexp.MustCompile(`background(-color)?\s*:\s*var\(--bg-color\)`)
	lit := regexp.MustCompile(`:hover|[.-]open\b`)
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		css := comment.ReplaceAllString(string(raw), "")
		for _, m := range rule.FindAllStringSubmatch(css, -1) {
			if lit.MatchString(m[1]) && sinks.MatchString(m[2]) {
				t.Errorf("%s: %q paints a hovered or open row with --bg-color, which sinks it below the panel in the dark theme; use var(--hover-bg)",
					filepath.Base(f), strings.TrimSpace(m[1]))
			}
		}
	}
}

// --- structural criteria ---------------------------------------------------

// TestOperatorWidthLayoutInvariants asserts the 47.6.3 structure exists: below
// the operator breakpoint the sidebar must leave the layout flow, and a wide
// table must scroll inside its own panel rather than pushing the page sideways.
//
// Asserted against the stylesheet rather than a rendered browser because that
// is what makes it cheap enough to run on every build - and because the
// regression this guards against is somebody deleting a rule, which is exactly
// what a source assertion catches.
func TestOperatorWidthLayoutInvariants(t *testing.T) {
	css := readPublicAsset(t, "styles.css")

	breakpoint := "@media (max-width: 820px) {"
	i := strings.Index(css, breakpoint)
	if i < 0 {
		t.Fatal("the operator-width breakpoint (max-width: 820px) is gone from styles.css. " +
			"Without it the 270px sidebar takes 69% of a 390px device and the application gets 120px - audit A-06/A-39.")
	}
	// Read to the end of the media block by brace balance, so a rule added
	// inside it later is still covered.
	block := balancedBlock(css[i+len(breakpoint)-1:])

	required := []struct{ needle, why string }{
		{"transform: translateX(-100%)", "the sidebar must go off-canvas at operator widths, not merely narrow"},
		{"overflow-x: auto", "a wide table must scroll inside .table-panel; without it the PAGE scrolls sideways and columns are unreachable"},
		{"flex-wrap: wrap", "filter/action rows must reflow rather than overflow"},
		{"min-height: 44px", "the controls an operator drives on a device need a real touch target"},
	}
	for _, r := range required {
		if !strings.Contains(block, r.needle) {
			t.Errorf("the operator breakpoint no longer contains %q - %s", r.needle, r.why)
		}
	}

	// SC 1.4.10 Reflow: 320 CSS px is the criterion's own threshold.
	if !strings.Contains(css, "@media (max-width: 400px) {") {
		t.Error("the narrow-reflow block (max-width: 400px) is gone; WCAG 2.2 SC 1.4.10 requires the page to remain usable without 2D scrolling down to 320 CSS px")
	}
}

// TestGlobalFocusAndTargetSizeInvariants covers the two WCAG 2.2 AA criteria
// that are decidable from the stylesheet alone.
func TestGlobalFocusAndTargetSizeInvariants(t *testing.T) {
	css := readPublicAsset(t, "styles.css")

	// SC 2.4.7 Focus Visible - and specifically a GLOBAL rule. Before Stage
	// 47.6.4 there were focus rings on about eight components out of the whole
	// application, so keyboard and scanner-driven navigation was invisible
	// everywhere else.
	if !strings.Contains(css, ":where(a, button, input, select, textarea, summary, [tabindex]):focus-visible") {
		t.Error("the global :focus-visible rule is gone. A focus ring on a handful of components is not SC 2.4.7 - " +
			"an operator driving this with a ring scanner has nothing else to tell them where they are.")
	}
	// SC 2.4.11 Focus Not Obscured (Minimum), new in WCAG 2.2: the ring must
	// not be hidden behind a sticky header.
	// Anchored on the GLOBAL selector, not on the first ":focus-visible {" in
	// the file - there are component-level focus rules far above it, and an
	// earlier draft of this assertion matched one of those and reported a
	// missing z-index that was never missing.
	focusRule := sliceAfter(css, ":where(a, button, input, select, textarea, summary, [tabindex]):focus-visible", 400)
	if !strings.Contains(focusRule, "z-index") {
		t.Error("the global focus rule no longer lifts the focused control above sticky headers (SC 2.4.11 Focus Not Obscured)")
	}

	// SC 2.5.8 Target Size (Minimum) is 24x24 CSS px at Level AA.
	if !strings.Contains(css, "min-width: 24px") || !strings.Contains(css, "min-height: 24px") {
		t.Error("the 24x24 minimum target size for .action-btn/.btn/.icon-btn is gone (WCAG 2.2 SC 2.5.8, Level AA)")
	}
}

// TestApplicationShellInputsAreLabelled checks SC 1.3.1/3.3.2 for the static
// shell. A placeholder is deliberately NOT accepted as a label: it disappears
// the moment the field has content, which is precisely when a returning
// operator needs to know what the field is.
func TestApplicationShellInputsAreLabelled(t *testing.T) {
	html := readPublicAsset(t, "index.html")

	labelFor := map[string]bool{}
	for _, m := range regexp.MustCompile(`<label[^>]*\sfor="([^"]+)"`).FindAllStringSubmatch(html, -1) {
		labelFor[m[1]] = true
	}

	inputRe := regexp.MustCompile(`(?s)<(input|select|textarea)\b[^>]*>`)
	idRe := regexp.MustCompile(`\sid="([^"]+)"`)
	typeRe := regexp.MustCompile(`\stype="([^"]+)"`)

	// A control WRAPPED in a <label> is implicitly associated and needs no
	// for= at all - that is valid HTML and valid WCAG, and an earlier draft of
	// this test reported two correctly-labelled checkboxes as failures because
	// it only looked for explicit association.
	wrappedByLabel := func(start int) bool {
		open := strings.LastIndex(html[:start], "<label")
		if open < 0 {
			return false
		}
		return !strings.Contains(html[open:start], "</label>")
	}

	var unlabelled []string
	for _, loc := range inputRe.FindAllStringIndex(html, -1) {
		tag := html[loc[0]:loc[1]]
		typ := ""
		if m := typeRe.FindStringSubmatch(tag); m != nil {
			typ = strings.ToLower(m[1])
		}
		// Hidden fields carry no visible affordance, and submit buttons carry
		// their own accessible name in `value`.
		if typ == "hidden" || typ == "submit" || typ == "button" {
			continue
		}
		if strings.Contains(tag, "aria-label=") || strings.Contains(tag, "aria-labelledby=") {
			continue
		}
		if wrappedByLabel(loc[0]) {
			continue
		}
		id := ""
		if m := idRe.FindStringSubmatch(tag); m != nil {
			id = m[1]
		}
		if id != "" && labelFor[id] {
			continue
		}
		name := id
		if name == "" {
			name = strings.TrimSpace(tag)
			if len(name) > 70 {
				name = name[:70] + "..."
			}
		}
		unlabelled = append(unlabelled, name)
	}

	if len(unlabelled) > 0 {
		t.Errorf("%d control(s) in the application shell have no <label for>, aria-label or aria-labelledby "+
			"(WCAG SC 1.3.1 / 3.3.2 - a placeholder does not count, it vanishes as soon as the field has content):\n  %s",
			len(unlabelled), strings.Join(unlabelled, "\n  "))
	}
}

// TestRFOutcomeVocabularyIsComplete guards 47.6.4's own list. The item names
// six outcomes because an operator has to tell them apart without reading, and
// collapsing any two of them back into a single "error" is the regression.
func TestRFOutcomeVocabularyIsComplete(t *testing.T) {
	// BLD-041: RF_OUTCOMES itself now lives in whichever lazy-loaded view
	// module exports the RF screens (view-rf-traceability.js as of this
	// writing), not necessarily app.js - search the shell plus every lazy
	// view chunk rather than hardcoding one file, so a future chunk reshuffle
	// doesn't silently defeat this check the way the app.js-only read did.
	js := readPublicAsset(t, "app.js")
	for _, chunk := range publicViewChunkNames(t) {
		js += "\n" + readPublicAsset(t, chunk)
	}
	// Stage 135.7: the RF screen's rules moved to its lazy rf.css.
	css := readPublicAsset(t, "styles.css") + readPublicAsset(t, "rf.css")

	for _, outcome := range []string{"ok", "duplicate", "wrong_item", "owner_mismatch", "hold", "error", "offline"} {
		if !regexp.MustCompile(`(?m)^\s*` + regexp.QuoteMeta(outcome) + `:\s*\{\s*vibrate:`).MatchString(js) {
			t.Errorf("the RF outcome %q has no entry in RF_OUTCOMES; it would fall through with no sound or vibration at all", outcome)
		}
		if !strings.Contains(css, ".rf-status-"+outcome+" ") && !strings.Contains(css, ".rf-status-"+outcome+" {") {
			t.Errorf("the RF outcome %q has no .rf-status-%s style; colour and border weight are two of its four signal channels", outcome, outcome)
		}
	}

	// Each outcome must be distinguishable without colour, so the tones must
	// actually differ from one another.
	toneRe := regexp.MustCompile(`tone:\s*(\d+)`)
	seen := map[string]string{}
	entryRe := regexp.MustCompile(`(?m)^\s*([a-z_]+):\s*\{[^}]*\}`)
	for _, m := range entryRe.FindAllStringSubmatch(sliceAfter(js, "const RF_OUTCOMES = {", 1400), -1) {
		tm := toneRe.FindStringSubmatch(m[0])
		if tm == nil {
			continue
		}
		if prev, dup := seen[tm[1]]; dup {
			t.Errorf("outcomes %q and %q share the tone %sHz; an operator cannot tell them apart without looking", prev, m[1], tm[1])
		}
		seen[tm[1]] = m[1]
	}
}

// --- small parsing helpers -------------------------------------------------

// balancedBlock returns the text of a brace-balanced block starting at the
// first "{" of s.
func balancedBlock(s string) string {
	start := strings.Index(s, "{")
	if start < 0 {
		return ""
	}
	depth := 0
	for i := start; i < len(s); i++ {
		switch s[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return s[start : i+1]
			}
		}
	}
	return s[start:]
}

// sliceAfter returns up to n bytes following marker, or "" when absent.
func sliceAfter(s, marker string, n int) string {
	i := strings.Index(s, marker)
	if i < 0 {
		return ""
	}
	end := i + n
	if end > len(s) {
		end = len(s)
	}
	return s[i:end]
}

var _ = fmt.Sprintf // keep fmt imported for future assertions without churn
