// Package router reads files from the router over ssh.
package router

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// Fetch returns the contents of path on host. It shells out to ssh so the
// user's ssh config (host aliases, keys, agent) applies, and reads the file
// with cat because the router's dropbear has no sftp-server or rsync.
func Fetch(ctx context.Context, host, path string) ([]byte, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "ssh",
		"-o", "BatchMode=yes",
		"-o", "ConnectTimeout=10",
		"--", host, "cat "+quote(path),
	)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("fetch %s:%s: %w: %s", host, path, err, strings.TrimSpace(stderr.String()))
	}
	return stdout.Bytes(), nil
}

// quote wraps s in single quotes for the remote shell.
func quote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
