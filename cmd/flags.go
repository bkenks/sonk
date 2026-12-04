/*
Copyright © 2026 Brian Kenkel <brian@ktb.dev>
*/
package cmd

import "github.com/spf13/cobra"

// flagOr returns the string flag name when it was given on the command line,
// and fallback (the config file value) otherwise.
func flagOr(cmd *cobra.Command, name, fallback string) string {
	if cmd.Flags().Changed(name) {
		if v, err := cmd.Flags().GetString(name); err == nil {
			return v
		}
	}
	return fallback
}
