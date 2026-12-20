//go:build linux && amd64 && !android

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"gopkg.in/yaml.v3"
	"strings"
	"testing"
)

func TestNativeCommands(t *testing.T) {
	var out bytes.Buffer
	var calls []string
	c := cli{out: &out, engine: func(_ context.Context, args ...string) error {
		calls = append(calls, strings.Join(args, " "))
		return nil
	}}
	run := func(line string) error { return c.run(context.Background(), strings.Fields(line)) }
	base := "mc create lab --disk 20G --memory 960 --image alpine --cpu 1"
	for _, line := range []string{base + " --cpu 2", base + " --node x", base + " --network x", "ct force-stop lab", "mc create lab --image ../x --cpu 1 --memory 960", "hw cpu info --output xml"} {
		if run(line) == nil {
			t.Fatal(line)
		}
	}
	if err := run("auth login --help"); err != nil {
		t.Fatal(err)
	}
	if err := run(base); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 1 || calls[0] != "machine create lab alpine 1 960 20480" {
		t.Fatal(calls)
	}
	for _, format := range []string{"table", "json", "yaml"} {
		out.Reset()
		if err := run("sys hostname get --output " + format); err != nil {
			t.Fatal(err)
		}
		var rows []map[string]any
		if format == "table" {
			if !strings.Contains(out.String(), "hostname") {
				t.Fatal(out.String())
			}
			continue
		}
		if format == "json" && !json.Valid(out.Bytes()) {
			t.Fatal(out.String())
		}
		if yaml.Unmarshal(out.Bytes(), &rows) != nil || len(rows) != 1 || rows[0]["hostname"] == nil {
			t.Fatal(out.String())
		}
	}
}
