//go:build api
// +build api

// TestApi runs each YAML example under examples/api/<name>/yaml/ against the
// in-memory provider. The <lang>-api-smoke programs check the other language
// SDKs.

package examples

import (
	"path/filepath"
	"testing"

	"github.com/pulumi/providertest/pulumitest/assertpreview"
	"github.com/pulumi/providertest/pulumitest/assertrefresh"
	"github.com/pulumi/pulumi/sdk/v3/go/auto"
)

// apiCase describes how to exercise one example.
type apiCase struct {
	// Name is the directory under examples/api/<name>/.
	Name string
	// Config returns the config to set on the test stack via SetConfig.
	// Lazy because ServiceProviderTestOrg is mutated by TestMain after
	// package-level initialization.
	Config func() map[string]string
	// UpdateOverrides, when set, are applied between the initial Up and a
	// follow-up Up — exercising the provider's Update operation against
	// the live backend. Each key replaces the same key in Config(); other
	// config carries over. Only one extra Up is performed; if your
	// resource needs a multi-step update flow, write a dedicated test.
	UpdateOverrides func() map[string]string
	// AssertAfterUpdate, when set alongside UpdateOverrides, runs after the
	// follow-up Up with its result and the applied overrides. Use it to
	// assert the update actually landed (e.g. a rotated value echoed back
	// through stack outputs) — a 2xx PATCH that silently no-ops passes the
	// preview/refresh gates, so success alone proves nothing.
	AssertAfterUpdate func(t *testing.T, up auto.UpResult, overrides map[string]string)
	// PreviewOnly runs a preview instead of up, refresh and destroy. Use it
	// when a real create is blocked or unsafe in the shared test org, and
	// say why in a comment.
	PreviewOnly bool
	OneAtATime  bool
	// SkipReason, when non-empty, skips this example.
	SkipReason string
	// Dir overrides the example directory under examples/api/. Defaults to
	// Name when empty. Useful for running multiple tests against the same
	// example (e.g. one for in-place update, another for replace).
	Dir string
}

var apiCases = []apiCase{
	{
		Name:   "webhooks",
		Config: webhookConfig,
		// Mutate the webhook secret (rotation) — verifies the provider
		// Update path actually patches the existing webhook rather than
		// replacing it.
		UpdateOverrides: func() map[string]string {
			return map[string]string{"secretValue": "rotated-" + generateRandomFiveDigits()}
		},
	},
	{
		Name:   "oidc-issuer",
		Config: oidcIssuerConfig,
		// Bump the maxExpiration window — UpdateOidcIssuer should patch
		// the existing issuer registration in place.
		UpdateOverrides: func() map[string]string {
			return map[string]string{"maxExpiration": "7200"}
		},
	},
	{
		Name:   "policy-groups",
		Config: policyGroupsConfig,
	},
	{
		Name:   "policy-group-stack-attachment",
		Config: policyGroupStackAttachmentConfig,
	},
	{
		Name:        "policy-group-account-attachment",
		Config:      policyGroupAccountAttachmentConfig,
		PreviewOnly: true, // Insights account creation needs real cloud creds in the ESC env.
	},
	{
		Name:   "environments",
		Config: environmentsConfig,
		// Rotate the environment tag value — exercises
		// UpdateEnvironmentTag_esc_environments' currentTag/newTag envelope
		// (updateEnvelope metadata) against the live backend.
		UpdateOverrides: func() map[string]string {
			return map[string]string{"tagValue": "env-tag-rotated-" + generateRandomFiveDigits()}
		},
		AssertAfterUpdate: func(t *testing.T, up auto.UpResult, overrides map[string]string) {
			got, ok := up.Outputs["environmentTagValue"]
			if !ok {
				t.Fatal("environmentTagValue missing from stack outputs")
			}
			if got.Value != overrides["tagValue"] {
				t.Errorf("environmentTagValue = %v, want %v — tag PATCH did not land", got.Value, overrides["tagValue"])
			}
		},
	},
	{
		Name:   "approval-rules",
		Config: approvalRulesConfig,
	},
	{
		Name:   "rbac",
		Config: rbacConfig,
		// Rotate the Role description — exercises UpdateRole.
		UpdateOverrides: func() map[string]string {
			return map[string]string{"roleDescription": "Updated description from rbac update test."}
		},
	},
	{
		Name:   "schedules",
		Config: schedulesConfig,
		// Reschedule from 7am → 8am cron — UpdateScheduledDeployment.
		UpdateOverrides: func() map[string]string {
			return map[string]string{"scheduleCron": "0 8 * * *"}
		},
	},
	{
		Name:   "stack",
		Config: stackConfig,
		// Stack api has no top-level Update endpoint — tag mutation goes
		// through separate UpdateStackTags / AddStackTag endpoints we
		// don't yet model. Skip the Update step.
	},
	{
		Name:   "deployment-settings",
		Config: stackConfig,
		// Switch executor image — exercises PatchDeploymentSettings.
		UpdateOverrides: func() map[string]string {
			return map[string]string{"executorImage": "pulumi/pulumi:latest"}
		},
	},
	{
		Name:   "teams",
		Config: teamsConfig,
		// Rotate the team description — exercises UpdateTeam.
		UpdateOverrides: func() map[string]string {
			return map[string]string{"teamDescription": "Rotated description from update test."}
		},
	},
	{
		// Reuses the teams example. Mutates teamSuffix on the second Up,
		// which changes the team's name (a path-param-derived field marked
		// replaceOnChanges) and forces a replace cycle. Without
		// deleteBeforeReplace=true on Team, the engine would create-new-
		// then-delete-old and the new POST would 409-conflict against the
		// still-existing team. With dbr, the engine destroys the old team
		// first, then creates the renamed one.
		Name:   "teams-replace",
		Dir:    "teams",
		Config: teamsConfig,
		UpdateOverrides: func() map[string]string {
			return map[string]string{"teamSuffix": "rep-" + generateRandomFiveDigits()}
		},
	},
	{
		Name:        "access-tokens",
		Config:      accessTokensConfig,
		PreviewOnly: true, // PersonalToken is tied to the caller user; safer not to mutate live state.
	},
	{
		Name:   "agent-pools",
		Config: agentPoolsConfig,
		// Rotate the description — exercises PatchOrgAgentPool.
		UpdateOverrides: func() map[string]string {
			return map[string]string{"poolDescription": "Rotated description from update test."}
		},
	},
	{
		Name:        "insights-account",
		Config:      insightsAccountConfig,
		PreviewOnly: true, // Account creation needs real cloud credentials in the referenced ESC env.
	},
	{
		Name:   "stack-tags",
		Config: stackTagsConfig,
	},
	{
		Name:       "template-sources",
		Config:     templateSourcesConfig,
		OneAtATime: true,
	},
	{
		Name:        "organization-members",
		Config:      organizationMembersConfig,
		PreviewOnly: true, // Adding/removing real users to the test org isn't safe in CI.
	},
	{
		Name:        "audit-log-export",
		Config:      orgOnlyConfig,
		PreviewOnly: true, // Real S3 export needs valid AWS role + bucket.
	},
	{
		Name:        "auth-policy",
		Config:      orgOnlyConfig,
		PreviewOnly: true, // AuthPolicy mutates org-wide auth — preview-only.
	},
	{
		Name:        "default-organization",
		Config:      orgOnlyConfig,
		PreviewOnly: true, // Mutates the caller user's default org.
	},
	{
		Name:        "environment-config",
		Config:      environmentConfigConfig,
		PreviewOnly: true, // Targets an existing ESC environment we don't provision here.
	},
	{
		Name:        "saml-organization",
		Config:      orgOnlyConfig,
		PreviewOnly: true, // Real SAML config needs an IdP EntityDescriptor.
	},
	{
		Name:        "service",
		Config:      serviceCatalogConfig,
		PreviewOnly: true, // Service catalog items reference stacks we don't own.
	},
	{
		Name:        "stack-config",
		Config:      stackConfigCatalogConfig,
		PreviewOnly: true, // StackConfig links to an ESC env we don't provision here.
	},
	{
		Name:        "task",
		Config:      taskConfig,
		PreviewOnly: true, // taskID path-param refers to an existing agent task definition.
	},
	{
		Name:        "vcs-integrations",
		Config:      vcsIntegrationsConfig,
		PreviewOnly: true, // Integration IDs reference existing org-installed VCS apps.
	},
	{
		Name:        "gitlab-instance",
		Config:      gitlabInstanceConfig,
		PreviewOnly: true, // Registering a GitLab instance needs the self-managed GitLab feature on the org.
	},
	{
		Name:        "custom-vcs",
		Config:      customVcsConfig,
		PreviewOnly: true, // Custom VCS registration needs valid creds in the referenced ESC env.
	},
	{
		Name:        "platform-bootstrap",
		Config:      platformBootstrapConfig,
		PreviewOnly: true, // OrgTemplateCollection has no read operation, and DefaultOrganization changes the caller's default org.
	},
	{
		Name:   "esc-webhook",
		Config: escWebhookConfig,
		// Mutate the payload URL on the second Up — exercises
		// UpdateWebhook_esc_environments against the live backend.
		UpdateOverrides: func() map[string]string {
			suffix := generateRandomFiveDigits()
			return map[string]string{"payloadUrl": "https://example.invalid/hook-rotated/" + suffix}
		},
	},
	{
		Name:        "esc-environment-schedule",
		Config:      escEnvironmentScheduleConfig,
		PreviewOnly: true, // Cloud API requires `secretRotationRequest` even for cron-only schedules; modeling that body shape end-to-end is out of scope for this example. Mirrors the equivalent comment in the existing schedules/yaml composite.
	},
	{
		Name:        "esc-revision-tag",
		Config:      escRevisionTagConfig,
		PreviewOnly: true, // Tagging a specific revision needs a definition pushed to the env (revision 1+); a freshly-created api Environment has no revisions, so a real Up would 404.
	},
	{
		Name:        "service-items",
		Config:      serviceItemsConfig,
		PreviewOnly: true, // services:Item attaches stacks to a Service; the referenced stacks aren't provisioned in this example.
	},
	{
		Name:        "agent-automations",
		Config:      orgOnlyConfig,
		PreviewOnly: true, // A real Up schedules a recurring Neo task in the shared test org.
	},
	{
		Name:        "agent-definitions",
		Config:      orgOnlyConfig,
		PreviewOnly: true, // The role and agent names are fixed, so concurrent runs in the shared test org would collide.
	},
	{
		Name:        "neo-usage-caps",
		Config:      orgOnlyConfig,
		PreviewOnly: true, // UsageCap is an org-wide singleton that must be imported, not created.
	},
	{
		Name:        "service-catalog-demo",
		Config:      serviceCatalogDemoConfig,
		PreviewOnly: true, // The service example already runs Service; this checks the demo still resolves.
	},
}

func TestApi(t *testing.T) {
	sweepApiTestState(t)
	for _, ex := range apiCases {
		t.Run(ex.Name, func(t *testing.T) {
			t.Parallel()
			if ex.SkipReason != "" {
				t.Skip(ex.SkipReason)
			}
			if ex.OneAtATime {
				skipUnlessSerializedTests(t)
			}
			runApiCase(t, ex)
		})
	}
}

// runApiCase previews the example, or runs it through up, an optional update,
// preview, refresh and destroy.
func runApiCase(t *testing.T, ex apiCase) {
	dir := ex.Dir
	if dir == "" {
		dir = ex.Name
	}
	test := newExampleTest(t, filepath.Join("api", dir, "yaml"))
	if ex.Config != nil {
		setConfig(t, test, ex.Config())
	}

	if ex.PreviewOnly {
		test.Preview(t)
		return
	}

	// The update step checks that the provider's Update operation patches the
	// resource; without it, the run only proves that Create works.
	test.Up(t)
	if ex.UpdateOverrides != nil {
		overrides := ex.UpdateOverrides()
		setConfig(t, test, overrides)
		upResult := test.Up(t)
		if ex.AssertAfterUpdate != nil {
			ex.AssertAfterUpdate(t, upResult, overrides)
		}
	}
	previewResult := test.Preview(t)
	assertpreview.HasNoChanges(t, previewResult)
	refreshResult := test.Refresh(t)
	assertrefresh.HasNoChanges(t, refreshResult)
	test.Destroy(t)
}

// --- Per-example config helpers ------------------------------------------

func orgOnlyConfig() map[string]string {
	return map[string]string{
		"organizationName": ServiceProviderTestOrg,
	}
}

func webhookConfig() map[string]string {
	suffix := generateRandomFiveDigits()
	return map[string]string{
		"organizationName": ServiceProviderTestOrg,
		"secretValue":      "shhh-" + suffix,
		"hookSuffix":       suffix,
	}
}

func approvalRulesConfig() map[string]string {
	return map[string]string{
		"organizationName": ServiceProviderTestOrg,
		"groupName":        "api-approvers-" + generateRandomFiveDigits(),
	}
}

func policyGroupsConfig() map[string]string {
	return map[string]string{
		"organizationName": ServiceProviderTestOrg,
		"groupName":        "api-pg-" + generateRandomFiveDigits(),
	}
}

func policyGroupStackAttachmentConfig() map[string]string {
	suffix := generateRandomFiveDigits()
	return map[string]string{
		"organizationName": ServiceProviderTestOrg,
		"groupName":        "api-pg-attach-" + suffix,
		"projectName":      "api-pg-attach-proj-" + suffix,
		"stackName":        "dev-" + suffix,
	}
}

func policyGroupAccountAttachmentConfig() map[string]string {
	suffix := generateRandomFiveDigits()
	return map[string]string{
		"organizationName":    ServiceProviderTestOrg,
		"groupName":           "api-pg-acct-grp-" + suffix,
		"accountSuffix":       suffix,
		"insightsEnvironment": "insights/credentials",
	}
}

func environmentsConfig() map[string]string {
	suffix := generateRandomFiveDigits()
	return map[string]string{
		"organizationName": ServiceProviderTestOrg,
		"projectName":      "api-envs-" + suffix,
		"envSuffix":        suffix,
		"tagValue":         "env-tag-initial",
	}
}

func rbacConfig() map[string]string {
	return map[string]string{
		"organizationName": ServiceProviderTestOrg,
		"nameSuffix":       generateRandomFiveDigits(),
		"roleDescription":  "Read-only access to stacks, created by the api rbac example.",
	}
}

func schedulesConfig() map[string]string {
	suffix := generateRandomFiveDigits()
	return map[string]string{
		"organizationName": ServiceProviderTestOrg,
		"projectName":      "api-schedules-" + suffix,
		"stackName":        "dev-" + suffix,
		"envName":          "api-sched-env-" + suffix,
		"scheduleCron":     "0 7 * * *",
	}
}

func stackConfig() map[string]string {
	suffix := generateRandomFiveDigits()
	return map[string]string{
		"organizationName": ServiceProviderTestOrg,
		"projectName":      "api-stack-" + suffix,
		"stackName":        "dev-" + suffix,
		"stackPurpose":     "demo",
		"executorImage":    "pulumi-cli",
	}
}

func teamsConfig() map[string]string {
	return map[string]string{
		"organizationName": ServiceProviderTestOrg,
		"teamSuffix":       generateRandomFiveDigits(),
		"teamDescription":  "A team created by the api example.",
	}
}

func oidcIssuerConfig() map[string]string {
	cfg := oidcIssuerTestConfig()
	cfg["organizationName"] = ServiceProviderTestOrg
	cfg["issuerSuffix"] = generateRandomFiveDigits()
	cfg["maxExpiration"] = "3600"
	return cfg
}

func accessTokensConfig() map[string]string {
	return map[string]string{
		"organizationName": ServiceProviderTestOrg,
		"tokenSuffix":      generateRandomFiveDigits(),
		"tokenDescription": "api access-tokens example",
	}
}

func agentPoolsConfig() map[string]string {
	return map[string]string{
		"organizationName": ServiceProviderTestOrg,
		"poolSuffix":       generateRandomFiveDigits(),
		"poolDescription":  "api example agent pool",
	}
}

func insightsAccountConfig() map[string]string {
	return map[string]string{
		"organizationName":    ServiceProviderTestOrg,
		"accountSuffix":       generateRandomFiveDigits(),
		"insightsEnvironment": "insights/credentials",
	}
}

func stackTagsConfig() map[string]string {
	suffix := generateRandomFiveDigits()
	return map[string]string{
		"organizationName": ServiceProviderTestOrg,
		"projectName":      "api-stack-tags-" + suffix,
		"stackName":        "dev-" + suffix,
		"tagValue":         "api-tag-" + suffix,
	}
}

func templateSourcesConfig() map[string]string {
	return map[string]string{
		"organizationName": ServiceProviderTestOrg,
		"templateSuffix":   generateRandomFiveDigits(),
		"sourceUrl":        "https://github.com/pulumi/examples",
	}
}

func organizationMembersConfig() map[string]string {
	return map[string]string{
		"organizationName": ServiceProviderTestOrg,
		"memberLogin":      "pulumi-bot",
		"memberRole":       "member",
	}
}

func environmentConfigConfig() map[string]string {
	suffix := generateRandomFiveDigits()
	return map[string]string{
		"organizationName": ServiceProviderTestOrg,
		"projectName":      "api-envcfg-" + suffix,
		"envName":          "api-envcfg-env-" + suffix,
	}
}

func serviceCatalogConfig() map[string]string {
	return map[string]string{
		"organizationName": ServiceProviderTestOrg,
		"serviceSuffix":    generateRandomFiveDigits(),
	}
}

func serviceCatalogDemoConfig() map[string]string {
	return map[string]string{
		"organizationName": ServiceProviderTestOrg,
		"nameSuffix":       generateRandomFiveDigits(),
	}
}

func stackConfigCatalogConfig() map[string]string {
	suffix := generateRandomFiveDigits()
	return map[string]string{
		"organizationName": ServiceProviderTestOrg,
		"projectName":      "api-stack-config-" + suffix,
		"stackName":        "dev-" + suffix,
		"hookUrl":          "https://example.invalid/hooks/" + suffix,
		"envRef":           "organization/credentials",
	}
}

func taskConfig() map[string]string {
	return map[string]string{
		"organizationName": ServiceProviderTestOrg,
		"taskSuffix":       generateRandomFiveDigits(),
		"taskID":           "api-task-" + generateRandomFiveDigits(),
	}
}

func vcsIntegrationsConfig() map[string]string {
	suffix := generateRandomFiveDigits()
	return map[string]string{
		"organizationName":              ServiceProviderTestOrg,
		"githubIntegrationId":           "gh-" + suffix,
		"githubEnterpriseIntegrationId": "ghe-" + suffix,
		"gitlabIntegrationId":           "gl-" + suffix,
		"bitbucketIntegrationId":        "bb-" + suffix,
		"azureDevOpsIntegrationId":      "ado-" + suffix,
	}
}

func gitlabInstanceConfig() map[string]string {
	return map[string]string{
		"organizationName": ServiceProviderTestOrg,
		"instanceSuffix":   generateRandomFiveDigits(),
		"gitlabUrl":        "https://gitlab.example.invalid",
	}
}

func customVcsConfig() map[string]string {
	return map[string]string{
		"organizationName": ServiceProviderTestOrg,
		"vcsSuffix":        generateRandomFiveDigits(),
		"baseUrl":          "https://git.example.invalid",
		"envRef":           "organization/vcs-credentials",
	}
}

func platformBootstrapConfig() map[string]string {
	return map[string]string{
		"organizationName":    ServiceProviderTestOrg,
		"suffix":              generateRandomFiveDigits(),
		"prodApprovalEnabled": "true",
		"slackWebhookUrl":     "https://hooks.slack.com/services/T00000000/B00000000/v2platformbootstrap",
		"pagerDutyWebhookUrl": "https://events.pagerduty.com/v2/enqueue",
	}
}

func escWebhookConfig() map[string]string {
	suffix := generateRandomFiveDigits()
	return map[string]string{
		"organizationName": ServiceProviderTestOrg,
		"projectName":      "api-esc-hook-" + suffix,
		"envName":          "env-with-hook-" + suffix,
		"hookName":         "hook-" + suffix,
		"payloadUrl":       "https://example.invalid/hook/" + suffix,
		"secretValue":      "shhh-" + suffix,
	}
}

func escEnvironmentScheduleConfig() map[string]string {
	suffix := generateRandomFiveDigits()
	return map[string]string{
		"organizationName": ServiceProviderTestOrg,
		"projectName":      "api-esc-sched-" + suffix,
		"envName":          "env-with-schedule-" + suffix,
		"scheduleCron":     "0 7 * * *",
	}
}

func escRevisionTagConfig() map[string]string {
	suffix := generateRandomFiveDigits()
	return map[string]string{
		"organizationName": ServiceProviderTestOrg,
		"projectName":      "api-esc-revtag-" + suffix,
		"envName":          "env-with-revtag-" + suffix,
		"tagName":          "stable-" + suffix,
		"tagRevision":      "1",
	}
}

func serviceItemsConfig() map[string]string {
	return map[string]string{
		"organizationName": ServiceProviderTestOrg,
		"serviceSuffix":    generateRandomFiveDigits(),
		"ownerType":        "team",
		"ownerName":        "platform",
	}
}
