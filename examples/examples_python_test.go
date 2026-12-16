//go:build python || all
// +build python all

package examples

import (
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/pulumi/providertest/pulumitest"
)

func TestPythonSmokeExample(t *testing.T) {
	runSmokeTestAfterInstall(t, "py", installLocalPythonSDK)
}

func TestPythonAPISmokeExample(t *testing.T) {
	runAPISmokeTestAfterInstall(t, "py", installLocalPythonSDK)
}

// installLocalPythonSDK installs the local SDK into the virtualenv that
// `pulumi install` created. opttest.PythonLink would install it into the system
// interpreter instead (https://github.com/pulumi/providertest/issues/184).
func installLocalPythonSDK(t *testing.T, test *pulumitest.PulumiTest) {
	sdk := filepath.Join(getCwd(t), "..", "sdk", "python", "bin")
	python := filepath.Join(test.WorkingDir(), "venv", "bin", "python")
	cmd := exec.Command(python, "-m", "pip", "install", "-e", sdk)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("installing %s into the program's virtualenv: %v\n%s", sdk, err, out)
	}
}
