package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sebastienrousseau/rousseau-agent/internal/config"
	"github.com/sebastienrousseau/rousseau-agent/internal/health"
)

func TestVersionCmd_JSON(t *testing.T) {
	var out bytes.Buffer
	cmd := newVersionCmd()
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--json"})
	require.NoError(t, cmd.Execute())

	var payload map[string]string
	require.NoError(t, json.Unmarshal(out.Bytes(), &payload))
	assert.Contains(t, payload, "version")
	assert.Contains(t, payload, "commit")
	assert.Contains(t, payload, "build_date")
}

func TestStatusCmd_JSON(t *testing.T) {
	var out bytes.Buffer
	opts := &Options{Config: &config.Config{
		State: config.StateConfig{Path: filepath.Join(t.TempDir(), "missing.db")},
	}}
	cmd := newStatusCmd(opts)
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--json"})
	require.NoError(t, cmd.Execute())

	var rep StatusReport
	require.NoError(t, json.Unmarshal(out.Bytes(), &rep))
	assert.Equal(t, 0, rep.Sessions)
}

func TestHealthCmd_JSON(t *testing.T) {
	data := t.TempDir()
	t.Setenv("XDG_DATA_HOME", data)

	var out bytes.Buffer
	cmd := newHealthCmd()
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--json", "whatsapp"})
	err := cmd.ExecuteContext(context.Background())
	require.Error(t, err)
	var unhealthy map[string]any
	require.NoError(t, json.Unmarshal(out.Bytes(), &unhealthy))
	assert.Equal(t, false, unhealthy["healthy"])

	up := true
	p := health.Path(filepath.Join(data, "rousseau"), "whatsapp")
	require.NoError(t, health.Write(p, health.Beat{Transport: "whatsapp", UpdatedAt: time.Now().UTC(), Connected: &up}))

	out.Reset()
	cmd2 := newHealthCmd()
	cmd2.SetOut(&out)
	cmd2.SetArgs([]string{"--json", "whatsapp"})
	require.NoError(t, cmd2.ExecuteContext(context.Background()))
	var healthy map[string]any
	require.NoError(t, json.Unmarshal(out.Bytes(), &healthy))
	assert.Equal(t, true, healthy["healthy"])
	assert.Equal(t, "whatsapp", healthy["transport"])
}

func TestResolveAPIKey_FromFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "key")
	require.NoError(t, os.WriteFile(p, []byte("sk-from-file\n"), 0o600))
	got, err := resolveAPIKey("", p)
	require.NoError(t, err)
	assert.Equal(t, "sk-from-file", got)

	_, err = resolveAPIKey("", filepath.Join(t.TempDir(), "missing"))
	assert.Error(t, err)
}

func TestReliabilityCmd_SyntheticIncludesDecisionCalibration(t *testing.T) {
	var out bytes.Buffer
	cmd := newReliabilityCmd(&Options{})
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--synthetic", "--json"})
	require.NoError(t, cmd.Execute())

	var payload map[string]any
	require.NoError(t, json.Unmarshal(out.Bytes(), &payload))
	decCal, ok := payload["decision_calibration"].(map[string]any)
	require.True(t, ok, "decision_calibration must be emitted in reliability --json")
	assert.Contains(t, decCal, "yesno")
	assert.Contains(t, decCal, "choice")
	assert.Contains(t, decCal, "score")

	out.Reset()
	cmdHuman := newReliabilityCmd(&Options{})
	cmdHuman.SetOut(&out)
	cmdHuman.SetArgs([]string{"--synthetic"})
	require.NoError(t, cmdHuman.Execute())
	assert.Contains(t, out.String(), "Decision calibration by type:")
}
