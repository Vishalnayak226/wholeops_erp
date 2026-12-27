package repolayout

// Item 678.1: free text is cut to a size only through engines.CutText. Go cuts
// a string by bytes, so a plain s[:60] can end in the middle of a curly quote
// or a Hindi letter, and PostgreSQL then refuses the whole row: a settings
// change at a client lost its audit entry that way, and a failing job could
// lose its own error.
//
// The guard finds the cuts by their shape, then asks Go's type checker which
// of them cut text rather than a list.

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/printer"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// shortCut: a literal cut under this many bytes is a code, a date or a prefix
// (s[:10] of a timestamp), not an excerpt of free text.
const shortCut = 40

// neverBroken are cuts of text the app writes itself, one byte a character.
var neverBroken = map[string]string{
	"engines/document_mail.go enc[:76]":          "base64",
	"engines/report_alerts.go old[:alertKeyLen]": "a list of hex keys, all one length",
}

func exprText(e ast.Expr) string {
	var b strings.Builder
	_ = printer.Fprint(&b, token.NewFileSet(), e)
	return b.String()
}

// lenBound returns x and B of a comparison of len(x) with B.
func lenBound(e ast.Expr) (x string, bound ast.Expr) {
	cmp, ok := e.(*ast.BinaryExpr)
	if !ok {
		return "", nil
	}
	switch cmp.Op {
	case token.GTR, token.GEQ, token.LSS, token.LEQ:
	default:
		return "", nil
	}
	for _, side := range [][2]ast.Expr{{cmp.X, cmp.Y}, {cmp.Y, cmp.X}} {
		if call, ok := side[0].(*ast.CallExpr); ok && len(call.Args) == 1 && exprText(call.Fun) == "len" {
			return exprText(call.Args[0]), side[1]
		}
	}
	return "", nil
}

// counters names the variables a loop of n counts up or down: s[:i] at such a
// place is a scan over s.
func counters(n ast.Node) map[string]bool {
	out := map[string]bool{}
	ast.Inspect(n, func(n ast.Node) bool {
		if step, ok := n.(*ast.IncDecStmt); ok {
			out[exprText(step.X)] = true
		}
		return true
	})
	return out
}

// textCut is one place that may cut text by bytes. fromBytes: the bytes cut
// become text on the spot, string(raw[:200]).
type textCut struct {
	slice     *ast.SliceExpr
	fromBytes bool
}

// cutShapes returns the places of one declaration shaped like an excerpt:
// x[:B] where the declaration also compares len(x) with B, and x[:N] + "...".
// A bound that is another text's length, or a loop's counter, is a prefix check
// or a scan.
func cutShapes(decl ast.Node) []textCut {
	bounds, count := map[string]bool{}, counters(decl)
	ast.Inspect(decl, func(n ast.Node) bool {
		if e, ok := n.(ast.Expr); ok {
			if x, b := lenBound(e); x != "" && !count[exprText(b)] && !strings.HasPrefix(exprText(b), "len(") {
				if n, err := strconv.Atoi(exprText(b)); err != nil || n >= shortCut {
					bounds[x+"|"+exprText(b)] = true
				}
			}
		}
		return true
	})
	cut := func(e ast.Expr) (*ast.SliceExpr, string) {
		s, ok := e.(*ast.SliceExpr)
		if !ok || s.Low != nil || s.High == nil || s.Max != nil {
			return nil, ""
		}
		high := s.High
		if minus, ok := high.(*ast.BinaryExpr); ok && minus.Op == token.SUB { // s[:max-3]
			high = minus.X
		}
		return s, exprText(s.X) + "|" + exprText(high)
	}
	found, toText := map[*ast.SliceExpr]bool{}, map[*ast.SliceExpr]bool{}
	ast.Inspect(decl, func(n ast.Node) bool {
		if e, ok := n.(ast.Expr); ok {
			if s, key := cut(e); s != nil && bounds[key] {
				found[s] = true
			}
		}
		switch v := n.(type) {
		case *ast.CallExpr:
			if len(v.Args) == 1 && exprText(v.Fun) == "string" {
				if s, ok := v.Args[0].(*ast.SliceExpr); ok {
					toText[s] = true
				}
			}
		case *ast.BinaryExpr:
			if s, _ := cut(v.X); s != nil && v.Op == token.ADD {
				if tail := exprText(v.Y); strings.HasPrefix(tail, `"...`) || strings.HasPrefix(tail, `"…`) {
					found[s] = true
				}
			}
		}
		return true
	})
	var out []textCut
	for s := range found {
		out = append(out, textCut{s, toText[s]})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].slice.Pos() < out[j].slice.Pos() })
	return out
}

// byteCuts returns the cuts of free text in one package. Only the functions
// that hold a cut are type checked, so a package of a million lines is quick.
func byteCuts(fset *token.FileSet, path string, files []*ast.File, imp types.Importer) ([]*ast.SliceExpr, *types.Package) {
	var shapes []textCut
	for _, f := range files {
		for _, d := range f.Decls {
			fn, isFunc := d.(*ast.FuncDecl)
			if isFunc && fn.Name.Name == "CutText" {
				continue
			}
			in := cutShapes(d)
			if isFunc && len(in) == 0 {
				fn.Body = nil
			}
			shapes = append(shapes, in...)
		}
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	conf := types.Config{Importer: imp, Error: func(error) {}} // the emptied functions are errors, and expected
	pkg, _ := conf.Check(path, fset, files, info)
	var out []*ast.SliceExpr
	for _, c := range shapes {
		typ := info.Types[c.slice.X].Type
		if typ == nil || typ == types.Typ[types.Invalid] { // not known: look at it by hand
			out = append(out, c.slice)
			continue
		}
		switch u := typ.Underlying().(type) {
		case *types.Basic:
			if u.Info()&types.IsString != 0 {
				out = append(out, c.slice)
			}
		case *types.Slice:
			if b, ok := u.Elem().Underlying().(*types.Basic); ok && b.Kind() == types.Byte && c.fromBytes {
				out = append(out, c.slice)
			}
		}
	}
	return out, pkg
}

// eachServerFile parses every Go source file of engines and internal/server.
func eachServerFile(t *testing.T, root string, see func(name string, fset *token.FileSet, f *ast.File)) {
	t.Helper()
	files, fset := 0, token.NewFileSet()
	for _, dir := range []string{"engines", "internal/server"} {
		names, err := filepath.Glob(filepath.Join(root, filepath.FromSlash(dir), "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range names {
			if strings.HasSuffix(name, "_test.go") {
				continue
			}
			files++
			f, err := parser.ParseFile(fset, name, nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			see(dir+"/"+filepath.Base(name), fset, f)
		}
	}
	if files < 500 {
		t.Fatalf("read only %d files: the folders moved, so this guard checks nothing", files)
	}
}

// packageTypes answers the type checker's imports: the packages already
// checked here, then what the last Go build left in its cache.
type packageTypes struct {
	checked map[string]*types.Package
	built   types.Importer
}

func (p packageTypes) Import(path string) (*types.Package, error) {
	if pkg := p.checked[path]; pkg != nil {
		return pkg, nil
	}
	return p.built.Import(path)
}

// builtTypes reads the types of the named packages from Go's build cache.
func builtTypes(t *testing.T, fset *token.FileSet, paths []string) types.Importer {
	t.Helper()
	cmd := exec.Command("go", append([]string{"list", "-export", "-f", "{{.ImportPath}}|{{.Export}}"}, paths...)...)
	cmd.Stderr = os.Stderr
	list, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	at := map[string]string{}
	for _, line := range strings.Split(strings.ReplaceAll(string(list), "\r", ""), "\n") {
		if path, file, ok := strings.Cut(line, "|"); ok {
			at[path] = file
		}
	}
	return importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) { return os.Open(at[path]) })
}

func TestFreeTextIsCutAtACharacter(t *testing.T) {
	root := filepath.Join("..", "..")
	if other := os.Getenv("TEXT_CUT_ROOT"); other != "" {
		root = other
	}
	const module = "wholeops_erp/"
	files, names, uses := map[string][]*ast.File{}, map[string]string{}, map[string]bool{}
	var fset *token.FileSet
	eachServerFile(t, root, func(name string, fs *token.FileSet, f *ast.File) {
		fset = fs
		dir := name[:strings.LastIndex(name, "/")]
		files[dir] = append(files[dir], f)
		names[fs.Position(f.Pos()).Filename] = name
		for _, i := range f.Imports {
			if path, _ := strconv.Unquote(i.Path.Value); !strings.HasPrefix(path, module) && path != "embed" {
				uses[path] = true
			}
		}
	})
	paths := []string{}
	for path := range uses {
		paths = append(paths, path)
	}
	imp := packageTypes{map[string]*types.Package{}, builtTypes(t, fset, paths)}
	for _, dir := range []string{"engines", "internal/server"} { // the server uses the engines
		cuts, pkg := byteCuts(fset, module+dir, files[dir], imp)
		imp.checked[module+dir] = pkg
		for _, c := range cuts {
			at := fset.Position(c.Pos())
			if name := names[at.Filename]; neverBroken[name+" "+exprText(c)] == "" {
				t.Errorf("%s:%d: %s cuts text by bytes, which can break a character and lose the row; use engines.CutText", name, at.Line, exprText(c))
			}
		}
	}
}

// TestByteCutsSeesTheRealShapes keeps the guard honest: the shapes that broke
// text at a client are seen, and cuts of lists, runes and dates are not.
func TestByteCutsSeesTheRealShapes(t *testing.T) {
	for _, c := range []struct {
		body string
		want int
	}{
		{`func f(s string) string { if len(s) > 60 { s = s[:60] + "..." }; return s }`, 1},
		{`func f(s string, max int) string { if len(s) <= max { return s }; return s[:max] }`, 1},
		{`func f(s string, max int) string { if len(s) > max { return s[:max-3] + "x" }; return s }`, 1},
		{`func f(e error) string { msg := e.Error(); if len(msg) > maxErr { msg = msg[:maxErr] }; return msg }; const maxErr = 200`, 1},
		{`func f(s string) string { return s[:20] + "..." }`, 1},
		{`func f(raw []byte) string { if len(raw) > 200 { return string(raw[:200]) }; return string(raw) }`, 1},
		{`func f(s string, send func(string)) { for len(s) > 4000 { send(s[:4000]); s = s[4000:] } }`, 1},
		{`var f = func(p struct{ Addr string }) string { if len(p.Addr) > 100 { return p.Addr[:100] }; return p.Addr }`, 1},
		{`func f(s string) string { if len(s) > 10 { return s[:10] }; return s }`, 0},
		{`func f(s, start string) bool { return len(s) >= len(start) && s[:len(start)] == start }`, 0},
		{`func f(s string) string { j := 0; for j < len(s) && s[j] == ' ' { j++ }; return s[:j] }`, 0},
		{`func f(raw []byte) []byte { head := raw; if len(head) > 512 { head = head[:512] }; return head }`, 0},
		{`func f(r struct{ Rows []string }, max int) []string { if len(r.Rows) > max { return r.Rows[:max] }; return r.Rows }`, 0},
		{`func f(s string, max int) string { r := []rune(s); if len(r) > max { return string(r[:max]) }; return s }`, 0},
	} {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, "x.go", "package x\n"+c.body, 0)
		if err != nil {
			t.Fatal(err)
		}
		if got, _ := byteCuts(fset, "x", []*ast.File{f}, nil); len(got) != c.want {
			t.Errorf("%d cuts seen in %s, want %d", len(got), c.body, c.want)
		}
	}
}
