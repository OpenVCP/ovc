//go:build linux && amd64 && !android

package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalDrivers(t *testing.T) {
	var out bytes.Buffer
	c := cli{out: &out, session: filepath.Join(t.TempDir(), "config", "session")}
	if err := c.privateDir(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(c.session, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	calls := 0
	c.http = &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Header.Get("Authorization") != "Bearer fixture" {
			t.Fatal("no session")
		}
		body := `{"data":[]}`
		if r.Method == "POST" {
			b, _ := io.ReadAll(r.Body)
			if !bytes.Contains(b, []byte(`"confirm":true`)) || r.URL.Path != "/api/v1/networks" {
				t.Fatal(string(b))
			}
			body = `{"name":"lab","status":"created","driver":"linux"}`
		} else if r.URL.Path != "/api/v1/storage-pools" {
			t.Fatal(r.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	for _, cmd := range []string{"net switch create lab", "st pool create ../vda --yes", "net switch create eth0 --yes --force", "st pool list --output invalid"} {
		if c.run(context.Background(), strings.Fields(cmd)) == nil {
			t.Fatal(cmd)
		}
	}
	if calls != 0 {
		t.Fatal("invalid command sent")
	}
	for _, cmd := range []string{"net switch create lab --yes", "st pool list --output json"} {
		if err := c.run(context.Background(), strings.Fields(cmd)); err != nil {
			t.Fatal(err)
		}
	}
	if calls != 2 || !strings.Contains(out.String(), "created") {
		t.Fatal(out.String())
	}
}
func TestVCPUI(t *testing.T) {
	for _, backup := range []bool{true, false} {
		var out bytes.Buffer
		c := cli{out: &out}
		if err := c.dashboard(context.Background(), strings.NewReader("r\nq\n"), backup, false, false); err != nil {
			t.Fatal(err)
		}
		if strings.Count(out.String(), "VCPUI") != 2 || strings.Contains(out.String(), "Switches") == backup || strings.Contains(out.String(), "\033") {
			t.Fatal(out.String())
		}
	}
}
