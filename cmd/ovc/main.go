//go:build linux && amd64 && !android

// Command ovc is internal to OpenVCP and OpenVCP Backup.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/term"
)

var version = "2.0.0-dev"

const mcHelp = `Máquinas locais
  ovc mc create NOME IMAGEM VCPUS MEMORIA_MIB [DISCO_MIB]
  ovc mc start NOME       (primeiro plano)
  ovc mc status NOME
  ovc mc pause NOME
  ovc mc resume NOME
  ovc mc shutdown NOME    (solicitação ACPI)`

const ctHelp = `Contêineres locais
  ovc ct create NOME      (rootfs previamente preparado)
  ovc ct start NOME
  ovc ct status NOME
  ovc ct shutdown NOME
  ovc ct force-stop NOME  (interrupção imediata)`

const help = `OpenVCP — terminal interno do appliance
  ovc version
  ovc health
  ovc preflight
  ovc metrics

` + mcHelp + `

` + ctHelp + `

Manager local
  ovc login USUÁRIO
  ovc logout
  ovc nodes | hosts | tasks | events | audit
  ovc tasks statistics`

func canonical(args []string) []string {
	if len(args) == 0 {
		return args
	}
	switch args[0] {
	case "mc":
		return append([]string{"machine"}, args[1:]...)
	case "ct":
		return append([]string{"container"}, args[1:]...)
	}
	return args
}

func usage(args []string) string {
	if len(args) == 0 || len(args) == 1 && (args[0] == "help" || args[0] == "--help") {
		return help
	}
	if len(args) == 1 || len(args) == 2 && (args[1] == "help" || args[1] == "--help") {
		switch args[0] {
		case "machine":
			return mcHelp
		case "container":
			return ctHelp
		}
	}
	return ""
}

func appliance(path string) string {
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

func backup(out io.Writer, args []string, store string) error {
	if len(args) == 0 || len(args) == 1 && (args[0] == "help" || args[0] == "--help" || args[0] == "backup") || len(args) == 2 && args[0] == "backup" && (args[1] == "help" || args[1] == "--help") {
		fmt.Fprintln(out, "OpenVCP Backup — terminal interno do appliance\n  ovc version\n  ovc backup storage")
		return nil
	}
	if len(args) != 2 || args[0] != "backup" || args[1] != "storage" {
		return errors.New("comando indisponível no OpenVCP Backup")
	}
	var fs syscall.Statfs_t
	if err := syscall.Statfs(store, &fs); err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(map[string]any{"path": store, "availableBytes": fs.Bavail * uint64(fs.Bsize), "totalBytes": fs.Blocks * uint64(fs.Bsize)})
}

var routes = map[string]string{
	"nodes": "cluster/nodes", "hosts": "hosts", "tasks": "tasks", "tasks statistics": "tasks/statistics", "events": "events", "audit": "audit",
}
var namePattern = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9_-]{0,62}$")

type cli struct {
	http     *http.Client
	out      io.Writer
	session  string
	password func() ([]byte, error)
	engine   func(context.Context, ...string) error
}

func main() {
	args := canonical(os.Args[1:])
	id := appliance("/etc/os-release")
	if id == "" {
		fmt.Fprintln(os.Stderr, "ovc: execute dentro do appliance OpenVCP ou OpenVCP Backup")
		os.Exit(1)
	}
	if len(args) == 1 && (args[0] == "version" || args[0] == "--version") {
		fmt.Println(id, version)
		return
	}
	if id == "openvcp-backup" {
		if err := backup(os.Stdout, args, "/var/lib/openvcp-backup"); err != nil {
			fmt.Fprintln(os.Stderr, "ovc:", err)
			os.Exit(1)
		}
		return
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
		engine: func(ctx context.Context, args ...string) error {
			cmd := exec.CommandContext(ctx, "/usr/libexec/openvcp/openvcp-engine", args...)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			if err := cmd.Run(); err != nil {
				return errors.New("engine operation failed")
			}
			return nil
		},
	}
	ctx := context.Background()
	if !(len(args) == 3 && args[0] == "machine" && args[1] == "start") {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 60*time.Second)
		defer cancel()
	}
	if err := app.run(ctx, args); err != nil {
		fmt.Fprintln(os.Stderr, "ovc:", err)
		os.Exit(1)
	}
}

func (c cli) run(ctx context.Context, args []string) error {
	args = canonical(args)
	if text := usage(args); text != "" {
		fmt.Fprintln(c.out, text)
		return nil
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
			if err := os.Remove(c.session); err != nil && !os.IsNotExist(err) {
				return err
			}
			return nil
		}
	}
	if len(args) >= 3 && args[0] == "machine" && namePattern.MatchString(args[2]) {
		if (len(args) == 6 || len(args) == 7) && args[1] == "create" && namePattern.MatchString(args[3]) {
			if len(args) == 7 {
				size, err := strconv.ParseUint(args[6], 10, 32)
				if err != nil || size < 16 || size > 1048576 {
					return errors.New("expected 16–1048576 MiB for the data disk")
				}
			}
			cpu, errCPU := strconv.ParseUint(args[4], 10, 16)
			mem, errMem := strconv.ParseUint(args[5], 10, 16)
			if errCPU != nil || errMem != nil || cpu < 1 || cpu > 16 || mem < 256 || mem > 32768 {
				return errors.New("expected 1–16 vCPUs and 256–32768 MiB")
			}
			return c.engine(ctx, args...)
		}
		if len(args) == 3 {
			switch args[1] {
			case "start", "pause", "resume", "shutdown":
				return c.engine(ctx, args...)
			}
		}
	}
	if len(args) == 3 && args[0] == "container" && namePattern.MatchString(args[2]) {
		switch args[1] {
		case "create", "start", "shutdown", "force-stop":
			return c.engine(ctx, args...)
		}
	}
	if len(args) == 3 && args[1] == "status" && namePattern.MatchString(args[2]) {
		switch args[0] {
		case "machine", "container":
			return c.engine(ctx, "status", args[0], args[2])
		}
	}
	if len(args) == 2 && args[0] == "login" && strings.TrimSpace(args[1]) != "" {
		return c.login(ctx, args[1])
	}
	path, ok := routes[strings.Join(args, " ")]
	if !ok {
		return errors.New("invalid command; use ovc help")
	}
	if err := c.privateDir(); err != nil {
		return err
	}
	info, err := os.Lstat(c.session)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
		return errors.New("run ovc login USER first")
	}
	token, err := os.ReadFile(c.session)
	if err != nil {
		return err
	}
	data, err := c.request(ctx, "/api/v1/"+path, string(token), nil)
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

func (c cli) privateDir() error {
	dir := filepath.Dir(c.session)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return errors.New("private session directory required")
	}
	return nil
}

func (c cli) login(ctx context.Context, user string) error {
	if err := c.privateDir(); err != nil {
		return err
	}
	secret, err := c.password()
	if err != nil {
		return errors.New("login requires a terminal")
	}
	defer clear(secret)
	body, err := json.Marshal(map[string]string{"username": user, "password": string(secret)})
	if err != nil {
		return err
	}
	defer clear(body)
	data, err := c.request(ctx, "/api/v1/auth/login", "", body)
	if err != nil {
		return err
	}
	var session struct{ Token string }
	if json.Unmarshal(data, &session) != nil || session.Token == "" || strings.ContainsAny(session.Token, " \r\n\t") {
		return errors.New("invalid login response")
	}
	tmp, err := os.CreateTemp(filepath.Dir(c.session), ".login-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.WriteString(session.Token)
	if err = errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), c.session)
}

func (c cli) request(ctx context.Context, path, token string, body []byte) ([]byte, error) {
	method := http.MethodGet
	if body != nil {
		method = http.MethodPost
	}
	req, err := http.NewRequestWithContext(ctx, method, "http://127.0.0.1:8082"+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, errors.New("local Manager unavailable")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Manager returned HTTP %d", resp.StatusCode)
	}
	const max = 8 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, max+1))
	if err != nil || len(data) > max {
		return nil, errors.New("invalid Manager response")
	}
	return data, nil
}
