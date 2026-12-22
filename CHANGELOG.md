# CHANGELOG

## 1.11.0

### Improvements

- Added the `EnvironmentRotationSettings` resource, which sets the service principal or team that runs an environment's secret rotations. Pulumi Cloud is starting to require one before it accepts an `EnvironmentRotationSchedule`. [#1567](https://github.com/pulumi/pulumi-pulumiservice/issues/1567)

## 1.10.1

### Bug Fixes

- Fixed the Java SDK not being published to Maven Central since v1.4.0: its Gradle group was `com.pulumi.` instead of `com.pulumi`, which Maven Central rejects [#1416](https://github.com/pulumi/pulumi-pulumiservice/issues/1416)

## 1.10.0

### Improvements

- Added the `ServicePrincipal` resource for managing service principals and their organization roles. A service principal can be granted entity access with `OrganizationMemberEntityAccess`, using its `login` as the username [#1475](https://github.com/pulumi/pulumi-pulumiservice/issues/1475)
- Added `operationContext.servicePrincipal` and `operationContext.roleId` to `DeploymentSettings`, to run a stack's deployments as a service principal or with an organization role [#1475](https://github.com/pulumi/pulumi-pulumiservice/issues/1475)

## 1.9.0

### Bug Fixes

- Fixed `DeploymentSettings` with a `github` or `vcs` block reporting changes on every refresh, because Pulumi Cloud returns GitHub settings in both blocks [#1201](https://github.com/pulumi/pulumi-pulumiservice/issues/1201)
- Marked properties that carry credentials as secret: the S3-compatible configuration on `api.AuditLogExportConfiguration`, the source, executor and operation contexts on `api.deployments.Settings`, and the request and definition on `api.deployments.ScheduledDeployment`. [#1446](https://github.com/pulumi/pulumi-pulumiservice/issues/1446)
- Stopped marking `hasSecret` on webhooks, `secretRotationRequest` on `api.esc.EnvironmentSchedule` and `groupAccessTokenExpiration` on `api.integrations.GitLabIntegration` as secret, so their values show in previews. [#1446](https://github.com/pulumi/pulumi-pulumiservice/issues/1446)

## 1.8.0

### Improvements

- Added the `getTeam` and `getTeams` functions, which look up the teams of an organization. They report `everyone` for the Everyone team, which every admin and member of an organization is in, never billing managers. Pulumi manages the Everyone team, so grant to it by name, `everyone`, with `TeamStackPermission` or `TeamEnvironmentPermission` instead of managing it with `Team`.
- `name` on `OrgAccessToken` and `TeamAccessToken` is now optional. When it's omitted, Pulumi generates a name from the resource's logical name plus a random suffix, within Pulumi Cloud's 40-character limit for token names, or follows the stack's autonaming configuration. An update keeps the generated name, and a replacement gets a new one. [#1211](https://github.com/pulumi/pulumi-pulumiservice/issues/1211)
- `displayName` on `Webhook` and `name` on `AgentPool`, `ApprovalRule`, `OidcIssuer` and `OrganizationRole` are now optional. When one is omitted, Pulumi generates it from the resource's logical name plus a random suffix, within Pulumi Cloud's length limit for that name, or follows the stack's autonaming configuration. For an `AgentPool`, characters that Pulumi Cloud doesn't allow in pool names become hyphens. [#1331](https://github.com/pulumi/pulumi-pulumiservice/issues/1331)
- Creating a `Team` whose `members` leaves out the user creating it now warns that Pulumi Cloud added that user to the team, and that the next update to `members` removes them. [#1348](https://github.com/pulumi/pulumi-pulumiservice/pull/1348)
- `DeploymentSettings` GCP OIDC has a new `projectNumber` property, which replaces `projectId`. `projectId` is deprecated: despite its name, it takes the project number, not the project ID. A value that isn't a number now fails at preview instead of when a deployment runs. In the Go SDK, `projectId` on outputs is now a `*string`. [#491](https://github.com/pulumi/pulumi-pulumiservice/issues/491)
- `name` on `PolicyGroup` is now optional. When it's omitted, Pulumi generates it from the resource's logical name plus a random suffix, within Pulumi Cloud's 100-character limit, or follows the stack's autonaming configuration. Characters that Pulumi Cloud doesn't allow in policy group names become hyphens. [#1333](https://github.com/pulumi/pulumi-pulumiservice/issues/1333)
- `name` on a `Team` with `teamType: pulumi` is no longer required. When it's omitted, Pulumi generates it from the resource's logical name plus a random suffix, within Pulumi Cloud's 100-character limit, or follows the stack's autonaming configuration. Characters that Pulumi Cloud doesn't allow in team names, including spaces, become hyphens. `github` teams are unchanged. [#1332](https://github.com/pulumi/pulumi-pulumiservice/issues/1332)
- `TeamAccessToken` has a new optional `expires` input, an RFC 3339 date-time such as `2027-06-30T17:00:00Z`, for creating a token that expires. Changing it replaces the token. [#1216](https://github.com/pulumi/pulumi-pulumiservice/issues/1216)

### Bug Fixes

- Changing any input on an `OrgAccessToken` or `TeamAccessToken` replaces the token, and the replacement failed with `409 Conflict: token name already exists` because Pulumi Cloud doesn't let a new token reuse a deleted token's name. When `name` is omitted, the replacement now gets a new generated name and succeeds. This works for existing tokens too: removing `name` from the program keeps the current name until the next replacement. With an explicit `name`, change the name along with the other input. [#1211](https://github.com/pulumi/pulumi-pulumiservice/issues/1211), [#1216](https://github.com/pulumi/pulumi-pulumiservice/issues/1216)
- Destroying a `TemplateSource`, `ApprovalRule` or `OidcIssuer`, or refreshing an `OidcIssuer`, crashed the provider when the request got no response from Pulumi Cloud, such as on a network error or timeout. These operations now report the error. [#1362](https://github.com/pulumi/pulumi-pulumiservice/pull/1362)
- Destroying an `OrgAccessToken` no longer prints the token's API path to the provider's output. [#1362](https://github.com/pulumi/pulumi-pulumiservice/pull/1362)
- Destroying a resource that was already deleted outside Pulumi failed with `404 Not Found` for most resources, including `Stack`, `Team`, `Environment`, `Webhook`, the access token resources and the schedule resources. Destroy now treats the resource as deleted and succeeds. [#1350](https://github.com/pulumi/pulumi-pulumiservice/pull/1350)
- Updated the Go toolchain used to build the provider to 1.26.10, picking up the latest Go standard library security fixes [#1285](https://github.com/pulumi/pulumi-pulumiservice/issues/1285)
- Replacing a `PolicyGroup` always deleted the old group before creating the new one, which left its stacks and accounts without policy enforcement in between. A replacement now deletes first only when it keeps the same name. A replacement with a new name, including a generated one, is created before the old group is deleted. [#1333](https://github.com/pulumi/pulumi-pulumiservice/issues/1333)

## 1.7.0

### Improvements

- Added the `OrganizationMemberEntityAccess` resource, which grants one organization member a permission on one stack, environment or Insights account, for the [entity access](https://www.pulumi.com/docs/administration/concepts/rbac/entities/) feature. Name the member and the entity, and set `permission` to a built-in permission set such as `stack-write`, or `permissionSetId` to a custom one. Each resource manages one member's grant on one entity and leaves other grants untouched, including the grants of the same member on other entities.
- Added `reader`, `builder` and `maintainer` as values of `OrganizationMember.role`, and as roles reported by `getOrganizationMember` and `getOrganizationMembers`. They exist only in organizations that use the stored default roles, and Pulumi Cloud rejects them elsewhere. The provider resolves each to the organization's role ID, because the member API does not accept them by name. `getOrganizationMember` and `getOrganizationMembers` now report members on these roles with `role` instead of `roleId`.
- Added the `OrganizationDefaultRole` resource, which sets the default role of an organization: the role that members without an explicit role follow. It takes a built-in role in `role` (`reader`, `builder` or `maintainer`) or a custom role in `roleId`. Pulumi Cloud cannot clear the default role, so destroying the resource leaves the current default in place.

### Bug Fixes

- `OrganizationMember` with `role: member` now follows the organization's default role, the way members added in the console do, instead of being pinned to the default role's ID. `pulumi refresh` no longer reports a diff for these members, and a member listing without a fine-grained role keeps the declared `role` or `roleId`. [#1317](https://github.com/pulumi/pulumi-pulumiservice/pull/1317), [#1318](https://github.com/pulumi/pulumi-pulumiservice/pull/1318)

## 1.6.0

### Breaking Changes

- `getPolicyPack` now takes a string `versionTag` input, for example `1.4.1`, the version shown in Pulumi Cloud. It replaces the integer `version` input. No working code needs migrating: the old input never worked, because Pulumi Cloud looks policy pack versions up by tag. [#1012](https://github.com/pulumi/pulumi-pulumiservice/issues/1012)
- `getPolicyPack`'s `policies` output is now a list of maps of any value, instead of a list of string maps, so each policy's nested `configSchema` object comes through intact. In Go, `LookupPolicyPackResultOutput.Policies()` now returns `pulumi.MapArrayOutput` instead of `pulumi.StringMapArrayOutput`. No working code needs migrating: `getPolicyPack` always failed in earlier releases. [#1207](https://github.com/pulumi/pulumi-pulumiservice/issues/1207)

### Improvements

- Added the preview `pulumiservice:api/agents:Definition` resource for managing Custom Agent definitions, including their agent role, integrations, instructions, approval mode, and paused state. An accompanying example creates a role, Custom Agent, and webhook automation that runs as the agent. [#1301](https://github.com/pulumi/pulumi-pulumiservice/pull/1301)
- Added an `expires` input to `AccessToken`, so a personal access token can expire. It takes an RFC 3339 date-time such as `2027-06-30T17:00:00Z`, like `OrgAccessToken`'s `expires`. Changing it replaces the token. [#1215](https://github.com/pulumi/pulumi-pulumiservice/issues/1215)
- Added `deployTags` and `tagFilters` to the `github` and `vcs` settings of `DeploymentSettings`, so a deployment can run when a matching git tag is pushed. Set `deployCommits` to `false` when you enable `deployTags`, because Pulumi Cloud rejects the two together [#1042](https://github.com/pulumi/pulumi-pulumiservice/issues/1042)
- Added an Import section to the docs of every `pulumiservice:index:*` resource, giving the ID format, a sample `pulumi import` command, and caveats such as secrets that can't be read back. `DeploymentSettings` and `Webhook` import docs now render as their own section instead of inline in the description. No behavior change. [#344](https://github.com/pulumi/pulumi-pulumiservice/issues/344)
- Documented that `Webhook` supports ESC environment webhooks, and which properties select an organization, stack or environment webhook. No behavior change. [#482](https://github.com/pulumi/pulumi-pulumiservice/issues/482)
- Documented that `Stack.forceDestroy` defaults to `false`. No behavior change. [#498](https://github.com/pulumi/pulumi-pulumiservice/issues/498)
- Documented that the `accessToken` provider config is optional and falls back to `PULUMI_ACCESS_TOKEN`, then to your `pulumi login` credentials. No behavior change. [#495](https://github.com/pulumi/pulumi-pulumiservice/issues/495)
- Clarified that `DeploymentSettings` `operationContext.oidc.gcp.projectId` takes the GCP project number, not the project ID, and how to look it up. No behavior change. [#491](https://github.com/pulumi/pulumi-pulumiservice/issues/491)
- Added `expires` and `roleId` inputs to `OrgAccessToken`. `expires` takes an RFC 3339 date-time such as `2027-06-30T17:00:00Z`. `roleId` assigns a custom role and is mutually exclusive with `admin: true`. [#1184](https://github.com/pulumi/pulumi-pulumiservice/issues/1184)
- Added the `buildRolePermissions` function, which builds a complete `OrganizationRole.permissions` tree from organization-level access and rules for stacks, environments, and cloud accounts (`InsightsAccount`), without writing the `__type` wire format by hand. This is the same model as the role editor in the Pulumi Cloud console. Each rule grants scopes on every entity of its type, on one specific entity, or on entities whose tags match. Tag conditions use the new `TagCondition` and `TagOperator` types (`equals`, `notEquals`, `exists`, `notExists`) and mean the same as in `buildStackMatchRule`. Each rule list accepts only scopes for its own entity type, so a scope can't be granted on the wrong kind of entity. The output of the other `build*Permissions` helpers can be folded in through `additionalEntries`. [#1161](https://github.com/pulumi/pulumi-pulumiservice/issues/1161)
- Added the `RbacOrganizationScope`, `RbacStackScope`, `RbacEnvironmentScope`, and `RbacAccountScope` enums, so `buildRolePermissions` scopes can be written as, for example, `RbacStackScope.StackRead` instead of `"stack:read"`. They are generated from the Pulumi Cloud scope catalog. [#1161](https://github.com/pulumi/pulumi-pulumiservice/issues/1161)
- Added the `getStack` function, which returns an existing stack's `stackId` and tags, for `buildRolePermissions` rules that select one stack by `id`. [#1161](https://github.com/pulumi/pulumi-pulumiservice/issues/1161)
- Deprecated `buildAllowPermissions`, `buildStackScopedPermissions`, `buildEnvironmentScopedPermissions`, and `buildInsightsAccountScopedPermissions`, which take scopes as untyped strings. Use `buildRolePermissions`, whose typed rules do the same thing: `organizationScopes` or an `all: true` rule in place of `buildAllowPermissions`, and a rule that sets `id` in place of the scoped helpers. If a scope you need isn't in the enums yet, upgrade the provider. The deprecated functions still work. [#1161](https://github.com/pulumi/pulumi-pulumiservice/issues/1161)
- Added a complete example to the `OrganizationRole` docs, and rewrote the `permissions` docs to lead with the helper functions. They also note that roles granting scopes directly open read-only in the Pulumi Cloud console's role editor. [#1161](https://github.com/pulumi/pulumi-pulumiservice/issues/1161)

### Bug Fixes

- Fixed refresh removing a webhook automation's `trigger.webhookSecret` from state. Pulumi Cloud returns this secret only when the automation is created; the provider now retains that create-time value across later reads. [#1301](https://github.com/pulumi/pulumi-pulumiservice/pull/1301)
- Fixed `OrganizationMember` failing to set or reset the `member` role in organizations that use the Reader, Builder and Maintainer roles, where Pulumi Cloud no longer lists a `member` role. The provider now uses the organization's default role instead.
- Fixed `getPolicyPack` always failing with `policy pack not found`, whether or not a version was given. It now requests versions by tag, and resolves the latest version from the organization's policy pack list. [#1012](https://github.com/pulumi/pulumi-pulumiservice/issues/1012)
- `Environment` no longer replaces the environment when `organization`, `project` or `name` changes only in case. Pulumi Cloud looks environments up case-insensitively, so the replace deleted the environment and its revision history to recreate the same one. Other replaces now create the new environment before deleting the old one, Pulumi's default order. [#1214](https://github.com/pulumi/pulumi-pulumiservice/pull/1214)
- Changing only the `config` of a policy pack on a `pulumiservice:index:PolicyGroup` now updates the pack in Pulumi Cloud. Previously `pulumi up` reported the update but sent nothing, so the pack kept its old config. [#1205](https://github.com/pulumi/pulumi-pulumiservice/issues/1205)
- On `pulumiservice:index:PolicyGroup`, removing a child account from `accounts` while its parent account is still listed is no longer reported as a change, because Pulumi Cloud keeps child accounts with their parent. Changing `organizationName` now replaces the group, as the docs say, instead of attempting an update. [#1205](https://github.com/pulumi/pulumi-pulumiservice/issues/1205)
- `Environment` refresh no longer removes the environment from state when Pulumi Cloud returns an error other than 404, such as an authentication or network error. It now reports the error. `Environment` updates also report API errors, which were previously ignored. [#1204](https://github.com/pulumi/pulumi-pulumiservice/issues/1204)

## 1.5.0

### Improvements

- Added the `getOrganizationRole` function, which looks up a role by the name shown in the Pulumi Cloud console, and `getOrganizationRoles`, which lists an organization's built-in and custom roles. Use the returned `roleId` instead of hardcoding role IDs. [#1185](https://github.com/pulumi/pulumi-pulumiservice/issues/1185)
- Documented that `OrgAccessToken` must be created and deleted by a provider authenticated as a user, for example with a personal access token. Pulumi Cloud rejects organization and team access tokens, even Admin ones, with `403 Machine tokens are not allowed to perform this operation`. `TeamAccessToken` has no such restriction. No behavior change. [#1112](https://github.com/pulumi/pulumi-pulumiservice/issues/1112)
- Clarified the `AccessToken`, `OrgAccessToken` and `TeamAccessToken` descriptions. `AccessToken` now states that it creates a personal access token. No behavior change. [#1183](https://github.com/pulumi/pulumi-pulumiservice/pull/1183)
- Added the `buildStackMatchRule` and `buildAccountMatchRule` functions, which build a policy group's stack or Insights account match rule from tag rules, without writing Pulumi Cloud's `__type` expression format by hand. An entity matches if it matches any rule, and a rule matches when all of its conditions hold. Each condition compares one tag with `equals`, `notEquals`, `exists`, or `notExists`. Match rules are a preview feature of Pulumi Cloud. [#1172](https://github.com/pulumi/pulumi-pulumiservice/pull/1172)

### Bug Fixes

- Removing `stackMatchRule` or `accountMatchRule` from a `pulumiservice:api:PolicyGroup` now removes the rule in Pulumi Cloud. Previously the update re-sent the prior rule, so the rule stayed in place while `pulumi up` reported success and refresh showed no drift.
- Changing `mode` on a `pulumiservice:api:PolicyGroup` now replaces the group. Pulumi Cloud fixes the mode at creation, so the in-place update the provider used to send was silently ignored. Adding `mode` to a program for a group that already has that mode, for example after `pulumi import` or when moving off the deprecated `entityType`, is not a change and does not replace the group. Neither is removing `mode` from a program.

  **Check for a replace after upgrading.** If you changed `mode` on an existing group with an earlier version, Pulumi Cloud kept the original mode, and your program and the group now disagree. After the first refresh with this version, the next `pulumi up` deletes and recreates the group with your program's mode. The new group starts with no policy packs, and stacks or accounts added through `PolicyGroupStackAttachment` or `PolicyGroupInsightsAccountAttachment` are not re-added automatically. After upgrading, run `pulumi preview --refresh` and look for a replace on `pulumiservice:api:PolicyGroup`. To keep the group, set `mode` in your program to the group's current mode. To accept the recreate, run `pulumi up`, then `pulumi refresh` and `pulumi up` again to restore the attachments.
- Updated the Pulumi Cloud SDK so `OrganizationRole.permissions` and the permission builder helpers accept scopes and permission descriptor types that Pulumi Cloud added recently. The previous version rejected them, or silently dropped scopes it didn't recognize. [#1162](https://github.com/pulumi/pulumi-pulumiservice/issues/1162)

## 1.4.0

### Breaking Changes

- `getPolicyPacks.policyPacks` is now a list of typed `PolicyPackSummary` objects instead of an untyped string map (`[]map[string]string` in Go, `{[key: string]: string}[]` in TypeScript, `Sequence[Mapping[str, str]]` in Python). The wire format is unchanged. The previous SDK type came from an inline object in the schema's array `items`, which schema generation flattens to a bare `object`, so it could not represent `versions` (a list of integers) or `versionTags` (a list of strings), and could not carry the new `source` and `publisher` fields. Impact by language:
  - **Go**: no working code to migrate. The old type could not deserialize `versions`. The plain `GetPolicyPacks` invoke returned an empty list with no error, and the `GetPolicyPacksOutput` invoke failed with `expected a string, got a []`. Read fields such as `pack.Name` from the new type.
  - **Python**: no working code to migrate. The old annotation made `get_policy_packs()` raise during deserialization before any user code ran. The new `PolicyPackSummary` is a `dict` subclass keyed by snake_case: use `pack.display_name` or `pack["display_name"]`. `pack["displayName"]` raises `KeyError`.
  - **TypeScript**: compile-time only. Runtime values are identical and `pack.name` keeps working. Dynamic indexing (`pack[someVariable]`) and passing the array to a `{[key: string]: string}[]` parameter no longer type-check.
  - **.NET / Java**: the only languages where the old surface worked, and only for `name` and `displayName`. Replace dictionary access with typed properties: `pack["name"]` becomes `pack.Name` in .NET and `pack.get("name")` becomes `pack.name()` in Java. `versions` and `versionTags`, previously null or empty, now carry values.

  `getPolicyPack` (singular) is unchanged apart from the new optional fields. Invoke results are not persisted in state, so there is no state migration, refresh drift, or import impact. [#1013](https://github.com/pulumi/pulumi-pulumiservice/issues/1013)

### Improvements

- `DeploymentSettings.executorContext` gained an optional `credentials` object (`username` plus a secret `password`), so a custom `executorImage` can be pulled from a private container registry. Pulumi Cloud has always accepted these credentials; they were simply not exposed by this provider. The field is additive — `executorImage` remains a plain string and programs that do not set `credentials` serialize exactly as before. The password is encrypted at rest by Pulumi Cloud and is marked secret in your stack state even if your program passes it as a plain string literal, so it is never written to state in the clear. As with the other deployment-settings secrets, Pulumi Cloud never returns the password in plaintext, so refresh preserves the value from your program's inputs and `pulumi import` fills it with a placeholder to replace by hand. [#170](https://github.com/pulumi/pulumi-pulumiservice/issues/170)
- `getPolicyPacks` and `getPolicyPack` now return `source` and `publisher` for each policy pack, so programs can distinguish packs published by Pulumi (`source: pulumi`, `publisher: pulumi` — e.g. `cis-aws`) from packs published by your own organization (`source: private`) without matching on Pulumi's `<framework>-<cloud>` name convention, which silently goes stale whenever Pulumi publishes a pack that doesn't fit the pattern. Both fields are optional and are omitted when the provider cannot determine registry metadata for a pack, so treat an absent value as unknown rather than as "not published by Pulumi". On a backend that does not serve the policy pack registry (an older or self-hosted Pulumi Cloud), the fields are omitted for every pack and a warning is emitted; any other registry failure fails the invoke rather than silently returning packs with no publisher. [#1013](https://github.com/pulumi/pulumi-pulumiservice/issues/1013)
- Documented that `OrganizationRole` manages only permission descriptors with `uxPurpose="role"`, and pointed at `pulumiservice:api:Role` for the other kinds (for example `policy`). The restriction was already enforced but undocumented, so the guard's error read as a provider limitation rather than a pointer to the resource that does support it. No behavior change. [#1022](https://github.com/pulumi/pulumi-pulumiservice/issues/1022)
- Refreshed the embedded Pulumi Cloud OpenAPI spec. The previous spec still described the `/api/preview/registry/policypacks` routes, which Pulumi Cloud has since removed in favor of the GA `/api/registry/policypacks` routes; code written against the vendored spec was calling routes that no longer resolve.
- Added `pulumiservice.api.neo.UsageCap` for capping an organization's monthly Neo spend. It is a `PUT`-shaped singleton keyed on `{orgName}`, so create and update are the same call, and it requires `import` to adopt a cap that already exists rather than overwriting it. Deleting the resource removes the cap rather than restoring a prior value. The per-member equivalent is intentionally not exposed: Pulumi Cloud offers only a collection GET for member caps, leaving the resource with no read operation and therefore no refresh, no import, and no working `requireImport` guard.
- `api.agents.Task` gained a `role` input/output for running a task under an assumed RBAC role, and a `vcsProvider` output identifying the version control system a task targets.
- `api.integrations.GitHubIntegration` and `api.integrations.GitHubEnterpriseIntegration` gained `disableDraftPRComments` and `individualAuthEnabled`.
- `api.services.Item` gained a `maxResults` input.
- Added `roleID` field to OIDC Issuer policies for role-based authentication policies

### Bug Fixes

- Fixed `Stack.forceDestroy` forcing a replacement of the stack. The flag is only consulted at delete time, but v1.1.0 declared it `replaceOnChanges`, and providers before v1.1.0 wrote it to state only when `true` — so on the first update after upgrading a 0.x-created `Stack`, the diff `forceDestroy: <absent> → false` scheduled a replacement, which then failed because the stack already exists. Changing `forceDestroy` is now a state-only update, and state that omits the flag no longer diffs against a program that leaves it unset. The SDKs declared the same replacement client-side, so both the SDK package and the provider plugin must be on a fixed version. [#1093](https://github.com/pulumi/pulumi-pulumiservice/issues/1093)
- Fixed `DeploymentSettings` git auth credentials being written to state in plaintext when the program supplies them as non-secret values. All four `sourceContext.git.gitAuth` credentials (`sshAuth.sshPrivateKey`, `sshAuth.password`, `basicAuth.username` and `basicAuth.password`) are declared `secret` in the schema, but that flag only drives SDK codegen for a resource's own top-level properties and reaches a property nested inside a type only in the .NET SDK — so in every other language a plain value was recorded verbatim in the stack's state `inputs`. The provider now marks all four secret in `Check`, and `basicAuth.username` is handled as an encrypted twin-value secret on create, refresh and import like the other three. [#1037](https://github.com/pulumi/pulumi-pulumiservice/issues/1037)

  Upgrade behavior for existing stacks:

  - State `inputs` heal on the next `pulumi up`, with no diff shown.
  - `sshPrivateKey` and both passwords were always sent to Pulumi Cloud flagged as secrets, so they were already encrypted at rest and their state `outputs` already read `[secret]`.
  - `basicAuth.username` was previously sent unflagged, so Pulumi Cloud stored it unencrypted. Because the change of secretness alone produces no diff, the value stays unencrypted server-side — and plaintext in state `outputs` — until the `DeploymentSettings` resource is next actually updated for some other reason.

  Two things this fix cannot undo: a stack that is never updated again keeps its plaintext inputs, and earlier state versions retained by the backend still contain the plaintext. **Anyone who has committed a state file, or uses a backend where prior state versions are readable, should rotate the affected credentials.**
- Fixed `api.esc.EnvironmentTag` sending an empty request body on in-place value updates, which made every tag value change fail. `UpdateEnvironmentTag`'s body nests the prior value under `currentTag` and the desired one under `newTag` for optimistic concurrency; the generic update path maps body fields to same-named flat inputs, so neither wrapper was populated. Update now hand-shapes the envelope from prior state and new inputs. [#1001](https://github.com/pulumi/pulumi-pulumiservice/pull/1001)
- Fixed `pulumi refresh` never detecting drift on `pulumiservice:api:*` resources. `Read` returned the stored inputs verbatim, and the engine's input-driven refresh diff therefore always reported no changes, so out-of-band edits (e.g. changing an `api.Role` permission set in the console) were invisible to both `pulumi refresh` and `pulumi up --refresh`. Refresh now projects the freshly-read server state onto the existing input keys, recursing key-wise into nested objects and element-wise into arrays so server-populated siblings (e.g. system tags on `GetStack`, or the response-only fields of `GetService`'s `items`) don't read as drift; write-only fields keep their prior values, response-only fields still stay out of inputs, and secret markings on nested values are preserved. [#938](https://github.com/pulumi/pulumi-pulumiservice/issues/938)
- Fixed `api.teams.Team` updates silently dropping `description` and `displayName` changes. `UpdateTeamRequest` names the fields it mutates `newDescription`/`newDisplayName`; the by-name body mapping found no input under those names and PATCHed an empty body, so the update was a server-side no-op. Flat `new<Field>` update body fields now fall back to their base-named inputs, which also covers `AuditLogExportConfiguration` (`newEnabled`, `newS3Configuration`) and `SAMLOrganization` (`newIdpSsoDescriptor`). Fields that trigger a replace are excluded: `PolicyGroup.name` is the `{policyGroup}` path parameter, so a rename already replaces the resource and aliasing it would only send an unchanged `newName` on every other update.

## 1.3.0

### Improvements

- Added `EnvironmentRotationSucceeded` and `EnvironmentRotationFailed` webhook filters.

## 1.2.1

### Improvements

- Added `PolicyGroupStackAttachment` and `PolicyGroupInsightsAccountAttachment` resources for managing a single stack or Insights-account membership of a Policy Group as a standalone resource, rather than declaring the full membership list on the group.

### Bug Fixes

- Fixed `OidcIssuer` panicking during `pulumi preview` when its `url` input was an unknown value, such as another resource's output. The provider read the unknown input as a concrete string during `Check` and crashed; previews now complete and resolve `url` as computed. [#831](https://github.com/pulumi/pulumi-pulumiservice/pull/831)

## 1.2.0

### Improvements

- Added `PolicyPack` resource for publishing policy packs to Pulumi Cloud directly from a Pulumi program. The source directory is tarballed and uploaded on Create; the pack's policy metadata is auto-extracted by running its language analyzer plugin (matching `pulumi policy publish` behavior) and may be overridden inline.

## 1.1.0

### Breaking Changes

- `pulumiservice:api:*` resources whose underlying API is upsert-shaped (PUT/PATCH or `create == update` operationId) now error on `pulumi up` if the resource already exists out-of-band, instead of silently overwriting. To adopt an existing resource, use the `import` ResourceOption with the resource's ID. Affects: `AuditLogExportConfiguration`, `auth.Policy`, `auth.SAML`, `DefaultOrganization`, `deployments.Settings`, `esc.EnvironmentSettings`, `insights.ScheduledScanSettings`, `integrations.AzureDevOpsIntegration`, `integrations.BitBucketIntegration`, `integrations.GitHubEnterpriseIntegration`, `integrations.GitHubIntegration`, `integrations.GitLabIntegration`, `PolicyIssue`, `stacks.Config`, `teams.Role` (all under `pulumiservice.api.*`).
- v0 → api migration is opt-in: `pulumiservice:index:*` resources continue to work unchanged, so there is no forced migration. To move a resource to the api surface, change its type to the api form and add an explicit `aliases: [{ type: "pulumiservice:index:<Name>" }]` ResourceOption on the api declaration so state rebinds in place. api resources are organized into modules, so most tokens change shape (e.g. `pulumiservice.Stack` → `pulumiservice.api.stacks.Stack`, `pulumiservice.Team` → `pulumiservice.api.teams.Team`, `pulumiservice.DeploymentSettings` → `pulumiservice.api.deployments.Settings`, `pulumiservice.OidcIssuer` → `pulumiservice.api.auth.OidcIssuer`, `pulumiservice.InsightsAccount` → `pulumiservice.api.insights.Account`). The schedule resources unify: `DeploymentSchedule`, `DriftSchedule`, and `TtlSchedule` all migrate to `pulumiservice.api.deployments.ScheduledDeployment` — pick the schedule kind (`request.operation`) appropriate to your use. `EnvironmentRotationSchedule` migrates to `pulumiservice.api.esc.EnvironmentSchedule`.

  The following migrations require additional decisions:
  - `pulumiservice.Webhook` is split into three api resources by scope. Pick the matching one and alias it to `pulumiservice:index:Webhook`: `pulumiservice.api.OrganizationWebhook` (org-scope), `pulumiservice.api.stacks.Webhook` (stack-scope), or `pulumiservice.api.esc.Webhook` (ESC environment-scope).
  - `pulumiservice.StackTags` (manages multiple tags as one resource) doesn't have a api counterpart with matching semantics. Migrate to one `pulumiservice.api.stacks.Tag` per tag.

  `TeamEnvironmentPermission` and `TeamStackPermission` stay at `pulumiservice:index:*`. They're superseded by the role-based RBAC shipped on the api surface — use `OrganizationRole` + `TeamRoleAssignment` with `buildStackScopedPermissions` / `buildEnvironmentScopedPermissions` to assign team permissions on individual stacks or environments. The v0 resources remain available for backwards compatibility but new code should use roles.

### Improvements

- Added the `pulumiservice:api:*` resource namespace **(Preview)**, an OpenAPI-driven layer covering Stacks, Teams, Tokens, Webhooks, ESC Environments, Deployment Settings, OIDC Issuers, Roles, Policy Groups/Packs, VCS Integrations, and related Pulumi Cloud resources. Existing `pulumiservice:index:*` resources continue to work unchanged; api resources are accessed under `pulumiservice.api.*` in user code. Resource shape and module layout may change before GA.
- `pulumiservice:api:*` resources: path parameters are now input-only and recovered from the resource ID, removing the redundant echo in resource state outputs. Program-owned identity fields no longer occupy the cloud-owned output namespace.

## 1.0.0

### Improvements

- First stable release. No user-facing changes beyond 0.41.0; the embedded OpenAPI spec was refreshed and the SDKs regenerated. [#853](https://github.com/pulumi/pulumi-pulumiservice/pull/853)

## 0.41.0

### Improvements

- The provider now honors `PULUMI_API` as a fallback when `PULUMI_BACKEND_URL` is unset. Without this fallback, a workflow that sets only `PULUMI_API` (e.g. logging into a non-prod backend) would silently dial `api.pulumi.com` and the non-prod token would 401. `PULUMI_BACKEND_URL` still wins when both are set.

## 0.40.0

### Breaking Changes

- `OrganizationRole.permissions` discriminator field is now the wire-format `__type` at every level. Programs that adopted the unreleased intermediate names (`kind:` from [#778](https://github.com/pulumi/pulumi-pulumiservice/pull/778), then `discriminator:`) need to rename to `__type:` everywhere in the descriptor tree. The discriminator _values_ (`PermissionDescriptorAllow`, `PermissionDescriptorCompose`, etc.) are unchanged. Migration:
  ```yaml
  permissions:
  -   discriminator: PermissionDescriptorAllow
  +   __type: PermissionDescriptorAllow
      permissions:
        - stack:read
  ```
  The wire format and SDK boundary now use `__type` directly, made possible by two upstream pulumi fixes: [pulumi/pulumi#22834](https://github.com/pulumi/pulumi/pull/22834) preserves `__`-prefixed keys across Python SDK RPC deserialization (released in 3.235.0; the Python SDK pins `pulumi>=3.235.0,<4.0.0` to lock it in), and [pulumi/pulumi#22856](https://github.com/pulumi/pulumi/pull/22856) preserves `__`-prefixed keys through the `pulumi import` codegen path (released in 3.237.0; this provider's go.mod pins `pulumi/pulumi/pkg/v3 v3.237.0`). Earlier pulumi runtimes silently strip `__`-prefixed input keys; the pins prevent that footgun. The `buildAllowPermissions` / `build*ScopedPermissions` helper data sources continue to hide the discriminator entirely — prefer those over hand-authored descriptors. The RBAC feature is unreleased so impact is limited to early adopters.
- `TeamStackPermission.permission` is no longer marked `plain` in the schema. The output is now an `Output<TeamStackPermissionScope>` rather than a plain value; consumers reading `myPerm.permission` need `.apply(...)` to access the underlying value. The input side is strictly more permissive — callers may now wire `permission` to another resource's output. The Go SDK type also changes from `float64` to `int` to match the wire format.
- `TeamEnvironmentPermission` outputs (`organization`, `team`, `environment`, `permission`) are now typed as definitely-present (`Output<string>`, `Output<EnvironmentPermission>`) rather than optional (`Output<string | undefined>`). The values were always populated; the schema previously misrepresented them.

### Improvements

- `OrganizationRole.permissions` now exposes Pulumi Cloud's wire-format permission descriptor grammar verbatim. Every descriptor variant Pulumi Cloud accepts — `PermissionDescriptorAllow`, `PermissionDescriptorGroup`, `PermissionDescriptorCondition`, `PermissionDescriptorCompose`, `PermissionDescriptorIfThenElse`, `PermissionDescriptorSelect`, the `PermissionExpression*` and `PermissionLiteralExpression*` boolean operators, and any future Cloud addition — passes through the provider untouched, addressing the previous translator's hard-coded variant allowlist that rejected `pulumi import` of complex roles authored in the Pulumi Cloud UI (e.g. `PermissionDescriptorCompose`). The provider's only intervention is a structural validity check (top-level `__type` is required); the rest of the tree is opaque. Pre-release polish on the unreleased RBAC API. (See Breaking Changes for the `__type` discriminator field name.)
- Added `buildAllowPermissions` helper data source for the simplest descriptor — a flat `PermissionDescriptorAllow` granting the supplied scopes globally on the matching resource type. Use it instead of hand-authoring the `{__type: "PermissionDescriptorAllow", permissions: [...]}` literal so the wire-format discriminator stays an implementation detail. Pairs with the scoped helpers below.

### Bug Fixes

- Fixed `AgentPool.agentPoolId` output never being populated. The provider previously wrote the value under a state key that did not match the schema, so `pool.agentPoolId` was always undefined. Existing stacks pick up the correct value on the next `pulumi refresh`.
- `OrganizationRole.Read` now rejects `pulumi import` against a permission-descriptor record whose `uxPurpose` is not `"role"` (e.g. a policy). The error names the actual `uxPurpose` so the user knows what they pointed at; previously the non-role descriptor would silently round-trip through code that only understands roles.
- `OrganizationRole.Delete` now tries the unprivileged delete first and only escalates to `force=true` when Pulumi Cloud returns 409 (role still has assignments). The previous behavior unconditionally force-deleted, which fails with 401 for tokens whose scope excludes force-delete-role (notably personal tokens on Pulumi Cloud review stacks). Pulumi's destroy graph normally clears assignments before the role itself, so the unprivileged path succeeds for most teardowns; the force escalation covers out-of-band assignments and adopted-member no-op deletes.
- `Config.Configure` falls back to `PULUMI_BACKEND_URL` when `apiUrl` is empty. `pulumi import` persists default-provider inputs as `{}`; on subsequent destroy against a non-prod backend, this used to dial `api.pulumi.com` and 401. Symmetric to the existing `PULUMI_ACCESS_TOKEN` fallback.
- `OrganizationRole.Delete` wraps Pulumi Cloud's `409 Conflict` rejection (after force escalation also fails) with an actionable message naming `PermissionDescriptorCompose` as the typical cause and pointing the user to destroy composing role(s) first. Force does NOT override structural Compose references — those have to be unwired in the composing role.

## 0.39.0

### Breaking Changes

- Renamed the `OrganizationRole.permissions` discriminator from `__type` to `kind`. Superseded in 0.40.0, which restored `__type`. [#778](https://github.com/pulumi/pulumi-pulumiservice/pull/778)

## 0.38.0

### Improvements

- Added `OrganizationMember` resource for managing a user's membership in an organization and their assigned role (built-in or custom).
- Added `OrganizationRole` resource for defining custom fine-grained roles on an organization.
- Added `TeamRoleAssignment` resource for assigning a custom role to a team. Requires the organization to already have the custom-roles feature enabled.
- Added `getOrganizationMembers` data source for listing every member of a Pulumi Cloud organization and their assigned roles. Merges Pulumi Cloud's identity-provider roster (paginated; includes users who haven't signed in yet) with the seat-count roster, deduped by username, so members provisioned via either path are surfaced regardless of org config (SAML, GitHub, mixed).
- Added `getOrganizationMember` data source for looking up a single organization member by username. [#41668](https://github.com/pulumi/pulumi-service/issues/41668)
- Added `getCurrentUser` data source returning the Pulumi Cloud user the configured access token belongs to. Useful for seeding a newly-created `Team` with the creator (whom Pulumi Cloud auto-adds) so refresh doesn't detect drift.
- Added `buildEnvironmentScopedPermissions`, `buildStackScopedPermissions`, and `buildInsightsAccountScopedPermissions` helper data sources. Each returns a `PermissionDescriptorCondition(Equal(Expression<E>, Literal<E>(id)), PermissionDescriptorAllow(perms))` tree ready to assign to `OrganizationRole.permissions`, so callers don't have to hand-author the boolean expression for the common case of "grant these scopes when the request is on entity X". (No team-scoped helper: roles are associated with teams via the `TeamRoleAssignment` resource, not gated on them via a permission descriptor.)

### Bug Fixes

- `OrganizationMember` update now translates built-in role names (`member`, `admin`, `billing-manager`) to their per-org FGA role IDs before PATCHing. The member PATCH endpoint rejects built-in names in the `role` field; previously, any update or adopted-destroy that reset to a built-in role would fail with `404 Role '…' not found`.
- `OrganizationMember.Update` and `OrganizationMember.Read` now preserve the `adopted` flag from prior state. Previously, either operation rebuilt state from the server (which does not expose adoption) and silently cleared `adopted`, causing a subsequent `pulumi destroy` to fall through the non-adopted branch and remove the user from the organization.
- `OrganizationMember.Read` now resolves the server's `fgaRole` reference against the org's role catalogue to determine whether it is a built-in or custom role. Previously the lookup compared the role's display name (e.g. `Admin`) against the built-in slug list (`admin`, `member`, `billing-manager`); the case mismatch meant any refresh of a member assigned a built-in role reported spurious `+roleId -role` drift.
- Added `getOrganizationRoleScopes` data source for discovering the permission scope names available for use in `OrganizationRole.permissions`.
- `OrganizationRole.Check` no longer rejects `name` or `permissions` when they arrive as unknown/computed at preview. Wiring `permissions` to another resource's output (e.g. `Environment.environmentId` via `buildEnvironmentScopedPermissionsOutput`) previously failed every fresh `pulumi preview` because the typed Go field decoded to its zero value and tripped the empty check. Pulumi guarantees concrete values by Create-time, so the empty checks now run only when the input is concrete.

## 0.37.0

### Breaking Changes

- Removed the numeric `version` field from `PolicyGroup.policyPacks` inputs; it is now output-only, since the value is server-derived from `versionTag`. Use `versionTag` to pin pack versions. [#737](https://github.com/pulumi/pulumi-pulumiservice/issues/737)

### Improvements

- Added `StackTags` resource for managing multiple stack tags as a single resource, with a `tags` map input. [#61](https://github.com/pulumi/pulumi-pulumiservice/issues/61)
- Added `TwelveHours` (12h) scan schedule option for `InsightsAccount` resources. [#731](https://github.com/pulumi/pulumi-pulumiservice/pull/731)
- Documented the `all` enforcement-level wildcard on `PolicyGroupPolicyPackReference.config`, enabling a single entry to set the enforcement level for every policy in a pack with optional per-policy overrides. [#756](https://github.com/pulumi/pulumi-pulumiservice/pull/756)

### Bug Fixes

- Fixed TeamEnvironmentPermission spurious replacement on upgrade from 0.29.2 caused by the optional `maxOpenDuration` field being serialized as an empty string in Check and Read [#751](https://github.com/pulumi/pulumi-pulumiservice/issues/751)
- Fixed TeamEnvironmentPermission panic when `maxOpenDuration` was supplied as a non-string value; `Check` now returns a `CheckFailure` at preview instead of crashing during apply [#751](https://github.com/pulumi/pulumi-pulumiservice/issues/751)
- Fixed TeamEnvironmentPermission spurious replacement for users upgrading from provider versions 0.29.3–0.36.0 whose state contains an empty-string `maxOpenDuration`; `Diff` now treats an empty-string `maxOpenDuration` as equivalent to an absent field [#751](https://github.com/pulumi/pulumi-pulumiservice/issues/751)

## 0.36.0

### Bug Fixes

- Fixed TeamEnvironmentPermission refresh returning wrong permission when the same environment name exists in multiple projects [#674](https://github.com/pulumi/pulumi-pulumiservice/issues/674)

## 0.35.0

### Improvements

- Added `vcs` property to DeploymentSettings for polymorphic VCS support (Azure DevOps and GitHub) [#671](https://github.com/pulumi/pulumi-pulumiservice/pull/671)

### Bug Fixes

- Fixed Environment resource spurious replace on provider upgrade from pre-0.25.0 due to missing `project` field in old state [#673](https://github.com/pulumi/pulumi-pulumiservice/pull/673)

## 0.34.0

### Improvements

- Manage pulumi service provider with ci-mgmt

## 0.33.0

### Improvements

- Added InsightsAccount resource and getInsightsAccount/getInsightsAccounts for cloud resource scanning and analysis across AWS, Azure, and GCP, OCI and Kubernetes.
- Added `accounts` field to PolicyGroup resource for managing cloud accounts in policy groups
- Updated PolicyGroup to use batch API for more efficient updates when adding/removing stacks, accounts, or policy packs
- Added Java SDK support with Pulumi Java SDK v1.16.2
- Upgraded Pulumi SDK to v3.204.0 with latest codegen improvements

### Bug Fixes

- Fixed Environment resource crash when yaml property contains computed values from Outputs (e.g., template execution results) [#606](https://github.com/pulumi/pulumi-pulumiservice/issues/606)
- Fixed PolicyGroup schema syntax error preventing proper nested object definitions in policyPacks field [#595](https://github.com/pulumi/pulumi-pulumiservice/pull/595)
- Fixed PolicyGroup creation to include required entityType and mode fields [#563](https://github.com/pulumi/pulumi-pulumiservice/issues/563)
- Fixed PolicyGroup resource to properly handle policy pack config arrays (e.g., approvedAmiIds) as string arrays instead of object arrays
- Fixed ListPolicyPacks data source to return consistently ordered results by sorting policy packs alphabetically by name
- Fixed Makefile SDK generation to consistently use provider binary as source of truth, and added provider dependency to build_sdks target to prevent SDK inconsistencies in worktrees
- Fixed Makefile PATH export to remove incorrect quotes, improving plugin installation
- Removed deprecated StreamInvoke method for compatibility with Pulumi v3.161.0+

## 0.32.0

### Improvements

- Added PolicyGroup resource and getPolicyPack/getPolicyPacks data sources for managing policy packs across stacks
- Improved Makefile lint target with proper bash shell support and build tags for examples

### Bug Fixes

- Fixed OIDC issuer examples: removed unsupported runner token type and updated Pulumi OIDC thumbprint

## 0.31.0

### Improvements

- Added ApprovalRule resource [#539](https://github.com/pulumi/pulumi-pulumiservice/pull/539)
- Minor fixes for the updated Approvals API [#543](https://github.com/pulumi/pulumi-pulumiservice/pull/543)

## 0.30.0

### Bug Fixes

- Fixed OIDC Issuer policies order to prevent accidental drifts [#542](https://github.com/pulumi/pulumi-pulumiservice/pull/542)

### Improvements

- Added EnvironmentRotationSchedule resource [#536](https://github.com/pulumi/pulumi-pulumiservice/pull/536)

## 0.29.3

### Improvements

- Added support for per-team maximum open durations for ESC environments [#525](https://github.com/pulumi/pulumi-pulumiservice/pull/525)

## 0.29.2

### Bug Fixes

- Fix a bug in TTLSchedules preventing correct handling of deleteBeforeDestroy [#517](https://github.com/pulumi/pulumi-pulumiservice/pull/517)

## 0.29.1

### Bug Fixes

- Fixed Schedules' Read method erroring on non-existent schedule [#510](https://github.com/pulumi/pulumi-pulumiservice/pull/510)
- Added ability to pass in backend url in provider constructor [#515](https://github.com/pulumi/pulumi-pulumiservice/pull/515)

## 0.28.0

### Improvements

- Added OIDC Issuer resource [#349](https://github.com/pulumi/pulumi-pulumiservice/issues/349)

## 0.27.4

### Improvements

- Added secret support for all fields in DeploymentSettings [#467](https://github.com/pulumi/pulumi-pulumiservice/pull/467)
- Added cascading secrets to Deployment settings [#475](https://github.com/pulumi/pulumi-pulumiservice/pull/475)

## 0.27.3

### Bug Fixes

- Ensure the `commit` property on DeploymentSettings is propagated through the provider. [#470](https://github.com/pulumi/pulumi-pulumiservice/pull/470)

## 0.27.2

### Bug Fixes

- Updating the timestamp of a one-time schedule will now cause a replacement, allowing schedules that have already run to be rescheduled correctly: [#455](https://github.com/pulumi/pulumi-pulumiservice/pull/455)

## 0.27.1

### Bug Fixes

- Fixed eternal drift in Webhook resource when `secret` field is supplied [#369](https://github.com/pulumi/pulumi-pulumiservice/issues/369)
- Fixed Environment resource secrets regression [#442](https://github.com/pulumi/pulumi-pulumiservice/issues/442)

## 0.27.0

### Improvements

- Allow force deleting agent pools. [#435](https://github.com/pulumi/pulumi-pulumiservice/pull/435)
- Add support for CacheOptions in DeploymentSettings to enable Dependency Caching [#436](https://github.com/pulumi/pulumi-pulumiservice/pull/436)

### Bug Fixes

- Generate TypedDict types for the Python SDK [#437](https://github.com/pulumi/pulumi-pulumiservice/pull/437)

## 0.26.5

### Improvements

- Make SourceContext optional in DeploymentSettings [#427](https://github.com/pulumi/pulumi-pulumiservice/pulls/427)

  In some advanced use cases, for example if your source code is baked into a custom image, or you are obtaining
  the source code from a different source, you may not want to specify a `SourceContext` in your `DeploymentSettings`.

### Bug Fixes

- Fixing TeamEnvironmentPermission, project field was not working [#429](https://github.com/pulumi/pulumi-pulumiservice/issues/429)

## 0.26.3

### Bug Fixes

- Fix panic when using computed values in environment properties [#423](https://github.com/pulumi/pulumi-pulumiservice/issues/423)

## 0.26.2

### Bug Fixes

- Fix panic in environment definition [#418](https://github.com/pulumi/pulumi-pulumiservice/issues/418)

## 0.26.1

### Bug Fixes

- Fixes failing pulumi refresh on org tokens with a slash in its name [#388](https://github.com/pulumi/pulumi-pulumiservice/issues/388)
- Fix panic when using computed values in environment definition [#411](https://github.com/pulumi/pulumi-pulumiservice/issues/411)

## 0.26.0

### Improvements

- Added support for ESC Webhooks and Webhook Groups [#401](https://github.com/pulumi/pulumi-pulumiservice/issues/409)

## 0.25.0

### Improvements

- Added support for ESC Projects [#401](https://github.com/pulumi/pulumi-pulumiservice/issues/401)

## 0.24.1

### Bug Fixes

- Fixes type error panic with environments [#400](https://github.com/pulumi/pulumi-pulumiservice/issues/400)

## 0.24.0

### Improvements

- Added TemplateSource resource [#387](https://github.com/pulumi/pulumi-pulumiservice/issues/387)

### Bug Fixes

- Fixes a bug where the `Environment` resource would print its contents on error. [#390](https://github.com/pulumi/pulumi-pulumiservice/pull/390)
- Fixes a bug where the `Environment` resource would error if a FileAsset was used. [#391](https://github.com/pulumi/pulumi-pulumiservice/pull/391)
- Fixes a bug where the `AgentPool` resource lost some outputs on `refresh`. [#395](https://github.com/pulumi/pulumi-pulumiservice/pull/395)

## 0.23.2

### Bug Fixes

- Improving error messages and input validation [#374](https://github.com/pulumi/pulumi-pulumiservice/issues/374)
- Fixing secrets leak [#376](https://github.com/pulumi/pulumi-pulumiservice/issues/376)[#377](https://github.com/pulumi/pulumi-pulumiservice/issues/377)

## 0.23.1

### Bug Fixes

- Fixing webhook exposing secret values bug [#371](https://github.com/pulumi/pulumi-pulumiservice/issues/371)

## 0.23.0

### Improvements

- Add a Stack Resource [#357](https://github.com/pulumi/pulumi-pulumiservice/pull/357)

## 0.22.3

### Bug Fixes

- Fixed import by refactoring Read method of OrgAccessToken resource [311](https://github.com/pulumi/pulumi-pulumiservice/issues/311)
- Fixed import by refactoring Read method of TeamAccessToken resource [311](https://github.com/pulumi/pulumi-pulumiservice/issues/311)
- Fixed import by refactoring Read method of StackTag resource [311](https://github.com/pulumi/pulumi-pulumiservice/issues/311)
- Fixed token value clearing on refresh [359](https://github.com/pulumi/pulumi-pulumiservice/issues/359)

## 0.22.2

### Bug Fixes

- Fixed import by refactoring Read method of EnvironmentVersionTag resource [311](https://github.com/pulumi/pulumi-pulumiservice/issues/311)
- Fix a panic in DeploymentSettings [#356](https://github.com/pulumi/pulumi-pulumiservice/pull/356)

## 0.22.1

### Bug Fixes

- Fixed import by refactoring Read method of AccessToken resource + minor refactor [#311](https://github.com/pulumi/pulumi-pulumiservice/issues/311)
- Fixed import by refactoring Read method of AgentPool resource + minor refactor [#311](https://github.com/pulumi/pulumi-pulumiservice/issues/311)
- Fixing noisy diff in DS OIDC object [#330](https://github.com/pulumi/pulumi-pulumiservice/issues/330)
- Removed accessToken provider parameter defaults from schema to prevent leaks [#350](https://github.com/pulumi/pulumi-pulumiservice/issues/350)

### Miscellaneous

- Added CHANGELOG_PENDING file to ignore-list of the `main` workflow [[#340](https://github.com/pulumi/pulumi-pulumiservice/issues/340)]

## 0.22.0

### Bug Fixes

- DeploymentSettings resource will now successfully store secrets, but outputs for secret values became ciphertext. [#123](https://github.com/pulumi/pulumi-pulumiservice/issues/123)
- DeploymentSettings will no longer have noisy diff on update and refresh [#123](https://github.com/pulumi/pulumi-pulumiservice/issues/123)
- DeploymentSettings can now be successfully imported [#123](https://github.com/pulumi/pulumi-pulumiservice/issues/123)

## 0.21.4

### Bug Fixes

- Fixed Environment Get function by fixing the resource's Read method [#319](https://github.com/pulumi/pulumi-pulumiservice/issues/319)

### Miscellaneous

- Fixed integ tests [#328](https://github.com/pulumi/pulumi-pulumiservice/issues/328)

## 0.21.3

### Improvements

- Added Update logic to Deployment Settings resource [#299](https://github.com/pulumi/pulumi-pulumiservice/issues/299)

### Bug Fixes

- Fixed Read failure on 404 from Pulumi Service [#312](https://github.com/pulumi/pulumi-pulumiservice/issues/312)
- Fixed environment tests breaking due to name collision [#296](https://github.com/pulumi/pulumi-pulumiservice/issues/296)
- Fixed import for Schedules [#270](https://github.com/pulumi/pulumi-pulumiservice/issues/270)
- Fixed noisy refresh for Team resource [#314](https://github.com/pulumi/pulumi-pulumiservice/pull/314)

### Miscellaneous

- Migrated all Diff methods to use GetOldInputs instead of GetOlds to avoid manually removing properties [#297](https://github.com/pulumi/pulumi-pulumiservice/issues/297)

## 0.21.2

### Bug Fixes

- Version bump of `github.com/pulumi/esc` package to v0.9.1 as old one no longer works, which broke EnvironmentVersionTag resource

## 0.21.1

### Improvements

- Added revision field to Environment resource [#290](https://github.com/pulumi/pulumi-pulumiservice/issues/290)
- Added EnvironmentVersionTag resource [#291](https://github.com/pulumi/pulumi-pulumiservice/issues/291)

## 0.21

### Improvements

- Add TeamEnvironmentPermission resource [#179](https://github.com/pulumi/pulumi-pulumiservice/issues/179)
- Add support for Environment resource [#255](https://github.com/pulumi/pulumi-pulumiservice/issues/255)

## 0.20.2

### Bug Fixes

- Prevent noisy drift if agentPoolId is empty [#268](https://github.com/pulumi/pulumi-pulumiservice/issues/268)
- Add missing DeploymentSettings output properties [#267](https://github.com/pulumi/pulumi-pulumiservice/issues/267)

## 0.20.1

### Bug Fixes

- Fixed refresh breaking schedules bug [#257](https://github.com/pulumi/pulumi-pulumiservice/issues/257)
- Adjusting provider to work with updated model for DockerImage [#262](https://github.com/pulumi/pulumi-pulumiservice/issues/262)

## 0.20.0

### Improvements

- Adding support for DeploymentSchedule resource. [#248](https://github.com/pulumi/pulumi-pulumiservice/issues/248)
- Adding support for DriftSchedule and TtlSchedule resource. [#250](https://github.com/pulumi/pulumi-pulumiservice/issues/250)
- Adding support for new WebhookFilters. [#254](https://github.com/pulumi/pulumi-pulumiservice/pull/254)

## 0.19.0

### Improvements

- Support `deleteAfterDestroy` option for the `DeploymentSettings` resource. [#244](https://github.com/pulumi/pulumi-pulumiservice/pull/244)

## 0.18.0

### Improvements

- Support `AgentPool` resource. [#228](https://github.com/pulumi/pulumi-pulumiservice/pull/228)
- Support `agentPoolId` for the `Deployment Settings` resource. [#228](https://github.com/pulumi/pulumi-pulumiservice/pull/228)

### Miscellaneous

- Updated pulumi/pulumi and other dependencies to latest versions. [#233](https://github.com/pulumi/pulumi-pulumiservice/pull/233)

## 0.17.0

### Improvements

- Support `import` for the `Team` resource. [#207](https://github.com/pulumi/pulumi-pulumiservice/pull/207)

### Bug Fixes

- Fix `Read` for TeamStackPermission so resources are not deleted from state on refresh. Note: TeamStackPermission resources created before v0.17.0 will now return an error if attempting a refresh, but those (re)created with the new version will support `refresh`. [#205](https://github.com/pulumi/pulumi-pulumiservice/pull/205)
- Fix `Update` for StackTags so tag names can be updated. [#206](https://github.com/pulumi/pulumi-pulumiservice/pull/206)
