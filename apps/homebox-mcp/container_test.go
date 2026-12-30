package homeboxmcp

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/moby/moby/api/types/container"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	tcexec "github.com/testcontainers/testcontainers-go/exec"
)

const server = "/app/.venv/bin/homebox-mcp"

// requiredTools are the tools clients rely on: upstream can rename or drop one without an error.
var requiredTools = []string{
	"search_items", "get_item", "list_locations", "location_contents", "list_tags", "warranties_expiring",
	"inventory_stats", "create_item", "create_location", "move_item", "set_item", "set_identity",
	"set_warranty", "set_fields", "set_tags", "mark_sold", "log_maintenance", "list_maintenance",
}

func testImage() string {
	if image := os.Getenv("TEST_IMAGE"); image != "" {
		return image
	}
	return "homebox-mcp:local"
}

// startIdle keeps the container alive without the server, which exits when stdin closes.
func startIdle(t *testing.T) testcontainers.Container {
	t.Helper()
	c, err := testcontainers.Run(context.Background(), testImage(),
		testcontainers.WithEntrypoint("sleep", "300"),
		testcontainers.WithEnv(map[string]string{
			"HOMEBOX_URL":   "http://homebox.invalid:7745",
			"HOMEBOX_TOKEN": "hb_test",
		}),
		testcontainers.WithHostConfigModifier(func(hc *container.HostConfig) {
			hc.ReadonlyRootfs = true
			hc.CapDrop = []string{"ALL"}
		}),
	)
	testcontainers.CleanupContainer(t, c, testcontainers.StopTimeout(0))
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

func listTools(t *testing.T, c testcontainers.Container) []string {
	t.Helper()
	requests := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"test","version":"0"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
	}, "\n")
	// The sleep keeps stdin open until the server has answered.
	out := run(t, c, "{ echo '"+requests+"'; sleep 10; } | "+server+" 2>/dev/null")

	for _, line := range strings.Split(out, "\n") {
		var response struct {
			ID     int `json:"id"`
			Result struct {
				Tools []struct {
					Name string `json:"name"`
				} `json:"tools"`
			} `json:"result"`
		}
		require.NoError(t, json.Unmarshal([]byte(line), &response), "stdout must carry only JSON-RPC: %s", line)
		if response.ID != 2 {
			continue
		}
		names := make([]string, 0, len(response.Result.Tools))
		for _, tool := range response.Result.Tools {
			names = append(names, tool.Name)
		}
		return names
	}
	require.Fail(t, "no answer to tools/list", out)
	return nil
}

func TestHomeboxMCP(t *testing.T) {
	c := startIdle(t)

	t.Run("runs as uid 65532", func(t *testing.T) {
		require.Equal(t, "65532:65532", run(t, c, `echo "$(id -u):$(id -g)"`))
	})

	t.Run("has the version pinned in pyproject.toml", func(t *testing.T) {
		project, err := os.ReadFile("pyproject.toml")
		require.NoError(t, err)
		got := run(t, c, `/app/.venv/bin/python -c 'from importlib.metadata import version; print(version("homebox-mcp"))'`)
		require.Contains(t, string(project), `"homebox-mcp==`+got+`"`)
	})

	t.Run("offers every required tool", func(t *testing.T) {
		require.Subset(t, listTools(t, c), requiredTools)
	})
}
