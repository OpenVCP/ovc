//go:build linux && amd64 && !android

package main

import (
	"context"
	"fmt"
	"github.com/OpenVCP/ovc/internal/appliance"
	"github.com/OpenVCP/ovc/internal/client"
	"github.com/OpenVCP/ovc/internal/commands/bk"
	"golang.org/x/term"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

var version = "2.0.0-dev"

func main() {
	args := canonical(os.Args[1:])
	id := appliance.Detect("/etc/os-release")
	if id == "" {
		fmt.Fprintln(os.Stderr, "ovc: execute dentro do appliance OpenVCP, OpenCCP, OpenVCP Backup ou OpenVCP Observability")
		os.Exit(1)
	}
	if len(args) == 1 && (args[0] == "version" || args[0] == "--version") {
		fmt.Println(id, version)
		return
	}
	if len(args) > 0 && (args[0] == "hw" || args[0] == "sys" && len(args) > 1 && (args[1] == "hostname" || args[1] == "uptime")) {
		if err := (cli{out: os.Stdout}).query(context.Background(), args); err != nil {
			fmt.Fprintln(os.Stderr, "ovc:", err)
			os.Exit(1)
		}
		return
	}
	if id == "openvcp-backup" {
		if len(args) > 0 && args[0] == "tui" {
			if err := (cli{out: os.Stdout}).tui(context.Background(), args, true); err != nil {
				fmt.Fprintln(os.Stderr, "ovc:", err)
				os.Exit(1)
			}
			return
		}
		if len(args) > 0 && args[0] == "sys" && (len(args) == 1 || len(args) == 2 && (args[1] == "--help" || args[1] == "help")) {
			fmt.Println("ovc sys version\novc sys uptime\novc sys hostname get")
			return
		}
		if err := bk.Run(os.Stdout, args, "/var/lib/openvcp-backup"); err != nil {
			fmt.Fprintln(os.Stderr, "ovc:", err)
			os.Exit(1)
		}
		return
	}
	if id == "openccp" || id == "openvcp-observability" {
		if len(args) == 0 || args[0] == "help" || args[0] == "--help" {
			fmt.Println(appliance.Banner(id))
			return
		}
		fmt.Fprintln(os.Stderr, "ovc:", appliance.Surface(id, args))
		os.Exit(1)
	}
	if text := usage(args); text != "" {
		fmt.Println(text)
		return
	}
	home, err := os.UserConfigDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "ovc: no private configuration directory")
		os.Exit(1)
	}
	app := cli{
		// Never send credentials through environment proxies or HTTP redirects.
		http: &http.Client{Transport: &http.Transport{}, Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		out:  os.Stdout, session: filepath.Join(home, "ovc", "session"),
		password: func() ([]byte, error) {
			fmt.Fprint(os.Stderr, "Password: ")
			defer fmt.Fprintln(os.Stderr)
			return term.ReadPassword(int(os.Stdin.Fd()))
		},
		engine: client.Local{Out: os.Stdout, Err: os.Stderr}.Execute,
		reader: client.Local{},
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if args[0] != "tui" && !(len(args) == 3 && args[0] == "machine" && args[1] == "start") {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 60*time.Second)
		defer cancel()
	}
	if err := app.run(ctx, args); err != nil {
		fmt.Fprintln(os.Stderr, "ovc:", err)
		os.Exit(1)
	}
}
