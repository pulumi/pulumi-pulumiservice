// Copyright 2026, Pulumi Corporation.

//go:build nodejs || python || go || dotnet || java || all

package examples

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/pulumi/providertest/pulumitest"
	"github.com/pulumi/providertest/pulumitest/opttest"
	"github.com/pulumi/pulumi/sdk/v3/go/auto"
)

// runSmokeTest runs one of the <lang>-smoke programs. Each creates an
// environment from a string asset, an org access token whose value is a secret
// output, and reads the environment back with the getEnvironment invoke: the
// shapes that each language SDK handles in its own code.
func runSmokeTest(t *testing.T, lang string, opts ...opttest.Option) {
	runSmokeTestAfterInstall(t, lang, nil, opts...)
}

// runSmokeTestAfterInstall is runSmokeTest with a hook that runs after the
// program is copied and installed and before `pulumi up`.
func runSmokeTestAfterInstall(
	t *testing.T,
	lang string,
	afterInstall func(t *testing.T, test *pulumitest.PulumiTest),
	opts ...opttest.Option,
) {
	up, digits := runSmokeProgram(t, lang+"-smoke", afterInstall, opts...)

	assert.Equal(t, "test-smoke-"+lang+"-"+digits, up.Outputs["environmentName"].Value,
		"getEnvironment should return the environment the program created")
	assertSecretOutput(t, up, "tokenValue")
}

// runAPISmokeTest runs one of the <lang>-api-smoke programs. Each creates an
// api module Role, whose details input and output are Any-typed, and an agent
// pool from the nested api/agents module, whose token is a secret output. The
// api module's resources are generated from the Pulumi Cloud OpenAPI spec and
// served by a different code path in the provider, so the index smoke programs
// don't cover them.
func runAPISmokeTest(t *testing.T, lang string, opts ...opttest.Option) {
	runAPISmokeTestAfterInstall(t, lang, nil, opts...)
}

// runAPISmokeTestAfterInstall is runAPISmokeTest with a hook that runs after
// the program is copied and installed and before `pulumi up`.
func runAPISmokeTestAfterInstall(
	t *testing.T,
	lang string,
	afterInstall func(t *testing.T, test *pulumitest.PulumiTest),
	opts ...opttest.Option,
) {
	up, digits := runSmokeProgram(t, lang+"-api-smoke", afterInstall, opts...)

	assert.Equal(t, "test-api-smoke-"+lang+"-"+digits, up.Outputs["roleName"].Value)
	details, ok := up.Outputs["roleDetails"].Value.(map[string]any)
	// The Java SDK drops map keys that start with "__" when it deserializes a
	// value, so __type never reaches the Java program's outputs
	// (https://github.com/pulumi/pulumi-java/issues/2448). Remove this
	// exception once that's fixed: https://github.com/pulumi/pulumi-pulumiservice/issues/1583.
	if assert.Truef(t, ok, "roleDetails should be an object, got %#v", up.Outputs["roleDetails"].Value) && lang != "java" {
		assert.Equal(t, "PermissionDescriptorAllow", details["__type"])
	}
	assertSecretOutput(t, up, "poolTokenValue")
}

// runSmokeProgram runs the program in dir through up, preview, refresh and
// destroy, and returns the result of `up` and the random digits that the
// program puts in its resource names.
func runSmokeProgram(
	t *testing.T,
	dir string,
	afterInstall func(t *testing.T, test *pulumitest.PulumiTest),
	opts ...opttest.Option,
) (auto.UpResult, string) {
	digits := generateRandomFiveDigits()
	test := newExampleTest(t, dir, opts...)
	setConfig(t, test, map[string]string{"organizationName": getOrgName(), "digits": digits})
	if afterInstall != nil {
		afterInstall(t, test)
	}
	return runPulumiTest(t, test), digits
}

func assertSecretOutput(t *testing.T, up auto.UpResult, name string) {
	t.Helper()
	output := up.Outputs[name]
	assert.Truef(t, output.Secret, "%s should be a secret output", name)
	assert.NotEmptyf(t, output.Value, "%s should not be empty", name)
}
