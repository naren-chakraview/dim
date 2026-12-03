package daemon

import "testing"

// Decision record: probes stay on the default port, debug stays on loopback. Changing either default
// is a decision, so these tests pin them.
func TestListenerDefaults(t *testing.T) {
	t.Setenv(OpsAddrEnv, "")
	t.Setenv(ViewerAddrEnv, "")
	ops, viewer := listenerAddrs()
	if ops != ":8081" {
		t.Fatalf("probe listener default = %q, want :8081", ops)
	}
	if viewer != "127.0.0.1:8082" {
		t.Fatalf("debug listener default = %q, want 127.0.0.1:8082", viewer)
	}
}

func TestListenerEnvOverridesAreIndependent(t *testing.T) {
	t.Setenv(OpsAddrEnv, ":9001")
	t.Setenv(ViewerAddrEnv, "127.0.0.1:9002")
	ops, viewer := listenerAddrs()
	if ops != ":9001" || viewer != "127.0.0.1:9002" {
		t.Fatalf("got ops=%q viewer=%q", ops, viewer)
	}
}

// Debug endpoints that are reachable beyond this host are flagged at start: they expose route names,
// traffic figures and correlation IDs without a login.
func TestDebugExposureIsFlagged(t *testing.T) {
	for addr, exposed := range map[string]bool{
		"127.0.0.1:8082": false,
		"localhost:8082": false,
		"[::1]:8082":     false,
		":8082":          true,
		"0.0.0.0:8082":   true,
		"[::]:8082":      true,
		"10.0.0.5:8082":  true,
	} {
		if got := debugExposed(addr); got != exposed {
			t.Errorf("debugExposed(%q) = %v, want %v", addr, got, exposed)
		}
	}
}
