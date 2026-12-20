//go:build linux && amd64 && !android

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
	"path/filepath"
	"strings"
	"syscall"
)

func (c cli) privateDir() error {
	dir := filepath.Dir(c.session)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || info.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid()) || info.Mode().Perm()&0077 != 0 {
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
