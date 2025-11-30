package config

// Config represents the organization settings configuration
type Config struct {
	// Extends allows inheriting settings from other configuration files
	Extends []string `yaml:"extends,omitempty" json:"extends,omitempty"`

	// Organization profile settings
	Profile *ProfileConfig `yaml:"profile,omitempty" json:"profile,omitempty"`

	// Member privileges
	MemberPrivileges *MemberPrivilegesConfig `yaml:"member_privileges,omitempty" json:"member_privileges,omitempty"`

	// Security settings
	Security *SecurityConfig `yaml:"security,omitempty" json:"security,omitempty"`

	// Repository defaults
	RepositoryDefaults *RepositoryDefaultsConfig `yaml:"repository_defaults,omitempty" json:"repository_defaults,omitempty"`

	// Actions settings
	Actions *ActionsConfig `yaml:"actions,omitempty" json:"actions,omitempty"`

	// Codespaces settings
	Codespaces *CodespacesConfig `yaml:"codespaces,omitempty" json:"codespaces,omitempty"`

	// Copilot settings
	Copilot *CopilotConfig `yaml:"copilot,omitempty" json:"copilot,omitempty"`

	// Webhooks
	Webhooks []WebhookConfig `yaml:"webhooks,omitempty" json:"webhooks,omitempty"`
}

// ProfileConfig represents organization profile settings
type ProfileConfig struct {
	// Organization display name
	Name *string `yaml:"name,omitempty" json:"name,omitempty"`

	// Organization description
	Description *string `yaml:"description,omitempty" json:"description,omitempty"`

	// Organization email
	Email *string `yaml:"email,omitempty" json:"email,omitempty"`

	// Company name
	Company *string `yaml:"company,omitempty" json:"company,omitempty"`

	// Location
	Location *string `yaml:"location,omitempty" json:"location,omitempty"`

	// Blog/website URL
	Blog *string `yaml:"blog,omitempty" json:"blog,omitempty"`

	// Twitter username
	TwitterUsername *string `yaml:"twitter_username,omitempty" json:"twitter_username,omitempty"`

	// Has organization projects enabled
	HasOrganizationProjects *bool `yaml:"has_organization_projects,omitempty" json:"has_organization_projects,omitempty"`

	// Has repository projects enabled
	HasRepositoryProjects *bool `yaml:"has_repository_projects,omitempty" json:"has_repository_projects,omitempty"`
}

// MemberPrivilegesConfig represents member privileges settings
type MemberPrivilegesConfig struct {
	// Base permissions for all members
	DefaultRepositoryPermission *string `yaml:"default_repository_permission,omitempty" json:"default_repository_permission,omitempty"`

	// Members can create repositories
	MembersCanCreateRepositories *bool `yaml:"members_can_create_repositories,omitempty" json:"members_can_create_repositories,omitempty"`

	// Members can create public repositories
	MembersCanCreatePublicRepositories *bool `yaml:"members_can_create_public_repositories,omitempty" json:"members_can_create_public_repositories,omitempty"`

	// Members can create private repositories
	MembersCanCreatePrivateRepositories *bool `yaml:"members_can_create_private_repositories,omitempty" json:"members_can_create_private_repositories,omitempty"`

	// Members can create internal repositories
	MembersCanCreateInternalRepositories *bool `yaml:"members_can_create_internal_repositories,omitempty" json:"members_can_create_internal_repositories,omitempty"`

	// Members can create pages
	MembersCanCreatePages *bool `yaml:"members_can_create_pages,omitempty" json:"members_can_create_pages,omitempty"`

	// Members can create public pages
	MembersCanCreatePublicPages *bool `yaml:"members_can_create_public_pages,omitempty" json:"members_can_create_public_pages,omitempty"`

	// Members can create private pages
	MembersCanCreatePrivatePages *bool `yaml:"members_can_create_private_pages,omitempty" json:"members_can_create_private_pages,omitempty"`

	// Members can fork private repositories
	MembersCanForkPrivateRepositories *bool `yaml:"members_can_fork_private_repositories,omitempty" json:"members_can_fork_private_repositories,omitempty"`

	// Web commit signoff required
	WebCommitSignoffRequired *bool `yaml:"web_commit_signoff_required,omitempty" json:"web_commit_signoff_required,omitempty"`

	// Members allowed repository creation type (all, private, none)
	MembersAllowedRepositoryCreationType *string `yaml:"members_allowed_repository_creation_type,omitempty" json:"members_allowed_repository_creation_type,omitempty"`
}

// SecurityConfig represents security settings
type SecurityConfig struct {
	// Two-factor requirement
	TwoFactorRequirementEnabled *bool `yaml:"two_factor_requirement_enabled,omitempty" json:"two_factor_requirement_enabled,omitempty"`

	// Advanced security settings
	AdvancedSecurityEnabledForNewRepositories *bool `yaml:"advanced_security_enabled_for_new_repositories,omitempty" json:"advanced_security_enabled_for_new_repositories,omitempty"`

	// Dependabot alerts enabled for new repositories
	DependabotAlertsEnabledForNewRepositories *bool `yaml:"dependabot_alerts_enabled_for_new_repositories,omitempty" json:"dependabot_alerts_enabled_for_new_repositories,omitempty"`

	// Dependabot security updates enabled for new repositories
	DependabotSecurityUpdatesEnabledForNewRepositories *bool `yaml:"dependabot_security_updates_enabled_for_new_repositories,omitempty" json:"dependabot_security_updates_enabled_for_new_repositories,omitempty"`

	// Dependency graph enabled for new repositories
	DependencyGraphEnabledForNewRepositories *bool `yaml:"dependency_graph_enabled_for_new_repositories,omitempty" json:"dependency_graph_enabled_for_new_repositories,omitempty"`

	// Secret scanning enabled for new repositories
	SecretScanningEnabledForNewRepositories *bool `yaml:"secret_scanning_enabled_for_new_repositories,omitempty" json:"secret_scanning_enabled_for_new_repositories,omitempty"`

	// Secret scanning push protection enabled for new repositories
	SecretScanningPushProtectionEnabledForNewRepositories *bool `yaml:"secret_scanning_push_protection_enabled_for_new_repositories,omitempty" json:"secret_scanning_push_protection_enabled_for_new_repositories,omitempty"`

	// Secret scanning push protection custom link enabled
	SecretScanningPushProtectionCustomLinkEnabled *bool `yaml:"secret_scanning_push_protection_custom_link_enabled,omitempty" json:"secret_scanning_push_protection_custom_link_enabled,omitempty"`

	// Secret scanning push protection custom link
	SecretScanningPushProtectionCustomLink *string `yaml:"secret_scanning_push_protection_custom_link,omitempty" json:"secret_scanning_push_protection_custom_link,omitempty"`
}

// RepositoryDefaultsConfig represents repository default settings
type RepositoryDefaultsConfig struct {
	// Default branch name
	DefaultBranchName *string `yaml:"default_branch_name,omitempty" json:"default_branch_name,omitempty"`
}

// ActionsConfig represents GitHub Actions settings
type ActionsConfig struct {
	// Actions permissions enabled
	EnabledRepositories *string `yaml:"enabled_repositories,omitempty" json:"enabled_repositories,omitempty"`

	// Allowed actions (all, local_only, selected)
	AllowedActions *string `yaml:"allowed_actions,omitempty" json:"allowed_actions,omitempty"`

	// GitHub-owned actions allowed
	GithubOwnedAllowed *bool `yaml:"github_owned_allowed,omitempty" json:"github_owned_allowed,omitempty"`

	// Verified creators allowed
	VerifiedAllowed *bool `yaml:"verified_allowed,omitempty" json:"verified_allowed,omitempty"`

	// Patterns for allowed actions
	PatternsAllowed []string `yaml:"patterns_allowed,omitempty" json:"patterns_allowed,omitempty"`

	// Default workflow permissions (read, write)
	DefaultWorkflowPermissions *string `yaml:"default_workflow_permissions,omitempty" json:"default_workflow_permissions,omitempty"`

	// Can approve pull request reviews
	CanApprovePullRequestReviews *bool `yaml:"can_approve_pull_request_reviews,omitempty" json:"can_approve_pull_request_reviews,omitempty"`
}

// CodespacesConfig represents Codespaces settings
type CodespacesConfig struct {
	// Codespaces enabled for organization
	EnabledForOrganization *bool `yaml:"enabled_for_organization,omitempty" json:"enabled_for_organization,omitempty"`
}

// CopilotConfig represents Copilot settings
type CopilotConfig struct {
	// Copilot enabled for organization (disabled, enabled_for_all, enabled_for_selected)
	SeatManagementSetting *string `yaml:"seat_management_setting,omitempty" json:"seat_management_setting,omitempty"`
}

// WebhookConfig represents a webhook configuration
type WebhookConfig struct {
	// Webhook name (for identification)
	Name string `yaml:"name" json:"name"`

	// Webhook URL
	URL string `yaml:"url" json:"url"`

	// Content type (json, form)
	ContentType *string `yaml:"content_type,omitempty" json:"content_type,omitempty"`

	// Secret for webhook signature
	Secret *string `yaml:"secret,omitempty" json:"secret,omitempty"`

	// SSL verification
	InsecureSSL *bool `yaml:"insecure_ssl,omitempty" json:"insecure_ssl,omitempty"`

	// Active status
	Active *bool `yaml:"active,omitempty" json:"active,omitempty"`

	// Events to trigger webhook
	Events []string `yaml:"events,omitempty" json:"events,omitempty"`
}

// Helper functions for creating pointers to primitive types
func StringPtr(s string) *string {
	return &s
}

func BoolPtr(b bool) *bool {
	return &b
}

func IntPtr(i int) *int {
	return &i
}
