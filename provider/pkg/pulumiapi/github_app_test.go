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
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetGitHubAppStatus(t *testing.T) {
	c := startTestServer(t, testServerConfig{
		ExpectedReqMethod: http.MethodGet,
		ExpectedReqPath:   "/api/console/orgs/an-org/integrations/github-app",
		ResponseCode:      http.StatusOK,
		ResponseBody: map[string]any{
			"installed": false,
			"urls":      map[string]any{"installationUrl": "https://github.com/apps/pulumi/installations/new?state=s"},
		},
	})
	status, err := c.GetGitHubAppStatus(t.Context(), "an-org")
	require.NoError(t, err)
	assert.False(t, status.Installed)
	assert.Equal(t, "https://github.com/apps/pulumi/installations/new?state=s", status.URLs.InstallationURL)
}

func TestListGitHubIntegrations(t *testing.T) {
	c := startTestServer(t, testServerConfig{
		ExpectedReqMethod: http.MethodGet,
		ExpectedReqPath:   "/api/console/orgs/an-org/integrations/github",
		ResponseCode:      http.StatusOK,
		ResponseBody: map[string]any{"integrations": []map[string]any{
			{"id": "int-1", "installationID": 42, "accountName": "acme", "isOrganization": true},
		}},
	})
	integrations, err := c.ListGitHubIntegrations(t.Context(), "an-org")
	require.NoError(t, err)
	assert.Equal(t, []GitHubIntegration{
		{ID: "int-1", InstallationID: 42, AccountName: "acme", IsOrganization: true},
	}, integrations)
}

func TestGetGitHubIntegrationNotFound(t *testing.T) {
	c := startTestServer(t, testServerConfig{
		ExpectedReqMethod: http.MethodGet,
		ExpectedReqPath:   "/api/console/orgs/an-org/integrations/github/int-1",
		ResponseCode:      http.StatusNotFound,
		ResponseBody:      ErrorResponse{StatusCode: http.StatusNotFound, Message: notFoundError},
	})
	integration, err := c.GetGitHubIntegration(t.Context(), "an-org", "int-1")
	require.NoError(t, err)
	assert.Nil(t, integration)
}

func TestDeleteGitHubIntegration(t *testing.T) {
	c := startTestServer(t, testServerConfig{
		ExpectedReqMethod: http.MethodDelete,
		ExpectedReqPath:   "/api/console/orgs/an-org/integrations/github/int-1",
		ResponseCode:      http.StatusNoContent,
	})
	assert.NoError(t, c.DeleteGitHubIntegration(t.Context(), "an-org", "int-1"))
}
