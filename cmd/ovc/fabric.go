//go:build linux && amd64 && !android

package main

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"

	"github.com/OpenVCP/ovc/internal/output"
)

var localName = regexp.MustCompile("^[a-z][a-z0-9-]{0,9}$")

func (c cli) fabric(ctx context.Context, args []string) error {
	path, driver, cols := "storage-pools", "dir", []string{"name", "driver", "status", "source"}
	if args[0] == "net" {
		path, driver, cols = "networks", "linux", []string{"name", "interface", "status", "mtu", "usedBy"}
	}
	if len(args) == 5 && args[2] == "create" && args[4] == "--yes" && localName.MatchString(args[3]) {
		body, err := json.Marshal(map[string]any{"name": args[3], "driver": driver, "confirm": true})
		if err != nil {
			return err
		}
		data, err := c.authenticated(ctx, path, body)
		if err != nil {
			return err
		}
		var row output.Row
		if json.Unmarshal(data, &row) != nil || row["name"] != args[3] || row["status"] != "created" {
			return errors.New("verifique estado e auditoria")
		}
		return output.Write(c.out, "table", []string{"name", "driver", "status"}, []output.Row{row})
	}
	format := "table"
	if len(args) == 5 && args[3] == "--output" {
		format = args[4]
		args = args[:3]
	}
	if len(args) != 3 || args[2] != "list" || (format != "table" && format != "json" && format != "yaml") {
		return errors.New("use list ou create NOME --yes (1–10 caracteres, início a-z, demais a-z, 0-9 ou hífen)")
	}
	return c.collection(ctx, path, format, cols)
}

func (c cli) collection(ctx context.Context, path, format string, cols []string) error {
	data, err := c.Fetch(ctx, path)
	if err != nil {
		return err
	}
	var report struct {
		Data []output.Row `json:"data"`
	}
	if json.Unmarshal(data, &report) != nil || report.Data == nil {
		return errors.New("resposta de inventário inválida")
	}
	return output.Write(c.out, format, cols, report.Data)
}
