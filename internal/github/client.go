package github

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"

	"github.com/myzkey/gh-org-settings/internal/errors"
	"github.com/myzkey/gh-org-settings/internal/logger"
)

// Client implements GitHubClient interface
type Client struct {
	Org string
}

// NewClient creates a new GitHub client for the specified organization
func NewClient(org string) *Client {
	return &Client{Org: org}
}

// GetOrg retrieves organization information
func (c *Client) GetOrg(ctx context.Context) (*OrgData, error) {
	logger.Debug("Getting organization: %s", c.Org)

	endpoint := fmt.Sprintf("orgs/%s", c.Org)
	output, err := c.apiGet(ctx, endpoint)
	if err != nil {
		return nil, err
	}

	var org OrgData
	if err := json.Unmarshal(output, &org); err != nil {
		return nil, errors.NewAPIError("GET", endpoint, 0, "failed to parse response", err)
	}

	return &org, nil
}

// UpdateOrg updates organization settings
func (c *Client) UpdateOrg(ctx context.Context, settings map[string]interface{}) error {
	logger.Debug("Updating organization: %s", c.Org)

	endpoint := fmt.Sprintf("orgs/%s", c.Org)
	return c.apiPatch(ctx, endpoint, settings)
}

// GetActionsPermissions retrieves Actions permissions for the organization
func (c *Client) GetActionsPermissions(ctx context.Context) (*ActionsPermissionsData, error) {
	logger.Debug("Getting Actions permissions for: %s", c.Org)

	endpoint := fmt.Sprintf("orgs/%s/actions/permissions", c.Org)
	output, err := c.apiGet(ctx, endpoint)
	if err != nil {
		return nil, err
	}

	var data ActionsPermissionsData
	if err := json.Unmarshal(output, &data); err != nil {
		return nil, errors.NewAPIError("GET", endpoint, 0, "failed to parse response", err)
	}

	return &data, nil
}

// UpdateActionsPermissions updates Actions permissions for the organization
func (c *Client) UpdateActionsPermissions(ctx context.Context, enabledRepos, allowedActions string) error {
	logger.Debug("Updating Actions permissions for: %s", c.Org)

	endpoint := fmt.Sprintf("orgs/%s/actions/permissions", c.Org)
	settings := map[string]interface{}{
		"enabled_repositories": enabledRepos,
		"allowed_actions":      allowedActions,
	}
	return c.apiPut(ctx, endpoint, settings)
}

// GetActionsSelectedActions retrieves selected actions configuration
func (c *Client) GetActionsSelectedActions(ctx context.Context) (*ActionsSelectedActionsData, error) {
	logger.Debug("Getting Actions selected actions for: %s", c.Org)

	endpoint := fmt.Sprintf("orgs/%s/actions/permissions/selected-actions", c.Org)
	output, err := c.apiGet(ctx, endpoint)
	if err != nil {
		return nil, err
	}

	var data ActionsSelectedActionsData
	if err := json.Unmarshal(output, &data); err != nil {
		return nil, errors.NewAPIError("GET", endpoint, 0, "failed to parse response", err)
	}

	return &data, nil
}

// UpdateActionsSelectedActions updates selected actions configuration
func (c *Client) UpdateActionsSelectedActions(ctx context.Context, githubOwned, verified bool, patterns []string) error {
	logger.Debug("Updating Actions selected actions for: %s", c.Org)

	endpoint := fmt.Sprintf("orgs/%s/actions/permissions/selected-actions", c.Org)
	settings := map[string]interface{}{
		"github_owned_allowed": githubOwned,
		"verified_allowed":     verified,
		"patterns_allowed":     patterns,
	}
	return c.apiPut(ctx, endpoint, settings)
}

// GetActionsWorkflowPermissions retrieves workflow permissions
func (c *Client) GetActionsWorkflowPermissions(ctx context.Context) (*ActionsWorkflowPermissionsData, error) {
	logger.Debug("Getting Actions workflow permissions for: %s", c.Org)

	endpoint := fmt.Sprintf("orgs/%s/actions/permissions/workflow", c.Org)
	output, err := c.apiGet(ctx, endpoint)
	if err != nil {
		return nil, err
	}

	var data ActionsWorkflowPermissionsData
	if err := json.Unmarshal(output, &data); err != nil {
		return nil, errors.NewAPIError("GET", endpoint, 0, "failed to parse response", err)
	}

	return &data, nil
}

// UpdateActionsWorkflowPermissions updates workflow permissions
func (c *Client) UpdateActionsWorkflowPermissions(ctx context.Context, permission string, canApprove bool) error {
	logger.Debug("Updating Actions workflow permissions for: %s", c.Org)

	endpoint := fmt.Sprintf("orgs/%s/actions/permissions/workflow", c.Org)
	settings := map[string]interface{}{
		"default_workflow_permissions":   permission,
		"can_approve_pull_request_reviews": canApprove,
	}
	return c.apiPut(ctx, endpoint, settings)
}

// GetWebhooks retrieves organization webhooks
func (c *Client) GetWebhooks(ctx context.Context) ([]WebhookData, error) {
	logger.Debug("Getting webhooks for: %s", c.Org)

	endpoint := fmt.Sprintf("orgs/%s/hooks", c.Org)
	output, err := c.apiGet(ctx, endpoint)
	if err != nil {
		return nil, err
	}

	var webhooks []WebhookData
	if err := json.Unmarshal(output, &webhooks); err != nil {
		return nil, errors.NewAPIError("GET", endpoint, 0, "failed to parse response", err)
	}

	return webhooks, nil
}

// CreateWebhook creates a new organization webhook
func (c *Client) CreateWebhook(ctx context.Context, webhook WebhookData) error {
	logger.Debug("Creating webhook for: %s", c.Org)

	endpoint := fmt.Sprintf("orgs/%s/hooks", c.Org)
	settings := map[string]interface{}{
		"name":   "web",
		"active": webhook.Active,
		"events": webhook.Events,
		"config": webhook.Config,
	}
	return c.apiPost(ctx, endpoint, settings)
}

// UpdateWebhook updates an organization webhook
func (c *Client) UpdateWebhook(ctx context.Context, id int64, webhook WebhookData) error {
	logger.Debug("Updating webhook %d for: %s", id, c.Org)

	endpoint := fmt.Sprintf("orgs/%s/hooks/%d", c.Org, id)
	settings := map[string]interface{}{
		"active": webhook.Active,
		"events": webhook.Events,
		"config": webhook.Config,
	}
	return c.apiPatch(ctx, endpoint, settings)
}

// DeleteWebhook deletes an organization webhook
func (c *Client) DeleteWebhook(ctx context.Context, id int64) error {
	logger.Debug("Deleting webhook %d for: %s", id, c.Org)

	endpoint := fmt.Sprintf("orgs/%s/hooks/%d", c.Org, id)
	return c.apiDelete(ctx, endpoint)
}

// GetCopilot retrieves Copilot settings for the organization
func (c *Client) GetCopilot(ctx context.Context) (*CopilotData, error) {
	logger.Debug("Getting Copilot settings for: %s", c.Org)

	endpoint := fmt.Sprintf("orgs/%s/copilot/billing", c.Org)
	output, err := c.apiGet(ctx, endpoint)
	if err != nil {
		// Copilot might not be enabled, return nil without error
		if strings.Contains(err.Error(), "404") {
			return nil, nil
		}
		return nil, err
	}

	var data CopilotData
	if err := json.Unmarshal(output, &data); err != nil {
		return nil, errors.NewAPIError("GET", endpoint, 0, "failed to parse response", err)
	}

	return &data, nil
}

// UpdateCopilot updates Copilot settings for the organization
func (c *Client) UpdateCopilot(ctx context.Context, setting string) error {
	logger.Debug("Updating Copilot settings for: %s", c.Org)

	// Note: Copilot settings are managed through a different endpoint
	endpoint := fmt.Sprintf("orgs/%s/copilot/billing", c.Org)
	settings := map[string]interface{}{
		"seat_management_setting": setting,
	}
	return c.apiPatch(ctx, endpoint, settings)
}

// Helper methods for API calls

func (c *Client) apiGet(ctx context.Context, endpoint string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "gh", "api", endpoint)
	output, err := cmd.Output()
	if err != nil {
		return nil, c.handleError("GET", endpoint, err)
	}
	return output, nil
}

func (c *Client) apiPost(ctx context.Context, endpoint string, data interface{}) error {
	body, err := json.Marshal(data)
	if err != nil {
		return errors.NewAPIError("POST", endpoint, 0, "failed to marshal request body", err)
	}

	cmd := exec.CommandContext(ctx, "gh", "api", "-X", "POST", endpoint, "--input", "-")
	cmd.Stdin = bytes.NewReader(body)
	if _, err := cmd.Output(); err != nil {
		return c.handleError("POST", endpoint, err)
	}
	return nil
}

func (c *Client) apiPatch(ctx context.Context, endpoint string, data interface{}) error {
	body, err := json.Marshal(data)
	if err != nil {
		return errors.NewAPIError("PATCH", endpoint, 0, "failed to marshal request body", err)
	}

	cmd := exec.CommandContext(ctx, "gh", "api", "-X", "PATCH", endpoint, "--input", "-")
	cmd.Stdin = bytes.NewReader(body)
	if _, err := cmd.Output(); err != nil {
		return c.handleError("PATCH", endpoint, err)
	}
	return nil
}

func (c *Client) apiPut(ctx context.Context, endpoint string, data interface{}) error {
	body, err := json.Marshal(data)
	if err != nil {
		return errors.NewAPIError("PUT", endpoint, 0, "failed to marshal request body", err)
	}

	cmd := exec.CommandContext(ctx, "gh", "api", "-X", "PUT", endpoint, "--input", "-")
	cmd.Stdin = bytes.NewReader(body)
	if _, err := cmd.Output(); err != nil {
		return c.handleError("PUT", endpoint, err)
	}
	return nil
}

func (c *Client) apiDelete(ctx context.Context, endpoint string) error {
	cmd := exec.CommandContext(ctx, "gh", "api", "-X", "DELETE", endpoint)
	if _, err := cmd.Output(); err != nil {
		return c.handleError("DELETE", endpoint, err)
	}
	return nil
}

func (c *Client) handleError(method, endpoint string, err error) error {
	if exitErr, ok := err.(*exec.ExitError); ok {
		stderr := string(exitErr.Stderr)
		if strings.Contains(stderr, "404") {
			return errors.NewAPIError(method, endpoint, 404, "not found", errors.ErrOrgNotFound)
		}
		if strings.Contains(stderr, "403") {
			return errors.NewAPIError(method, endpoint, 403, "permission denied", errors.ErrPermissionDenied)
		}
		if strings.Contains(stderr, "429") {
			return errors.NewAPIError(method, endpoint, 429, "rate limited", errors.ErrRateLimited)
		}
		return errors.NewAPIError(method, endpoint, 0, stderr, err)
	}
	return errors.NewAPIError(method, endpoint, 0, err.Error(), err)
}
