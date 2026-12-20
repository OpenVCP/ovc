package hw

import (
	"errors"
	"github.com/OpenVCP/ovc/internal/output"
	"os"
	"runtime"
	"strconv"
	"strings"
)

func Info(kind string) (output.Row, []string, error) {
	switch kind {
	case "cpu":
		return output.Row{"architecture": runtime.GOARCH, "visibleCPUs": runtime.NumCPU()}, []string{"architecture", "visibleCPUs"}, nil
	case "memory":
		b, err := os.ReadFile("/proc/meminfo")
		if err != nil {
			return nil, nil, err
		}
		row := output.Row{}
		for _, line := range strings.Split(string(b), "\n") {
			fields := strings.Fields(line)
			if len(fields) != 3 || fields[2] != "kB" {
				continue
			}
			key, ok := map[string]string{"MemTotal:": "totalBytes", "MemAvailable:": "availableBytes"}[fields[0]]
			if !ok {
				continue
			}
			value, err := strconv.ParseUint(fields[1], 10, 54)
			if err != nil {
				return nil, nil, err
			}
			row[key] = value * 1024
		}
		if len(row) == 2 {
			return row, []string{"totalBytes", "availableBytes"}, nil
		}
	}
	return nil, nil, errors.New("informação de hardware indisponível")
}
