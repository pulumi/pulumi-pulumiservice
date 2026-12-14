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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	p "github.com/pulumi/pulumi-go-provider"
	"github.com/pulumi/pulumi-go-provider/infer"
)

func TestTeamStackPermissionDiff(t *testing.T) {
	t.Parallel()

	base := TeamStackPermissionInput{
		Organization: gcOrg,
		Project:      gcEnvProj,
		Stack:        "dev",
		Team:         gcTeam,
		Permission:   TeamStackPermissionRead,
	}

	tests := []struct {
		name    string
		change  func(*TeamStackPermissionInput)
		changed []string
	}{
		{name: "no change", change: func(*TeamStackPermissionInput) {}},
		{
			name:    "permission",
			change:  func(i *TeamStackPermissionInput) { i.Permission = TeamStackPermissionEdit },
			changed: []string{permissionProperty},
		},
		{
			name:    gcStack,
			change:  func(i *TeamStackPermissionInput) { i.Stack = "prod" },
			changed: []string{gcStack},
		},
		{
			name:    gcTeam,
			change:  func(i *TeamStackPermissionInput) { i.Team = "other-team" },
			changed: []string{gcTeam},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			inputs := base
			tt.change(&inputs)
			resp, err := (&TeamStackPermission{}).Diff(t.Context(), infer.DiffRequest[
				TeamStackPermissionInput, TeamStackPermissionState,
			]{
				State:  TeamStackPermissionState{TeamStackPermissionInput: base},
				Inputs: inputs,
			})
			require.NoError(t, err)

			assert.Equal(t, len(tt.changed) > 0, resp.HasChanges)
			assert.Len(t, resp.DetailedDiff, len(tt.changed))
			for _, key := range tt.changed {
				assert.Equal(t, p.PropertyDiff{Kind: p.UpdateReplace, InputDiff: true}, resp.DetailedDiff[key],
					"a change to %s should replace the grant", key)
			}
			assert.True(t, resp.DeleteBeforeReplace,
				"the old grant must be deleted before the new one is created, or the delete removes the new grant")
		})
	}
}
