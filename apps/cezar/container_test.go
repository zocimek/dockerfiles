package cezar

import (
	"context"
	"io"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/moby/moby/api/types/container"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	tcexec "github.com/testcontainers/testcontainers-go/exec"
	"github.com/testcontainers/testcontainers-go/wait"
)

const port = "4321/tcp"

func testImage() string {
	if image := os.Getenv("TEST_IMAGE"); image != "" {
		return image
	}
	return "cezar:local"
}

// startCezar runs the image the way the cluster does: read-only root, writable home.
func startCezar(t *testing.T) testcontainers.Container {
	t.Helper()
	c, err := testcontainers.Run(context.Background(), testImage(),
		testcontainers.WithExposedPorts(port),
		testcontainers.WithEnv(map[string]string{
			"CEZ_REMOTE":           "1",
			"CEZ_TELEMETRY":        "0",
			"CEZ_SECRETS_KEYCHAIN": "0",
			"CEZ_UPDATE_CHANNEL":   "development",
		}),
		testcontainers.WithHostConfigModifier(func(hc *container.HostConfig) {
			hc.ReadonlyRootfs = true
			hc.Tmpfs = map[string]string{"/tmp": "", "/home/cezar": "uid=1000,gid=1000"}
		}),
		testcontainers.WithWaitStrategyAndDeadline(2*time.Minute,
			wait.ForHTTP("/api/v1/health").WithPort(port)),
	)
	testcontainers.CleanupContainer(t, c)
	require.NoError(t, err)
	return c
}

func run(t *testing.T, c testcontainers.Container, command string) string {
	t.Helper()
	code, reader, err := c.Exec(context.Background(), []string{"sh", "-c", command}, tcexec.Multiplexed())
	require.NoError(t, err)
	out, err := io.ReadAll(reader)
	require.NoError(t, err)
	require.Equal(t, 0, code, "%s: %s", command, out)
	return strings.TrimSpace(string(out))
}

// wantVersion returns the version the build used: the environment overrides docker-bake.hcl.
func wantVersion(t *testing.T, name string) string {
	t.Helper()
	if version := os.Getenv(name); version != "" {
		return version
	}
	bake, err := os.ReadFile("docker-bake.hcl")
	require.NoError(t, err)
	match := regexp.MustCompile(`variable "` + name + `" \{[^}]*default = "([^"]+)"`).FindSubmatch(bake)
	require.NotNil(t, match, "%s not found in docker-bake.hcl", name)
	return string(match[1])
}

func TestCezar(t *testing.T) {
	c := startCezar(t)

	t.Run("runs as uid 1000", func(t *testing.T) {
		require.Equal(t, "1000:1000", run(t, c, `echo "$(id -u):$(id -g)"`))
	})

	for pkg, variable := range map[string]string{
		"@open-mercato/cezar":       "CEZAR_VERSION",
		"@anthropic-ai/claude-code": "CLAUDE_CODE_VERSION",
		"@openai/codex":             "CODEX_VERSION",
	} {
		t.Run(pkg+" has the requested version", func(t *testing.T) {
			want := wantVersion(t, variable)
			if want == "latest" {
				t.Skipf("%s is not pinned", variable)
			}
			got := run(t, c, `node -p "require('/usr/local/lib/node_modules/`+pkg+`/package.json').version"`)
			require.Equal(t, want, got)
		})
	}

	for _, command := range []string{
		"cezar --help",
		"claude --version",
		"codex --version",
		"node --version",
		"docker --version",
		"docker compose version",
		"mise ls",
		"go version",
		"python3 --version",
		"uv --version",
		"gh --version",
		"kubectl version --client",
		"helm version",
		"flux --version",
		"tofu --version",
		"terraform --version",
		"minijinja-cli --version",
		"psql --version",
		"mysql --version",
		"redis-cli --version",
		"mongosh --version",
		"fd --version",
	} {
		t.Run(command, func(t *testing.T) { run(t, c, command) })
	}
}
