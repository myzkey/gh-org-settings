package config

// mergeConfig merges source config into destination config
// Source values override destination values
func mergeConfig(dst, src *Config) *Config {
	if dst == nil {
		dst = &Config{}
	}
	if src == nil {
		return dst
	}

	// Merge Extends
	if len(src.Extends) > 0 {
		dst.Extends = append(dst.Extends, src.Extends...)
	}

	// Merge Profile
	dst.Profile = mergeProfile(dst.Profile, src.Profile)

	// Merge MemberPrivileges
	dst.MemberPrivileges = mergeMemberPrivileges(dst.MemberPrivileges, src.MemberPrivileges)

	// Merge Security
	dst.Security = mergeSecurity(dst.Security, src.Security)

	// Merge RepositoryDefaults
	dst.RepositoryDefaults = mergeRepositoryDefaults(dst.RepositoryDefaults, src.RepositoryDefaults)

	// Merge Actions
	dst.Actions = mergeActions(dst.Actions, src.Actions)

	// Merge Codespaces
	dst.Codespaces = mergeCodespaces(dst.Codespaces, src.Codespaces)

	// Merge Copilot
	dst.Copilot = mergeCopilot(dst.Copilot, src.Copilot)

	// Merge Webhooks (replace if present in source)
	if len(src.Webhooks) > 0 {
		dst.Webhooks = src.Webhooks
	}

	return dst
}

func mergeProfile(dst, src *ProfileConfig) *ProfileConfig {
	if src == nil {
		return dst
	}
	if dst == nil {
		dst = &ProfileConfig{}
	}

	if src.Name != nil {
		dst.Name = src.Name
	}
	if src.Description != nil {
		dst.Description = src.Description
	}
	if src.Email != nil {
		dst.Email = src.Email
	}
	if src.Company != nil {
		dst.Company = src.Company
	}
	if src.Location != nil {
		dst.Location = src.Location
	}
	if src.Blog != nil {
		dst.Blog = src.Blog
	}
	if src.TwitterUsername != nil {
		dst.TwitterUsername = src.TwitterUsername
	}
	if src.HasOrganizationProjects != nil {
		dst.HasOrganizationProjects = src.HasOrganizationProjects
	}
	if src.HasRepositoryProjects != nil {
		dst.HasRepositoryProjects = src.HasRepositoryProjects
	}

	return dst
}

func mergeMemberPrivileges(dst, src *MemberPrivilegesConfig) *MemberPrivilegesConfig {
	if src == nil {
		return dst
	}
	if dst == nil {
		dst = &MemberPrivilegesConfig{}
	}

	if src.DefaultRepositoryPermission != nil {
		dst.DefaultRepositoryPermission = src.DefaultRepositoryPermission
	}
	if src.MembersCanCreateRepositories != nil {
		dst.MembersCanCreateRepositories = src.MembersCanCreateRepositories
	}
	if src.MembersCanCreatePublicRepositories != nil {
		dst.MembersCanCreatePublicRepositories = src.MembersCanCreatePublicRepositories
	}
	if src.MembersCanCreatePrivateRepositories != nil {
		dst.MembersCanCreatePrivateRepositories = src.MembersCanCreatePrivateRepositories
	}
	if src.MembersCanCreateInternalRepositories != nil {
		dst.MembersCanCreateInternalRepositories = src.MembersCanCreateInternalRepositories
	}
	if src.MembersCanCreatePages != nil {
		dst.MembersCanCreatePages = src.MembersCanCreatePages
	}
	if src.MembersCanCreatePublicPages != nil {
		dst.MembersCanCreatePublicPages = src.MembersCanCreatePublicPages
	}
	if src.MembersCanCreatePrivatePages != nil {
		dst.MembersCanCreatePrivatePages = src.MembersCanCreatePrivatePages
	}
	if src.MembersCanForkPrivateRepositories != nil {
		dst.MembersCanForkPrivateRepositories = src.MembersCanForkPrivateRepositories
	}
	if src.WebCommitSignoffRequired != nil {
		dst.WebCommitSignoffRequired = src.WebCommitSignoffRequired
	}
	if src.MembersAllowedRepositoryCreationType != nil {
		dst.MembersAllowedRepositoryCreationType = src.MembersAllowedRepositoryCreationType
	}

	return dst
}

func mergeSecurity(dst, src *SecurityConfig) *SecurityConfig {
	if src == nil {
		return dst
	}
	if dst == nil {
		dst = &SecurityConfig{}
	}

	if src.TwoFactorRequirementEnabled != nil {
		dst.TwoFactorRequirementEnabled = src.TwoFactorRequirementEnabled
	}
	if src.AdvancedSecurityEnabledForNewRepositories != nil {
		dst.AdvancedSecurityEnabledForNewRepositories = src.AdvancedSecurityEnabledForNewRepositories
	}
	if src.DependabotAlertsEnabledForNewRepositories != nil {
		dst.DependabotAlertsEnabledForNewRepositories = src.DependabotAlertsEnabledForNewRepositories
	}
	if src.DependabotSecurityUpdatesEnabledForNewRepositories != nil {
		dst.DependabotSecurityUpdatesEnabledForNewRepositories = src.DependabotSecurityUpdatesEnabledForNewRepositories
	}
	if src.DependencyGraphEnabledForNewRepositories != nil {
		dst.DependencyGraphEnabledForNewRepositories = src.DependencyGraphEnabledForNewRepositories
	}
	if src.SecretScanningEnabledForNewRepositories != nil {
		dst.SecretScanningEnabledForNewRepositories = src.SecretScanningEnabledForNewRepositories
	}
	if src.SecretScanningPushProtectionEnabledForNewRepositories != nil {
		dst.SecretScanningPushProtectionEnabledForNewRepositories = src.SecretScanningPushProtectionEnabledForNewRepositories
	}
	if src.SecretScanningPushProtectionCustomLinkEnabled != nil {
		dst.SecretScanningPushProtectionCustomLinkEnabled = src.SecretScanningPushProtectionCustomLinkEnabled
	}
	if src.SecretScanningPushProtectionCustomLink != nil {
		dst.SecretScanningPushProtectionCustomLink = src.SecretScanningPushProtectionCustomLink
	}

	return dst
}

func mergeRepositoryDefaults(dst, src *RepositoryDefaultsConfig) *RepositoryDefaultsConfig {
	if src == nil {
		return dst
	}
	if dst == nil {
		dst = &RepositoryDefaultsConfig{}
	}

	if src.DefaultBranchName != nil {
		dst.DefaultBranchName = src.DefaultBranchName
	}

	return dst
}

func mergeActions(dst, src *ActionsConfig) *ActionsConfig {
	if src == nil {
		return dst
	}
	if dst == nil {
		dst = &ActionsConfig{}
	}

	if src.EnabledRepositories != nil {
		dst.EnabledRepositories = src.EnabledRepositories
	}
	if src.AllowedActions != nil {
		dst.AllowedActions = src.AllowedActions
	}
	if src.GithubOwnedAllowed != nil {
		dst.GithubOwnedAllowed = src.GithubOwnedAllowed
	}
	if src.VerifiedAllowed != nil {
		dst.VerifiedAllowed = src.VerifiedAllowed
	}
	if len(src.PatternsAllowed) > 0 {
		dst.PatternsAllowed = src.PatternsAllowed
	}
	if src.DefaultWorkflowPermissions != nil {
		dst.DefaultWorkflowPermissions = src.DefaultWorkflowPermissions
	}
	if src.CanApprovePullRequestReviews != nil {
		dst.CanApprovePullRequestReviews = src.CanApprovePullRequestReviews
	}

	return dst
}

func mergeCodespaces(dst, src *CodespacesConfig) *CodespacesConfig {
	if src == nil {
		return dst
	}
	if dst == nil {
		dst = &CodespacesConfig{}
	}

	if src.EnabledForOrganization != nil {
		dst.EnabledForOrganization = src.EnabledForOrganization
	}

	return dst
}

func mergeCopilot(dst, src *CopilotConfig) *CopilotConfig {
	if src == nil {
		return dst
	}
	if dst == nil {
		dst = &CopilotConfig{}
	}

	if src.SeatManagementSetting != nil {
		dst.SeatManagementSetting = src.SeatManagementSetting
	}

	return dst
}
