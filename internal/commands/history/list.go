package history

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strconv"

	"github.com/OpenVCP/ovc/internal/client"
	"github.com/OpenVCP/ovc/internal/output"
)

var columns = map[string][]string{
	"tasks":  {"id", "type", "status", "progress", "targetName", "targetType", "error", "createdAt"},
	"events": {"id", "type", "severity", "source", "message", "targetName", "createdAt"},
	"audit":  {"id", "actor", "action", "resource", "outcome", "timestamp"},
}

// List preserves the v1 envelope unless a presentation format is requested.
func List(ctx context.Context, w io.Writer, m client.Inventory, resource string, args []string) error {
	cols, ok := columns[resource]
	if !ok {
		return errors.New("histórico desconhecido")
	}
	format, limit := "", ""
	for len(args) > 0 {
		if len(args) < 2 {
			return errors.New("opção sem valor")
		}
		switch args[0] {
		case "--limit":
			n, err := strconv.Atoi(args[1])
			if limit != "" || err != nil || n < 1 || n > 500 {
				return errors.New("use --limit de 1 a 500 uma única vez")
			}
			limit = strconv.Itoa(n)
		case "--output":
			if format != "" || (args[1] != "table" && args[1] != "json" && args[1] != "yaml") {
				return errors.New("use --output table, json ou yaml uma única vez")
			}
			format = args[1]
		default:
			return errors.New("opção de histórico desconhecida")
		}
		args = args[2:]
	}
	if limit != "" {
		resource += "?limit=" + limit
	}
	data, err := m.Fetch(ctx, resource)
	if err != nil {
		return err
	}
	var result struct {
		Data []output.Row `json:"data"`
	}
	if json.Unmarshal(data, &result) != nil || result.Data == nil {
		return errors.New("histórico inválido")
	}
	for _, row := range result.Data {
		if row == nil {
			return errors.New("registro inválido")
		}
	}
	if format == "" {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(json.RawMessage(data))
	}
	return output.Write(w, format, cols, result.Data)
}
