/*
Copyright © 2026 Brian Kenkel <brian@ktb.dev>
*/
package cmd

import (
	"context"
	"os"

	"charm.land/fang/v2"
	"github.com/spf13/cobra"
)

// version and commit are set at build time with -ldflags (see the build mise
// task). When empty, fang falls back to the module's build info, so binaries
// from "go install" still report a version.
var (
	version string
	commit  string
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "sonk",
	Short: "Sync static hosts and DNS records from an OpenWrt router",
	Long: `sonk copies the static hostnames and DNS records from an OpenWrt router
to this machine and turns them into an ssh config.

Fetch the router's DHCP config with "sonk sync", then generate Host
entries for every machine in it with "sonk ssh-config".`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := fang.Execute(
		context.Background(),
		rootCmd,
		fang.WithVersion(version),
		fang.WithCommit(commit),
	)
	if err != nil {
		os.Exit(1)
	}
}
