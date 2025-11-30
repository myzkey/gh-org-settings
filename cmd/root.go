package cmd

import (
	"os"

	"github.com/myzkey/gh-org-settings/internal/logger"
	"github.com/spf13/cobra"
)

var (
	verbose bool
	quiet   bool
	orgName string
)

var rootCmd = &cobra.Command{
	Use:   "gh-oset",
	Short: "Manage GitHub organization settings as code",
	Long: `gh-oset is a GitHub CLI extension that manages organization settings
using Infrastructure-as-Code approach (YAML configuration files).

Similar to Terraform, it provides 'plan' and 'apply' commands to preview
and apply changes to your organization settings.`,
	SilenceUsage:  true,
	SilenceErrors: true,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		if verbose {
			logger.SetLevel(logger.LevelVerbose)
		} else if quiet {
			logger.SetLevel(logger.LevelQuiet)
		}
	},
}

// Execute runs the root command
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		logger.Error("%v", err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose output")
	rootCmd.PersistentFlags().BoolVarP(&quiet, "quiet", "q", false, "Only show errors")
	rootCmd.PersistentFlags().StringVarP(&orgName, "org", "o", "", "Target organization (required)")
}
