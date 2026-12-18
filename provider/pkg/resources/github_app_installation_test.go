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
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	grpcstatus "google.golang.org/grpc/status"

	p "github.com/pulumi/pulumi-go-provider"
	"github.com/pulumi/pulumi-go-provider/infer"
	pulumirpc "github.com/pulumi/pulumi/sdk/v3/proto/go"

	"github.com/pulumi/pulumi-pulumiservice/provider/pkg/config"
	"github.com/pulumi/pulumi-pulumiservice/provider/pkg/pulumiapi"
)

const testGitHubInstallURL = "https://github.com/apps/pulumi/installations/new?state=abc"

const testGitHubAccount = "Acme"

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

	t.Run("times out as awaiting with the installation URL", func(t *testing.T) {
		shortenGitHubAppInstallWait(t, 20*time.Millisecond)
		logs := captureLogs(t)
		mock := &gitHubAppClientMock{list: func(int) []pulumiapi.GitHubIntegration { return nil }}
		_, err := (&GitHubAppInstallation{}).Create(config.WithMockClient(t.Context(), mock),
			infer.CreateRequest[GitHubAppInstallationInput]{Inputs: GitHubAppInstallationInput{
				OrganizationName: gcMyOrg, GitHubAccount: new("acme"),
			}})
		st, ok := grpcstatus.FromError(err)
		require.True(t, ok, "want a gRPC status error, got %v", err)
		assert.Contains(t, st.Message(), testGitHubInstallURL)
		require.Len(t, st.Details(), 1)
		assert.IsType(t, &pulumirpc.ErrorResourceAwaitFailed{}, st.Details()[0])
		assert.Contains(t, logs.String(), "level=WARN")
		assert.Contains(t, logs.String(), testGitHubInstallURL)
	})

	t.Run("awaits before the engine's deadline", func(t *testing.T) {
		shortenGitHubAppInstallWait(t, time.Hour)
		oldMargin := gitHubAppInstallAwaitMargin
		gitHubAppInstallAwaitMargin = 50 * time.Millisecond
		t.Cleanup(func() { gitHubAppInstallAwaitMargin = oldMargin })
		ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
		defer cancel()
		mock := &gitHubAppClientMock{list: func(int) []pulumiapi.GitHubIntegration { return nil }}
		_, err := (&GitHubAppInstallation{}).Create(config.WithMockClient(ctx, mock),
			infer.CreateRequest[GitHubAppInstallationInput]{Inputs: GitHubAppInstallationInput{
				OrganizationName: gcMyOrg, GitHubAccount: new("acme"),
			}})
		require.NoError(t, ctx.Err())
		st, ok := grpcstatus.FromError(err)
		require.True(t, ok, "want a gRPC status error, got %v", err)
		require.Len(t, st.Details(), 1)
		assert.IsType(t, &pulumirpc.ErrorResourceAwaitFailed{}, st.Details()[0])
	})

	t.Run("cancellation isn't an await", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		mock := &gitHubAppClientMock{list: func(int) []pulumiapi.GitHubIntegration {
			cancel()
			return nil
		}}
		_, err := (&GitHubAppInstallation{}).Create(config.WithMockClient(ctx, mock),
			infer.CreateRequest[GitHubAppInstallationInput]{Inputs: GitHubAppInstallationInput{
				OrganizationName: gcMyOrg, GitHubAccount: new("acme"),
			}})
		require.ErrorIs(t, err, context.Canceled)
	})

	t.Run("preview warns when the app must be installed", func(t *testing.T) {
		logs := captureLogs(t)
		mock := &gitHubAppClientMock{list: func(int) []pulumiapi.GitHubIntegration { return nil }}
		resp, err := (&GitHubAppInstallation{}).Create(config.WithMockClient(t.Context(), mock),
			infer.CreateRequest[GitHubAppInstallationInput]{DryRun: true, Inputs: GitHubAppInstallationInput{
				OrganizationName: gcMyOrg, GitHubAccount: new("acme"),
			}})
		require.NoError(t, err)
		assert.Empty(t, resp.ID)
		assert.Equal(t, gcMyOrg, resp.Output.OrganizationName)
		assert.Contains(t, logs.String(), "level=WARN")
		assert.Contains(t, logs.String(), testGitHubInstallURL)
	})

	t.Run("preview doesn't warn when it adopts an existing integration", func(t *testing.T) {
		logs := captureLogs(t)
		mock := &gitHubAppClientMock{list: func(int) []pulumiapi.GitHubIntegration {
			return []pulumiapi.GitHubIntegration{testAcmeIntegration}
		}}
		resp, err := (&GitHubAppInstallation{}).Create(config.WithMockClient(t.Context(), mock),
			infer.CreateRequest[GitHubAppInstallationInput]{DryRun: true, Inputs: GitHubAppInstallationInput{
				OrganizationName: gcMyOrg, GitHubAccount: new("acme"),
			}})
		require.NoError(t, err)
		assert.Empty(t, resp.ID)
		assert.Empty(t, logs.String())
	})
}

// Without an engine, the provider logs to slog's default logger.
func captureLogs(t *testing.T) *bytes.Buffer {
	var logs bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })
	return &logs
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

func TestGitHubAppInstallationDiff(t *testing.T) {
	lowerAccount := strings.ToLower(testGitHubAccount)
	state := GitHubAppInstallationState{
		GitHubAppInstallationInput: GitHubAppInstallationInput{
			OrganizationName: gcMyOrg,
			GitHubAccount:    new(testGitHubAccount),
		},
		IntegrationID: "int-1",
		AccountName:   testGitHubAccount,
	}
	cases := map[string]struct {
		inputs GitHubAppInstallationInput
		want   map[string]p.DiffKind
	}{
		"no change": {
			inputs: state.GitHubAppInstallationInput,
		},
		"account case change updates": {
			inputs: GitHubAppInstallationInput{OrganizationName: gcMyOrg, GitHubAccount: new(lowerAccount)},
			want:   map[string]p.DiffKind{gitHubAccountProperty: p.Update},
		},
		"removed account updates": {
			inputs: GitHubAppInstallationInput{OrganizationName: gcMyOrg},
			want:   map[string]p.DiffKind{gitHubAccountProperty: p.Update},
		},
		"empty account updates": {
			inputs: GitHubAppInstallationInput{OrganizationName: gcMyOrg, GitHubAccount: new("")},
			want:   map[string]p.DiffKind{gitHubAccountProperty: p.Update},
		},
		"another account replaces": {
			inputs: GitHubAppInstallationInput{OrganizationName: gcMyOrg, GitHubAccount: new("other")},
			want:   map[string]p.DiffKind{gitHubAccountProperty: p.UpdateReplace},
		},
		"another organization replaces": {
			inputs: GitHubAppInstallationInput{OrganizationName: "other-org", GitHubAccount: new(testGitHubAccount)},
			want:   map[string]p.DiffKind{"organizationName": p.UpdateReplace},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			resp, err := (&GitHubAppInstallation{}).Diff(t.Context(), infer.DiffRequest[
				GitHubAppInstallationInput, GitHubAppInstallationState,
			]{ID: gcMyOrg + "/int-1", Inputs: tc.inputs, State: state})
			require.NoError(t, err)
			assert.Equal(t, len(tc.want) > 0, resp.HasChanges)
			got := map[string]p.DiffKind{}
			for k, d := range resp.DetailedDiff {
				got[k] = d.Kind
			}
			if tc.want == nil {
				tc.want = map[string]p.DiffKind{}
			}
			assert.Equal(t, tc.want, got)
		})
	}

	t.Run("adding the installed account to an unset githubAccount updates", func(t *testing.T) {
		unset := state
		unset.GitHubAccount = nil
		resp, err := (&GitHubAppInstallation{}).Diff(t.Context(), infer.DiffRequest[
			GitHubAppInstallationInput, GitHubAppInstallationState,
		]{ID: gcMyOrg + "/int-1", Inputs: state.GitHubAppInstallationInput, State: unset})
		require.NoError(t, err)
		assert.Equal(t, p.Update, resp.DetailedDiff[gitHubAccountProperty].Kind)
	})
}

func TestGitHubAppInstallationUpdate(t *testing.T) {
	state := GitHubAppInstallationState{
		GitHubAppInstallationInput: GitHubAppInstallationInput{
			OrganizationName: gcMyOrg,
			GitHubAccount:    new(testGitHubAccount),
		},
		IntegrationID:  "int-1",
		InstallationID: 42,
		AccountName:    testGitHubAccount,
	}
	inputs := GitHubAppInstallationInput{OrganizationName: gcMyOrg, GitHubAccount: new(strings.ToLower(testGitHubAccount))}
	resp, err := (&GitHubAppInstallation{}).Update(t.Context(), infer.UpdateRequest[
		GitHubAppInstallationInput, GitHubAppInstallationState,
	]{ID: gcMyOrg + "/int-1", Inputs: inputs, State: state})
	require.NoError(t, err)
	want := state
	want.GitHubAppInstallationInput = inputs
	assert.Equal(t, want, resp.Output)
}
