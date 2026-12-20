//go:build linux && amd64 && !android

package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/OpenVCP/ovc/internal/commands/bk"
	"golang.org/x/term"
)

func (c cli) tui(ctx context.Context, args []string, backup bool) error {
	if len(args) == 2 && args[1] == "--help" {
		fmt.Fprintln(c.out, topics["tui"])
		return nil
	}
	if len(args) > 2 || len(args) == 2 && args[1] != "--once" {
		return errors.New(topics["tui"])
	}
	once := len(args) == 2
	if !once && !term.IsTerminal(int(os.Stdin.Fd())) {
		return errors.New("use ovc tui --once fora do terminal")
	}
	_, plain := os.LookupEnv("NO_COLOR")
	return c.dashboard(ctx, os.Stdin, backup, once, !plain && term.IsTerminal(int(os.Stdout.Fd())) && os.Getenv("TERM") != "dumb")
}

func (c cli) dashboard(ctx context.Context, in io.Reader, backup, once, color bool) error {
	title := "OpenVCP"
	pages := []string{"Sistema", "Discos", "Interfaces", "Nós", "Pools", "Switches", "Proteção"}
	if backup {
		title += " Backup"
		pages = []string{"Sistema", "Datastore"}
	}
	scanner := bufio.NewScanner(in)
	page := 0
	for {
		var body strings.Builder
		view := c
		view.out = &body
		if color {
			fmt.Fprint(c.out, "\033[2J\033[H\033[38;2;195;166;241m")
		}
		fmt.Fprintf(c.out, "VCPUI  |  %s  /  %s\n", title, pages[page])
		if color {
			fmt.Fprint(c.out, "\033[0m")
		}
		for i, label := range pages {
			fmt.Fprintf(c.out, "[%d] %s  ", i+1, label)
		}
		fmt.Fprintln(c.out)
		var err error
		switch pages[page] {
		case "Sistema":
			for _, cmd := range []string{"sys hostname get", "sys uptime", "hw cpu info", "hw memory info"} {
				if err = view.query(ctx, strings.Fields(cmd)); err != nil {
					break
				}
			}
		case "Datastore":
			err = bk.Run(view.out, []string{"backup", "storage"}, "/var/lib/openvcp-backup")
		case "Discos":
			err = view.query(ctx, strings.Fields("st disk list"))
		case "Interfaces":
			err = view.query(ctx, strings.Fields("net interface list"))
		case "Nós":
			err = view.query(ctx, strings.Fields("ns list"))
		case "Pools":
			err = view.fabric(ctx, strings.Fields("st pool list"))
		case "Switches":
			err = view.fabric(ctx, strings.Fields("net switch list"))
		case "Proteção":
			err = view.collection(ctx, "disks", "table", []string{"name", "protected", "protectionReason"})
		}
		if err != nil {
			if once {
				return err
			}
			fmt.Fprintln(c.out, "Consulta indisponível. Confira o serviço e a sessão ADMIN.")
		} else {
			fmt.Fprint(c.out, body.String())
		}
		if once {
			return nil
		}
		fmt.Fprint(c.out, "[r] Atualizar  [q] Sair  ·  Enter para confirmar > ")
		input := make(chan string, 1)
		go func() {
			if scanner.Scan() {
				input <- strings.TrimSpace(scanner.Text())
			} else {
				input <- "q"
			}
		}()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(120 * time.Second):
			return nil
		case key := <-input:
			if key == "q" {
				return scanner.Err()
			}
			if len(key) == 1 && key[0] >= '1' && int(key[0]-'1') < len(pages) {
				page = int(key[0] - '1')
			}
		}
	}
}
