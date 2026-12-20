package output

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"gopkg.in/yaml.v3"
)

type Row map[string]any

// Write emits exactly one document; table columns never depend on map order.
func Write(w io.Writer, format string, columns []string, rows []Row) error {
	if rows == nil {
		rows = []Row{}
	}
	switch format {
	case "json":
		return json.NewEncoder(w).Encode(rows)
	case "yaml":
		data, err := yaml.Marshal(rows)
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	case "table":
		t := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
		fmt.Fprintln(t, strings.Join(columns, "\t"))
		for _, row := range rows {
			values := make([]string, len(columns))
			for i, col := range columns {
				value, ok := row[col]
				if !ok || value == nil {
					values[i] = "—"
					continue
				}
				values[i] = strings.Map(func(r rune) rune {
					if r < 32 || r == 127 {
						return ' '
					}
					return r
				}, fmt.Sprint(value))
			}
			fmt.Fprintln(t, strings.Join(values, "\t"))
		}
		return t.Flush()
	default:
		return errors.New("use --output table, json ou yaml")
	}
}
