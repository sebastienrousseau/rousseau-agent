package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sebastienrousseau/rousseau-agent/internal/config"
)

func TestDoctorSecurity_ShippedQuadletPasses(t *testing.T) {
	opts := &Options{Config: &config.Config{}, Logger: silentLogger()}
	cmd := newDoctorCmd(opts)
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--security", "--quadlet", "../../docker/rousseau-agent.container", "--json"})
	require.NoError(t, cmd.Execute())
	assert.Contains(t, out.String(), `"status": "ok"`)
}

func TestDoctorSecurity_FailsOnHostNetworkAndWritableClaude(t *testing.T) {
	q := filepath.Join(t.TempDir(), "bad.container")
	require.NoError(t, os.WriteFile(q, []byte("[Container]\nNetwork=host\nVolume=%h/.claude:/root/.claude:rw\n"), 0o600))
	opts := &Options{Config: &config.Config{}, Logger: silentLogger()}
	opts.Config.ClaudeCLI.Bare = true
	opts.Config.RateLimit.Default = "off"
	cmd := newDoctorCmd(opts)
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--security", "--quadlet", q})
	err := cmd.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "security.quadlet.network")
	assert.Contains(t, err.Error(), "security.quadlet.claude_mount")
	assert.Contains(t, err.Error(), "security.policy_bridge")
}
