import * as common from "./common.js";
import { ICONS_ID } from "./constants.js";

const TEXTS = {
    titleDefault: "Information",
    okDefault: "OK",
};

const DIALOG_TYPES = {
    info: "info",
    warning: "warning",
    error: "error",
};

const DIALOG_RESULTS = {
    ok: "ok",
    cancel: "cancel",
};

let dialogContext = null;

/**
 * Get dialog DOM elements
 * @param {HTMLDialogElement} dialog
 * @returns {Object|null}
 */
function getDomElements(dialog) {
    const elements = {
        logo: dialog.querySelector(".modal-dialog__logo"),
        title: dialog.querySelector("#message-dialog-title"),
        content: dialog.querySelector("#message-dialog-content"),
        closeButton: dialog.querySelector("[data-dialog-close]"),
        okButton: dialog.querySelector("[data-dialog-ok]"),
    };

    if (Object.values(elements).some((element) => !element)) {
        return null;
    }

    return elements;
}

/**
 * Bind dialog events
 * @param {Object} ctx
 */
function bindEvents(ctx) {
    const { dialog, elements, state } = ctx;

    // Close dialog
    elements.closeButton.addEventListener("click", () => {
        dialog.close(DIALOG_RESULTS.cancel);
    });

    // Confirm dialog
    elements.okButton.addEventListener("click", () => {
        dialog.close(DIALOG_RESULTS.ok);
    });

    // Resolve dialog promise
    dialog.addEventListener("close", () => {
        const result = dialog.returnValue === DIALOG_RESULTS.ok
            ? DIALOG_RESULTS.ok
            : DIALOG_RESULTS.cancel;

        state.resolve?.({ result });
        state.resolve = null;
    });
}

/**
 * Initialize message dialog
 * @returns {boolean}
 */
export function initMessageDialog() {
    const dialog = document.getElementById("message-dialog");

    if (!(dialog instanceof HTMLDialogElement)) {
        return false;
    }

    const elements = getDomElements(dialog);

    if (!elements) {
        return false;
    }

    const ctx = {
        dialog,
        elements,
        state: {
            resolve: null,
        },
    };

    bindEvents(ctx);

    dialogContext = ctx;

    return true;
}

/**
 * Reset message dialog content and state.
 * @param {Object} elements
 */
function resetMessageDialog(elements) {
    elements.title.textContent = TEXTS.titleDefault;
    elements.content.replaceChildren();
    elements.logo.replaceChildren();
    elements.okButton.textContent = TEXTS.okDefault;
}

/**
 * Open message dialog
 * @param {Object} [options]
 * @param {"info"|"warning"|"error"} [options.type="info"] - Message type.
 * @param {string} [options.iconId] - SVG symbol ID.
 * @param {string} [options.title="Information"]
 * @param {string|HTMLElement} [options.content] - Dialog content.
 * @param {boolean} [options.html=false] - Render content as HTML.
 * @param {string} [options.okText="OK"]
 * @returns {Promise<{result: string}>}
 */
export async function showMessageDialog(options = {}) {
    if (!dialogContext) {
        return { result: DIALOG_RESULTS.cancel };
    }

    const { dialog, elements, state } = dialogContext;

    if (dialog.open || state.resolve) {
        return { result: DIALOG_RESULTS.cancel };
    }

    resetMessageDialog(elements);

    const type = Object.hasOwn(DIALOG_TYPES, options.type)
        ? options.type
        : DIALOG_TYPES.info;

    dialog.classList.remove(
        "message-dialog--info",
        "message-dialog--warning",
        "message-dialog--error"
    );
    dialog.classList.add(`message-dialog--${type}`);

    elements.title.textContent = options.title ?? TEXTS.titleDefault;
    elements.okButton.textContent = options.okText ?? TEXTS.okDefault;

    if (options.iconId) {
        common.setSVGIcon(elements.logo, options.iconId);
    } else {
        switch (type) {
        case DIALOG_TYPES.info:
            common.setSVGIcon(elements.logo, ICONS_ID.info);
            break;
        case DIALOG_TYPES.warning:
            common.setSVGIcon(elements.logo, ICONS_ID.warning);
            break;
        case DIALOG_TYPES.error:
            common.setSVGIcon(elements.logo, ICONS_ID.error);
            break;
        }
    }

    const content = options.content ?? "";

    if (content instanceof HTMLElement) {
        elements.content.replaceChildren(content);
    } else if (options.html) {
        elements.content.innerHTML = content;
    } else {
        elements.content.textContent = content;
    }

    dialog.returnValue = "";

    return await new Promise((resolve) => {
        state.resolve = resolve;
        dialog.showModal();
        dialog.focus();
    });
}

/**
 * Show a dialog with a shared URL and a copy button
 * @param {string} url - Shared URL
 * @returns {Promise<void>}
 */
export async function showLinkSharedDialog(url) {
    if (!url || !dialogContext) {
        return;
    }

    const template = document.getElementById("shared-link-dialog-template");

    if (!(template instanceof HTMLTemplateElement)) {
        return;
    }

    const content = template.content.firstElementChild.cloneNode(true);
    const link = content.querySelector("#share-link-url");
    const copyButton = content.querySelector("#share-link-copy");

    if (!link || !copyButton) {
        return;
    }

    link.value = url;

    const controller = new AbortController();
    let copyTimeout = null;

    copyButton.addEventListener("click", async () => {
        try {
            await navigator.clipboard.writeText(url);

            copyButton.classList.add("copied");
            copyButton.setAttribute("aria-label", "Copied");
            copyButton.title = "Copied";

            clearTimeout(copyTimeout);

            copyTimeout = setTimeout(() => {
                copyButton.classList.remove("copied");
                copyButton.setAttribute("aria-label", "Copy link");
                copyButton.title = "Copy link";
            }, 1500);
        } catch (error) {
            console.error("Failed to copy shared link:", error);
        }
    }, { signal: controller.signal });

    try {
        await showMessageDialog({
            type: "info",
            iconId: ICONS_ID.linkSingleHorizontal,
            title: "Link shared",
            content,
        });
    } finally {
        controller.abort();
        clearTimeout(copyTimeout);
    }
}