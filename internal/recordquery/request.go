package recordquery

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Op is a condition's operator.
type Op string

const (
	Equals             Op = "equals"
	In                 Op = "in"
	LessThan           Op = "less_than"
	LessThanOrEqual    Op = "less_than_or_equal"
	GreaterThan        Op = "greater_than"
	GreaterThanOrEqual Op = "greater_than_or_equal"
	Before             Op = "before"
	After              Op = "after"
	IsEmpty            Op = "is_empty"
)

// Condition is one test of a field. Values holds what it is compared with, as text: one value, or for In
// one or more. IsEmpty has "true" or "false".
type Condition struct {
	Field  Field
	Op     Op
	Values []string
}

// Measure is one figure. Op is sum, min, max, avg or count. A count has no field: it counts records, or
// the entries of the plan's list when Entries is set.
type Measure struct {
	Op      string
	Field   Field
	Entries bool
	Name    string // the figure's name in a row
}

// Aggregate is a checked aggregate_records request.
type Aggregate struct {
	Record   string
	Where    []Condition
	GroupBy  []Field
	Measures []Measure
	List     string // the list it works over, such as "lines"; "" when it works over documents
	Limit    int
}

// Sort is one field to order by.
type Sort struct {
	Field Field
	Desc  bool
}

// Cursor is where a page starts: after the record with these sort values and this identity. A nil value
// is null.
type Cursor struct {
	Request string    `json:"q"`
	Values  []*string `json:"v"`
	System  string    `json:"s"`
	ID      string    `json:"i"`
	Type    string    `json:"t"`
}

// Query is a checked query_records request.
type Query struct {
	Record  string
	Where   []Condition
	Fields  []Field // none means the whole record
	Sort    []Sort
	After   *Cursor
	Limit   int
	request string
}

// Limits on the size of a request, far above what a person's question needs.
const (
	maxParts  = 50
	maxValues = 1000
	maxDigits = 40
)

// noHistory is the refusal of as_of.
const noHistory = "as_of is not supported: dim keeps no history of records, so it can only answer as they stand now"

// decode reads a request, refusing any part it does not know or would not act on: one with an unknown
// name, one given twice, and anything after the request.
func decode(raw []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return refusef("request: %s", strings.TrimPrefix(err.Error(), "json: "))
	}
	if _, err := d.Token(); err != io.EOF {
		return refusef("request: there is something after the request, which must be one JSON object")
	}
	d = json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber() // a number too large is refused later, with its field
	return refuseRepeats(d)
}

// refuseRepeats reads one JSON value and refuses an object with a name in it twice: decoding keeps only
// the last. Names that differ in case are the same name, as they are when decoding.
func refuseRepeats(d *json.Decoder) error {
	t, err := d.Token()
	if err != nil {
		return refusef("request: %s", err)
	}
	open, ok := t.(json.Delim)
	if !ok {
		return nil
	}
	seen := map[string]bool{}
	for d.More() {
		if open == '{' {
			name, err := d.Token()
			if err != nil {
				return refusef("request: %s", err)
			}
			folded := strings.ToLower(strings.ToUpper(name.(string)))
			if seen[folded] {
				return refusef("request: %q is there twice", name)
			}
			seen[folded] = true
		}
		if err := refuseRepeats(d); err != nil {
			return err
		}
	}
	if _, err := d.Token(); err != nil { // the closing bracket
		return refusef("request: %s", err)
	}
	return nil
}

type common struct {
	Record string                       `json:"record"`
	Where  []map[string]json.RawMessage `json:"where"`
	AsOf   *json.RawMessage             `json:"as_of"`
	Limit  *int                         `json:"limit"`
}

// start checks what both requests share. The limit is defaultLimit when the request has none.
func (c common) start(maxRows, defaultLimit int) (schemaFields, []Condition, int, error) {
	fields, err := load(c.Record)
	if err != nil {
		return nil, nil, 0, err
	}
	if c.AsOf != nil {
		return nil, nil, 0, &Error{Msg: noHistory}
	}
	limit := min(defaultLimit, maxRows)
	if c.Limit != nil {
		if limit = *c.Limit; limit < 1 || limit > maxRows {
			return nil, nil, 0, refusef("limit must be from 1 to %d", maxRows)
		}
	}
	if len(c.Where) > maxParts {
		return nil, nil, 0, refusef("where has more than %d conditions", maxParts)
	}
	where := make([]Condition, 0, len(c.Where))
	for _, w := range c.Where {
		cond, err := fields.condition(w)
		if err != nil {
			return nil, nil, 0, err
		}
		where = append(where, cond)
	}
	return fields, where, limit, nil
}

// ParseAggregate checks an aggregate_records request. maxRows is the most rows it may ask for.
func ParseAggregate(raw []byte, maxRows int) (*Aggregate, error) {
	var req struct {
		common
		GroupBy  []string            `json:"group_by"`
		Measures []map[string]string `json:"measures"`
	}
	if err := decode(raw, &req); err != nil {
		return nil, err
	}
	fields, where, limit, err := req.start(maxRows, maxRows)
	if err != nil {
		return nil, err
	}
	a := &Aggregate{Record: req.Record, Where: where, Limit: limit}
	if len(req.GroupBy) > maxParts || len(req.Measures) > maxParts {
		return nil, refusef("group_by and measures take at most %d entries each", maxParts)
	}
	for _, name := range req.GroupBy {
		f, err := fields.field(name)
		if err != nil {
			return nil, err
		}
		if !f.Single() {
			return nil, refusef("group_by: %q is not a single value; name a field inside it", name)
		}
		if a.groupsBy(name) {
			return nil, refusef("group_by: %q is there twice", name)
		}
		a.GroupBy = append(a.GroupBy, f)
	}
	if len(req.Measures) == 0 {
		return nil, refusef(`measures is required, such as [{"count": "*"}]`)
	}
	seen := map[string]bool{}
	for _, m := range req.Measures {
		measure, err := fields.measure(m)
		if err != nil {
			return nil, err
		}
		if seen[measure.Name] {
			return nil, refusef("measures: %q is there twice", measure.Name)
		}
		seen[measure.Name] = true
		a.Measures = append(a.Measures, measure)
	}
	if err := a.setList(); err != nil {
		return nil, err
	}
	return a, a.checkMixing(fields)
}

func (a *Aggregate) groupsBy(name string) bool {
	return slices.ContainsFunc(a.GroupBy, func(f Field) bool { return f.Name == name })
}

// setList finds the one list the request works over, and refuses a measure of a document field over it:
// the document's amount would be added once per entry.
func (a *Aggregate) setList() error {
	var used []Field
	for _, c := range a.Where {
		used = append(used, c.Field)
	}
	used = append(used, a.GroupBy...)
	for _, m := range a.Measures {
		used = append(used, m.Field)
	}
	for _, f := range used {
		switch {
		case f.List == "" || f.List == a.List:
		case a.List == "":
			a.List = f.List
		default:
			return refusef("a request works over one list: it names fields of both %q and %q", a.List, f.List)
		}
	}
	for _, m := range a.Measures {
		if a.List != "" && m.Op != "count" && m.Field.List == "" {
			return refusef("%s of %q: a field of the document cannot be measured in a request that uses fields of %q; make two requests", m.Op, m.Field.Name, a.List)
		}
	}
	return nil
}

// checkMixing refuses a figure that would mix currencies, or credit notes with bills.
func (a *Aggregate) checkMixing(fields schemaFields) error {
	_, typed := fields["type"]
	for _, m := range a.Measures {
		if m.Op == "count" {
			continue
		}
		if m.Field.money() && !a.keepsApart("currency") {
			return refusef("%s of %q would mix currencies: filter to one currency, or add \"currency\" to group_by", m.Op, m.Field.Name)
		}
		if typed && !a.keepsApart("type") {
			return refusef("%s of %q would mix records of different type, such as credit notes and bills: filter to one type, or add \"type\" to group_by", m.Op, m.Field.Name)
		}
	}
	return nil
}

// keepsApart reports whether no row can cover two values of a document field.
func (a *Aggregate) keepsApart(name string) bool {
	return a.groupsBy(name) || slices.ContainsFunc(a.Where, func(c Condition) bool {
		return c.Field.Name == name && (c.Op == Equals || c.Op == In) && len(c.Values) == 1
	})
}

func (s schemaFields) measure(m map[string]string) (Measure, error) {
	if len(m) != 1 {
		return Measure{}, refusef(`a measure has one name, such as {"sum": "amount_due_minor"}`)
	}
	for op, name := range m {
		switch op {
		case "count":
			if name == "*" {
				return Measure{Op: op, Name: "count"}, nil
			}
			f, err := s.field(name)
			if err != nil {
				return Measure{}, err
			}
			if f.Kind != List {
				return Measure{}, refusef(`count takes "*" or a list such as "lines", not %q`, name)
			}
			return Measure{Op: op, Field: Field{List: name}, Entries: true, Name: "count_" + name}, nil
		case "sum", "min", "max", "avg":
			f, err := s.field(name)
			if err != nil {
				return Measure{}, err
			}
			if f.Kind != Number {
				return Measure{}, refusef("%s of %q: it is not a number", op, name)
			}
			return Measure{Op: op, Field: f, Name: op + "_" + name}, nil
		default:
			return Measure{}, refusef("unknown measure %q: it is sum, count, min, max or avg", op)
		}
	}
	panic("unreachable")
}

func (s schemaFields) condition(w map[string]json.RawMessage) (Condition, error) {
	var name string
	if err := json.Unmarshal(w["field"], &name); err != nil {
		return Condition{}, refusef(`where: a condition needs a "field"`)
	}
	f, err := s.field(name)
	if err != nil {
		return Condition{}, err
	}
	if len(w) != 2 {
		return Condition{}, refusef("where: the condition on %q needs one operator", name)
	}
	for key, raw := range w {
		if key == "field" {
			continue
		}
		c := Condition{Field: f, Op: Op(key)}
		c.Values, err = f.values(c.Op, raw)
		return c, err
	}
	panic("unreachable")
}

// values checks that the operator fits the field, and that what it is compared with is a value the field
// can have.
func (f Field) values(op Op, raw json.RawMessage) ([]string, error) {
	switch op {
	case IsEmpty:
		if s := string(raw); s == "true" || s == "false" {
			return []string{s}, nil
		}
		return nil, refusef("where: is_empty on %q takes true or false", f.Name)
	case Equals, In:
		if !f.Single() {
			return nil, refusef("where: %q is not a single value; name a field inside it", f.Name)
		}
	case LessThan, LessThanOrEqual, GreaterThan, GreaterThanOrEqual:
		if f.Kind != Number {
			return nil, refusef("where: %s on %q: it is not a number", op, f.Name)
		}
	case Before, After:
		if f.Kind != Date {
			return nil, refusef("where: %s on %q: it is not a date", op, f.Name)
		}
	default:
		return nil, refusef("where: unknown operator %q on %q", op, f.Name)
	}
	list := []json.RawMessage{raw}
	if op == In {
		list = nil
		if err := json.Unmarshal(raw, &list); err != nil || len(list) == 0 || len(list) > maxValues {
			return nil, refusef("where: in on %q takes a list of 1 to %d values", f.Name, maxValues)
		}
	}
	var out []string
	for _, r := range list {
		v, err := f.value(r)
		if err != nil {
			return nil, err
		}
		if !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out, nil
}

func (f Field) value(raw json.RawMessage) (string, error) {
	s := string(raw)
	if s == "null" {
		return "", refusef("where: %q cannot be compared with null; use is_empty", f.Name)
	}
	switch f.Kind {
	case Number:
		if n, err := strconv.ParseFloat(s, 64); err != nil || math.IsInf(n, 0) || len(s) > maxDigits {
			return "", refusef("where: %q is compared with a number, not %.60s", f.Name, s)
		}
		return s, nil
	case Boolean:
		if s != "true" && s != "false" {
			return "", refusef("where: %q is compared with true or false, not %.60s", f.Name, s)
		}
		return s, nil
	}
	var text string
	if err := json.Unmarshal(raw, &text); err != nil {
		return "", refusef("where: %q is compared with text, not %.60s", f.Name, s)
	}
	switch {
	case strings.ContainsRune(text, 0):
		return "", refusef("where: the text compared with %q has a zero byte", f.Name)
	case f.Kind == Date:
		if _, err := time.Parse(time.DateOnly, text); err != nil {
			return "", refusef("where: %q is compared with a date such as 2026-12-31, not %q", f.Name, text)
		}
	case f.enum != nil && !slices.Contains(f.enum, text):
		return "", refusef("where: %q is never %q: it is one of %s", f.Name, text, strings.Join(f.enum, ", "))
	case f.pattern != nil && !f.pattern.MatchString(text):
		return "", refusef("where: %q is never %q: it has the form %s", f.Name, text, f.pattern)
	}
	return text, nil
}

// defaultPage is how many records a page has when the request does not say.
const defaultPage = 100

// ParseQuery checks a query_records request. maxRows is the most records it may ask for.
func ParseQuery(raw []byte, maxRows int) (*Query, error) {
	var req struct {
		common
		Fields []string `json:"fields"`
		Sort   []struct {
			Field     string `json:"field"`
			Direction string `json:"direction"`
		} `json:"sort"`
		Cursor *string `json:"cursor"`
	}
	if err := decode(raw, &req); err != nil {
		return nil, err
	}
	fields, where, limit, err := req.start(maxRows, defaultPage)
	if err != nil {
		return nil, err
	}
	q := &Query{Record: req.Record, Where: where, Limit: limit}
	if len(req.Fields) > maxParts || len(req.Sort) > maxParts {
		return nil, refusef("fields and sort take at most %d entries each", maxParts)
	}
	for _, name := range req.Fields {
		f, err := fields.field(name)
		if err != nil {
			return nil, err
		}
		if f.List != "" {
			return nil, refusef("fields: %q is inside a list; ask for %q", name, f.List)
		}
		q.Fields = append(q.Fields, f)
	}
	for _, s := range req.Sort {
		f, err := fields.field(s.Field)
		if err != nil {
			return nil, err
		}
		if f.List != "" || !f.Single() {
			return nil, refusef("sort: %q is not a single value of the record", s.Field)
		}
		if s.Direction != "" && s.Direction != "asc" && s.Direction != "desc" {
			return nil, refusef("sort: direction is asc or desc, not %q", s.Direction)
		}
		q.Sort = append(q.Sort, Sort{Field: f, Desc: s.Direction == "desc"})
	}
	// The cursor goes with what decides which records come and in what order.
	b, err := json.Marshal([]any{req.Record, req.Where, req.Sort})
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(b)
	q.request = hex.EncodeToString(sum[:8])
	if req.Cursor != nil {
		if q.After, err = q.readCursor(*req.Cursor); err != nil {
			return nil, err
		}
	}
	return q, nil
}

// NextCursor gives the cursor for the page after the record with these sort values and this identity.
func (q *Query) NextCursor(values []*string, system, id, typ string) string {
	b, _ := json.Marshal(Cursor{Request: q.request, Values: values, System: system, ID: id, Type: typ})
	return base64.RawURLEncoding.EncodeToString(b)
}

func (q *Query) readCursor(s string) (*Cursor, error) {
	bad := refusef("cursor is not one this request gave: use next_cursor with the same record, where and sort")
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil, bad
	}
	var c Cursor
	if json.Unmarshal(b, &c) != nil || c.Request != q.request || len(c.Values) != len(q.Sort) {
		return nil, bad
	}
	if strings.ContainsRune(c.System+c.ID+c.Type, 0) {
		return nil, bad
	}
	for i, v := range c.Values {
		if v == nil {
			continue
		}
		if strings.ContainsRune(*v, 0) {
			return nil, bad
		}
		switch q.Sort[i].Field.Kind {
		case Number:
			if n, err := strconv.ParseFloat(*v, 64); err != nil || math.IsInf(n, 0) || math.IsNaN(n) || len(*v) > 2*maxDigits {
				return nil, bad
			}
		case Boolean:
			if *v != "true" && *v != "false" {
				return nil, bad
			}
		}
	}
	return &c, nil
}
