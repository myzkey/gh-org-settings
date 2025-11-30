# gh-org-settings (gh-oset)

GitHub CLI extension for managing GitHub organization settings as code.

## Overview

`gh-oset` allows you to manage your GitHub organization settings using YAML configuration files, similar to Infrastructure-as-Code tools like Terraform. It provides `plan` and `apply` commands to preview and apply changes to your organization settings.

## Installation

```bash
gh extension install myzkey/gh-org-settings
```

Or build from source:

```bash
git clone https://github.com/myzkey/gh-org-settings.git
cd gh-org-settings
make install-local
```

## Usage

### Initialize Configuration

Create a new configuration file interactively:

```bash
gh oset init
```

### Export Current Settings

Export current organization settings to YAML:

```bash
# Output to stdout
gh oset export --org my-org

# Export to a single file
gh oset export --org my-org -f -o .github/org-settings.yaml

# Export to multiple files in a directory
gh oset export --org my-org -d -o .github/org-settings/
```

### Preview Changes

Preview changes without applying them:

```bash
gh oset plan --org my-org
gh oset plan --org my-org --config ./my-config.yaml
gh oset plan --org my-org --show-current
```

### Apply Changes

Apply changes to your organization:

```bash
gh oset apply --org my-org
gh oset apply --org my-org --yes  # Auto-approve
```

## Configuration

### Configuration File Locations

The tool looks for configuration in the following order:

1. Path specified by `--config` flag
2. `.github/org-settings/` directory
3. `.github/org-settings.yaml` file

### Configuration Structure

```yaml
# Inherit settings from other files
extends:
  - https://example.com/base-config.yaml
  - ./local-base.yaml

# Organization profile settings
profile:
  name: "My Organization"
  description: "Organization description"
  email: "contact@example.com"
  company: "Example Inc."
  location: "San Francisco, CA"
  blog: "https://example.com"
  twitter_username: "example"
  has_organization_projects: true
  has_repository_projects: true

# Member privileges
member_privileges:
  default_repository_permission: read  # none, read, write, admin
  members_can_create_repositories: true
  members_can_create_public_repositories: true
  members_can_create_private_repositories: true
  members_can_create_internal_repositories: false
  members_can_create_pages: true
  members_can_create_public_pages: true
  members_can_create_private_pages: true
  members_can_fork_private_repositories: false
  web_commit_signoff_required: false

# Security settings
security:
  two_factor_requirement_enabled: true
  advanced_security_enabled_for_new_repositories: false
  dependabot_alerts_enabled_for_new_repositories: true
  dependabot_security_updates_enabled_for_new_repositories: true
  dependency_graph_enabled_for_new_repositories: true
  secret_scanning_enabled_for_new_repositories: true
  secret_scanning_push_protection_enabled_for_new_repositories: true

# GitHub Actions settings
actions:
  enabled_repositories: all  # all, selected, none
  allowed_actions: all  # all, local_only, selected
  github_owned_allowed: true
  verified_allowed: true
  patterns_allowed:
    - "actions/*"
    - "github/*"
  default_workflow_permissions: read  # read, write
  can_approve_pull_request_reviews: false

# GitHub Copilot settings
copilot:
  seat_management_setting: disabled  # disabled, enabled_for_all, enabled_for_selected

# Organization webhooks
webhooks:
  - name: ci-webhook
    url: https://example.com/webhook
    content_type: json
    active: true
    events:
      - push
      - pull_request
```

### Directory-based Configuration

You can split your configuration into multiple files in a directory:

```
.github/org-settings/
├── profile.yaml
├── member_privileges.yaml
├── security.yaml
├── actions.yaml
└── webhooks.yaml
```

Each file contains its respective section of the configuration.

## Managed Settings

| Category | Settings |
|----------|----------|
| Profile | Name, description, email, company, location, blog, Twitter, projects |
| Member Privileges | Default permissions, repository creation, pages, forking |
| Security | 2FA requirement, Dependabot, secret scanning, GHAS |
| Actions | Permissions, allowed actions, workflow permissions |
| Copilot | Seat management |
| Webhooks | Organization webhooks |

## Commands

| Command | Description |
|---------|-------------|
| `init` | Create configuration file interactively |
| `export` | Export current organization settings |
| `plan` | Preview changes |
| `apply` | Apply changes |

### Global Flags

| Flag | Description |
|------|-------------|
| `--org`, `-o` | Target organization (required) |
| `--verbose`, `-v` | Enable verbose output |
| `--quiet`, `-q` | Only show errors |

## Requirements

- GitHub CLI (`gh`) installed and authenticated
- Organization admin permissions

## License

MIT
