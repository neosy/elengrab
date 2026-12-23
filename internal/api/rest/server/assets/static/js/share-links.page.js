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
import * as actionButtons from './action-buttons.js';
import { initMessageDialog } from "./message-dialog.js"
import { initConfirmDialog, openConfirmDialog } from "./confirm-dialog.js"
import { initShareLinkDialog, openShareLinkDialog } from "./share-link-dialog.js";

// Load public link details: { code, linkUrl, expiresAt }
async function fetchLinkDetails(linkUrl) {
    const response = await fetch(`${linkUrl}/details`, {
        headers: { Accept: "application/json" },
    });
    if (!response.ok) throw new Error(`HTTP ${response.status}`);

    return response.json();
}

// Open own dialog, save the new value and update a single field in the row
async function onEditLinkClick(event) {
    const button = event.target.closest('[data-action="edit"]');
    if (!button) return;

    const linkUrl = button.dataset.linkUrl;

    let details;
    try {
        details = await fetchLinkDetails(linkUrl);
    } catch (error) {
        console.error("Failed to load link details:", error);
        notify.show("Failed to load link details", notify.notifyType.ERROR);
        return;
    }

    const statusEl = button.closest(CLASS_SELECTORS.listItem).querySelector(CLASS_SELECTORS.listStatus);
    const nameEl = button.closest(CLASS_SELECTORS.listItem).querySelector(CLASS_SELECTORS.listName);

    const { result, name, expiresAt, ttlDays } = await openShareLinkDialog({
        title: "Edit link",
        name: nameEl.textContent.trim(),
        // The dialog expects YYYY-MM-DD
        expiresAt: details.expiresAt?.slice(0, 10),
        submitText: "Save",
    });
    if (result !== dialog.DIALOG_RESULTS.ok) return;

    try {
        const response = await fetch(linkUrl, {
        method: "PATCH",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ ttlDays }),
        });
        if (!response.ok) throw new Error(`HTTP ${response.status}`);

        const result = await response.json();
        if (statusEl) statusEl.textContent = result.expiresText;
    } catch (error) {
        console.error("Failed to save link:", error);
        notify.show("Failed to save link", notify.notifyType.ERROR);
    }
}

// Replace the native confirm with a custom dialog for public link deletion
async function onDeleteLinkConfirm(event) {
    const { elt, question, issueRequest } = event.detail;
    if (elt.dataset.action !== "delete-link") return;

    // Must be called before the first await
    event.preventDefault();

    const result = await openConfirmDialog({
        name: "delete-link",
        iconId: "icon-favicon",
        title: "Delete the public link",
        message: "Do you really want to delete this public link?",
        confirmText: "Delete",
    });

    // true skips the native confirm dialog
    if (result === dialog.DIALOG_RESULTS.ok) issueRequest(true);

    event.preventDefault();
}

// Handle failed public link deletion only
function onDeleteLinkError(event) {
    // requestConfig.elt is the element that started the request
    if (event.detail.requestConfig.elt.dataset.action !== "delete-link") return;

    notify.show("Failed to delete link", notify.notifyType.ERROR);
}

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
    initShareLinkDialog();

    // Init tooltips
    tooltip.initTooltips();

    // Init menus
    initNavigationMenu();
    initMenus();

    // Action buttons
    actionButtons.initCopyButtons(
        CLASS_SELECTORS.actionButtonCopyLnk,
        "linkUrl",
        () => {
            notify.show("Link copied to clipboard.", notify.notifyType.SUCCESS);
        },
        () => {
            notify.show("Failed to copy link.", notify.notifyType.ERROR);
        }
    );    
    
    // Edit a public link via a custom dialog
    document.addEventListener("click", onEditLinkClick);

    // Confirm public link deletion with a custom dialog
    document.addEventListener("htmx:confirm", onDeleteLinkConfirm);

    // Show a notification when a public link deletion fails
    document.addEventListener("htmx:responseError", onDeleteLinkError);
    document.addEventListener("htmx:sendError", onDeleteLinkError);

    // Create SSE connection
    const sseEventHandlers = {
        "notification": commonEventHandlers.handleNotification,
    };

    sseClient.initSSE(sseEventHandlers);
});
