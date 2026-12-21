// Copyright 2016-2026, Pulumi Corporation.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package resources

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"

	_ "embed" // for the //go:embed example file below

	"github.com/pulumi/pulumi-cloud-sdk/go/apitype"
	p "github.com/pulumi/pulumi-go-provider"
	"github.com/pulumi/pulumi-go-provider/infer"
	"github.com/pulumi/pulumi/sdk/v3/go/property"

	"github.com/pulumi/pulumi-pulumiservice/provider/pkg/config"
	"github.com/pulumi/pulumi-pulumiservice/provider/pkg/pulumiapi"
	"github.com/pulumi/pulumi-pulumiservice/provider/pkg/util"
)

const (
	gcPermissions = "permissions"
	gcGlobal      = "global"
)

// Generated from examples/organization_role_examples.yaml; see the
// //go:generate directive in org_access_token.go.
//
//go:embed organization_role_examples.md
var organizationRoleExamples string

type OrganizationRole struct{}

var (
	_ infer.CustomCreate[OrganizationRoleInput, OrganizationRoleState] = &OrganizationRole{}
	_ infer.CustomCheck[OrganizationRoleInput]                         = &OrganizationRole{}
	_ infer.CustomDelete[OrganizationRoleState]                        = &OrganizationRole{}
	_ infer.CustomRead[OrganizationRoleInput, OrganizationRoleState]   = &OrganizationRole{}
	_ infer.CustomUpdate[OrganizationRoleInput, OrganizationRoleState] = &OrganizationRole{}
)

func (*OrganizationRole) Annotate(a infer.Annotator) {
	a.Describe(
		&OrganizationRole{},
		"A custom (fine-grained) role defined on a Pulumi Cloud organization. Custom roles allow precise "+
			"permission control beyond the built-in `admin` / `member` / `billing-manager` roles. Assign them "+
			"to members via the `OrganizationMember.roleId` field or to teams via `TeamRoleAssignment`.\n\n"+
			"Requires the Custom Roles feature to be enabled on the organization. See the "+
			"[Pulumi Cloud RBAC docs](https://www.pulumi.com/docs/pulumi-cloud/access-management/rbac/) for "+
			"the shape of the `permissions` descriptor.\n\n"+
			"This resource manages only permission descriptors with `uxPurpose=\"role\"`. Pulumi Cloud uses "+
			"`uxPurpose` to split the permission-descriptor table into roles and other kinds (for example "+
			"`policy`). Use `pulumiservice:api:Role`, which exposes `uxPurpose` directly, to manage the "+
			"other kinds.\n\n"+
			"Build the role's `permissions` with the `buildRolePermissions` helper function, as in the "+
			"example below.\n\n"+
			"**Manage these roles in code, not in the Pulumi Cloud console.** In the console's role editor, "+
			"every rule grants a permission set (the \"access level\"); it can't show scopes granted "+
			"directly. Roles that grant scopes directly, as `buildRolePermissions` does, open read-only "+
			"there.\n\n"+strings.TrimSpace(organizationRoleExamples)+
			util.ImportDocs("pulumiservice:index:OrganizationRole", "{organization}/{roleId}",
				"my-org/1e5b8d3a-6c42-4f90-b7a1-8d2c4e6f0b95",
				util.ConsoleIDHint("role ID", "https://app.pulumi.com/my-org/settings/access-management/roles/"+
					"details/1e5b8d3a-6c42-4f90-b7a1-8d2c4e6f0b95")),
	)
}

type OrganizationRoleCore struct {
	OrganizationName string         `pulumi:"organizationName" provider:"replaceOnChanges"`
	Name             string         `pulumi:"name"`
	Description      *string        `pulumi:"description,optional"`
	ResourceType     *string        `pulumi:"resourceType,optional"`
	Permissions      map[string]any `pulumi:"permissions"`
}

func (c *OrganizationRoleCore) Annotate(a infer.Annotator) {
	a.Describe(&c.OrganizationName, "The Pulumi Cloud organization name.")
	a.Describe(&c.Name, "The role's display name, up to 100 bytes. Must be unique within the organization. "+
		autoNamedDescription)
	a.Describe(&c.Description, "Human-readable description of what the role grants.")
	a.Describe(
		&c.ResourceType,
		"The resource type the role's permissions apply to. Defaults to `global` (the org-wide role "+
			"that can be assigned to members and teams). Other valid values: `stack`, `environment`, "+
			"`insights-account`.",
	)
	a.Describe(
		&c.Permissions,
		"The role's permission descriptor tree.\n\n"+
			"**Build this with the helper functions.** They construct the tree for you and validate it "+
			"before anything reaches Pulumi Cloud:\n"+
			"- `buildRolePermissions`: start here. It builds a complete role from organization-level "+
			"scopes and `stackRules`, `environmentRules`, and `accountRules` (cloud accounts: Discovery; "+
			"`InsightsAccount` in the API and this provider). Each rule grants scopes on every entity of its "+
			"type, on one specific entity, or on entities matching tags. Each rule list accepts only scopes "+
			"for its own entity type, so a stack scope can't end up on an environment rule.\n\n"+
			"`buildAllowPermissions`, `buildStackScopedPermissions`, `buildEnvironmentScopedPermissions`, and "+
			"`buildInsightsAccountScopedPermissions` are deprecated: `buildRolePermissions` does what they do "+
			"with typed scopes. Look up stack IDs with `getStack`, environment IDs "+
			"with `getEnvironment`, and cloud account IDs with `getInsightsAccount`. To assign the role, "+
			"use `TeamRoleAssignment` or `OrganizationMember.roleId`.\n\n"+
			"**Permission sets** (such as the built-in Stack Write) aren't supported by the helpers yet. "+
			"Grant the scopes they contain instead; `getOrganizationRoleScopes` lists the available scopes.\n\n"+
			"**When Pulumi Cloud adds a scope** that this provider's enums don't list yet, upgrade the "+
			"provider to grant it.\n\n"+
			"Note: the helpers' output requires pulumi 3.235.0 or later (pulumi/pulumi#22834). Earlier "+
			"runtimes drop part of it at the SDK boundary; the Python SDK pins the minimum runtime "+
			"version automatically.",
	)
}

type OrganizationRoleInput struct {
	OrganizationRoleCore
}

func (i *OrganizationRoleInput) AutoName(autoname infer.SetAutoName) {
	autoname(&i.Name, suffixedAutoName(organizationRoleNameMaxLen, nil))
}

// organizationRoleNameMaxLen is the longest role name, in bytes, that Pulumi
// Cloud accepts. The OpenAPI spec doesn't state the limit.
const organizationRoleNameMaxLen = 100

type OrganizationRoleState struct {
	OrganizationRoleCore
	RoleId  string `pulumi:"roleId"`
	Version int    `pulumi:"version"`
}

func (s *OrganizationRoleState) Annotate(a infer.Annotator) {
	a.Describe(&s.RoleId, "The unique identifier of the custom role.")
	a.Describe(&s.Version, "The service-maintained version number that increments on every update.")
}

func (*OrganizationRole) Check(
	ctx context.Context,
	req infer.CheckRequest,
) (infer.CheckResponse[OrganizationRoleInput], error) {
	in, failures, err := infer.DefaultCheck[OrganizationRoleInput](ctx, req.NewInputs)
	if err != nil {
		return infer.CheckResponse[OrganizationRoleInput]{}, err
	}
	// Skip emptiness checks when the raw input arrived as unknown/computed
	// (e.g. `permissions: someResource.environmentId.apply(...)` or the
	// `_output` variant of `buildEnvironmentScopedPermissions`). At preview
	// the typed Go field decodes to its zero value, which would otherwise
	// trip the empty checks. Pulumi guarantees these inputs are concrete
	// by the time Create/Update runs, so the same checks belong there.
	if !isUnknownInput(req.NewInputs, gcName) && in.Name == "" {
		failures = append(failures, p.CheckFailure{Property: gcName, Reason: "name must not be empty"})
	}
	if !isUnknownInput(req.NewInputs, gcPermissions) {
		if len(in.Permissions) == 0 {
			failures = append(failures, p.CheckFailure{
				Property: gcPermissions,
				Reason:   "permissions must not be empty — supply a PermissionDescriptor tree",
			})
		} else if _, err := buildPermissionDescriptorForAPI(in.Permissions); err != nil {
			// Validate the descriptor tree up front so users see a
			// clear error at preview, not a 400 from the API at apply.
			// The typed JSON unmarshaller dispatches on `__type` and
			// rejects missing/unknown discriminators with a clear message.
			failures = append(failures, p.CheckFailure{
				Property: gcPermissions,
				Reason:   err.Error(),
			})
		}
	}
	return infer.CheckResponse[OrganizationRoleInput]{Inputs: in, Failures: failures}, nil
}

// isUnknownInput reports whether the value at key is present in the input map
// but not yet known. Pulumi's newer property.Value normalises Output-typed
// inputs that are still pending into the Computed form, so a single
// IsComputed check covers both `someResource.x.apply(...)` and the `_output`
// variant of a data-source helper.
func isUnknownInput(m property.Map, key string) bool {
	v, ok := m.GetOk(key)
	return ok && v.IsComputed()
}

func (*OrganizationRole) Create(
	ctx context.Context,
	req infer.CreateRequest[OrganizationRoleInput],
) (infer.CreateResponse[OrganizationRoleState], error) {
	if req.DryRun {
		return infer.CreateResponse[OrganizationRoleState]{
			ID:     fmt.Sprintf("%s/%s", req.Inputs.OrganizationName, req.Inputs.Name),
			Output: OrganizationRoleState{OrganizationRoleCore: req.Inputs.OrganizationRoleCore},
		}, nil
	}

	details, err := buildPermissionDescriptorForAPI(req.Inputs.Permissions)
	if err != nil {
		return infer.CreateResponse[OrganizationRoleState]{}, fmt.Errorf(
			"invalid permissions: %w",
			err,
		)
	}
	resourceType := util.OrZero(req.Inputs.ResourceType)
	if resourceType == "" {
		resourceType = gcGlobal
	}

	client := config.GetClient(ctx)
	role, err := client.CreateRole(ctx, req.Inputs.OrganizationName, apitype.PermissionDescriptorBase{
		Name:         req.Inputs.Name,
		Description:  util.OrZero(req.Inputs.Description),
		ResourceType: resourceType,
		UxPurpose:    apitype.PermissionDescriptorUXPurposeRole,
		Details:      details,
	})
	if err != nil {
		return infer.CreateResponse[OrganizationRoleState]{}, fmt.Errorf(
			"failed to create role %q: %w",
			req.Inputs.Name,
			err,
		)
	}

	return infer.CreateResponse[OrganizationRoleState]{
		ID:     fmt.Sprintf("%s/%s", req.Inputs.OrganizationName, role.ID),
		Output: orgRoleStateFromAPI(req.Inputs.OrganizationName, req.Inputs.OrganizationRoleCore, role),
	}, nil
}

func (*OrganizationRole) Update(
	ctx context.Context,
	req infer.UpdateRequest[OrganizationRoleInput, OrganizationRoleState],
) (infer.UpdateResponse[OrganizationRoleState], error) {
	core := req.Inputs.OrganizationRoleCore

	if req.DryRun {
		return infer.UpdateResponse[OrganizationRoleState]{
			Output: OrganizationRoleState{
				OrganizationRoleCore: core,
				RoleId:               req.State.RoleId,
				Version:              req.State.Version,
			},
		}, nil
	}

	details, err := buildPermissionDescriptorForAPI(core.Permissions)
	if err != nil {
		return infer.UpdateResponse[OrganizationRoleState]{}, fmt.Errorf(
			"invalid permissions: %w",
			err,
		)
	}

	client := config.GetClient(ctx)
	name := core.Name
	role, err := client.UpdateRole(
		ctx,
		req.State.OrganizationName,
		req.State.RoleId,
		apitype.UpdateRoleRequest{
			Name:        &name,
			Description: core.Description,
			Details:     details,
		},
	)
	if err != nil {
		return infer.UpdateResponse[OrganizationRoleState]{}, fmt.Errorf(
			"failed to update role %q: %w",
			req.State.RoleId,
			err,
		)
	}
	return infer.UpdateResponse[OrganizationRoleState]{
		Output: orgRoleStateFromAPI(req.State.OrganizationName, core, role),
	}, nil
}

func (*OrganizationRole) Delete(
	ctx context.Context,
	req infer.DeleteRequest[OrganizationRoleState],
) (infer.DeleteResponse, error) {
	client := config.GetClient(ctx)
	orgName := req.State.OrganizationName
	roleID := req.State.RoleId

	// Try the unprivileged delete first. Pulumi's normal destroy walks
	// the dependency graph in reverse, so by the time the role is
	// destroyed any TeamRoleAssignment or OrganizationMember that
	// references it has typically been deleted already and the
	// non-force path succeeds cleanly. Skipping `force=true` here lets
	// tokens whose scope excludes force-delete-role (notably personal
	// tokens on Pulumi Cloud review stacks) destroy clean roles
	// without a 401 from the privileged endpoint.
	err := client.DeleteRole(ctx, orgName, roleID, false)
	if err != nil && pulumiapi.GetErrorStatusCode(err) == http.StatusConflict {
		// Role is still referenced — typically a member/team assignment
		// that wasn't part of the destroy graph (e.g. an out-of-band
		// assignment, or an adopted member whose Delete is a no-op).
		// Escalate to force=true; force overrides the assignment check
		// and clears the assignments transitively.
		err = client.DeleteRole(ctx, orgName, roleID, true)
	}
	if err != nil && pulumiapi.GetErrorStatusCode(err) == http.StatusConflict {
		// 409 even after force=true — Pulumi Cloud refuses to remove a
		// role referenced by another role's `PermissionDescriptorCompose`
		// because that would leave a dangling reference in the composing
		// role's permission tree. Force does NOT override this. Surface
		// the case with an actionable error.
		return infer.DeleteResponse{}, fmt.Errorf(
			"cannot delete role %q: Pulumi Cloud reports it is still in use. "+
				"This typically means another role's `PermissionDescriptorCompose` "+
				"references this role's id; destroy the composing role(s) first or "+
				"rewrite their `permissions` to drop the reference. Underlying "+
				"error: %w",
			roleID, err,
		)
	}
	return infer.DeleteResponse{}, err
}

func (*OrganizationRole) Read(
	ctx context.Context,
	req infer.ReadRequest[OrganizationRoleInput, OrganizationRoleState],
) (infer.ReadResponse[OrganizationRoleInput, OrganizationRoleState], error) {
	orgName, roleID, err := splitOrgRoleID(req.ID)
	if err != nil {
		return infer.ReadResponse[OrganizationRoleInput, OrganizationRoleState]{}, err
	}

	client := config.GetClient(ctx)
	role, err := client.GetRole(ctx, orgName, roleID)
	if err != nil {
		return infer.ReadResponse[OrganizationRoleInput, OrganizationRoleState]{}, fmt.Errorf(
			"failed to read role %q: %w",
			req.ID,
			err,
		)
	}
	if role == nil {
		return infer.ReadResponse[OrganizationRoleInput, OrganizationRoleState]{}, infer.ErrResourceMissing
	}

	core, err := orgRoleCoreFromAPI(orgName, req.Inputs.OrganizationRoleCore, role)
	if err != nil {
		return infer.ReadResponse[OrganizationRoleInput, OrganizationRoleState]{}, err
	}
	state := orgRoleStateFromAPI(orgName, core, role)
	return infer.ReadResponse[OrganizationRoleInput, OrganizationRoleState]{
		ID:     req.ID,
		Inputs: OrganizationRoleInput{OrganizationRoleCore: core},
		State:  state,
	}, nil
}

func orgRoleCoreFromAPI(
	orgName string,
	prior OrganizationRoleCore,
	role *apitype.PermissionDescriptorRecord,
) (OrganizationRoleCore, error) {
	// uxPurpose is a Pulumi Cloud-internal discriminator that splits the
	// permission-descriptor table into "role" entries (what this resource
	// manages) and other entries (e.g. policies). It's not exposed in the
	// SDK; Create hardcodes "role" and Update doesn't carry it. On Read
	// (which is also the path `pulumi import` takes), guard against a
	// caller pointing this resource at a non-role descriptor by ID — the
	// alternative is silently round-tripping a Policy through code that
	// only understands roles.
	if role.UxPurpose != "" && role.UxPurpose != apitype.PermissionDescriptorUXPurposeRole {
		return OrganizationRoleCore{}, fmt.Errorf(
			"descriptor %q is not a role (uxPurpose=%q); `OrganizationRole` "+
				"only manages entries with uxPurpose=\"role\". Use `pulumiservice:api:Role`, "+
				"which exposes `uxPurpose`, to manage this descriptor",
			role.ID, role.UxPurpose,
		)
	}
	core := OrganizationRoleCore{
		OrganizationName: orgName,
		Name:             role.Name,
		Description:      util.OrNil(role.Description),
		// Preserve user intent: if the user left resourceType unset, don't
		// let the service-computed default leak into state and cause refresh
		// drift.
		ResourceType: prior.ResourceType,
		Permissions:  prior.Permissions,
	}
	if core.ResourceType == nil && role.ResourceType != "" && role.ResourceType != gcGlobal {
		core.ResourceType = util.OrNil(role.ResourceType)
	}
	if role.Details != nil {
		// Round-trip the typed Details through JSON to recover the
		// `__type`-discriminated map shape the SDK exposes. The marshal
		// call dispatches through the typed descriptor's MarshalJSON,
		// which emits `__type` natively.
		raw, err := json.Marshal(role.Details)
		if err != nil {
			return OrganizationRoleCore{}, fmt.Errorf(
				"marshalling role details for %q: %w", role.ID, err)
		}
		core.Permissions = map[string]any{}
		if err := json.Unmarshal(raw, &core.Permissions); err != nil {
			return OrganizationRoleCore{}, fmt.Errorf("parsing role details for %q: %w", role.ID, err)
		}
	}
	return core, nil
}

func orgRoleStateFromAPI(
	orgName string,
	core OrganizationRoleCore,
	role *apitype.PermissionDescriptorRecord,
) OrganizationRoleState {
	core.OrganizationName = orgName
	return OrganizationRoleState{
		OrganizationRoleCore: core,
		RoleId:               role.ID,
		Version:              int(role.Version),
	}
}

// buildPermissionDescriptorForAPI converts a user-facing `__type`-shape
// permissions map into the typed apitype.PermissionDescriptor tree
// expected by the generated SDK. The user's tree passes through to the
// API verbatim; this routine just hands the JSON off to the generated
// UnmarshalJSONPermissionDescriptor for `__type` dispatch. The
// unmarshaller surfaces a clear "type X not recognized" error for
// missing or unknown discriminators, so we don't structurally inspect
// the map ourselves.
func buildPermissionDescriptorForAPI(
	permissions map[string]any,
) (apitype.PermissionDescriptor, error) {
	if unknown := UnknownScopes(permissions); len(unknown) > 0 {
		return nil, fmt.Errorf(
			"permissions use scopes this version of the provider doesn't know, and would drop: %s; "+
				"upgrade the provider to use them",
			strings.Join(unknown, ", "),
		)
	}
	raw, err := json.Marshal(permissions)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal permissions: %w", err)
	}
	var details apitype.PermissionDescriptor
	if err := apitype.UnmarshalJSONPermissionDescriptor(raw, &details); err != nil {
		return nil, fmt.Errorf("failed to parse permission descriptor: %w", err)
	}
	if details == nil {
		return nil, fmt.Errorf("permission descriptor parsed to nil — missing or unknown __type")
	}
	return details, nil
}

// UnknownScopes returns the scopes in a descriptor tree's "permissions" lists that the pinned Cloud SDK doesn't
// recognize. The SDK's unmarshaller drops those silently, so the role would be saved without them. Keys match
// case-insensitively, as encoding/json does.
func UnknownScopes(node any) []string {
	var unknown []string
	switch n := node.(type) {
	case map[string]any:
		for key, child := range n {
			if strings.EqualFold(key, gcPermissions) {
				if list, ok := child.([]any); ok {
					for _, scope := range list {
						if s, ok := scope.(string); ok && !apitype.RbacPermission(s).IsValid() {
							unknown = append(unknown, s)
						}
					}
					continue
				}
			}
			unknown = append(unknown, UnknownScopes(child)...)
		}
	case []any:
		for _, child := range n {
			unknown = append(unknown, UnknownScopes(child)...)
		}
	}
	slices.Sort(unknown)
	return slices.Compact(unknown)
}

func splitOrgRoleID(id string) (string, string, error) {
	parts := strings.SplitN(id, "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("%q is invalid, must be in the format: organization/roleId", id)
	}
	return parts[0], parts[1], nil
}
