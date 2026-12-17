// constants.js

export const STORAGE_KEYS = {
    grabOptionsCollapsed: "grabOptionsCollapsed",

    playback: {
        queue: "playbackQueue",
    },

    settingsCardLayout: {
        default: "settingsCardLayout",
        inProgress: "settingsCardLayoutInProgress",
    },
};

export const STORAGE_VALUES = {
    cardLayout: {
        grid: "grid",
        list: "list",

        default: "grid",
        defaultInProgress: "list",
    },
};

export const ICONS = {
    // Action button icon URLs
    paste: 'static/icons/action-paste-v2-icon.svg',
    clear: 'static/icons/action-clear-icon.svg',
};

// Internal API request paths.
export const API_PATHS = {
    downloaderItems: "/downloader/items",
    downloaderSearch: "/downloader/search",
    downloaderUpload: "/downloader/upload",
    downloaderGrabList: "/downloader/grab-list",
    downloaderExtract: "/downloader/extract",
    watchTracking: "/watch-tracking",
    watchPosition: "/watch-position",
}

// Internal API request path templates.
export const API_PATH_TEMPLATES = {
    downloaderItemId: "/downloader/items/{itemId}",
    downloaderWatchTracking: "/downloader/items/{itemId}" + API_PATHS.watchTracking,
    downloaderWatchPosition: "/downloader/items/{itemId}" + API_PATHS.watchPosition,
}

export const CLASS_PREFIXES = {
    visibility: "visibility--",
}

// Class names
export const CLASS_NAMES = {
    body: {
        gridView: "grid-view",
        listView: "list-view",

        mediaPlayer: "media-player",
        mediaPlayerVideo: "media-player--video",
        mediaPlayerAudio: "media-player--audio",
        playerPaused: 'player-paused',
        playerSoundOn: "player-sound-on",
    },

    ui: {
        blockingActive: "ui-blocking-active",
    },

    rowStatus: {
        success: "success",
        inProgress: "inprogress",
    },

    mediaResult: {
        row: "media-result__row",
    },

    row: {
        refreshing: "media-result__row--refreshing",
    },

    player: {
        isAttached: "is-player-attached",
    },
};

export const CSS_VARIABLE_NAMES = {
    downloadsCount: {
        userInProgress: "--user-downloads-in-progress-count",
        userFailed: "--user-downloads-failed-count",
        userTotal: "--user-downloads-count",
        totalInProgress: "--total-downloads-in-progress-count",
        totalFailed: "--total-downloads-failed-count",
        total: "--total-downloads-count",
    },
};

export const EVENT_NAMES = {
    videoPreviewStop: 'video-preview-stop',

    // Event dispatched when the full video player is opened
    videoPlayerOpened: "video-player-opened",
};

// Media watch constants
export const MEDIA_WATCH = {
    // Minimum watched time from the beginning to restore playback position
    startThresholdMs: 5000,

    // Minimum watch interval duration to send a watch event
    minIntervalMs: 1200,

    // Maximum allowed watch interval duration (with playback speed tolerance)
    maxIntervalMs: 15500,

    // Interval between periodic watch-tracking events
    heartbeatIntervalMs: 5000,
};

export const ICONS_ID = {
    info: "icon-info",
    warning: "icon-warning",
    error: "icon-error",
    linkSingleHorizontal: "icon-link-single-horizontal",
    linkDoubleDiagonalIcon: "icon-link-double-diagonal",
}