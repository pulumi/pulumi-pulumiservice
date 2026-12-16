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
	"testing"

	"github.com/blang/semver"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	p "github.com/pulumi/pulumi-go-provider"
	"github.com/pulumi/pulumi-go-provider/infer"
	"github.com/pulumi/pulumi-go-provider/integration"
	"github.com/pulumi/pulumi/sdk/v3/go/common/resource"
	"github.com/pulumi/pulumi/sdk/v3/go/property"

	"github.com/pulumi/pulumi-pulumiservice/provider/pkg/config"
	"github.com/pulumi/pulumi-pulumiservice/provider/pkg/pulumiapi"
)

const (
	gcThumbprints = "thumbprints"
	gcPolicies    = "policies"
	gcIssuerURL   = "url"
)

var oidcIssuerURN = resource.NewURN("test", "proj", "", "pulumiservice:index:OidcIssuer", "issuer")

// These tests go through infer's encoding of state, which direct calls to the resource methods skip.
func newOidcIssuerServer(t *testing.T, client *oidcIssuerClientMock) integration.Server {
	t.Helper()
	prov, err := infer.NewProviderBuilder().
		WithResources(infer.Resource(&OidcIssuer{})).
		Build()
	require.NoError(t, err)
	server, err := integration.NewServer(config.WithMockClient(t.Context(), client),
		"pulumiservice", semver.MustParse("0.0.0"), integration.WithProvider(prov))
	require.NoError(t, err)
	return server
}

// oidcIssuerProps returns the issuer's inputs without thumbprints or policies, like a program that omits them.
func oidcIssuerProps() property.Map {
	return property.NewMap(map[string]property.Value{
		gcOrganization: property.New(gcMyOrg),
		gcName:         property.New(testOidcIssuerName),
		gcIssuerURL:    property.New(testOidcIssuerURL),
	})
}

func TestOidcIssuerServerPartialCreateCanBeDeleted(t *testing.T) {
	mock := newOidcIssuerClientMock(t)
	mock.register = registerWithoutThumbprints
	mock.get = func(context.Context, string, string) (*pulumiapi.OidcIssuerRegistrationResponse, error) {
		return nil, errOidcTestAPI
	}
	server := newOidcIssuerServer(t, mock)

	created, err := server.Create(p.CreateRequest{Urn: oidcIssuerURN, Properties: oidcIssuerProps()})
	require.Error(t, err)
	_, ok := created.Properties.GetOk(gcThumbprints)
	assert.True(t, ok, "partial state must keep thumbprints")
	_, ok = created.Properties.GetOk(gcPolicies)
	assert.True(t, ok, "partial state must keep policies")

	_, err = server.Update(p.UpdateRequest{
		ID: created.ID, Urn: oidcIssuerURN, State: created.Properties, Inputs: oidcIssuerProps(), DryRun: true,
	})
	require.NoError(t, err, "the partial state must decode on the next update")
	require.NoError(t, server.Delete(p.DeleteRequest{ID: created.ID, Urn: oidcIssuerURN, Properties: created.Properties}))
	assert.Equal(t, []string{testOidcIssuerID}, mock.deleted)
}

func TestOidcIssuerServerMigratesStateWithoutThumbprintsOrPolicies(t *testing.T) {
	mock := newOidcIssuerClientMock(t)
	mock.update = func(
		_ context.Context, _, issuerID string, req pulumiapi.OidcIssuerUpdateRequest,
	) (*pulumiapi.OidcIssuerRegistrationResponse, error) {
		return &pulumiapi.OidcIssuerRegistrationResponse{ID: issuerID, Name: *req.Name, URL: testOidcIssuerURL}, nil
	}
	server := newOidcIssuerServer(t, mock)
	id := oidcIssuerID(gcMyOrg, testOidcIssuerID)

	updated, err := server.Update(p.UpdateRequest{
		ID: id, Urn: oidcIssuerURN, State: oidcIssuerProps(), Inputs: oidcIssuerProps(),
	})
	require.NoError(t, err)
	assert.Equal(t, property.New([]property.Value{property.New(testThumbprint)}), updated.Properties.Get(gcThumbprints))
	require.NoError(t, server.Delete(p.DeleteRequest{ID: id, Urn: oidcIssuerURN, Properties: oidcIssuerProps()}))
}

// infer reports outputs as unknown in a preview that changes an input; before, they were missing altogether.
func TestOidcIssuerServerUpdatePreviewKeepsStoredOutputs(t *testing.T) {
	server := newOidcIssuerServer(t, newOidcIssuerClientMock(t))
	thumbprints := property.New([]property.Value{property.New(testThumbprint)})
	policies := property.New([]property.Value{property.New(map[string]property.Value{
		"decision":  property.New("deny"),
		"tokenType": property.New("personal"),
		"rules":     property.New(map[string]property.Value{}),
	})})
	state := oidcIssuerProps().Set(gcThumbprints, thumbprints).Set(gcPolicies, policies)
	inputs := oidcIssuerProps().Set("maxExpirationSeconds", property.New(7200.0))

	preview, err := server.Update(p.UpdateRequest{
		ID: oidcIssuerID(gcMyOrg, testOidcIssuerID), Urn: oidcIssuerURN, State: state, Inputs: inputs, DryRun: true,
	})
	require.NoError(t, err)
	for _, key := range []string{gcThumbprints, gcPolicies} {
		v, ok := preview.Properties.GetOk(key)
		assert.True(t, ok, "%s must stay in the preview outputs", key)
		assert.False(t, v.IsNull(), "%s must not be null in the preview outputs", key)
	}
}
