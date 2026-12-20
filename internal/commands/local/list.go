package local

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/OpenVCP/ovc/internal/output"
	"github.com/OpenVCP/ovc/internal/validation"
)

type Reader interface {
	Status(context.Context, string, string) (string, error)
}

func List(ctx context.Context, w io.Writer, format, dir, kind string, e Reader) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var rows []output.Row
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		name := entry.Name()
		switch kind {
		case "machine":
			if !entry.Type().IsRegular() || !strings.HasSuffix(name, ".json") {
				continue
			}
			name = strings.TrimSuffix(name, ".json")
		case "container":
			if !entry.IsDir() {
				continue
			}
			meta, err := os.Lstat(filepath.Join(dir, name, "config"))
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil {
				return err
			}
			if !meta.Mode().IsRegular() {
				continue
			}
		default:
			return errors.New("tipo inválido")
		}
		if !validation.Name(name) {
			continue
		}
		state, err := e.Status(ctx, kind, name)
		if err != nil {
			return fmt.Errorf("estado de %s indisponível: %w", name, err)
		}
		rows = append(rows, output.Row{"name": name, "status": state})
	}
	return output.Write(w, format, []string{"name", "status"}, rows)
}
