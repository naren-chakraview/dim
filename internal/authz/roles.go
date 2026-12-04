package authz

// HasAnyRole reports whether have contains one of need. An empty need grants nothing, so a
// policy that names no role denies everyone: the check fails closed.
func HasAnyRole(have, need []string) bool {
	for _, h := range have {
		for _, n := range need {
			if h == n {
				return true
			}
		}
	}
	return false
}
