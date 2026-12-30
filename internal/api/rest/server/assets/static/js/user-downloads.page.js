import * as browser from './browser.js';
import * as common from "./common.js";
import * as dialog from "./dialog.js";
import * as tooltip from './tooltip.js';
import { initPlayer } from './player.js';
import * as videoPreview from './video-preview.js';
import { API_PATHS } from './constants.js';

import * as sseClient from "./sse.js";
import * as rowEventHandlers from './pages-list.sse.events.js';
import * as commonEventHandlers from './sse.events.js';

import { initActionButtons } from "./action-buttons.js";
import * as actions from "./user-downloads-actions.js";

import { initNavigationMenu } from './menu.js';
import { initUserDownloadsMenus as initMenus } from './pages-list.menu-configs.js';
import * as view from './pages-list.view.js';
import * as grabForm from './pages-list.grab-form.js';
import * as search from './pages-list.search.js';
import { CONTENT_TYPES, VIEW_MODES } from './pages-list.dom.js';
import { CLASS_NAMES, CLASS_SELECTORS, DOM_ELEMENTS, initDomElements } from "./user-downloads-page.dom.js";
import { initMessageDialog } from "./message-dialog.js"
import { initConfirmDialog } from "./confirm-dialog.js"
import { initUploadFileDialog } from "upload-file-dialog.js";
import { initDownloadListDialog } from "download-list-dialog.js";
import { initShareLinkDialog } from "./share-link-dialog.js";

// Global variables
let searchInputClearButton = null;

// -------------------------------------------------------------
// Main Init
// -------------------------------------------------------------

// Disable browser scroll position restoration
if ('scrollRestoration' in history) {
    history.scrollRestoration = 'manual';
}

// Apply persisted grid/list layout state on initial page load 
view.initGridView();

document.addEventListener('DOMContentLoaded', () => {
    initDomElements();

    // Mark layout as ready
    document.body.classList.add('layout-ready');

    // Initialize common page functionality
    common.initHTMX();

    // Initialize viewport height sync (fixes mobile PWA viewport issues)
    browser.initViewportHeightVar();

    // Initialize header auto-hide on scroll
    common.initHeaderAutoHide();

    // Init dialogs
    dialog.initDialogs();
    initMessageDialog();
    initConfirmDialog();
    initUploadFileDialog(API_PATHS.downloaderUpload);
    initDownloadListDialog({
        fetchUrl: API_PATHS.downloaderExtract,
        submitUrl: API_PATHS.downloaderGrabList,
    });
    initShareLinkDialog();

    // Init tooltips
    tooltip.initTooltips();

    // Init media grab form
    grabForm.initMediaGrabForm();

    // Init menus
    initNavigationMenu();
    initMenus();
    
    // Init inline media player
    initPlayer(DOM_ELEMENTS.mediaPlayer, CLASS_SELECTORS.mediaResultRowThumbnailImageWrapper);

    // Init search elements
    const searching = search.initSearching();
    searchInputClearButton = searching.clearButton;

    // Initialize video preview player
    videoPreview.initVideoPreview();
    videoPreview.initVideoPreviewHover(
        DOM_ELEMENTS.result,
        CLASS_NAMES.mediaResultRow, CLASS_NAMES.mediaResultRowThumbnailImageWrapper
    );
    const refreshVideoPreview = videoPreview.initVideoPreviewScroll(
        DOM_ELEMENTS.result,
        CLASS_NAMES.mediaResultRow, CLASS_NAMES.mediaResultRowThumbnailImageWrapper
    );

    // Lazy-load video thumbnails.
    const thumbnailLazyImages = view.initLazyImages({
        containerSelector: CLASS_SELECTORS.mediaResultRowThumbnailImageWrapper,
        placeholderSelector: CLASS_SELECTORS.mediaResultThumbnailPlaceholder,
    });
    const thumbnailBgLazyImages = view.initLazyImages({
        containerSelector: CLASS_SELECTORS.mediaResultRowThumbnailBackground,
        placeholderSelector: CLASS_SELECTORS.mediaResultThumbnailPlaceholder,
    });

    // Lazy-load channel avatars.
    const avatarLazyImages = view.initLazyImages({
        containerSelector: CLASS_SELECTORS.mediaResultAvatar,
    });

    // Initialize view mode bar
    const viewModeBar = view.initViewModeBar({
        getSearchQueryValues: search.getSearchQueryValues,
        onSuccess: (rows) => {
            refreshVideoPreview(true);
            search.setSearchParametersInUrl();

            const lazyObservers= [
                thumbnailLazyImages,
                thumbnailBgLazyImages,
                avatarLazyImages,
            ];

            for (const observer of lazyObservers) {
                observer.observe(rows);
            }
        },
    });

    // Initialize content type bar
    view.initContentTypeBar({
        getSearchQueryValues: () => {
            const values = search.getSearchQueryValues();

            if (values.contentType === CONTENT_TYPES.inProgress) {
                values.viewMode = VIEW_MODES.new;
            }

            return values;
        },
        onSuccess: (rows) => {
            if (CONTENT_TYPES.isInProgress()) {
                viewModeBar.setActiveTab(VIEW_MODES.new, {reload: false})
            }

            view.initGridView();

            refreshVideoPreview(true);
            search.setSearchParametersInUrl();

            const lazyObservers= [
                thumbnailLazyImages,
                thumbnailBgLazyImages,
                avatarLazyImages,
            ];

            for (const observer of lazyObservers) {
                observer.observe(rows);
            }
        },
    });

    initActionButtons(CLASS_SELECTORS.mediaResultActionButton,
        {
            "in-progress-clear-queue": actions.clearDownloadQueue,
            "in-progress-clear-incomplete": actions.clearIncompleteDownloads,
        },
    )

    // Create SSE connection
    const sseEventHandlers = {
        "row-update": rowEventHandlers.handleRowUpdate,
        "row-patch": rowEventHandlers.handleRowPatch,
        "row-delete": rowEventHandlers.handleRowDelete,
        "row-patch-field": rowEventHandlers.handleRowPatchField,
        "row-start-refreshing": rowEventHandlers.handleRowStartRefreshing,
        "downloads-in-progress": commonEventHandlers.handleDownloadsInProgress,
        "notification": commonEventHandlers.handleNotification,
    };

    if (grabForm.DOM_ELEMENTS.grabForm) {
        sseEventHandlers["row-add"] = rowEventHandlers.handleRowAdd;

        const username = window.location.pathname.split('/')[1]?.replace(/^@/, '') ?? '';
        sseClient.initSSE(sseEventHandlers, username);
    } else {
        sseClient.initSSE(sseEventHandlers);
    }
});

// Force scroll to top after full page load
window.addEventListener('load', () => {
    browser.scrollToTop(false);
});
