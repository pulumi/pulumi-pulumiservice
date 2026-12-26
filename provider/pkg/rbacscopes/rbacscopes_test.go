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

package rbacscopes

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pulumi/pulumi-cloud-sdk/go/apitype"
)

func TestScopesYAMLCoversCloudSDK(t *testing.T) {
	t.Parallel()
	c, err := Load()
	require.NoError(t, err)
	assert.NotEmpty(t, c.Scopes)
}

func TestCheck(t *testing.T) {
	t.Parallel()
	read := apitype.RbacPermissionStackRead
	create := apitype.RbacPermissionStackCreate
	sdk := []apitype.RbacPermission{apitype.RbacPermissionNoPermission, read, create}
	stack := Scope{EntityTypes: []EntityType{EntityTypeStack}}

	tests := []struct {
		name    string
		c       Categories
		wantErr string
	}{
		{
			name: "every scope categorized or excluded",
			c: Categories{
				Scopes:   map[apitype.RbacPermission]Scope{read: stack},
				Excluded: []apitype.RbacPermission{create},
			},
		},
		{
			name:    "scope missing",
			c:       Categories{Scopes: map[apitype.RbacPermission]Scope{read: stack}},
			wantErr: "or under excluded if roles can't grant it: stack:create",
		},
		{
			name: "scope not in the SDK",
			c: Categories{
				Scopes:   map[apitype.RbacPermission]Scope{read: stack, "stack:typo": stack},
				Excluded: []apitype.RbacPermission{create},
			},
			wantErr: `"stack:typo" is not a scope in the Pulumi Cloud SDK`,
		},
		{
			name: "scope both categorized and excluded",
			c: Categories{
				Scopes:   map[apitype.RbacPermission]Scope{read: stack, create: stack},
				Excluded: []apitype.RbacPermission{create},
			},
			wantErr: `"stack:create" is listed more than once`,
		},
		{
			name: "no entity types",
			c: Categories{
				Scopes:   map[apitype.RbacPermission]Scope{read: {}},
				Excluded: []apitype.RbacPermission{create},
			},
			wantErr: `"stack:read" has no entityTypes`,
		},
		{
			name: "unknown entity type",
			c: Categories{
				Scopes:   map[apitype.RbacPermission]Scope{read: {EntityTypes: []EntityType{"project"}}},
				Excluded: []apitype.RbacPermission{create},
			},
			wantErr: `"stack:read" has unknown entity type "project"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := tt.c.check(sdk)
			if tt.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, tt.wantErr)
		})
	}
}
