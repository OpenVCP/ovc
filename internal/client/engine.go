package client

import (
	"context"
	"errors"
	"io"
	"os/exec"
	"strings"
)

const binary = "/usr/libexec/openvcp/openvcp-engine"

type Local struct{ Out, Err io.Writer }

func (e Local) Execute(ctx context.Context, args ...string) error {
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Stdout = e.Out
	cmd.Stderr = e.Err
	if err := cmd.Run(); err != nil {
		return errors.New("engine operation failed")
	}
	return nil
}

func (e Local) Status(ctx context.Context, kind, name string) (string, error) {
	data, err := exec.CommandContext(ctx, binary, "status", kind, name).Output()
	if err != nil {
		return "", err
	}
	state := strings.TrimSpace(string(data))
	if state == "" || strings.ContainsAny(state, " \n\t\r") {
		return "", errors.New("invalid Engine response")
	}
	return state, nil
}
