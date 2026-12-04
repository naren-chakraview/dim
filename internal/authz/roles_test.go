package authz

import "testing"

func TestHasAnyRoleFailsClosed(t *testing.T) {
	cases := []struct {
		name       string
		have, need []string
		want       bool
	}{
		{"matching role", []string{"records:read"}, []string{"records:read"}, true},
		{"one of several required", []string{"ops"}, []string{"admin", "ops"}, true},
		{"no matching role", []string{"ops"}, []string{"records:read"}, false},
		{"no roles held", nil, []string{"records:read"}, false},
		{"no roles required: nothing is granted", []string{"records:read"}, nil, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := HasAnyRole(c.have, c.need); got != c.want {
				t.Fatalf("HasAnyRole(%v, %v) = %v, want %v", c.have, c.need, got, c.want)
			}
		})
	}
}
