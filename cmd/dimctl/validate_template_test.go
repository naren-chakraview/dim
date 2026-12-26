package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func runValidateOn(t *testing.T, path string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	validateCmd.SetOut(&out)
	t.Cleanup(func() { validateCmd.SetOut(nil) })
	err := validateCmd.RunE(validateCmd, []string{path})
	return out.String(), err
}

// TestValidateResolvesEveryTemplatesCanonical: `dimctl validate` accepts every shipped vendor template
// and names the canonical schema it resolved.
func TestValidateResolvesEveryTemplatesCanonical(t *testing.T) {
	files, err := filepath.Glob("../../templates/*/*.template.yaml")
	if err != nil || len(files) == 0 {
		t.Fatalf("no templates found: %v", err)
	}
	canonical := regexp.MustCompile(`(?m)^canonical: (\S+)$`)
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		out, err := runValidateOn(t, file)
		if err != nil {
			t.Errorf("%s: %v", file, err)
			continue
		}
		if want := "Canonical: " + canonical.FindStringSubmatch(string(data))[1]; !strings.Contains(out, want) {
			t.Errorf("%s: output %q does not contain %q", file, out, want)
		}
	}
}

func TestValidateRefusesABadTemplate(t *testing.T) {
	good, err := os.ReadFile("../../templates/quickbooks-online/bill.template.yaml")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct{ name, old, new, want string }{
		{"unknown canonical", "canonical: bill.v1", "canonical: bill.v99", `"bill.v99"`},
		{"no canonical", "canonical: bill.v1", "", "canonical"},
		{"mapping that does not compile", "  body.{", "  body.{{", "mapping"},
		{"literal credential", "${SECRET:dim-instance-credential}", "abc", "auth.broker.credential"},
		{"unknown format version", "template: 1", "template: 2", "version 2"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			text := strings.Replace(string(good), c.old, c.new, 1)
			if text == string(good) {
				t.Fatal("the change did not apply")
			}
			file := filepath.Join(t.TempDir(), "x.template.yaml")
			if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
				t.Fatal(err)
			}
			_, err := runValidateOn(t, file)
			if err == nil {
				t.Fatal("accepted")
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Errorf("error %q does not contain %q", err, c.want)
			}
		})
	}
}
