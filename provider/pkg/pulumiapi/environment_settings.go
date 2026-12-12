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
	"fmt"
	"net/http"
	"path"

	"github.com/pulumi/pulumi-cloud-sdk/go/apitype"
	"github.com/pulumi/pulumi-cloud-sdk/go/apitype/jsonvalue"
)

// EnvironmentSettingsClient reads and changes an ESC environment's settings.
type EnvironmentSettingsClient interface {
	GetEnvironmentSettings(ctx context.Context, env EnvironmentIdentifier) (*EnvironmentSettings, error)
	SetEnvironmentRotationServicePrincipal(
		ctx context.Context, env EnvironmentIdentifier, sp *ServicePrincipalRequest,
	) error
}

type EnvironmentSettings = apitype.EnvironmentSettings

// ServicePrincipalRequest selects a user-defined service principal, by its ID
// or login, or a team.
type ServicePrincipalRequest = apitype.ServicePrincipalRequest

func environmentSettingsPath(env EnvironmentIdentifier) string {
	return path.Join("esc", "environments", env.OrgName, env.ProjectName, env.EnvName, "settings")
}

// GetEnvironmentSettings returns env's settings, or nil when the environment
// doesn't exist.
func (c *Client) GetEnvironmentSettings(
	ctx context.Context, env EnvironmentIdentifier,
) (*EnvironmentSettings, error) {
	var settings EnvironmentSettings
	if err := c.do(ctx, http.MethodGet, environmentSettingsPath(env), nil, &settings); err != nil {
		if GetErrorStatusCode(err) == http.StatusNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get settings of environment %s/%s/%s: %w",
			env.OrgName, env.ProjectName, env.EnvName, err)
	}
	return &settings, nil
}

// SetEnvironmentRotationServicePrincipal selects the service principal env's
// secret rotations run as. A nil sp clears the selection. It leaves the
// environment's other settings unchanged.
func (c *Client) SetEnvironmentRotationServicePrincipal(
	ctx context.Context, env EnvironmentIdentifier, sp *ServicePrincipalRequest,
) error {
	selection := jsonvalue.Null[ServicePrincipalRequest]()
	if sp != nil {
		selection = jsonvalue.NotNull(*sp)
	}
	req := apitype.PatchEnvironmentSettingsRequest{
		SecretRotation: &apitype.PatchEnvironmentSecretRotationSettingsRequest{ServicePrincipal: selection},
	}
	if err := c.do(ctx, http.MethodPatch, environmentSettingsPath(env), req, nil); err != nil {
		return fmt.Errorf("failed to set the rotation service principal of environment %s/%s/%s: %w",
			env.OrgName, env.ProjectName, env.EnvName, err)
	}
	return nil
}
