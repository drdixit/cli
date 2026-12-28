package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	version   = "dev"
	commit    = "none"
	buildDate = "unknown"
)

var rootCmd = &cobra.Command{
	Use:   "orchcli",
	Short: "OrchCLI - KubeOrch Developer CLI",
	Long: `OrchCLI is a developer tool for the KubeOrch platform.

It helps developers:
- Clone and setup UI/Core repositories for development  
- Run UI with hot reload and Core directly on the host
- Handle fork-based contributions for external developers
- Quick production environment setup with pinned images`,
	Version:           fmt.Sprintf("%s (commit: %s, built: %s)", version, commit, buildDate),
	PersistentPreRunE: silenceUsageForValidCommand,
}

// silenceUsageForValidCommand keeps the usage text for commands that were typed
// incorrectly. Cobra has checked the flags and arguments by now, but it checks
// required flags only after this hook.
func silenceUsageForValidCommand(cmd *cobra.Command, _ []string) error {
	if err := cmd.ValidateRequiredFlags(); err != nil {
		return err
	}
	cmd.SilenceUsage = true
	return nil
}

func Execute() {
	cmd, err := rootCmd.ExecuteC()
	if err != nil {
		// Cobra has already printed the error, unless the command silences it.
		if cmd.SilenceErrors {
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(1)
	}
}

func init() {
	rootCmd.SetVersionTemplate(`OrchCLI {{.Version}}
{{printf "License: Apache-2.0"}}
{{printf "Repository: https://github.com/KubeOrch/cli"}}
`)

	rootCmd.CompletionOptions.DisableDefaultCmd = true
}
