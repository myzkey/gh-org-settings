package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/fatih/color"
	"github.com/myzkey/gh-org-settings/internal/config"
	"github.com/myzkey/gh-org-settings/internal/diff"
	"github.com/myzkey/gh-org-settings/internal/github"
	"github.com/myzkey/gh-org-settings/internal/logger"
	"github.com/spf13/cobra"
)

var (
	configPath  string
	showCurrent bool
)

var planCmd = &cobra.Command{
	Use:   "plan",
	Short: "Preview changes to organization settings",
	Long: `Preview changes that would be made to the organization settings.
This command compares the current organization settings with the desired
state defined in the configuration file and shows the differences.`,
	RunE: runPlan,
}

func init() {
	planCmd.Flags().StringVarP(&configPath, "config", "c", "", "Path to configuration file or directory")
	planCmd.Flags().BoolVar(&showCurrent, "show-current", false, "Show current settings")
	rootCmd.AddCommand(planCmd)
}

func runPlan(cmd *cobra.Command, args []string) error {
	// Validate org flag
	if orgName == "" {
		return fmt.Errorf("organization name is required (use --org flag)")
	}

	// Setup context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		logger.Warn("Received interrupt signal, cancelling...")
		cancel()
	}()

	// Find and load configuration
	var cfgPath string
	var err error
	if configPath != "" {
		cfgPath = configPath
	} else {
		cfgPath, err = config.FindConfig()
		if err != nil {
			return fmt.Errorf("configuration not found: %w", err)
		}
	}

	logger.Info("Loading configuration from: %s", cfgPath)
	cfg, err := config.LoadConfig(cfgPath)
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	// Create GitHub client
	client := github.NewClient(orgName)

	// Show current settings if requested
	if showCurrent {
		org, err := client.GetOrg(ctx)
		if err != nil {
			return fmt.Errorf("failed to get organization: %w", err)
		}
		logger.Info("Current organization settings:")
		printOrgSettings(org)
		logger.Println("")
	}

	// Calculate changes
	calculator := diff.NewCalculator(client, cfg)
	plan, err := calculator.Calculate(ctx)
	if err != nil {
		return fmt.Errorf("failed to calculate changes: %w", err)
	}

	// Display plan
	printPlan(plan)

	return nil
}

func printOrgSettings(org *github.OrgData) {
	logger.Info("  Name: %s", derefString(org.Name))
	logger.Info("  Description: %s", derefString(org.Description))
	logger.Info("  Email: %s", derefString(org.Email))
	logger.Info("  Blog: %s", derefString(org.Blog))
	logger.Info("  Default Repository Permission: %s", org.DefaultRepositoryPermission)
	logger.Info("  Members Can Create Repositories: %t", org.MembersCanCreateRepositories)
	logger.Info("  Two Factor Requirement: %t", org.TwoFactorRequirementEnabled)
}

func printPlan(plan *diff.Plan) {
	if !plan.HasChanges() {
		logger.Success("No changes detected. Organization is up to date.")
		return
	}

	logger.Info("Planned changes:")
	logger.Println("")

	addColor := color.New(color.FgGreen)
	updateColor := color.New(color.FgYellow)
	deleteColor := color.New(color.FgRed)

	for _, change := range plan.Changes {
		var prefix string
		var c *color.Color

		switch change.Type {
		case diff.ChangeAdd:
			prefix = "+"
			c = addColor
		case diff.ChangeUpdate:
			prefix = "~"
			c = updateColor
		case diff.ChangeDelete:
			prefix = "-"
			c = deleteColor
		}

		c.Printf("  %s [%s] %s\n", prefix, change.Category, change.Key)
		if change.Old != nil {
			logger.Print("      old: %v\n", change.Old)
		}
		if change.New != nil {
			logger.Print("      new: %v\n", change.New)
		}
	}

	logger.Println("")
	logger.Info("Plan: %d change(s)", len(plan.Changes))
}

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
