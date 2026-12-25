//go:build no_postgres

package postgres

import (
	"context"
	"errors"
	"log/slog"
	"time"

	sqlitestore "github.com/sebastienrousseau/rousseau-agent/internal/state/sqlite"
)

// ErrNeedsMigration mirrors the standard Postgres migration sentinel.
var ErrNeedsMigration = sqlitestore.ErrNeedsMigration

var errCompiledOut = errors.New("postgres: PostgreSQL driver compiled out under -tags=no_postgres")

// PoolConfig mirrors the standard Postgres pool configuration.
type PoolConfig struct {
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// MigrateOptions mirrors the Postgres migration options.
type MigrateOptions struct {
	DryRun      bool
	Map         map[string]string
	BackupTaken bool
}

// MigrateReport and DownReport alias SQLite migration types.
type (
	MigrateReport = sqlitestore.MigrateReport
	DownReport    = sqlitestore.DownReport
)

// Store and extension store stubs satisfy the same interfaces as the full driver.
type (
	Store              struct{ *sqlitestore.Store }
	CronStore          struct{ *sqlitestore.CronStore }
	SessionCostStore   struct{ *sqlitestore.SessionCostStore }
	IdentityStore      struct{ *sqlitestore.IdentityStore }
	JIDMap             struct{ *sqlitestore.JIDMap }
	ClaudeSessionCache struct {
		*sqlitestore.ClaudeSessionCache
	}
	ReliabilitySampleStore struct {
		*sqlitestore.ReliabilitySampleStore
	}
	TurnJournal     struct{ *sqlitestore.TurnJournal }
	AuditChainState struct{ *sqlitestore.AuditChainState }
	SCIMStore       struct{ *sqlitestore.SCIMStore }
	SSOBindings     struct{ *sqlitestore.SSOBindings }
	OAuthTokens     struct{ *sqlitestore.OAuthTokens }
)

// Open returns errCompiledOut.
func Open(_ context.Context, _ string) (*Store, error) { return nil, errCompiledOut }

// OpenWithPool returns errCompiledOut.
func OpenWithPool(_ context.Context, _ string, _ PoolConfig) (*Store, error) {
	return nil, errCompiledOut
}

// Migrate returns errCompiledOut.
func Migrate(_ context.Context, _ string, _ MigrateOptions) (MigrateReport, error) {
	return MigrateReport{}, errCompiledOut
}

// MigrateDown returns errCompiledOut.
func MigrateDown(_ context.Context, _ string, _ bool) (DownReport, error) {
	return DownReport{}, errCompiledOut
}

func NewCronStore(_ context.Context, _ *Store) (*CronStore, error) { return nil, errCompiledOut }
func NewSessionCostStore(_ context.Context, _ *Store) (*SessionCostStore, error) {
	return nil, errCompiledOut
}
func NewIdentityStore(_ context.Context, _ *Store) (*IdentityStore, error) {
	return nil, errCompiledOut
}
func NewJIDMap(_ context.Context, _ *Store) (*JIDMap, error) { return nil, errCompiledOut }
func NewClaudeSessionCache(_ context.Context, _ *Store) (*ClaudeSessionCache, error) {
	return nil, errCompiledOut
}
func NewReliabilitySampleStore(_ context.Context, _ *Store, _ *slog.Logger) (*ReliabilitySampleStore, error) {
	return nil, errCompiledOut
}
func NewTurnJournal(_ context.Context, _ *Store) (*TurnJournal, error) { return nil, errCompiledOut }
func NewAuditChainState(_ context.Context, _ *Store) (*AuditChainState, error) {
	return nil, errCompiledOut
}
func NewSCIMStore(_ context.Context, _ *Store) (*SCIMStore, error)     { return nil, errCompiledOut }
func NewSSOBindings(_ context.Context, _ *Store) (*SSOBindings, error) { return nil, errCompiledOut }
func NewOAuthTokens(_ context.Context, _ *Store) (*OAuthTokens, error) { return nil, errCompiledOut }
