# Releases

## v0.30.1 — 2026-12-31

### 🖥️ UI / Frontend
- Fixed dialog issues: [L248]
  - Restored missing information in the About dialog when accessing the application via a share link.
  - Scoped color overrides to individual dialog classes to prevent unintended overrides across dialogs.

### 🐛 Fix
- Fixed incorrect navigation when opening shared and short links. [L249]
- Fixed background thumbnails not loading when switching content types. [L250]

---

## v0.30.0 — 2026-12-29

### ✨ Features
- Added support for sharing media files with Elengrab PWA on Android. [L225]
  - Extended Web Share Target API to accept media files.
  - Added POST-based share request handling while preserving GET compatibility.
- Added thumbnail extraction from audio files. [L227]
- Added estimated download speed to the In Progress tab. #25
- Added functionality to clear the download queue, removing downloads that are not currently being processed. [L230]
- Added functionality to clear all incomplete downloads, including those currently being processed and failed downloads. [L231]
- Added a playback queue. [L235]
  - Persisted the queue in browser local storage.
  - Restored the queue state after page reloads.
- Added configurable filename generation with support for ASCII-safe conversion and transliteration. #629
  - Added an option to control title inclusion in stored filenames.
  - Added `original`, `ascii`, `transliterate`, and `transliterate_ascii` filename modes.
  - Applied filename conversion to both stored filenames and browser download names.  
- Added configurable share links with custom expiration times. [L237]
  - Added a dedicated sharing dialog for creating long URLs.
  - Renamed `Share` to `Share via...` for the system sharing interface.
- Added page-specific SVG symbol support. [L240]
  - Embed only the symbols required by each page.
  - Minify SVG markup.
  - Updated dialogs to use SVG symbols.
- Added a sharing database to track created shares and synchronize their lifecycle with Link. [L241]
  - Registered links created through Elengrab.
  - Removed associated records and links when corresponding Elengrab resources were deleted.
- Added centralized link cleanup with result reporting and sharing database synchronization. [L242]
- Added the Public Links page. [L243]

### 🖥️ UI / Frontend
- Added external thumbnail support for In Progress downloads in list view when available. [L224]
- Added an Actions area to the In Progress tab on the My Downloads page, with buttons to clear the download queue and all downloads. [L230] [L231]
- Added user information and profile links to list view. [L232]
- Improved the no-items message handling: [L233]
  - Kept the element in the DOM and toggled its visibility.
  - Disabled action buttons when no items are available.
- Opened the video player in minimized mode in place of the active audio player when selecting a video. [L234]
- Unified circular action button styles in dialogs.
- Added an app navigation menu with links to My Downloads and Public Links. [L243]

### 🎨 Style
- Optimized the header layout for small screens: [L245]
  - Compact controls and improved space utilization.
  - Hid unnecessary header elements while search is active.

### 🔄 Changed
- Changed duplicate removal to preserve the first registered file and remove subsequent duplicates. [L229]
- Restricted short link creation to users with full access. [L238]

### 🧩 Refactor
- Added warning logs to the PWA share target handler to improve error diagnostics.
- Decode JSON request bodies directly from streams instead of buffering them entirely in memory. [L239]
- Refactored icon handling to use SVG symbols and `<use>` references for most icons. [L243]

### 🐛 Fix
- Fixed video codec detection by ignoring embedded images in media files. [L226]
- Fixed Shorts detection to include square videos and videos up to 3 minutes long.
- Fixed Shorts detection for videos with rotation metadata by extracting and storing video rotation.
- Fixed request timeout and body size limits for PWA share target uploads.

### ⚙️ Config
- Removed the default 180-day expiration period for short links. Short links no longer expire by default.

---

## v0.29.3 — 2026-12-08

### 🐛 Fix
- Fixed CSS loading on HTTP error pages due to an incorrect stylesheet filename. [L228]

### 📦 Build
- Updated Go to 1.27.4.

---

## v0.29.2 — 2026-12-03

### 🐛 Fix
- Fixed API endpoint configuration in the download list dialog on the user page.

---

## v0.29.1 — 2026-11-30

### ✨ Features
- Displayed media titles immediately in In Progress lists during playlist downloads instead of URLs. [L221]

### 🖥️ UI / Frontend
- Added an elapsed time counter to the media search loading indicator. [L220]
- Added thumbnails to the playlist preview list for easier media selection before downloading. [L223]

### 🐛 Fix
- Added automatic retry with cookies when yt-dlp reports that Instagram content isn't available to everyone. [L218]
- Restricted the Uploads tab on user pages to the profile owner and administrators. [L219]
- Improved playlist fetch error handling with user-friendly error messages and appropriate HTTP status codes. [L222]

---

## v0.29.0 — 2026-11-27

### ✨ Features
- Added a flexible content type bar with support for custom tabs and content filtering. [L200]
- Improved card layout settings: [L203]
  - Added independent Grid/List view mode for the In Progress tab.
  - Replaced boolean storage values with "grid" / "list".
  - Reset previously saved card layout preferences due to changed storage keys.
- Added content type bar to My Downloads: [L210]
  - Added All, Video, Shorts, Audio, and In Progress tabs.
  - Show the In Progress tab only to the owner and display only their active downloads.
- Added content type bar to uploaded media channel pages with All, Video, Shorts and Audio tabs. [L211]

### 🖥️ UI / Frontend
- Added a content type bar with "All", "Video", "Shorts" and "Audio" tabs. [L200]
- Added an "In Progress" tab to the content type bar for viewing current downloads. [L201]
- Added status indicators next to the In Progress tab title: [L201]
  - Display active downloads and completed downloads with errors.
  - Show separate indicators for the current user's downloads and other users' downloads.
- Added an indicator showing the current user's active download count on the Add Download button. [L201]
- Updated download card visibility across tabs: [L201]
  - Show media cards in All, Video, Shorts, and other content tabs only after processing is complete.
  - Show downloads that are still in progress exclusively in the In Progress tab.
- Increased the number of rows loaded on scroll in In Progress from 20 to 500. [L204]
- Added a download error indicator to the Add Download button. [L207]
- Added the user's media count next to their username on the My Downloads page. [L212]
- Added the media count next to the channel name on the channel page. [L213]
- Added the current video title below the minimized video player thumbnail. [L215]

### 🎨 Style
- Added animated status indicators with distinct icons and colors for different download states. [L201]
- Displayed In Progress items in a compact layout on mobile when using list view. [L206]
- Added download count and error indicator to the My Downloads menu item. [L208]
- Hide the header when scrolling down on mobile landscape screens. [L209]
- Improved animations when adding and removing media items during downloads and uploads. [L211]
- Added a dimmed loading state when switching Content Type and View Mode tabs. [L214]

### 🧩 Refactor
- Unified audio and video player structure. [L216]

### 🐛 Fix
 - Fixed an issue where the menu remained open when navigating back.

---

## v0.28.0 — 2026-11-16

### ✨ Features
- Improved link creation and base URL resolution. [L188]
- The server stores up to 1,000 events per user and replays events missed during disconnection when the client reconnects, ensuring continuity of event delivery. [L190]
- Added a dialog for downloading media from a page URL, with a loading indicator and a scrollable selection list. [L194] [#59]
- Added authentication via the `X-Auth-Request-User` header from trusted reverse proxies. [#577]
  
### 🖥️ UI / Frontend
- Fixed video player closing behavior when navigating browser history.
- Added a playback progress bar to the thumbnail of the media currently playing in the player. [L193]
- Added header-dependent spacing for the dropdown menu and improved its animations.

### 🎨 Style
- Added a dimming playback overlay with animation to the thumbnail of the currently playing video. [L193]

### 🧩 Refactor
- Simplified SSE event handling. [L191]
- Improved HEAD request handling and added caching headers to image responses.
- Improved media grab form initialization and upload processing.
- Improved error wrapping and download owner handling.
- Restructured SSE event handlers into separate packages. [L197]

### 🐛 Fix
- Prevented deleting downloads while their status is Refreshing
- Fixed watch tracking on thumbnails.
- Fixed filename length overflow.
- Restored card animations for downloads with the Refreshing status.
- Fixed element rendering for downloads with the Refreshing status.
- Improved handling of unmatched files by continuing processing when an individual file cannot be moved to `.lost`. [L196]
- Prevented older media download rows received via SSE from being added to the top of the list. [L198]
- Improved download sorting by using SQLite rowid as a secondary sorting criterion when creation timestamps match. [L199]

### ⚙️ Config
- Added `ELENGRAB_HTTP_SERVER_REVERSE_PROXY_ENABLE_AUTH` to enable reverse proxy authentication. [#577]
- Added `ELENGRAB_HTTP_SERVER_REVERSE_PROXY_TRUSTED_PROXIES` to specify trusted reverse proxy IP addresses and CIDR ranges. [#577]
- Improved automatic cleanup configuration [L196]:
  - Added support for disabling automatic cleanup using `0`.
  - Increased the default duplicate cleanup interval from 1h to 12h.
  - Increased the default failed download cleanup interval from 1h to 24h.
  - Increased the retention period for missing downloads before permanent deletion from 24h to 7 days.
- Increased the SSE broadcast channel buffer size to 512. [L198]

---

## v0.27.2 — 2026-10-28

### 🐛 Fix
- Fixed SSE connections piling up when navigating between pages, which could exhaust browser connection slots and make pages hang

---

## v0.27.1 — 2026-10-28

### 🖥️ UI / Frontend
- Mobile: minimizable video player with adjusted size. [L186]
- Mobile: no video preview while the video player is open. [L186]

### 🐛 Fix
- Fixed a startup error when the assets backup directory already exists

### 📦 Build
- Added version information to Windows executable properties, including file description, product name, version, and copyright.

---

## v0.27.0 — 2026-10-26

### ✨ Features
- Added a short URL code for media downloads. [L170]
- Added a page listing media uploaded by the current user. [L174]
- Added configurable startup and runtime file logging via environment variables. [L176]
- Added manual file upload via a new menu item and upload dialog. [L180]

### 🖥️ UI / Frontend
- Added a pause button to media previews. [L173]
- Made uploader usernames clickable links to their uploaded media pages. [L178]
- Added the ability to minimize the video viewer to a floating thumbnail in the bottom-right corner. [L179]
- Added a countdown animation for the currently playing audio item. [L179]
- Saved the new playback position sooner after a seek or resume.

### 🎨 Style
- Refined copy button colors and added animation.

### 🧩 Refactor
- Renamed the files database table to media_downloads. [L169]
- Renamed database columns file_id to download_id and youtube_url to media_url. [L169]
- Updated related database indexes and foreign key references. [L169]
- Organized body and main background colors for different pages.
- Improve page generation and CSS.
- Move command-line flag parsing to the `cli` package and run it before application initialization. [L176]
- Replaced Google UUID with built-in UUID generation. [L181]

### 🐛 Fix
- Stop stale video streams when switching or closing video players. [L171]
- Prevent inactive video streams from remaining open and causing request stalls. [L171]
- Allow video previews to start after switching to another item when the previous preview has ended. [L172]
- Fixed Instagram cookies error detection by correcting the error message matching.
- Fixed orphaned media index entries and skipped them during page retrieval. [L181]
- Fixed field filters with conditions other than EQ. [L183]
- Fixed watch tracking stopping after seeking in the video.
- Fixed seeking being counted as watched time.
- Fixed lost or duplicated watch time on slow or failed requests.

### ⚙️ Config
- Added `ELENGRAB_ABOUT_DEVELOPER_SHOW_INFO` to control developer attribution visibility in the About dialog. [L177]

### 📦 Build
- Removed version numbers from release artifact filenames.
- Ensure release bundles include the correct yt-dlp version matching its license files. [L175]
- Updated Go to 1.27.3.

---

## v0.26.3 — 2026-10-02

### ✨ Features
- Added support for loading ICO files as site logos.

### 🧩 Refactor
- Organized z-index ranges for UI components.

### 🐛 Fix
- Fixed TikTok channel username and title detection.
- Stopped active video previews before updating media rows.
- Fixed incomplete channel data loading for Reddit and VK Video.
- Allowed saving channel information when the channel URL is unavailable.
- Fixed audio player closing when opening the menu.

### 📦 Build
- Added curl_cffi dependency for yt-dlp browser impersonation support.

---

## v0.26.2 — 2026-10-01

### 🐛 Fix
- Fixed migration source path handling on Windows.

---

## v0.26.1 — 2026-10-01

### 🧩 Refactor
- Adjusted startup logging levels to avoid duplicate error messages and preserve detailed initialization context. [L164]

### 🐛 Fix
- SSE updates after returning to the media list with browser Back navigation.
- Thumbnail extraction - fixed thumbnail extraction from audio files by correctly handling an empty media type instead of `none`.
- Video preview - fixed an issue where a video preview could continue playing after the mouse cursor left the media item.
- Video preview — stopped playback when less than 60% of the media item is visible.
- Channel site logos - fixed site logo fetching for channels.

### 📦 Build
- Bundled FFmpeg and yt-dlp with Linux and Windows releases.
- Added dependency licenses to release bundles.

---

## v0.26.0 — 2026-09-30

### ✨ Features
- Added a thumbnail source for YouTube Shorts. [L139]
- Restricted guests from editing or deleting public media created by other guests. Closes #511
- Added Instagram channel info fetching. [L140]
- Added configurable default visibility for new media via `ELENGRAB_BEHAVIOR_NEW_MEDIA_VISIBILITY`. Closes #515
- Added dedicated pages for channel media resources. [L156]
- Simplified media item URLs by removing the redundant `/watch` path segment. [L156]

### 🖥️ UI / Frontend
- Improved guest author display with `Guest #ID` and `Guest (You)` labels. [L148]
- Added media filtering by channel. Closes #526
- Added a version information window with application and dependency versions, repository. [L158]
- Added a rotating disc indicator for currently playing audio. [L160]
- Added a pause indicator for audio playback. [L162]

### 🎨 Style
- Fixed native audio player appearance in dark theme.

### 🧩 Refactor
- Refactored channel information storage to support multiple media sources and preserve channel data when an image is unavailable. [L140]
- Refactored MediaDownload retrieval and view access methods. [L147]
- Refactored video thumbnail and channel image fetching. [L140]
- Refactored service initialization checks. [L161]

### 🐛 Fix
- Fixed access validation for retrying failed downloads. [L145]
- Fixed access validation when creating short links. [L146]
- Corrected download view, edit, and delete access validation logic. [L149]
- Included authenticated media in visibility queries. [L150]
- **Preview Display:** Fixed an issue where the time / timestamp was rendered incorrectly on the preview card. [L152]
- Disabled video preview initialization for list view items. [L157]
- Stopped migrations from continuing after errors and simplified migration handling by removing the completion status return value. [L163]

### 📦 Chore
- Channel Data Migration: Added a one-time migration to populate missing channel information after the channel data restructuring. [L151]

---

## v0.25.5 — 2026-09-17

### 🐛 Fix
- Fixed an issue where another media player could not be opened while a player was already playing. [L144]

---

## v0.25.4 — 2026-09-14

### 🐛 Hotfix
- Fixed a panic when loading media items without search parameters. [L142]

---

## v0.25.3 — 2026-09-14

### 🐛 Fix
- Fixed audio player panel not being displayed. [L141]

---

## v0.25.2 — 2026-09-14

### 🐛 Fix
- Fixed media view mode sorting and pagination order. [L138]

---

## v0.25.1 — 2026-09-14

### 🐛 Fix
- Fixed DownloadId is required error when refreshing media information. [L135]
- Fixed spinner layer rendering when refreshing media information. [L135]
- Prevented media preview from starting while media information is being refreshed. [L136]

---

## v0.25.0 — 2026-09-14

### ✨ Features
- Added the ability to edit download cards while the download is in progress. [L115]
- Added transaction support to the cache package, allowing multiple write operations to be executed under a single lock. [L115]
- Added media sorting options (Newest, Popular, Oldest). Closes #450
- Encode URL parameters into a compact `sp` parameter. [L127]
- Added media search by description. [L130]

### 🖥️ UI / Frontend
- Reordered favicon declarations to prioritize larger image sizes for better favicon selection in Google Search Console. [L116]
- Added SVG versions of the favicon and logo. [L117]
- Updated favicon links to use `favicon.svg`. [L117]
- Replaced PNG logo images with `logo.svg`. [L117]

### 🎨 Style
- Updated the add media icon and changed the plus color. [L121]
- Added automatic hiding and showing of the player close button during inactivity. [L133]

### 🧩 Refactor
- Renamed /account paths to /auth. [L113]
- Renamed HTTP path constants to use Group and Path suffixes for consistent naming. [L113]
- Added full path constants to avoid combining route groups and paths at call sites. [L113]
- Replaced `fatih/structs` with the standard `reflect` package for struct field and tag processing. [L114]
- Added tests for tag-based field and value operations to ensure the refactoring does not change existing behavior. [L114]
- Refactored download execution and metadata refresh logic in the `download_executor` package. [L115]
- Simplified DownloadState handling. [L120]
- Restructured migrations into separate components and extracted them into a dedicated use case. [#450]
- Split downloader interfaces into dedicated API, maintenance, and worker contracts. [#450]
- Reworked SQLite repositories. [#450]
- Renamed downloader history path from /downloader/history to /downloader/items. [#450]
- Refactored media player JavaScript code. [L133]

### 🐛 Fix
- Fixed media download updates to correctly apply changes using the latest download data. [L120]
- Fixed media download status display in the web interface when downloading media by URL. [L129]
- Fixed field initialization for newly added downloads. [L129]
- Fixed video preview not starting automatically after switching media view modes. [L131]
- Fixed video playback restarting when pressing Space to pause. [L132]
- Removed the focus outline around the video player. [L132]

### 📦 Build
- Updated Go to 1.27.1.

### ⚙️ Config
- Disabled the per-IP connection limit to support deployments behind reverse proxies. [L124]

---

## v0.24.3 — 2026-09-12

### 🐛 Fix
- Fixed public media disappearing when creating a record in guest mode. [L128]
- Fixed guest records created with Authenticated visibility instead of Private visibility. [L128]
- Allowed regular users to access media with Authenticated visibility. [L128]

---

## v0.24.2 — 2026-08-13

### ⚙️ Config
- Renamed `ELENGRAB_DELETE_DUPLICATES_SCOPE` to `ELENGRAB_DELETE_DUPLICATES_UNIQUENESS_SCOPE`. [L107]

### 📚 Docs
- Improved comments and descriptions for application configuration settings. [L107]
- Improved documentation for application startup and bootstrap initialization. [L107]
- Added automatic generation of `environments.md` with environment variable documentation from Go configuration. [L107]

### 📦 Chore
- Added Makefile targets for updating Go dependencies and generating environment variable documentation. [L107]

---

## v0.24.1 — 2026-08-12

### 🐛 Fix
- Fixed watch progress visibility when the watch percentage is zero. [L104]

---

## v0.24.0 — 2026-08-11

### ✨ Features
- Added watch progress bar to thumbnails. [L086]
- Added a watched indicator for video thumbnails. [L087]
- Added a music note icon overlay for audio file thumbnails to improve media type identification. [L088]
- Added automatic replay for shorts videos after playback completion. [L089]
- Updated watch start indicator behavior for short videos. [L093]
- Added video auto-play preview when hovering over thumbnails [#448]
- Added mobile video preview autoplay on scroll. [L094]
- Added parallel loading of list rows to improve performance. [L096]
- Added partial field updates for download rows via SSE. [L098]
- Added lazy loading for thumbnails and avatars. [L100]

### ⚡ Performance
- Improved image loading for dynamically added content. [L100]

### 🧩 Refactor
- Moved download preparation logic into a dedicated `DownloadPreparer` component. [L095]
- Changed the download workflow to resolve and use explicit `yt-dlp` format IDs instead of downloading directly from format queries. [L095]

### 🐛 Fix
- Fixed several issues in the dynamic worker pool related to worker lifecycle and synchronization. [L096]

---

## v0.23.1 — 2026-08-01

### 🐛 Fix
- Fixed logger initialization in the dynamic worker pool. [L085]
- Prevented a nil pointer panic when starting workers if the logger was not initialized. [L085]

---

## v0.23.0 — 2026-07-31

### ✨ Features
- Display a share link icon for media items with an existing share link. [L059]
- Added Delete Short Link menu item. [L062]
- Added share link to media info. [L063]
- Added media watch statistics. [L068]
  - Added media watch event tracking.
  - Added media view count display.
- Resume media playback from the last saved position. [L069]

### 🎨 Style
- Hide the Delete button in grid-view mode. [L057]

### 🧩 Refactor
- Improved template loading architecture by separating base and page templates. [L076]
- Unified environment variable prefixes under the `ELENGRAB_` namespace. [L083]

### 🐛 Fix
- Fixed paste button behavior in Firefox by using native input insertion. [L064]
- Fixed incorrect removal of broadcaster subscriptions. [L070]
- Fixed video streaming headers: separate inline playback and file download responses. [L077]
- Fixed a race condition in the memory cache that could trigger `concurrent map writes` errors during concurrent requests. [L080]

### 📦 Chore
- Increase the default short link TTL to 180 days. [L061]

---

## v0.22.1 — 2026-07-03

### ✨ Features
- Added Error Information menu item. [L056]

---

## v0.22.0 — 2026-07-02

### ✨ Features
- Added an "Refresh Media Information" function to the menu. [#327]
- Added direct YouTube thumbnail loading by URL as an additional source. [L043]
- Added user information to media metadata. [L046]
- Added a public access icon for media resources available to all users. [L048]
- Added dynamic Cancel/Close button label based on resource changes during editing. [L050]
- Use ID instead of UUID in URLs [L053]

### 🧩 Refactor
- Refined the SSE Events algorithm. [L044]

### 🐛 Fix
- Prevent panic when converting an invalid UUID type [L047]

---

## v0.21.0 — 2026-06-19

### ✨ Features
- Added instagram cookie support [L029]
- Added user management page. Closes #252
- Added automatic rewriting of JavaScript module imports to use hashed filenames for reliable cache busting [L037]
- Added `public_readonly` access mode allowing anonymous users to view only public media while restricting uploads to authenticated users [L040]
- Added download button to top menu [L041]
- Added ability to edit media title and visibility settings. [#260]

### 🎨 Style
- Updated header layout and element positioning [L032]

### 🐛 Fix
- Fixed Open Graph metadata for Telegram link previews [L033]

### 🧩 Refactor
- Renamed access mode values in `ELENGRAB_MODE`: `per_user` → `guest`, `auth_only` → `authenticated`
- Reorganized API folder structure: assets, handlers, routes

---

## v0.20.1 — 2026-05-28

### 🎨 Style
- The height of the thumbnails is limited
- Increased the number of thumbnails to 4 columns
- Stretch the thumbnail in width
- Added default music and video thumbnails
- Keep header visible during search

### 🐛 Fix
- Init element id in JS

---

## v0.20.0 — 2026-05-26

### ✨ Features
- Added a Settings button to the Grab form [L007]
- Moved the search to header [L010]
- The title is hidden when scrolling down [L012]
- Added media duration [L014]

### 🎨 Style
- Reduced the get button for small screens [L004]
- Reduced the action button size
- Added columns and thumbnails for wide screens [L016]

### 🏗 Build / Migrations
- Added automatic branch id generator [L001]

### 🐛 Fix
- Handle empty argImageSource for SplitSeq
- Change yt-dlp webm re-encoding codec to VP9

### 🧩 Refactor
- Rename static paths
- Splited required and deferred migrations execution flow

---

## v0.19.1 — 2026-05-15

### 🐛 Fix
- Add the creation of necessary directories to dockerfile

---

## v0.19.0 — 2026-05-15

### ✨ Features
- Added thumbnail support for media files in lists (#291)
- Implemented download directory sharding for better storage scalability
- Added prometheus db metrics
- Added media descriptions (incl. watch page integration)
- Added PWA share target URL import handling
- Introduced configurable short link TTL via SHORT_LINK_TTL_DAYS

### 🎨 Style
- Added global UI blocking overlay for menu interactions
- Implemented backdrop (screen dimming) when blocking menus are open
- Added scroll lock behavior while blocking menu is active
- Added persistent notification area at the bottom of the screen
- Introduced unified notification styling for light and dark themes
- Added description to watch page media
- Replaced global user-select disabling with targeted touch interaction styles
- Improved mobile layout: avatar positioning, title alignment, and user menu placement
- Improved infinite scroll preload trigger behavior on mobile
- Maskable icon visual updates

### 🖥️ UI / Frontend
- Added persistent notification area at the bottom of the screen
- Implemented smooth animated notifications with auto-dismiss
- Added support for multiple notification types: success, error, warning, and info
- Introduced unified notification styling with proper contrast for both light and dark themes
- Added a description to the watch

### ⚡ Performance
- Added SVG rendering cache to reduce recomputation overhead
- Introduced in-memory cache for thumbnail file storage

### 🧩 Refactor
- Introduce streaming full names iterator in repository
- Reorganized UI folder into composition-based structure
- Renamed REST handlers for improved consistency
- Refactored HTML template data handling
- Refactored downloader migrations and internal data flow

### 🧪 Test
- Added admin server (http://127.0.0.1:6060/.../...)
  - /debug/pprof/
  - /metrics
  - /healthz
- Added fasthttp prometheus middleware

### 🏗 Build / Migrations
- Added macOS amd64 and arm64 release targets
- Introduced migrations:
  - media info backfill
  - media description backfill
  - thumbnail generation pipeline
- Downloader-related migration refactor and data normalization updates

### 🐛 Fix
- Fixed Prometheus metrics interval update behavior
- Fixed SSE reconnection logic in frontend
- Fixed metric path normalization issues
- Fixed PWA manifest enctype warning

---

## v0.18.6 — 2026-04-29

### Feature
- Added support for `<a>` elements in menu actions
- Added "Copy short link" menu action

### Refactor
- Introduced explicit item types for menu rendering (link / action / divider)

---

## v0.18.5 — 2026-04-20

### Style
- Remove the default text from the Share link

### Build
- Upgrade go to 1.26.2

---

## v0.18.4 — 2026-04-19

### Fix
- Corrected Open Graph meta tags for proper link preview generation in Telegram

---

## v0.18.3 — 2026-04-16

### Refactor
- Add exceptions

---

## v0.18.2 — 2026-04-15

### Feature
- Introduce EventKey-based client routing

### Refactor
- Create a basic exception

---

## v0.18.1 — 2026-04-15

### Fix
- Improve session cookie invalidation

---

## v0.18.0 — 2026-04-13

### Feature
- Add support for generating short URLs for downloaded media. Closes #257
- Add a media viewing page
- Add an Error Page
- Add hash when opening the playback window
- Add a menu to the row
- Implement a share link using standard OS functions

### Style
- Update play button icon

### Refactor
- Redesign main.go
- Simplify errorx wrapping logic, expand functions, add unit tests
- Optimize and extend the methods in the errorx package

### Fix
- Remove the spaces in from the authorization data
- Refine the definition of the file extension
- Exclude technical errors from public

---

## v0.17.1 — 2026-04-02

### Docs
- Add ip address to log

---

## v0.17.0 — 2026-04-02

### Feature
- Add authorization for admins and privileged rights. Closes #187

### Style
- Improve the design of active elements

### Refactor
- Restructure templates into layouts, pages, and components
- Restructure errorx package

---

## v0.16.2 — 2026-03-23

### Style
- Add link to version

### Chore
- Bump CSS/JS file versions

---

## v0.16.1 — 2026-03-23

### Feature
- Add demo mode
- Add error notification

### Refactor
- Work pools

---

## v0.16.0 — 2026-03-22

### Feature
- Add name search to the download history. Closes #184
- Add a status bar at the bottom. Closes #156
- Add Server status

### Style
- Improved display on mobile devices
- Add smooth tooltip animations

### Perfomance
- Update download progress via SSE

### Refactor
- CSS class names

---

## v0.15.1 — 2026-03-17

### Fix
- Preload warning for font

### Perfomance
- Optimize infinite scroll history loading

---

## v0.15.0 — 2026-03-14

### Feature
- Add in-line playback. Closes #224
- Add tap tooltip support for format info on mobile devices

### Style
- Improve row display

### Performance
- Replace row polling with SSE updates. Closes #227

### Fix
- Postprocessor yt-dlp

### Refactor
- Simplify transcoding parameter selection

---

## v0.14.4 — 2026-03-11

### Fix
- Improve yt-dlp format selection logic

---

## v0.14.3 — 2026-03-07

### Fix
- Improve yt-dlp format selection logic

---

## v0.14.2 — 2026-02-21

### Fix
- Add terminated flag to prevent use after Stop

### Chore
- Make it easier to build an image

---

## v0.14.1 — 2026-02-20

### Fix
- Avoid panic on multiple quit channel closes

---

## v0.14.0 — 2026-02-20

### Feature
- Add dynamic worker pool

### Refactor
- Simplify the code and add comments

---

## v0.13.4 — 2026-02-18

### Fix
- Add graceful shutdown delay before force killing

---

## v0.13.3 — 2026-02-17

### Fix
- Improve process kill handling

---

## v0.13.2 — 2026-02-17

### Refactor
- Added more detailed logging

### Perfomance
- Speed up fetching site title

---

## v0.13.1 — 2026-02-17

### Fix
- Correct width and height types for formats

### Refactor
- Added more detailed logging
- Improved yt-dlp service structure

### Docs
- README.md

---

## v0.13.0 — 2026-02-15

### Feature
- Add an icon when compiling an .exe file. Closes #192
- Add authorization parameters for downloading from youtube. Closes #185

### Refactor
-  Improve FetchLogos and FetchBestLogo API

---

## v0.12.0 — 2026-02-12

### Feature
- Add saving the download date. Closes #183

### Style
- Change the placeholder for the input field. Closes #188
- Change the title in the index. Closes #193
- Add tooltips for Quality and Format. Closes #186
- Add tooltips to media logos. Closes #195

### Refactor
- Moved media tables to a separate media.db file. Closes #197

### Fix
- Update delete endpoint path

---

## v0.11.2 — 2026-02-11

### Fix
- Reduce the length of the file name

---

## v0.11.1 — 2026-02-04

### Hotfix
- Fix json decoding error in yt-dlp service. Closes #190

---

## v0.11.0 — 2026-02-04

### Feature
- Add “Paste from Clipboard” button to input field. Closes #149
- Update the audio and video info at the end of the download
- Delete duplicates per user
- Add site logos for uploaded videos. Closes #180

### Fix
- Correct video decoding and resolution
- Resolve ffmpeg audio codec handling error
- Auto-detect and convert audio-only media

### Style
- Change paste icon and add title tooltip

### Chore
- Update CSS cache version

---

## v0.10.1 — 2026-01-30

### Build
- Add an update to the assets folder after updating the version. Closes #167

---

## v0.10.0 — 2026-01-30

### Feature
- Add download progress. Closes #24
- Add a Repeat button for the Failed status. Closes #159
- Add a color spinner for different statuses

### Fix
- Add timeout for yt-dlp requests. Closes #152
- Fix release title
- Fix yt-dlp - HTTP Error 403: Forbidden

---

## v0.9.11 — 2026-01-24

### Hotfix
- Avoid creating fasthttp.FS per request

---

## v0.9.10 — 2026-01-22

### Hotfix
- Fixed maintenance interval behavior.

---

## v0.9.9 — 2026-01-21

### Fixes
- Fixed compression when sending files.
- Added timeouts and logging for fetching YouTube channel information.

### Refactor
- Improved channel avatar retrieval logic.
- Refactored logging.

---

## v0.9.8 — 2026-01-21

### Fixes
- Added retry logic when deleting downloaded files.

### Refactor
- Fixed informational log output during server startup.

---

## v0.9.7 — 2026-01-21

### Hotfix
- Fixed Dockerfile build issue.

### Fixes
- Fixed publishing of build artifacts for GitHub releases.
- Added preflight checks for external dependencies (e.g., ffmpeg).

### CI
- Added manual release workflow.
