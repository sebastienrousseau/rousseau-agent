// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: Apache-2.0 OR MIT

package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sebastienrousseau/rousseau-agent/internal/auth/scim"
	"github.com/sebastienrousseau/rousseau-agent/internal/model"
)

func newSQLMockDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() }) //nolint:errcheck // test cleanup
	return db, mock
}

func TestSQLMock_SCIMErrorBranches(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("boom")
	uniq := errors.New("UNIQUE constraint failed: scim_users.user_name")

	// ListUsers: offset<0, list query err, scan err, rows.Err.
	db, mock := newSQLMockDB(t)
	sc := &SCIMStore{db: db}
	mock.ExpectQuery("SELECT COUNT").WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(1))
	mock.ExpectQuery("SELECT body FROM scim_users").WillReturnError(boom)
	_, _, err := sc.ListUsers(ctx, "", 0, 5)
	require.Error(t, err)

	mock.ExpectQuery("SELECT COUNT").WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(1))
	mock.ExpectQuery("SELECT body FROM scim_users").WillReturnRows(sqlmock.NewRows([]string{"body"}).AddRow(nil))
	_, _, err = sc.ListUsers(ctx, "", 1, 5)
	require.Error(t, err)

	mock.ExpectQuery("SELECT COUNT").WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(1))
	mock.ExpectQuery("SELECT body FROM scim_users").WillReturnRows(
		sqlmock.NewRows([]string{"body"}).AddRow(`{"id":"u1"}`).RowError(0, boom))
	_, _, err = sc.ListUsers(ctx, "", 1, 5)
	require.Error(t, err)

	// ReplaceUser: unique collision and generic exec error.
	mock.ExpectQuery("SELECT body FROM scim_users").WillReturnRows(sqlmock.NewRows([]string{"body"}).AddRow(`{"id":"u1"}`))
	mock.ExpectExec("UPDATE scim_users").WillReturnError(uniq)
	_, err = sc.ReplaceUser(ctx, "u1", scim.User{UserName: "dup"})
	require.ErrorIs(t, err, scim.ErrConflict)

	mock.ExpectQuery("SELECT body FROM scim_users").WillReturnRows(sqlmock.NewRows([]string{"body"}).AddRow(`{"id":"u1"}`))
	mock.ExpectExec("UPDATE scim_users").WillReturnError(boom)
	_, err = sc.ReplaceUser(ctx, "u1", scim.User{UserName: "x"})
	require.Error(t, err)

	// CreateGroup: commit error.
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO scim_groups").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("DELETE FROM scim_group_members").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectCommit().WillReturnError(boom)
	_, err = sc.CreateGroup(ctx, scim.Group{DisplayName: "g"})
	require.Error(t, err)

	// ListGroups: offset<0, list query err, scan err.
	mock.ExpectQuery("SELECT COUNT").WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(1))
	mock.ExpectQuery("SELECT body FROM scim_groups").WillReturnError(boom)
	_, _, err = sc.ListGroups(ctx, "", 0, 5)
	require.Error(t, err)

	mock.ExpectQuery("SELECT COUNT").WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(1))
	mock.ExpectQuery("SELECT body FROM scim_groups").WillReturnRows(sqlmock.NewRows([]string{"body"}).AddRow(nil))
	_, _, err = sc.ListGroups(ctx, "", 1, 5)
	require.Error(t, err)

	// ReplaceGroup: begin err, unique collision, exec err, commit err.
	mock.ExpectQuery("SELECT body FROM scim_groups").WillReturnRows(sqlmock.NewRows([]string{"body"}).AddRow(`{"id":"g1"}`))
	mock.ExpectBegin().WillReturnError(boom)
	_, err = sc.ReplaceGroup(ctx, "g1", scim.Group{DisplayName: "g"})
	require.Error(t, err)

	mock.ExpectQuery("SELECT body FROM scim_groups").WillReturnRows(sqlmock.NewRows([]string{"body"}).AddRow(`{"id":"g1"}`))
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE scim_groups").WillReturnError(uniq)
	mock.ExpectRollback()
	_, err = sc.ReplaceGroup(ctx, "g1", scim.Group{DisplayName: "dup"})
	require.ErrorIs(t, err, scim.ErrConflict)

	mock.ExpectQuery("SELECT body FROM scim_groups").WillReturnRows(sqlmock.NewRows([]string{"body"}).AddRow(`{"id":"g1"}`))
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE scim_groups").WillReturnError(boom)
	mock.ExpectRollback()
	_, err = sc.ReplaceGroup(ctx, "g1", scim.Group{DisplayName: "g"})
	require.Error(t, err)

	mock.ExpectQuery("SELECT body FROM scim_groups").WillReturnRows(sqlmock.NewRows([]string{"body"}).AddRow(`{"id":"g1"}`))
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE scim_groups").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("DELETE FROM scim_group_members").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectCommit().WillReturnError(boom)
	_, err = sc.ReplaceGroup(ctx, "g1", scim.Group{DisplayName: "g"})
	require.Error(t, err)

	// UserGroupNames scan err and Count second-query err.
	mock.ExpectQuery("SELECT g.display_name").WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow(nil))
	_, err = sc.UserGroupNames(ctx, "u1")
	require.Error(t, err)

	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM scim_users").WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(1))
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM scim_groups").WillReturnError(boom)
	_, _, err = sc.Count(ctx)
	require.Error(t, err)
}

func TestSQLMock_MessagesAndStoreErrorBranches(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("boom")
	db, mock := newSQLMockDB(t)
	st := &Store{db: db}

	// installV2: ensureColumnOn err, drop legacy err, v2Schema err.
	mock.ExpectQuery("pragma_table_info").WillReturnError(boom)
	require.Error(t, installV2(ctx, db))

	for range v2Columns {
		mock.ExpectQuery("pragma_table_info").WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(1))
	}
	mock.ExpectExec("DROP").WillReturnError(boom)
	require.Error(t, installV2(ctx, db))

	for range v2Columns {
		mock.ExpectQuery("pragma_table_info").WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(1))
	}
	for range legacySearchDDL {
		mock.ExpectExec("DROP").WillReturnResult(sqlmock.NewResult(0, 0))
	}
	mock.ExpectExec("CREATE TABLE").WillReturnError(boom)
	require.Error(t, installV2(ctx, db))

	// Save: BEGIN error, read view error, insert session error, append message error, commit error.
	sess := model.NewSession("t")
	sess.Messages = []model.Message{model.NewUserText("hi")}

	mock.ExpectExec("BEGIN IMMEDIATE").WillReturnError(boom)
	require.Error(t, st.Save(ctx, sess))

	mock.ExpectExec("BEGIN IMMEDIATE").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("SELECT message_count").WillReturnError(boom)
	mock.ExpectExec("ROLLBACK").WillReturnResult(sqlmock.NewResult(0, 0))
	require.Error(t, st.Save(ctx, sess))

	mock.ExpectExec("BEGIN IMMEDIATE").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("SELECT message_count").WillReturnError(sql.ErrNoRows)
	mock.ExpectExec("INSERT INTO sessions").WillReturnError(boom)
	mock.ExpectExec("ROLLBACK").WillReturnResult(sqlmock.NewResult(0, 0))
	require.Error(t, st.Save(ctx, sess))

	mock.ExpectExec("BEGIN IMMEDIATE").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("SELECT message_count").WillReturnError(sql.ErrNoRows)
	mock.ExpectExec("INSERT INTO sessions").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("INSERT INTO session_messages").WillReturnError(boom)
	mock.ExpectExec("ROLLBACK").WillReturnResult(sqlmock.NewResult(0, 0))
	require.Error(t, st.Save(ctx, sess))

	mock.ExpectExec("BEGIN IMMEDIATE").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("SELECT message_count").WillReturnError(sql.ErrNoRows)
	mock.ExpectExec("INSERT INTO sessions").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("INSERT INTO session_messages").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("COMMIT").WillReturnError(boom)
	mock.ExpectExec("ROLLBACK").WillReturnResult(sqlmock.NewResult(0, 0))
	require.Error(t, st.Save(ctx, sess))

	// storedHashes: query err, scan err, rows err.
	conn, err := db.Conn(ctx)
	require.NoError(t, err)
	defer func() { _ = conn.Close() }() //nolint:errcheck // test cleanup
	mock.ExpectQuery("SELECT seq, hash").WillReturnError(boom)
	_, _, err = storedHashes(ctx, conn, "s1")
	require.Error(t, err)
	mock.ExpectQuery("SELECT seq, hash").WillReturnRows(sqlmock.NewRows([]string{"seq", "hash"}).AddRow("bad-int", "h"))
	_, _, err = storedHashes(ctx, conn, "s1")
	require.Error(t, err)
	mock.ExpectQuery("SELECT seq, hash").WillReturnRows(sqlmock.NewRows([]string{"seq", "hash"}).AddRow(0, "h").RowError(0, boom))
	_, _, err = storedHashes(ctx, conn, "s1")
	require.Error(t, err)

	// loadSession: query messages err, scan err, rows err.
	mock.ExpectQuery("SELECT payload, head").WillReturnRows(sqlmock.NewRows([]string{"p", "h", "b", "s"}).AddRow(`{"id":"s1"}`, `[]`, 0, ""))
	mock.ExpectQuery("SELECT message FROM session_messages").WillReturnError(boom)
	_, err = loadSession(ctx, db, "s1")
	require.Error(t, err)

	mock.ExpectQuery("SELECT payload, head").WillReturnRows(sqlmock.NewRows([]string{"p", "h", "b", "s"}).AddRow(`{"id":"s1"}`, `[]`, 0, ""))
	mock.ExpectQuery("SELECT message FROM session_messages").WillReturnRows(sqlmock.NewRows([]string{"m"}).AddRow(nil))
	_, err = loadSession(ctx, db, "s1")
	require.Error(t, err)

	mock.ExpectQuery("SELECT payload, head").WillReturnRows(sqlmock.NewRows([]string{"p", "h", "b", "s"}).AddRow(`{"id":"s1"}`, `[]`, 0, ""))
	mock.ExpectQuery("SELECT message FROM session_messages").WillReturnRows(sqlmock.NewRows([]string{"m"}).AddRow(`{}`).RowError(0, boom))
	_, err = loadSession(ctx, db, "s1")
	require.Error(t, err)
}

func TestSQLMock_StoreColumnAndEraseErrorBranches(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("boom")
	db, mock := newSQLMockDB(t)
	st := &Store{db: db}

	// backupsNextTo edge cases.
	got, err := backupsNextTo("")
	require.NoError(t, err)
	assert.Nil(t, got)
	got, err = backupsNextTo(":memory:")
	require.NoError(t, err)
	assert.Nil(t, got)
	_, err = backupsNextTo("/no/such/dir/state.db")
	require.Error(t, err)

	// ListBySender scan err and rows err.
	mock.ExpectQuery("SELECT id, title").WillReturnRows(sqlmock.NewRows([]string{"id", "title", "mc", "ua"}).AddRow("s1", "t", "bad-int", "2026"))
	_, err = st.ListBySender(ctx, "slack:u1", 5)
	require.Error(t, err)

	mock.ExpectQuery("SELECT id, title").WillReturnRows(
		sqlmock.NewRows([]string{"id", "title", "mc", "ua"}).AddRow("s1", "t", 1, "2026-01-01T00:00:00Z").RowError(0, boom))
	_, err = st.ListBySender(ctx, "slack:u1", 5)
	require.Error(t, err)

	// ensureSenderColumn: scan err, rows err, alter err, index err.
	mock.ExpectQuery("PRAGMA table_info").WillReturnRows(sqlmock.NewRows([]string{"cid", "name", "type", "nn", "d", "pk"}).AddRow("bad", "id", "TEXT", 0, nil, 1))
	require.Error(t, ensureSenderColumn(ctx, db))

	mock.ExpectQuery("PRAGMA table_info").WillReturnRows(
		sqlmock.NewRows([]string{"cid", "name", "type", "nn", "d", "pk"}).AddRow(0, "id", "TEXT", 0, nil, 1).RowError(0, boom))
	require.Error(t, ensureSenderColumn(ctx, db))

	mock.ExpectQuery("PRAGMA table_info").WillReturnRows(
		sqlmock.NewRows([]string{"cid", "name", "type", "nn", "d", "pk"}).AddRow(0, "id", "TEXT", 0, nil, 1))
	mock.ExpectExec("ALTER TABLE sessions ADD COLUMN sender").WillReturnError(boom)
	require.Error(t, ensureSenderColumn(ctx, db))

	mock.ExpectQuery("PRAGMA table_info").WillReturnRows(
		sqlmock.NewRows([]string{"cid", "name", "type", "nn", "d", "pk"}).AddRow(0, "sender", "TEXT", 0, nil, 0))
	mock.ExpectExec("CREATE INDEX").WillReturnError(boom)
	require.Error(t, ensureSenderColumn(ctx, db))

	// ensureColumn add err.
	mock.ExpectQuery("pragma_table_info").WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(0))
	mock.ExpectExec("ALTER TABLE").WillReturnError(boom)
	require.Error(t, ensureColumn(ctx, db, "head", "ALTER TABLE sessions ADD COLUMN head TEXT"))

	// erase: secure_delete err, list sessions err, tables err, begin err, exec err, commit err, fts optimize err, checkpoint err.
	mock.ExpectExec("PRAGMA secure_delete = ON").WillReturnError(boom)
	_, err = st.erase(ctx, "SELECT id FROM sessions", nil, nil)
	require.Error(t, err)

	mock.ExpectExec("PRAGMA secure_delete = ON").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("SELECT id FROM sessions").WillReturnError(boom)
	mock.ExpectExec("PRAGMA secure_delete = OFF").WillReturnResult(sqlmock.NewResult(0, 0))
	_, err = st.erase(ctx, "SELECT id FROM sessions", nil, nil)
	require.Error(t, err)

	mock.ExpectExec("PRAGMA secure_delete = ON").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("SELECT id FROM sessions").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("s1"))
	mock.ExpectQuery("SELECT name FROM sqlite_master").WillReturnError(boom)
	mock.ExpectExec("PRAGMA secure_delete = OFF").WillReturnResult(sqlmock.NewResult(0, 0))
	_, err = st.erase(ctx, "SELECT id FROM sessions", nil, nil)
	require.Error(t, err)

	mock.ExpectExec("PRAGMA secure_delete = ON").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("SELECT id FROM sessions").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("s1"))
	mock.ExpectQuery("SELECT name FROM sqlite_master").WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("sessions").AddRow("messages_fts"))
	mock.ExpectBegin().WillReturnError(boom)
	mock.ExpectExec("PRAGMA secure_delete = OFF").WillReturnResult(sqlmock.NewResult(0, 0))
	_, err = st.erase(ctx, "SELECT id FROM sessions", nil, nil)
	require.Error(t, err)

	// erase: delete sessions err.
	mock.ExpectExec("PRAGMA secure_delete = ON").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("SELECT id FROM sessions").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("s1"))
	mock.ExpectQuery("SELECT name FROM sqlite_master").WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("sessions"))
	mock.ExpectBegin()
	mock.ExpectExec("DELETE FROM sessions").WillReturnError(boom)
	mock.ExpectRollback()
	mock.ExpectExec("PRAGMA secure_delete = OFF").WillReturnResult(sqlmock.NewResult(0, 0))
	_, err = st.erase(ctx, "SELECT id FROM sessions", nil, nil)
	require.Error(t, err)

	// erase: fts optimize err & checkpoint err.
	mock.ExpectExec("PRAGMA secure_delete = ON").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("SELECT id FROM sessions").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("s1"))
	mock.ExpectQuery("SELECT name FROM sqlite_master").WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("sessions").AddRow("messages_fts"))
	mock.ExpectBegin()
	mock.ExpectExec("DELETE FROM sessions").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	mock.ExpectExec("INSERT INTO messages_fts").WillReturnError(boom)
	mock.ExpectExec("PRAGMA secure_delete = OFF").WillReturnResult(sqlmock.NewResult(0, 0))
	_, err = st.erase(ctx, "SELECT id FROM sessions", nil, nil)
	require.Error(t, err)

	mock.ExpectExec("PRAGMA secure_delete = ON").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("SELECT id FROM sessions").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("s1"))
	mock.ExpectQuery("SELECT name FROM sqlite_master").WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("sessions"))
	mock.ExpectBegin()
	mock.ExpectExec("DELETE FROM sessions").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	mock.ExpectExec("PRAGMA wal_checkpoint").WillReturnError(boom)
	mock.ExpectExec("PRAGMA secure_delete = OFF").WillReturnResult(sqlmock.NewResult(0, 0))
	_, err = st.erase(ctx, "SELECT id FROM sessions", nil, nil)
	require.Error(t, err)
}

func TestSQLMock_CronSSOTurnsReliabilityAndMigrate(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("boom")
	db, mock := newSQLMockDB(t)
	st := &Store{db: db}

	// CronStore TryAcquireLease: insert error, RowsAffected error, commit error.
	cs := &CronStore{db: db}
	mock.ExpectBegin()
	mock.ExpectExec("DELETE FROM cron_leases").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("INSERT OR IGNORE INTO cron_leases").WillReturnError(boom)
	mock.ExpectRollback()
	_, err := cs.TryAcquireLease(ctx, "j1", time.Now(), time.Minute)
	require.Error(t, err)

	mock.ExpectBegin()
	mock.ExpectExec("DELETE FROM cron_leases").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("INSERT OR IGNORE INTO cron_leases").WillReturnResult(sqlmock.NewErrorResult(boom))
	mock.ExpectRollback()
	_, err = cs.TryAcquireLease(ctx, "j1", time.Now(), time.Minute)
	require.Error(t, err)

	mock.ExpectBegin()
	mock.ExpectExec("DELETE FROM cron_leases").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("INSERT OR IGNORE INTO cron_leases").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit().WillReturnError(boom)
	_, err = cs.TryAcquireLease(ctx, "j1", time.Now(), time.Minute)
	require.Error(t, err)

	// SSOBindings Spend: insert error, RowsAffected error.
	sb := &SSOBindings{db: db}
	mock.ExpectExec("DELETE FROM sso_spent_tokens").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("INSERT INTO sso_spent_tokens").WillReturnError(boom)
	_, err = sb.Spend(ctx, "k", time.Now().Add(time.Hour))
	require.Error(t, err)

	mock.ExpectExec("DELETE FROM sso_spent_tokens").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("INSERT INTO sso_spent_tokens").WillReturnResult(sqlmock.NewErrorResult(boom))
	_, err = sb.Spend(ctx, "k", time.Now().Add(time.Hour))
	require.Error(t, err)

	// TurnJournal TakeInterrupted: scan err, rows err, clear err.
	tj := &TurnJournal{s: st}
	mock.ExpectQuery("SELECT sender, preview").WillReturnRows(sqlmock.NewRows([]string{"s", "p", "a"}).AddRow(nil, "p", "2026"))
	_, err = tj.TakeInterrupted(ctx, "slack")
	require.Error(t, err)

	mock.ExpectQuery("SELECT sender, preview").WillReturnRows(sqlmock.NewRows([]string{"s", "p", "a"}).AddRow("u", "p", "2026").RowError(0, boom))
	_, err = tj.TakeInterrupted(ctx, "slack")
	require.Error(t, err)

	mock.ExpectQuery("SELECT sender, preview").WillReturnRows(sqlmock.NewRows([]string{"s", "p", "a"}).AddRow("u", "p", "2026-01-01T00:00:00Z"))
	mock.ExpectExec("DELETE FROM turns_inflight").WillReturnError(boom)
	_, err = tj.TakeInterrupted(ctx, "slack")
	require.Error(t, err)

	// ReliabilitySampleStore LoadSince: scan err, rows err.
	rs := &ReliabilitySampleStore{db: db}
	mock.ExpectQuery("SELECT at, dimension").WillReturnRows(sqlmock.NewRows([]string{"a", "d", "s", "v", "sid", "b", "m"}).AddRow("2026", "safety", "turn", "not-float", "", "", ""))
	_, err = rs.LoadSince(ctx, time.Now().Add(-time.Hour))
	require.Error(t, err)

	mock.ExpectQuery("SELECT at, dimension").WillReturnRows(
		sqlmock.NewRows([]string{"a", "d", "s", "v", "sid", "b", "m"}).AddRow(time.Now().UTC().Format(time.RFC3339Nano), "safety", "turn", 1.0, "", "", "").RowError(0, boom))
	_, err = rs.LoadSince(ctx, time.Now().Add(-time.Hour))
	require.Error(t, err)

	// Migrate helpers: ensureVersion err, eachPayload err, rewriteKeys err, verify err.
	mock.ExpectQuery("PRAGMA user_version").WillReturnError(boom)
	require.Error(t, st.ensureVersion(ctx))

	mock.ExpectQuery("SELECT id, payload, sender").WillReturnError(boom)
	require.Error(t, eachPayload(ctx, db, func(string, *model.Session) error { return nil }))

	mock.ExpectQuery("SELECT id, payload, sender").WillReturnRows(sqlmock.NewRows([]string{"id", "p", "s"}).AddRow(nil, "{}", ""))
	require.Error(t, eachPayload(ctx, db, func(string, *model.Session) error { return nil }))

	conn, err := db.Conn(ctx)
	require.NoError(t, err)
	defer func() { _ = conn.Close() }() //nolint:errcheck // test cleanup
	mock.ExpectExec("UPDATE sessions SET sender").WillReturnError(boom)
	require.Error(t, rewriteKeys(ctx, conn, map[string]string{"old": "new"}))

	mock.ExpectQuery("SELECT payload, head").WillReturnError(boom)
	require.Error(t, verify(ctx, conn, map[string][]byte{"s1": []byte(`{}`)}))
}

func TestSQLMock_MigrateHelpers(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("boom")
	db, mock := newSQLMockDB(t)
	conn, err := db.Conn(ctx)
	require.NoError(t, err)
	defer func() { _ = conn.Close() }() //nolint:errcheck // test cleanup

	// planKeys: probe err, list err, scan err, rows err.
	var rep MigrateReport
	mock.ExpectQuery("pragma_table_info").WillReturnError(boom)
	_, err = planKeys(ctx, db, nil, &rep)
	require.Error(t, err)

	mock.ExpectQuery("pragma_table_info").WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(1))
	mock.ExpectQuery("SELECT DISTINCT jid").WillReturnError(boom)
	_, err = planKeys(ctx, db, nil, &rep)
	require.Error(t, err)

	mock.ExpectQuery("pragma_table_info").WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(0))
	mock.ExpectQuery("SELECT DISTINCT jid").WillReturnRows(sqlmock.NewRows([]string{"j"}).AddRow(nil))
	_, err = planKeys(ctx, db, nil, &rep)
	require.Error(t, err)

	mock.ExpectQuery("pragma_table_info").WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(0))
	mock.ExpectQuery("SELECT DISTINCT jid").WillReturnRows(sqlmock.NewRows([]string{"j"}).AddRow("slack:u1").RowError(0, boom))
	_, err = planKeys(ctx, db, nil, &rep)
	require.Error(t, err)

	// eachPayload: query err, scan err, rows err.
	mock.ExpectQuery("SELECT id, payload FROM sessions").WillReturnError(boom)
	require.Error(t, eachPayload(ctx, db, func(string, *model.Session) error { return nil }))
	mock.ExpectQuery("SELECT id, payload FROM sessions").WillReturnRows(sqlmock.NewRows([]string{"id", "p"}).AddRow(nil, "{}"))
	require.Error(t, eachPayload(ctx, db, func(string, *model.Session) error { return nil }))
	mock.ExpectQuery("SELECT id, payload FROM sessions").WillReturnRows(sqlmock.NewRows([]string{"id", "p"}).AddRow("s1", "{}").RowError(0, boom))
	require.Error(t, eachPayload(ctx, db, func(string, *model.Session) error { return nil }))

	// splitPayloads: message insert err, session update err.
	payloadWithMsg := `{"id":"s1","messages":[{"role":"user","content":[{"kind":"text","text":"hi"}]}]}`
	mock.ExpectQuery("SELECT id, payload FROM sessions").WillReturnRows(sqlmock.NewRows([]string{"id", "p"}).AddRow("s1", payloadWithMsg))
	mock.ExpectExec("INSERT INTO session_messages").WillReturnError(boom)
	_, err = splitPayloads(ctx, conn, &rep)
	require.Error(t, err)

	mock.ExpectQuery("SELECT id, payload FROM sessions").WillReturnRows(sqlmock.NewRows([]string{"id", "p"}).AddRow("s1", payloadWithMsg))
	mock.ExpectExec("INSERT INTO session_messages").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE sessions SET payload").WillReturnError(boom)
	_, err = splitPayloads(ctx, conn, &rep)
	require.Error(t, err)

	// rewriteKeys: jid_sessions error (not "no such table").
	mock.ExpectExec("UPDATE sessions SET sender").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("UPDATE jid_sessions SET jid").WillReturnError(boom)
	require.Error(t, rewriteKeys(ctx, conn, map[string]string{"old": "slack:old"}))

	// verify: message mismatch, verify senders query err, scan err, unprefixed sender.
	mock.ExpectQuery("SELECT payload, head").WillReturnRows(sqlmock.NewRows([]string{"p", "h", "b", "s"}).AddRow(`{"id":"s1"}`, `[]`, 0, "slack:u1"))
	mock.ExpectQuery("SELECT message FROM session_messages").WillReturnRows(sqlmock.NewRows([]string{"m"}))
	require.Error(t, verify(ctx, conn, map[string][]byte{"s1": []byte(`[{"role":"user"}]`)}))

	mock.ExpectQuery("SELECT DISTINCT sender").WillReturnError(boom)
	require.Error(t, verify(ctx, conn, nil))

	mock.ExpectQuery("SELECT DISTINCT sender").WillReturnRows(sqlmock.NewRows([]string{"s"}).AddRow(nil))
	require.Error(t, verify(ctx, conn, nil))

	mock.ExpectQuery("SELECT DISTINCT sender").WillReturnRows(sqlmock.NewRows([]string{"s"}).AddRow("bare-sender"))
	require.Error(t, verify(ctx, conn, nil))

	// backup: VACUUM INTO error.
	mock.ExpectExec("VACUUM INTO").WillReturnError(boom)
	_, err = backup(ctx, db, t.TempDir()+"/s.db", "pre-v2", time.Now())
	require.Error(t, err)
}
