/*
Copyright © 2026 Brian Kenkel <brian@ktb.dev>
*/
package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	l "charm.land/log/v2"
	"github.com/bkenks/sonk/internal/config"
	"github.com/bkenks/sonk/internal/file"
	"github.com/bkenks/sonk/internal/sshconfig"
	"github.com/bkenks/sonk/internal/uci"
	"github.com/spf13/cobra"
)

var sshConfigCmd = &cobra.Command{
	Use:   "ssh-config",
	Short: "Generate an ssh config from the synced router file",
	Long: `Generate an ssh config fragment from the file written by "sonk sync".

Every static lease and DNS record becomes a Host block that matches both
the short name and the FQDN and connects to the FQDN. CNAMEs are added as
extra aliases on the block they point at.

Use the result by adding an Include line near the top of ~/.ssh/config.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runSSHConfig(cmd)
	},
}

func init() {
	rootCmd.AddCommand(sshConfigCmd)
	sshConfigCmd.Flags().StringP("input", "i", "", "synced router file to read")
	sshConfigCmd.Flags().StringP("output", "o", "", "ssh config file to write")
}

func runSSHConfig(cmd *cobra.Command) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	src := flagOr(cmd, "input", cfg.DHCPFile)
	dest := flagOr(cmd, "output", cfg.SSHConfigFile)

	data, err := os.ReadFile(src)
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("no synced router file at %s: run \"sonk sync\" first", src)
	}
	if err != nil {
		return err
	}
	sections, err := uci.Parse(data)
	if err != nil {
		return fmt.Errorf("parse %s: %w", src, err)
	}

	source := src
	if abs, err := filepath.Abs(src); err == nil {
		source = abs
	}
	out, hosts := sshconfig.Generate(sections, source)

	if err := file.WriteAtomic(dest, out, 0o600); err != nil {
		return err
	}
	l.Info("wrote ssh config", "file", dest, "hosts", hosts)
	return nil
}
