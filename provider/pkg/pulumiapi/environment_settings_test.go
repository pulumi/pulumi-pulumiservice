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

package pulumiapi

import (
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pulumi/pulumi-cloud-sdk/go/apitype"
)

const testEnvSettingsPath = "/api/esc/environments/an-org/a-project/rotating-env/settings"

var testSettingsEnv = EnvironmentIdentifier{OrgName: "an-org", ProjectName: "a-project", EnvName: "rotating-env"}

func TestGetEnvironmentSettings(t *testing.T) {
	t.Run("returns the selected service principal", func(t *testing.T) {
		want := EnvironmentSettings{
			SecretRotation: &apitype.EnvironmentSecretRotationSettings{
				ServicePrincipal: &AssignmentPrincipal{User: &ServicePrincipalUser{GitHubLogin: testSPLogin}},
			},
		}
		c := startTestServer(t, testServerConfig{
			ExpectedReqMethod: http.MethodGet,
			ExpectedReqPath:   testEnvSettingsPath,
			ResponseCode:      http.StatusOK,
			ResponseBody:      want,
		})
		got, err := c.GetEnvironmentSettings(t.Context(), testSettingsEnv)
		require.NoError(t, err)
		assert.Equal(t, &want, got)
	})

	t.Run("returns nil when the environment doesn't exist", func(t *testing.T) {
		c := startTestServer(t, testServerConfig{
			ExpectedReqMethod: http.MethodGet,
			ExpectedReqPath:   testEnvSettingsPath,
			ResponseCode:      http.StatusNotFound,
			ResponseBody:      ErrorResponse{StatusCode: http.StatusNotFound, Message: notFoundError},
		})
		got, err := c.GetEnvironmentSettings(t.Context(), testSettingsEnv)
		require.NoError(t, err)
		assert.Nil(t, got)
	})
}

func TestSetEnvironmentRotationServicePrincipal(t *testing.T) {
	for name, tc := range map[string]struct {
		sp   *ServicePrincipalRequest
		want string
	}{
		"selects a service principal by login": {
			sp:   &ServicePrincipalRequest{UserID: new(testSPLogin)},
			want: `{"secretRotation":{"servicePrincipal":{"userId":"` + testSPLogin + `"}}}`,
		},
		"selects a team": {
			sp:   &ServicePrincipalRequest{TeamName: new("platform")},
			want: `{"secretRotation":{"servicePrincipal":{"teamName":"platform"}}}`,
		},
		// The service tells null (clear the selection) from absent (leave it).
		"nil clears the selection with an explicit null": {
			want: `{"secretRotation":{"servicePrincipal":null}}`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			c := startTestServerMulti(t, func(r *http.Request) (int, any) {
				assert.Equal(t, http.MethodPatch, r.Method)
				assert.Equal(t, testEnvSettingsPath, r.URL.Path)
				body, err := io.ReadAll(r.Body)
				require.NoError(t, err)
				assert.JSONEq(t, tc.want, string(body))
				return http.StatusOK, EnvironmentSettings{}
			})
			require.NoError(t, c.SetEnvironmentRotationServicePrincipal(t.Context(), testSettingsEnv, tc.sp))
		})
	}

	t.Run("surfaces the service's error", func(t *testing.T) {
		msg := "the service principal lacks environment:rotate on the environment"
		c := startTestServer(t, testServerConfig{
			ExpectedReqMethod: http.MethodPatch,
			ExpectedReqPath:   testEnvSettingsPath,
			ResponseCode:      http.StatusBadRequest,
			ResponseBody:      ErrorResponse{StatusCode: http.StatusBadRequest, Message: msg},
		})
		err := c.SetEnvironmentRotationServicePrincipal(t.Context(), testSettingsEnv, nil)
		assert.ErrorContains(t, err, msg)
		assert.Equal(t, http.StatusBadRequest, GetErrorStatusCode(err))
	})
}
