//go:build !no_postgres

// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: Apache-2.0 OR MIT

package postgres

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sebastienrousseau/rousseau-agent/internal/identity"
)

func TestSQLMock_IdentityStore(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("boom")
	st, mock := newMockStore(t)
	now := time.Now().UTC()

	mock.ExpectExec("CREATE TABLE IF NOT EXISTS identities").WillReturnError(boom)
	_, err := NewIdentityStore(ctx, st)
	require.Error(t, err)
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS identities").WillReturnResult(sqlmock.NewResult(0, 0))
	is, err := NewIdentityStore(ctx, st)
	require.NoError(t, err)

	// Resolve: not found, error, found.
	mock.ExpectQuery("SELECT identity_id FROM identity_handles").WillReturnError(sql.ErrNoRows)
	_, err = is.Resolve(ctx, "slack", "u1")
	require.ErrorIs(t, err, identity.ErrNotLinked)

	mock.ExpectQuery("SELECT identity_id FROM identity_handles").WillReturnError(boom)
	_, err = is.Resolve(ctx, "slack", "u1")
	require.Error(t, err)

	mock.ExpectQuery("SELECT identity_id FROM identity_handles").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("id-1"))
	gotID, err := is.Resolve(ctx, "slack", "u1")
	require.NoError(t, err)
	assert.Equal(t, identity.ID("id-1"), gotID)

	// Provision: existing returns immediately; new runs tx (happy + begin/insert/handle/commit errors).
	mock.ExpectQuery("SELECT identity_id FROM identity_handles").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("id-1"))
	gotID, err = is.Provision(ctx, "slack", "u1", "Alice")
	require.NoError(t, err)
	assert.Equal(t, identity.ID("id-1"), gotID)

	mock.ExpectQuery("SELECT identity_id FROM identity_handles").WillReturnError(sql.ErrNoRows)
	mock.ExpectBegin().WillReturnError(boom)
	_, err = is.Provision(ctx, "slack", "u2", "Bob")
	require.Error(t, err)

	mock.ExpectQuery("SELECT identity_id FROM identity_handles").WillReturnError(sql.ErrNoRows)
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO identities").WillReturnError(boom)
	mock.ExpectRollback()
	_, err = is.Provision(ctx, "slack", "u2", "Bob")
	require.Error(t, err)

	mock.ExpectQuery("SELECT identity_id FROM identity_handles").WillReturnError(sql.ErrNoRows)
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO identities").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("INSERT INTO identity_handles").WillReturnError(boom)
	mock.ExpectRollback()
	_, err = is.Provision(ctx, "slack", "u2", "Bob")
	require.Error(t, err)

	mock.ExpectQuery("SELECT identity_id FROM identity_handles").WillReturnError(sql.ErrNoRows)
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO identities").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("INSERT INTO identity_handles").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit().WillReturnError(boom)
	_, err = is.Provision(ctx, "slack", "u2", "Bob")
	require.Error(t, err)

	mock.ExpectQuery("SELECT identity_id FROM identity_handles").WillReturnError(sql.ErrNoRows)
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO identities").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("INSERT INTO identity_handles").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	newID, err := is.Provision(ctx, "slack", "u2", "Bob")
	require.NoError(t, err)
	assert.NotEmpty(t, newID)

	// Get + HandlesFor: not found, error, handles error, happy path, scan/rows error.
	mock.ExpectQuery("SELECT primary_display").WillReturnError(sql.ErrNoRows)
	_, err = is.Get(ctx, "id-none")
	require.ErrorIs(t, err, identity.ErrIdentityNotFound)

	mock.ExpectQuery("SELECT primary_display").WillReturnError(boom)
	_, err = is.Get(ctx, "id-1")
	require.Error(t, err)

	mock.ExpectQuery("SELECT primary_display").WillReturnRows(sqlmock.NewRows([]string{"d", "c"}).AddRow("Alice", now))
	mock.ExpectQuery("SELECT transport, sender").WillReturnError(boom)
	_, err = is.Get(ctx, "id-1")
	require.Error(t, err)

	mock.ExpectQuery("SELECT transport, sender").WillReturnRows(sqlmock.NewRows([]string{"t", "s", "v"}).AddRow(nil, "u1", now))
	_, err = is.HandlesFor(ctx, "id-1")
	require.Error(t, err)

	mock.ExpectQuery("SELECT transport, sender").WillReturnRows(sqlmock.NewRows([]string{"t", "s", "v"}).AddRow("slack", "u1", now).RowError(0, boom))
	_, err = is.HandlesFor(ctx, "id-1")
	require.Error(t, err)

	// Link: missing identity, already linked same, already linked other, insert error, happy path.
	mock.ExpectQuery("SELECT primary_display").WillReturnError(sql.ErrNoRows)
	require.ErrorIs(t, is.Link(ctx, "id-none", "tg", "1"), identity.ErrIdentityNotFound)

	expectGetOK := func(id string) {
		mock.ExpectQuery("SELECT primary_display").WillReturnRows(sqlmock.NewRows([]string{"d", "c"}).AddRow("Alice", now))
		mock.ExpectQuery("SELECT transport, sender").WillReturnRows(sqlmock.NewRows([]string{"t", "s", "v"}).AddRow("slack", "u1", now))
	}

	expectGetOK("id-1")
	mock.ExpectQuery("SELECT identity_id FROM identity_handles").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("id-1"))
	require.NoError(t, is.Link(ctx, "id-1", "tg", "1"))

	expectGetOK("id-1")
	mock.ExpectQuery("SELECT identity_id FROM identity_handles").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("id-other"))
	require.ErrorIs(t, is.Link(ctx, "id-1", "tg", "1"), identity.ErrAlreadyLinked)

	expectGetOK("id-1")
	mock.ExpectQuery("SELECT identity_id FROM identity_handles").WillReturnError(sql.ErrNoRows)
	mock.ExpectExec("INSERT INTO identity_handles").WillReturnError(boom)
	require.Error(t, is.Link(ctx, "id-1", "tg", "1"))

	expectGetOK("id-1")
	mock.ExpectQuery("SELECT identity_id FROM identity_handles").WillReturnError(sql.ErrNoRows)
	mock.ExpectExec("INSERT INTO identity_handles").WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, is.Link(ctx, "id-1", "tg", "1"))

	// Unlink: exec error, rowsAffected error, 0 rows (ErrNotLinked), happy path.
	mock.ExpectExec("DELETE FROM identity_handles").WillReturnError(boom)
	require.Error(t, is.Unlink(ctx, "tg", "1"))
	mock.ExpectExec("DELETE FROM identity_handles").WillReturnResult(sqlmock.NewErrorResult(boom))
	require.Error(t, is.Unlink(ctx, "tg", "1"))
	mock.ExpectExec("DELETE FROM identity_handles").WillReturnResult(sqlmock.NewResult(0, 0))
	require.ErrorIs(t, is.Unlink(ctx, "tg", "1"), identity.ErrNotLinked)
	mock.ExpectExec("DELETE FROM identity_handles").WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, is.Unlink(ctx, "tg", "1"))
}

func TestSQLMock_EraseAndSenderKeys(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("boom")
	st, mock := newMockStore(t)

	// Empty sender rejected.
	_, err := st.EraseSender(ctx, "   ")
	require.Error(t, err)

	// EraseSender with namespaced key: happy path deleting session + all tables.
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id FROM sessions WHERE sender").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("s1"))
	mock.ExpectQuery("SELECT table_name FROM information_schema.tables").WillReturnRows(
		sqlmock.NewRows([]string{"table_name"}).
			AddRow("sessions").AddRow("session_messages").AddRow("jid_sessions").AddRow("identity_handles"))
	mock.ExpectExec("DELETE FROM session_messages").WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectExec("DELETE FROM jid_sessions").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("DELETE FROM sessions").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("DELETE FROM jid_sessions WHERE jid").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("DELETE FROM identity_handles WHERE transport").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	rep, err := st.EraseSender(ctx, "signal:+15551234567")
	require.NoError(t, err)
	assert.Equal(t, []string{"s1"}, rep.SessionIDs)

	// EraseIdleSessions + error paths (begin, list, tables, session exec, step exec, commit).
	mock.ExpectBegin().WillReturnError(boom)
	_, err = st.EraseIdleSessions(ctx, time.Now())
	require.Error(t, err)

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id FROM sessions WHERE updated_at").WillReturnError(boom)
	mock.ExpectRollback()
	_, err = st.EraseIdleSessions(ctx, time.Now())
	require.Error(t, err)

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id FROM sessions WHERE updated_at").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("s1"))
	mock.ExpectQuery("SELECT table_name FROM information_schema.tables").WillReturnError(boom)
	mock.ExpectRollback()
	_, err = st.EraseIdleSessions(ctx, time.Now())
	require.Error(t, err)

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id FROM sessions WHERE updated_at").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("s1"))
	mock.ExpectQuery("SELECT table_name FROM information_schema.tables").WillReturnRows(sqlmock.NewRows([]string{"t"}).AddRow("session_messages"))
	mock.ExpectExec("DELETE FROM session_messages").WillReturnError(boom)
	mock.ExpectRollback()
	_, err = st.EraseIdleSessions(ctx, time.Now())
	require.Error(t, err)

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id FROM sessions WHERE updated_at").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("s1"))
	mock.ExpectQuery("SELECT table_name FROM information_schema.tables").WillReturnRows(sqlmock.NewRows([]string{"t"}).AddRow("jid_sessions"))
	mock.ExpectExec("DELETE FROM jid_sessions").WillReturnError(boom)
	mock.ExpectRollback()
	_, err = st.EraseIdleSessions(ctx, time.Now())
	require.Error(t, err)

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id FROM sessions WHERE sender").WillReturnRows(sqlmock.NewRows([]string{"id"}))
	mock.ExpectQuery("SELECT table_name FROM information_schema.tables").WillReturnRows(sqlmock.NewRows([]string{"t"}).AddRow("jid_sessions"))
	mock.ExpectExec("DELETE FROM jid_sessions WHERE jid").WillReturnError(boom)
	mock.ExpectRollback()
	_, err = st.EraseSender(ctx, "bare-user")
	require.Error(t, err)

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id FROM sessions WHERE updated_at").WillReturnRows(sqlmock.NewRows([]string{"id"}))
	mock.ExpectQuery("SELECT table_name FROM information_schema.tables").WillReturnRows(sqlmock.NewRows([]string{"t"}))
	mock.ExpectCommit().WillReturnError(boom)
	_, err = st.EraseIdleSessions(ctx, time.Now())
	require.Error(t, err)

	// SenderKeys: existingTables err, query err, happy path with jid_sessions.
	mock.ExpectQuery("SELECT table_name FROM information_schema.tables").WillReturnError(boom)
	_, err = st.SenderKeys(ctx, "u1")
	require.Error(t, err)

	mock.ExpectQuery("SELECT table_name FROM information_schema.tables").WillReturnRows(sqlmock.NewRows([]string{"t"}).AddRow("jid_sessions"))
	mock.ExpectQuery("SELECT DISTINCT sender").WillReturnError(boom)
	_, err = st.SenderKeys(ctx, "u1")
	require.Error(t, err)

	mock.ExpectQuery("SELECT table_name FROM information_schema.tables").WillReturnRows(sqlmock.NewRows([]string{"t"}).AddRow("jid_sessions"))
	mock.ExpectQuery("SELECT DISTINCT sender").WillReturnRows(sqlmock.NewRows([]string{"k"}).AddRow("slack:u1").AddRow("other:u2"))
	keys, err := st.SenderKeys(ctx, "u1")
	require.NoError(t, err)
	assert.Equal(t, []string{"slack:u1"}, keys)
}
