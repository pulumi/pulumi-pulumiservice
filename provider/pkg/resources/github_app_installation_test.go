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
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pulumi/pulumi-go-provider/infer"

	"github.com/pulumi/pulumi-pulumiservice/provider/pkg/config"
	"github.com/pulumi/pulumi-pulumiservice/provider/pkg/pulumiapi"
)

const testGitHubInstallURL = "https://github.com/apps/pulumi/installations/new?state=abc"

type gitHubAppClientMock struct {
	config.Client
	list    func(call int) []pulumiapi.GitHubIntegration
	calls   int
	get     func(integrationID string) *pulumiapi.GitHubIntegration
	deleted []string
}

func (c *gitHubAppClientMock) GetGitHubAppStatus(context.Context, string) (*pulumiapi.GitHubAppStatus, error) {
	return &pulumiapi.GitHubAppStatus{URLs: pulumiapi.GitHubAppURLs{InstallationURL: testGitHubInstallURL}}, nil
}

func (c *gitHubAppClientMock) ListGitHubIntegrations(context.Context, string) ([]pulumiapi.GitHubIntegration, error) {
	c.calls++
	return c.list(c.calls), nil
}

func (c *gitHubAppClientMock) GetGitHubIntegration(
	_ context.Context, _, integrationID string,
) (*pulumiapi.GitHubIntegration, error) {
	return c.get(integrationID), nil
}

func (c *gitHubAppClientMock) DeleteGitHubIntegration(_ context.Context, _, integrationID string) error {
	c.deleted = append(c.deleted, integrationID)
	return nil
}

func shortenGitHubAppInstallWait(t *testing.T, timeout time.Duration) {
	oldTimeout, oldInterval := defaultGitHubAppInstallTimeout, gitHubAppInstallPollInterval
	defaultGitHubAppInstallTimeout, gitHubAppInstallPollInterval = timeout, time.Millisecond
	t.Cleanup(func() {
		defaultGitHubAppInstallTimeout, gitHubAppInstallPollInterval = oldTimeout, oldInterval
	})
}

var (
	testAcmeIntegration  = pulumiapi.GitHubIntegration{ID: "int-acme", InstallationID: 101, AccountName: "Acme"}
	testOtherIntegration = pulumiapi.GitHubIntegration{ID: "int-other", InstallationID: 202, AccountName: "other"}
)

func TestGitHubAppInstallationCreate(t *testing.T) {
	t.Run("adopts an existing integration for the account", func(t *testing.T) {
		mock := &gitHubAppClientMock{list: func(int) []pulumiapi.GitHubIntegration {
			return []pulumiapi.GitHubIntegration{testOtherIntegration, testAcmeIntegration}
		}}
		resp, err := (&GitHubAppInstallation{}).Create(config.WithMockClient(t.Context(), mock),
			infer.CreateRequest[GitHubAppInstallationInput]{Inputs: GitHubAppInstallationInput{
				OrganizationName: gcMyOrg, GitHubAccount: new("acme"),
			}})
		require.NoError(t, err)
		assert.Equal(t, gcMyOrg+"/int-acme", resp.ID)
		assert.Equal(t, 101, resp.Output.InstallationID)
		assert.Equal(t, "Acme", resp.Output.AccountName)
		assert.Equal(t, 1, mock.calls)
	})

	for name, account := range map[string]*string{"unset": nil, "empty": new("")} {
		t.Run("waits for a new installation when githubAccount is "+name, func(t *testing.T) {
			shortenGitHubAppInstallWait(t, time.Minute)
			mock := &gitHubAppClientMock{list: func(call int) []pulumiapi.GitHubIntegration {
				if call < 3 {
					return []pulumiapi.GitHubIntegration{testOtherIntegration}
				}
				return []pulumiapi.GitHubIntegration{testOtherIntegration, testAcmeIntegration}
			}}
			resp, err := (&GitHubAppInstallation{}).Create(config.WithMockClient(t.Context(), mock),
				infer.CreateRequest[GitHubAppInstallationInput]{Inputs: GitHubAppInstallationInput{
					OrganizationName: gcMyOrg, GitHubAccount: account,
				}})
			require.NoError(t, err)
			assert.Equal(t, "int-acme", resp.Output.IntegrationID)
			assert.Equal(t, 3, mock.calls)
		})
	}

	t.Run("times out with the installation URL", func(t *testing.T) {
		shortenGitHubAppInstallWait(t, 20*time.Millisecond)
		mock := &gitHubAppClientMock{list: func(int) []pulumiapi.GitHubIntegration { return nil }}
		_, err := (&GitHubAppInstallation{}).Create(config.WithMockClient(t.Context(), mock),
			infer.CreateRequest[GitHubAppInstallationInput]{Inputs: GitHubAppInstallationInput{
				OrganizationName: gcMyOrg, GitHubAccount: new("acme"),
			}})
		require.Error(t, err)
		assert.Contains(t, err.Error(), testGitHubInstallURL)
	})

	t.Run("preview doesn't call the API", func(t *testing.T) {
		mock := &gitHubAppClientMock{}
		resp, err := (&GitHubAppInstallation{}).Create(config.WithMockClient(t.Context(), mock),
			infer.CreateRequest[GitHubAppInstallationInput]{DryRun: true, Inputs: GitHubAppInstallationInput{
				OrganizationName: gcMyOrg,
			}})
		require.NoError(t, err)
		assert.Equal(t, gcMyOrg, resp.Output.OrganizationName)
		assert.Equal(t, 0, mock.calls)
	})
}

func TestGitHubAppInstallationRead(t *testing.T) {
	mock := &gitHubAppClientMock{get: func(integrationID string) *pulumiapi.GitHubIntegration {
		if integrationID == testAcmeIntegration.ID {
			return &testAcmeIntegration
		}
		return nil
	}}
	ctx := config.WithMockClient(t.Context(), mock)

	resp, err := (&GitHubAppInstallation{}).Read(ctx,
		infer.ReadRequest[GitHubAppInstallationInput, GitHubAppInstallationState]{ID: gcMyOrg + "/int-acme"})
	require.NoError(t, err)
	assert.Equal(t, gcMyOrg, resp.Inputs.OrganizationName)
	assert.Equal(t, 101, resp.State.InstallationID)

	gone, err := (&GitHubAppInstallation{}).Read(ctx,
		infer.ReadRequest[GitHubAppInstallationInput, GitHubAppInstallationState]{ID: gcMyOrg + "/int-gone"})
	require.NoError(t, err)
	assert.Empty(t, gone.ID)

	_, err = (&GitHubAppInstallation{}).Read(ctx,
		infer.ReadRequest[GitHubAppInstallationInput, GitHubAppInstallationState]{ID: "missing-integration-id"})
	assert.Error(t, err)
}

func TestGitHubAppInstallationDelete(t *testing.T) {
	mock := &gitHubAppClientMock{}
	_, err := (&GitHubAppInstallation{}).Delete(config.WithMockClient(t.Context(), mock),
		infer.DeleteRequest[GitHubAppInstallationState]{ID: gcMyOrg + "/int-acme"})
	require.NoError(t, err)
	assert.Equal(t, []string{"int-acme"}, mock.deleted)
}
