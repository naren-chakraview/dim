package daemon

import (
	"reflect"
	"testing"
)

// DIM_MANAGEMENT_ROLES grants roles to the management credential. Unset grants none.
func TestManagementRolesFromEnvironment(t *testing.T) {
	cases := map[string][]string{
		"":                      nil,
		"records:read":          {"records:read"},
		" records:read , ops ,": {"records:read", "ops"},
	}
	for raw, want := range cases {
		t.Setenv(ManagementRolesEnv, raw)
		if got := managementRoles(); !reflect.DeepEqual(got, want) {
			t.Errorf("DIM_MANAGEMENT_ROLES=%q: roles = %v, want %v", raw, got, want)
		}
	}
}
