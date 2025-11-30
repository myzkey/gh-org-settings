package github

import "context"

// GitHubClient defines the interface for GitHub API operations
type GitHubClient interface {
	// Organization operations
	GetOrg(ctx context.Context) (*OrgData, error)
	UpdateOrg(ctx context.Context, settings map[string]interface{}) error

	// Actions operations
	GetActionsPermissions(ctx context.Context) (*ActionsPermissionsData, error)
	UpdateActionsPermissions(ctx context.Context, enabledRepos, allowedActions string) error
	GetActionsSelectedActions(ctx context.Context) (*ActionsSelectedActionsData, error)
	UpdateActionsSelectedActions(ctx context.Context, githubOwned, verified bool, patterns []string) error
	GetActionsWorkflowPermissions(ctx context.Context) (*ActionsWorkflowPermissionsData, error)
	UpdateActionsWorkflowPermissions(ctx context.Context, permission string, canApprove bool) error

	// Webhook operations
	GetWebhooks(ctx context.Context) ([]WebhookData, error)
	CreateWebhook(ctx context.Context, webhook WebhookData) error
	UpdateWebhook(ctx context.Context, id int64, webhook WebhookData) error
	DeleteWebhook(ctx context.Context, id int64) error

	// Copilot operations
	GetCopilot(ctx context.Context) (*CopilotData, error)
	UpdateCopilot(ctx context.Context, setting string) error
}
