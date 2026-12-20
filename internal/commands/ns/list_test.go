package ns

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
)

type inventory string

func (i inventory) Fetch(context.Context, string) ([]byte, error) { return []byte(i), nil }
func TestObservedOnly(t *testing.T) {
	var out bytes.Buffer
	err := List(context.Background(), &out, "json", inventory(`{"data":[{"id":"a","state":"ONLINE","observed":{"visibleCPUs":2}},{"id":"b","state":"OFFLINE","observed":{"visibleCPUs":4}}]}`))
	var rows []map[string]any
	if err != nil || json.Unmarshal(out.Bytes(), &rows) != nil || len(rows) != 2 || rows[0]["visibleCPUs"] != float64(2) || rows[0]["availableDiskBytes"] != nil || rows[1]["visibleCPUs"] != nil {
		t.Fatal(err, out.String())
	}
}
