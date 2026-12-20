package appliance

import (
	"os"
	"strings"
)

func Detect(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	id := ""
	for _, line := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(line, "ID=") {
			continue
		}
		if id != "" {
			return ""
		}
		switch line {
		case "ID=openvcp", `ID="openvcp"`:
			id = "openvcp"
		case "ID=openvcp-backup", `ID="openvcp-backup"`:
			id = "openvcp-backup"
		default:
			return ""
		}
	}
	return id
}
