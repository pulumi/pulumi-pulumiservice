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
	"context"
	"errors"
	"fmt"
	"net/http"
	"path"
)

type GitHubAppClient interface {
	GetGitHubAppStatus(ctx context.Context, orgName string) (*GitHubAppStatus, error)
	ListGitHubIntegrations(ctx context.Context, orgName string) ([]GitHubIntegration, error)
	// GetGitHubIntegration returns nil when the integration doesn't exist.
	GetGitHubIntegration(ctx context.Context, orgName, integrationID string) (*GitHubIntegration, error)
	DeleteGitHubIntegration(ctx context.Context, orgName, integrationID string) error
}

type GitHubAppStatus struct {
	Installed bool          `json:"installed"`
	URLs      GitHubAppURLs `json:"urls"`
}

type GitHubAppURLs struct {
	// InstallationURL carries a signed state that links the installation to the organization.
	InstallationURL string `json:"installationUrl"`
}

type GitHubIntegration struct {
	ID             string `json:"id"`
	InstallationID int64  `json:"installationID"`
	AccountName    string `json:"accountName"`
	IsOrganization bool   `json:"isOrganization"`
}

type listGitHubIntegrationsResponse struct {
	Integrations []GitHubIntegration `json:"integrations"`
}

func (c *Client) GetGitHubAppStatus(ctx context.Context, orgName string) (*GitHubAppStatus, error) {
	if len(orgName) == 0 {
		return nil, errors.New("empty orgName")
	}
	var res GitHubAppStatus
	apiPath := path.Join("console", "orgs", orgName, "integrations", "github-app")
	if err := c.do(ctx, http.MethodGet, apiPath, nil, &res); err != nil {
		return nil, fmt.Errorf("failed to get GitHub App status: %w", err)
	}
	return &res, nil
}

func (c *Client) ListGitHubIntegrations(ctx context.Context, orgName string) ([]GitHubIntegration, error) {
	if len(orgName) == 0 {
		return nil, errors.New("empty orgName")
	}
	var res listGitHubIntegrationsResponse
	apiPath := path.Join("console", "orgs", orgName, "integrations", "github")
	if err := c.do(ctx, http.MethodGet, apiPath, nil, &res); err != nil {
		return nil, fmt.Errorf("failed to list GitHub integrations: %w", err)
	}
	return res.Integrations, nil
}

func (c *Client) GetGitHubIntegration(
	ctx context.Context, orgName, integrationID string,
) (*GitHubIntegration, error) {
	if len(orgName) == 0 {
		return nil, errors.New("empty orgName")
	}
	if len(integrationID) == 0 {
		return nil, errors.New("empty integrationID")
	}
	var res GitHubIntegration
	apiPath := path.Join("console", "orgs", orgName, "integrations", "github", integrationID)
	if err := c.do(ctx, http.MethodGet, apiPath, nil, &res); err != nil {
		if GetErrorStatusCode(err) == http.StatusNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get GitHub integration: %w", err)
	}
	return &res, nil
}

func (c *Client) DeleteGitHubIntegration(ctx context.Context, orgName, integrationID string) error {
	if len(orgName) == 0 {
		return errors.New("empty orgName")
	}
	if len(integrationID) == 0 {
		return errors.New("empty integrationID")
	}
	apiPath := path.Join("console", "orgs", orgName, "integrations", "github", integrationID)
	return c.deleteIgnoringNotFound(ctx, apiPath, nil, "GitHub integration")
}
