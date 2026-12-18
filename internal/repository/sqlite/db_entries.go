package sqliterep

import (
	"log/slog"

	"github.com/neosy/elengrab/internal/ports/persistence"
	"github.com/neosy/elengrab/internal/repository/sqlite/sqlutil"
)

type schemaEntryPair struct {
	schema  persistence.DBSchema
	dbEntry *persistence.DBEntry
}

type dbEntries struct {
	Auth        persistence.DBEntry
	Main        persistence.DBEntry
	Media       persistence.DBEntry
	Link        persistence.DBEntry
	WatchEvent  persistence.DBEntry
	SearchIndex persistence.DBEntry
	Sharing     persistence.DBEntry

	list      []persistence.DBEntry
	byNameMap map[string]persistence.DBEntry
}

func (e *dbEntries) schemaEntryPairs() []schemaEntryPair {
	return []schemaEntryPair{
		{AuthSchema, &e.Auth},
		{MainSchema, &e.Main},
		{MediaSchema, &e.Media},
		{LinkSchema, &e.Link},
		{WatchEventSchema, &e.WatchEvent},
		{SearchIndexSchema, &e.SearchIndex},
		{SharingSchema, &e.Sharing},
	}
}

func NewDBEntries(logger *slog.Logger, dbDir string) (*dbEntries, error) {
	entries := &dbEntries{
		byNameMap: make(map[string]persistence.DBEntry),
	}

	schemaEntryPairs := entries.schemaEntryPairs()

	for _, pair := range schemaEntryPairs {
		entry, err := pair.schema.NewEntry(logger, dbDir)
		if err != nil {
			entries.CloseAllDB()
			return nil, err
		}

		*pair.dbEntry = entry
		entries.list = append(entries.list, entry)
		entries.byNameMap[entry.DBName()] = entry
	}

	return entries, nil
}

func (e *dbEntries) CloseAllDB() {
	for _, entry := range e.list {
		sqlutil.CloseDB(entry.DB())
	}
}

func (e *dbEntries) List() []persistence.DBEntry {
	return e.list
}
