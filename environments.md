# Environment Variables

## Config

Config contains the application configuration.

 - `ELENGRAB_APP_ENV` (default: `production`) - AppEnv defines the application mode: local, develop, test, or production.
 - `ELENGRAB_LOG_FORMAT` (default: `console`) - LogFormat specifies the output format for logs: "json" or "console".
 - `ELENGRAB_LOG_LEVEL` (default: `warn`) - LogLevel sets the minimum log level: "debug", "info", "warn", or "error".
 - `ELENGRAB_ADMIN_SERVER_ENABLE` (default: `false`) - Enables the admin server.
 - `ELENGRAB_ADMIN_SERVER_ADDRESS` (default: `127.0.0.1`) - Address on which the admin server listens.
 - `ELENGRAB_ADMIN_SERVER_PORT` (default: `6060`) - Port on which the admin server listens.
 - `ELENGRAB_ADMIN_SERVER_DEBUG_PPROF` (default: `true`) - Enables the pprof debugging endpoints.
 - `ELENGRAB_ADMIN_SERVER_DEBUG_METRICS` (default: `true`) - Enables the metrics endpoint.
 - `ELENGRAB_ADMIN_SERVER_DEBUG_HEALTH` (default: `true`) - Enables the health check endpoint.
 - `ELENGRAB_MODE` (default: `public`) - Application operating mode.
 - `ELENGRAB_DEMO_MODE` (default: `false`) - Enables demo mode with restricted functionality.
 - `ELENGRAB_ABOUT_DEVELOPER_SHOW_INFO` (default: `true`) - ShowInfo controls whether developer information is displayed.
 - `ELENGRAB_ABOUT_DEVELOPER_SHOW_DONATION_LINK` (default: `false`) - ShowDonationLink controls whether the donation link is displayed.
 - `ELENGRAB_BASE_URL` - Base URL used to build absolute application links.
 - `ELENGRAB_SHORT_LINK_PREFIX` (default: `/s`) - Prefix used for generated short links.
 - `ELENGRAB_SHORT_LINK_LENGTH` (default: `6`) - Length of generated short link identifiers.
 - `ELENGRAB_SHORT_LINK_TTL_DAYS` (default: `0`) - Lifetime of generated short links in days (0 = unlimited).
 - `ELENGRAB_ADMIN_LOGIN` - AdminLogin is used to create the default administrator at first startup
 - `ELENGRAB_ADMIN_PASSWORD` - AdminPassword is used to create the default administrator at first startup
 - `ELENGRAB_DOWNLOADER_BIN_DIR` (default: `/usr/local/bin`) - Directory containing downloader binaries such as yt-dlp.
 - `ELENGRAB_ROOT_DIR` - Root directory for application data.
 - `ELENGRAB_ASSETS_DIR` (default: `assets`) - Directory containing application assets.
 - `ELENGRAB_MEDIA_DIR` (default: `media`) - Directory containing media files (e.g. thumbnails).
 - `ELENGRAB_DOWNLOADS_DIR` (default: `downloads`) - Directory containing downloaded files.
 - `ELENGRAB_COOKIES_DIR` (default: `cookies`) - Directory containing cookies used by the downloader.
 - `ELENGRAB_UPLOAD` - Configuration for uploading media files.
 - `ELENGRAB_DOWNLOAD_WORKERS` (default: `3`) - Maximum number of concurrent media downloads.
 - `ELENGRAB_MEDIA_PROCESSING_WORKERS` (default: `3`) - Maximum number of concurrent media processing tasks.
 - `ELENGRAB_OPERATION_WORKERS` (default: `5`) - Maximum number of concurrent background operations.
 - `ELENGRAB_DELETE_DUPLICATES_UNIQUENESS_SCOPE` (default: `per_user`) - Scope used when checking media uniqueness before deleting duplicates.
 - `ELENGRAB_ALLOW_COOKIES` (default: `false`) - Enables the use of cookies when downloading media.
 - `ELENGRAB_LOGGING_STARTUP_ENABLED` (default: `true`) - Enables logging during application startup.
 - `ELENGRAB_LOGGING_RUNTIME_ENABLED` (default: `false`) - Enables logging while the application is running.
 - `ELENGRAB_LOGGING_DIR` (default: `logs`) - Directory containing application log files.
 - `ELENGRAB_BEHAVIOR_NEW_MEDIA_VISIBILITY` - Visibility assigned to new media.
Supported values: private, authenticated, public.
If not set, visibility is determined by the application mode.
 - `ELENGRAB_MEDIA_STORAGE_INCLUDE_TITLE_IN_FILENAME` (default: `true`) - Includes the media title in stored filenames.
 - `ELENGRAB_MEDIA_STORAGE_FILENAME_MODE` (default: `original`) - Controls how media titles are converted into filenames used for downloads.
Available modes:
  - "original" (default) — preserves the original characters and current filename generation behavior.
  - "ascii" — removes diacritics from Latin characters, discards unsupported characters, and replaces unsupported ASCII characters with underscores to produce ASCII-safe filenames.
  - "transliterate" — converts supported non-Latin characters to their Latin equivalents while preserving other characters.
  - "transliterate_ascii" — converts supported non-Latin characters to their Latin equivalents, then applies the same conversion as the "ascii" mode to produce ASCII-safe filenames.
The conversion is applied when generating the download filename. Changing this setting also affects filenames of previously downloaded media.
 - `ELENGRAB_EXPORT_MEDIA_FILENAME_MODE` (default: `original`) - Controls how media titles are converted into filenames used for downloads.
Available modes:
  - "original" (default) — preserves the original characters and current filename generation behavior.
  - "ascii" — removes diacritics from Latin characters, discards unsupported characters, and replaces unsupported ASCII characters with underscores to produce ASCII-safe filenames.
  - "transliterate" — converts supported non-Latin characters to their Latin equivalents while preserving other characters.
  - "transliterate_ascii" — converts supported non-Latin characters to their Latin equivalents, then applies the same conversion as the "ascii" mode to produce ASCII-safe filenames.
The conversion is applied when generating the download filename. Changing this setting also affects filenames of previously downloaded media.
 - `ELENGRAB_MAINTENANCE_UPDATE_HASH_INTERVAL` (default: `8h`) - Interval for calculating and updating hashes of downloaded files.
File hashes are used to identify duplicate files.
Defaults to 8h if not specified.
 - `ELENGRAB_MAINTENANCE_DELETE_DUPLICATES_INTERVAL` (default: `12h`) - Interval for deleting duplicate media files.
Set to 0 to disable automatic deletion.
 - `ELENGRAB_MAINTENANCE_DELETE_MISSING_DOWNLOADS_INTERVAL` (default: `12h`) - Interval for deleting database records whose downloaded files are missing.
Set to 0 to disable automatic deletion.
 - `ELENGRAB_MAINTENANCE_DELETE_FAILED_DOWNLOADS_INTERVAL` (default: `24h`) - Interval for deleting failed download records.
Set to 0 to disable automatic deletion.
 - `ELENGRAB_MAINTENANCE_ENABLE_MOVE_UNMATCHED_FILES` (default: `false`) - Enables moving unmatched files to the .lost directory during periodic missing media cleanup.
This operation runs according to DeleteMissingMediaDownloadsInterval.
 - `ELENGRAB_MAINTENANCE_DATABASE_BACKUPS_KEEP` (default: `7`) - Number of the latest database backups to keep.
If set to 0, old backup files are not deleted.
 - `ELENGRAB_HTTP_SERVER_ADDRESS` - Address specifies the network address on which the HTTP server listens.
 - `ELENGRAB_HTTP_SERVER_PORT` (default: `8080`) - Port specifies the port on which the HTTP server listens.
 - `ELENGRAB_HTTP_SERVER_COMPRESS` (default: `true`) - Compress enables HTTP response compression.
 - `ELENGRAB_HTTP_SERVER_REVERSE_PROXY_ENABLE_AUTH` (default: `false`) - Enables authentication using the username provided in the X-Auth-Request-User header by trusted reverse proxies.
 - `ELENGRAB_HTTP_SERVER_REVERSE_PROXY_TRUSTED_PROXIES` (comma-separated) - Specifies trusted reverse proxy IP addresses and CIDR ranges (e.g. "127.0.0.1/32,172.18.0.0/16").
 - `ELENGRAB_SQLITE_DATA_DIR` (default: `sqlite/data`) - Directory where SQLite database files are stored.
 - `ELENGRAB_SQLITE_BACKUPS_DIR` (default: `sqlite/backups`) - Directory where SQLite database backups are stored.

