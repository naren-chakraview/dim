package factory

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/schemas"
)

// ValidateKept checks what a route says about the records and lineage it keeps: the records are checked
// against the canonical contract they are kept under, and the lineage settings compile. It is part of
// ValidateRouteConfig; a reload uses it for one route.
func ValidateKept(name string, spec config.RouteSpec) error {
	if err := checkRecords(name, spec, nil); err != nil {
		return err
	}
	_, err := newLineageRoute(name, spec)
	return err
}

// ValidateAllKept runs ValidateKept on every route of a file.
func ValidateAllKept(cfg *config.RouteConfig) error {
	for _, name := range sortedKeys(cfg.Routes) {
		if err := ValidateKept(name, cfg.Routes[name]); err != nil {
			return err
		}
	}
	return nil
}

// checkRecords refuses a route that keeps records under a canonical name without checking them strictly
// against that contract first (docs/decisions/0008-kept-records-are-checked.md). Readers take such a record
// for what its name says it is. loaded holds the route's resolved schemas; nil leaves out the comparison of
// a schema that is in a registry, which needs it fetched.
func checkRecords(name string, spec config.RouteSpec, loaded *config.ContractStore) error {
	if spec.Records == nil || len(spec.Contracts) == 0 {
		return nil
	}
	contract := spec.Contracts[0] // records are kept under the first contract's ID
	shipped, canonical := schemas.CanonicalSchema(contract.ID)
	if !canonical {
		return nil
	}
	refuse := func(format string, args ...any) error {
		return fmt.Errorf("route %q keeps records as %s, so it must check them against that contract, strictly, before they are kept: %s",
			name, contract.ID, fmt.Sprintf(format, args...))
	}
	for _, other := range spec.Contracts[1:] {
		if other.ID == contract.ID {
			return refuse("contracts lists %s more than once", contract.ID)
		}
	}
	if !contract.Strict {
		return refuse("set strict: true on the contract in contracts (strict on the contract step has no effect)")
	}
	checked := false
	changedBy := ""
	for i, step := range spec.Steps {
		if step.Contract != nil && step.Contract.ID == contract.ID {
			checked, changedBy = true, ""
		} else if kind := mayChangeRecord(step); kind != "" {
			changedBy = fmt.Sprintf("step %d (%s)", i, kind)
		}
	}
	if !checked {
		return refuse("no contract step names %s; the contracts list alone checks nothing", contract.ID)
	}
	if changedBy != "" {
		return refuse("%s comes after the contract step and can change the record; move the contract step after it", changedBy)
	}
	var schema interface{} = contract.Schema
	if contract.Registry != nil {
		if loaded == nil {
			return nil
		}
		text, err := loaded.SchemaText(name, contract.ID)
		if err != nil {
			return err
		}
		schema = text
	}
	same, err := sameSchema(schema, string(shipped))
	if err != nil {
		return refuse("its schema cannot be read: %v", err)
	}
	if !same {
		return refuse("its schema is not the one dim ships as %s; use that one, or keep the records under another name", contract.ID)
	}
	return nil
}

// mayChangeRecord names the kind of a step that can change the message's body, or gives "". A kind of step
// it does not know counts as one that can.
func mayChangeRecord(step config.StepSpec) string {
	switch {
	case step.Filter != nil, step.Route != nil, step.Wiretap != nil, step.Idempotent != nil, step.Contract != nil:
		return ""
	case step.Authorize != nil:
		if step.Authorize.Mode == "rbac" || step.Authorize.Mode == "abac" {
			return ""
		}
		return "authorize" // the policy decision point can have fields redacted
	case step.Translate != nil:
		return "translate"
	case step.Function != nil:
		return "function"
	case step.Split != nil:
		return "split"
	case step.Aggregate != nil:
		return "aggregate"
	case step.ClaimCheck != nil:
		return "claim_check"
	case step.ClaimResolve != nil:
		return "claim_resolve"
	}
	return "unknown"
}

// sameSchema reports whether two JSON Schemas, each as a value or as JSON text, check the same thing in the
// same words: they are equal but for titles, descriptions, comments and x- keys.
func sameSchema(a, b interface{}) (bool, error) {
	var plain [2]interface{}
	for i, s := range []interface{}{a, b} {
		text, isText := s.(string)
		if !isText {
			raw, err := json.Marshal(s)
			if err != nil {
				return false, err
			}
			text = string(raw)
		}
		var v interface{}
		if err := json.Unmarshal([]byte(text), &v); err != nil {
			return false, err
		}
		plain[i] = withoutNotes(v)
	}
	return reflect.DeepEqual(plain[0], plain[1]), nil
}

// withoutNotes is a schema without the keys that check nothing. The keys of properties and $defs are names,
// not keywords, so a field called description stays.
func withoutNotes(v interface{}) interface{} {
	switch v := v.(type) {
	case map[string]interface{}:
		out := map[string]interface{}{}
		for key, value := range v {
			switch {
			case key == "title", key == "description", key == "$comment", strings.HasPrefix(key, "x-"):
				continue
			case key == "properties", key == "$defs":
				if names, ok := value.(map[string]interface{}); ok {
					kept := map[string]interface{}{}
					for name, schema := range names {
						kept[name] = withoutNotes(schema)
					}
					out[key] = kept
					continue
				}
			}
			out[key] = withoutNotes(value)
		}
		return out
	case []interface{}:
		out := make([]interface{}, len(v))
		for i := range v {
			out[i] = withoutNotes(v[i])
		}
		return out
	}
	return v
}
