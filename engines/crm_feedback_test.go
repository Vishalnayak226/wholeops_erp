// Tests for switching a feedback survey on and off from the list.

package engines

import "testing"

// 671.1: the switch changes only the switch - an off survey asks nobody, the
// question keeps its version, and off works even when on would be refused.
func TestCRMSurveySwitch(t *testing.T) {
	e := newCRMTestEnv(t)
	tpl := e.template(CRMChannelWhatsApp, CRMPurposeService, "How did we do? {{link.feedback}}")
	s, err := SaveCRMSurvey(e.tenantID, "", CRMSurvey{Name: "After a bill", Question: "Would you recommend us?", Scale: "nps", Channel: "WhatsApp",
		TemplateID: tpl, Enabled: true, DelayHours: 5, CooldownDays: 12, LowScore: 4}, "test")
	if err != nil {
		t.Fatal(err)
	}
	asked := func(name string) int {
		c, _ := e.customer(name, nil)
		_ = RecordCRMEvent(e.schema, c, CRMEventBillPaid, e.bill(c, 500, 0, 1), nil)
		crmProcessEvents(e.schema)
		return e.count(`SELECT COUNT(*) FROM {s}.crm_feedback WHERE customer_id = $1`, c)
	}
	same := func(got *CRMSurvey, on bool) {
		t.Helper()
		want := *s
		want.Enabled, want.UpdatedAt = on, got.UpdatedAt
		if *got != want {
			t.Fatalf("the switch changed more than itself: %+v, want %+v", *got, want)
		}
	}

	off, err := SetCRMSurveyEnabled(e.tenantID, s.ID, false, "test")
	if err != nil {
		t.Fatal(err)
	}
	same(off, false)
	if n := asked("Asha Off"); n != 0 {
		t.Fatalf("an off survey asked %d time(s)", n)
	}
	on, err := SetCRMSurveyEnabled(e.tenantID, s.ID, true, "test")
	if err != nil {
		t.Fatal(err)
	}
	same(on, true)
	if n := asked("Bina On"); n != 1 {
		t.Fatalf("an on survey asked %d time(s), want 1", n)
	}

	// The survey now sends by a channel its template is not for: it can be
	// switched off, but not back on until that is fixed.
	e.exec(`UPDATE {s}.crm_surveys SET channel = 'SMS' WHERE id = $1`, s.ID)
	if _, err := SetCRMSurveyEnabled(e.tenantID, s.ID, false, "test"); err != nil {
		t.Fatalf("a broken survey could not be switched off: %v", err)
	}
	if _, err := SetCRMSurveyEnabled(e.tenantID, s.ID, true, "test"); err == nil {
		t.Fatal("a survey whose template is for another channel was switched on")
	}
	if _, err := SetCRMSurveyEnabled(e.tenantID, "SRV-none", false, "test"); err == nil {
		t.Fatal("a survey that does not exist was switched")
	}
}
