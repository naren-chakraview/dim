package database

import (
	"strings"
	"testing"
)

type envelopeLike struct {
	Error      string `json:"error"`
	FailedStep int    `json:"failed_step"`
}

func TestToJSONObjectMapsStructFieldsByJSONName(t *testing.T) {
	obj, err := toJSONObject(envelopeLike{Error: "boom", FailedStep: 2})
	if err != nil {
		t.Fatalf("toJSONObject(struct): %v", err)
	}
	if obj["error"] != "boom" {
		t.Errorf(`obj["error"] = %v, want "boom"`, obj["error"])
	}
	if obj["failed_step"] != float64(2) {
		t.Errorf(`obj["failed_step"] = %v, want 2`, obj["failed_step"])
	}
}

func TestToJSONObjectRejectsNonObjects(t *testing.T) {
	for name, body := range map[string]interface{}{
		"string": "just text",
		"array":  []interface{}{1, 2},
		"number": 7,
		"nil":    nil,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := toJSONObject(body); err == nil {
				t.Fatalf("toJSONObject(%s) succeeded; want an error", name)
			}
		})
	}
	if _, err := toJSONObject("just text"); err == nil || !strings.Contains(err.Error(), "not an object") {
		t.Errorf("string body error = %v, want a 'not an object' error", err)
	}
}
