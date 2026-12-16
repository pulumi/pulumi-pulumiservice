//go:build java || all
// +build java all

package examples

import (
	"testing"

	"github.com/pulumi/providertest/pulumitest/opttest"
)

// The Java program resolves the pulumiservice SDK from the local Maven
// repository, where `make install_java_sdk` publishes it.
func TestJavaSmokeExample(t *testing.T) {
	runSmokeTest(t, "java",
		// `pulumi install` tries to download the provider plugin at the SDK's
		// dev version, which isn't published. `pulumi up` builds the program
		// instead, and uses the in-memory provider.
		opttest.SkipInstall(),
	)
}

// TestJavaAPISmokeExample is disabled because the Java SDK drops map keys that
// start with "__" when it deserializes a value, so the role's details come back
// without __type (https://github.com/pulumi/pulumi-java/issues/2448). Re-enable
// it once that's fixed: https://github.com/pulumi/pulumi-pulumiservice/issues/1583.
//
// func TestJavaAPISmokeExample(t *testing.T) {
// 	runAPISmokeTest(t, "java", opttest.SkipInstall())
// }
