package database

import (
	"embed"
	"io/fs"

	sqliterep "github.com/neosy/elengrab/internal/repository/sqlite"
)

//go:embed auth/migrations/*
var migrationsAuthFS embed.FS

//go:embed download/migrations/*
var migrationsMainFS embed.FS

//go:embed media/migrations/*
var migrationsMediaFS embed.FS

//go:embed link/migrations/*
var migrationsLinkFS embed.FS

//go:embed watch_event/migrations/*
var migrationsWatchEventFS embed.FS

//go:embed search_index/migrations/*
var migrationsSearchIndexFS embed.FS

//go:embed sharing/migrations/*
var migrationsSharingFS embed.FS

var migrationRoots = map[string]func() (fs.FS, error){
	sqliterep.AuthSchema.DBName():        makeMigrationRoot(migrationsAuthFS, "auth/migrations"),
	sqliterep.MainSchema.DBName():        makeMigrationRoot(migrationsMainFS, "download/migrations"),
	sqliterep.MediaSchema.DBName():       makeMigrationRoot(migrationsMediaFS, "media/migrations"),
	sqliterep.LinkSchema.DBName():        makeMigrationRoot(migrationsLinkFS, "link/migrations"),
	sqliterep.WatchEventSchema.DBName():  makeMigrationRoot(migrationsWatchEventFS, "watch_event/migrations"),
	sqliterep.SearchIndexSchema.DBName(): makeMigrationRoot(migrationsSearchIndexFS, "search_index/migrations"),
	sqliterep.SharingSchema.DBName():     makeMigrationRoot(migrationsSharingFS, "sharing/migrations"),
}

func makeMigrationRoot(fsys fs.FS, dir string) func() (fs.FS, error) {
	return func() (fs.FS, error) {
		return fs.Sub(fsys, dir)
	}
}
