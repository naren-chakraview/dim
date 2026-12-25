package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

// testPackages lists the packages that must report test results: those whose test files (under the
// default build tags) declare a Test, Example or Fuzz function. A package with only benchmarks has
// nothing for go test to run, so it is not expected to report one. A test file that does not parse
// keeps its package expected, so the failure is not hidden.
func testPackages(module string) ([]string, error) {
	out, err := exec.Command("go", "list", "-f",
		"{{.ImportPath}}|{{.Dir}}|{{join .TestGoFiles \",\"}}|{{join .XTestGoFiles \",\"}}", "./...").Output()
	if err != nil {
		return nil, err
	}
	var pkgs []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		f := strings.Split(line, "|")
		if len(f) != 4 {
			continue
		}
		var files []string
		for _, name := range strings.Split(f[2]+","+f[3], ",") {
			if name != "" {
				files = append(files, filepath.Join(f[1], name))
			}
		}
		if len(files) == 0 {
			continue
		}
		expected := false
		for _, file := range files {
			has, err := declaresTests(file)
			if err != nil || has {
				expected = true
				break
			}
		}
		if expected {
			pkgs = append(pkgs, relPackage(f[0], module))
		}
	}
	sort.Strings(pkgs)
	return pkgs, nil
}

// isTestFunc follows go test's naming: TestXxx where Xxx does not start with a lowercase letter,
// plus Example and Fuzz functions.
func isTestFunc(name string) bool {
	if strings.HasPrefix(name, "Example") || strings.HasPrefix(name, "Fuzz") {
		return true
	}
	if !strings.HasPrefix(name, "Test") {
		return false
	}
	rest := name[len("Test"):]
	return rest == "" || !unicode.IsLower(rune(rest[0]))
}

// declaresTests reports whether a Go file declares a Test, Example or Fuzz function. An error means
// the file could not be read or parsed.
func declaresTests(path string) (bool, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
	if err != nil {
		return false, err
	}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv != nil {
			continue
		}
		if isTestFunc(fn.Name.Name) {
			return true, nil
		}
	}
	return false, nil
}
