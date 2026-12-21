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

	"google.golang.org/grpc/codes"
	grpcstatus "google.golang.org/grpc/status"

	p "github.com/pulumi/pulumi-go-provider"
	"github.com/pulumi/pulumi-go-provider/infer"
	pulumirpc "github.com/pulumi/pulumi/sdk/v3/proto/go"

	"github.com/pulumi/pulumi-pulumiservice/provider/pkg/config"
	"github.com/pulumi/pulumi-pulumiservice/provider/pkg/pulumiapi"
	"github.com/pulumi/pulumi-pulumiservice/provider/pkg/util"
)

// Variables so tests can shorten them.
var (
	defaultGitHubAppInstallTimeout = 10 * time.Minute
	gitHubAppInstallPollInterval   = 5 * time.Second
	gitHubAppInstallAwaitMargin    = 2 * time.Second
)

const gitHubAccountProperty = "githubAccount"

type GitHubAppInstallation struct{}

var (
	_ infer.CustomCreate[GitHubAppInstallationInput, GitHubAppInstallationState] = &GitHubAppInstallation{}
	_ infer.CustomDelete[GitHubAppInstallationState]                             = &GitHubAppInstallation{}
	_ infer.CustomDiff[GitHubAppInstallationInput, GitHubAppInstallationState]   = &GitHubAppInstallation{}
	_ infer.CustomRead[GitHubAppInstallationInput, GitHubAppInstallationState]   = &GitHubAppInstallation{}
	_ infer.CustomUpdate[GitHubAppInstallationInput, GitHubAppInstallationState] = &GitHubAppInstallation{}
)

func (*GitHubAppInstallation) Annotate(a infer.Annotator) {
	a.Describe(
		&GitHubAppInstallation{},
		"Installs the Pulumi GitHub App on a GitHub account and links the installation to an organization.\n\n"+
			"GitHub only lets a person install an app, in a browser. If the account doesn't have the app yet, "+
			"`pulumi up` logs an installation URL and waits until someone installs the app from it. The wait "+
			"uses the resource's `create` custom timeout, 10 minutes by default. If the organization already "+
			"has an integration for `githubAccount`, the resource adopts it and doesn't wait. If nobody installs "+
			"the app in time, the update ends with the resource awaiting (exit code 10) and no state; run "+
			"`pulumi up` again after the install.\n\n"+
			"`pulumi preview` warns when someone must install the app first.\n\n"+
			"Deleting this resource uninstalls the app from GitHub."+
			util.ImportDocs("pulumiservice:index:GitHubAppInstallation", "{organization}/{integrationId}",
				"my-org/7f3a1c2e-9b4d-4e8f-a6c1-2d5e8b9f0a3c",
				util.APIIDHint("integration ID", "/api/console/orgs/my-org/integrations/github",
					".integrations[] | {accountName, id}")),
	)
}

type GitHubAppInstallationInput struct {
	OrganizationName string  `pulumi:"organizationName"       provider:"replaceOnChanges"`
	GitHubAccount    *string `pulumi:"githubAccount,optional"`
}

func (i *GitHubAppInstallationInput) Annotate(a infer.Annotator) {
	a.Describe(&i.OrganizationName, "The organization's name.")
	a.Describe(&i.GitHubAccount, "The GitHub user or organization to install the app on. If the organization "+
		"already has an integration for this account, the resource adopts it. Omit it, or set it to an empty "+
		"string, to accept the first new installation. Setting it to another account replaces the resource; "+
		"changing only its case, or removing it, doesn't.")
}

type GitHubAppInstallationState struct {
	GitHubAppInstallationInput
	IntegrationID  string `pulumi:"integrationId"`
	InstallationID int    `pulumi:"installationId"`
	AccountName    string `pulumi:"accountName"`
}

func (s *GitHubAppInstallationState) Annotate(a infer.Annotator) {
	a.Describe(&s.IntegrationID, "The integration's ID in Pulumi Cloud.")
	a.Describe(&s.InstallationID, "The GitHub App installation ID that GitHub assigned.")
	a.Describe(&s.AccountName, "The GitHub user or organization the app is installed on.")
}

func (*GitHubAppInstallation) Create(
	ctx context.Context,
	req infer.CreateRequest[GitHubAppInstallationInput],
) (infer.CreateResponse[GitHubAppInstallationState], error) {
	preview := infer.CreateResponse[GitHubAppInstallationState]{
		Output: GitHubAppInstallationState{GitHubAppInstallationInput: req.Inputs},
	}
	if raw, ok := infer.GetRawRequest[p.CreateRequest](ctx); req.DryRun && ok && raw.Properties.HasComputed() {
		return preview, nil
	}
	orgName := req.Inputs.OrganizationName
	account := req.Inputs.GitHubAccount
	if account != nil && *account == "" {
		account = nil
	}
	client := config.GetClient(ctx)

	existing, err := client.ListGitHubIntegrations(ctx, orgName)
	if err != nil {
		return infer.CreateResponse[GitHubAppInstallationState]{}, err
	}
	if account != nil {
		if found := findGitHubIntegrationByAccount(existing, *account); found != nil {
			if req.DryRun {
				return preview, nil
			}
			return gitHubAppInstallationCreated(req.Inputs, found), nil
		}
	}
	known := make(map[string]bool, len(existing))
	for _, i := range existing {
		known[i.ID] = true
	}

	status, err := client.GetGitHubAppStatus(ctx, orgName)
	if err != nil {
		return infer.CreateResponse[GitHubAppInstallationState]{}, err
	}
	installURL := status.URLs.InstallationURL
	logger := p.GetLogger(ctx)
	if req.DryRun {
		logger.Warningf("Someone must install the Pulumi GitHub App from %s before `pulumi up` can create this resource",
			installURL)
		return preview, nil
	}
	logger.Infof("Install the Pulumi GitHub App to finish creating this resource: %s", installURL)
	logger.InfoStatus("Waiting for the Pulumi GitHub App to be installed")

	timeout := defaultGitHubAppInstallTimeout
	if raw, ok := infer.GetRawRequest[p.CreateRequest](ctx); ok && raw.Timeout > 0 {
		timeout = time.Duration(raw.Timeout * float64(time.Second))
	}
	deadline := time.Now().Add(timeout)
	// The engine cancels Create at the create timeout. Stop first so the update can end as awaiting.
	if d, ok := ctx.Deadline(); ok && d.Add(-gitHubAppInstallAwaitMargin).Before(deadline) {
		deadline = d.Add(-gitHubAppInstallAwaitMargin)
	}
	waitCtx, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()
	ticker := time.NewTicker(gitHubAppInstallPollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-waitCtx.Done():
			if ctx.Err() != nil {
				return infer.CreateResponse[GitHubAppInstallationState]{}, ctx.Err()
			}
			msg := fmt.Sprintf("The Pulumi GitHub App wasn't installed within %s. Install it from %s, "+
				"then run `pulumi up` again", timeout, installURL)
			// The engine doesn't print an await error's message.
			logger.Warning(msg)
			return infer.CreateResponse[GitHubAppInstallationState]{}, awaitError(msg)
		case <-ticker.C:
		}
		current, err := client.ListGitHubIntegrations(waitCtx, orgName)
		if err != nil {
			if waitCtx.Err() != nil {
				continue
			}
			return infer.CreateResponse[GitHubAppInstallationState]{}, err
		}
		if found := findNewGitHubIntegration(current, known, account); found != nil {
			return gitHubAppInstallationCreated(req.Inputs, found), nil
		}
	}
}

// awaitError ends the update with the resource awaiting (exit code 10) instead of failed. No state is written.
func awaitError(msg string) error {
	st, err := grpcstatus.New(codes.Unknown, msg).WithDetails(&pulumirpc.ErrorResourceAwaitFailed{})
	if err != nil {
		return err
	}
	return st.Err()
}

// Diff replaces the resource only when githubAccount names another account than the installed one. A
// replacement for the same account would adopt the same integration and then delete it.
func (*GitHubAppInstallation) Diff(
	_ context.Context,
	req infer.DiffRequest[GitHubAppInstallationInput, GitHubAppInstallationState],
) (infer.DiffResponse, error) {
	diff := map[string]p.PropertyDiff{}
	if req.Inputs.OrganizationName != req.State.OrganizationName {
		diff["organizationName"] = p.PropertyDiff{Kind: p.UpdateReplace, InputDiff: true}
	}
	newAccount, oldAccount := gitHubAccountOrEmpty(req.Inputs.GitHubAccount), gitHubAccountOrEmpty(req.State.GitHubAccount)
	if newAccount != oldAccount {
		kind := p.UpdateReplace
		if newAccount == "" || strings.EqualFold(newAccount, req.State.AccountName) {
			kind = p.Update
		}
		diff[gitHubAccountProperty] = p.PropertyDiff{Kind: kind, InputDiff: true}
	}
	return infer.DiffResponse{HasChanges: len(diff) > 0, DetailedDiff: diff}, nil
}

// Diff allows an update only when the installation still matches githubAccount, so there's nothing to call.
func (*GitHubAppInstallation) Update(
	_ context.Context,
	req infer.UpdateRequest[GitHubAppInstallationInput, GitHubAppInstallationState],
) (infer.UpdateResponse[GitHubAppInstallationState], error) {
	state := req.State
	state.GitHubAppInstallationInput = req.Inputs
	return infer.UpdateResponse[GitHubAppInstallationState]{Output: state}, nil
}

func gitHubAccountOrEmpty(account *string) string {
	if account == nil {
		return ""
	}
	return *account
}

func (*GitHubAppInstallation) Read(
	ctx context.Context,
	req infer.ReadRequest[GitHubAppInstallationInput, GitHubAppInstallationState],
) (infer.ReadResponse[GitHubAppInstallationInput, GitHubAppInstallationState], error) {
	orgName, integrationID, err := splitGitHubAppInstallationID(req.ID)
	if err != nil {
		return infer.ReadResponse[GitHubAppInstallationInput, GitHubAppInstallationState]{}, err
	}
	integration, err := config.GetClient(ctx).GetGitHubIntegration(ctx, orgName, integrationID)
	if err != nil {
		return infer.ReadResponse[GitHubAppInstallationInput, GitHubAppInstallationState]{}, err
	}
	if integration == nil {
		return infer.ReadResponse[GitHubAppInstallationInput, GitHubAppInstallationState]{}, infer.ErrResourceMissing
	}
	inputs := GitHubAppInstallationInput{
		OrganizationName: orgName,
		GitHubAccount:    req.Inputs.GitHubAccount,
	}
	return infer.ReadResponse[GitHubAppInstallationInput, GitHubAppInstallationState]{
		ID:     req.ID,
		Inputs: inputs,
		State: GitHubAppInstallationState{
			GitHubAppInstallationInput: inputs,
			IntegrationID:              integration.ID,
			InstallationID:             int(integration.InstallationID),
			AccountName:                integration.AccountName,
		},
	}, nil
}

func (*GitHubAppInstallation) Delete(
	ctx context.Context,
	req infer.DeleteRequest[GitHubAppInstallationState],
) (infer.DeleteResponse, error) {
	orgName, integrationID, err := splitGitHubAppInstallationID(req.ID)
	if err != nil {
		return infer.DeleteResponse{}, err
	}
	return infer.DeleteResponse{}, config.GetClient(ctx).DeleteGitHubIntegration(ctx, orgName, integrationID)
}

func gitHubAppInstallationCreated(
	inputs GitHubAppInstallationInput, integration *pulumiapi.GitHubIntegration,
) infer.CreateResponse[GitHubAppInstallationState] {
	return infer.CreateResponse[GitHubAppInstallationState]{
		ID: fmt.Sprintf("%s/%s", inputs.OrganizationName, integration.ID),
		Output: GitHubAppInstallationState{
			GitHubAppInstallationInput: inputs,
			IntegrationID:              integration.ID,
			InstallationID:             int(integration.InstallationID),
			AccountName:                integration.AccountName,
		},
	}
}

// GitHub logins are case-insensitive.
func findGitHubIntegrationByAccount(
	integrations []pulumiapi.GitHubIntegration, account string,
) *pulumiapi.GitHubIntegration {
	for i := range integrations {
		if strings.EqualFold(integrations[i].AccountName, account) {
			return &integrations[i]
		}
	}
	return nil
}

func findNewGitHubIntegration(
	integrations []pulumiapi.GitHubIntegration, known map[string]bool, account *string,
) *pulumiapi.GitHubIntegration {
	if account != nil {
		return findGitHubIntegrationByAccount(integrations, *account)
	}
	for i := range integrations {
		if !known[integrations[i].ID] {
			return &integrations[i]
		}
	}
	return nil
}

func splitGitHubAppInstallationID(id string) (string, string, error) {
	orgName, integrationID, ok := strings.Cut(id, "/")
	if !ok || orgName == "" || integrationID == "" || strings.Contains(integrationID, "/") {
		return "", "", fmt.Errorf("%q is invalid, must be of the form organization/integrationId", id)
	}
	return orgName, integrationID, nil
}
