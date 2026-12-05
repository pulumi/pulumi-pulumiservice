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

package functions

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pulumi/pulumi-cloud-sdk/go/apitype"

	"github.com/pulumi/pulumi-pulumiservice/provider/pkg/rbacscopes"
)

func allScopeValues() map[string][]string {
	values := map[string][]string{}
	for _, v := range RbacOrganizationScope("").Values() {
		values["RbacOrganizationScope"] = append(values["RbacOrganizationScope"], string(v.Value))
	}
	for _, v := range RbacStackScope("").Values() {
		values["RbacStackScope"] = append(values["RbacStackScope"], string(v.Value))
	}
	for _, v := range RbacEnvironmentScope("").Values() {
		values["RbacEnvironmentScope"] = append(values["RbacEnvironmentScope"], string(v.Value))
	}
	for _, v := range RbacAccountScope("").Values() {
		values["RbacAccountScope"] = append(values["RbacAccountScope"], string(v.Value))
	}
	return values
}

// TestRbacScopesAreValidInCloudSDK guards the provider-owned scope enums: the
// helpers validate scopes against the Pulumi Cloud SDK, so an enum value the
// SDK doesn't know would be offered to users and then rejected.
// On failure, bump github.com/pulumi/pulumi-cloud-sdk/go.
func TestRbacScopesAreValidInCloudSDK(t *testing.T) {
	t.Parallel()
	for enum, values := range allScopeValues() {
		assert.NotEmpty(t, values, enum)
		for _, v := range values {
			assert.Truef(t, apitype.RbacPermission(v).IsValid(),
				"%s %q is not a valid scope in the Pulumi Cloud SDK", enum, v)
		}
	}
}

func TestRbacScopeEnumsMatchScopesYAML(t *testing.T) {
	t.Parallel()
	categories, err := rbacscopes.Load()
	require.NoError(t, err)
	enumTypes := map[rbacscopes.EntityType]string{
		rbacscopes.EntityTypeGlobal:          "RbacOrganizationScope",
		rbacscopes.EntityTypeStack:           "RbacStackScope",
		rbacscopes.EntityTypeEnvironment:     "RbacEnvironmentScope",
		rbacscopes.EntityTypeInsightsAccount: "RbacAccountScope",
	}
	want := map[string][]string{}
	for p, s := range categories.Scopes {
		for _, et := range s.EntityTypes {
			want[enumTypes[et]] = append(want[enumTypes[et]], string(p))
		}
	}
	got := allScopeValues()
	for enum := range enumTypes {
		assert.ElementsMatchf(t, want[enumTypes[enum]], got[enumTypes[enum]],
			"%s doesn't match provider/pkg/rbacscopes/scopes.yaml; run scripts/gen-rbac-scopes.sh",
			enumTypes[enum])
	}
}
