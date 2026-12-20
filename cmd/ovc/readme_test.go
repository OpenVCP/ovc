//go:build linux && amd64 && !android

package main

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Execute the documented session in order without contacting a live Manager.
func TestReadmeManagerSession(t *testing.T) {
	doc, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	_, section, found := strings.Cut(string(doc), "## Manager e histórico")
	if !found {
		t.Fatal("missing Manager example")
	}
	_, section, _ = strings.Cut(section, "```sh\n")
	script, _, ok := strings.Cut(section, "\n```")
	if !ok {
		t.Fatal("missing shell block")
	}
	var requests []string
	c := cli{out: io.Discard, session: filepath.Join(t.TempDir(), "ovc", "session"), password: func() ([]byte, error) { return []byte("fixture"), nil }}
	c.http = &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		requests = append(requests, strings.TrimPrefix(r.URL.RequestURI(), "/api/v1/"))
		body := `{"data":[]}`
		if r.URL.Path == "/api/v1/auth/login" {
			body = `{"token":"test-only"}`
		} else if r.Header.Get("Authorization") != "Bearer test-only" {
			t.Fatal("missing session")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	for _, line := range strings.Split(script, "\n") {
		args := strings.Fields(line)
		if len(args) < 2 || args[0] != "ovc" {
			t.Fatal(line)
		}
		if err := c.run(context.Background(), args[1:]); err != nil {
			t.Fatal(line, err)
		}
	}
	if strings.Join(requests, " ") != "auth/login cluster/nodes hosts tasks?limit=10 tasks/statistics events?limit=25 audit?limit=50" {
		t.Fatal(requests)
	}
	if _, err := os.Stat(c.session); !os.IsNotExist(err) {
		t.Fatal("expected local logout")
	}
}
