//go:build nodejs || all
// +build nodejs all

package examples

import (
	"testing"

	"github.com/pulumi/providertest/pulumitest/opttest"
)

func TestNodejsSmokeExample(t *testing.T) {
	runSmokeTest(t, "ts", opttest.YarnLink("@pulumi/pulumiservice"))
}

func TestNodejsAPISmokeExample(t *testing.T) {
	runAPISmokeTest(t, "ts", opttest.YarnLink("@pulumi/pulumiservice"))
}

func TestNodejsGitHubAppInstallationExample(t *testing.T) {
	t.Skip("needs a person to install the GitHub App in a browser; run manually against a configured environment")
}
