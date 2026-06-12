package storage

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

func MigrateUp(db *pgxpool.Pool, migrationsPath string) error {
	ctx := context.Background()
	if err := ensureMigrationsTable(ctx, db); err != nil {
		return err
	}

	files, err := migrationFiles(migrationsPath, ".up.sql")
	if err != nil {
		return err
	}

	for _, file := range files {
		applied, err := migrationApplied(ctx, db, file.version)
		if err != nil {
			return err
		}
		if applied {
			continue
		}
		if err := applyMigration(ctx, db, file, true); err != nil {
			return err
		}
	}

	return nil
}

func MigrateDown(db *pgxpool.Pool, migrationsPath string) error {
	ctx := context.Background()
	if err := ensureMigrationsTable(ctx, db); err != nil {
		return err
	}

	files, err := migrationFiles(migrationsPath, ".down.sql")
	if err != nil {
		return err
	}
	sort.Sort(sort.Reverse(byVersion(files)))

	for _, file := range files {
		applied, err := migrationApplied(ctx, db, file.version)
		if err != nil {
			return err
		}
		if !applied {
			continue
		}
		if err := applyMigration(ctx, db, file, false); err != nil {
			return err
		}
	}

	return nil
}

type migrationFile struct {
	version string
	path    string
}

type byVersion []migrationFile

func (b byVersion) Len() int           { return len(b) }
func (b byVersion) Less(i, j int) bool { return b[i].version < b[j].version }
func (b byVersion) Swap(i, j int)      { b[i], b[j] = b[j], b[i] }

func ensureMigrationsTable(ctx context.Context, db *pgxpool.Pool) error {
	_, err := db.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)
	`)
	return err
}

func migrationApplied(ctx context.Context, db *pgxpool.Pool, version string) (bool, error) {
	var applied bool
	err := db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM schema_migrations
			WHERE version = $1
		)
	`, version).Scan(&applied)
	return applied, err
}

func applyMigration(ctx context.Context, db *pgxpool.Pool, file migrationFile, up bool) error {
	sql, err := os.ReadFile(file.path)
	if err != nil {
		return err
	}

	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	if _, err := tx.Exec(ctx, string(sql)); err != nil {
		return fmt.Errorf("apply migration %s: %w", filepath.Base(file.path), err)
	}

	if up {
		if _, err := tx.Exec(ctx, "INSERT INTO schema_migrations (version) VALUES ($1)", file.version); err != nil {
			return err
		}
	} else {
		if _, err := tx.Exec(ctx, "DELETE FROM schema_migrations WHERE version = $1", file.version); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func migrationFiles(path, suffix string) ([]migrationFile, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}

	var files []migrationFile
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), suffix) {
			continue
		}
		version, _, found := strings.Cut(entry.Name(), "_")
		if !found || version == "" {
			return nil, fmt.Errorf("migration %q must start with a version prefix", entry.Name())
		}
		files = append(files, migrationFile{
			version: version,
			path:    filepath.Join(path, entry.Name()),
		})
	}

	sort.Sort(byVersion(files))
	return files, nil
}
