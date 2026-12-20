// Package inventory reads kernel metadata. It never opens block devices.
package inventory

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strconv"
	"strings"

	"github.com/OpenVCP/ovc/internal/output"
)

const StorageHelp = "ovc st disk list [--output table|json|yaml]\novc st disk info NOME [--output table|json|yaml]"
const NetworkHelp = "ovc net interface list [--output table|json|yaml]\novc net interface info NOME [--output table|json|yaml]"

func read(sys fs.FS, path string) (string, error) {
	b, err := fs.ReadFile(sys, path)
	if err != nil {
		return "", err
	}
	s := strings.TrimSpace(string(b))
	if s == "" {
		return "", fmt.Errorf("atributo ausente: %s", path)
	}
	return s, nil
}

func number(sys fs.FS, path string) (uint64, error) {
	s, err := read(sys, path)
	if err != nil {
		return 0, err
	}
	return strconv.ParseUint(s, 10, 64)
}

func disk(sys fs.FS, name string) (output.Row, error) {
	base := "block/" + name + "/"
	sectors, err := number(sys, base+"size")
	if err != nil {
		return nil, err
	}
	// Linux reports sysfs size in 512-byte units regardless of logical block size.
	if sectors > ^uint64(0)/512 {
		return nil, errors.New("capacidade inválida")
	}
	ro, err := number(sys, base+"ro")
	if err != nil {
		return nil, err
	}
	if ro > 1 {
		return nil, errors.New("estado de escrita inválido")
	}
	return output.Row{"name": name, "sizeBytes": sectors * 512, "readOnly": ro == 1}, nil
}

func network(sys fs.FS, name string) (output.Row, error) {
	base := "class/net/" + name + "/"
	state, err := read(sys, base+"operstate")
	if err != nil {
		return nil, err
	}
	mtu, err := number(sys, base+"mtu")
	if err != nil {
		return nil, err
	}
	index, err := number(sys, base+"ifindex")
	if err != nil {
		return nil, err
	}
	return output.Row{"name": name, "ifIndex": index, "state": state, "mtu": mtu}, nil
}

func Query(sys fs.FS, w io.Writer, format string, args []string) error {
	if len(args) != 3 && len(args) != 4 {
		return errors.New("use list ou info NOME")
	}
	var dir string
	var columns []string
	var inspect func(fs.FS, string) (output.Row, error)
	switch {
	case args[0] == "st" && args[1] == "disk":
		dir, columns, inspect = "block", []string{"name", "sizeBytes", "readOnly"}, disk
	case args[0] == "net" && args[1] == "interface":
		dir, columns, inspect = "class/net", []string{"name", "ifIndex", "state", "mtu"}, network
	default:
		return errors.New("consulta local desconhecida")
	}
	target := ""
	if len(args) == 4 && args[2] == "info" && args[3] != "" {
		target = args[3]
	} else if len(args) != 3 || args[2] != "list" {
		return errors.New("use list ou info NOME")
	}
	entries, err := fs.ReadDir(sys, dir)
	if err != nil {
		return err
	}
	var rows []output.Row
	for _, entry := range entries {
		// Only look up names enumerated by the kernel, never an input path.
		name := entry.Name()
		if target != "" && target != name {
			continue
		}
		row, err := inspect(sys, name)
		if err != nil {
			return fmt.Errorf("inventário de %s: %w", name, err)
		}
		rows = append(rows, row)
	}
	if target != "" && len(rows) == 0 {
		return errors.New("dispositivo não encontrado")
	}
	return output.Write(w, format, columns, rows)
}
