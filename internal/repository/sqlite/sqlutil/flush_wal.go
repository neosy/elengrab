package sqlutil

import "database/sql"

// flushWAL flushes all WAL changes into the main SQLite database file.
func FlushWAL(db *sql.DB) error {
	_, err := db.Exec("PRAGMA wal_checkpoint(FULL);")
	return err
}

// flushAndTruncateWAL flushes all WAL changes and truncates the WAL file.
func FlushAndTruncateWAL(db *sql.DB) error {
	_, err := db.Exec("PRAGMA wal_checkpoint(TRUNCATE);")
	return err
}
