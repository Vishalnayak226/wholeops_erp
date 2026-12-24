package engines

import (
	"strings"
	"testing"
)

// Item 604.3: the client's own Design No comes from the client's Excel map.
// It never touches design_number, never guesses, and a second run is a no-op.

func ownDesignFile(t *testing.T, rows ...[]string) []byte {
	t.Helper()
	sheet := XLSXSheet{Name: "Design No to Barcode"}
	for _, r := range rows {
		cells := make([]XLSXCell, len(r))
		for i, v := range r {
			cells[i] = XLSXCell{Text: v}
		}
		sheet.Rows = append(sheet.Rows, cells)
	}
	b, err := WriteXLSX(sheet)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestOwnDesignNoFromTheClientsFile(t *testing.T) {
	tenant, schema := healTestTenant(t)
	design := func(id, no, own string) {
		d := map[string]interface{}{"code": id, "name": "Design " + id}
		if no != "" {
			d["design_number"] = no
		}
		if own != "" {
			d["own_design_no"] = own
		}
		healSeed(t, schema, "ProductFamily", id, d)
	}
	for _, d := range [][3]string{{"D00001", "", ""}, {"D00002", "V-2", ""}, {"D00003", "", ""}, {"D00004", "", ""}, {"D00005", "", ""}, {"D00006", "", "KEEP-6"}, {"D00007", "", ""}} {
		design(d[0], d[1], d[2])
	}
	item := func(id, family, barcode string) {
		healSeed(t, schema, "Item", id, map[string]interface{}{"code": id, "name": id, "family": family, "barcode": barcode})
	}
	item("D00001-Red", "D00001", "8900001")
	item("D00003-Red", "D00003", "8900003")
	healSeed(t, schema, "ItemBarcode", "8900000000013", map[string]interface{}{"code": "8900000000013", "item": "D00003-Red", "kind": "Additional"})

	file := ownDesignFile(t,
		[]string{"Design numbers"},
		[]string{"Your Design No", "Barcode", "ERP Design No", "ERP Combination ID", "Old barcode (13-digit)"},
		[]string{"D00002", "8900001", "D00001", "D00001-Red", ""}, // the clash: own D00002 is design D00001
		[]string{"D00002", "", "D00001", "", ""},                  // the same again: one design, one number
		[]string{"X-2", "", "v-2", "", ""},                        // by the design's typed number, any case
		[]string{"X-3", "", "", "", "8900000000013"},              // by a retired barcode
		[]string{"X-4", "", "D00004", "", ""},                     // two designs, one number
		[]string{"X-4", "", "D00005", "", ""},
		[]string{"KEEP-6", "", "D00006", "", ""}, // already has it
		[]string{"X-7", "", "D00007", "", ""},    // one design, two numbers
		[]string{"X-7B", "", "D00007", "", ""},
		[]string{"X-8", "8900001", "D00003", "", ""}, // columns disagree
		[]string{"X-9", "", "D09999", "", ""},        // no such design
		[]string{"", "8900003", "", "", ""},          // no own number: not a row
	)
	pv, err := OwnDesignPreviewFor(tenant, file)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, c := range pv.Changes {
		got[c.Design] = c.Proposed
	}
	if len(got) != 3 || got["D00001"] != "D00002" || got["D00002"] != "X-2" || got["D00003"] != "X-3" || pv.Same != 1 {
		t.Fatalf("changes %v, same %d", got, pv.Same)
	}
	why := []string{}
	for _, p := range pv.Problems {
		why = append(why, p.OwnNo+": "+p.Reason)
	}
	all := strings.Join(why, "\n")
	for _, w := range []string{"X-4: One number on two designs", "X-7: Design D00007 has two numbers", "X-7B: ", "X-8: Its columns name different designs", "X-9: No such design"} {
		if !strings.Contains(all, w) {
			t.Errorf("problems lack %q:\n%s", w, all)
		}
	}
	if len(pv.Problems) != 6 {
		t.Errorf("want 6 problems, got %d:\n%s", len(pv.Problems), all)
	}
	if healOwn(t, schema, "D00001") != "" {
		t.Fatal("a preview wrote")
	}

	if _, err := OwnDesignApply(tenant, file, "boss"); err != nil {
		t.Fatal(err)
	}
	d := pnData(t, schema, "D00001")
	if d["own_design_no"] != "D00002" || d["design_number"] != nil || d["name"] != "Design D00001" {
		t.Fatalf("D00001 is %v", d)
	}
	if healOwn(t, schema, "D00004") != "" || healOwn(t, schema, "D00007") != "" {
		t.Error("an unclear row was written")
	}
	again, err := OwnDesignApply(tenant, file, "boss")
	if err != nil || len(again.Changes) != 0 || again.Same != 4 {
		t.Fatalf("second run: %+v %v", again, err)
	}
	// Screens name it beside the ERP's own Design No.
	ids, err := DescribeItems(tenant, []string{"D00001-Red"})
	if err != nil || ids["D00001-Red"].DesignNo != "D00001" || ids["D00001-Red"].OwnDesignNo != "D00002" {
		t.Fatalf("describe: %+v %v", ids, err)
	}
	// A number already on another design is not given to a second one.
	pv, err = OwnDesignPreviewFor(tenant, ownDesignFile(t, []string{"Design No", "Combination ID"}, []string{"KEEP-6", "D00003-Red"}))
	if err != nil || len(pv.Changes) != 0 || len(pv.Problems) != 1 {
		t.Fatalf("taken number: %+v %v", pv, err)
	}
}

func healOwn(t *testing.T, schema, id string) string {
	t.Helper()
	s, _ := pnData(t, schema, id)["own_design_no"].(string)
	return s
}

func TestOwnDesignNoRefusesAWrongFile(t *testing.T) {
	for _, c := range []struct {
		file []byte
		code string
	}{
		{[]byte("not excel"), "MASTER-1710"},
		{ownDesignFile(t, []string{"Name", "MRP"}, []string{"Ring", "10"}), "MASTER-1711"},
		{ownDesignFile(t, []string{"Your Design No", "Barcode"}, []string{"", "890"}), "MASTER-1711"},
	} {
		_, err := readOwnDesignFile(c.file)
		ve, ok := err.(*ValidationError)
		if !ok || ve.Code != c.code {
			t.Errorf("want %s, got %v", c.code, err)
		}
	}
}
