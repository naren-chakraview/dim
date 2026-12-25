package main

import (
	"os"
	"path/filepath"
	"testing"
)

func writeGo(t *testing.T, src string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "x_test.go")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// Switching off the Test-function rule would make every test file count as expected.
func TestDeclaresTestsFindsTestFunctions(t *testing.T) {
	cases := map[string]bool{
		"package p\nimport \"testing\"\nfunc TestA(t *testing.T) {}\n": true,
		"package p\nfunc ExampleA() {}\n":                              true,
		"package p\nfunc FuzzA(f *testing.F) {}\n":                     true,
		"package p\nfunc BenchmarkA(b *testing.B) {}\n":                false,
		"package p\nfunc Testhelper() {}\n":                            false,
		"package p\nfunc helperTest() {}\n":                            false,
		"package p\ntype T struct{}\nfunc (T) TestMethod() {}\n":       false,
	}
	for src, want := range cases {
		got, err := declaresTests(writeGo(t, src))
		if err != nil {
			t.Fatalf("parse %q: %v", src, err)
		}
		if got != want {
			t.Errorf("declaresTests(%q) = %v, want %v", src, got, want)
		}
	}
}

// A test file that does not parse must keep its package expected, so the failure is not hidden.
func TestUnparsableTestFileIsReported(t *testing.T) {
	if _, err := declaresTests(writeGo(t, "package p\nfunc TestA( {\n")); err == nil {
		t.Fatal("unparsable file parsed")
	}
}
