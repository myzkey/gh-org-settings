package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/myzkey/gh-org-settings/internal/config"
	"github.com/myzkey/gh-org-settings/internal/github"
	"github.com/myzkey/gh-org-settings/internal/logger"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var (
	exportToFile bool
	exportToDir  bool
	exportPath   string
)

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export current organization settings to YAML",
	Long: `Export the current organization settings to a YAML configuration file.
This is useful for creating an initial configuration file or for backup purposes.`,
	RunE: runExport,
}

func init() {
	exportCmd.Flags().BoolVarP(&exportToFile, "file", "f", false, "Export to a single file")
	exportCmd.Flags().BoolVarP(&exportToDir, "dir", "d", false, "Export to multiple files in a directory")
	exportCmd.Flags().StringVarP(&exportPath, "output", "o", "", "Output path (file or directory)")
	rootCmd.AddCommand(exportCmd)
}

func runExport(cmd *cobra.Command, args []string) error {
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

	// Create GitHub client
	client := github.NewClient(orgName)

	// Get organization data
	logger.Info("Fetching organization settings for: %s", orgName)
	org, err := client.GetOrg(ctx)
	if err != nil {
		return fmt.Errorf("failed to get organization: %w", err)
	}

	// Build configuration
	cfg := buildConfigFromOrg(org)

	// Get Actions settings
	if actionsPerms, err := client.GetActionsPermissions(ctx); err == nil {
		cfg.Actions = &config.ActionsConfig{
			EnabledRepositories: config.StringPtr(actionsPerms.EnabledRepositories),
			AllowedActions:      config.StringPtr(actionsPerms.AllowedActions),
		}

		// Get selected actions if applicable
		if actionsPerms.AllowedActions == "selected" {
			if selected, err := client.GetActionsSelectedActions(ctx); err == nil {
				cfg.Actions.GithubOwnedAllowed = config.BoolPtr(selected.GithubOwnedAllowed)
				cfg.Actions.VerifiedAllowed = config.BoolPtr(selected.VerifiedAllowed)
				cfg.Actions.PatternsAllowed = selected.PatternsAllowed
			}
		}

		// Get workflow permissions
		if workflow, err := client.GetActionsWorkflowPermissions(ctx); err == nil {
			cfg.Actions.DefaultWorkflowPermissions = config.StringPtr(workflow.DefaultWorkflowPermissions)
			cfg.Actions.CanApprovePullRequestReviews = config.BoolPtr(workflow.CanApprovePullRequestReviews)
		}
	}

	// Get webhooks
	if webhooks, err := client.GetWebhooks(ctx); err == nil && len(webhooks) > 0 {
		for _, wh := range webhooks {
			whConfig := config.WebhookConfig{
				Name:        fmt.Sprintf("webhook-%d", wh.ID),
				URL:         wh.Config.URL,
				ContentType: config.StringPtr(wh.Config.ContentType),
				Active:      config.BoolPtr(wh.Active),
				Events:      wh.Events,
			}
			cfg.Webhooks = append(cfg.Webhooks, whConfig)
		}
	}

	// Get Copilot settings
	if copilot, err := client.GetCopilot(ctx); err == nil && copilot != nil {
		cfg.Copilot = &config.CopilotConfig{
			SeatManagementSetting: config.StringPtr(copilot.SeatManagementSetting),
		}
	}

	// Output configuration
	if exportToDir {
		return exportToDirectory(cfg, exportPath)
	} else if exportToFile {
		return exportToSingleFile(cfg, exportPath)
	} else {
		// Output to stdout
		return outputToStdout(cfg)
	}
}

func buildConfigFromOrg(org *github.OrgData) *config.Config {
	cfg := &config.Config{}

	// Profile
	cfg.Profile = &config.ProfileConfig{
		Name:                    org.Name,
		Description:             org.Description,
		Email:                   org.Email,
		Company:                 org.Company,
		Location:                org.Location,
		Blog:                    org.Blog,
		TwitterUsername:         org.TwitterUsername,
		HasOrganizationProjects: config.BoolPtr(org.HasOrganizationProjects),
		HasRepositoryProjects:   config.BoolPtr(org.HasRepositoryProjects),
	}

	// Member privileges
	cfg.MemberPrivileges = &config.MemberPrivilegesConfig{
		DefaultRepositoryPermission:          config.StringPtr(org.DefaultRepositoryPermission),
		MembersCanCreateRepositories:         config.BoolPtr(org.MembersCanCreateRepositories),
		MembersCanCreatePublicRepositories:   config.BoolPtr(org.MembersCanCreatePublicRepositories),
		MembersCanCreatePrivateRepositories:  config.BoolPtr(org.MembersCanCreatePrivateRepositories),
		MembersCanCreateInternalRepositories: config.BoolPtr(org.MembersCanCreateInternalRepositories),
		MembersCanCreatePages:                config.BoolPtr(org.MembersCanCreatePages),
		MembersCanCreatePublicPages:          config.BoolPtr(org.MembersCanCreatePublicPages),
		MembersCanCreatePrivatePages:         config.BoolPtr(org.MembersCanCreatePrivatePages),
		MembersCanForkPrivateRepositories:    config.BoolPtr(org.MembersCanForkPrivateRepositories),
		WebCommitSignoffRequired:             config.BoolPtr(org.WebCommitSignoffRequired),
		MembersAllowedRepositoryCreationType: config.StringPtr(org.MembersAllowedRepositoryCreationType),
	}

	// Security
	cfg.Security = &config.SecurityConfig{
		TwoFactorRequirementEnabled:                           config.BoolPtr(org.TwoFactorRequirementEnabled),
		AdvancedSecurityEnabledForNewRepositories:             config.BoolPtr(org.AdvancedSecurityEnabledForNewRepositories),
		DependabotAlertsEnabledForNewRepositories:             config.BoolPtr(org.DependabotAlertsEnabledForNewRepositories),
		DependabotSecurityUpdatesEnabledForNewRepositories:    config.BoolPtr(org.DependabotSecurityUpdatesEnabledForNewRepositories),
		DependencyGraphEnabledForNewRepositories:              config.BoolPtr(org.DependencyGraphEnabledForNewRepositories),
		SecretScanningEnabledForNewRepositories:               config.BoolPtr(org.SecretScanningEnabledForNewRepositories),
		SecretScanningPushProtectionEnabledForNewRepositories: config.BoolPtr(org.SecretScanningPushProtectionEnabledForNewRepositories),
	}

	return cfg
}

func outputToStdout(cfg *config.Config) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("failed to marshal configuration: %w", err)
	}
	fmt.Print(string(data))
	return nil
}

func exportToSingleFile(cfg *config.Config, path string) error {
	if path == "" {
		path = config.DefaultConfigFile
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("failed to marshal configuration: %w", err)
	}

	// Ensure directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	logger.Success("Exported configuration to: %s", path)
	return nil
}

func exportToDirectory(cfg *config.Config, dir string) error {
	if dir == "" {
		dir = config.DefaultConfigDir
	}

	// Ensure directory exists
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Export profile
	if cfg.Profile != nil {
		if err := writeYAMLFile(filepath.Join(dir, "profile.yaml"), map[string]interface{}{"profile": cfg.Profile}); err != nil {
			return err
		}
	}

	// Export member privileges
	if cfg.MemberPrivileges != nil {
		if err := writeYAMLFile(filepath.Join(dir, "member_privileges.yaml"), map[string]interface{}{"member_privileges": cfg.MemberPrivileges}); err != nil {
			return err
		}
	}

	// Export security
	if cfg.Security != nil {
		if err := writeYAMLFile(filepath.Join(dir, "security.yaml"), map[string]interface{}{"security": cfg.Security}); err != nil {
			return err
		}
	}

	// Export actions
	if cfg.Actions != nil {
		if err := writeYAMLFile(filepath.Join(dir, "actions.yaml"), map[string]interface{}{"actions": cfg.Actions}); err != nil {
			return err
		}
	}

	// Export webhooks
	if len(cfg.Webhooks) > 0 {
		if err := writeYAMLFile(filepath.Join(dir, "webhooks.yaml"), map[string]interface{}{"webhooks": cfg.Webhooks}); err != nil {
			return err
		}
	}

	// Export copilot
	if cfg.Copilot != nil {
		if err := writeYAMLFile(filepath.Join(dir, "copilot.yaml"), map[string]interface{}{"copilot": cfg.Copilot}); err != nil {
			return err
		}
	}

	logger.Success("Exported configuration to: %s", dir)
	return nil
}

func writeYAMLFile(path string, data interface{}) error {
	content, err := yaml.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal %s: %w", path, err)
	}

	if err := os.WriteFile(path, content, 0644); err != nil {
		return fmt.Errorf("failed to write %s: %w", path, err)
	}

	logger.Debug("Wrote: %s", path)
	return nil
}
