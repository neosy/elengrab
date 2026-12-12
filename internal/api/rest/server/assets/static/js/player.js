// -------------------------------------------------------------
// Player Overlay Logic
// Handles video/audio playback in modal overlay or bottom bar
// -------------------------------------------------------------

import { CLASS_NAMES as CONST_CLASS_NAMES, MEDIA_WATCH, EVENT_NAMES, STORAGE_KEYS } from './constants.js';
import * as watchAPI from './watch-api.js';
import * as playerUtils from './player-utils.js';
import * as dialog from "./dialog.js"
import { openConfirmDialog } from "./confirm-dialog.js"
import {PlaybackQueue} from "./playback-queue.js";

/**
 * @typedef {import("./playback-queue.js").PlaybackQueueData} PlaybackQueueData
 */

const PLAYER_HASH = "#player"
const PLAYBACK_QUEUE_VERSION = 1;

const CLASS_NAMES = {
    ...CONST_CLASS_NAMES,

    mediaPlayerQueue: "media-player--queue",
    mediaPlayerQueueOpen: "media-player--queue-open",

    mediaResultRow: CONST_CLASS_NAMES.mediaResult.row,
    rowPlayButton: "media-play-button",

    thumbnailAddQueue: "media-result__thumbnail-toggle--add-queue",

    isPlayerAttached: "is-player-attached",

    mediaPlayerWrapper: "media-player__wrapper",
    mediaPlayerClickArea: "media-player__click-area",
    mediaPlayerCloseButton: "media-player__control--close",
    mediaPlayerMinimizeButton: "media-player__control--minimize",

    showControls: "media-player__video--show-controls",
    videoPlayerMinimized: "media-player__video--minimized",

    videoPlayer: "media-player__video-player",
    audioPlayer: "media-player__audio-player",

    audioPlayerPortrait: "media-player__audio-player--portrait",

    videoPlayerOverlayTitle: "media-player__video-overlay-title",

    mediaPlayerInfoTitle: "media-player__info-title",
    mediaPlayerInfoQueue: "media-player__info-queue",
    mediaPlayerInfoQueuePosition: "media-player__info-queue-position-value",
    mediaPlayerInfoQueueToogle: "media-player__info-queue-toggle",
    mediaPlayerInfoQueuePrev: "media-player__info-queue-prev",
    mediaPlayerInfoQueueNext: "media-player__info-queue-next",

    playingDuration: "playing-overlay__duration-value",
    playingProgress: "playing-overlay__progress-value",
};

const CLASS_SELECTORS = Object.fromEntries(
    Object.entries(CLASS_NAMES)
        .filter(([, value]) => typeof value === "string")
        .map(([key, value]) => [key, `.${value}`])
);

const CSS_VARIABLE_NAMES = {
    watchBuffer: "--watch-buffer",
    watchProgress: "--watch-progress"
};

const DOM_IDS = {
    mediaPlayer: "media-player",

    videoPlayerContainer: "media-player-video",
    audioPlayerContainer: "media-player-audio",

    videoPlayingOverlay: "media-player-video-playing-overlay",
    audioPlayingOverlay: "media-player-audio-playing-overlay",

    row: (id) => `row-${id}`,
};

const DOM_ELEMENTS = {
    mediaPlayer: null,

    videoPlayerContainer: null,
    audioPlayerContainer: null,

    videoPlayer: null,
    audioPlayer: null,

    videoPlayerOverlayTitle: null,
    videoPlayerTitle: null,
    audioPlayerTitle: null,
    videoPlayerQueue: null,
    audioPlayerQueue: null,

    videoPlayerMinimizeButton: null,
    videoPlayerCloseButton: null,
    audioPlayerClickArea: null,
    audioPlayerCloseButton: null,

    videoPlayingOverlay: null,
    videoPlayingDuration: null,
    videoProgressValue: null,

    audioPlayingOverlay: null,
    audioPlayingDuration: null,
    audioProgressValue: null,
}  

function initDomElements(elements = DOM_ELEMENTS) {   
    elements.mediaPlayer = document.getElementById(DOM_IDS.mediaPlayer);
    elements.videoPlayerContainer = document.getElementById(DOM_IDS.videoPlayerContainer);
    elements.audioPlayerContainer = document.getElementById(DOM_IDS.audioPlayerContainer);

    elements.videoPlayingOverlay = document.getElementById(DOM_IDS.videoPlayingOverlay);
    elements.audioPlayingOverlay = document.getElementById(DOM_IDS.audioPlayingOverlay);

    if (elements.videoPlayerContainer) {
        elements.videoPlayer = elements.videoPlayerContainer.querySelector(CLASS_SELECTORS.videoPlayer);
        elements.videoPlayerOverlayTitle = elements.videoPlayerContainer.querySelector(CLASS_SELECTORS.videoPlayerOverlayTitle);
        elements.videoPlayerTitle = elements.videoPlayerContainer.querySelector(CLASS_SELECTORS.mediaPlayerInfoTitle);
        elements.videoPlayerQueue = elements.videoPlayerContainer.querySelector(CLASS_SELECTORS.mediaPlayerInfoQueue);
        elements.videoPlayerMinimizeButton = elements.videoPlayerContainer.querySelector(CLASS_SELECTORS.mediaPlayerMinimizeButton)
        elements.videoPlayerCloseButton = elements.videoPlayerContainer.querySelector(CLASS_SELECTORS.mediaPlayerCloseButton)
    }

    if (elements.audioPlayerContainer) {
        elements.audioPlayer = elements.audioPlayerContainer.querySelector(CLASS_SELECTORS.audioPlayer);
        elements.audioPlayerTitle = elements.audioPlayerContainer.querySelector(CLASS_SELECTORS.mediaPlayerInfoTitle);
        elements.audioPlayerQueue = elements.audioPlayerContainer.querySelector(CLASS_SELECTORS.mediaPlayerInfoQueue);
        elements.audioPlayerClickArea = elements.audioPlayerContainer.querySelector(CLASS_SELECTORS.mediaPlayerClickArea);
        elements.audioPlayerCloseButton = elements.audioPlayerContainer.querySelector(CLASS_SELECTORS.mediaPlayerCloseButton)
    }

    if (elements.videoPlayingOverlay) {
        elements.videoPlayingDuration = elements.videoPlayingOverlay.querySelector(CLASS_SELECTORS.playingDuration)
        elements.videoProgressValue = elements.videoPlayingOverlay.querySelector(CLASS_SELECTORS.playingProgress)
    }

    if (elements.audioPlayingOverlay) {
        elements.audioPlayingDuration = elements.audioPlayingOverlay.querySelector(CLASS_SELECTORS.playingDuration)
        elements.audioProgressValue = elements.audioPlayingOverlay.querySelector(CLASS_SELECTORS.playingProgress)
    }
}

/**
 * @typedef {Object} PlaybackItem
 * @property {string} id
 * @property {string} url
 * @property {string} title
 * @property {number} duration
 * @property {string} thumbnailUrl
 * @property {boolean} thumbnailIsPortrait
 * @property {boolean} isAudio
*/

/**
 * Creates a playback item from a media result row.
 *
 * @param {HTMLElement} row
 * @returns {PlaybackItem|null}
 */
function createPlaybackItem(row) {
    const id = row.dataset.itemId;
    const url = row.dataset.media;

    if (!id || !url) return null;

    return {
        id: id,
        url: url,
        title: row.dataset.title || "",
        duration: Number(row.dataset.duration) || 0,
        thumbnailUrl: row.dataset.thumbnail || "",
        thumbnailIsPortrait: row.dataset.thumbnailIsPortrait === "true",
        isAudio: row.dataset.isAudio === "true",
    };
}

class WatchTracker {
    constructor() {
        this.tracker = null;
    }

    init(player, itemId) {
        if (!player) return;
        if (this.tracker !== null) return;

        this.tracker = new watchAPI.MediaWatchTracker(player, itemId);
        this.tracker.init();
    }

    async destroy() {
        if (this.tracker === null) return;

        await this.tracker.destroy();
        this.tracker = null;
    }
}

const mediaPlayer = {
    overlayTargetSelector: "",

    isAudio: false,
    isOpen: false,

    isPortrait: false,

    playerContainer: null,
    player: null,
    playerTitle: null,
    playerQueue: null,

    playingItemId: "",

    /** @type {HTMLElement|null} */
    playingRow: null,

    /** @type {PlaybackItem|null} */
    playingItem: null,

    queue: new PlaybackQueue({
        version: PLAYBACK_QUEUE_VERSION,
        storageKey: STORAGE_KEYS.playback.queue,
    }),
    watchTracker: new WatchTracker(),
   
    cleanupHandlers: null,

    unload() {
        this.player?.removeAttribute("src");
        this.player?.load();
    },

    /**
     * Clears the media player state.
     *
     * @param {Object} [options]
     * @param {boolean} [options.clearQueue=true] Whether to clear the playback queue.
     */
    clear(options = {}) {
        const {
            clearQueue = true,
        } = options;

        this.cleanupHandlers?.();
        this.cleanupHandlers = null;

        this.isAudio = false;
        this.isOpen = false;

        this.isPortrait = false;

        if (this.player) {
            if (this.player.paused) {
                this.unload();
            } else {
                this.player.addEventListener("pause", () => this.unload(), { once: true });
                this.player.pause();
            }    

            this.playerContainer = null;
            this.player = null;
            this.playerTitle = null;
            this.playerQueue = null
        }

        this.playingItemId = "";
        this.playingRow = null;
        this.playingItem = null;

        if (clearQueue) {
            this.queue.clear();
        }

        this.syncWithHash();
    },

    /**
     * @param {HTMLElement|null} row
     * @param {PlaybackItem|null} item
     * @param {Object} [options]
     * @param {boolean} [options.autoplay=true]
     * @param {number} [options.playbackIndex] Index of the item in playbackOrder.
     * @param {boolean} [options.resetPosition=false] Whether to reset playback position to the beginning.
     */
    async play(row = null, item = null, options = {}) {
        const {
            autoplay = true,
            playbackIndex = -1,
            resetPosition = false,
        } = options;

        const videoPlayer = DOM_ELEMENTS.videoPlayer;
        const audioPlayer = DOM_ELEMENTS.audioPlayer;

        if (!row && !item) return;

        if (!row) {
            row = document.getElementById(DOM_IDS.row(item.id));
        }

        if (row && !item) {
            item = createPlaybackItem(row);
        }

        if (!item) return;

        if (!this.queue.isEmpty() && this.playingItemId !== item.id && !this.queue.hasItem(item.id)) {
            this.queue.addItem(item, true);
        }

        const needMinimized = this.isMinimizedVideoPlayer() || this.isAudioPlayer() || (!this.queue.isEmpty() && !this.playingItemId);

        if (this.isOpen) {
            const index = this.queue.playbackIndexToItemIndex(playbackIndex);
            
            let isSameItem = item.id === this.playingItemId;
            if (!this.queue.isEmpty() && index !== -1) {
                isSameItem = index === this.queue.currentIndex;
            }

            if (isSameItem) {
                this.player.paused ? this.player.play() : this.player.pause();
                return;
            }

            if (this.isAudio === item.isAudio) {
                this.unload();
                this.watchTracker.destroy();
            } else {
                await this.reset();
            }
        }

        if (!this.queue.isEmpty()) {
            let index = this.queue.playbackIndexToItemIndex(playbackIndex);
            if (index === -1) {
                index = this.queue.findItemIndex(item.id);
            }
            this.queue.setCurrentIndex(index)
        }

        let positionMs = 0;

        if (!resetPosition) {
            positionMs = await watchAPI.getWatchPosition(item.id);

            if (positionMs < MEDIA_WATCH.startThresholdMs) {
                positionMs = 0;
            }
        }

        if (this.playingRow) {
            this.playingRow.classList.remove(CLASS_NAMES.player.isAttached);
        }

        if (row) {
            row.classList.add(CLASS_NAMES.player.isAttached);
        }

        this.playingItem = item;
        this.playingItemId = item.id;
        this.playingRow = row;
        this.isAudio = item.isAudio;
        this.isPortrait = item.thumbnailIsPortrait;
        this.playerContainer = this.isAudio ? DOM_ELEMENTS.audioPlayerContainer : DOM_ELEMENTS.videoPlayerContainer;
        this.player = this.isAudio ? audioPlayer : videoPlayer;
        this.playerTitle = this.isAudio ? DOM_ELEMENTS.audioPlayerTitle : DOM_ELEMENTS.videoPlayerTitle;
        this.playerQueue = this.isAudio ? DOM_ELEMENTS.audioPlayerQueue : DOM_ELEMENTS.videoPlayerQueue;
        this.player.controls = true;
        this.player.autoplay = autoplay;
        this.player.loop = this.queue.isEmpty() ? this.playingRow?.dataset.loop === "true" : false;

        if (!this.isAudio) {
            document.dispatchEvent(new Event(EVENT_NAMES.videoPlayerOpened));
        }

        this.player.addEventListener("loadedmetadata", () => {
            if (positionMs > 0) {
                this.player.currentTime = positionMs / 1000;
            }
        }, { once: true });

        this.isOpen = true
        this.player.src = item.url;

        if (this.playerTitle) {
            this.playerTitle.textContent = item.title;
        }

        this.syncWithHash();
        this.initPlayerHandlers();

        if (this.isAudio) {
            this.player.style.backgroundImage = `url("${item.thumbnailUrl}")`;
            this.player.classList.toggle(CLASS_NAMES.audioPlayerPortrait, this.isPortrait);

            document.body.style.overflow = "";
        } else {
            this.updateBlockingState();

            if (needMinimized && !this.isMinimizedVideoPlayer()) {
                this.toggleMinimizeVideoPlayer();
            }

            if (DOM_ELEMENTS.videoPlayerOverlayTitle) {
                DOM_ELEMENTS.videoPlayerOverlayTitle.textContent = item.title;
            }
        } 

        this.player.focus({ preventScroll: true });

        this.showPlayingOverlay();

        requestAnimationFrame(() => {
            document.body.classList.add(CLASS_NAMES.body.mediaPlayer);
            document.body.classList.add(this.isAudio ? CLASS_NAMES.body.mediaPlayerAudio : CLASS_NAMES.body.mediaPlayerVideo);
        });

        this.updateBodyState();
        this.updateQueuePositionUI();

        if (item.id) {
            this.watchTracker.init(this.player, item.id)
        }
    },

    resetPlaybackState() {
        history.replaceState(null, "", location.pathname + location.search);

        if (this.playingRow) {
            this.playingRow.classList.remove(CLASS_NAMES.player.isAttached);
        }
    },

    resetPlayerUI() {
        document.body.style.overflow = "";

        document.body.classList.remove(CLASS_NAMES.body.mediaPlayer);
        document.body.classList.remove(CLASS_NAMES.body.mediaPlayerVideo);
        document.body.classList.remove(CLASS_NAMES.body.mediaPlayerAudio);
        document.body.classList.remove(CLASS_NAMES.body.playerPaused);
        document.body.classList.remove(CLASS_NAMES.body.playerSoundOn);

        document.documentElement.classList.remove(CLASS_NAMES.ui.blockingActive);
    },

    async reset() {
        if (this.player) {
            if (!this.player.paused) {
                this.player.pause();
            }
        }

        this.resetPlaybackState();

        this.clear({
            clearQueue: false,
        });

        this.resetPlayerUI();

        await this.watchTracker.destroy();
    },

    async close() {
        if (this.player) {
            if (!this.player.paused) {
                this.player.pause();
            }
        }

        this.resetPlaybackState();
        this.toggleQueueListExpansionUI(false);

        this.clear();

        this.resetPlayerUI();

        DOM_ELEMENTS.videoPlayerContainer?.classList.remove(CLASS_NAMES.videoPlayerMinimized);
        DOM_ELEMENTS.mediaPlayer?.classList.remove(CLASS_NAMES.mediaPlayerQueue);

        await this.watchTracker.destroy();
    },

    /**
     * @returns {HTMLElement|null}
     */
    getOverlayTarget() {
        return this.playingRow?.querySelector(this.overlayTargetSelector) ?? null;
    },

    isVideoPlayer() {
        return this.isOpen && !this.isAudio;
    },

    isAudioPlayer() {
        return this.isOpen && this.isAudio;
    },

    isMinimizedVideoPlayer() {
        return this.isOpen && !this.isAudio && DOM_ELEMENTS.videoPlayerContainer.classList.contains(CLASS_NAMES.videoPlayerMinimized);
    },

    isFullVideoPlayer() {
        return this.isOpen && !this.isAudio && !this.isMinimizedVideoPlayer();
    },

    updateBodyState() {
        document.body.classList.toggle(CLASS_NAMES.body.playerPaused, this.player.paused);
        document.body.classList.toggle(CLASS_NAMES.body.playerSoundOn, !this.player.paused && !this.player.muted);
    },

    updateBlockingState() {
        document.documentElement.classList.toggle(CLASS_NAMES.ui.blockingActive, !this.isMinimizedVideoPlayer());
    },

    toggleMinimizeVideoPlayer() {
        DOM_ELEMENTS.videoPlayerContainer.classList.toggle(CLASS_NAMES.videoPlayerMinimized);

        const label = this.isMinimizedVideoPlayer() ? "Restore player" : "Minimize player";

        DOM_ELEMENTS.videoPlayerMinimizeButton.title = label;
        DOM_ELEMENTS.videoPlayerMinimizeButton.setAttribute("aria-label", label);

        this.updateBlockingState();
        this.syncWithHash();
    },

    // Returns true if the current URL hash matches the player hash.
    isHash() {
        return window.location.hash === PLAYER_HASH;
    },

    // Removes the hash from the URL if present, without adding a history entry.
    clearHash() {
        if (!this.isHash()) return;

        history.replaceState(
            history.state,
            "",
            window.location.pathname + window.location.search
        );
    },

    // Player Overlay Functions
    syncWithHash() {
        if (!this.isOpen) {
            this.clearHash();
            return;
        }

        if (this.isAudio) {
            this.clearHash();
            return;
        }

        if (this.isMinimizedVideoPlayer()) {
            this.clearHash();
            return;
        }
        
        history.pushState({ player: true }, "", PLAYER_HASH);
    },

    initVideoHandlers() {
        if (!DOM_ELEMENTS.videoPlayerContainer) return;

        const videoContainer = DOM_ELEMENTS.videoPlayerContainer;
        const wrapper = videoContainer.querySelector(CLASS_SELECTORS.mediaPlayerWrapper);
        if (!wrapper) return;

        let controlsTimeout;

        const showControls = () => {
            if (!this.isOpen) {
                return;
            }

            videoContainer.classList.add(CLASS_NAMES.showControls);

            clearTimeout(controlsTimeout);

            controlsTimeout = setTimeout(() => {
                videoContainer.classList.remove(CLASS_NAMES.showControls);
            }, 3000);
        };

        const handlePlay = () => {
            showControls();
            document.body.classList.remove(CLASS_NAMES.body.playerPaused);
            this.updateBodyState();
        };

        const handlePause = () => {
            showControls();
            this.updateBodyState();
        };

        const handleVolumeChange = () => {
            showControls();
            this.updateBodyState();
        };

        const handleTimeUpdate = () => {
            playerUtils.updateRemainingDuration(DOM_ELEMENTS.videoPlayingDuration, this.player)

            playerUtils.updateProgress(
                null,
                DOM_ELEMENTS.videoProgressValue,
                this.player,
                {
                    watchBuffer: CSS_VARIABLE_NAMES.watchBuffer,
                    watchProgress: CSS_VARIABLE_NAMES.watchProgress,
                }
            )
        }

        const handleEnded = () => {
            if (!this.queue.isEmpty()) {
                this.playNext({autoplay: true});
            }
        }

        const handleNextTrack = () => {
            mediaPlayer.playNext();
        }

        const handlePrevTrack = () => {
            mediaPlayer.playPrev();
        }

        videoContainer.addEventListener("mouseenter", showControls);
        this.player.addEventListener("mousemove", showControls);
        this.player.addEventListener("play", handlePlay);
        this.player.addEventListener("pause", handlePause);
        this.player.addEventListener("click", showControls);
        this.player.addEventListener("touchstart", showControls);
        this.player.addEventListener("volumechange", handleVolumeChange);
        this.player.addEventListener("timeupdate", handleTimeUpdate);
        this.player.addEventListener("ended", handleEnded);

        if ("mediaSession" in navigator) {
            navigator.mediaSession.setActionHandler("nexttrack", handleNextTrack);
            navigator.mediaSession.setActionHandler("previoustrack", handlePrevTrack);
        }

        showControls();
        
        this.cleanupHandlers = () => {
            videoContainer.removeEventListener("mouseenter", showControls);
            this.player.removeEventListener("mousemove", showControls);
            this.player.removeEventListener("play", handlePlay);
            this.player.removeEventListener("pause", handlePause);
            this.player.removeEventListener("click", showControls);
            this.player.removeEventListener("touchstart", showControls);
            this.player.removeEventListener("volumechange", handleVolumeChange);
            this.player.removeEventListener("timeupdate", handleTimeUpdate);
            this.player.removeEventListener("ended", handleEnded);

            if ("mediaSession" in navigator) {
                navigator.mediaSession.setActionHandler("nexttrack", null);
                navigator.mediaSession.setActionHandler("previoustrack", null);
            }

            clearTimeout(controlsTimeout);

            videoContainer.classList.remove(CLASS_NAMES.showControls);
        };
    },

    initAudioHandlers() {
        const handlePlay = () => {
            this.updateBodyState();
        };

        const handlePause = () => {
            this.updateBodyState();
        };

        const handleVolumeChange = () => {
            this.updateBodyState();
        };

        const handleTimeUpdate = () => {
            playerUtils.updateRemainingDuration(DOM_ELEMENTS.audioPlayingDuration, this.player)

            playerUtils.updateProgress(
                null,
                DOM_ELEMENTS.audioProgressValue,
                this.player,
                {
                    watchBuffer: CSS_VARIABLE_NAMES.watchBuffer,
                    watchProgress: CSS_VARIABLE_NAMES.watchProgress,
                }
            )
        }

        const handleEnded = () => {
            if (!this.queue.isEmpty()) {
                this.playNext({autoplay: true});
            }
        }

        const handleNextTrack = () => {
            mediaPlayer.playNext();
        }

        const handlePrevTrack = () => {
            mediaPlayer.playPrev();
        }

        this.player.addEventListener("play", handlePlay);
        this.player.addEventListener("pause", handlePause);
        this.player.addEventListener("volumechange", handleVolumeChange);
        this.player.addEventListener("timeupdate", handleTimeUpdate);
        this.player.addEventListener("ended", handleEnded);

        if ("mediaSession" in navigator) {
            navigator.mediaSession.setActionHandler("nexttrack", handleNextTrack);
            navigator.mediaSession.setActionHandler("previoustrack", handlePrevTrack);
        }

        this.cleanupHandlers = () => {
            this.player.removeEventListener("play", handlePlay);
            this.player.removeEventListener("pause", handlePause);
            this.player.removeEventListener("volumechange", handleVolumeChange);
            this.player.removeEventListener("timeupdate", handleTimeUpdate);
            this.player.removeEventListener("ended", handleEnded);

            if ("mediaSession" in navigator) {
                navigator.mediaSession.setActionHandler("nexttrack", null);
                navigator.mediaSession.setActionHandler("previoustrack", null);
            }
        };
    },

    initPlayerHandlers() {
        if (this.isAudio) {
            this.initAudioHandlers();
        } else {
            this.initVideoHandlers();
        }
    },

    /**
     * Adds a media item to the playback queue.
     *
     * @param {HTMLElement} row Media item row element.
     * @param {boolean} [next=false] Whether to add the item immediately after the current item.
     */
    addToQueue(row, next = false) {
        const item = createPlaybackItem(row);
        if (!item) return;

        if (this.isOpen && this.queue.isEmpty() && this.playingItemId !== item.id) {
            this.queue.addItem(this.playingItem);    
        }

        this.queue.addItem(item, next);

        if (this.player) {
            this.player.loop = false;
        }

        if (!this.isOpen) {
            mediaPlayer.play(row, item, {autoplay: false});
        }

        this.updateQueuePositionUI();
    },

    /**
     * @param {Object} [options]
     * @param {boolean} [options.autoplay=true]
     */
    playNext(options = {}) {
        let {
            autoplay,
        } = options;

        if (!this.isOpen || this.queue.isEmpty()) {
            return;
        }
        
        const nextIndex = this.queue.nextIndex();
        if (nextIndex === -1) return;

        const nextItem = this.queue.findItemByIndex(nextIndex);
        if (!nextItem) return;

        if (!autoplay) {
            autoplay = this.player && !this.player.paused;
        }

        this.play(null, nextItem, 
            {
                autoplay: autoplay,
                playbackIndex: this.queue.itemIndexToPlaybackIndex(nextIndex),
                resetPosition: true,
            },
        );
    },

    /**
     * @param {Object} [options]
     * @param {boolean} [options.autoplay=true]
     */
    playPrev(options = {}) {
        let {
            autoplay,
        } = options;

        if (!this.isOpen || this.queue.isEmpty()) {
            return;
        }

        const prevIndex = this.queue.prevIndex();
        if (prevIndex === -1) return;

        const prevItem = this.queue.findItemByIndex(prevIndex);
        if (!prevItem) return;

        if (!autoplay) {
            autoplay = this.player && !this.player.paused;
        }

        this.play(null, prevItem, 
            {
                autoplay: autoplay,
                playbackIndex: this.queue.itemIndexToPlaybackIndex(prevIndex),
                resetPosition: true,
            },
        );
    },

    showPlayingOverlay() {
        const overlayTarget = this.getOverlayTarget();

        if (!overlayTarget) return;

        if (this.isAudio) {
            showAudioPlayingOverlay(overlayTarget);
        } else {
            showVideoPlayingOverlay(overlayTarget);
        }
    },

    /**
     * Updates the playback queue position.
     */
    updateQueuePositionUI() {
        DOM_ELEMENTS.mediaPlayer?.classList.toggle(CLASS_NAMES.mediaPlayerQueue, !this.queue.isEmpty());

        const elInfoPosition = this.playerContainer?.querySelector(CLASS_SELECTORS.mediaPlayerInfoQueuePosition);

        if (elInfoPosition) {
            elInfoPosition.textContent = `${this.queue.currentNumber()} / ${this.queue.count()}`;
        }

    },

    /**
     * Toggles or sets the playback queue list expansion.
     *
     * @param {boolean} [expanded] Whether to expand or collapse the queue list.
     * @returns {boolean} Whether the queue list is expanded.
     */
    toggleQueueListExpansionUI(expanded) {
        if (!DOM_ELEMENTS.mediaPlayer) return;

        const isQueueOpen = DOM_ELEMENTS.mediaPlayer.classList.toggle(CLASS_NAMES.mediaPlayerQueueOpen, expanded);

        console.log(isQueueOpen ? "Queue opened" : "Queue closed");

        return isQueueOpen ?? false;
    },

    /**
     * Checks whether the playback queue list is expanded.
     *
     * @returns {boolean} Whether the queue list is expanded.
     */
    isQueueListExpanded() {
        return this.playerContainer?.classList.contains(CLASS_NAMES.mediaPlayerQueueOpen) ?? false;
    },    
};

/**
 * @param {HTMLElement} playerContainer Media player container.
 * @param {string} overlayTargetSelector CSS selector of the element to move the audio overlay into.
 * @returns {{addToQueue: (row: HTMLElement, next?: boolean) => void}} Player methods.
 */
export function initPlayer(playerContainer, overlayTargetSelector) {
    if (!playerContainer) return;

    initDomElements();

    const videoContainer = DOM_ELEMENTS.videoPlayerContainer;
    const audioContainer = DOM_ELEMENTS.audioPlayerContainer;
    const videoPlayer = DOM_ELEMENTS.videoPlayer;
    const audioPlayer = DOM_ELEMENTS.audioPlayer;

    if (!videoContainer || !audioContainer || !videoPlayer || !audioPlayer) return;

    mediaPlayer.overlayTargetSelector = overlayTargetSelector;
    mediaPlayer.syncWithHash();

    const closePlayer = async () => {
        let shouldClose = true;

        if (!mediaPlayer.queue.isEmpty()) {
            const result = await openConfirmDialog({
                name: "close-player",
                title: "The queue will be cleared",
                message: "Close the player?",
                confirmText: "Close player",
            });

            shouldClose = result === dialog.DIALOG_RESULTS.ok;
        }

        if (shouldClose) {
            await mediaPlayer.close();
        }
    };

    DOM_ELEMENTS.videoPlayerCloseButton.addEventListener("click", closePlayer);
    DOM_ELEMENTS.videoPlayerMinimizeButton.addEventListener("click", () => mediaPlayer.toggleMinimizeVideoPlayer());
    DOM_ELEMENTS.audioPlayerCloseButton.addEventListener("click", closePlayer);

    document.addEventListener("click", async (event) => {
        const addQueueBtn = event.target.closest(CLASS_SELECTORS.thumbnailAddQueue);
        if (addQueueBtn) {
            const row = addQueueBtn.closest(CLASS_SELECTORS.mediaResultRow);
            if (!row) return;

            mediaPlayer.addToQueue(row);

            return;
        }

        const playBtn = event.target.closest(CLASS_SELECTORS.rowPlayButton);
        if (!playBtn) return;

        const row = playBtn.closest(CLASS_SELECTORS.mediaResultRow);
        if (!row) return;

        mediaPlayer.play(row);
    });

    // Handle middle-click on play button to open in new tab (for videos only)
    document.addEventListener('pointerdown', (e) => {
        if (e.button !== 1) return;

        const el = e.target;
        if (!(el instanceof Element)) return;

        const playBtn = el.closest(CLASS_SELECTORS.rowPlayButton);
        if (!playBtn) return;

        const row = playBtn.closest(CLASS_SELECTORS.mediaResultRow);
        const isAudio = row.dataset.isAudio === "true";

        if (isAudio) return; // To open in new tab only applies to videos
        
        if (e.button === 1) {
            e.preventDefault();
            window.open(playBtn.dataset.watchUrl, '_blank', 'noopener,noreferrer');
            return;
        }
    });

    // Close overlay on background click (video only)
    videoContainer.addEventListener("click", (event) => {
        if (event.target === videoContainer) mediaPlayer.close();
    });


    // Global ESC handler
    document.addEventListener("keydown", (event) => {
        if (event.key === "Escape" &&  mediaPlayer.isFullVideoPlayer()) mediaPlayer.close();
    });

    // Close the full video player when its hash is removed or changed.
    window.addEventListener("hashchange", () => {
        if (mediaPlayer.isFullVideoPlayer() && !mediaPlayer.isHash()) {
            mediaPlayer.close();
        }
    });

    audioPlayer.addEventListener("click", () => {
        if (audioPlayer.paused) {
            audioPlayer.play();
        } else {
            audioPlayer.pause();
        }
    });

    DOM_ELEMENTS.audioPlayerClickArea.addEventListener("click", () => {
        if (audioPlayer.paused) {
            audioPlayer.play();
        } else {
            audioPlayer.pause();
        }
    });

    videoContainer.querySelector(CLASS_SELECTORS.mediaPlayerInfoQueueToogle)?.addEventListener("click", () => {
        mediaPlayer.toggleQueueListExpansionUI();
    });
    audioContainer.querySelector(CLASS_SELECTORS.mediaPlayerInfoQueueToogle)?.addEventListener("click", () => {
        mediaPlayer.toggleQueueListExpansionUI();
    });

    videoContainer.querySelector(CLASS_SELECTORS.mediaPlayerInfoQueuePrev)?.addEventListener("click", () => {
        mediaPlayer.playPrev();
    });
    audioContainer.querySelector(CLASS_SELECTORS.mediaPlayerInfoQueuePrev)?.addEventListener("click", () => {
        mediaPlayer.playPrev();
    });

    videoContainer.querySelector(CLASS_SELECTORS.mediaPlayerInfoQueueNext)?.addEventListener("click", () => {
        mediaPlayer.playNext();
    });
    audioContainer.querySelector(CLASS_SELECTORS.mediaPlayerInfoQueueNext)?.addEventListener("click", () => {
        mediaPlayer.playNext();
    });

    if (!mediaPlayer.queue.isEmpty()) {
        mediaPlayer.play(null, mediaPlayer.queue.currentOrFirstItem(), 
            {
                playbackIndex: mediaPlayer.queue.currentPlaybackIndex(),
                autoplay: false
            },
        );
    }

    return {
        addToQueue: mediaPlayer.addToQueue.bind(mediaPlayer),
    };
}

function showAudioPlayingOverlay(target) {
    if (!target || !DOM_ELEMENTS.audioPlayingOverlay) return;

    target.append(DOM_ELEMENTS.audioPlayingOverlay);
}

function showVideoPlayingOverlay(target) {
    if (!target || !DOM_ELEMENTS.videoPlayingOverlay) return;

    target.append(DOM_ELEMENTS.videoPlayingOverlay);
}
