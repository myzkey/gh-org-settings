package diff

import (
	"context"
	"fmt"
	"reflect"

	"github.com/myzkey/gh-org-settings/internal/config"
	"github.com/myzkey/gh-org-settings/internal/github"
	"github.com/myzkey/gh-org-settings/internal/logger"
)

// ChangeType represents the type of change
type ChangeType int

const (
	ChangeAdd ChangeType = iota
	ChangeUpdate
	ChangeDelete
)

func (c ChangeType) String() string {
	switch c {
	case ChangeAdd:
		return "add"
	case ChangeUpdate:
		return "update"
	case ChangeDelete:
		return "delete"
	default:
		return "unknown"
	}
}

// Change represents a single change to be applied
type Change struct {
	Type     ChangeType
	Category string
	Key      string
	Old      interface{}
	New      interface{}
}

// Plan represents a set of changes to be applied
type Plan struct {
	Changes []Change
}

// HasChanges returns true if there are any changes
func (p *Plan) HasChanges() bool {
	return len(p.Changes) > 0
}

// Calculator calculates the diff between current and desired state
type Calculator struct {
	client github.GitHubClient
	config *config.Config
}

// NewCalculator creates a new diff calculator
func NewCalculator(client github.GitHubClient, cfg *config.Config) *Calculator {
	return &Calculator{
		client: client,
		config: cfg,
	}
}

// Calculate calculates the changes needed
func (c *Calculator) Calculate(ctx context.Context) (*Plan, error) {
	plan := &Plan{}

	// Get current organization state
	org, err := c.client.GetOrg(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get organization: %w", err)
	}

	// Calculate profile changes
	if c.config.Profile != nil {
		c.calculateProfileChanges(plan, org)
	}

	// Calculate member privileges changes
	if c.config.MemberPrivileges != nil {
		c.calculateMemberPrivilegesChanges(plan, org)
	}

	// Calculate security changes
	if c.config.Security != nil {
		c.calculateSecurityChanges(plan, org)
	}

	// Calculate Actions changes
	if c.config.Actions != nil {
		if err := c.calculateActionsChanges(ctx, plan); err != nil {
			logger.Warn("Failed to get Actions settings: %v", err)
		}
	}

	// Calculate webhook changes
	if len(c.config.Webhooks) > 0 {
		if err := c.calculateWebhookChanges(ctx, plan); err != nil {
			logger.Warn("Failed to get webhooks: %v", err)
		}
	}

	// Calculate Copilot changes
	if c.config.Copilot != nil {
		if err := c.calculateCopilotChanges(ctx, plan); err != nil {
			logger.Debug("Failed to get Copilot settings: %v", err)
		}
	}

	return plan, nil
}

func (c *Calculator) calculateProfileChanges(plan *Plan, org *github.OrgData) {
	profile := c.config.Profile

	if profile.Name != nil && (org.Name == nil || *profile.Name != *org.Name) {
		plan.Changes = append(plan.Changes, Change{
			Type:     ChangeUpdate,
			Category: "profile",
			Key:      "name",
			Old:      org.Name,
			New:      *profile.Name,
		})
	}

	if profile.Description != nil && (org.Description == nil || *profile.Description != *org.Description) {
		plan.Changes = append(plan.Changes, Change{
			Type:     ChangeUpdate,
			Category: "profile",
			Key:      "description",
			Old:      org.Description,
			New:      *profile.Description,
		})
	}

	if profile.Email != nil && (org.Email == nil || *profile.Email != *org.Email) {
		plan.Changes = append(plan.Changes, Change{
			Type:     ChangeUpdate,
			Category: "profile",
			Key:      "email",
			Old:      org.Email,
			New:      *profile.Email,
		})
	}

	if profile.Company != nil && (org.Company == nil || *profile.Company != *org.Company) {
		plan.Changes = append(plan.Changes, Change{
			Type:     ChangeUpdate,
			Category: "profile",
			Key:      "company",
			Old:      org.Company,
			New:      *profile.Company,
		})
	}

	if profile.Location != nil && (org.Location == nil || *profile.Location != *org.Location) {
		plan.Changes = append(plan.Changes, Change{
			Type:     ChangeUpdate,
			Category: "profile",
			Key:      "location",
			Old:      org.Location,
			New:      *profile.Location,
		})
	}

	if profile.Blog != nil && (org.Blog == nil || *profile.Blog != *org.Blog) {
		plan.Changes = append(plan.Changes, Change{
			Type:     ChangeUpdate,
			Category: "profile",
			Key:      "blog",
			Old:      org.Blog,
			New:      *profile.Blog,
		})
	}

	if profile.TwitterUsername != nil && (org.TwitterUsername == nil || *profile.TwitterUsername != *org.TwitterUsername) {
		plan.Changes = append(plan.Changes, Change{
			Type:     ChangeUpdate,
			Category: "profile",
			Key:      "twitter_username",
			Old:      org.TwitterUsername,
			New:      *profile.TwitterUsername,
		})
	}

	if profile.HasOrganizationProjects != nil && *profile.HasOrganizationProjects != org.HasOrganizationProjects {
		plan.Changes = append(plan.Changes, Change{
			Type:     ChangeUpdate,
			Category: "profile",
			Key:      "has_organization_projects",
			Old:      org.HasOrganizationProjects,
			New:      *profile.HasOrganizationProjects,
		})
	}

	if profile.HasRepositoryProjects != nil && *profile.HasRepositoryProjects != org.HasRepositoryProjects {
		plan.Changes = append(plan.Changes, Change{
			Type:     ChangeUpdate,
			Category: "profile",
			Key:      "has_repository_projects",
			Old:      org.HasRepositoryProjects,
			New:      *profile.HasRepositoryProjects,
		})
	}
}

func (c *Calculator) calculateMemberPrivilegesChanges(plan *Plan, org *github.OrgData) {
	mp := c.config.MemberPrivileges

	if mp.DefaultRepositoryPermission != nil && *mp.DefaultRepositoryPermission != org.DefaultRepositoryPermission {
		plan.Changes = append(plan.Changes, Change{
			Type:     ChangeUpdate,
			Category: "member_privileges",
			Key:      "default_repository_permission",
			Old:      org.DefaultRepositoryPermission,
			New:      *mp.DefaultRepositoryPermission,
		})
	}

	if mp.MembersCanCreateRepositories != nil && *mp.MembersCanCreateRepositories != org.MembersCanCreateRepositories {
		plan.Changes = append(plan.Changes, Change{
			Type:     ChangeUpdate,
			Category: "member_privileges",
			Key:      "members_can_create_repositories",
			Old:      org.MembersCanCreateRepositories,
			New:      *mp.MembersCanCreateRepositories,
		})
	}

	if mp.MembersCanCreatePublicRepositories != nil && *mp.MembersCanCreatePublicRepositories != org.MembersCanCreatePublicRepositories {
		plan.Changes = append(plan.Changes, Change{
			Type:     ChangeUpdate,
			Category: "member_privileges",
			Key:      "members_can_create_public_repositories",
			Old:      org.MembersCanCreatePublicRepositories,
			New:      *mp.MembersCanCreatePublicRepositories,
		})
	}

	if mp.MembersCanCreatePrivateRepositories != nil && *mp.MembersCanCreatePrivateRepositories != org.MembersCanCreatePrivateRepositories {
		plan.Changes = append(plan.Changes, Change{
			Type:     ChangeUpdate,
			Category: "member_privileges",
			Key:      "members_can_create_private_repositories",
			Old:      org.MembersCanCreatePrivateRepositories,
			New:      *mp.MembersCanCreatePrivateRepositories,
		})
	}

	if mp.MembersCanCreateInternalRepositories != nil && *mp.MembersCanCreateInternalRepositories != org.MembersCanCreateInternalRepositories {
		plan.Changes = append(plan.Changes, Change{
			Type:     ChangeUpdate,
			Category: "member_privileges",
			Key:      "members_can_create_internal_repositories",
			Old:      org.MembersCanCreateInternalRepositories,
			New:      *mp.MembersCanCreateInternalRepositories,
		})
	}

	if mp.MembersCanCreatePages != nil && *mp.MembersCanCreatePages != org.MembersCanCreatePages {
		plan.Changes = append(plan.Changes, Change{
			Type:     ChangeUpdate,
			Category: "member_privileges",
			Key:      "members_can_create_pages",
			Old:      org.MembersCanCreatePages,
			New:      *mp.MembersCanCreatePages,
		})
	}

	if mp.MembersCanCreatePublicPages != nil && *mp.MembersCanCreatePublicPages != org.MembersCanCreatePublicPages {
		plan.Changes = append(plan.Changes, Change{
			Type:     ChangeUpdate,
			Category: "member_privileges",
			Key:      "members_can_create_public_pages",
			Old:      org.MembersCanCreatePublicPages,
			New:      *mp.MembersCanCreatePublicPages,
		})
	}

	if mp.MembersCanCreatePrivatePages != nil && *mp.MembersCanCreatePrivatePages != org.MembersCanCreatePrivatePages {
		plan.Changes = append(plan.Changes, Change{
			Type:     ChangeUpdate,
			Category: "member_privileges",
			Key:      "members_can_create_private_pages",
			Old:      org.MembersCanCreatePrivatePages,
			New:      *mp.MembersCanCreatePrivatePages,
		})
	}

	if mp.MembersCanForkPrivateRepositories != nil && *mp.MembersCanForkPrivateRepositories != org.MembersCanForkPrivateRepositories {
		plan.Changes = append(plan.Changes, Change{
			Type:     ChangeUpdate,
			Category: "member_privileges",
			Key:      "members_can_fork_private_repositories",
			Old:      org.MembersCanForkPrivateRepositories,
			New:      *mp.MembersCanForkPrivateRepositories,
		})
	}

	if mp.WebCommitSignoffRequired != nil && *mp.WebCommitSignoffRequired != org.WebCommitSignoffRequired {
		plan.Changes = append(plan.Changes, Change{
			Type:     ChangeUpdate,
			Category: "member_privileges",
			Key:      "web_commit_signoff_required",
			Old:      org.WebCommitSignoffRequired,
			New:      *mp.WebCommitSignoffRequired,
		})
	}

	if mp.MembersAllowedRepositoryCreationType != nil && *mp.MembersAllowedRepositoryCreationType != org.MembersAllowedRepositoryCreationType {
		plan.Changes = append(plan.Changes, Change{
			Type:     ChangeUpdate,
			Category: "member_privileges",
			Key:      "members_allowed_repository_creation_type",
			Old:      org.MembersAllowedRepositoryCreationType,
			New:      *mp.MembersAllowedRepositoryCreationType,
		})
	}
}

func (c *Calculator) calculateSecurityChanges(plan *Plan, org *github.OrgData) {
	sec := c.config.Security

	if sec.TwoFactorRequirementEnabled != nil && *sec.TwoFactorRequirementEnabled != org.TwoFactorRequirementEnabled {
		plan.Changes = append(plan.Changes, Change{
			Type:     ChangeUpdate,
			Category: "security",
			Key:      "two_factor_requirement_enabled",
			Old:      org.TwoFactorRequirementEnabled,
			New:      *sec.TwoFactorRequirementEnabled,
		})
	}

	if sec.AdvancedSecurityEnabledForNewRepositories != nil && *sec.AdvancedSecurityEnabledForNewRepositories != org.AdvancedSecurityEnabledForNewRepositories {
		plan.Changes = append(plan.Changes, Change{
			Type:     ChangeUpdate,
			Category: "security",
			Key:      "advanced_security_enabled_for_new_repositories",
			Old:      org.AdvancedSecurityEnabledForNewRepositories,
			New:      *sec.AdvancedSecurityEnabledForNewRepositories,
		})
	}

	if sec.DependabotAlertsEnabledForNewRepositories != nil && *sec.DependabotAlertsEnabledForNewRepositories != org.DependabotAlertsEnabledForNewRepositories {
		plan.Changes = append(plan.Changes, Change{
			Type:     ChangeUpdate,
			Category: "security",
			Key:      "dependabot_alerts_enabled_for_new_repositories",
			Old:      org.DependabotAlertsEnabledForNewRepositories,
			New:      *sec.DependabotAlertsEnabledForNewRepositories,
		})
	}

	if sec.DependabotSecurityUpdatesEnabledForNewRepositories != nil && *sec.DependabotSecurityUpdatesEnabledForNewRepositories != org.DependabotSecurityUpdatesEnabledForNewRepositories {
		plan.Changes = append(plan.Changes, Change{
			Type:     ChangeUpdate,
			Category: "security",
			Key:      "dependabot_security_updates_enabled_for_new_repositories",
			Old:      org.DependabotSecurityUpdatesEnabledForNewRepositories,
			New:      *sec.DependabotSecurityUpdatesEnabledForNewRepositories,
		})
	}

	if sec.DependencyGraphEnabledForNewRepositories != nil && *sec.DependencyGraphEnabledForNewRepositories != org.DependencyGraphEnabledForNewRepositories {
		plan.Changes = append(plan.Changes, Change{
			Type:     ChangeUpdate,
			Category: "security",
			Key:      "dependency_graph_enabled_for_new_repositories",
			Old:      org.DependencyGraphEnabledForNewRepositories,
			New:      *sec.DependencyGraphEnabledForNewRepositories,
		})
	}

	if sec.SecretScanningEnabledForNewRepositories != nil && *sec.SecretScanningEnabledForNewRepositories != org.SecretScanningEnabledForNewRepositories {
		plan.Changes = append(plan.Changes, Change{
			Type:     ChangeUpdate,
			Category: "security",
			Key:      "secret_scanning_enabled_for_new_repositories",
			Old:      org.SecretScanningEnabledForNewRepositories,
			New:      *sec.SecretScanningEnabledForNewRepositories,
		})
	}

	if sec.SecretScanningPushProtectionEnabledForNewRepositories != nil && *sec.SecretScanningPushProtectionEnabledForNewRepositories != org.SecretScanningPushProtectionEnabledForNewRepositories {
		plan.Changes = append(plan.Changes, Change{
			Type:     ChangeUpdate,
			Category: "security",
			Key:      "secret_scanning_push_protection_enabled_for_new_repositories",
			Old:      org.SecretScanningPushProtectionEnabledForNewRepositories,
			New:      *sec.SecretScanningPushProtectionEnabledForNewRepositories,
		})
	}
}

func (c *Calculator) calculateActionsChanges(ctx context.Context, plan *Plan) error {
	actions := c.config.Actions

	// Get current permissions
	perms, err := c.client.GetActionsPermissions(ctx)
	if err != nil {
		return err
	}

	if actions.EnabledRepositories != nil && *actions.EnabledRepositories != perms.EnabledRepositories {
		plan.Changes = append(plan.Changes, Change{
			Type:     ChangeUpdate,
			Category: "actions",
			Key:      "enabled_repositories",
			Old:      perms.EnabledRepositories,
			New:      *actions.EnabledRepositories,
		})
	}

	if actions.AllowedActions != nil && *actions.AllowedActions != perms.AllowedActions {
		plan.Changes = append(plan.Changes, Change{
			Type:     ChangeUpdate,
			Category: "actions",
			Key:      "allowed_actions",
			Old:      perms.AllowedActions,
			New:      *actions.AllowedActions,
		})
	}

	// Get selected actions if applicable
	if perms.AllowedActions == "selected" || (actions.AllowedActions != nil && *actions.AllowedActions == "selected") {
		selected, err := c.client.GetActionsSelectedActions(ctx)
		if err == nil {
			if actions.GithubOwnedAllowed != nil && *actions.GithubOwnedAllowed != selected.GithubOwnedAllowed {
				plan.Changes = append(plan.Changes, Change{
					Type:     ChangeUpdate,
					Category: "actions",
					Key:      "github_owned_allowed",
					Old:      selected.GithubOwnedAllowed,
					New:      *actions.GithubOwnedAllowed,
				})
			}

			if actions.VerifiedAllowed != nil && *actions.VerifiedAllowed != selected.VerifiedAllowed {
				plan.Changes = append(plan.Changes, Change{
					Type:     ChangeUpdate,
					Category: "actions",
					Key:      "verified_allowed",
					Old:      selected.VerifiedAllowed,
					New:      *actions.VerifiedAllowed,
				})
			}

			if len(actions.PatternsAllowed) > 0 && !reflect.DeepEqual(actions.PatternsAllowed, selected.PatternsAllowed) {
				plan.Changes = append(plan.Changes, Change{
					Type:     ChangeUpdate,
					Category: "actions",
					Key:      "patterns_allowed",
					Old:      selected.PatternsAllowed,
					New:      actions.PatternsAllowed,
				})
			}
		}
	}

	// Get workflow permissions
	workflow, err := c.client.GetActionsWorkflowPermissions(ctx)
	if err == nil {
		if actions.DefaultWorkflowPermissions != nil && *actions.DefaultWorkflowPermissions != workflow.DefaultWorkflowPermissions {
			plan.Changes = append(plan.Changes, Change{
				Type:     ChangeUpdate,
				Category: "actions",
				Key:      "default_workflow_permissions",
				Old:      workflow.DefaultWorkflowPermissions,
				New:      *actions.DefaultWorkflowPermissions,
			})
		}

		if actions.CanApprovePullRequestReviews != nil && *actions.CanApprovePullRequestReviews != workflow.CanApprovePullRequestReviews {
			plan.Changes = append(plan.Changes, Change{
				Type:     ChangeUpdate,
				Category: "actions",
				Key:      "can_approve_pull_request_reviews",
				Old:      workflow.CanApprovePullRequestReviews,
				New:      *actions.CanApprovePullRequestReviews,
			})
		}
	}

	return nil
}

func (c *Calculator) calculateWebhookChanges(ctx context.Context, plan *Plan) error {
	current, err := c.client.GetWebhooks(ctx)
	if err != nil {
		return err
	}

	// Build map of current webhooks by URL
	currentByURL := make(map[string]github.WebhookData)
	for _, w := range current {
		currentByURL[w.Config.URL] = w
	}

	// Check for adds and updates
	for _, desired := range c.config.Webhooks {
		if existing, found := currentByURL[desired.URL]; found {
			// Check for updates
			if !webhooksEqual(existing, desired) {
				plan.Changes = append(plan.Changes, Change{
					Type:     ChangeUpdate,
					Category: "webhooks",
					Key:      desired.Name,
					Old:      existing.Config.URL,
					New:      desired.URL,
				})
			}
			delete(currentByURL, desired.URL)
		} else {
			// Add new webhook
			plan.Changes = append(plan.Changes, Change{
				Type:     ChangeAdd,
				Category: "webhooks",
				Key:      desired.Name,
				New:      desired.URL,
			})
		}
	}

	// Remaining webhooks should be deleted
	for url, w := range currentByURL {
		plan.Changes = append(plan.Changes, Change{
			Type:     ChangeDelete,
			Category: "webhooks",
			Key:      fmt.Sprintf("webhook-%d", w.ID),
			Old:      url,
		})
	}

	return nil
}

func webhooksEqual(current github.WebhookData, desired config.WebhookConfig) bool {
	if desired.Active != nil && *desired.Active != current.Active {
		return false
	}
	if desired.ContentType != nil && *desired.ContentType != current.Config.ContentType {
		return false
	}
	if len(desired.Events) > 0 && !reflect.DeepEqual(desired.Events, current.Events) {
		return false
	}
	return true
}

func (c *Calculator) calculateCopilotChanges(ctx context.Context, plan *Plan) error {
	copilot := c.config.Copilot

	current, err := c.client.GetCopilot(ctx)
	if err != nil {
		return err
	}

	if current == nil {
		return nil
	}

	if copilot.SeatManagementSetting != nil && *copilot.SeatManagementSetting != current.SeatManagementSetting {
		plan.Changes = append(plan.Changes, Change{
			Type:     ChangeUpdate,
			Category: "copilot",
			Key:      "seat_management_setting",
			Old:      current.SeatManagementSetting,
			New:      *copilot.SeatManagementSetting,
		})
	}

	return nil
}
