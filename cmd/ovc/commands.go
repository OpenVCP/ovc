//go:build linux && amd64 && !android

package main

import (
	"context"
	"errors"
	"os"
	"strings"

	"github.com/OpenVCP/ovc/internal/commands/ct"
	"github.com/OpenVCP/ovc/internal/commands/hw"
	"github.com/OpenVCP/ovc/internal/commands/inventory"
	"github.com/OpenVCP/ovc/internal/commands/local"
	"github.com/OpenVCP/ovc/internal/commands/mc"
	"github.com/OpenVCP/ovc/internal/commands/ns"
	"github.com/OpenVCP/ovc/internal/commands/sys"
	"github.com/OpenVCP/ovc/internal/output"
)

const help = `OpenVCP Command Line Interface

Usage:
  ovc <namespace> [subnamespace] <action> [arguments] [flags]

Available Namespaces:
  mc       Virtual machines
  ct       Linux containers
  ns       Compute nodes
  sys      Appliance management
  hw       Hardware information
  tui      VCPUI interactive dashboard
  st       Local block devices
  net      Local network interfaces
  auth     Authentication
  task     Task management
  ev       Events
  audit    Audit logs

  ovc <namespace> --help
  ovc --version
  ovc hosts | metrics
  --output table | json | yaml  (mc list, ct list, ns list, task list, ev list, audit list, st, net, hw, uptime, hostname)

OpenVCP | 100% Brasileiro`

var topics = map[string]string{
	"machine": mc.Help, "container": ct.Help,
	"ns":  "ovc ns list [--output table|json|yaml]",
	"sys": "ovc sys version\novc sys health\novc sys preflight\novc sys uptime\novc sys hostname get",
	"st":  inventory.StorageHelp + "\novc st pool list [--output table|json|yaml]\novc st pool create NOME --yes", "net": inventory.NetworkHelp + "\novc net switch list [--output table|json|yaml]\novc net switch create NOME --yes",
	"tui":   "ovc tui [--once]",
	"hw":    "ovc hw cpu info\novc hw memory info",
	"auth":  "ovc auth login USUÁRIO\novc auth logout",
	"task":  "ovc task list [--limit 1..500] [--output table|json|yaml]\novc task statistics",
	"ev":    "ovc ev list [--limit 1..500] [--output table|json|yaml]",
	"audit": "ovc audit list [--limit 1..500] [--output table|json|yaml]",
}

func canonical(a []string) []string {
	if len(a) == 0 {
		return a
	}
	switch a[0] {
	case "mc":
		return append([]string{"machine"}, a[1:]...)
	case "ct":
		return append([]string{"container"}, a[1:]...)
	case "bk":
		return append([]string{"backup"}, a[1:]...)
	case "auth":
		if len(a) == 3 && a[1] == "login" && a[2] != "--help" || len(a) == 2 && a[1] == "logout" {
			return a[1:]
		}
	}
	if len(a) == 2 {
		switch strings.Join(a, " ") {
		case "task list":
			return []string{"tasks"}
		case "task statistics":
			return []string{"tasks", "statistics"}
		case "audit list":
			return []string{"audit"}
		case "ev list":
			return []string{"events"}
		case "sys version", "sys health", "sys preflight":
			return a[1:]
		}
	}
	return a
}

func usage(a []string) string {
	if len(a) == 0 || len(a) == 1 && (a[0] == "help" || a[0] == "--help") {
		return help
	}
	if len(a) == 1 && a[0] != "audit" && a[0] != "tui" {
		return topics[a[0]]
	}
	if len(a) >= 2 && (a[len(a)-1] == "--help" || len(a) == 2 && a[1] == "help") {
		text := topics[a[0]]
		if len(a) == 2 {
			return text
		}
		cmd := strings.Join(a[1:len(a)-1], " ")
		var lines []string
		for _, line := range strings.Split(text, "\n") {
			if strings.Contains(line+" ", " "+cmd+" ") {
				lines = append(lines, line)
			}
		}
		return strings.Join(lines, "\n")
	}
	return ""
}

func (c cli) query(ctx context.Context, args []string) error {
	if text := usage(args); text != "" {
		_, err := c.out.Write([]byte(text + "\n"))
		return err
	}
	format := "table"
	if n := len(args); n >= 3 && args[n-2] == "--output" {
		format = args[n-1]
		args = args[:n-2]
		switch format {
		case "table", "json", "yaml":
		default:
			return errors.New("formato indisponível")
		}
	}
	if len(args) > 0 && (args[0] == "st" || args[0] == "net") {
		return inventory.Query(os.DirFS("/sys"), c.out, format, args)
	}
	switch strings.Join(args, " ") {
	case "ns list":
		return ns.List(ctx, c.out, format, c)
	case "machine list":
		return local.List(ctx, c.out, format, "/var/lib/openvcp/machines", "machine", c.reader)
	case "container list":
		return local.List(ctx, c.out, format, "/var/lib/openvcp/lxc", "container", c.reader)
	case "hw cpu info", "hw memory info":
		row, cols, err := hw.Info(args[1])
		if err != nil {
			return err
		}
		return output.Write(c.out, format, cols, []output.Row{row})
	case "sys uptime", "sys hostname get":
		row, cols, err := sys.Info(strings.Join(args[1:], " "))
		if err != nil {
			return err
		}
		return output.Write(c.out, format, cols, []output.Row{row})
	}
	return errors.New("consulta indisponível")
}
