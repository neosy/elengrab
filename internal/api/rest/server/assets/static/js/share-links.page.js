import * as browser from './browser.js';
import * as common from "./common.js";
import * as dialog from "./dialog.js";
import * as tooltip from './tooltip.js';
import * as notify from "./notifications.js";

import * as sseClient from "./sse.js";
import * as commonEventHandlers from './sse.events.js';

import { initNavigationMenu } from './menu.js';
import { initMenus } from './share-links.menu-configs.js';
import { CLASS_NAMES, CLASS_SELECTORS, DOM_ELEMENTS, initDomElements } from "./share-links-page.dom.js";
import { initMessageDialog } from "./message-dialog.js"
import { initConfirmDialog } from "./confirm-dialog.js"
import * as actionButtons from './action-buttons.js';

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

    // Init tooltips
    tooltip.initTooltips();

    // Init menus
    initNavigationMenu();
    initMenus();

    // Action buttons
    actionButtons.initCopyButtons(
        ".action-button--copy-link",
        "linkUrl",
        () => {
            notify.show("Link copied to clipboard.");
        },
        () => {
            notify.show("Failed to copy link.", notify.notifyType.ERROR);
        }
    );    
    
    // Create SSE connection
    const sseEventHandlers = {
        "notification": commonEventHandlers.handleNotification,
    };

    sseClient.initSSE(sseEventHandlers);
});