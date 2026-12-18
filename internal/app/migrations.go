package app

import (
	"fmt"
	"log/slog"

	database "github.com/neosy/elengrab/db"
	iconfig "github.com/neosy/elengrab/internal/config"
	"github.com/neosy/elengrab/internal/ports/persistence"
	sqliterep "github.com/neosy/elengrab/internal/repository/sqlite"
)

// applyMigrations applies the necessary database migrations for the SQLite databases.
func applyMigrations(
	logger *slog.Logger,
	cfg *iconfig.Config,
	dbEntries []persistence.DBEntry,
) error {
	sqliteDir := absPath(cfg.Elengrab.RootDir, cfg.SQLite.DataDir)
	backupsDir := absPath(cfg.Elengrab.RootDir, cfg.SQLite.BackupsDir)

	defaultConfig := &database.MigrationConfig{
		SQLiteDir:       sqliteDir,
		BackupsDir:      backupsDir,
		NoTxWrap:        false,
		ResolveSourceDB: false,
	}

	for _, e := range dbEntries {
		config := defaultConfig

		if e.DBName() == sqliterep.MediaSchema.DBName() {
			config = &database.MigrationConfig{
				SQLiteDir:       sqliteDir,
				BackupsDir:      backupsDir,
				NoTxWrap:        true,
				ResolveSourceDB: true,
			}
		}

		migration := database.NewMigrations(logger, e, config)
		if err := migration.ApplyMigrations(); err != nil {
			logger.Error(fmt.Sprintf("Failed to migration SQLite database: %v", e.DBName()), "error", err)
			return err
		}
	}

	return nil
}
