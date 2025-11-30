package github

// OrgData represents organization data from GitHub API
type OrgData struct {
	Login                                               string  `json:"login"`
	ID                                                  int64   `json:"id"`
	Name                                                *string `json:"name"`
	Description                                         *string `json:"description"`
	Email                                               *string `json:"email"`
	Company                                             *string `json:"company"`
	Location                                            *string `json:"location"`
	Blog                                                *string `json:"blog"`
	TwitterUsername                                     *string `json:"twitter_username"`
	HasOrganizationProjects                             bool    `json:"has_organization_projects"`
	HasRepositoryProjects                               bool    `json:"has_repository_projects"`
	DefaultRepositoryPermission                         string  `json:"default_repository_permission"`
	MembersCanCreateRepositories                        bool    `json:"members_can_create_repositories"`
	MembersCanCreatePublicRepositories                  bool    `json:"members_can_create_public_repositories"`
	MembersCanCreatePrivateRepositories                 bool    `json:"members_can_create_private_repositories"`
	MembersCanCreateInternalRepositories                bool    `json:"members_can_create_internal_repositories"`
	MembersCanCreatePages                               bool    `json:"members_can_create_pages"`
	MembersCanCreatePublicPages                         bool    `json:"members_can_create_public_pages"`
	MembersCanCreatePrivatePages                        bool    `json:"members_can_create_private_pages"`
	MembersCanForkPrivateRepositories                   bool    `json:"members_can_fork_private_repositories"`
	WebCommitSignoffRequired                            bool    `json:"web_commit_signoff_required"`
	MembersAllowedRepositoryCreationType                string  `json:"members_allowed_repository_creation_type"`
	TwoFactorRequirementEnabled                         bool    `json:"two_factor_requirement_enabled"`
	AdvancedSecurityEnabledForNewRepositories           bool    `json:"advanced_security_enabled_for_new_repositories"`
	DependabotAlertsEnabledForNewRepositories           bool    `json:"dependabot_alerts_enabled_for_new_repositories"`
	DependabotSecurityUpdatesEnabledForNewRepositories  bool    `json:"dependabot_security_updates_enabled_for_new_repositories"`
	DependencyGraphEnabledForNewRepositories            bool    `json:"dependency_graph_enabled_for_new_repositories"`
	SecretScanningEnabledForNewRepositories             bool    `json:"secret_scanning_enabled_for_new_repositories"`
	SecretScanningPushProtectionEnabledForNewRepositories bool  `json:"secret_scanning_push_protection_enabled_for_new_repositories"`
	SecretScanningPushProtectionCustomLinkEnabled       bool    `json:"secret_scanning_push_protection_custom_link_enabled"`
	SecretScanningPushProtectionCustomLink              string  `json:"secret_scanning_push_protection_custom_link"`
}

// ActionsPermissionsData represents Actions permissions from GitHub API
type ActionsPermissionsData struct {
	EnabledRepositories string `json:"enabled_repositories"`
	AllowedActions      string `json:"allowed_actions"`
}

// ActionsSelectedActionsData represents selected actions configuration
type ActionsSelectedActionsData struct {
	GithubOwnedAllowed bool     `json:"github_owned_allowed"`
	VerifiedAllowed    bool     `json:"verified_allowed"`
	PatternsAllowed    []string `json:"patterns_allowed"`
}

// ActionsWorkflowPermissionsData represents workflow permissions
type ActionsWorkflowPermissionsData struct {
	DefaultWorkflowPermissions   string `json:"default_workflow_permissions"`
	CanApprovePullRequestReviews bool   `json:"can_approve_pull_request_reviews"`
}

// WebhookData represents webhook data from GitHub API
type WebhookData struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
	Events []string `json:"events"`
	Config WebhookConfigData `json:"config"`
}

// WebhookConfigData represents webhook configuration
type WebhookConfigData struct {
	URL         string `json:"url"`
	ContentType string `json:"content_type"`
	InsecureSSL string `json:"insecure_ssl"`
	Secret      string `json:"secret,omitempty"`
}

// CopilotData represents Copilot settings from GitHub API
type CopilotData struct {
	SeatBreakdown         CopilotSeatBreakdown `json:"seat_breakdown"`
	SeatManagementSetting string               `json:"seat_management_setting"`
}

// CopilotSeatBreakdown represents Copilot seat information
type CopilotSeatBreakdown struct {
	Total int `json:"total"`
}
