package persistence

import (
	"context"
	"database/sql"
	"log/slog"

	"github.com/neosy/elengrab/internal/repository/sqlite/dbexec"
)

type DBEntry interface {
	Schema() DBSchema
	DB() *sql.DB
	DBName() string
	Locker() dbexec.WriteLocker
}

type DBSchema interface {
	DBName() string
	Path(dir string) string
	FileName() string
	TableNames() []string
	NewEntry(logger *slog.Logger, dbDir string) (DBEntry, error)
}

// Repositories is an interface that defines methods for interacting with databases.
type Repositories interface {
	Backup(dbName string, filePath string) error
	FlushWAL() error
	Schemas() []DBSchema
	StartupMaintenance(ctx context.Context) error
}
