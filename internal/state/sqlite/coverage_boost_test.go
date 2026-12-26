// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: Apache-2.0 OR MIT

package sqlite

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sebastienrousseau/rousseau-agent/internal/auth/scim"
	"github.com/sebastienrousseau/rousseau-agent/internal/auth/sso"
	"github.com/sebastienrousseau/rousseau-agent/internal/model"
	"github.com/sebastienrousseau/rousseau-agent/internal/reliability"
)

func TestSCIMStore_ErrorAndHelperPaths(t *testing.T) {
	ctx := context.Background()
	st, err := Open(ctx, filepath.Join(t.TempDir(), "scim.db"))
	require.NoError(t, err)
	sc, err := NewSCIMStore(ctx, st)
	require.NoError(t, err)

	// Pure helper branches.
	_, err = unmarshalUser("{not-json")
	require.Error(t, err)
	_, err = unmarshalGroup("{not-json")
	require.Error(t, err)
	assert.False(t, isUniqueViolation(nil))
	assert.False(t, contains("abc", "xyz"))
	assert.True(t, contains("hello world", "world"))

	// Create user u1 first so FK passes, and test empty member ref skip + FK failure.
	_, err = sc.CreateUser(ctx, scim.User{ID: "u1", UserName: "bob"})
	require.NoError(t, err)
	_, err = sc.CreateGroup(ctx, scim.Group{
		ID:          "g1",
		DisplayName: "ops",
		Members:     []scim.Ref{{Value: ""}, {Value: "u1"}},
	})
	require.NoError(t, err)
	_, err = sc.CreateGroup(ctx, scim.Group{
		ID:          "g-fk",
		DisplayName: "bad-fk",
		Members:     []scim.Ref{{Value: "no-such-user"}},
	})
	require.Error(t, err)

	// Empty userID returns nil without querying.
	groups, err := sc.UserGroupNames(ctx, "")
	require.NoError(t, err)
	assert.Nil(t, groups)

	// Corrupt JSON row in scim_users / scim_groups surfaces unmarshal error.
	_, err = st.db.ExecContext(ctx, `INSERT INTO scim_users (id, user_name, external_id, body, created_at, updated_at) VALUES ('bad-u','bad','ext-bad','{bad','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`)
	require.NoError(t, err)
	_, err = sc.GetUser(ctx, "bad-u")
	require.Error(t, err)
	_, _, err = sc.ListUsers(ctx, "", 1, 10)
	require.Error(t, err)
	_, err = sc.LookupUserByExternalID(ctx, "ext-bad")
	require.Error(t, err)

	_, err = st.db.ExecContext(ctx, `INSERT INTO scim_groups (id, display_name, body, created_at, updated_at) VALUES ('bad-g','bad','{bad','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`)
	require.NoError(t, err)
	_, err = sc.GetGroup(ctx, "bad-g")
	require.Error(t, err)
	_, _, err = sc.ListGroups(ctx, "", 1, 10)
	require.Error(t, err)

	// Drop scim_group_members to hit member insert/clear errors inside tx.
	_, err = st.db.ExecContext(ctx, `DROP TABLE scim_group_members`)
	require.NoError(t, err)
	_, err = sc.CreateGroup(ctx, scim.Group{ID: "g2", DisplayName: "eng", Members: []scim.Ref{{Value: "u1"}}})
	require.Error(t, err)
	_, err = sc.ReplaceGroup(ctx, "g1", scim.Group{ID: "g1", DisplayName: "ops2", Members: []scim.Ref{{Value: "u2"}}})
	require.Error(t, err)

	// Closed DB hits query/exec errors across every SCIM method.
	require.NoError(t, st.Close())
	_, err = NewSCIMStore(ctx, st)
	require.Error(t, err)
	_, err = sc.CreateUser(ctx, scim.User{ID: "u2", UserName: "alice"})
	require.Error(t, err)
	_, err = sc.GetUser(ctx, "u2")
	require.Error(t, err)
	_, _, err = sc.ListUsers(ctx, "", 1, 10)
	require.Error(t, err)
	_, err = sc.ReplaceUser(ctx, "u2", scim.User{ID: "u2", UserName: "alice"})
	require.Error(t, err)
	require.Error(t, sc.DeleteUser(ctx, "u2"))
	_, err = sc.CreateGroup(ctx, scim.Group{ID: "g3", DisplayName: "dev"})
	require.Error(t, err)
	_, err = sc.GetGroup(ctx, "g3")
	require.Error(t, err)
	_, _, err = sc.ListGroups(ctx, "", 1, 10)
	require.Error(t, err)
	_, err = sc.ReplaceGroup(ctx, "g3", scim.Group{ID: "g3", DisplayName: "dev"})
	require.Error(t, err)
	require.Error(t, sc.DeleteGroup(ctx, "g3"))
	_, err = sc.LookupUserByExternalID(ctx, "ext-1")
	require.Error(t, err)
	_, err = sc.UserGroupNames(ctx, "u1")
	require.Error(t, err)
	_, _, err = sc.Count(ctx)
	require.Error(t, err)
}

func TestSSOBindings_ErrorAndCorruptPaths(t *testing.T) {
	ctx := context.Background()
	st, err := Open(ctx, filepath.Join(t.TempDir(), "sso.db"))
	require.NoError(t, err)
	b, err := NewSSOBindings(ctx, st)
	require.NoError(t, err)

	// Corrupt JSON identity stored in sso_bindings.
	future := time.Now().Add(time.Hour).UTC().Format("2006-01-02T15:04:05.000Z")
	_, err = st.db.ExecContext(ctx,
		`INSERT INTO sso_bindings (transport, external_id, identity, bound_at, expires_at) VALUES ('slack','u1','{bad',?,?)`,
		future, future)
	require.NoError(t, err)
	_, _, err = b.Lookup(ctx, "slack", "u1")
	require.Error(t, err)

	// Closed DB hits every error branch.
	require.NoError(t, st.Close())
	_, err = NewSSOBindings(ctx, st)
	require.Error(t, err)
	require.Error(t, b.Bind(ctx, "slack", "u1", sso.Identity{Subject: "s"}, time.Now().Add(time.Hour)))
	_, _, err = b.Lookup(ctx, "slack", "u1")
	require.Error(t, err)
	require.Error(t, b.Unbind(ctx, "slack", "u1"))
	_, err = b.Count(ctx)
	require.Error(t, err)
	_, err = b.Spend(ctx, "tok-1", time.Now().Add(time.Hour))
	require.Error(t, err)
}

func TestReliabilityCronTurnsAndStore_ErrorPaths(t *testing.T) {
	ctx := context.Background()
	st, err := Open(ctx, filepath.Join(t.TempDir(), "misc.db"))
	require.NoError(t, err)

	rel, err := NewReliabilitySampleStore(ctx, st, nil)
	require.NoError(t, err)
	var nilRel *ReliabilitySampleStore
	nilRel.Record(reliability.Sample{Dimension: reliability.DimSafety, SubMetric: "turn", Value: 1})

	// Insert one bad-timestamp row and one bad-metadata row to cover recovery branches.
	_, err = st.db.ExecContext(ctx,
		`INSERT INTO reliability_samples (at, dimension, sub_metric, value, session_id, bucket, metadata) VALUES ('not-a-time','safety','turn',1,'s1','','')`)
	require.NoError(t, err)
	nowStr := time.Now().UTC().Format(time.RFC3339Nano)
	_, err = st.db.ExecContext(ctx,
		`INSERT INTO reliability_samples (at, dimension, sub_metric, value, session_id, bucket, metadata) VALUES (?,'safety','turn',1,'s1','','{bad-meta')`,
		nowStr)
	require.NoError(t, err)

	samples, err := rel.LoadSince(ctx, time.Now().Add(-time.Hour))
	require.NoError(t, err)
	require.Len(t, samples, 1)
	assert.Nil(t, samples[0].Metadata)

	cs, err := NewCronStore(ctx, st)
	require.NoError(t, err)
	tj, err := NewTurnJournal(ctx, st)
	require.NoError(t, err)

	// Drop cron_leases to hit exec error inside TryAcquireLease tx.
	_, err = st.db.ExecContext(ctx, `DROP TABLE cron_leases`)
	require.NoError(t, err)
	_, err = cs.TryAcquireLease(ctx, "j1", time.Now(), time.Minute)
	require.Error(t, err)

	// Corrupt session message JSON and head JSON to cover loadSession error branches.
	sess := model.NewSession("ok")
	sess.Sender = "slack:u1"
	sess.Messages = []model.Message{model.NewUserText("hello")}
	require.NoError(t, st.Save(ctx, sess))
	_, err = st.db.ExecContext(ctx, `UPDATE session_messages SET message = '{bad-json' WHERE session_id = ?`, sess.ID)
	require.NoError(t, err)
	_, err = st.Load(ctx, sess.ID)
	require.Error(t, err)

	_, err = st.db.ExecContext(ctx, `UPDATE sessions SET head = '{bad-head' WHERE id = ?`, sess.ID)
	require.NoError(t, err)
	_, err = st.Load(ctx, sess.ID)
	require.Error(t, err)

	// ensureSenderColumn & ensureColumn error paths on closed DB.
	require.NoError(t, st.Close())
	require.Error(t, ensureSenderColumn(ctx, st.db))
	require.Error(t, ensureColumn(ctx, st.db, "head", "ALTER TABLE sessions ADD COLUMN head TEXT"))
	_, err = NewReliabilitySampleStore(ctx, st, nil)
	require.Error(t, err)
	rel.Record(reliability.Sample{Dimension: reliability.DimSafety, SubMetric: "turn", Value: 1})
	_, err = rel.LoadSince(ctx, time.Now().Add(-time.Hour))
	require.Error(t, err)
	_, err = rel.PruneBefore(ctx, time.Now())
	require.Error(t, err)

	_, err = cs.TryAcquireLease(ctx, "j1", time.Now(), time.Minute)
	require.Error(t, err)

	_, err = NewTurnJournal(ctx, st)
	require.Error(t, err)
	require.Error(t, tj.Begin(ctx, "slack", "u1", "hi"))
	require.Error(t, tj.End(ctx, "slack", "u1"))
	_, err = tj.TakeInterrupted(ctx, "slack")
	require.Error(t, err)

	_, err = st.ListBySender(ctx, "slack:u1", 10)
	require.Error(t, err)
	_, err = st.SenderKeys(ctx, "u1")
	require.Error(t, err)
	_, err = st.EraseSender(ctx, "slack:u1")
	require.Error(t, err)
	require.Error(t, st.Save(ctx, sess))

	// Invalid path to Open.
	_, err = Open(ctx, "/dev/null/impossible/state.db")
	require.Error(t, err)
}

func TestMigrate_ErrorAndEdgePaths(t *testing.T) {
	ctx := context.Background()
	_, err := Migrate(ctx, filepath.Join(t.TempDir(), "missing.db"), MigrateOptions{})
	require.Error(t, err)

	_, err = MigrateDown(ctx, filepath.Join(t.TempDir(), "missing.db"), nil)
	require.Error(t, err)

	// Legacy v1 DB with corrupt JSON payload surfaces split/verify errors cleanly.
	dbPath := filepath.Join(t.TempDir(), "corrupt-v1.db")
	st, err := Open(ctx, dbPath)
	require.NoError(t, err)
	_, err = st.db.ExecContext(ctx, `PRAGMA user_version = 1; DROP TABLE session_messages;`)
	require.NoError(t, err)
	_, err = st.db.ExecContext(ctx, `INSERT INTO sessions (id, title, payload, created_at, updated_at, sender) VALUES ('s1','t','{not-json','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z','telegram:1')`)
	require.NoError(t, err)
	require.NoError(t, st.Close())

	_, err = Migrate(ctx, dbPath, MigrateOptions{})
	require.Error(t, err)
}
