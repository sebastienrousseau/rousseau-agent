package cli

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/sebastienrousseau/rousseau-agent/internal/agent"
	"github.com/sebastienrousseau/rousseau-agent/internal/config"
	"github.com/sebastienrousseau/rousseau-agent/internal/state"
	pgstore "github.com/sebastienrousseau/rousseau-agent/internal/state/postgres"
	sqlitestore "github.com/sebastienrousseau/rousseau-agent/internal/state/sqlite"
)

// openStore dispatches to the driver named in cfg.Driver. Empty
// driver defaults to sqlite so existing single-replica installs
// keep working with no config change. Postgres requires cfg.DSN;
// misconfiguration is surfaced at Open time (fail-fast) rather
// than deferred to the first Save.
func openStore(ctx context.Context, cfg config.StateConfig) (state.Store, error) {
	driver := cfg.Driver
	if driver == "" {
		driver = "sqlite"
	}
	switch driver {
	case "sqlite":
		return openSQLiteStore(ctx, cfg)
	case "postgres":
		return openPostgresStore(ctx, cfg)
	default:
		return nil, fmt.Errorf("unknown state driver %q (want \"sqlite\" or \"postgres\")", driver)
	}
}

func openSQLiteStore(ctx context.Context, cfg config.StateConfig) (state.Store, error) {
	path := cfg.Path
	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("resolve home: %w", err)
		}
		path = filepath.Join(home, ".local", "share", "rousseau", "sessions.db")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("create state dir: %w", err)
	}
	st, err := sqlitestore.Open(ctx, path)
	if errors.Is(err, sqlitestore.ErrNeedsMigration) && cfg.AutoMigrate {
		rep, merr := sqlitestore.Migrate(ctx, path, sqlitestore.MigrateOptions{})
		if merr != nil {
			return nil, needsOperator(fmt.Errorf("state.auto_migrate: %w", merr))
		}
		slog.Default().Info("state.migrated", "from", rep.FromVersion, "to", rep.ToVersion,
			"sessions", rep.Sessions, "messages", rep.Messages, "keys", len(rep.Keys), "backup", rep.Backup)
		st, err = sqlitestore.Open(ctx, path)
	}
	if errors.Is(err, sqlitestore.ErrNeedsMigration) {
		return nil, needsOperator(err)
	}
	return st, err
}

func openPostgresStore(ctx context.Context, cfg config.StateConfig) (state.Store, error) {
	if cfg.DSN == "" {
		return nil, fmt.Errorf("state driver=postgres requires state.dsn (e.g. postgres://user:pass@host:5432/db?sslmode=require)")
	}
	st, err := pgstore.OpenWithPool(ctx, cfg.DSN, pgstore.PoolConfig{
		MaxOpenConns:    cfg.Postgres.MaxOpenConns,
		MaxIdleConns:    cfg.Postgres.MaxIdleConns,
		ConnMaxLifetime: cfg.Postgres.ConnMaxLifetime,
	})
	if errors.Is(err, pgstore.ErrNeedsMigration) {
		return nil, needsOperator(err)
	}
	return st, err
}

func loadOrCreateSession(ctx context.Context, store state.Store, id, title string) (*agent.Session, error) {
	if id != "" {
		sess, err := store.Load(ctx, id)
		if err != nil {
			return nil, err
		}
		return sess, nil
	}
	if title == "" {
		title = "chat " + time.Now().UTC().Format("2006-01-02 15:04")
	}
	sess := agent.NewSession(title)
	if err := store.Save(ctx, sess); err != nil {
		return nil, err
	}
	return sess, nil
}

func systemPrompt(override string) string {
	if override != "" {
		return override
	}
	return `You are rousseau, a careful, concise coding assistant running in a terminal.
When you need to inspect the filesystem or run commands, prefer the smallest tool that answers the question.
Never fabricate file contents; use the read tool. Never invent shell output; use the bash tool.
When you finish a turn, summarise what changed and what the user should verify.`
}
