import * as watchAPI from './watch-api.js';
import { CLASS_NAMES as CONST_CLASS_NAMES, MEDIA_WATCH, EVENT_NAMES } from './constants.js';
import { isMobileScreen } from './browser.js';
import * as playerUtils from './player-utils.js';

const CLASS_NAMES = {
    ...CONST_CLASS_NAMES,

    previewPlaying: "video-preview-playing",

    isPlaying: "is-playing",
    isSoundOff: "is-sound-off",
};

const CLASS_SELECTORS = Object.fromEntries(
    Object.entries(CLASS_NAMES).map(([key, value]) => [
        key,
        typeof value === "string"
            ? `.${value}`
            : Object.fromEntries(
                Object.entries(value).map(([nestedKey, nestedValue]) => [
                    nestedKey,
                    `.${nestedValue}`,
                ])
            ),
    ])
);

const CSS_VARIABLE_NAMES = {
    watchBuffer: "--video-preview-watch-buffer",
    watchProgress: "--video-preview-watch-progress"
};

const DOM_IDS = {
    row: (id) => `row-${id}`,
}

const DOM_ELEMENTS = {
    soundButton: null,
    playingButton: null,
    preview: {
        container: null,
        player: null,

        durationRemaining: null,
        progressValue: null,
        progressBuffer: null,

        isAvailable() {
            return Boolean(this.container && this.player);
        },
    },
}

const PREVIEW_STATE = {
    hoverTimer: null,
    scrollTimer: null,

    currentItemId: null,
    currentVideoUrl: null,
    currentEnded: false,

    updateCenteredRequestId: 0,
    showVideoPreviewRequestId: 0,

    muted: true,

    watchTracker: null,

    clear() {
        clearTimeout(this.hoverTimer);
        this.currentItemId = null;
        this.currentVideoUrl = null;
        this.currentEnded = false;
    },
};

function initDomElements() {
    DOM_ELEMENTS.preview.container = document.getElementById("video-preview-container");
    DOM_ELEMENTS.preview.player = document.getElementById("video-preview-player");
    DOM_ELEMENTS.preview.durationRemaining = document.getElementById("video-preview-duration-remaining");
    DOM_ELEMENTS.preview.progressValue = document.getElementById("video-preview-watch-progress-value");
    DOM_ELEMENTS.preview.progressBuffer = document.getElementById("video-preview-watch-progress-buffer");

    DOM_ELEMENTS.soundButton = document.getElementById("video-preview-toggle-sound");
    DOM_ELEMENTS.playingButton = document.getElementById("video-preview-toggle-play-pause");
    DOM_ELEMENTS.addToQueueButton = document.getElementById("video-preview-toggle-add-queue");
}

/**
 * Handles adding a video to the playback queue.
 *
 * @param {(row: HTMLElement, next?: boolean) => void} onAddToQueue Callback for adding a video to the queue.
 */
export function initVideoPreview(onAddToQueue) {
    initDomElements();

    if (!DOM_ELEMENTS.preview.isAvailable()) {
        return;
    }

    DOM_ELEMENTS.preview.container.hidden = true;

    DOM_ELEMENTS.preview.player.muted = PREVIEW_STATE.muted;
    DOM_ELEMENTS.preview.player.playsInline = true;

    initWatchTracker(DOM_ELEMENTS.preview.player);

    document.addEventListener(EVENT_NAMES.videoPreviewStop, () => {
        hideVideoPreview();
    });

    document.addEventListener(EVENT_NAMES.videoPlayerOpened, () => {
        hideVideoPreview();
    });

    if (DOM_ELEMENTS.soundButton !== null) {
        DOM_ELEMENTS.soundButton.addEventListener("click", (event) => {
            event.stopPropagation();
            event.preventDefault();

            toggleSound();
        });    
    }

    if (DOM_ELEMENTS.playingButton !== null) {
        DOM_ELEMENTS.playingButton.addEventListener("click", (event) => {
            event.stopPropagation();
            event.preventDefault();

            togglePlaying();
        });    
    }

    if (DOM_ELEMENTS.addToQueueButton !== null) {
        DOM_ELEMENTS.addToQueueButton.addEventListener("click", (event) => {
            event.stopPropagation();

            if (!onAddToQueue) return;

            const button = event.currentTarget;
            if (!button) return;

            const row = button.closest(CLASS_SELECTORS.mediaResult.row);
            if (!row) return;

            onAddToQueue(row);
        });    
    }

    const playbackEventHandler = () => {
        const isPlaying = !DOM_ELEMENTS.preview.player.paused;

        DOM_ELEMENTS.preview.container.classList.toggle(CLASS_NAMES.isPlaying, isPlaying);

        const title = isPlaying ? "Pause" : "Play";

        DOM_ELEMENTS.playingButton.setAttribute("title", title);
        DOM_ELEMENTS.playingButton.setAttribute("aria-label", title);
    }

    const volumeChangeHandler = () => {
        DOM_ELEMENTS.preview.container.classList.toggle(CLASS_NAMES.isSoundOff, PREVIEW_STATE.muted);

        const title = PREVIEW_STATE.muted
            ? "Turn on the sound"
            : "Turn off the sound";

        DOM_ELEMENTS.soundButton.setAttribute("title", title);
        DOM_ELEMENTS.soundButton.setAttribute("aria-label", title);
    }

    DOM_ELEMENTS.preview.player.addEventListener("play", playbackEventHandler);
    DOM_ELEMENTS.preview.player.addEventListener("pause", playbackEventHandler);   
    DOM_ELEMENTS.preview.player.addEventListener("volumechange", volumeChangeHandler);
}

function toggleSound() {
    DOM_ELEMENTS.preview.player.muted = !DOM_ELEMENTS.preview.player.muted;
    PREVIEW_STATE.muted = DOM_ELEMENTS.preview.player.muted;
}

function togglePlaying() {
    if (DOM_ELEMENTS.preview.player.paused) {
        DOM_ELEMENTS.preview.player.play();
    } else {
        DOM_ELEMENTS.preview.player.pause();
    }
}

function initWatchTracker(video) {
    if (!video) {
        return;
    }

    PREVIEW_STATE.watchTracker = new watchAPI.MediaWatchTracker(video);
    PREVIEW_STATE.watchTracker.init();        
}

function setWatchTrackerItemId(itemId) {
    if (!PREVIEW_STATE.watchTracker) {
        return;
    }

    PREVIEW_STATE.watchTracker.setItemId(itemId);
}

export function initVideoPreviewHover(previewAreaContainer, previewTargetClassName, thumbClassName) {
    if (!previewAreaContainer) {
        return;
    }

    previewAreaContainer.addEventListener("mouseover", async (event) => {
        const previewTarget = event.target.closest(`.${previewTargetClassName}`);
        const thumbnailElement = previewTarget?.querySelector(`.${thumbClassName}`);

        if (!thumbnailElement) {
            return;
        }

        if (isMobileScreen()) {
            return false;
        }

        if (!shouldShowVideoPreview(previewTarget)) {
            return;
        }

        if (!previewAreaContainer.contains(previewTarget)) {
            return;
        }

        if (event.relatedTarget && previewTarget.contains(event.relatedTarget)) {
            return;
        }

        const itemId = String(previewTarget.dataset.itemId)
        if (itemId !== PREVIEW_STATE.currentItemId) {
            PREVIEW_STATE.currentEnded = false;
        }

        clearTimeout(PREVIEW_STATE.hoverTimer);

        PREVIEW_STATE.hoverTimer = setTimeout(async () => {
            if (PREVIEW_STATE.currentEnded) {
                return;
            }

            showVideoPreview(
                thumbnailElement,
                previewTarget,
            );
        }, 300);
    });

    previewAreaContainer.addEventListener("mouseout", (event) => {
        if (isMobileScreen()) return;

        const previewTarget = event.target.closest(`.${previewTargetClassName}`);

        if (!previewTarget || !previewAreaContainer.contains(previewTarget)) {
            return;
        }

        if (event.relatedTarget && previewTarget.contains(event.relatedTarget)) {
            return;
        }

        hideVideoPreview();
    });

    DOM_ELEMENTS.preview.player.addEventListener("ended", () => {
        PREVIEW_STATE.currentEnded = true;
        hideVideoPreview();
    });

    DOM_ELEMENTS.preview.player.addEventListener("timeupdate", updateVideoPreviewDuration);
}

export function shouldShowVideoPreview(previewTarget) {
    if (!previewTarget) {
        return false;
    }

    if (!isMobileScreen() && document.body.classList.contains(CLASS_NAMES.body.listView)) {
        return false;
    }

    if (!previewTarget.classList.contains(CLASS_NAMES.rowStatus.success)) {
        return false;
    }

    if (previewTarget.dataset.isAudio === "true") {
        return false;
    }

    if (previewTarget.classList.contains(CLASS_NAMES.player.isAttached)) {
        return false;
    }

    return Boolean(previewTarget.dataset.itemId && previewTarget.dataset.media);
}

export async function showVideoPreview(thumbnailElement, previewTarget) {
    const videoUrl = String(previewTarget.dataset.media)
    const itemId = String(previewTarget.dataset.itemId)
    const requestId = ++PREVIEW_STATE.showVideoPreviewRequestId;

    if (!DOM_ELEMENTS.preview.isAvailable()) {
        return;
    }

    if (isMobileScreen() && isVideoPlayerOpen()) {
        return;
    }

    const positionMs = await watchAPI.getWatchPosition(itemId);

    if (requestId !== PREVIEW_STATE.showVideoPreviewRequestId) {
        return
    }

    const itemEl = document.getElementById(DOM_IDS.row(itemId));
    if (itemEl) {
        if (itemEl.classList.contains(CLASS_NAMES.row.refreshing)) {
            return;
        }

        itemEl.classList.add(CLASS_NAMES.previewPlaying);
    }

    thumbnailElement.appendChild(DOM_ELEMENTS.preview.container);

    setWatchTrackerItemId(itemId);

    if (PREVIEW_STATE.currentVideoUrl !== videoUrl) {
        PREVIEW_STATE.currentVideoUrl = videoUrl;

        await new Promise(resolve => {
            DOM_ELEMENTS.preview.player.onloadedmetadata = resolve;
            DOM_ELEMENTS.preview.player.src = videoUrl;
        });        
    }

    if (requestId !== PREVIEW_STATE.showVideoPreviewRequestId) {
        return
    }

    if (positionMs < MEDIA_WATCH.startThresholdMs) {
        DOM_ELEMENTS.preview.player.currentTime = 0;
    } else {
        DOM_ELEMENTS.preview.player.currentTime = positionMs / 1000;
    }

    DOM_ELEMENTS.preview.player.playsInline = true;
    DOM_ELEMENTS.preview.player.loop = false;
    DOM_ELEMENTS.preview.player.muted = PREVIEW_STATE.muted || isMediaPlayerOpen();

    PREVIEW_STATE.currentItemId = itemId;

    try {
        await DOM_ELEMENTS.preview.player.play();

        if (!PREVIEW_STATE.currentItemId) {
            hideVideoPreview();
            return
        }

        DOM_ELEMENTS.preview.container.hidden = false;
        DOM_ELEMENTS.preview.container.classList.add(CLASS_NAMES.isPlaying);
    } catch (error) {
        console.warn(error);
        hideVideoPreview();
    }
}

export async function hideVideoPreview() {
    if (!DOM_ELEMENTS.preview.isAvailable()) {
        return;
    }

    ++PREVIEW_STATE.showVideoPreviewRequestId;

    const itemEl = document.getElementById(DOM_IDS.row(PREVIEW_STATE.currentItemId));
    if (itemEl) {
        itemEl.classList.remove(CLASS_NAMES.previewPlaying);
    }

    PREVIEW_STATE.clear();

    DOM_ELEMENTS.preview.container.hidden = true;

    const player = DOM_ELEMENTS.preview.player;

    const unloadVideo = () => {
        player.removeAttribute("src");
        player.load();
    };

    if (player.paused) {
        unloadVideo();
    } else {
        player.addEventListener("pause", unloadVideo, { once: true });
        player.pause();
    }    
}

function updateVideoPreviewDuration() {
    playerUtils.updateRemainingDuration(DOM_ELEMENTS.preview.durationRemaining, DOM_ELEMENTS.preview.player)

    playerUtils.updateProgress(
        DOM_ELEMENTS.preview.progressBuffer,
        DOM_ELEMENTS.preview.progressValue,
        DOM_ELEMENTS.preview.player,
        {
            watchBuffer: CSS_VARIABLE_NAMES.watchBuffer,
            watchProgress: CSS_VARIABLE_NAMES.watchProgress,
        }
    )
}

export function initVideoPreviewScroll(previewAreaContainer, previewTargetClassName, thumbClassName) {
    if (!previewAreaContainer) {
        return;
    }

    const refreshPreviewWithForce = (force=false) => {
        updateVideoPreview(previewAreaContainer, previewTargetClassName, thumbClassName, force);
    };    

    const refreshPreview = () => {
        refreshPreviewWithForce(false);
    };    

    window.addEventListener("scroll", refreshPreview, { passive: true });
    window.addEventListener("resize", refreshPreview);

    // We launch it immediately after opening the page.
    refreshPreview();

    return refreshPreviewWithForce;
}

function updateVideoPreview(previewAreaContainer, previewTargetClassName, thumbClassName, force=false) {
    if (!isMobileScreen()) {
        return;
    }

    if (PREVIEW_STATE.currentItemId) {
        const element = document.getElementById(DOM_IDS.row(PREVIEW_STATE.currentItemId));

        // Stop the current preview when less than 60% is visible.
        if (force || !element || !isElementVisibleEnough(element)) {
            hideVideoPreview();
        }
    }

    clearTimeout(PREVIEW_STATE.scrollTimer);

    PREVIEW_STATE.scrollTimer = setTimeout(() => {
        updateCenteredPreview(previewAreaContainer, previewTargetClassName, thumbClassName);
    }, 120);
}

function isElementInViewport(element) {
    const rect = element.getBoundingClientRect();

    return rect.bottom > 0 && rect.top < window.innerHeight;
}

async function updateCenteredPreview(previewAreaContainer, previewTargetClassName, thumbClassName) {
    const previewTarget = findCenteredElement(previewAreaContainer, previewTargetClassName);

    if (!previewTarget) {
        hideVideoPreview();
        return;
    }

    if (!shouldShowVideoPreview(previewTarget)) {
        return;
    }

    const itemId = previewTarget.dataset.itemId;

    if (itemId === PREVIEW_STATE.currentItemId) {
        return;
    }

    const requestId = ++PREVIEW_STATE.updateCenteredRequestId;

    hideVideoPreview();

    // While waiting for a response, the user has already scrolled through the list.
    if (requestId !== PREVIEW_STATE.updateCenteredRequestId) {
        return;
    }

    const thumbnail = previewTarget.querySelector(`.${thumbClassName}`);
    if (!thumbnail) {
        return;
    }

    await showVideoPreview(
        thumbnail,
        previewTarget,
    );
}

function isElementVisibleEnough(element, threshold = 0.6) {
    const rect = element.getBoundingClientRect();

    // Completely off-screen.
    if (rect.bottom <= 0 || rect.top >= window.innerHeight) {
        return false;
    }

    const visibleHeight =
        Math.min(rect.bottom, window.innerHeight) -
        Math.max(rect.top, 0);

    // More than 60% visible.
    return visibleHeight >= rect.height * threshold;
}

function findCenteredElement(previewAreaContainer, previewTargetClassName) {
    const viewportCenter = window.innerHeight / 2;

    let bestElement = null;
    let bestDistance = Number.MAX_VALUE;

    const items = previewAreaContainer.querySelectorAll(`.${previewTargetClassName}`);

    for (const item of items) {
        if (item.dataset.isAudio === "true") {
            continue;
        }

        const rect = item.getBoundingClientRect();

        // Less than 60% visible.
        if (!isElementVisibleEnough(item, 0.6)) {
            continue;
        }

        const center = rect.top + rect.height / 2;
        const distance = Math.abs(center - viewportCenter);

        if (distance < bestDistance) {
            bestDistance = distance;
            bestElement = item;
        }
    }

    return bestElement;
}

function isVideoPlayerOpen() {
    return document.body.classList.contains(CLASS_NAMES.body.mediaPlayerVideo);
}

function isAudioPlayerOpen() {
    return document.body.classList.contains(CLASS_NAMES.body.mediaPlayerAudio);
}

function isMediaPlayerOpen() {
    return isVideoPlayerOpen()
        || isAudioPlayerOpen();
}
