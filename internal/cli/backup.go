package cli

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
	_ "modernc.org/sqlite" // register sqlite driver for VACUUM INTO backup
)

func newBackupCmd(opts *Options) *cobra.Command {
	var outPath string
	cmd := &cobra.Command{
		Use:   "backup",
		Short: "Create a consistent backup of the session store",
		Long:  "Writes a consistent SQLite backup using VACUUM INTO, or prints a pg_dump command for Postgres stores.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runBackup(cmd.Context(), cmd.OutOrStdout(), opts, outPath)
		},
	}
	cmd.Flags().StringVar(&outPath, "out", "", "destination backup file path (default: <state.path>.backup-<timestamp>)")
	return cmd
}

func newRestoreCmd(opts *Options) *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "restore <backup-file>",
		Short: "Restore a SQLite session store from a backup file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runRestore(cmd.OutOrStdout(), opts, args[0], force)
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "overwrite an existing destination database")
	return cmd
}

func runBackup(ctx context.Context, w io.Writer, opts *Options, outPath string) error {
	if opts == nil || opts.Config == nil {
		return needsOperator(errors.New("backup: no config loaded"))
	}
	st := opts.Config.State
	if strings.EqualFold(st.Driver, "postgres") {
		_, _ = fmt.Fprintf(w, "pg_dump --format=custom --file=rousseau-backup.dump %q\n", st.DSN) //nolint:errcheck // CLI output
		return nil
	}
	src := st.Path
	if src == "" || src == ":memory:" {
		return needsOperator(errors.New("backup: sqlite state.path must be a file path"))
	}
	if outPath == "" {
		outPath = fmt.Sprintf("%s.backup-%s", src, time.Now().UTC().Format("20060102T150405Z"))
	}
	if err := sqliteVacuumBackup(ctx, src, outPath); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(w, "backup written to %s\n", outPath) //nolint:errcheck // CLI output
	return nil
}

func sqliteVacuumBackup(ctx context.Context, src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return fmt.Errorf("backup: create destination dir: %w", err)
	}
	db, err := sql.Open("sqlite", src)
	if err != nil {
		return fmt.Errorf("backup: open source: %w", err)
	}
	defer db.Close() //nolint:errcheck // read-only backup handle
	escaped := strings.ReplaceAll(dst, "'", "''")
	if _, err := db.ExecContext(ctx, fmt.Sprintf("VACUUM INTO '%s'", escaped)); err != nil {
		return fmt.Errorf("backup: vacuum into %s: %w", dst, err)
	}
	return os.Chmod(dst, 0o600)
}

func runRestore(w io.Writer, opts *Options, src string, force bool) error {
	if opts == nil || opts.Config == nil {
		return needsOperator(errors.New("restore: no config loaded"))
	}
	if strings.EqualFold(opts.Config.State.Driver, "postgres") {
		return needsOperator(errors.New("restore: use pg_restore for postgres stores"))
	}
	dst := opts.Config.State.Path
	if dst == "" || dst == ":memory:" {
		return needsOperator(errors.New("restore: sqlite state.path must be a file path"))
	}
	if !force {
		if _, err := os.Stat(dst); err == nil {
			return needsOperator(fmt.Errorf("restore: %s already exists (pass --force to overwrite)", dst))
		}
	}
	if err := copyFileAtomic(src, dst); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(w, "restored %s to %s\n", src, dst) //nolint:errcheck // CLI output
	return nil
}

func copyFileAtomic(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("restore: open backup: %w", err)
	}
	defer in.Close() //nolint:errcheck // read handle
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return fmt.Errorf("restore: create dir: %w", err)
	}
	tmp := dst + ".restore.tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("restore: create temp file: %w", err)
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()    //nolint:errcheck // best-effort cleanup on copy error
		_ = os.Remove(tmp) //nolint:errcheck // best-effort cleanup on copy error
		return fmt.Errorf("restore: copy backup: %w", err)
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmp) //nolint:errcheck // best-effort cleanup on close error
		return fmt.Errorf("restore: close temp file: %w", err)
	}
	return os.Rename(tmp, dst)
}
