package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/AlecAivazis/survey/v2"
	"github.com/myzkey/gh-org-settings/internal/config"
	"github.com/myzkey/gh-org-settings/internal/diff"
	"github.com/myzkey/gh-org-settings/internal/github"
	"github.com/myzkey/gh-org-settings/internal/logger"
	"github.com/spf13/cobra"
)

var autoApprove bool

var applyCmd = &cobra.Command{
	Use:   "apply",
	Short: "Apply changes to organization settings",
	Long: `Apply changes to organization settings based on the configuration file.
This command will compare the current settings with the desired state and
apply any necessary changes.`,
	RunE: runApply,
}

func init() {
	applyCmd.Flags().StringVarP(&configPath, "config", "c", "", "Path to configuration file or directory")
	applyCmd.Flags().BoolVarP(&autoApprove, "yes", "y", false, "Auto-approve changes without confirmation")
	rootCmd.AddCommand(applyCmd)
}

func runApply(cmd *cobra.Command, args []string) error {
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

	// Calculate changes
	calculator := diff.NewCalculator(client, cfg)
	plan, err := calculator.Calculate(ctx)
	if err != nil {
		return fmt.Errorf("failed to calculate changes: %w", err)
	}

	// Check if there are changes
	if !plan.HasChanges() {
		logger.Success("No changes to apply. Organization is up to date.")
		return nil
	}

	// Display plan
	printPlan(plan)

	// Confirm changes
	if !autoApprove {
		var confirm bool
		prompt := &survey.Confirm{
			Message: "Do you want to apply these changes?",
		}
		if err := survey.AskOne(prompt, &confirm); err != nil {
			return fmt.Errorf("failed to get confirmation: %w", err)
		}
		if !confirm {
			logger.Info("Apply cancelled.")
			return nil
		}
	}

	// Apply changes
	logger.Info("Applying changes...")
	if err := applyChanges(ctx, client, cfg, plan); err != nil {
		return fmt.Errorf("failed to apply changes: %w", err)
	}

	logger.Success("Successfully applied %d change(s)", len(plan.Changes))
	return nil
}

func applyChanges(ctx context.Context, client *github.Client, cfg *config.Config, plan *diff.Plan) error {
	// Group changes by category
	orgChanges := make(map[string]interface{})
	var actionsPermsChanged bool
	var actionsSelectedChanged bool
	var actionsWorkflowChanged bool

	for _, change := range plan.Changes {
		switch change.Category {
		case "profile", "member_privileges", "security":
			orgChanges[change.Key] = change.New

		case "actions":
			switch change.Key {
			case "enabled_repositories", "allowed_actions":
				actionsPermsChanged = true
			case "github_owned_allowed", "verified_allowed", "patterns_allowed":
				actionsSelectedChanged = true
			case "default_workflow_permissions", "can_approve_pull_request_reviews":
				actionsWorkflowChanged = true
			}

		case "webhooks":
			if err := applyWebhookChange(ctx, client, cfg, change); err != nil {
				return err
			}

		case "copilot":
			if cfg.Copilot != nil && cfg.Copilot.SeatManagementSetting != nil {
				if err := client.UpdateCopilot(ctx, *cfg.Copilot.SeatManagementSetting); err != nil {
					return fmt.Errorf("failed to update Copilot settings: %w", err)
				}
				logger.Success("Updated Copilot settings")
			}
		}
	}

	// Apply organization changes
	if len(orgChanges) > 0 {
		if err := client.UpdateOrg(ctx, orgChanges); err != nil {
			return fmt.Errorf("failed to update organization: %w", err)
		}
		logger.Success("Updated organization settings")
	}

	// Apply Actions permissions changes
	if actionsPermsChanged && cfg.Actions != nil {
		enabledRepos := ""
		allowedActions := ""
		if cfg.Actions.EnabledRepositories != nil {
			enabledRepos = *cfg.Actions.EnabledRepositories
		}
		if cfg.Actions.AllowedActions != nil {
			allowedActions = *cfg.Actions.AllowedActions
		}
		if err := client.UpdateActionsPermissions(ctx, enabledRepos, allowedActions); err != nil {
			return fmt.Errorf("failed to update Actions permissions: %w", err)
		}
		logger.Success("Updated Actions permissions")
	}

	// Apply Actions selected actions changes
	if actionsSelectedChanged && cfg.Actions != nil {
		githubOwned := false
		verified := false
		if cfg.Actions.GithubOwnedAllowed != nil {
			githubOwned = *cfg.Actions.GithubOwnedAllowed
		}
		if cfg.Actions.VerifiedAllowed != nil {
			verified = *cfg.Actions.VerifiedAllowed
		}
		if err := client.UpdateActionsSelectedActions(ctx, githubOwned, verified, cfg.Actions.PatternsAllowed); err != nil {
			return fmt.Errorf("failed to update Actions selected actions: %w", err)
		}
		logger.Success("Updated Actions selected actions")
	}

	// Apply Actions workflow permissions changes
	if actionsWorkflowChanged && cfg.Actions != nil {
		permission := ""
		canApprove := false
		if cfg.Actions.DefaultWorkflowPermissions != nil {
			permission = *cfg.Actions.DefaultWorkflowPermissions
		}
		if cfg.Actions.CanApprovePullRequestReviews != nil {
			canApprove = *cfg.Actions.CanApprovePullRequestReviews
		}
		if err := client.UpdateActionsWorkflowPermissions(ctx, permission, canApprove); err != nil {
			return fmt.Errorf("failed to update Actions workflow permissions: %w", err)
		}
		logger.Success("Updated Actions workflow permissions")
	}

	return nil
}

func applyWebhookChange(ctx context.Context, client *github.Client, cfg *config.Config, change diff.Change) error {
	switch change.Type {
	case diff.ChangeAdd:
		// Find webhook config by name
		for _, wh := range cfg.Webhooks {
			if wh.Name == change.Key {
				webhook := github.WebhookData{
					Active: true,
					Events: wh.Events,
					Config: github.WebhookConfigData{
						URL:         wh.URL,
						ContentType: "json",
					},
				}
				if wh.Active != nil {
					webhook.Active = *wh.Active
				}
				if wh.ContentType != nil {
					webhook.Config.ContentType = *wh.ContentType
				}
				if wh.InsecureSSL != nil && *wh.InsecureSSL {
					webhook.Config.InsecureSSL = "1"
				} else {
					webhook.Config.InsecureSSL = "0"
				}
				if wh.Secret != nil {
					webhook.Config.Secret = *wh.Secret
				}
				if err := client.CreateWebhook(ctx, webhook); err != nil {
					return fmt.Errorf("failed to create webhook %s: %w", wh.Name, err)
				}
				logger.Success("Created webhook: %s", wh.Name)
				break
			}
		}

	case diff.ChangeUpdate:
		// Find current webhook and update
		webhooks, err := client.GetWebhooks(ctx)
		if err != nil {
			return err
		}
		for _, wh := range cfg.Webhooks {
			if wh.Name == change.Key {
				for _, current := range webhooks {
					if current.Config.URL == wh.URL {
						webhook := github.WebhookData{
							Active: true,
							Events: wh.Events,
							Config: github.WebhookConfigData{
								URL:         wh.URL,
								ContentType: "json",
							},
						}
						if wh.Active != nil {
							webhook.Active = *wh.Active
						}
						if wh.ContentType != nil {
							webhook.Config.ContentType = *wh.ContentType
						}
						if err := client.UpdateWebhook(ctx, current.ID, webhook); err != nil {
							return fmt.Errorf("failed to update webhook %s: %w", wh.Name, err)
						}
						logger.Success("Updated webhook: %s", wh.Name)
						break
					}
				}
				break
			}
		}

	case diff.ChangeDelete:
		// Find and delete webhook
		webhooks, err := client.GetWebhooks(ctx)
		if err != nil {
			return err
		}
		url := change.Old.(string)
		for _, wh := range webhooks {
			if wh.Config.URL == url {
				if err := client.DeleteWebhook(ctx, wh.ID); err != nil {
					return fmt.Errorf("failed to delete webhook: %w", err)
				}
				logger.Success("Deleted webhook: %s", url)
				break
			}
		}
	}

	return nil
}
