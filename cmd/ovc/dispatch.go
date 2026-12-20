//go:build linux && amd64 && !android

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/OpenVCP/ovc/internal/client"
	"github.com/OpenVCP/ovc/internal/commands/ct"
	"github.com/OpenVCP/ovc/internal/commands/history"
	"github.com/OpenVCP/ovc/internal/commands/local"
	"github.com/OpenVCP/ovc/internal/commands/mc"
	"io"
	"net/http"
	"os"
	"strings"
	"syscall"
)

var routes = map[string]string{
	"nodes": "cluster/nodes", "hosts": "hosts", "tasks": "tasks", "tasks statistics": "tasks/statistics", "events": "events", "audit": "audit",
}

type cli struct {
	http     *http.Client
	out      io.Writer
	session  string
	password func() ([]byte, error)
	engine   client.EngineFunc
	reader   local.Reader
}

func (c cli) run(ctx context.Context, args []string) error {
	args = canonical(args)
	if len(args) > 0 && args[0] == "backup" {
		return errors.New("disponível no OpenVCP Backup")
	}
	if text := usage(args); text != "" {
		fmt.Fprintln(c.out, text)
		return nil
	}
	if len(args) > 0 && args[0] == "tui" {
		return c.tui(ctx, args, false)
	}
	if len(args) > 1 && ((args[0] == "st" && args[1] == "pool") || (args[0] == "net" && args[1] == "switch")) {
		return c.fabric(ctx, args)
	}
	if len(args) > 0 && (args[0] == "st" || args[0] == "net" || args[0] == "hw" || args[0] == "sys" || args[0] == "ns" || len(args) > 1 && args[1] == "list" && (args[0] == "machine" || args[0] == "container")) {
		return c.query(ctx, args)
	}
	if len(args) >= 3 && args[1] == "list" {
		switch args[0] {
		case "task", "ev", "audit":
			return history.List(ctx, c.out, c, map[string]string{"task": "tasks", "ev": "events", "audit": "audit"}[args[0]], args[2:])
		}
	}
	if len(args) == 1 {
		switch args[0] {
		case "version", "--version":
			fmt.Fprintln(c.out, "Openvcp", version)
			return nil
		case "preflight", "metrics":
			return c.engine(ctx, args[0])
		case "health":
			for _, probe := range []string{"live", "ready"} {
				b, err := c.request(ctx, "/health/"+probe, "", nil)
				if err != nil {
					return err
				}
				fmt.Fprintln(c.out, probe, strings.TrimSpace(string(b)))
			}
			return nil
		case "logout":
			if err := c.privateDir(); err != nil {
				return err
			}
			if err := os.Remove(c.session); err != nil && !os.IsNotExist(err) {
				return err
			}
			return nil
		}
	}

	if len(args) > 0 && (args[0] == "machine" || args[0] == "container") {
		if args[0] == "machine" {
			return mc.Run(ctx, c.engine, args[1:])
		}
		return ct.Run(ctx, c.engine, args[1:])
	}
	if len(args) == 2 && args[0] == "login" && strings.TrimSpace(args[1]) != "" {
		return c.login(ctx, args[1])
	}
	path, ok := routes[strings.Join(args, " ")]
	if !ok {
		return errors.New("invalid command; use ovc help")
	}
	data, err := c.Fetch(ctx, path)
	if err != nil {
		return err
	}
	var pretty bytes.Buffer
	if err := json.Indent(&pretty, data, "", "  "); err != nil {
		return errors.New("invalid inventory response")
	}
	fmt.Fprintln(c.out, pretty.String())
	return nil
}

func (c cli) Fetch(ctx context.Context, path string) ([]byte, error) {
	return c.authenticated(ctx, path, nil)
}
func (c cli) authenticated(ctx context.Context, path string, body []byte) ([]byte, error) {
	if err := c.privateDir(); err != nil {
		return nil, err
	}
	info, err := os.Lstat(c.session)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0600 || info.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid()) {
		return nil, errors.New("run ovc login USER first")
	}
	token, err := os.ReadFile(c.session)
	if err != nil {
		return nil, err
	}
	return c.request(ctx, "/api/v1/"+path, string(token), body)
}
