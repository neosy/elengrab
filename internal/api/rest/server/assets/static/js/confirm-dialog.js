import * as common from "./common.js";

const CLASS_NAMES = {
    title: "modal-dialog__title",
    message: "modal-dialog__message",
    okButton: "modal-dialog__button--primary",
    cancelButton: "modal-dialog__button--secondary",
};

const DOM_IDS = {
    dialog: "confirm-dialog",
    message: "confirm-dialog-message",
};

const TEXTS = {
    confirmDefault: "OK",
    cancelDefault: "Cancel",
};

const DIALOG_RESULTS = {
    ok: "ok",
    cancel: "cancel",
};

/* ------------------------------------------------------------------ */
/* Helpers                                                             */
/* ------------------------------------------------------------------ */

function getDomElements(dialog) {
    const elements = {
        dialog,
        logo: dialog.querySelector(".modal-dialog__logo"),
        title: dialog.querySelector(".modal-dialog__title"),
        message: document.getElementById(DOM_IDS.message),
        okButton: dialog.querySelector("[data-dialog-ok"),
        cancelButton: dialog.querySelector("[data-dialog-cancel]"),
    };

    return Object.values(elements).some((el) => el === null) ? null : elements;
}

/* ------------------------------------------------------------------ */
/* Dialog                                                              */
/* ------------------------------------------------------------------ */

function bindEvents(ctx) {
    const { dialog, elements, state } = ctx;

    elements.okButton.addEventListener("click", () => {
        dialog.close(DIALOG_RESULTS.ok);
    });

    elements.cancelButton.addEventListener("click", () => {
        dialog.close(DIALOG_RESULTS.cancel);
    });

    dialog.addEventListener("close", () => {
        const result = dialog.returnValue === DIALOG_RESULTS.ok
            ? DIALOG_RESULTS.ok
            : DIALOG_RESULTS.cancel;

        state.resolve?.(result);
        state.resolve = null;

        dialog.classList.remove(
            ...Array.from(dialog.classList).filter((className) => className.startsWith("confirm-dialog--"))
        );
    });
}

let dialogContext = null;

/**
 * Initializes the confirmation dialog.
 */
export function initConfirmDialog() {
    const dialog = document.getElementById(DOM_IDS.dialog);

    if (!(dialog instanceof HTMLDialogElement)) {
        return;
    }

    const elements = getDomElements(dialog);

    if (!elements) {
        console.error("Failed to initialize confirmation dialog.");
        return;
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
}

/**
 * @param {Object} options
 * @param {string} [options.name]
 * @param {string} [options.iconId] - SVG symbol ID.
 * @param {string} [options.title]
 * @param {string} [options.message]
 * @param {string} [options.confirmText="OK"]
 * @param {string} [options.cancelText="Cancel"]
 */
export async function openConfirmDialog(options = {}) {
    if (!dialogContext) {
        return DIALOG_RESULTS.cancel;
    }

    const { dialog, elements, state } = dialogContext;

    if (dialog.open || state.resolve) {
        return DIALOG_RESULTS.cancel;
    }

    dialog.classList.remove(...Array.from(dialog.classList).filter((className) => className.startsWith("confirm-dialog--")));

    if (options.name) {
        dialog.classList.add(`confirm-dialog--${options.name.toLowerCase()}`);
    }

    if (elements.logo) {
        if (options.iconId) {
            common.setSVGIcon(elements.logo, options.iconId);
        } else {
            elements.logo.innerHTML = "";
        }
    }

    elements.title.textContent = options.title ?? "";
    elements.message.textContent = options.message ?? "";
    elements.okButton.textContent = options.confirmText ?? TEXTS.confirmDefault;
    elements.cancelButton.textContent = options.cancelText ?? TEXTS.cancelDefault;

    dialog.returnValue = "";

    return await new Promise((resolve) => {
        state.resolve = resolve;
        dialog.showModal();
        dialog.focus();
    });
}