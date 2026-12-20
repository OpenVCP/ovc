package ns

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/OpenVCP/ovc/internal/client"
	"github.com/OpenVCP/ovc/internal/output"
	"io"
)

func List(ctx context.Context, w io.Writer, format string, m client.Inventory) error {
	data, err := m.Fetch(ctx, "cluster/nodes")
	if err != nil {
		return err
	}
	var response struct {
		Data []struct {
			ID       string `json:"id"`
			State    string `json:"state"`
			Observed *struct {
				CPUs   *uint32 `json:"visibleCPUs"`
				Memory *uint64 `json:"availableMemoryBytes"`
				Disk   *uint64 `json:"availableDiskBytes"`
			} `json:"observed"`
		} `json:"data"`
	}
	if json.Unmarshal(data, &response) != nil || response.Data == nil {
		return errors.New("inventário de nós inválido")
	}
	var rows []output.Row
	for _, n := range response.Data {
		if n.ID == "" || n.State == "" {
			return errors.New("nó inválido")
		}
		row := output.Row{"node": n.ID, "status": n.State}
		if n.State == "ONLINE" && n.Observed != nil {
			if n.Observed.CPUs != nil {
				row["visibleCPUs"] = *n.Observed.CPUs
			}
			if n.Observed.Memory != nil {
				row["availableMemoryBytes"] = *n.Observed.Memory
			}
			if n.Observed.Disk != nil {
				row["availableDiskBytes"] = *n.Observed.Disk
			}
		}
		rows = append(rows, row)
	}
	return output.Write(w, format, []string{"node", "status", "visibleCPUs", "availableMemoryBytes", "availableDiskBytes"}, rows)
}
