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

// Package rbacscopes holds the provider's categorization of Pulumi Cloud RBAC
// scopes by entity type (scopes.yaml). The public OpenAPI spec, and so the
// Pulumi Cloud SDK, lists every scope but not which entity type each applies
// to, which the provider needs for its per-entity-type scope enums.
package rbacscopes

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	_ "embed" // for the //go:embed scopes.yaml below

	"gopkg.in/yaml.v3"

	"github.com/pulumi/pulumi-cloud-sdk/go/apitype"
)

// EntityType is the kind of entity a scope applies to, named as Pulumi Cloud
// names it in its scope catalog.
type EntityType string

const (
	EntityTypeGlobal          EntityType = "global"
	EntityTypeStack           EntityType = "stack"
	EntityTypeEnvironment     EntityType = "environment"
	EntityTypeInsightsAccount EntityType = "insights-account"
)

// EntityTypes lists every entity type, in the order the enums are documented.
var EntityTypes = []EntityType{
	EntityTypeGlobal, EntityTypeStack, EntityTypeEnvironment, EntityTypeInsightsAccount,
}

// Scope is one scope a role can grant.
type Scope struct {
	EntityTypes []EntityType `yaml:"entityTypes"`
	Description string       `yaml:"description"`
}

// Categories is the parsed scopes.yaml.
type Categories struct {
	Scopes   map[apitype.RbacPermission]Scope `yaml:"scopes"`
	Excluded []apitype.RbacPermission         `yaml:"excluded"`
}

//go:embed scopes.yaml
var scopesYAML []byte

// Load parses scopes.yaml and checks it against the Pulumi Cloud SDK.
func Load() (*Categories, error) {
	var c Categories
	if err := yaml.Unmarshal(scopesYAML, &c); err != nil {
		return nil, fmt.Errorf("parse scopes.yaml: %w", err)
	}
	if err := c.check(apitype.RbacPermission("").AllValues()); err != nil {
		return nil, err
	}
	return &c, nil
}

// check fails unless every scope in sdk is either categorized or excluded,
// and every entry names a scope in sdk.
func (c *Categories) check(sdk []apitype.RbacPermission) error {
	var problems []string
	listed := map[apitype.RbacPermission]bool{}
	for p, s := range c.Scopes {
		listed[p] = true
		if len(s.EntityTypes) == 0 {
			problems = append(problems, fmt.Sprintf("%q has no entityTypes", p))
		}
		for _, t := range s.EntityTypes {
			if !slices.Contains(EntityTypes, t) {
				problems = append(problems, fmt.Sprintf("%q has unknown entity type %q", p, t))
			}
		}
	}
	for _, p := range c.Excluded {
		if listed[p] {
			problems = append(problems, fmt.Sprintf("%q is listed more than once", p))
		}
		listed[p] = true
	}
	var unlisted []string
	for _, p := range sdk {
		if p == apitype.RbacPermissionNoPermission {
			continue
		}
		if !listed[p] {
			unlisted = append(unlisted, string(p))
		}
		delete(listed, p)
	}
	if len(unlisted) > 0 {
		sort.Strings(unlisted)
		problems = append(problems, fmt.Sprintf(
			"the Pulumi Cloud SDK has scopes scopes.yaml doesn't list; add each under scopes "+
				"with its entity types, or under excluded if roles can't grant it: %s",
			strings.Join(unlisted, ", ")))
	}
	for p := range listed {
		problems = append(problems, fmt.Sprintf("%q is not a scope in the Pulumi Cloud SDK", p))
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("scopes.yaml: %s", strings.Join(problems, "; "))
	}
	return nil
}
