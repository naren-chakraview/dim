package registry

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/naren-chakraview/dim/internal/pgstore"
)

// Records serves dim.get_record from the instance's own record store. It returns the body of each
// unexpired record with the schema and ID.
type Records struct{ St *pgstore.Store }

// RecordBodies returns the bodies of the records kept under schema and recordID.
func (r Records) RecordBodies(ctx context.Context, schema, recordID string) ([]json.RawMessage, error) {
	rows, err := r.St.RecordsByKey(ctx, schema, recordID)
	if err != nil {
		return nil, err
	}
	out := make([]json.RawMessage, 0, len(rows))
	for _, row := range rows {
		b, err := json.Marshal(row.Body)
		if err != nil {
			return nil, fmt.Errorf("encode record %s: %w", recordID, err)
		}
		out = append(out, b)
	}
	return out, nil
}
