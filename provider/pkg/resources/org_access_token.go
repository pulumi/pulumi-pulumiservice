// Copyright 2026, Pulumi Corporation.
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
	"fmt"
	"strings"
	"time"

	_ "embed" // for the //go:embed example file below

	p "github.com/pulumi/pulumi-go-provider"
	"github.com/pulumi/pulumi-go-provider/infer"
	"github.com/pulumi/pulumi/sdk/v3/go/property"

	"github.com/pulumi/pulumi-pulumiservice/provider/pkg/config"
	"github.com/pulumi/pulumi-pulumiservice/provider/pkg/pulumiapi"
	"github.com/pulumi/pulumi-pulumiservice/provider/pkg/util"
)

// The example files in this package are generated from the Pulumi YAML in
// examples/; edit those and run `make examples`.
//
//go:generate go run ../../tools/gen-examples examples .

//go:embed org_access_token_examples.md
var orgAccessTokenExamples string

type OrgAccessToken struct{}

var (
	_ infer.CustomCheck[OrgAccessTokenInput]                       = &OrgAccessToken{}
	_ infer.CustomCreate[OrgAccessTokenInput, OrgAccessTokenState] = &OrgAccessToken{}
	_ infer.CustomDelete[OrgAccessTokenState]                      = &OrgAccessToken{}
	_ infer.CustomRead[OrgAccessTokenInput, OrgAccessTokenState]   = &OrgAccessToken{}
	_ infer.CustomStateMigrations[OrgAccessTokenState]             = &OrgAccessToken{}
)

func (*OrgAccessToken) Annotate(a infer.Annotator) {
	a.Describe(
		&OrgAccessToken{},
		"Creates an organization access token in Pulumi Cloud. Organization tokens aren't tied to a user, "+
			"so they suit CI/CD and other automation.\n\n"+
			"The provider must authenticate as a user, for example with a personal access token, to create "+
			"or delete this resource. Pulumi Cloud rejects organization and team access tokens here, even "+
			"Admin ones, with `403 Machine tokens are not allowed to perform this operation`, so that one "+
			"machine token can't mint another. For automation, use the personal access token of a dedicated "+
			"service-account user, or use `TeamAccessToken`, which has no such restriction.\n\n"+
			strings.TrimSpace(orgAccessTokenExamples)+
			util.ImportDocs("pulumiservice:index:OrgAccessToken", "{organization}/{name}/{tokenId}",
				"my-org/my-token/a81d4c3e-52f0-4b7a-b9e2-6d0f1c8e2a47",
				util.APIIDHint("token ID", "/api/orgs/my-org/tokens", ".tokens[] | {name, id}"),
				"The token's `value` can't be read back from Pulumi Cloud, so it's empty after import."),
	)
}

type OrgAccessTokenInput struct {
	Name             string  `pulumi:"name"                 provider:"replaceOnChanges"`
	OrganizationName string  `pulumi:"organizationName"     provider:"replaceOnChanges"`
	Description      *string `pulumi:"description,optional" provider:"replaceOnChanges"`
	Admin            *bool   `pulumi:"admin,optional"       provider:"replaceOnChanges"`
	Expires          *string `pulumi:"expires,optional"     provider:"replaceOnChanges"`
	RoleID           *string `pulumi:"roleId,optional"      provider:"replaceOnChanges"`
}

func (i *OrgAccessTokenInput) Annotate(a infer.Annotator) {
	a.Describe(&i.Name, tokenNameDescription)
	a.Describe(&i.OrganizationName, "The organization's name.")
	a.Describe(&i.Description, "A description of the token.")
	a.Describe(
		&i.Admin,
		"Whether the token has the Admin role. Defaults to `false`. Mutually exclusive with `roleId`: "+
			"set `admin: true` or `roleId`, not both. Organizations on the restricted permission mode, "+
			"which includes every new organization, don't accept `admin: true`: set `roleId` to the "+
			"organization's Admin role there. See "+permissionModesDocsURL+" for details.",
	)
	a.SetDefault(&i.Admin, false)
	a.Describe(
		&i.Expires,
		"When the token expires, as an RFC 3339 date-time such as `2027-06-30T17:00:00Z`. Omit it for a "+
			"token that never expires. Pulumi Cloud rejects an expiry that is in the past, more than two "+
			"years away, or beyond the organization's maximum token lifetime.",
	)
	a.Describe(
		&i.RoleID,
		"The ID of the role to assign to the token. Use `getOrganizationRole` to look up a role's ID by its "+
			"name. Mutually exclusive with `admin: true`: set one or the other, not both. Pulumi Cloud "+
			"accepts both, but some of its permission checks still treat such a token as an Admin "+
			"whatever its role, so the provider rejects the combination. When neither is set, the token "+
			"has no role: it can work with the organization's stacks, environments and cloud accounts, "+
			"but it can't administer the organization. Organizations on the restricted permission mode, "+
			"which includes every new organization, require a role. See "+permissionModesDocsURL+" for details.",
	)
}

func (i *OrgAccessTokenInput) AutoName(autoname infer.SetAutoName) {
	autoname(&i.Name, tokenAutoName)
}

type OrgAccessTokenState struct {
	OrgAccessTokenInput
	Value string `pulumi:"value" provider:"secret"`
}

func (s *OrgAccessTokenState) Annotate(a infer.Annotator) {
	a.Describe(&s.Value, "The token's value.")
}

func (*OrgAccessToken) Create(
	ctx context.Context,
	req infer.CreateRequest[OrgAccessTokenInput],
) (infer.CreateResponse[OrgAccessTokenState], error) {
	if req.DryRun {
		return infer.CreateResponse[OrgAccessTokenState]{
			Output: OrgAccessTokenState{OrgAccessTokenInput: req.Inputs},
		}, nil
	}
	createReq := pulumiapi.CreateOrgAccessTokenRequest{Name: req.Inputs.Name}
	if req.Inputs.Description != nil {
		createReq.Description = *req.Inputs.Description
	}
	if req.Inputs.Admin != nil {
		createReq.Admin = *req.Inputs.Admin
	}
	if req.Inputs.Expires != nil {
		t, err := parseTokenExpiry(*req.Inputs.Expires)
		if err != nil {
			return infer.CreateResponse[OrgAccessTokenState]{}, err
		}
		createReq.Expires = t.Unix()
	}
	if req.Inputs.RoleID != nil {
		createReq.RoleID = *req.Inputs.RoleID
	}
	token, err := config.GetClient(ctx).CreateOrgAccessToken(ctx, req.Inputs.OrganizationName, createReq)
	if err != nil {
		return infer.CreateResponse[OrgAccessTokenState]{}, fmt.Errorf(
			"error creating org access token %q: %w", req.Inputs.Name, err,
		)
	}
	return infer.CreateResponse[OrgAccessTokenState]{
		ID: orgAccessTokenID(req.Inputs.OrganizationName, req.Inputs.Name, token.ID),
		Output: OrgAccessTokenState{
			OrgAccessTokenInput: req.Inputs,
			Value:               token.TokenValue,
		},
	}, nil
}

func (*OrgAccessToken) Delete(
	ctx context.Context,
	req infer.DeleteRequest[OrgAccessTokenState],
) (infer.DeleteResponse, error) {
	orgName, _, tokenID, err := splitOrgAccessTokenID(req.ID)
	if err != nil {
		return infer.DeleteResponse{}, err
	}
	return infer.DeleteResponse{}, config.GetClient(ctx).DeleteOrgAccessToken(ctx, tokenID, orgName)
}

func (*OrgAccessToken) Read(
	ctx context.Context,
	req infer.ReadRequest[OrgAccessTokenInput, OrgAccessTokenState],
) (infer.ReadResponse[OrgAccessTokenInput, OrgAccessTokenState], error) {
	orgName, _, tokenID, err := splitOrgAccessTokenID(req.ID)
	if err != nil {
		return infer.ReadResponse[OrgAccessTokenInput, OrgAccessTokenState]{}, err
	}

	token, err := config.GetClient(ctx).GetOrgAccessToken(ctx, tokenID, orgName)
	if err != nil {
		return infer.ReadResponse[OrgAccessTokenInput, OrgAccessTokenState]{}, err
	}
	if token == nil {
		return infer.ReadResponse[OrgAccessTokenInput, OrgAccessTokenState]{}, infer.ErrResourceMissing
	}

	admin := token.Admin
	inputs := OrgAccessTokenInput{
		Name:             token.Name,
		OrganizationName: orgName,
		Description:      stringPtrIfNonEmpty(token.Description),
		Admin:            &admin,
		Expires:          readTokenExpiry(token.Expires, req.State.Expires),
		RoleID:           stringPtrIfNonEmpty(token.RoleID),
	}
	return infer.ReadResponse[OrgAccessTokenInput, OrgAccessTokenState]{
		ID:     req.ID,
		Inputs: inputs,
		State: OrgAccessTokenState{
			OrgAccessTokenInput: inputs,
			// Token values aren't retrievable from the API after creation; carry
			// the existing secret from state so refresh does not erase it.
			Value: req.State.Value,
		},
	}, nil
}

func (*OrgAccessToken) Check(
	ctx context.Context,
	req infer.CheckRequest,
) (infer.CheckResponse[OrgAccessTokenInput], error) {
	in, failures, err := infer.DefaultCheck[OrgAccessTokenInput](ctx, req.NewInputs)
	if err != nil {
		return infer.CheckResponse[OrgAccessTokenInput]{}, err
	}

	if in.Expires != nil && !isUnknownInput(req.NewInputs, gcExpires) {
		if _, err := parseTokenExpiry(*in.Expires); err != nil {
			failures = append(failures, p.CheckFailure{Property: gcExpires, Reason: err.Error()})
		}
	}

	// Pulumi Cloud accepts admin together with a role, but some of its
	// permission checks still elevate an admin token to Admin whatever the
	// role says, so the two are mutually exclusive here.
	if in.Admin != nil && *in.Admin && in.RoleID != nil && *in.RoleID != "" &&
		!isUnknownInput(req.NewInputs, gcAdmin) && !isUnknownInput(req.NewInputs, gcRoleID) {
		failures = append(failures, p.CheckFailure{
			Property: gcRoleID,
			Reason:   "admin and roleId are mutually exclusive; set admin: true or roleId, not both",
		})
	}

	return infer.CheckResponse[OrgAccessTokenInput]{Inputs: in, Failures: failures}, nil
}

// StateMigrations strips the legacy "__inputs" outputs property that the
// pre-infer OrgAccessToken resource embedded in state. infer rejects unknown
// fields when decoding state, so without this migration a refresh against an
// existing stack errors with "Unrecognized field '__inputs'".
func (*OrgAccessToken) StateMigrations(context.Context) []infer.StateMigrationFunc[OrgAccessTokenState] {
	return []infer.StateMigrationFunc[OrgAccessTokenState]{
		infer.StateMigration(migrateOrgAccessTokenLegacyInputs),
	}
}

func migrateOrgAccessTokenLegacyInputs(
	_ context.Context, old property.Map,
) (infer.MigrationResult[OrgAccessTokenState], error) {
	if _, ok := old.GetOk(gcInputs); !ok {
		return infer.MigrationResult[OrgAccessTokenState]{}, nil
	}
	state := OrgAccessTokenState{}
	if v, ok := old.GetOk(gcName); ok && v.IsString() {
		state.Name = v.AsString()
	}
	if v, ok := old.GetOk(gcOrganizationName); ok && v.IsString() {
		state.OrganizationName = v.AsString()
	}
	if v, ok := old.GetOk(gcDescription); ok && v.IsString() {
		s := v.AsString()
		state.Description = &s
	}
	if v, ok := old.GetOk(gcAdmin); ok && v.IsBool() {
		b := v.AsBool()
		state.Admin = &b
	}
	if v, ok := old.GetOk(gcValue); ok && v.IsString() {
		state.Value = v.AsString()
	}
	return infer.MigrationResult[OrgAccessTokenState]{Result: &state}, nil
}

const (
	gcExpires = "expires"
	gcRoleID  = "roleId"
)

// tokenNameMaxLen is the longest name Pulumi Cloud accepts for an organization
// or team access token. Longer names fail with `400 Bad Request: the access
// token name is too long (max length 40 characters)`. The OpenAPI spec
// doesn't state the limit.
const tokenNameMaxLen = 40

const permissionModesDocsURL = "https://www.pulumi.com/docs/administration/concepts/rbac/permission-modes/"

// tokenNameDescription documents `name` on OrgAccessToken and TeamAccessToken,
// which share a namespace and the same rules.
const tokenNameDescription = "The name for the token, up to 40 characters. Organization and team tokens " +
	"share one set of names per organization, and Pulumi Cloud never frees a deleted token's name, so the " +
	"name must not have been used by any other token in the organization.\n\n" +
	"If omitted, Pulumi generates a name from the resource's logical name plus a random suffix, or follows " +
	"the stack's [autonaming configuration](https://www.pulumi.com/docs/iac/concepts/resources/names/#autonaming). " +
	"A replacement gets a new name. Removing `name` from an existing token keeps its current name until the " +
	"next replacement.\n\n" +
	"Every input on this resource triggers a replacement, so when `name` is set explicitly, changing any " +
	"other input fails with `409 Conflict: token name already exists`. Omit `name`, or change it along " +
	"with the other input."

// tokenAutoName shortens the logical name so that a generated name, which is
// the logical name plus a random suffix, fits in tokenNameMaxLen.
var tokenAutoName = infer.AutoNameConfig{
	Generate: func(_ context.Context, args infer.AutoNameGenerateArgs) (string, error) {
		suffix := fmt.Sprintf("-%08x", args.Rand.Uint32())
		base := []rune(args.URN.Name())
		if limit := tokenNameMaxLen - len(suffix); len(base) > limit {
			base = base[:limit]
		}
		return string(base) + suffix, nil
	},
}

func parseTokenExpiry(s string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}, fmt.Errorf(
			"%q is not a valid expiry; use an RFC 3339 date-time such as \"2027-06-30T17:00:00Z\"", s)
	}
	return t, nil
}

// readTokenExpiry converts the API's expiry to the input value. When the prior
// value denotes the same instant, it keeps the user's spelling (for example
// "2027-06-30T12:00:00-05:00") so refresh doesn't report a change.
func readTokenExpiry(epoch int64, prior *string) *string {
	if epoch == 0 {
		return nil
	}
	if prior != nil {
		if t, err := parseTokenExpiry(*prior); err == nil && t.Unix() == epoch {
			return prior
		}
	}
	s := time.Unix(epoch, 0).UTC().Format(time.RFC3339)
	return &s
}

func orgAccessTokenID(org, name, tokenID string) string {
	return fmt.Sprintf("%s/%s/%s", org, name, tokenID)
}

func splitOrgAccessTokenID(id string) (string, string, string, error) {
	// format: organization/name/tokenID. Name may itself contain slashes,
	// so org is the first segment and tokenID is the last.
	s := strings.Split(id, "/")
	if len(s) < 3 {
		return "", "", "", fmt.Errorf(
			"%q is invalid, must be of the form organization/name/tokenId",
			id,
		)
	}
	org := s[0]
	tokenID := s[len(s)-1]
	name := strings.Join(s[1:len(s)-1], "/")
	return org, name, tokenID, nil
}
