package repolayout

// Item 678.3: a list reads the role's field rights once for the page, through
// engines.NewFieldFilter. The generic list read them again for every row, so a
// till search that found 100 items made 100 more trips to the database and took
// 0.6 s; every other list in the app did the same.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"testing"
)

// readsRights are the calls that go to the database for a role's field rights.
var readsRights = map[string]bool{"NewFieldFilter": true, "FilterFieldsForRole": true, "FilterFieldsForSession": true}

// rightsReadPerRow returns the lines of f that read field rights inside a loop.
func rightsReadPerRow(fset *token.FileSet, f *ast.File) []int {
	var lines []int
	seen := map[token.Pos]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		var body *ast.BlockStmt
		switch loop := n.(type) {
		case *ast.ForStmt:
			body = loop.Body
		case *ast.RangeStmt:
			body = loop.Body
		default:
			return true
		}
		ast.Inspect(body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			name := ""
			switch fun := call.Fun.(type) {
			case *ast.Ident:
				name = fun.Name
			case *ast.SelectorExpr:
				name = fun.Sel.Name
			}
			if readsRights[name] && !seen[call.Pos()] { // a loop in a loop is walked twice
				seen[call.Pos()] = true
				lines = append(lines, fset.Position(call.Pos()).Line)
			}
			return true
		})
		return true
	})
	return lines
}

func TestListsReadFieldRightsOnce(t *testing.T) {
	root := filepath.Join("..", "..")
	if other := os.Getenv("TEXT_CUT_ROOT"); other != "" {
		root = other
	}
	eachServerFile(t, root, func(name string, fset *token.FileSet, f *ast.File) {
		for _, line := range rightsReadPerRow(fset, f) {
			t.Errorf("%s:%d reads the role's field rights for every row; make one engines.NewFieldFilter before the loop and Apply it to each row", name, line)
		}
	})
}

// TestRightsReadPerRowSeesTheRealShapes keeps the guard honest.
func TestRightsReadPerRowSeesTheRealShapes(t *testing.T) {
	for _, c := range []struct {
		body string
		want int
	}{
		{`func f() { for rows.Next() { d, err = engines.FilterFieldsForSession(t, r, dt, d, own) } }`, 1},
		{`func f() { for _, d := range docs { for _, e := range d { FilterFieldsForRole(t, r, dt, e) } } }`, 1},
		{`func f() { filter, _ := engines.NewFieldFilter(t, r, dt, own); for rows.Next() { filter.Apply(d) } }`, 0},
		{`func f() { d, err = FilterFieldsForRole(t, r, dt, d) }`, 0},
	} {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, "x.go", "package x\n"+c.body, 0)
		if err != nil {
			t.Fatal(err)
		}
		if got := len(rightsReadPerRow(fset, f)); got != c.want {
			t.Errorf("%d seen in %s, want %d", got, c.body, c.want)
		}
	}
}
