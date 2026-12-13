//go:build !js

package wgpu

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestOneLibsModulePerPlatform: a binary lists only its own platform's libs-*
// module in its build record (#39), and an iOS one still links the frameworks
// that came with the macOS module.
func TestOneLibsModulePerPlatform(t *testing.T) {
	goCmd, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no go command: ", err)
	}
	list := func(t *testing.T, goos, goarch string, args ...string) []string {
		cmd := exec.Command(goCmd, append([]string{"list"}, args...)...)
		cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH="+goarch, "CGO_ENABLED=1")
		var stderr strings.Builder
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		require.NoError(t, err, stderr.String())
		return strings.Fields(string(out))
	}

	const prefix = "github.com/belluikit/webgpu/libs-"
	for _, p := range []struct{ goos, goarch string }{
		{"android", "386"},
		{"android", "amd64"},
		{"android", "arm"},
		{"android", "arm64"},
		{"darwin", "amd64"},
		{"darwin", "arm64"},
		{"ios", "amd64"},
		{"ios", "arm64"},
		{"linux", "amd64"},
		{"linux", "arm64"},
		{"windows", "amd64"},
		{"windows", "arm64"},
	} {
		t.Run(p.goos+"/"+p.goarch, func(t *testing.T) {
			var libs []string
			for _, pkg := range list(t, p.goos, p.goarch, "-deps", ".") {
				if strings.HasPrefix(pkg, prefix) {
					libs = append(libs, strings.TrimPrefix(pkg, prefix))
				}
			}
			assert.Equal(t, []string{p.goos}, libs)

			if p.goos == "darwin" || p.goos == "ios" {
				flags := list(t, p.goos, p.goarch, "-deps", "-f", `{{join .CgoLDFLAGS " "}}`, ".")
				for _, framework := range []string{"Foundation", "Metal", "QuartzCore"} {
					assert.Contains(t, flags, framework)
				}
			}
		})
	}
}
