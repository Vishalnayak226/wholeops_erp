package engines

import "testing"

// Rule 138(1) CGST Rules: an e-way bill is needed when the consignment value
// EXCEEDS the threshold, so exactly 50,000 needs none.
func TestEWBValueNeedsBillIsExceeding(t *testing.T) {
	cases := []struct {
		value float64
		want  bool
	}{{49999.99, false}, {50000, false}, {50000.01, true}, {50001, true}}
	for _, c := range cases {
		if got := ewbValueNeedsBill(c.value, 50000); got != c.want {
			t.Errorf("value %.2f: got %v want %v", c.value, got, c.want)
		}
	}
}

// The register and the workbench name the state and group the amounts
// (item 668.3): they showed "27 -> 27" and "goods worth 97719902.28".
func TestEWBReasonAndStateReadPlainly(t *testing.T) {
	if got := ewbValueReason(97719902.28, 50000); got != "goods worth 9,77,19,902.28, over 50,000.00" {
		t.Errorf("over: %q", got)
	}
	if got := ewbValueReason(50000, 50000); got != "goods worth 50,000.00, not over 50,000.00" {
		t.Errorf("not over: %q", got)
	}
	for code, want := range map[string]string{"27": "Maharashtra", "33": "Tamil Nadu", "XX": "XX", "": ""} {
		if got := ewbStateName(code); got != want {
			t.Errorf("state %q: %q, want %q", code, got, want)
		}
	}
}
