package engines

import (
	"errors"
	"testing"
)

// 556.9: New joiner makes a login only for a working employee who has none.
func TestEmployeeLoginSource(t *testing.T) {
	tenant, _, insert := stage135Tenant(t)
	insert("EMP-A", "Employee", "Active", map[string]interface{}{"code": "E00001", "name": "Asha", "status": "Active"})
	insert("EMP-B", "Employee", "Active", map[string]interface{}{"code": "E00002", "name": "Ravi", "status": "Active", "user_id": "ravi"})
	insert("EMP-C", "Employee", "Inactive", map[string]interface{}{"code": "E00003", "name": "Mira", "status": "Inactive"})

	for _, ref := range []string{"EMP-A", "E00001"} {
		if id, emp, err := EmployeeLoginSource(tenant, ref); err != nil || id != "EMP-A" || strField(emp, "name") != "Asha" {
			t.Errorf("%s: %s %v %v", ref, id, emp, err)
		}
	}
	for ref, code := range map[string]string{"E00002": "HR-1711", "E00003": "HR-1710", "E99999": "HR-1710", "": "HR-1710"} {
		_, _, err := EmployeeLoginSource(tenant, ref)
		var v *ValidationError
		if !errors.As(err, &v) || v.Code != code {
			t.Errorf("%q: %v, want %s", ref, err, code)
		}
	}
	// Once the login is linked, a second press makes no second one.
	if err := LinkEmployeeLogin(tenant, "EMP-A", "e00001"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := EmployeeLoginSource(tenant, "E00001"); err == nil {
		t.Error("a second login was allowed")
	}
}
