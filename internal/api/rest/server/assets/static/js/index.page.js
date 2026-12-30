import * as browser from './browser.js';
import * as common from "./common.js";
import * as dialog from "./dialog.js";
import * as tooltip from './tooltip.js';
import { initPlayer } from './player.js';
import * as videoPreview from './video-preview.js';
import { API_PATHS } from './constants.js';
import * as notify from "./notifications.js";

import * as sseClient from "./sse.js";
import * as rowEventHandlers from './pages-list.sse.events.js';
import * as commonEventHandlers from './sse.events.js';

import { initNavigationMenu } from './menu.js';
import { initIndexMenus as initMenus } from './pages-list.menu-configs.js';
import * as view from './pages-list.view.js';
import * as grabForm from './pages-list.grab-form.js';
import * as search from './pages-list.search.js';
import { CONTENT_TYPES, VIEW_MODES } from './pages-list.dom.js';
import {  CLASS_NAMES, CLASS_SELECTORS, DOM_ELEMENTS, initDomElements } from "./index-page.dom.js";
import { initMessageDialog } from "./message-dialog.js"
import { initConfirmDialog } from "./confirm-dialog.js"
import { initUploadFileDialog } from "./upload-file-dialog.js";
import { initDownloadListDialog } from "./download-list-dialog.js";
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

document.addEventListener('DOMContentLoaded', () => {
    if ('serviceWorker' in navigator) {
        navigator.serviceWorker.register('/service-worker.js', {
            scope: '/',
        });
    }

    initDomElements();

    // Apply persisted grid/list layout state on initial page load 
    view.initGridView();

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
    const uploadFileDialog = initUploadFileDialog(API_PATHS.downloaderUpload);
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
    const mediaPlayer = initPlayer(DOM_ELEMENTS.mediaPlayer, CLASS_SELECTORS.mediaResultRowThumbnailImageWrapper);

    // Init search elements
    const searching = search.initSearching();
    searchInputClearButton = searching.clearButton;

    // Initialize video preview player
    videoPreview.initVideoPreview(mediaPlayer.addToQueue);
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

    // Create SSE connection
    const sseEventHandlers = {
        "row-add": rowEventHandlers.handleRowAdd,
        "row-update": rowEventHandlers.handleRowUpdate,
        "row-patch": rowEventHandlers.handleRowPatch,
        "row-delete": rowEventHandlers.handleRowDelete,
        "row-patch-field": rowEventHandlers.handleRowPatchField,
        "row-start-refreshing": rowEventHandlers.handleRowStartRefreshing,
        "downloads-in-progress": commonEventHandlers.handleDownloadsInProgress,
        "system-info-update": commonEventHandlers.handleSystemInfoUpdate,
        "notification": commonEventHandlers.handleNotification,
    };    
    sseClient.initSSE(sseEventHandlers);

    handleUrlParameters(uploadFileDialog);
});

function handleUrlParameters(uploadFileDialog) {
    const url = new URL(window.location.href);
    const uploadedFileId = url.searchParams.get('uploadedFileId');
    const uploadedFileName = url.searchParams.get('uploadedFileName');

    if (uploadedFileId && uploadedFileName) {
        url.searchParams.delete('uploadedFileId');
        url.searchParams.delete('uploadedFileName');

        dialog.openDialog("upload-file-dialog");
        uploadFileDialog.setUploadedFile(uploadedFileId, uploadedFileName);
    }

    const errorMessage = url.searchParams.get('error');

    if (errorMessage) {
        url.searchParams.delete('error');

        console.error('URL error:', errorMessage);
        notify.show(errorMessage, notify.notifyType.ERROR);
    }

    if (url.href !== window.location.href) {
        history.replaceState(history.state, '', url);
    }
}

// Force scroll to top after full page load
window.addEventListener('load', () => {
    browser.scrollToTop(false);
});
