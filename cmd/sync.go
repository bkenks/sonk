/*
Copyright © 2026 Brian Kenkel <brian@ktb.dev>
*/
package cmd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"

	l "charm.land/log/v2"
	"github.com/bkenks/sonk/internal/config"
	"github.com/bkenks/sonk/internal/file"
	"github.com/bkenks/sonk/internal/router"
	"github.com/bkenks/sonk/internal/uci"
	"github.com/spf13/cobra"
)

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Copy the router's static hosts and DNS records to this machine",
	Long: `Copy the router's DHCP config to this machine over ssh.

On OpenWrt, /etc/config/dhcp holds the static leases ("host"), the local
DNS records ("domain") and the CNAMEs ("cname"). sonk reads it with
"ssh <host> cat", prints a diff against the local copy, and replaces the
local copy only when the contents changed.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runSync(cmd)
	},
}

func init() {
	rootCmd.AddCommand(syncCmd)
	syncCmd.Flags().String("host", "", "ssh destination of the router")
	syncCmd.Flags().String("remote-file", "", "file to read on the router")
	syncCmd.Flags().StringP("output", "o", "", "local file to write")
}

func runSync(cmd *cobra.Command) error {
	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	host := flagOr(cmd, "host", cfg.Host)
	remote := flagOr(cmd, "remote-file", cfg.RemoteFile)
	dest := flagOr(cmd, "output", cfg.DHCPFile)
	if host == "" {
		return errors.New("no router host: set \"host\" in the config file or pass --host")
	}

	data, err := router.Fetch(ctx, host, remote)
	if err != nil {
		return err
	}

	// Guard against replacing a good local copy with an empty or truncated
	// fetch.
	sections, err := uci.Parse(data)
	if err != nil {
		return fmt.Errorf("parse %s:%s: %w", host, remote, err)
	}
	if len(sections) == 0 {
		return fmt.Errorf("no UCI config sections in %s:%s; keeping %s", host, remote, dest)
	}
	counts := []any{
		"hosts", uci.Count(sections, "host"),
		"domains", uci.Count(sections, "domain"),
		"cnames", uci.Count(sections, "cname"),
	}

	old, err := os.ReadFile(dest)
	switch {
	case err == nil && bytes.Equal(old, data):
		l.Info("up to date", append([]any{"file", dest}, counts...)...)
		return nil
	case err == nil:
		printDiff(ctx, cmd.OutOrStdout(), dest, data)
	case !errors.Is(err, os.ErrNotExist):
		return err
	}

	if err := file.WriteAtomic(dest, data, 0o600); err != nil {
		return err
	}
	l.Info("synced", append([]any{"from", host + ":" + remote, "file", dest}, counts...)...)
	return nil
}

// printDiff writes a unified diff between the file at path and updated to w.
// It is best effort: without a diff binary nothing is printed.
func printDiff(ctx context.Context, w io.Writer, path string, updated []byte) {
	diff := exec.CommandContext(ctx, "diff", "-u", "--label", path, "--label", path+" (router)", path, "-")
	diff.Stdin = bytes.NewReader(updated)
	diff.Stdout = w
	_ = diff.Run() // exits 1 when the files differ
}
