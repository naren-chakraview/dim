package recordquery

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// Anything dim would not act on is refused: what follows the request, and a part given twice, of which
// only one could count. JSON's names match in any case, so WHERE is a second where.
func TestARequestIsReadWholeAndOnce(t *testing.T) {
	const count = `"record":"bill.v1","measures":[{"count":"*"}]`
	for _, c := range []struct{ raw, want string }{
		{`{` + count + `},"where":[{"field":"status","equals":"paid"}]}`, "after"},
		{`{` + count + `} {"where":[]}`, "after"},
		{`{` + count + `} filter`, "after"},
		{`{` + count + `,"where":[{"field":"status","equals":"paid"}],"where":[]}`, `"where" is there twice`},
		{`{` + count + `,"where":[{"field":"status","equals":"paid"}],"WHERE":[]}`, `"WHERE" is there twice`},
		{`{` + count + `,"where":[{"field":"status","equals":"paid","equals":"open"}]}`, `"equals" is there twice`},
		{`{"record":"bill.v1","measures":[{"count":"*","count":"lines"}]}`, `"count" is there twice`},
	} {
		_, err := ParseAggregate([]byte(c.raw), 500)
		if refused, ok := err.(*Error); !ok || !strings.Contains(refused.Msg, c.want) {
			t.Errorf("%s: %v, want a refusal with %q", c.raw, err, c.want)
		}
	}
	if _, err := ParseQuery([]byte(`{"record":"bill.v1"} {}`), 500); err == nil {
		t.Error("a query with something after it was accepted")
	}
	same := `{"record":"bill.v1","where":[{"field":"status","equals":"open"},{"field":"number","equals":"1"}],"measures":[{"count":"*"},{"count":"lines"}]}` + "\n "
	if _, err := ParseAggregate([]byte(same), 500); err != nil {
		t.Errorf("one name in two conditions, and space after the request: %v", err)
	}
}

func TestPartsAreCapped(t *testing.T) {
	times := func(n int, s string) string { return strings.TrimSuffix(strings.Repeat(s+",", n), ",") }
	aggregate := func(s string) error { _, err := ParseAggregate([]byte(s), 500); return err }
	query := func(s string) error { _, err := ParseQuery([]byte(s), 500); return err }
	const cond, count = `{"field":"status","equals":"open"}`, `"measures":[{"count":"*"}]`
	for name, c := range map[string]struct {
		run  func(string) error
		text func(n int) string
		most int
	}{
		"where":    {aggregate, func(n int) string { return count + `,"where":[` + times(n, cond) + `]` }, 50},
		"group_by": {aggregate, func(n int) string { return count + `,"group_by":[` + times(n, `"status"`) + `]` }, 50},
		"measures": {aggregate, func(n int) string { return `"measures":[` + times(n, `{"count":"*"}`) + `]` }, 50},
		"fields":   {query, func(n int) string { return `"fields":[` + times(n, `"status"`) + `]` }, 50},
		"sort":     {query, func(n int) string { return `"sort":[` + times(n, `{"field":"status"}`) + `]` }, 50},
		"in": {query, func(n int) string {
			return `"where":[{"field":"number","in":[` + times(n, `"a"`) + `]}]`
		}, 1000},
	} {
		full := func(n int) string { return `{"record":"bill.v1",` + c.text(n) + `}` }
		if err := c.run(full(c.most + 1)); err == nil || !strings.Contains(err.Error(), fmt.Sprint(c.most)) {
			t.Errorf("%s with %d entries: %v, want a refusal that says %d", name, c.most+1, err, c.most)
		}
		if err := c.run(full(c.most)); err != nil && !strings.Contains(err.Error(), "twice") {
			t.Errorf("%s with %d entries: %v", name, c.most, err)
		}
	}
}

func TestAPageHas100RecordsUnlessTheRequestOrTheCapSaysOtherwise(t *testing.T) {
	for _, c := range []struct {
		raw       string
		cap, want int
	}{{`{"record":"bill.v1"}`, 500, 100}, {`{"record":"bill.v1"}`, 40, 40}, {`{"record":"bill.v1","limit":300}`, 500, 300}} {
		q, err := ParseQuery([]byte(c.raw), c.cap)
		if err != nil || q.Limit != c.want {
			t.Errorf("%s with a cap of %d: %+v, %v; want a page of %d", c.raw, c.cap, q, err, c.want)
		}
	}
}

// A cursor comes back from the caller, so its values are checked like any other: what the database could
// not read is a wrong cursor, not a bad record.
func TestCursorValuesAreChecked(t *testing.T) {
	const request = `"record":"account.v1","sort":[{"field":"active"},{"field":"number"}]`
	q, err := ParseQuery([]byte(`{`+request+`}`), 500)
	if err != nil {
		t.Fatal(err)
	}
	bill, err := ParseQuery([]byte(`{"record":"bill.v1","sort":[{"field":"total_minor"}]}`), 500)
	if err != nil {
		t.Fatal(err)
	}
	s := func(v string) *string { return &v }
	read := func(q *Query, cursor string) error { _, err := q.readCursor(cursor); return err }
	for name, c := range map[string]struct {
		q      *Query
		cursor string
		ok     bool
	}{
		"right":                     {q, q.NextCursor([]*string{s("true"), nil}, "qbo", "1", ""), true},
		"a boolean that is not":     {q, q.NextCursor([]*string{s("maybe"), nil}, "qbo", "1", ""), false},
		"a zero byte in a value":    {q, q.NextCursor([]*string{nil, s("a\x00")}, "qbo", "1", ""), false},
		"a zero byte in the id":     {q, q.NextCursor([]*string{nil, nil}, "qbo", "1\x00", ""), false},
		"a zero byte in the system": {q, q.NextCursor([]*string{nil, nil}, "q\x00", "1", ""), false},
		"a zero byte in the type":   {q, q.NextCursor([]*string{nil, nil}, "qbo", "1", "\x00"), false},
		"too few values":            {q, q.NextCursor([]*string{nil}, "qbo", "1", ""), false},
		"a number":                  {bill, bill.NextCursor([]*string{s("12.5")}, "qbo", "1", "invoice"), true},
		"a number that is not":      {bill, bill.NextCursor([]*string{s("many")}, "qbo", "1", "invoice"), false},
		"infinity":                  {bill, bill.NextCursor([]*string{s("Inf")}, "qbo", "1", "invoice"), false},
		"not JSON":                  {q, base64.RawURLEncoding.EncodeToString([]byte("{")), false},
	} {
		if err := read(c.q, c.cursor); (err == nil) != c.ok {
			t.Errorf("%s: %v, want accepted %v", name, err, c.ok)
		}
	}
	b, _ := json.Marshal(q.NextCursor([]*string{s("maybe"), nil}, "qbo", "1", ""))
	if _, err := ParseQuery([]byte(`{`+request+`,"cursor":`+string(b)+`}`), 500); err == nil || !strings.Contains(err.Error(), "cursor") {
		t.Errorf("a changed cursor in a request: %v, want a refusal that names it", err)
	}
}
