//go:build linux && amd64 && !android

package main

import (
	"bytes"
	"context"
	"github.com/OpenVCP/ovc/internal/appliance"
	"github.com/OpenVCP/ovc/internal/commands/bk"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type transport func(*http.Request) (*http.Response, error)

func (fn transport) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }

func TestSession(t *testing.T) {
	var out bytes.Buffer
	dir := filepath.Join(t.TempDir(), "ovc")
	c := cli{out: &out, session: filepath.Join(dir, "session"), password: func() ([]byte, error) { return []byte("test input"), nil }}
	c.http = &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "127.0.0.1:8082" {
			t.Fatal(r.URL)
		}
		body := `{"data":[]}`
		switch r.URL.Path {
		case "/api/v1/auth/login":
			if r.Method != "POST" || r.Header.Get("Authorization") != "" {
				t.Fatal("invalid login")
			}
			body = `{"token":"test-only"}`
		case "/api/v1/cluster/nodes":
			if r.Header.Get("Authorization") != "Bearer test-only" {
				t.Fatal("session missing")
			}
		default:
			t.Fatal(r.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	run := func(args ...string) error { return c.run(context.Background(), args) }
	if run("nodes") == nil || run("login", "name", "password") == nil {
		t.Fatal("unexpected access")
	}
	if err := run("login", "name"); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(c.session)
	if err != nil || st.Mode().Perm() != 0600 {
		t.Fatal("session permissions")
	}
	if err := run("nodes"); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "test-only") || !strings.Contains(out.String(), "data") {
		t.Fatal("bad output")
	}
	if run("logout") != nil || run("nodes") == nil {
		t.Fatal("session survived logout")
	}
}
func TestLocalCommands(t *testing.T) {
	calls := 0
	c := cli{out: io.Discard, engine: func(_ context.Context, args ...string) error {
		calls++
		if strings.Join(args, " ") != "status machine open-01" {
			t.Fatal(args)
		}
		return nil
	}}
	for _, name := range []string{"../bad", "-bad", "a b", ";bad"} {
		if c.run(context.Background(), []string{"machine", "status", name}) == nil {
			t.Fatal(name)
		}
	}
	if c.run(context.Background(), []string{"machine", "status", "open-01"}) != nil || calls != 1 {
		t.Fatal(calls)
	}
}

func TestWorkloads(t *testing.T) {
	var got string
	c := cli{engine: func(_ context.Context, args ...string) error { got = strings.Join(args, " "); return nil }}
	for _, args := range []string{"container create demo --rootfs /var/lib/openvcp/templates/demo.rootfs", "container start demo", "container shutdown demo", "container force-stop demo --yes", "machine create demo alpine 1 960", "machine create demo alpine 1 960 16", "machine start demo", "machine pause demo", "machine resume demo", "machine shutdown demo"} {
		want := strings.TrimSuffix(args, " --yes")
		want = strings.Replace(want, " --rootfs", "", 1)
		if err := c.run(context.Background(), strings.Fields(args)); err != nil || got != want {
			t.Fatal(args, got, err)
		}
	}
	for _, args := range []string{"container force-stop ../bad", "container create demo", "container create demo --rootfs", "machine start ../bad", "machine create demo ../bad 1 960", "machine create demo a 0 960", "machine create demo a 1 40", "machine create demo a 1 512 0", "machine create demo a 1 512 ../disk", "machine pause demo extra", "machine quit demo"} {
		got = ""
		if c.run(context.Background(), strings.Fields(args)) == nil || got != "" {
			t.Fatal(args, got)
		}
	}
}

func TestApplianceCommands(t *testing.T) {
	var got string
	c := cli{engine: func(_ context.Context, args ...string) error { got = strings.Join(args, " "); return nil }}
	for short, long := range map[string]string{"mc": "machine", "ct": "container"} {
		for _, op := range []string{"start", "shutdown", "status", "create", "pause", "resume", "force-stop"} {
			if short == "ct" && (op == "pause" || op == "resume") || short == "mc" && op == "force-stop" {
				continue
			}
			args := []string{short, op, "test"}
			if short == "ct" && op == "create" {
				args = append(args, "--rootfs", "/var/lib/openvcp/templates/test.rootfs")
			}
			if short == "mc" && op == "create" {
				args = append(args, "alpine", "2", "1024", "64")
			}
			want := long + " " + strings.Join(args[1:], " ")
			if short == "ct" && op == "create" {
				want = long + " create test /var/lib/openvcp/templates/test.rootfs"
			}
			if op == "status" {
				want = "status " + long + " test"
			}
			if op == "force-stop" {
				args = append(args, "--yes")
			}
			if err := c.run(context.Background(), args); err != nil || got != want || args[0] != short {
				t.Fatalf("%v %s %v", args, got, err)
			}
		}
		if !strings.Contains(usage(canonical([]string{short, "--help"})), "ovc "+short+" create") {
			t.Fatal(short)
		}
		if c.run(context.Background(), []string{short, "start", "../bad"}) == nil {
			t.Fatal(short)
		}
	}
}

func TestApplianceIdentity(t *testing.T) {
	path := filepath.Join(t.TempDir(), "os-release")
	if appliance.Detect(path) != "" {
		t.Fatal("missing identity")
	}
	for input, want := range map[string]string{"ID=openvcp\n": "openvcp", "ID=\"openvcp\"": "openvcp", "ID=openvcp-backup": "openvcp-backup", "ID=openccp": "openccp", "ID=\"openccp\"": "openccp", "ID=openvcp-observability": "openvcp-observability", "ID=alpine": "", "ID_LIKE=openvcp": "", "ID=openvcp-test": "", "ID=openvcp\nID=openvcp-backup": "", "ID=openccp\nID=openvcp": ""} {
		if err := os.WriteFile(path, []byte(input), 0600); err != nil {
			t.Fatal(err)
		}
		if appliance.Detect(path) != want {
			t.Fatal(input)
		}
	}
}

func TestBackupScope(t *testing.T) {
	d := t.TempDir()
	var out bytes.Buffer
	if bk.Run(&out, []string{"backup", "storage"}, d) != nil || !strings.Contains(out.String(), "availableBytes") {
		t.Fatal(out.String())
	}
	for _, cmd := range []string{"mc start demo", "ct status demo", "login root", "nodes", "backup storage /tmp"} {
		if bk.Run(&out, canonical(strings.Fields(cmd)), d) == nil {
			t.Fatal(cmd)
		}
	}
}

func TestHistoryOptions(t *testing.T) {
	var out bytes.Buffer
	dir := filepath.Join(t.TempDir(), "ovc")
	c := cli{out: &out, session: filepath.Join(dir, "session")}
	if err := c.privateDir(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(c.session, []byte("test-only"), 0600); err != nil {
		t.Fatal(err)
	}
	var calls int
	var path string
	c.http = &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		calls++
		path = r.URL.RequestURI()
		if r.Method != "GET" || r.Header.Get("Authorization") != "Bearer test-only" {
			t.Fatal("missing authenticated GET")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"data":[{"id":"abc"}]}`))}, nil
	})}
	for _, line := range []string{"task list --limit 0", "ev list --limit 501", "audit list --limit 1 --limit 2", "ev list --output xml", "task list --limit", "task list --output json --output table"} {
		if c.run(context.Background(), strings.Fields(line)) == nil {
			t.Fatal(line)
		}
	}
	if calls != 0 {
		t.Fatal("invalid arguments reached Manager")
	}
	for _, tc := range []struct{ line, url, contains string }{
		{"task list --limit 1 --output table", "tasks?limit=1", "progress"},
		{"ev list --output yaml --limit 500", "events?limit=500", "id: abc"},
		{"audit list --output json", "audit", `[{"id":"abc"}]`},
		{"ev list --limit 2", "events?limit=2", `"data"`},
		{"task list", "tasks", `"data"`},
	} {
		out.Reset()
		if err := c.run(context.Background(), strings.Fields(tc.line)); err != nil || path != "/api/v1/"+tc.url || !strings.Contains(out.String(), tc.contains) {
			t.Fatal(tc.line, err, path, out.String())
		}
	}
}
