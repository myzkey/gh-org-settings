package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/AlecAivazis/survey/v2"
	"github.com/myzkey/gh-org-settings/internal/config"
	"github.com/myzkey/gh-org-settings/internal/logger"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a new configuration file interactively",
	Long: `Create a new organization settings configuration file through an
interactive wizard. This helps you set up the initial configuration
for managing your organization settings as code.`,
	RunE: runInit,
}

func init() {
	rootCmd.AddCommand(initCmd)
}

func runInit(cmd *cobra.Command, args []string) error {
	logger.Info("Organization Settings Configuration Wizard")
	logger.Println("")

	cfg := &config.Config{}

	// Ask about profile settings
	var configureProfile bool
	if err := survey.AskOne(&survey.Confirm{
		Message: "Configure organization profile settings?",
		Default: true,
	}, &configureProfile); err != nil {
		return err
	}

	if configureProfile {
		cfg.Profile = &config.ProfileConfig{}

		var name string
		if err := survey.AskOne(&survey.Input{
			Message: "Organization display name:",
		}, &name); err != nil {
			return err
		}
		if name != "" {
			cfg.Profile.Name = &name
		}

		var description string
		if err := survey.AskOne(&survey.Input{
			Message: "Organization description:",
		}, &description); err != nil {
			return err
		}
		if description != "" {
			cfg.Profile.Description = &description
		}

		var email string
		if err := survey.AskOne(&survey.Input{
			Message: "Organization email:",
		}, &email); err != nil {
			return err
		}
		if email != "" {
			cfg.Profile.Email = &email
		}

		var blog string
		if err := survey.AskOne(&survey.Input{
			Message: "Organization website/blog URL:",
		}, &blog); err != nil {
			return err
		}
		if blog != "" {
			cfg.Profile.Blog = &blog
		}
	}

	// Ask about member privileges
	var configureMemberPrivileges bool
	if err := survey.AskOne(&survey.Confirm{
		Message: "Configure member privileges?",
		Default: true,
	}, &configureMemberPrivileges); err != nil {
		return err
	}

	if configureMemberPrivileges {
		cfg.MemberPrivileges = &config.MemberPrivilegesConfig{}

		var permission string
		if err := survey.AskOne(&survey.Select{
			Message: "Default repository permission for members:",
			Options: []string{"none", "read", "write", "admin"},
			Default: "read",
		}, &permission); err != nil {
			return err
		}
		cfg.MemberPrivileges.DefaultRepositoryPermission = &permission

		var canCreateRepos bool
		if err := survey.AskOne(&survey.Confirm{
			Message: "Can members create repositories?",
			Default: true,
		}, &canCreateRepos); err != nil {
			return err
		}
		cfg.MemberPrivileges.MembersCanCreateRepositories = &canCreateRepos

		if canCreateRepos {
			var canCreatePublic bool
			if err := survey.AskOne(&survey.Confirm{
				Message: "Can members create public repositories?",
				Default: true,
			}, &canCreatePublic); err != nil {
				return err
			}
			cfg.MemberPrivileges.MembersCanCreatePublicRepositories = &canCreatePublic

			var canCreatePrivate bool
			if err := survey.AskOne(&survey.Confirm{
				Message: "Can members create private repositories?",
				Default: true,
			}, &canCreatePrivate); err != nil {
				return err
			}
			cfg.MemberPrivileges.MembersCanCreatePrivateRepositories = &canCreatePrivate
		}

		var canForkPrivate bool
		if err := survey.AskOne(&survey.Confirm{
			Message: "Can members fork private repositories?",
			Default: false,
		}, &canForkPrivate); err != nil {
			return err
		}
		cfg.MemberPrivileges.MembersCanForkPrivateRepositories = &canForkPrivate
	}

	// Ask about security settings
	var configureSecurity bool
	if err := survey.AskOne(&survey.Confirm{
		Message: "Configure security settings?",
		Default: true,
	}, &configureSecurity); err != nil {
		return err
	}

	if configureSecurity {
		cfg.Security = &config.SecurityConfig{}

		var require2FA bool
		if err := survey.AskOne(&survey.Confirm{
			Message: "Require two-factor authentication for all members?",
			Default: true,
		}, &require2FA); err != nil {
			return err
		}
		cfg.Security.TwoFactorRequirementEnabled = &require2FA

		var enableDependabot bool
		if err := survey.AskOne(&survey.Confirm{
			Message: "Enable Dependabot alerts for new repositories?",
			Default: true,
		}, &enableDependabot); err != nil {
			return err
		}
		cfg.Security.DependabotAlertsEnabledForNewRepositories = &enableDependabot

		var enableSecretScanning bool
		if err := survey.AskOne(&survey.Confirm{
			Message: "Enable secret scanning for new repositories?",
			Default: true,
		}, &enableSecretScanning); err != nil {
			return err
		}
		cfg.Security.SecretScanningEnabledForNewRepositories = &enableSecretScanning

		if enableSecretScanning {
			var enablePushProtection bool
			if err := survey.AskOne(&survey.Confirm{
				Message: "Enable secret scanning push protection for new repositories?",
				Default: true,
			}, &enablePushProtection); err != nil {
				return err
			}
			cfg.Security.SecretScanningPushProtectionEnabledForNewRepositories = &enablePushProtection
		}
	}

	// Ask about Actions settings
	var configureActions bool
	if err := survey.AskOne(&survey.Confirm{
		Message: "Configure GitHub Actions settings?",
		Default: true,
	}, &configureActions); err != nil {
		return err
	}

	if configureActions {
		cfg.Actions = &config.ActionsConfig{}

		var enabledRepos string
		if err := survey.AskOne(&survey.Select{
			Message: "GitHub Actions enabled for:",
			Options: []string{"all", "selected", "none"},
			Default: "all",
		}, &enabledRepos); err != nil {
			return err
		}
		cfg.Actions.EnabledRepositories = &enabledRepos

		var allowedActions string
		if err := survey.AskOne(&survey.Select{
			Message: "Allowed actions:",
			Options: []string{"all", "local_only", "selected"},
			Default: "all",
		}, &allowedActions); err != nil {
			return err
		}
		cfg.Actions.AllowedActions = &allowedActions

		if allowedActions == "selected" {
			var githubOwned bool
			if err := survey.AskOne(&survey.Confirm{
				Message: "Allow GitHub-owned actions?",
				Default: true,
			}, &githubOwned); err != nil {
				return err
			}
			cfg.Actions.GithubOwnedAllowed = &githubOwned

			var verified bool
			if err := survey.AskOne(&survey.Confirm{
				Message: "Allow actions from verified creators?",
				Default: true,
			}, &verified); err != nil {
				return err
			}
			cfg.Actions.VerifiedAllowed = &verified
		}

		var workflowPermissions string
		if err := survey.AskOne(&survey.Select{
			Message: "Default workflow permissions:",
			Options: []string{"read", "write"},
			Default: "read",
		}, &workflowPermissions); err != nil {
			return err
		}
		cfg.Actions.DefaultWorkflowPermissions = &workflowPermissions
	}

	// Ask about output format
	var outputFormat string
	if err := survey.AskOne(&survey.Select{
		Message: "Output format:",
		Options: []string{"Single file (.github/org-settings.yaml)", "Directory (.github/org-settings/)"},
		Default: "Single file (.github/org-settings.yaml)",
	}, &outputFormat); err != nil {
		return err
	}

	// Write configuration
	if outputFormat == "Single file (.github/org-settings.yaml)" {
		path := config.DefaultConfigFile

		// Ensure directory exists
		dir := filepath.Dir(path)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}

		data, err := yaml.Marshal(cfg)
		if err != nil {
			return fmt.Errorf("failed to marshal configuration: %w", err)
		}

		if err := os.WriteFile(path, data, 0644); err != nil {
			return fmt.Errorf("failed to write file: %w", err)
		}

		logger.Success("Created configuration file: %s", path)
	} else {
		dir := config.DefaultConfigDir

		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}

		// Write separate files
		if cfg.Profile != nil {
			if err := writeYAMLFile(filepath.Join(dir, "profile.yaml"), map[string]interface{}{"profile": cfg.Profile}); err != nil {
				return err
			}
		}

		if cfg.MemberPrivileges != nil {
			if err := writeYAMLFile(filepath.Join(dir, "member_privileges.yaml"), map[string]interface{}{"member_privileges": cfg.MemberPrivileges}); err != nil {
				return err
			}
		}

		if cfg.Security != nil {
			if err := writeYAMLFile(filepath.Join(dir, "security.yaml"), map[string]interface{}{"security": cfg.Security}); err != nil {
				return err
			}
		}

		if cfg.Actions != nil {
			if err := writeYAMLFile(filepath.Join(dir, "actions.yaml"), map[string]interface{}{"actions": cfg.Actions}); err != nil {
				return err
			}
		}

		logger.Success("Created configuration directory: %s", dir)
	}

	logger.Println("")
	logger.Info("Next steps:")
	logger.Info("  1. Review and customize the generated configuration")
	logger.Info("  2. Run 'gh oset plan --org YOUR_ORG' to preview changes")
	logger.Info("  3. Run 'gh oset apply --org YOUR_ORG' to apply changes")

	return nil
}
