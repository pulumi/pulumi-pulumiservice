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

// Command gen-rbac-scopes generates the provider's per-entity-type scope enums
// from the Pulumi Cloud SDK's scopes (apitype.RbacPermission), categorized by
// provider/pkg/rbacscopes/scopes.yaml. Run it through scripts/gen-rbac-scopes.sh.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"go/format"
	"os"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/pulumi/pulumi-cloud-sdk/go/apitype"

	"github.com/pulumi/pulumi-pulumiservice/provider/pkg/rbacscopes"
)

// enumTypes maps each entity type to the Go enum type generated for it.
var enumTypes = map[rbacscopes.EntityType]string{
	rbacscopes.EntityTypeGlobal:          "RbacOrganizationScope",
	rbacscopes.EntityTypeStack:           "RbacStackScope",
	rbacscopes.EntityTypeEnvironment:     "RbacEnvironmentScope",
	rbacscopes.EntityTypeInsightsAccount: "RbacAccountScope",
}

// scope is one enum member.
type scope struct {
	Value       string
	Name        string
	Description string
}

func main() {
	spec := flag.String("spec", "spec.json", "Pulumi Cloud OpenAPI spec, for scope descriptions")
	out := flag.String("out", "zz_generated_rbac_scopes.go", "Go file to write")
	allowRemovals := flag.Bool("allow-removals", false,
		"Allow dropping values the current enums have. Removing an enum member breaks SDK users.")
	flag.Parse()

	categories, err := rbacscopes.Load()
	if err != nil {
		fail("%v", err)
	}
	descriptions, err := specDescriptions(*spec)
	if err != nil {
		fail("%v", err)
	}
	enums, err := scopeEnums(categories, descriptions)
	if err != nil {
		fail("%v", err)
	}
	generate(*out, enums, *allowRemovals)
}

// generate writes the enums to out, failing if that would drop a value the
// previously generated file has.
func generate(out string, enums map[string][]scope, allowRemovals bool) {
	if removed := removedValues(out, enums); len(removed) > 0 && !allowRemovals {
		fail("these values are in the current enums but no longer generated: %s. Removing an enum member "+
			"is a breaking change for SDK users; rerun with -allow-removals if that is intended",
			strings.Join(removed, ", "))
	}
	src, err := render(enums)
	if err != nil {
		fail("%v", err)
	}
	if err := os.WriteFile(out, src, 0o600); err != nil {
		fail("write %s: %v", out, err)
	}
	for _, typ := range sortedKeys(enums) {
		fmt.Fprintf(os.Stderr, "gen-rbac-scopes: %s: %d values\n", typ, len(enums[typ]))
	}
}

// specDescriptions returns the description the OpenAPI spec gives each
// RbacPermission value, from the per-value comments in its
// x-pulumi-model-property extension. Values without one are omitted.
func specDescriptions(path string) (map[apitype.RbacPermission]string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read spec: %w", err)
	}
	var spec any
	if err := json.Unmarshal(raw, &spec); err != nil {
		return nil, fmt.Errorf("parse spec: %w", err)
	}
	type enumProperty struct {
		Enum      []string `json:"enum"`
		Extension struct {
			EnumTypeName      string   `json:"enumTypeName"`
			EnumFieldComments []string `json:"enumFieldComments"`
		} `json:"x-pulumi-model-property"`
	}
	var found *enumProperty
	var walk func(v any)
	walk = func(v any) {
		switch v := v.(type) {
		case map[string]any:
			if ext, ok := v["x-pulumi-model-property"].(map[string]any); ok &&
				ext["enumTypeName"] == "RbacPermission" && found == nil {
				b, _ := json.Marshal(v)
				var p enumProperty
				if json.Unmarshal(b, &p) == nil {
					found = &p
				}
			}
			for _, child := range v {
				walk(child)
			}
		case []any:
			for _, child := range v {
				walk(child)
			}
		}
	}
	walk(spec)
	if found == nil {
		return nil, fmt.Errorf("spec has no RbacPermission enum with an x-pulumi-model-property extension")
	}
	if len(found.Enum) != len(found.Extension.EnumFieldComments) {
		return nil, fmt.Errorf("spec's RbacPermission enum has %d values but %d comments",
			len(found.Enum), len(found.Extension.EnumFieldComments))
	}
	descriptions := map[apitype.RbacPermission]string{}
	for i, v := range found.Enum {
		if c := strings.TrimSpace(found.Extension.EnumFieldComments[i]); c != "" {
			descriptions[apitype.RbacPermission(v)] = c
		}
	}
	return descriptions, nil
}

// scopeEnums builds one sorted list of members per enum type. A scope gets a
// member in each enum for the entity types it applies to, described by
// scopes.yaml when it has a description and by the spec otherwise.
func scopeEnums(
	categories *rbacscopes.Categories,
	specDescriptions map[apitype.RbacPermission]string,
) (map[string][]scope, error) {
	enums := map[string][]scope{}
	names := map[string]string{}
	for p, s := range categories.Scopes {
		description := s.Description
		if description == "" {
			description = specDescriptions[p]
		}
		if description == "" {
			return nil, fmt.Errorf("%q has no description in the spec or in scopes.yaml", p)
		}
		name := pascal(string(p))
		if other, ok := names[name]; ok {
			return nil, fmt.Errorf("scopes %q and %q both map to the name %q", other, p, name)
		}
		names[name] = string(p)
		for _, t := range s.EntityTypes {
			typ := enumTypes[t]
			enums[typ] = append(enums[typ], scope{Value: string(p), Name: name, Description: description})
		}
	}
	for t, typ := range enumTypes {
		if len(enums[typ]) == 0 {
			return nil, fmt.Errorf("no scopes apply to entity type %q", t)
		}
		sort.Slice(enums[typ], func(i, j int) bool { return enums[typ][i].Value < enums[typ][j].Value })
	}
	return enums, nil
}

// generatedConst matches an enum constant in a previously generated file,
// e.g. `RbacStackScopeStackRead RbacStackScope = "stack:read"`.
var generatedConst = regexp.MustCompile(`(?m)^\s*\w+\s+(\w+)\s+=\s+"([^"]+)"$`)

// removedValues lists the values, as "Enum value", that the previously
// generated file at path has but enums doesn't.
func removedValues(path string, enums map[string][]scope) []string {
	prev, err := os.ReadFile(path)
	if err != nil {
		return nil // first generation
	}
	current := map[string]bool{}
	for typ, scopes := range enums {
		for _, s := range scopes {
			current[typ+" "+s.Value] = true
		}
	}
	var removed []string
	for _, m := range generatedConst.FindAllStringSubmatch(string(prev), -1) {
		if key := m[1] + " " + m[2]; !current[key] {
			removed = append(removed, fmt.Sprintf("%s %q", m[1], m[2]))
		}
	}
	sort.Strings(removed)
	return removed
}

// pascal turns a scope value such as "stack_deployment:create" into
// "StackDeploymentCreate".
func pascal(s string) string {
	var b strings.Builder
	upper := true
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			upper = true
			continue
		}
		if upper {
			r = unicode.ToUpper(r)
			upper = false
		}
		b.WriteRune(r)
	}
	return b.String()
}

func render(enums map[string][]scope) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString(`// Code generated by provider/tools/gen-rbac-scopes; DO NOT EDIT.
// Regenerate with scripts/gen-rbac-scopes.sh.

package functions

import "github.com/pulumi/pulumi-go-provider/infer"
`)
	for _, typ := range sortedKeys(enums) {
		lower := strings.ToLower(typ[:1]) + typ[1:]
		b.WriteString("\nconst (\n")
		for _, s := range enums[typ] {
			fmt.Fprintf(&b, "\t%s%s %s = %q\n", typ, s.Name, typ, s.Value)
		}
		fmt.Fprintf(&b, ")\n\nvar %sValues = []infer.EnumValue[%s]{\n", lower, typ)
		for _, s := range enums[typ] {
			fmt.Fprintf(&b, "\t{Name: %q, Value: %s%s, Description: %q},\n", s.Name, typ, s.Name, s.Description)
		}
		b.WriteString("}\n")
	}
	return format.Source(b.Bytes())
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func fail(f string, args ...any) {
	fmt.Fprintf(os.Stderr, "gen-rbac-scopes: "+f+"\n", args...)
	os.Exit(1)
}
