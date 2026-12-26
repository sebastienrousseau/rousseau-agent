//go:build !no_postgres

// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: Apache-2.0 OR MIT

package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sebastienrousseau/rousseau-agent/internal/auth/scim"
	"github.com/sebastienrousseau/rousseau-agent/internal/model"
)

func TestSQLMock_SCIMStore(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("boom")
	dup := &pgconn.PgError{Code: "23505"}
	st, mock := newMockStore(t)

	mock.ExpectExec("CREATE TABLE IF NOT EXISTS scim_users").WillReturnError(boom)
	_, err := NewSCIMStore(ctx, st)
	require.Error(t, err)
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS scim_users").WillReturnResult(sqlmock.NewResult(0, 0))
	sc, err := NewSCIMStore(ctx, st)
	require.NoError(t, err)

	// CreateUser: happy, unique conflict, generic err.
	mock.ExpectExec("INSERT INTO scim_users").WillReturnResult(sqlmock.NewResult(0, 1))
	u, err := sc.CreateUser(ctx, scim.User{UserName: "alice", ExternalID: "ext1"})
	require.NoError(t, err)
	assert.NotEmpty(t, u.ID)

	mock.ExpectExec("INSERT INTO scim_users").WillReturnError(dup)
	_, err = sc.CreateUser(ctx, scim.User{UserName: "alice"})
	require.ErrorIs(t, err, scim.ErrConflict)

	mock.ExpectExec("INSERT INTO scim_users").WillReturnError(boom)
	_, err = sc.CreateUser(ctx, scim.User{UserName: "alice"})
	require.Error(t, err)

	// GetUser: not found, error, bad JSON, happy.
	mock.ExpectQuery("SELECT body FROM scim_users").WillReturnError(sql.ErrNoRows)
	_, err = sc.GetUser(ctx, "u1")
	require.ErrorIs(t, err, scim.ErrNotFound)
	mock.ExpectQuery("SELECT body FROM scim_users").WillReturnError(boom)
	_, err = sc.GetUser(ctx, "u1")
	require.Error(t, err)
	mock.ExpectQuery("SELECT body FROM scim_users").WillReturnRows(sqlmock.NewRows([]string{"b"}).AddRow([]byte("{bad")))
	_, err = sc.GetUser(ctx, "u1")
	require.Error(t, err)
	mock.ExpectQuery("SELECT body FROM scim_users").WillReturnRows(sqlmock.NewRows([]string{"b"}).AddRow([]byte(`{"id":"u1","userName":"alice"}`)))
	gotU, err := sc.GetUser(ctx, "u1")
	require.NoError(t, err)
	assert.Equal(t, "alice", gotU.UserName)

	// ListUsers: count err, list err, scan err, bad json, rows err, happy with filter + pagination.
	mock.ExpectQuery("SELECT COUNT").WillReturnError(boom)
	_, _, err = sc.ListUsers(ctx, "alice", 0, 5)
	require.Error(t, err)

	mock.ExpectQuery("SELECT COUNT").WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(1))
	mock.ExpectQuery("SELECT body FROM scim_users").WillReturnError(boom)
	_, _, err = sc.ListUsers(ctx, "", 1, 5)
	require.Error(t, err)

	mock.ExpectQuery("SELECT COUNT").WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(1))
	mock.ExpectQuery("SELECT body FROM scim_users").WillReturnRows(sqlmock.NewRows([]string{"b"}).AddRow(nil))
	_, _, err = sc.ListUsers(ctx, "", 1, 5)
	require.Error(t, err)

	mock.ExpectQuery("SELECT COUNT").WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(1))
	mock.ExpectQuery("SELECT body FROM scim_users").WillReturnRows(sqlmock.NewRows([]string{"b"}).AddRow([]byte("{bad")))
	_, _, err = sc.ListUsers(ctx, "", 1, 5)
	require.Error(t, err)

	mock.ExpectQuery("SELECT COUNT").WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(1))
	mock.ExpectQuery("SELECT body FROM scim_users").WillReturnRows(sqlmock.NewRows([]string{"b"}).AddRow([]byte(`{"id":"u1"}`)).RowError(0, boom))
	_, _, err = sc.ListUsers(ctx, "", 1, 5)
	require.Error(t, err)

	mock.ExpectQuery("SELECT COUNT").WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(1))
	mock.ExpectQuery("SELECT body FROM scim_users").WillReturnRows(sqlmock.NewRows([]string{"b"}).AddRow([]byte(`{"id":"u1","userName":"alice"}`)))
	users, total, err := sc.ListUsers(ctx, "alice", 0, 5)
	require.NoError(t, err)
	assert.Equal(t, 1, total)
	require.Len(t, users, 1)

	// ReplaceUser + DeleteUser.
	mock.ExpectQuery("SELECT body FROM scim_users").WillReturnError(sql.ErrNoRows)
	_, err = sc.ReplaceUser(ctx, "u1", scim.User{})
	require.ErrorIs(t, err, scim.ErrNotFound)

	mock.ExpectQuery("SELECT body FROM scim_users").WillReturnRows(sqlmock.NewRows([]string{"b"}).AddRow([]byte(`{"id":"u1"}`)))
	mock.ExpectExec("UPDATE scim_users").WillReturnError(dup)
	_, err = sc.ReplaceUser(ctx, "u1", scim.User{UserName: "dup"})
	require.ErrorIs(t, err, scim.ErrConflict)

	mock.ExpectQuery("SELECT body FROM scim_users").WillReturnRows(sqlmock.NewRows([]string{"b"}).AddRow([]byte(`{"id":"u1"}`)))
	mock.ExpectExec("UPDATE scim_users").WillReturnError(boom)
	_, err = sc.ReplaceUser(ctx, "u1", scim.User{UserName: "a"})
	require.Error(t, err)

	mock.ExpectQuery("SELECT body FROM scim_users").WillReturnRows(sqlmock.NewRows([]string{"b"}).AddRow([]byte(`{"id":"u1"}`)))
	mock.ExpectExec("UPDATE scim_users").WillReturnResult(sqlmock.NewResult(0, 1))
	_, err = sc.ReplaceUser(ctx, "u1", scim.User{UserName: "alice2"})
	require.NoError(t, err)

	mock.ExpectExec("DELETE FROM scim_users").WillReturnError(boom)
	require.Error(t, sc.DeleteUser(ctx, "u1"))
	mock.ExpectExec("DELETE FROM scim_users").WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, sc.DeleteUser(ctx, "u1"))

	// CreateGroup: begin err, dup err, generic err, clear members err, insert member err, commit err, happy with empty ref.
	mock.ExpectBegin().WillReturnError(boom)
	_, err = sc.CreateGroup(ctx, scim.Group{DisplayName: "ops"})
	require.Error(t, err)

	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO scim_groups").WillReturnError(dup)
	mock.ExpectRollback()
	_, err = sc.CreateGroup(ctx, scim.Group{DisplayName: "ops"})
	require.ErrorIs(t, err, scim.ErrConflict)

	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO scim_groups").WillReturnError(boom)
	mock.ExpectRollback()
	_, err = sc.CreateGroup(ctx, scim.Group{DisplayName: "ops"})
	require.Error(t, err)

	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO scim_groups").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("DELETE FROM scim_group_members").WillReturnError(boom)
	mock.ExpectRollback()
	_, err = sc.CreateGroup(ctx, scim.Group{DisplayName: "ops"})
	require.Error(t, err)

	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO scim_groups").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("DELETE FROM scim_group_members").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("INSERT INTO scim_group_members").WillReturnError(boom)
	mock.ExpectRollback()
	_, err = sc.CreateGroup(ctx, scim.Group{DisplayName: "ops", Members: []scim.Ref{{Value: ""}, {Value: "u1"}}})
	require.Error(t, err)

	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO scim_groups").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("DELETE FROM scim_group_members").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("INSERT INTO scim_group_members").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit().WillReturnError(boom)
	_, err = sc.CreateGroup(ctx, scim.Group{DisplayName: "ops", Members: []scim.Ref{{Value: "u1"}}})
	require.Error(t, err)

	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO scim_groups").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("DELETE FROM scim_group_members").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectCommit()
	g, err := sc.CreateGroup(ctx, scim.Group{DisplayName: "ops"})
	require.NoError(t, err)
	assert.NotEmpty(t, g.ID)

	// GetGroup, ListGroups, ReplaceGroup, DeleteGroup, LookupUserByExternalID, UserGroupNames, Count.
	mock.ExpectQuery("SELECT body FROM scim_groups").WillReturnError(sql.ErrNoRows)
	_, err = sc.GetGroup(ctx, "g1")
	require.ErrorIs(t, err, scim.ErrNotFound)
	mock.ExpectQuery("SELECT body FROM scim_groups").WillReturnError(boom)
	_, err = sc.GetGroup(ctx, "g1")
	require.Error(t, err)
	mock.ExpectQuery("SELECT body FROM scim_groups").WillReturnRows(sqlmock.NewRows([]string{"b"}).AddRow([]byte("{bad")))
	_, err = sc.GetGroup(ctx, "g1")
	require.Error(t, err)

	mock.ExpectQuery("SELECT COUNT").WillReturnError(boom)
	_, _, err = sc.ListGroups(ctx, "ops", 0, 5)
	require.Error(t, err)
	mock.ExpectQuery("SELECT COUNT").WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(1))
	mock.ExpectQuery("SELECT body FROM scim_groups").WillReturnError(boom)
	_, _, err = sc.ListGroups(ctx, "", 1, 5)
	require.Error(t, err)
	mock.ExpectQuery("SELECT COUNT").WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(1))
	mock.ExpectQuery("SELECT body FROM scim_groups").WillReturnRows(sqlmock.NewRows([]string{"b"}).AddRow(nil))
	_, _, err = sc.ListGroups(ctx, "", 1, 5)
	require.Error(t, err)
	mock.ExpectQuery("SELECT COUNT").WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(1))
	mock.ExpectQuery("SELECT body FROM scim_groups").WillReturnRows(sqlmock.NewRows([]string{"b"}).AddRow([]byte("{bad")))
	_, _, err = sc.ListGroups(ctx, "", 1, 5)
	require.Error(t, err)
	mock.ExpectQuery("SELECT COUNT").WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(1))
	mock.ExpectQuery("SELECT body FROM scim_groups").WillReturnRows(sqlmock.NewRows([]string{"b"}).AddRow([]byte(`{"id":"g1","displayName":"ops"}`)))
	groups, totalG, err := sc.ListGroups(ctx, "ops", 0, 5)
	require.NoError(t, err)
	assert.Equal(t, 1, totalG)
	require.Len(t, groups, 1)

	mock.ExpectQuery("SELECT body FROM scim_groups").WillReturnError(sql.ErrNoRows)
	_, err = sc.ReplaceGroup(ctx, "g1", scim.Group{})
	require.ErrorIs(t, err, scim.ErrNotFound)

	mock.ExpectQuery("SELECT body FROM scim_groups").WillReturnRows(sqlmock.NewRows([]string{"b"}).AddRow([]byte(`{"id":"g1"}`)))
	mock.ExpectBegin().WillReturnError(boom)
	_, err = sc.ReplaceGroup(ctx, "g1", scim.Group{DisplayName: "ops"})
	require.Error(t, err)

	mock.ExpectQuery("SELECT body FROM scim_groups").WillReturnRows(sqlmock.NewRows([]string{"b"}).AddRow([]byte(`{"id":"g1"}`)))
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE scim_groups").WillReturnError(dup)
	mock.ExpectRollback()
	_, err = sc.ReplaceGroup(ctx, "g1", scim.Group{DisplayName: "ops"})
	require.ErrorIs(t, err, scim.ErrConflict)

	mock.ExpectQuery("SELECT body FROM scim_groups").WillReturnRows(sqlmock.NewRows([]string{"b"}).AddRow([]byte(`{"id":"g1"}`)))
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE scim_groups").WillReturnError(boom)
	mock.ExpectRollback()
	_, err = sc.ReplaceGroup(ctx, "g1", scim.Group{DisplayName: "ops"})
	require.Error(t, err)

	mock.ExpectQuery("SELECT body FROM scim_groups").WillReturnRows(sqlmock.NewRows([]string{"b"}).AddRow([]byte(`{"id":"g1"}`)))
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE scim_groups").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("DELETE FROM scim_group_members").WillReturnError(boom)
	mock.ExpectRollback()
	_, err = sc.ReplaceGroup(ctx, "g1", scim.Group{DisplayName: "ops"})
	require.Error(t, err)

	mock.ExpectQuery("SELECT body FROM scim_groups").WillReturnRows(sqlmock.NewRows([]string{"b"}).AddRow([]byte(`{"id":"g1"}`)))
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE scim_groups").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("DELETE FROM scim_group_members").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectCommit().WillReturnError(boom)
	_, err = sc.ReplaceGroup(ctx, "g1", scim.Group{DisplayName: "ops"})
	require.Error(t, err)

	mock.ExpectQuery("SELECT body FROM scim_groups").WillReturnRows(sqlmock.NewRows([]string{"b"}).AddRow([]byte(`{"id":"g1"}`)))
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE scim_groups").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("DELETE FROM scim_group_members").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectCommit()
	_, err = sc.ReplaceGroup(ctx, "g1", scim.Group{DisplayName: "ops2"})
	require.NoError(t, err)

	mock.ExpectExec("DELETE FROM scim_groups").WillReturnError(boom)
	require.Error(t, sc.DeleteGroup(ctx, "g1"))
	mock.ExpectExec("DELETE FROM scim_groups").WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, sc.DeleteGroup(ctx, "g1"))

	_, err = sc.LookupUserByExternalID(ctx, "")
	require.ErrorIs(t, err, scim.ErrNotFound)
	mock.ExpectQuery("SELECT body FROM scim_users").WillReturnError(sql.ErrNoRows)
	_, err = sc.LookupUserByExternalID(ctx, "e1")
	require.ErrorIs(t, err, scim.ErrNotFound)
	mock.ExpectQuery("SELECT body FROM scim_users").WillReturnError(boom)
	_, err = sc.LookupUserByExternalID(ctx, "e1")
	require.Error(t, err)
	mock.ExpectQuery("SELECT body FROM scim_users").WillReturnRows(sqlmock.NewRows([]string{"b"}).AddRow([]byte(`{"id":"u1"}`)))
	_, err = sc.LookupUserByExternalID(ctx, "e1")
	require.NoError(t, err)

	gnames, err := sc.UserGroupNames(ctx, "")
	require.NoError(t, err)
	assert.Nil(t, gnames)
	mock.ExpectQuery("SELECT g.display_name").WillReturnError(boom)
	_, err = sc.UserGroupNames(ctx, "u1")
	require.Error(t, err)
	mock.ExpectQuery("SELECT g.display_name").WillReturnRows(sqlmock.NewRows([]string{"d"}).AddRow(nil))
	_, err = sc.UserGroupNames(ctx, "u1")
	require.Error(t, err)
	mock.ExpectQuery("SELECT g.display_name").WillReturnRows(sqlmock.NewRows([]string{"d"}).AddRow("sre"))
	gnames, err = sc.UserGroupNames(ctx, "u1")
	require.NoError(t, err)
	assert.Equal(t, []string{"sre"}, gnames)

	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM scim_users").WillReturnError(boom)
	_, _, err = sc.Count(ctx)
	require.Error(t, err)
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM scim_users").WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(2))
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM scim_groups").WillReturnError(boom)
	_, _, err = sc.Count(ctx)
	require.Error(t, err)
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM scim_users").WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(2))
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM scim_groups").WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(3))
	uc, gc, err := sc.Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, 2, uc)
	assert.Equal(t, 3, gc)
}

func TestSQLMock_MigrateAndMigrateDown(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("boom")

	// Helpers: openRaw errors, tableExists, peekVersion, queryStrings, eachPayload, nilIfEmpty.
	assert.Nil(t, nilIfEmpty([]model.Message{}))
	assert.Len(t, nilIfEmpty([]model.Message{model.NewUserText("a")}), 1)

	orig := openDB
	t.Cleanup(func() { openDB = orig })

	openDB = func(string, string) (*sql.DB, error) { return nil, boom }
	_, err := openRaw(ctx, "postgres://x")
	require.Error(t, err)

	db0, mock0, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	require.NoError(t, err)
	mock0.ExpectPing().WillReturnError(boom)
	mock0.ExpectClose()
	openDB = func(string, string) (*sql.DB, error) { return db0, nil }
	_, err = openRaw(ctx, "postgres://x")
	require.Error(t, err)

	withOpenDB := func(fn func(mock sqlmock.Sqlmock)) {
		db, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
		require.NoError(t, err)
		t.Cleanup(func() { _ = db.Close() }) //nolint:errcheck // test cleanup
		mock.ExpectPing()
		openDB = func(string, string) (*sql.DB, error) { return db, nil }
		fn(mock)
	}

	// Migrate: already at v2.
	withOpenDB(func(mock sqlmock.Sqlmock) {
		mock.ExpectQuery("SELECT to_regclass").WillReturnRows(sqlmock.NewRows([]string{"ok"}).AddRow(true))
		mock.ExpectQuery("SELECT version FROM rousseau_schema").WillReturnRows(sqlmock.NewRows([]string{"v"}).AddRow(schemaVersion))
		rep, err := Migrate(ctx, "postgres://x", MigrateOptions{})
		require.NoError(t, err)
		assert.Equal(t, schemaVersion, rep.FromVersion)
	})

	// Migrate: DryRun + BackupRequired + Ambiguous.
	msg := model.NewUserText("hello")
	sessPayload, err := json.Marshal(&model.Session{
		ID:       "s1",
		Sender:   "15551234567@s.whatsapp.net",
		Messages: []model.Message{msg},
	})
	require.NoError(t, err)
	msgJSON, err := json.Marshal(msg)
	require.NoError(t, err)

	withOpenDB(func(mock sqlmock.Sqlmock) {
		mock.ExpectQuery("SELECT to_regclass").WillReturnRows(sqlmock.NewRows([]string{"ok"}).AddRow(false))
		mock.ExpectQuery("SELECT to_regclass").WillReturnRows(sqlmock.NewRows([]string{"ok"}).AddRow(true))
		mock.ExpectQuery("SELECT DISTINCT sender").WillReturnRows(sqlmock.NewRows([]string{"s"}).AddRow("15551234567@s.whatsapp.net"))
		mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM sessions").WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(1))
		mock.ExpectQuery("SELECT id, payload FROM sessions").WillReturnRows(sqlmock.NewRows([]string{"id", "p"}).AddRow("s1", string(sessPayload)))
		rep, err := Migrate(ctx, "postgres://x", MigrateOptions{DryRun: true})
		require.NoError(t, err)
		assert.Equal(t, 1, rep.Messages)
	})

	withOpenDB(func(mock sqlmock.Sqlmock) {
		mock.ExpectQuery("SELECT to_regclass").WillReturnRows(sqlmock.NewRows([]string{"ok"}).AddRow(false))
		mock.ExpectQuery("SELECT to_regclass").WillReturnRows(sqlmock.NewRows([]string{"ok"}).AddRow(false))
		mock.ExpectQuery("SELECT DISTINCT sender").WillReturnRows(sqlmock.NewRows([]string{"s"}).AddRow("+15551234567"))
		mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM sessions").WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(1))
		_, err := Migrate(ctx, "postgres://x", MigrateOptions{BackupTaken: true})
		require.ErrorIs(t, err, ErrAmbiguousSenders)
	})

	withOpenDB(func(mock sqlmock.Sqlmock) {
		mock.ExpectQuery("SELECT to_regclass").WillReturnRows(sqlmock.NewRows([]string{"ok"}).AddRow(false))
		mock.ExpectQuery("SELECT to_regclass").WillReturnRows(sqlmock.NewRows([]string{"ok"}).AddRow(false))
		mock.ExpectQuery("SELECT DISTINCT sender").WillReturnRows(sqlmock.NewRows([]string{"s"}).AddRow("15551234567@s.whatsapp.net"))
		mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM sessions").WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(1))
		_, err := Migrate(ctx, "postgres://x", MigrateOptions{BackupTaken: false})
		require.ErrorIs(t, err, ErrBackupRequired)
	})

	// Migrate: full happy path (splits payload, rewrites sender + jid, verifies, commits).
	withOpenDB(func(mock sqlmock.Sqlmock) {
		mock.ExpectQuery("SELECT to_regclass").WillReturnRows(sqlmock.NewRows([]string{"ok"}).AddRow(true))
		mock.ExpectQuery("SELECT version FROM rousseau_schema").WillReturnError(sql.ErrNoRows)
		mock.ExpectQuery("SELECT to_regclass").WillReturnRows(sqlmock.NewRows([]string{"ok"}).AddRow(true))
		mock.ExpectQuery("SELECT DISTINCT sender").WillReturnRows(sqlmock.NewRows([]string{"s"}).AddRow("15551234567@s.whatsapp.net"))
		mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM sessions").WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(1))
		mock.ExpectBegin()
		mock.ExpectExec("LOCK TABLE sessions").WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectExec("ALTER TABLE sessions").WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectQuery("SELECT id, payload FROM sessions").WillReturnRows(sqlmock.NewRows([]string{"id", "p"}).AddRow("s1", string(sessPayload)))
		mock.ExpectExec("INSERT INTO session_messages").WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectExec("UPDATE sessions SET payload").WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectQuery("SELECT to_regclass").WillReturnRows(sqlmock.NewRows([]string{"ok"}).AddRow(true))
		mock.ExpectExec("UPDATE sessions SET sender").WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectExec("UPDATE jid_sessions SET jid").WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectQuery("SELECT payload, head").WillReturnRows(sqlmock.NewRows([]string{"p", "h", "b", "s"}).AddRow(`{"id":"s1"}`, `[]`, 0, "whatsapp:15551234567@s.whatsapp.net"))
		mock.ExpectQuery("SELECT message FROM session_messages").WillReturnRows(sqlmock.NewRows([]string{"m"}).AddRow(string(msgJSON)))
		mock.ExpectExec("CREATE TABLE IF NOT EXISTS rousseau_schema").WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectExec("INSERT INTO rousseau_schema").WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()
		rep, err := Migrate(ctx, "postgres://x", MigrateOptions{BackupTaken: true})
		require.NoError(t, err)
		assert.Equal(t, 1, rep.Messages)
	})

	// MigrateDown: wrong version, backup required, sender collision, full happy path.
	withOpenDB(func(mock sqlmock.Sqlmock) {
		mock.ExpectQuery("SELECT to_regclass").WillReturnRows(sqlmock.NewRows([]string{"ok"}).AddRow(false))
		_, err := MigrateDown(ctx, "postgres://x", true)
		require.Error(t, err)
	})

	withOpenDB(func(mock sqlmock.Sqlmock) {
		mock.ExpectQuery("SELECT to_regclass").WillReturnRows(sqlmock.NewRows([]string{"ok"}).AddRow(true))
		mock.ExpectQuery("SELECT version FROM rousseau_schema").WillReturnRows(sqlmock.NewRows([]string{"v"}).AddRow(schemaVersion))
		_, err := MigrateDown(ctx, "postgres://x", false)
		require.ErrorIs(t, err, ErrBackupRequired)
	})

	withOpenDB(func(mock sqlmock.Sqlmock) {
		mock.ExpectQuery("SELECT to_regclass").WillReturnRows(sqlmock.NewRows([]string{"ok"}).AddRow(true))
		mock.ExpectQuery("SELECT version FROM rousseau_schema").WillReturnRows(sqlmock.NewRows([]string{"v"}).AddRow(schemaVersion))
		mock.ExpectBegin()
		mock.ExpectExec("LOCK TABLE sessions").WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectQuery("SELECT to_regclass").WillReturnRows(sqlmock.NewRows([]string{"ok"}).AddRow(false))
		mock.ExpectQuery("SELECT DISTINCT sender").WillReturnRows(sqlmock.NewRows([]string{"s"}).AddRow("signal:+1").AddRow("imessage:+1"))
		mock.ExpectRollback()
		_, err := MigrateDown(ctx, "postgres://x", true)
		require.Error(t, err)
	})

	withOpenDB(func(mock sqlmock.Sqlmock) {
		mock.ExpectQuery("SELECT to_regclass").WillReturnRows(sqlmock.NewRows([]string{"ok"}).AddRow(true))
		mock.ExpectQuery("SELECT version FROM rousseau_schema").WillReturnRows(sqlmock.NewRows([]string{"v"}).AddRow(schemaVersion))
		mock.ExpectBegin()
		mock.ExpectExec("LOCK TABLE sessions").WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectQuery("SELECT to_regclass").WillReturnRows(sqlmock.NewRows([]string{"ok"}).AddRow(true))
		mock.ExpectQuery("SELECT DISTINCT sender").WillReturnRows(sqlmock.NewRows([]string{"s"}).AddRow("telegram:42"))
		mock.ExpectQuery("SELECT id FROM sessions ORDER BY id").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("s1"))
		mock.ExpectQuery("SELECT payload, head").WillReturnRows(sqlmock.NewRows([]string{"p", "h", "b", "s"}).AddRow(`{"id":"s1"}`, `[]`, 0, "telegram:42"))
		mock.ExpectQuery("SELECT message FROM session_messages").WillReturnRows(sqlmock.NewRows([]string{"m"}).AddRow(string(msgJSON)))
		mock.ExpectExec("UPDATE sessions SET payload").WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectExec("UPDATE jid_sessions SET jid").WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectExec("DROP TABLE IF EXISTS session_messages").WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectCommit()
		rep, err := MigrateDown(ctx, "postgres://x", true)
		require.NoError(t, err)
		assert.Equal(t, 1, rep.Sessions)
		assert.Equal(t, 1, rep.Messages)
	})

	// Additional error branches in Migrate / MigrateDown / helpers / messages.go.
	st, mock := newMockStore(t)
	mock.ExpectQuery("SELECT to_regclass").WillReturnError(boom)
	_, err = tableExists(ctx, st.db, "sessions")
	require.Error(t, err)

	mock.ExpectQuery("SELECT to_regclass").WillReturnRows(sqlmock.NewRows([]string{"ok"}).AddRow(true))
	mock.ExpectQuery("SELECT version FROM rousseau_schema").WillReturnError(boom)
	_, err = peekVersion(ctx, st.db)
	require.Error(t, err)

	mock.ExpectQuery("SELECT to_regclass").WillReturnError(boom)
	_, err = legacySenders(ctx, st.db)
	require.Error(t, err)
	mock.ExpectQuery("SELECT to_regclass").WillReturnRows(sqlmock.NewRows([]string{"ok"}).AddRow(false))
	mock.ExpectQuery("SELECT DISTINCT sender").WillReturnError(boom)
	_, err = legacySenders(ctx, st.db)
	require.Error(t, err)

	mock.ExpectQuery("SELECT x").WillReturnRows(sqlmock.NewRows([]string{"x"}).AddRow(nil))
	_, err = queryStrings(ctx, st.db, "SELECT x")
	require.Error(t, err)

	mock.ExpectQuery("SELECT id, payload FROM sessions").WillReturnError(boom)
	require.Error(t, eachPayload(ctx, st.db, func(string, *model.Session) error { return nil }))
	mock.ExpectQuery("SELECT id, payload FROM sessions").WillReturnRows(sqlmock.NewRows([]string{"id", "p"}).AddRow(nil, "{}"))
	require.Error(t, eachPayload(ctx, st.db, func(string, *model.Session) error { return nil }))
	mock.ExpectQuery("SELECT id, payload FROM sessions").WillReturnRows(sqlmock.NewRows([]string{"id", "p"}).AddRow("s1", "{}").RowError(0, boom))
	require.Error(t, eachPayload(ctx, st.db, func(string, *model.Session) error { return nil }))
	mock.ExpectQuery("SELECT id, payload FROM sessions").WillReturnRows(sqlmock.NewRows([]string{"id", "p"}).AddRow("s1", "{bad-json"))
	require.Error(t, eachPayload(ctx, st.db, func(string, *model.Session) error { return nil }))

	// Migrate mid-transaction errors (lock, schema, insert msg, update session, commit).
	for _, failAt := range []string{"begin", "lock", "schema", "insertMsg", "updateSess", "rewriteSender", "rewriteJID", "verify", "versionDDL", "commit"} {
		withOpenDB(func(mock sqlmock.Sqlmock) {
			mock.ExpectQuery("SELECT to_regclass").WillReturnRows(sqlmock.NewRows([]string{"ok"}).AddRow(false))
			mock.ExpectQuery("SELECT to_regclass").WillReturnRows(sqlmock.NewRows([]string{"ok"}).AddRow(true))
			mock.ExpectQuery("SELECT DISTINCT sender").WillReturnRows(sqlmock.NewRows([]string{"s"}).AddRow("15551234567@s.whatsapp.net"))
			mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM sessions").WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(1))
			if failAt == "begin" {
				mock.ExpectBegin().WillReturnError(boom)
				_, err := Migrate(ctx, "postgres://x", MigrateOptions{BackupTaken: true})
				require.Error(t, err)
				return
			}
			mock.ExpectBegin()
			if failAt == "lock" {
				mock.ExpectExec("LOCK TABLE sessions").WillReturnError(boom)
				mock.ExpectRollback()
				_, err := Migrate(ctx, "postgres://x", MigrateOptions{BackupTaken: true})
				require.Error(t, err)
				return
			}
			mock.ExpectExec("LOCK TABLE sessions").WillReturnResult(sqlmock.NewResult(0, 0))
			if failAt == "schema" {
				mock.ExpectExec("ALTER TABLE sessions").WillReturnError(boom)
				mock.ExpectRollback()
				_, err := Migrate(ctx, "postgres://x", MigrateOptions{BackupTaken: true})
				require.Error(t, err)
				return
			}
			mock.ExpectExec("ALTER TABLE sessions").WillReturnResult(sqlmock.NewResult(0, 0))
			mock.ExpectQuery("SELECT id, payload FROM sessions").WillReturnRows(sqlmock.NewRows([]string{"id", "p"}).AddRow("s1", string(sessPayload)))
			if failAt == "insertMsg" {
				mock.ExpectExec("INSERT INTO session_messages").WillReturnError(boom)
				mock.ExpectRollback()
				_, err := Migrate(ctx, "postgres://x", MigrateOptions{BackupTaken: true})
				require.Error(t, err)
				return
			}
			mock.ExpectExec("INSERT INTO session_messages").WillReturnResult(sqlmock.NewResult(0, 1))
			if failAt == "updateSess" {
				mock.ExpectExec("UPDATE sessions SET payload").WillReturnError(boom)
				mock.ExpectRollback()
				_, err := Migrate(ctx, "postgres://x", MigrateOptions{BackupTaken: true})
				require.Error(t, err)
				return
			}
			mock.ExpectExec("UPDATE sessions SET payload").WillReturnResult(sqlmock.NewResult(0, 1))
			mock.ExpectQuery("SELECT to_regclass").WillReturnRows(sqlmock.NewRows([]string{"ok"}).AddRow(true))
			if failAt == "rewriteSender" {
				mock.ExpectExec("UPDATE sessions SET sender").WillReturnError(boom)
				mock.ExpectRollback()
				_, err := Migrate(ctx, "postgres://x", MigrateOptions{BackupTaken: true})
				require.Error(t, err)
				return
			}
			mock.ExpectExec("UPDATE sessions SET sender").WillReturnResult(sqlmock.NewResult(0, 1))
			if failAt == "rewriteJID" {
				mock.ExpectExec("UPDATE jid_sessions SET jid").WillReturnError(boom)
				mock.ExpectRollback()
				_, err := Migrate(ctx, "postgres://x", MigrateOptions{BackupTaken: true})
				require.Error(t, err)
				return
			}
			mock.ExpectExec("UPDATE jid_sessions SET jid").WillReturnResult(sqlmock.NewResult(0, 1))
			if failAt == "verify" {
				mock.ExpectQuery("SELECT payload, head").WillReturnError(boom)
				mock.ExpectRollback()
				_, err := Migrate(ctx, "postgres://x", MigrateOptions{BackupTaken: true})
				require.Error(t, err)
				return
			}
			mock.ExpectQuery("SELECT payload, head").WillReturnRows(sqlmock.NewRows([]string{"p", "h", "b", "s"}).AddRow(`{"id":"s1"}`, `[]`, 0, "whatsapp:15551234567@s.whatsapp.net"))
			mock.ExpectQuery("SELECT message FROM session_messages").WillReturnRows(sqlmock.NewRows([]string{"m"}).AddRow(string(msgJSON)))
			if failAt == "versionDDL" {
				mock.ExpectExec("CREATE TABLE IF NOT EXISTS rousseau_schema").WillReturnError(boom)
				mock.ExpectRollback()
				_, err := Migrate(ctx, "postgres://x", MigrateOptions{BackupTaken: true})
				require.Error(t, err)
				return
			}
			mock.ExpectExec("CREATE TABLE IF NOT EXISTS rousseau_schema").WillReturnResult(sqlmock.NewResult(0, 0))
			mock.ExpectExec("INSERT INTO rousseau_schema").WillReturnResult(sqlmock.NewResult(0, 1))
			mock.ExpectCommit().WillReturnError(boom)
			_, err := Migrate(ctx, "postgres://x", MigrateOptions{BackupTaken: true})
			require.Error(t, err)
		})
	}

	// messages.go: loadSession unmarshal head / scan / unmarshal msg / rows err + Save commit err.
	mock.ExpectQuery("SELECT payload, head").WillReturnRows(sqlmock.NewRows([]string{"p", "h", "b", "s"}).AddRow(`{"id":"s1"}`, `{bad`, 0, ""))
	_, err = loadSession(ctx, st.db, "s1")
	require.Error(t, err)
	mock.ExpectQuery("SELECT payload, head").WillReturnRows(sqlmock.NewRows([]string{"p", "h", "b", "s"}).AddRow(`{"id":"s1"}`, `[]`, 0, ""))
	mock.ExpectQuery("SELECT message FROM session_messages").WillReturnError(boom)
	_, err = loadSession(ctx, st.db, "s1")
	require.Error(t, err)
	mock.ExpectQuery("SELECT payload, head").WillReturnRows(sqlmock.NewRows([]string{"p", "h", "b", "s"}).AddRow(`{"id":"s1"}`, `[]`, 0, ""))
	mock.ExpectQuery("SELECT message FROM session_messages").WillReturnRows(sqlmock.NewRows([]string{"m"}).AddRow(nil))
	_, err = loadSession(ctx, st.db, "s1")
	require.Error(t, err)
	mock.ExpectQuery("SELECT payload, head").WillReturnRows(sqlmock.NewRows([]string{"p", "h", "b", "s"}).AddRow(`{"id":"s1"}`, `[]`, 0, ""))
	mock.ExpectQuery("SELECT message FROM session_messages").WillReturnRows(sqlmock.NewRows([]string{"m"}).AddRow(`{bad`))
	_, err = loadSession(ctx, st.db, "s1")
	require.Error(t, err)
	mock.ExpectQuery("SELECT payload, head").WillReturnRows(sqlmock.NewRows([]string{"p", "h", "b", "s"}).AddRow(`{"id":"s1"}`, `[]`, 0, ""))
	mock.ExpectQuery("SELECT message FROM session_messages").WillReturnRows(sqlmock.NewRows([]string{"m"}).AddRow(string(msgJSON)).RowError(0, boom))
	_, err = loadSession(ctx, st.db, "s1")
	require.Error(t, err)
}
