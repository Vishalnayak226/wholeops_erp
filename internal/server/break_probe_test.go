package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"hash/fnv"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"wholeops_erp/db"
	"wholeops_erp/engines"
)

// The deep break probe (ask 660): real records and real ids, one field broken
// at a time. The DAST sweep (dast_test.go) sends hostile strings in the path,
// so most of its requests stop at "not found"; this one reads each handler's
// source for the body and query fields it takes, fills them with plausible
// values from the database, and then breaks them one by one.
//
// It writes to the database it is given, so it runs only when BREAK_PART names
// a part (bodies, queries, docs, reports, roles) against a throwaway copy, with
// ERP_DISABLE_EXTERNAL_SIDE_EFFECTS=1.

type probeSource struct {
	structs map[string]*ast.StructType // "server.X" / "engines.X"
	kinds   map[string]ast.Expr
	funcs   map[string]*ast.FuncDecl
}

func readProbeSource(t *testing.T) *probeSource {
	p := &probeSource{map[string]*ast.StructType{}, map[string]ast.Expr{}, map[string]*ast.FuncDecl{}}
	for pkg, dir := range map[string]string{"server": ".", "engines": "../../engines"} {
		files, _ := filepath.Glob(filepath.Join(dir, "*.go"))
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			tree, err := parser.ParseFile(token.NewFileSet(), f, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			for _, d := range tree.Decls {
				switch d := d.(type) {
				case *ast.FuncDecl:
					if pkg == "server" && d.Recv == nil {
						p.funcs[d.Name.Name] = d
					}
				case *ast.GenDecl:
					for _, s := range d.Specs {
						if ts, ok := s.(*ast.TypeSpec); ok {
							if st, ok := ts.Type.(*ast.StructType); ok {
								p.structs[pkg+"."+ts.Name.Name] = st
							} else {
								p.kinds[pkg+"."+ts.Name.Name] = ts.Type
							}
						}
					}
				}
			}
		}
	}
	return p
}

// inputs lists the query names a handler reads and the types it decodes a body into.
func (p *probeSource) inputs(handler string, depth int, seen map[string]bool) (queries []string, bodies []ast.Expr) {
	fn := p.funcs[handler]
	if fn == nil || fn.Body == nil || depth > 2 || seen[handler] {
		return
	}
	seen[handler] = true
	vars := map[string]ast.Expr{}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.ValueSpec:
			for _, name := range n.Names {
				if n.Type != nil {
					vars[name.Name] = n.Type
				}
			}
		case *ast.AssignStmt:
			for i, l := range n.Lhs {
				if id, ok := l.(*ast.Ident); ok && i < len(n.Rhs) {
					if c, ok := n.Rhs[i].(*ast.CompositeLit); ok {
						vars[id.Name] = c.Type
					}
				}
			}
		case *ast.CallExpr:
			name := ""
			switch f := n.Fun.(type) {
			case *ast.Ident:
				name = f.Name
			case *ast.SelectorExpr:
				name = f.Sel.Name
				if name == "Get" && len(n.Args) == 1 {
					if s, ok := f.X.(*ast.SelectorExpr); !ok || s.Sel.Name != "Header" {
						if lit, ok := n.Args[0].(*ast.BasicLit); ok {
							if v, err := strconv.Unquote(lit.Value); err == nil {
								queries = append(queries, v)
							}
						}
					}
				}
			}
			low := strings.ToLower(name)
			if strings.Contains(low, "decode") || strings.Contains(low, "json") || strings.Contains(low, "body") {
				for _, a := range n.Args {
					if u, ok := a.(*ast.UnaryExpr); ok && u.Op == token.AND {
						if id, ok := u.X.(*ast.Ident); ok && vars[id.Name] != nil {
							bodies = append(bodies, vars[id.Name])
						}
					}
				}
			}
			if _, ok := n.Fun.(*ast.Ident); ok && p.funcs[name] != nil {
				q, b := p.inputs(name, depth+1, seen)
				queries, bodies = append(queries, q...), append(bodies, b...)
			}
		}
		return true
	})
	return
}

type probeData struct {
	ids    map[string][]string // normalised doctype or table -> ids
	labels []string
}

func probeNorm(s string) string {
	s = strings.ToLower(s)
	s = strings.NewReplacer("-", "", "_", "", " ", "").Replace(s)
	s = strings.TrimSuffix(s, "code")
	if strings.HasSuffix(s, "ies") {
		return s[:len(s)-3] + "y"
	}
	return strings.TrimSuffix(s, "s")
}

func loadProbeData(t *testing.T) *probeData {
	d := &probeData{ids: map[string][]string{}}
	rows, err := db.DB.Query(`SELECT doctype, id FROM (SELECT doctype, id, row_number() OVER (PARTITION BY doctype ORDER BY updated_at DESC) n FROM tenant_default.documents WHERE deleted_at IS NULL) x WHERE n <= 12`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var k, v string
		_ = rows.Scan(&k, &v)
		d.ids[probeNorm(k)] = append(d.ids[probeNorm(k)], v)
	}
	rows.Close()
	tables, err := db.DB.Query(`SELECT table_name FROM information_schema.columns WHERE table_schema='tenant_default' AND column_name='id'`)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for tables.Next() {
		var n string
		_ = tables.Scan(&n)
		names = append(names, n)
	}
	tables.Close()
	for _, n := range names {
		if d.ids[probeNorm(n)] != nil {
			continue
		}
		r, err := db.DB.Query(`SELECT id::text FROM tenant_default."` + n + `" LIMIT 5`)
		if err != nil {
			continue
		}
		for r.Next() {
			var v string
			if r.Scan(&v) == nil {
				d.ids[probeNorm(n)] = append(d.ids[probeNorm(n)], v)
			}
		}
		r.Close()
	}
	for k := range d.ids {
		d.labels = append(d.labels, k)
	}
	sort.Slice(d.labels, func(i, j int) bool {
		if len(d.labels[i]) != len(d.labels[j]) {
			return len(d.labels[i]) > len(d.labels[j])
		}
		return d.labels[i] < d.labels[j]
	})
	return d
}

func (d *probeData) id(kind string, n int) string {
	if v := d.ids[kind]; len(v) > 0 {
		return v[n%len(v)]
	}
	return ""
}

func (d *probeData) guess(words ...string) string {
	for _, w := range words {
		if v := d.id(probeNorm(w), 0); v != "" {
			return v
		}
	}
	for _, w := range words {
		w = probeNorm(w)
		for _, l := range d.labels {
			if len(l) > 3 && len(w) > 3 && (strings.Contains(w, l) || strings.HasSuffix(l, w)) {
				return d.id(l, 0)
			}
		}
	}
	return ""
}

func (d *probeData) text(name string) string {
	n := strings.ToLower(name)
	has := func(words ...string) bool {
		for _, w := range words {
			if strings.Contains(n, w) {
				return true
			}
		}
		return false
	}
	switch {
	case has("sku", "item_code", "item_id", "barcode") || n == "item":
		return d.id("item", 1)
	case has("vendor", "supplier"):
		return d.id("vendor", 1)
	case has("customer"):
		return d.id("customer", 1)
	case has("location", "warehouse", "store", "outlet"):
		return "HO"
	case has("doctype", "document_type"):
		return "PurchaseOrder"
	case has("time", "_at"):
		return time.Now().UTC().Format(time.RFC3339)
	case has("date", "from", "to_", "until", "due", "as_of") || n == "to":
		return time.Now().Format("2006-01-02")
	case has("period", "month"):
		return time.Now().Format("2006-01")
	case has("email"):
		return "probe@example.invalid"
	case has("phone", "mobile"):
		return "9876543210"
	case has("account"):
		return d.id("account", 1)
	case has("mode", "method"):
		return "Cash"
	case strings.HasSuffix(n, "_id") || strings.HasSuffix(n, "_no") || strings.HasSuffix(n, "_code"):
		if v := d.guess(strings.TrimSuffix(strings.TrimSuffix(strings.TrimSuffix(n, "_id"), "_no"), "_code")); v != "" {
			return v
		}
	}
	return "Test"
}

func (p *probeSource) sample(d *probeData, pkg string, e ast.Expr, name string, depth int) interface{} {
	if depth > 6 {
		return nil
	}
	switch e := e.(type) {
	case *ast.StarExpr:
		return p.sample(d, pkg, e.X, name, depth)
	case *ast.ArrayType:
		return []interface{}{p.sample(d, pkg, e.Elt, strings.TrimSuffix(name, "s"), depth+1)}
	case *ast.MapType:
		return map[string]interface{}{"sku": d.id("item", 1), "qty": 1.0, "name": "Test"}
	case *ast.InterfaceType:
		return "Test"
	case *ast.SelectorExpr:
		if e.Sel.Name == "RawMessage" {
			return map[string]interface{}{}
		}
		if e.Sel.Name == "Time" {
			return time.Now().UTC().Format(time.RFC3339)
		}
		return p.sample(d, "engines", ast.NewIdent(e.Sel.Name), name, depth)
	case *ast.StructType:
		out := map[string]interface{}{}
		for _, f := range e.Fields.List {
			key := ""
			if f.Tag != nil {
				raw, _ := strconv.Unquote(f.Tag.Value)
				key = strings.Split(reflect.StructTag(raw).Get("json"), ",")[0]
			}
			if key == "-" {
				continue
			}
			if len(f.Names) == 0 {
				if m, ok := p.sample(d, pkg, f.Type, "", depth+1).(map[string]interface{}); ok {
					for k, v := range m {
						out[k] = v
					}
				}
				continue
			}
			if key == "" {
				key = f.Names[0].Name
			}
			out[key] = p.sample(d, pkg, f.Type, key, depth+1)
		}
		return out
	case *ast.Ident:
		switch e.Name {
		case "string":
			return d.text(name)
		case "bool":
			return true
		case "int", "int64", "int32", "float64", "float32", "uint", "uint64":
			return 1.0
		case "any":
			return "Test"
		}
		if s := p.structs[pkg+"."+e.Name]; s != nil {
			return p.sample(d, pkg, s, name, depth+1)
		}
		if k := p.kinds[pkg+"."+e.Name]; k != nil {
			return p.sample(d, pkg, k, name, depth+1)
		}
	}
	return "Test"
}

type probeCase struct {
	name string
	body interface{}
}

func probeClone(v interface{}) interface{} {
	b, _ := json.Marshal(v)
	var out interface{}
	_ = json.Unmarshal(b, &out)
	return out
}

// breakEach returns copies of v, each with one place broken.
func breakEach(v interface{}, path string, put func(interface{}) interface{}) []probeCase {
	var out []probeCase
	add := func(label string, bad interface{}) { out = append(out, probeCase{path + "=" + label, put(bad)}) }
	switch v := v.(type) {
	case map[string]interface{}:
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		if path != "" {
			add("null", nil)
			add("list", []interface{}{})
		}
		for _, k := range keys {
			k := k
			out = append(out, breakEach(v[k], path+"."+k, func(bad interface{}) interface{} {
				m := map[string]interface{}{}
				for a, b := range v {
					m[a] = b
				}
				m[k] = bad
				return put(m)
			})...)
		}
	case []interface{}:
		add("[]", []interface{}{})
		add("[null]", []interface{}{nil})
		add("text", "x")
		if len(v) > 0 {
			add("twice", append(append([]interface{}{}, v...), v...))
			out = append(out, breakEach(v[0], path+"[0]", func(bad interface{}) interface{} {
				l := append([]interface{}{}, v...)
				l[0] = bad
				return put(l)
			})...)
		}
	case float64:
		add("-1", -1)
		add("0", 0)
		add("1e308", 1e308)
		add("1e15", 1e15)
		add("0.0001", 0.0001)
		add("text", "abc")
	case bool:
		add("null", nil)
	default:
		add("blank", "")
		add("nul", "a\x00b")
		add("long", strings.Repeat("Z", 5000))
		add("null", nil)
		add("number", -5)
		add("odd", "'\"<b>%_\\ é‮")
		add("object", map[string]interface{}{"a": 1})
	}
	return out
}

func TestBreakProbe(t *testing.T) {
	part := os.Getenv("BREAK_PART")
	if part == "" {
		t.Skip("set BREAK_PART (bodies, queries, docs, reports, roles) and point TEST_DATABASE_URL at a throwaway copy")
	}
	if os.Getenv("ERP_DISABLE_EXTERNAL_SIDE_EFFECTS") != "1" || !strings.Contains(os.Getenv("TEST_DATABASE_URL"), "break") {
		t.Fatal("refused: needs ERP_DISABLE_EXTERNAL_SIDE_EFFECTS=1 and a throwaway database with 'break' in its name")
	}
	db.InitDB(os.Getenv("TEST_DATABASE_URL"))
	routes, err := RouteAccessTable("routes.go")
	if err != nil {
		t.Fatal(err)
	}
	http.DefaultServeMux = http.NewServeMux()
	registerRoutes()
	mux := http.DefaultServeMux
	user, role, store := "probe-"+contractUniqueID(), engines.RoleSuperAdmin, "HO"
	if part == "roles" {
		role = os.Getenv("BREAK_ROLE")
		if err := db.DB.QueryRow(`SELECT data->>'code' FROM tenant_default.documents WHERE doctype = 'Location' AND data->>'type' = 'Store' AND deleted_at IS NULL ORDER BY id LIMIT 1`).Scan(&store); err != nil || role == "" {
			t.Fatalf("roles needs BREAK_ROLE and a store: %v", err)
		}
	}
	if _, err := db.DB.Exec(`INSERT INTO tenant_default.users (id, username, password_hash, email, role, status, location_code) VALUES ($1, $1, 'x', $2, $3, 'Active', $4)`, user, user+"@example.invalid", role, store); err != nil {
		t.Fatal(err)
	}
	engines.ResetLiveUserStateCache()
	tok := engines.SignToken(user, user, role, "default", store, 1)

	src, data := readProbeSource(t), loadProbeData(t)
	only := regexp.MustCompile(os.Getenv("BREAK_ONLY"))
	budget := 55 * time.Second
	if v, err := time.ParseDuration(os.Getenv("BREAK_BUDGET")); err == nil {
		budget = v
	}
	type job struct {
		route, method, target, name string
		body                        []byte
	}
	var jobs []job
	param := regexp.MustCompile(`\{[^}]*\}`)
	fill := func(rt RouteAccess) string {
		segs := strings.Split(rt.Path, "/")
		for i, s := range segs {
			if !param.MatchString(s) {
				continue
			}
			name := strings.Trim(s, "{}.")
			v := ""
			if name == "doctype" {
				v = "PurchaseOrder"
			} else {
				v = data.guess(strings.TrimSuffix(strings.TrimSuffix(name, "_id"), "Id"), segs[i-1], strings.TrimPrefix(rt.Handler, "handle"))
			}
			if v == "" {
				v = data.id("purchaseorder", 0)
			}
			segs[i] = url.PathEscape(v)
		}
		return strings.Join(segs, "/")
	}
	mustJSON := func(v interface{}) []byte { b, _ := json.Marshal(v); return b }

	switch part {
	case "bodies":
		for _, rt := range routes {
			if rt.Method == "GET" || rt.Method == "ANY" || dastSkipRoutes.MatchString(rt.Path) {
				continue
			}
			target := fill(rt)
			for _, raw := range []string{"null", "[]", `"x"`, "7", "{}", "[null]", `{"lines":[null],"items":[null],"ids":[null]}`} {
				jobs = append(jobs, job{rt.Pattern, rt.Method, target, "body " + raw, []byte(raw)})
			}
			_, bodies := src.inputs(rt.Handler, 0, map[string]bool{})
			for _, b := range bodies {
				base := probeClone(src.sample(data, "server", b, "", 0))
				jobs = append(jobs, job{rt.Pattern, rt.Method, target, "plausible", mustJSON(base)})
				for _, c := range breakEach(base, "", func(v interface{}) interface{} { return v }) {
					jobs = append(jobs, job{rt.Pattern, rt.Method, target, c.name, mustJSON(c.body)})
				}
			}
		}
	case "roles":
		// One plausible request a writing route, as BREAK_ROLE at a store: what
		// is not refused is listed, to be read against what that role may do.
		for _, rt := range routes {
			if rt.Method == "GET" || rt.Method == "ANY" || dastSkipRoutes.MatchString(rt.Path) {
				continue
			}
			body := []byte("{}")
			if _, bodies := src.inputs(rt.Handler, 0, map[string]bool{}); len(bodies) > 0 {
				body = mustJSON(src.sample(data, "server", bodies[0], "", 0))
			}
			jobs = append(jobs, job{rt.Pattern, rt.Method, fill(rt), "as " + role, body})
		}
	case "queries":
		bad := []string{"", "a\x00b", "'", "-1", "0", "99999999999999999999", "x", "0000-00-00", "2026-13-45", "%_\\", "NaN", "1e308", "\xff", strings.Repeat("Z", 3000)}
		for _, rt := range routes {
			if rt.Method != "GET" && rt.Method != "ANY" || dastSkipRoutes.MatchString(rt.Path) {
				continue
			}
			target := fill(rt)
			names, _ := src.inputs(rt.Handler, 0, map[string]bool{})
			seen, base := map[string]bool{}, url.Values{}
			for _, n := range names {
				seen[n] = true
				if n == "limit" || n == "offset" || n == "page" || n == "days" {
					base.Set(n, "5")
				} else {
					base.Set(n, data.text(n))
				}
			}
			jobs = append(jobs, job{rt.Pattern, "GET", target, "no query", nil}, job{rt.Pattern, "GET", target + "?" + base.Encode(), "plausible", nil})
			for n := range seen {
				for _, b := range bad {
					alone := url.Values{n: {b}}
					jobs = append(jobs, job{rt.Pattern, "GET", target + "?" + alone.Encode(), fmt.Sprintf("%s=%.20q", n, b), nil})
				}
			}
		}
	case "reports":
		bad := []string{"a\x00b", "'", "-1", "99999999999999999999", "0000-00-00", "2026-13-45", "NaN", "%_\\", "\xff"}
		for id, def := range probeReports() {
			target := "/api/v1/reports/run/" + url.PathEscape(id)
			jobs = append(jobs, job{"report " + id, "GET", target, "no filters", nil})
			for _, f := range append(def, "limit", "offset", "sort", "columns") {
				for _, b := range bad {
					jobs = append(jobs, job{"report " + id, "GET", target + "?" + url.Values{f: {b}}.Encode(), fmt.Sprintf("%s=%.20q", f, b), nil})
				}
			}
		}
	case "docs":
		rows, err := db.DB.Query(`SELECT DISTINCT ON (doctype) doctype, id, data FROM tenant_default.documents WHERE deleted_at IS NULL ORDER BY doctype, updated_at DESC`)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var dt, id, raw string
			if err := rows.Scan(&dt, &id, &raw); err != nil {
				t.Fatal(err)
			}
			var m map[string]interface{}
			if json.Unmarshal([]byte(raw), &m) != nil || m == nil {
				continue
			}
			delete(m, "version")
			fresh := probeClone(m).(map[string]interface{})
			for _, k := range []string{"id", "code", "status", "name"} {
				delete(fresh, k)
			}
			fresh["name"] = "Probe " + dt
			create, update := "/api/v1/doc/"+url.PathEscape(dt), "/api/v1/doc/"+url.PathEscape(dt)+"/"+url.PathEscape(id)
			for _, raw := range []string{"null", "[]", `"x"`, "{}"} {
				jobs = append(jobs, job{"create " + dt, "POST", create, "body " + raw, []byte(raw)}, job{"update " + dt, "POST", update, "body " + raw, []byte(raw)})
			}
			jobs = append(jobs, job{"create " + dt, "POST", create, "plausible", mustJSON(fresh)}, job{"update " + dt, "POST", update, "as stored", mustJSON(m)})
			for _, c := range breakEach(fresh, "", func(v interface{}) interface{} { return v }) {
				jobs = append(jobs, job{"create " + dt, "POST", create, c.name, mustJSON(c.body)})
			}
			for _, c := range breakEach(probeClone(m), "", func(v interface{}) interface{} { return v }) {
				jobs = append(jobs, job{"update " + dt, "POST", update, c.name, mustJSON(c.body)})
			}
		}
		rows.Close()
	default:
		t.Fatalf("unknown BREAK_PART %q", part)
	}
	// BREAK_SHARD=2/6 runs the second sixth. A case's share comes from its own name, so the
	// shares hold still while the run changes the records the cases are made from.
	share, shares := uint32(1), uint32(1)
	if v := os.Getenv("BREAK_SHARD"); v != "" {
		if _, err := fmt.Sscanf(v, "%d/%d", &share, &shares); err != nil || share < 1 || share > shares {
			t.Fatalf("BREAK_SHARD %q: want 2/6", v)
		}
	}
	kept := jobs[:0]
	for _, j := range jobs {
		h := fnv.New32a()
		_, _ = h.Write([]byte(j.route + "|" + j.name))
		if only.MatchString(j.route) && h.Sum32()%shares == share-1 {
			kept = append(kept, j)
		}
	}
	jobs = kept
	// Spread each route's cases over the run, so a run cut by its budget has
	// still touched every route.
	turn := map[string]int{}
	order := make([]int, len(jobs))
	for i := range jobs {
		order[i] = turn[jobs[i].route]
		turn[jobs[i].route]++
	}
	idx := make([]int, len(jobs))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool { return order[idx[a]] < order[idx[b]] })

	outFile, err := os.Create(os.Getenv("BREAK_OUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer outFile.Close()
	enc := json.NewEncoder(outFile)
	var mu sync.Mutex
	codes, sent := map[int]int{}, 0
	start := time.Now()
	ch := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range ch {
				j := jobs[i]
				req, err := http.NewRequest(j.method, j.target, bytes.NewReader(j.body))
				if err != nil {
					continue
				}
				req.RemoteAddr = fmt.Sprintf("10.%d.%d.%d:4444", (i>>16)&255, (i>>8)&255, i&255)
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("Authorization", "Bearer "+tok)
				rec := httptest.NewRecorder()
				began, panicked := time.Now(), ""
				func() {
					defer func() {
						if p := recover(); p != nil {
							panicked = fmt.Sprint(p)
						}
					}()
					mux.ServeHTTP(rec, req)
				}()
				took, body := time.Since(began), rec.Body.String()
				kind := ""
				switch {
				case panicked != "" || strings.Contains(body, "GLOBAL-0302") && !strings.Contains(req.URL.Path, "/logs/"): // a log list quotes old errors
					kind = "panic"
				case rec.Code >= 500:
					kind = "5xx"
				case !dastBinaryBody(rec.Header().Get("Content-Type")) && rec.Code >= 400 && dastLeakPattern.MatchString(body):
					kind = "leak"
				case part == "roles" && rec.Code != http.StatusForbidden && rec.Code != http.StatusUnauthorized:
					kind = "reached"
				case took > 5*time.Second:
					kind = "slow"
				case rec.Code < 300 && j.method != "GET" && regexp.MustCompile(`=(-1|1e308|1e15|nul|\[null\]|object|long|text|-5|number)$|^body`).MatchString(j.name):
					kind = "accepted"
				}
				mu.Lock()
				codes[rec.Code]++
				sent++
				if kind != "" {
					if len(body) > 300 {
						body = body[:300]
					}
					sentBody := string(j.body)
					if len(sentBody) > 600 {
						sentBody = sentBody[:600]
					}
					_ = enc.Encode(map[string]interface{}{"kind": kind, "route": j.route, "case": j.name, "code": rec.Code, "ms": took.Milliseconds(), "target": j.target, "body": body, "panic": panicked, "sent": sentBody})
				}
				mu.Unlock()
			}
		}()
	}
	for _, i := range idx {
		if time.Since(start) > budget {
			break
		}
		ch <- i
	}
	close(ch)
	wg.Wait()
	t.Logf("%s: %d of %d cases, %d routes, %s, codes %v", part, sent, len(jobs), len(turn), time.Since(start).Round(time.Second), codes)
}

// probeReports lists every report with the filter names it takes.
func probeReports() map[string][]string {
	out := map[string][]string{}
	for _, def := range engines.ListReportDefinitions() {
		names := []string{"location"}
		for _, p := range def.Params {
			names = append(names, p.Key)
		}
		out[def.ID] = names
	}
	return out
}
