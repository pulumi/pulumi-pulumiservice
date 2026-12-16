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
	"errors"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pulumi/pulumi-go-provider/infer"

	"github.com/pulumi/pulumi-pulumiservice/provider/pkg/config"
	"github.com/pulumi/pulumi-pulumiservice/provider/pkg/pulumiapi"
)

const (
	testOidcIssuerID   = "issuer-123"
	testOidcIssuerName = "test-issuer"
	testOidcIssuerURL  = "https://example.com"
	testAuthPolicyID   = "policy-1"
	testPolicyRoleID   = "role-456"
	testThumbprint     = "stored-thumbprint"
	testDeclared       = "declared"
)

type oidcIssuerClientMock struct {
	config.Client
	register func(
		ctx context.Context, org string, req pulumiapi.OidcIssuerRegistrationRequest,
	) (*pulumiapi.OidcIssuerRegistrationResponse, error)
	update func(
		ctx context.Context, org, issuerID string, req pulumiapi.OidcIssuerUpdateRequest,
	) (*pulumiapi.OidcIssuerRegistrationResponse, error)
	get            func(ctx context.Context, org, issuerID string) (*pulumiapi.OidcIssuerRegistrationResponse, error)
	getPolicies    func(ctx context.Context, org, issuerID string) (*pulumiapi.AuthPolicy, error)
	updatePolicies func(
		ctx context.Context, org, policyID string, req pulumiapi.AuthPolicyUpdateRequest,
	) (*pulumiapi.AuthPolicy, error)
	deleted []string
}

func (c *oidcIssuerClientMock) DeleteOidcIssuer(_ context.Context, _, issuerID string) error {
	c.deleted = append(c.deleted, issuerID)
	return nil
}

func (c *oidcIssuerClientMock) RegisterOidcIssuer(
	ctx context.Context, org string, req pulumiapi.OidcIssuerRegistrationRequest,
) (*pulumiapi.OidcIssuerRegistrationResponse, error) {
	return c.register(ctx, org, req)
}

func (c *oidcIssuerClientMock) UpdateOidcIssuer(
	ctx context.Context, org, issuerID string, req pulumiapi.OidcIssuerUpdateRequest,
) (*pulumiapi.OidcIssuerRegistrationResponse, error) {
	return c.update(ctx, org, issuerID, req)
}

func (c *oidcIssuerClientMock) GetOidcIssuer(
	ctx context.Context, org, issuerID string,
) (*pulumiapi.OidcIssuerRegistrationResponse, error) {
	return c.get(ctx, org, issuerID)
}

func (c *oidcIssuerClientMock) GetAuthPolicies(
	ctx context.Context, org, issuerID string,
) (*pulumiapi.AuthPolicy, error) {
	return c.getPolicies(ctx, org, issuerID)
}

func (c *oidcIssuerClientMock) UpdateAuthPolicies(
	ctx context.Context, org, policyID string, req pulumiapi.AuthPolicyUpdateRequest,
) (*pulumiapi.AuthPolicy, error) {
	return c.updatePolicies(ctx, org, policyID, req)
}

// newOidcIssuerClientMock returns a client whose auth policy calls behave like
// Pulumi Cloud: the update response leaves out roleID, the read returns it.
// Reading the issuer returns the thumbprint Pulumi Cloud stored for it.
func newOidcIssuerClientMock(t *testing.T) *oidcIssuerClientMock {
	t.Helper()
	stored := &pulumiapi.AuthPolicy{ID: testAuthPolicyID}
	return &oidcIssuerClientMock{
		get: func(_ context.Context, org, issuerID string) (*pulumiapi.OidcIssuerRegistrationResponse, error) {
			assert.Equal(t, gcMyOrg, org)
			return &pulumiapi.OidcIssuerRegistrationResponse{
				ID: issuerID, Name: testOidcIssuerName, URL: testOidcIssuerURL, Thumbprints: []string{testThumbprint},
			}, nil
		},
		getPolicies: func(_ context.Context, org, issuerID string) (*pulumiapi.AuthPolicy, error) {
			assert.Equal(t, gcMyOrg, org)
			assert.Equal(t, testOidcIssuerID, issuerID)
			return stored, nil
		},
		updatePolicies: func(
			_ context.Context, org, policyID string, req pulumiapi.AuthPolicyUpdateRequest,
		) (*pulumiapi.AuthPolicy, error) {
			assert.Equal(t, gcMyOrg, org)
			assert.Equal(t, testAuthPolicyID, policyID)
			stored = &pulumiapi.AuthPolicy{ID: testAuthPolicyID, Version: stored.Version + 1}
			response := &pulumiapi.AuthPolicy{ID: testAuthPolicyID, Version: stored.Version}
			for i := range req.Definition {
				stored.Definition = append(stored.Definition, &req.Definition[i])
				withoutRole := req.Definition[i]
				withoutRole.RoleID = nil
				response.Definition = append(response.Definition, &withoutRole)
			}
			return response, nil
		},
	}
}

func testRolePolicies() []AuthPolicyDefinition {
	roleID := testPolicyRoleID
	return []AuthPolicyDefinition{{
		Decision:  AuthPolicyDecisionAllow,
		TokenType: AuthPolicyTokenTypeOrganization,
		RoleID:    &roleID,
		Rules:     map[string]string{gcRepository: "my-org/repo"},
	}}
}

func TestOidcIssuerCreateKeepsPolicyRoleID(t *testing.T) {
	mock := newOidcIssuerClientMock(t)
	mock.register = func(
		_ context.Context, org string, req pulumiapi.OidcIssuerRegistrationRequest,
	) (*pulumiapi.OidcIssuerRegistrationResponse, error) {
		assert.Equal(t, gcMyOrg, org)
		return &pulumiapi.OidcIssuerRegistrationResponse{ID: testOidcIssuerID, Name: req.Name, URL: req.URL}, nil
	}
	ctx := config.WithMockClient(t.Context(), mock)

	policies := testRolePolicies()
	resp, err := (&OidcIssuer{}).Create(ctx, infer.CreateRequest[OidcIssuerInput]{
		Inputs: OidcIssuerInput{
			Organization: gcMyOrg,
			Name:         testOidcIssuerName,
			URL:          testOidcIssuerURL,
			Policies:     policies,
		},
	})
	require.NoError(t, err)
	assert.Equal(t, oidcIssuerID(gcMyOrg, testOidcIssuerID), resp.ID)
	assert.Equal(t, policies, resp.Output.Policies)
}

func TestOidcIssuerUpdateKeepsPolicyRoleID(t *testing.T) {
	mock := newOidcIssuerClientMock(t)
	mock.update = func(
		_ context.Context, org, issuerID string, req pulumiapi.OidcIssuerUpdateRequest,
	) (*pulumiapi.OidcIssuerRegistrationResponse, error) {
		assert.Equal(t, gcMyOrg, org)
		assert.Equal(t, testOidcIssuerID, issuerID)
		return &pulumiapi.OidcIssuerRegistrationResponse{ID: issuerID, Name: *req.Name, URL: testOidcIssuerURL}, nil
	}
	ctx := config.WithMockClient(t.Context(), mock)

	policies := testRolePolicies()
	resp, err := (&OidcIssuer{}).Update(ctx, infer.UpdateRequest[OidcIssuerInput, OidcIssuerState]{
		ID: oidcIssuerID(gcMyOrg, testOidcIssuerID),
		Inputs: OidcIssuerInput{
			Organization: gcMyOrg,
			Name:         testOidcIssuerName,
			URL:          testOidcIssuerURL,
			Policies:     policies,
		},
	})
	require.NoError(t, err)
	assert.Equal(t, policies, resp.Output.Policies)
}

func TestOidcIssuerID(t *testing.T) {
	assert.Equal(t, "my-org/issuer-123", oidcIssuerID(gcMyOrg, "issuer-123"))
}

func TestSplitOidcIssuerID(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		org, id, err := splitOidcIssuerID("my-org/issuer-123")
		require.NoError(t, err)
		assert.Equal(t, gcMyOrg, org)
		assert.Equal(t, "issuer-123", id)
	})

	t.Run("too few parts", func(t *testing.T) {
		_, _, err := splitOidcIssuerID("just-one")
		require.Error(t, err)
	})

	t.Run("too many parts", func(t *testing.T) {
		_, _, err := splitOidcIssuerID("a/b/c")
		require.Error(t, err)
	})
}

func TestOidcIssuerPolicySerialization(t *testing.T) {
	t.Parallel()

	teamName := "dream-team"
	userLogin := "testuser"
	runnerID := "runner-123"
	roleID := "role-456"
	audience := "urn:pulumi:org:test-org"
	sub := "repo:organization/repo:*"
	defaultRule := map[string]string{
		"aud": audience,
		"sub": sub,
	}
	maxExpiration := int64(3600)

	input := OidcIssuerInput{
		Organization:         "test-org",
		Name:                 "test-issuer",
		URL:                  "https://example.com",
		MaxExpirationSeconds: &maxExpiration,
		Thumbprints:          []string{"thumbprint1", "thumbprint2"},
		Policies: []AuthPolicyDefinition{
			{
				Decision:              AuthPolicyDecisionAllow,
				TokenType:             AuthPolicyTokenTypeOrganization,
				AuthorizedPermissions: []AuthPolicyPermissionLevel{AuthPolicyPermissionLevelAdmin},
				Rules:                 defaultRule,
			},
			{
				Decision:  AuthPolicyDecisionDeny,
				TokenType: AuthPolicyTokenTypePersonal,
				UserLogin: &userLogin,
				Rules: map[string]string{
					"aud": audience,
					"sub": "pulumi:deploy:org:test-org:project:test-project:*",
					"env": "production",
				},
			},
			{
				Decision:              AuthPolicyDecisionAllow,
				TokenType:             AuthPolicyTokenTypeTeam,
				TeamName:              &teamName,
				AuthorizedPermissions: []AuthPolicyPermissionLevel{AuthPolicyPermissionLevelStandard},
				Rules:                 defaultRule,
			},
			{
				Decision:  AuthPolicyDecisionAllow,
				TokenType: AuthPolicyTokenTypeDeploymentRunner,
				RunnerID:  &runnerID,
				Rules:     defaultRule,
			},
			{
				Decision:  AuthPolicyDecisionDeny,
				TokenType: AuthPolicyTokenTypeOrganization,
				RoleID:    &roleID,
				Rules:     defaultRule,
			},
		},
	}

	apiRequest := policiesToAPIRequest(input.Policies)
	apiPoliciesPtr := make([]*pulumiapi.AuthPolicyDefinition, len(apiRequest.Definition))
	for i := range apiRequest.Definition {
		apiPoliciesPtr[i] = &apiRequest.Definition[i]
	}

	resultPolicies := apiPoliciesToInputs(apiPoliciesPtr)
	assert.Equal(t, input.Policies, resultPolicies)
}

func TestOidcIssuerCreateStoresThumbprintsPulumiCloudPicked(t *testing.T) {
	mock := newOidcIssuerClientMock(t)
	mock.register = func(
		_ context.Context, _ string, req pulumiapi.OidcIssuerRegistrationRequest,
	) (*pulumiapi.OidcIssuerRegistrationResponse, error) {
		assert.Empty(t, req.Thumbprints)
		return &pulumiapi.OidcIssuerRegistrationResponse{ID: testOidcIssuerID, Name: req.Name, URL: req.URL}, nil
	}
	ctx := config.WithMockClient(t.Context(), mock)

	resp, err := (&OidcIssuer{}).Create(ctx, infer.CreateRequest[OidcIssuerInput]{
		Inputs: OidcIssuerInput{Organization: gcMyOrg, Name: testOidcIssuerName, URL: testOidcIssuerURL},
	})
	require.NoError(t, err)
	assert.Equal(t, []string{testThumbprint}, resp.Output.Thumbprints)
}

func TestOidcIssuerUpdateWithoutThumbprintsKeepsStoredOnes(t *testing.T) {
	mock := newOidcIssuerClientMock(t)
	mock.update = func(
		_ context.Context, _, issuerID string, req pulumiapi.OidcIssuerUpdateRequest,
	) (*pulumiapi.OidcIssuerRegistrationResponse, error) {
		assert.Nil(t, req.Thumbprints, "an update without thumbprints must not ask to remove the stored ones")
		return &pulumiapi.OidcIssuerRegistrationResponse{ID: issuerID, Name: *req.Name, URL: testOidcIssuerURL}, nil
	}
	ctx := config.WithMockClient(t.Context(), mock)

	maxExpiration := int64(7200)
	resp, err := (&OidcIssuer{}).Update(ctx, infer.UpdateRequest[OidcIssuerInput, OidcIssuerState]{
		ID: oidcIssuerID(gcMyOrg, testOidcIssuerID),
		Inputs: OidcIssuerInput{
			Organization:         gcMyOrg,
			Name:                 testOidcIssuerName,
			URL:                  testOidcIssuerURL,
			MaxExpirationSeconds: &maxExpiration,
		},
	})
	require.NoError(t, err)
	assert.Equal(t, []string{testThumbprint}, resp.Output.Thumbprints)
}

func TestOidcIssuerUpdateSendsDeclaredThumbprints(t *testing.T) {
	declared := []string{testDeclared}
	req := (&OidcIssuerInput{Name: testOidcIssuerName, Thumbprints: declared}).toUpdateRequest()
	require.NotNil(t, req.Thumbprints)
	assert.Equal(t, declared, *req.Thumbprints)
}

func TestOidcIssuerReadInputs(t *testing.T) {
	stored := []string{testThumbprint}
	defaultDeny := []AuthPolicyDefinition{{Decision: AuthPolicyDecisionDeny, TokenType: "personal"}}
	declared := testRolePolicies()
	liveDefault := []*pulumiapi.AuthPolicyDefinition{{Decision: "deny", TokenType: "personal"}}
	liveDeclared := []*pulumiapi.AuthPolicyDefinition{{
		Decision:  "allow",
		TokenType: gcOrganization,
		RoleID:    declared[0].RoleID,
		Rules:     declared[0].Rules,
	}}
	liveChanged := append(slices.Clone(liveDefault), &pulumiapi.AuthPolicyDefinition{Decision: "allow", TokenType: gcTeam})

	for _, tc := range []struct {
		name            string
		prior           OidcIssuerInput
		priorState      OidcIssuerState
		live            []*pulumiapi.AuthPolicyDefinition
		wantThumbprints []string
		wantPolicies    []AuthPolicyDefinition
	}{
		{
			name:       "declared none, unchanged",
			prior:      OidcIssuerInput{Organization: gcMyOrg},
			priorState: OidcIssuerState{Thumbprints: stored, Policies: defaultDeny},
			live:       liveDefault,
		},
		{
			name:            "declared none, changed outside Pulumi",
			prior:           OidcIssuerInput{Organization: gcMyOrg},
			priorState:      OidcIssuerState{Thumbprints: []string{"old"}, Policies: defaultDeny},
			live:            liveChanged,
			wantThumbprints: stored,
			wantPolicies: append(slices.Clone(defaultDeny),
				AuthPolicyDefinition{Decision: AuthPolicyDecisionAllow, TokenType: gcTeam}),
		},
		{
			name:            "declared some",
			prior:           OidcIssuerInput{Organization: gcMyOrg, Thumbprints: stored, Policies: declared},
			priorState:      OidcIssuerState{Thumbprints: stored, Policies: declared},
			live:            liveDeclared,
			wantThumbprints: stored,
			wantPolicies:    declared,
		},
		{
			name:            "import",
			live:            liveDefault,
			wantThumbprints: stored,
			wantPolicies:    defaultDeny,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock := newOidcIssuerClientMock(t)
			mock.getPolicies = func(context.Context, string, string) (*pulumiapi.AuthPolicy, error) {
				return &pulumiapi.AuthPolicy{ID: testAuthPolicyID, Definition: tc.live}, nil
			}
			ctx := config.WithMockClient(t.Context(), mock)

			resp, err := (&OidcIssuer{}).Read(ctx, infer.ReadRequest[OidcIssuerInput, OidcIssuerState]{
				ID:     oidcIssuerID(gcMyOrg, testOidcIssuerID),
				Inputs: tc.prior,
				State:  tc.priorState,
			})
			require.NoError(t, err)
			assert.Equal(t, tc.wantThumbprints, resp.Inputs.Thumbprints)
			assert.Equal(t, tc.wantPolicies, resp.Inputs.Policies)
			assert.Equal(t, stored, resp.State.Thumbprints)
		})
	}
}

var errOidcTestAPI = errors.New("api error")

// registerWithoutThumbprints registers an issuer the way Pulumi Cloud answers when the program sets no thumbprints.
func registerWithoutThumbprints(
	_ context.Context, _ string, req pulumiapi.OidcIssuerRegistrationRequest,
) (*pulumiapi.OidcIssuerRegistrationResponse, error) {
	return &pulumiapi.OidcIssuerRegistrationResponse{ID: testOidcIssuerID, Name: req.Name, URL: req.URL}, nil
}

func TestOidcIssuerCreateFailures(t *testing.T) {
	for _, tc := range []struct {
		name      string
		policies  []AuthPolicyDefinition
		breakMock func(*oidcIssuerClientMock)
		wantErr   string
		wantInit  bool
	}{
		{
			name:     "policy update rejected",
			policies: testRolePolicies(),
			breakMock: func(m *oidcIssuerClientMock) {
				m.updatePolicies = func(
					context.Context, string, string, pulumiapi.AuthPolicyUpdateRequest,
				) (*pulumiapi.AuthPolicy, error) {
					return nil, errOidcTestAPI
				}
			},
			wantErr: "error updating auth policies",
		},
		{
			name:     "policy read back fails",
			policies: testRolePolicies(),
			breakMock: func(m *oidcIssuerClientMock) {
				get := m.getPolicies
				calls := 0
				m.getPolicies = func(ctx context.Context, org, issuerID string) (*pulumiapi.AuthPolicy, error) {
					calls++
					if calls > 1 {
						return nil, errOidcTestAPI
					}
					return get(ctx, org, issuerID)
				}
			},
			wantErr: "error retrieving auth policies",
		},
		{
			name: "issuer read back fails",
			breakMock: func(m *oidcIssuerClientMock) {
				m.get = func(context.Context, string, string) (*pulumiapi.OidcIssuerRegistrationResponse, error) {
					return nil, errOidcTestAPI
				}
			},
			wantErr:  "error reading oidc issuer",
			wantInit: true,
		},
		{
			name: "issuer gone on read back",
			breakMock: func(m *oidcIssuerClientMock) {
				m.get = func(context.Context, string, string) (*pulumiapi.OidcIssuerRegistrationResponse, error) {
					return nil, nil
				}
			},
			wantErr:  "not found after writing it",
			wantInit: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock := newOidcIssuerClientMock(t)
			mock.register = registerWithoutThumbprints
			tc.breakMock(mock)
			ctx := config.WithMockClient(t.Context(), mock)

			resp, err := (&OidcIssuer{}).Create(ctx, infer.CreateRequest[OidcIssuerInput]{
				Inputs: OidcIssuerInput{
					Organization: gcMyOrg,
					Name:         testOidcIssuerName,
					URL:          testOidcIssuerURL,
					Policies:     tc.policies,
				},
			})

			if !tc.wantInit {
				require.ErrorContains(t, err, tc.wantErr)
				assert.Equal(t, []string{testOidcIssuerID}, mock.deleted)
				return
			}
			var initFailed infer.ResourceInitFailedError
			require.ErrorAs(t, err, &initFailed)
			require.Len(t, initFailed.Reasons, 1)
			assert.Contains(t, initFailed.Reasons[0], tc.wantErr)
			assert.Equal(t, oidcIssuerID(gcMyOrg, testOidcIssuerID), resp.ID)
			assert.Empty(t, mock.deleted)
		})
	}
}

func TestOidcIssuerUpdateFailures(t *testing.T) {
	for _, tc := range []struct {
		name      string
		policies  []AuthPolicyDefinition
		breakMock func(*oidcIssuerClientMock)
		wantErr   string
	}{
		{
			name:     "policy update rejected",
			policies: testRolePolicies(),
			breakMock: func(m *oidcIssuerClientMock) {
				m.updatePolicies = func(
					context.Context, string, string, pulumiapi.AuthPolicyUpdateRequest,
				) (*pulumiapi.AuthPolicy, error) {
					return nil, errOidcTestAPI
				}
			},
			wantErr: "error updating auth policies",
		},
		{
			name: "issuer read back fails",
			breakMock: func(m *oidcIssuerClientMock) {
				m.get = func(context.Context, string, string) (*pulumiapi.OidcIssuerRegistrationResponse, error) {
					return nil, errOidcTestAPI
				}
			},
			wantErr: "error reading oidc issuer",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock := newOidcIssuerClientMock(t)
			mock.update = func(
				_ context.Context, _, issuerID string, req pulumiapi.OidcIssuerUpdateRequest,
			) (*pulumiapi.OidcIssuerRegistrationResponse, error) {
				return &pulumiapi.OidcIssuerRegistrationResponse{ID: issuerID, Name: *req.Name, URL: testOidcIssuerURL}, nil
			}
			tc.breakMock(mock)
			ctx := config.WithMockClient(t.Context(), mock)

			_, err := (&OidcIssuer{}).Update(ctx, infer.UpdateRequest[OidcIssuerInput, OidcIssuerState]{
				ID: oidcIssuerID(gcMyOrg, testOidcIssuerID),
				Inputs: OidcIssuerInput{
					Organization: gcMyOrg,
					Name:         testOidcIssuerName,
					URL:          testOidcIssuerURL,
					Policies:     tc.policies,
				},
			})

			require.ErrorContains(t, err, tc.wantErr)
		})
	}
}

func TestOidcIssuerCreateKeepsDeclaredThumbprintsWithoutReadingBack(t *testing.T) {
	mock := newOidcIssuerClientMock(t)
	mock.register = func(
		_ context.Context, _ string, req pulumiapi.OidcIssuerRegistrationRequest,
	) (*pulumiapi.OidcIssuerRegistrationResponse, error) {
		return &pulumiapi.OidcIssuerRegistrationResponse{
			ID: testOidcIssuerID, Name: req.Name, URL: req.URL, Thumbprints: req.Thumbprints,
		}, nil
	}
	mock.get = func(context.Context, string, string) (*pulumiapi.OidcIssuerRegistrationResponse, error) {
		t.Fatal("the issuer must not be read back when the response has thumbprints")
		return nil, nil
	}
	ctx := config.WithMockClient(t.Context(), mock)

	resp, err := (&OidcIssuer{}).Create(ctx, infer.CreateRequest[OidcIssuerInput]{
		Inputs: OidcIssuerInput{
			Organization: gcMyOrg,
			Name:         testOidcIssuerName,
			URL:          testOidcIssuerURL,
			Thumbprints:  []string{testDeclared},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, []string{testDeclared}, resp.Output.Thumbprints)
}
