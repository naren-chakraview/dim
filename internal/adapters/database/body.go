package database

import (
	"encoding/json"
	"fmt"
)

// toJSONObject converts a message body to the object a table row is read from. It
// round-trips the body through JSON, so a struct such as the dead-letter envelope maps
// to its JSON field names. A body that does not encode to a JSON object is an error.
func toJSONObject(body interface{}) (map[string]interface{}, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	var obj map[string]interface{}
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil, fmt.Errorf("encodes to %s, not an object", raw)
	}
	if obj == nil {
		return nil, fmt.Errorf("encodes to null")
	}
	return obj, nil
}
