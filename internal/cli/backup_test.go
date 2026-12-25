package cli

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sebastienrousseau/rousseau-agent/internal/config"
	"github.com/sebastienrousseau/rousseau-agent/internal/model"
	sqlitestore "github.com/sebastienrousseau/rousseau-agent/internal/state/sqlite"
)

func TestBackupAndRestore_RoundTripSQLite(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "sessions.db")
	st, err := sqlitestore.Open(context.Background(), dbPath)
	require.NoError(t, err)
	sess := &model.Session{
		ID:       "s-backup",
		Messages: []model.Message{{Role: model.RoleUser, Content: []model.Content{{Kind: model.ContentText, Text: "hello"}}}},
	}
	require.NoError(t, st.Save(context.Background(), sess))
	require.NoError(t, st.Close())

	backupPath := filepath.Join(dir, "sessions.bak")
	opts := &Options{Config: &config.Config{State: config.StateConfig{Driver: "sqlite", Path: dbPath}}}
	var out bytes.Buffer
	require.NoError(t, runBackup(context.Background(), &out, opts, backupPath))
	assert.Contains(t, out.String(), backupPath)

	restoredPath := filepath.Join(dir, "restored.db")
	restoreOpts := &Options{Config: &config.Config{State: config.StateConfig{Driver: "sqlite", Path: restoredPath}}}
	out.Reset()
	require.NoError(t, runRestore(&out, restoreOpts, backupPath, false))
	assert.Contains(t, out.String(), restoredPath)

	// Refuses overwrite without --force, succeeds with --force.
	assert.Error(t, runRestore(&out, restoreOpts, backupPath, false))
	require.NoError(t, runRestore(&out, restoreOpts, backupPath, true))

	st2, err := sqlitestore.Open(context.Background(), restoredPath)
	require.NoError(t, err)
	defer st2.Close() //nolint:errcheck // test cleanup
	loaded, err := st2.Load(context.Background(), "s-backup")
	require.NoError(t, err)
	require.Len(t, loaded.Messages, 1)
	assert.Equal(t, "hello", loaded.Messages[0].Content[0].Text)
}

func TestBackupAndRestore_PostgresAndErrors(t *testing.T) {
	var out bytes.Buffer
	pgOpts := &Options{Config: &config.Config{State: config.StateConfig{Driver: "postgres", DSN: "postgres://localhost/rousseau"}}}
	require.NoError(t, runBackup(context.Background(), &out, pgOpts, ""))
	assert.Contains(t, out.String(), "pg_dump")
	assert.Error(t, runRestore(&out, pgOpts, "/tmp/x", true))
	assert.Error(t, runBackup(context.Background(), &out, &Options{}, ""))
	assert.Error(t, runRestore(&out, &Options{}, "/tmp/x", true))
}
