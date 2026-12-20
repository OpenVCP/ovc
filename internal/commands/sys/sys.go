package sys

import (
	"errors"
	"github.com/OpenVCP/ovc/internal/output"
	"os"
	"strconv"
	"strings"
)

func Info(command string) (output.Row, []string, error) {
	switch command {
	case "hostname get":
		name, err := os.Hostname()
		return output.Row{"hostname": name}, []string{"hostname"}, err
	case "uptime":
		raw, err := os.ReadFile("/proc/uptime")
		if err != nil {
			return nil, nil, err
		}
		if fields := strings.Fields(string(raw)); len(fields) > 0 {
			sec, err := strconv.ParseFloat(fields[0], 64)
			return output.Row{"uptimeSeconds": sec}, []string{"uptimeSeconds"}, err
		}
	}
	return nil, nil, errors.New("informação do sistema indisponível")
}
