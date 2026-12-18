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
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pulumi/pulumi-cloud-sdk/go/apitype"
	"github.com/pulumi/pulumi-go-provider/infer"
	"github.com/pulumi/pulumi/sdk/v3/go/property"

	"github.com/pulumi/pulumi-pulumiservice/provider/pkg/config"
	"github.com/pulumi/pulumi-pulumiservice/provider/pkg/pulumiapi"
)

const testRotationSettingsID = "an-org/a-project/an-env"

var testRotationSettingsEnv = pulumiapi.EnvironmentIdentifier{
	OrgName: "an-org", ProjectName: "a-project", EnvName: "an-env",
}

type rotationSettingsClientMock struct {
	config.Client
	settings *pulumiapi.EnvironmentSettings
	getErr   error
	setErr   error
	// set records each SetEnvironmentRotationServicePrincipal call; a nil
	// element is a call that cleared the selection.
	set []*pulumiapi.ServicePrincipalRequest
}

func (m *rotationSettingsClientMock) GetEnvironmentSettings(
	_ context.Context, env pulumiapi.EnvironmentIdentifier,
) (*pulumiapi.EnvironmentSettings, error) {
	if env != testRotationSettingsEnv {
		return nil, errors.New("unexpected environment")
	}
	return m.settings, m.getErr
}

func (m *rotationSettingsClientMock) SetEnvironmentRotationServicePrincipal(
	_ context.Context, env pulumiapi.EnvironmentIdentifier, sp *pulumiapi.ServicePrincipalRequest,
) error {
	if env != testRotationSettingsEnv {
		return errors.New("unexpected environment")
	}
	m.set = append(m.set, sp)
	return m.setErr
}

func rotationSettingsInput(sp EnvironmentRotationServicePrincipal) EnvironmentRotationSettingsInput {
	return EnvironmentRotationSettingsInput{
		Organization:     "an-org",
		Project:          "a-project",
		Environment:      "an-env",
		ServicePrincipal: sp,
	}
}

func TestEnvironmentRotationSettingsCheck(t *testing.T) {
	base := func(sp property.Value) property.Map {
		return property.NewMap(map[string]property.Value{
			"organization":     property.New("an-org"),
			"project":          property.New("a-project"),
			gcEnvironment:      property.New("an-env"),
			gcServicePrincipal: sp,
		})
	}
	spMap := func(kv map[string]property.Value) property.Value { return property.New(property.NewMap(kv)) }

	for name, tc := range map[string]struct {
		sp             property.Value
		failOn, reason string
	}{
		"login passes": {sp: spMap(map[string]property.Value{gcLogin: property.New(testRunAsLogin)})},
		"team passes":  {sp: spMap(map[string]property.Value{gcTeamName: property.New(testRunAsTeam)})},
		"unknown passes": {
			sp: spMap(map[string]property.Value{gcLogin: property.New(property.Computed)}),
		},
		"both fail": {
			sp: spMap(map[string]property.Value{
				gcLogin:    property.New(testRunAsLogin),
				gcTeamName: property.New(testRunAsTeam),
			}),
			failOn: "servicePrincipal.teamName",
			reason: "set only one of login and teamName",
		},
		"neither fails": {
			sp:     spMap(map[string]property.Value{}),
			failOn: "servicePrincipal",
			reason: "set login or teamName",
		},
	} {
		t.Run(name, func(t *testing.T) {
			resp, err := (&EnvironmentRotationSettings{}).Check(t.Context(), infer.CheckRequest{NewInputs: base(tc.sp)})
			require.NoError(t, err)
			if tc.failOn == "" {
				assert.Empty(t, resp.Failures)
				return
			}
			require.Len(t, resp.Failures, 1, "failures: %v", resp.Failures)
			assert.Equal(t, tc.failOn, resp.Failures[0].Property)
			assert.Equal(t, tc.reason, resp.Failures[0].Reason)
		})
	}
}

func TestEnvironmentRotationSettingsCreate(t *testing.T) {
	t.Run("selects a service principal by login", func(t *testing.T) {
		mock := &rotationSettingsClientMock{}
		in := rotationSettingsInput(EnvironmentRotationServicePrincipal{Login: testRunAsLogin})
		resp, err := (&EnvironmentRotationSettings{}).Create(config.WithMockClient(t.Context(), mock),
			infer.CreateRequest[EnvironmentRotationSettingsInput]{Inputs: in})
		require.NoError(t, err)
		assert.Equal(t, testRotationSettingsID, resp.ID)
		assert.Equal(t, in, resp.Output.EnvironmentRotationSettingsInput)
		assert.Equal(t, []*pulumiapi.ServicePrincipalRequest{{UserID: new(testRunAsLogin)}}, mock.set)
	})

	t.Run("selects a team", func(t *testing.T) {
		mock := &rotationSettingsClientMock{}
		in := rotationSettingsInput(EnvironmentRotationServicePrincipal{TeamName: testRunAsTeam})
		_, err := (&EnvironmentRotationSettings{}).Create(config.WithMockClient(t.Context(), mock),
			infer.CreateRequest[EnvironmentRotationSettingsInput]{Inputs: in})
		require.NoError(t, err)
		assert.Equal(t, []*pulumiapi.ServicePrincipalRequest{{TeamName: new(testRunAsTeam)}}, mock.set)
	})

	t.Run("surfaces the service's error", func(t *testing.T) {
		mock := &rotationSettingsClientMock{setErr: errors.New("400 API error: lacks environment:rotate")}
		_, err := (&EnvironmentRotationSettings{}).Create(config.WithMockClient(t.Context(), mock),
			infer.CreateRequest[EnvironmentRotationSettingsInput]{
				Inputs: rotationSettingsInput(EnvironmentRotationServicePrincipal{Login: testRunAsLogin}),
			})
		assert.ErrorContains(t, err, "lacks environment:rotate")
	})

	t.Run("preview makes no call", func(t *testing.T) {
		mock := &rotationSettingsClientMock{}
		_, err := (&EnvironmentRotationSettings{}).Create(config.WithMockClient(t.Context(), mock),
			infer.CreateRequest[EnvironmentRotationSettingsInput]{
				Inputs: rotationSettingsInput(EnvironmentRotationServicePrincipal{Login: testRunAsLogin}),
				DryRun: true,
			})
		require.NoError(t, err)
		assert.Empty(t, mock.set)
	})
}

func TestEnvironmentRotationSettingsUpdate(t *testing.T) {
	mock := &rotationSettingsClientMock{}
	in := rotationSettingsInput(EnvironmentRotationServicePrincipal{TeamName: testRunAsTeam})
	resp, err := (&EnvironmentRotationSettings{}).Update(config.WithMockClient(t.Context(), mock),
		infer.UpdateRequest[EnvironmentRotationSettingsInput, EnvironmentRotationSettingsState]{
			ID:     testRotationSettingsID,
			Inputs: in,
			State: EnvironmentRotationSettingsState{
				rotationSettingsInput(EnvironmentRotationServicePrincipal{Login: testRunAsLogin}),
			},
		})
	require.NoError(t, err)
	assert.Equal(t, in, resp.Output.EnvironmentRotationSettingsInput)
	assert.Equal(t, []*pulumiapi.ServicePrincipalRequest{{TeamName: new(testRunAsTeam)}}, mock.set)
}

func TestEnvironmentRotationSettingsDelete(t *testing.T) {
	state := EnvironmentRotationSettingsState{
		rotationSettingsInput(EnvironmentRotationServicePrincipal{Login: testRunAsLogin}),
	}
	del := func(mock *rotationSettingsClientMock) error {
		_, err := (&EnvironmentRotationSettings{}).Delete(config.WithMockClient(t.Context(), mock),
			infer.DeleteRequest[EnvironmentRotationSettingsState]{ID: testRotationSettingsID, State: state})
		return err
	}

	t.Run("clears the selection", func(t *testing.T) {
		mock := &rotationSettingsClientMock{}
		require.NoError(t, del(mock))
		assert.Equal(t, []*pulumiapi.ServicePrincipalRequest{nil}, mock.set)
	})

	t.Run("succeeds when the environment is gone", func(t *testing.T) {
		mock := &rotationSettingsClientMock{setErr: &pulumiapi.ErrorResponse{StatusCode: http.StatusNotFound}}
		assert.NoError(t, del(mock))
	})

	t.Run("surfaces a refusal", func(t *testing.T) {
		mock := &rotationSettingsClientMock{setErr: &pulumiapi.ErrorResponse{
			StatusCode: http.StatusBadRequest, Message: "delete the schedule before removing it",
		}}
		assert.ErrorContains(t, del(mock), "delete the schedule")
	})
}

func TestEnvironmentRotationSettingsRead(t *testing.T) {
	read := func(t *testing.T, mock *rotationSettingsClientMock) infer.ReadResponse[
		EnvironmentRotationSettingsInput, EnvironmentRotationSettingsState,
	] {
		t.Helper()
		resp, err := (&EnvironmentRotationSettings{}).Read(config.WithMockClient(t.Context(), mock),
			infer.ReadRequest[EnvironmentRotationSettingsInput, EnvironmentRotationSettingsState]{
				ID: testRotationSettingsID,
			})
		require.NoError(t, err)
		return resp
	}
	withSelection := func(sp *pulumiapi.AssignmentPrincipal) *pulumiapi.EnvironmentSettings {
		return &pulumiapi.EnvironmentSettings{
			SecretRotation: &apitype.EnvironmentSecretRotationSettings{ServicePrincipal: sp},
		}
	}

	for name, tc := range map[string]struct {
		settings *pulumiapi.EnvironmentSettings
		want     EnvironmentRotationServicePrincipal
	}{
		"user-defined service principal": {
			settings: withSelection(runAsUser()),
			want:     EnvironmentRotationServicePrincipal{Login: testRunAsLogin},
		},
		"team's service principal": {
			settings: withSelection(runAsTeam()),
			want:     EnvironmentRotationServicePrincipal{TeamName: testRunAsTeam},
		},
		"none selected": {settings: withSelection(nil)},
		// Organizations that can't name a service principal for rotations get no secretRotation.
		"no rotation settings": {settings: &pulumiapi.EnvironmentSettings{}},
	} {
		t.Run(name, func(t *testing.T) {
			resp := read(t, &rotationSettingsClientMock{settings: tc.settings})
			assert.Equal(t, testRotationSettingsID, resp.ID)
			assert.Equal(t, rotationSettingsInput(tc.want), resp.Inputs)
			assert.Equal(t, resp.Inputs, resp.State.EnvironmentRotationSettingsInput)
		})
	}

	t.Run("a deleted environment deletes the resource", func(t *testing.T) {
		_, err := (&EnvironmentRotationSettings{}).Read(config.WithMockClient(t.Context(), &rotationSettingsClientMock{}),
			infer.ReadRequest[EnvironmentRotationSettingsInput, EnvironmentRotationSettingsState]{
				ID: testRotationSettingsID,
			})
		require.ErrorIs(t, err, infer.ErrResourceMissing)
	})

	t.Run("rejects a malformed ID", func(t *testing.T) {
		_, err := (&EnvironmentRotationSettings{}).Read(config.WithMockClient(t.Context(), &rotationSettingsClientMock{}),
			infer.ReadRequest[EnvironmentRotationSettingsInput, EnvironmentRotationSettingsState]{ID: "an-org/an-env"})
		assert.ErrorContains(t, err, "expected organization/project/environment")
	})
}
