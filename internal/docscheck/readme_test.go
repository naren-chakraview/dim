// Package docscheck holds tests that keep documentation in step with the code it describes.
package docscheck

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/naren-chakraview/dim/internal/agent"
	"github.com/naren-chakraview/dim/internal/factory"
)

// runsToday reads the rows between the runs-today markers in the README: role -> types.
func runsToday(t *testing.T) map[string][]string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatalf("read README: %v", err)
	}
	text := string(raw)
	start := strings.Index(text, "<!-- runs-today:start -->")
	end := strings.Index(text, "<!-- runs-today:end -->")
	if start < 0 || end < start {
		t.Fatal("README has no runs-today table between its markers")
	}
	rows := map[string][]string{}
	for _, line := range strings.Split(text[start:end], "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "|") || strings.Contains(line, "---") {
			continue
		}
		cells := strings.Split(strings.Trim(line, "|"), "|")
		if len(cells) != 2 {
			t.Fatalf("runs-today row %q does not have two columns", line)
		}
		role := strings.TrimSpace(cells[0])
		typ := strings.Trim(strings.TrimSpace(cells[1]), "`")
		if role == "Role" { // header row
			continue
		}
		rows[role] = append(rows[role], typ)
	}
	for role := range rows {
		sort.Strings(rows[role])
	}
	return rows
}

// TestRunsTodayMatchesTheFactoryAndTheAgent fails when the README table and the code disagree, in
// either direction: a row dim cannot serve, or a served type the table omits.
func TestRunsTodayMatchesTheFactoryAndTheAgent(t *testing.T) {
	got := runsToday(t)
	want := map[string][]string{
		"source":          sorted(factory.BuildableSourceTypes()),
		"sink":            sorted(factory.BuildableSinkTypes()),
		"agent transport": sorted(agent.Transports),
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("README runs-today table drifted from the code:\n README: %v\n code:   %v", got, want)
	}
}

func sorted(in []string) []string {
	out := append([]string(nil), in...)
	sort.Strings(out)
	return out
}
