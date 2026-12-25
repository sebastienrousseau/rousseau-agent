package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad_HonoursXDGConfigHomeAndDefaultRateLimit(t *testing.T) {
	xdg := t.TempDir()
	dir := filepath.Join(xdg, "rousseau")
	require.NoError(t, os.MkdirAll(dir, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "config.yaml"), []byte("log:\n  level: debug\n"), 0o600))

	t.Setenv("XDG_CONFIG_HOME", xdg)
	cfg, err := Load("")
	require.NoError(t, err)
	assert.Equal(t, "debug", cfg.Log.Level)
	assert.Equal(t, "10r/1m", cfg.RateLimit.Default)
	assert.Equal(t, 3, cfg.Agent.MaxIdenticalToolCalls)
	assert.Equal(t, 4, cfg.Agent.ParallelTools)
}
