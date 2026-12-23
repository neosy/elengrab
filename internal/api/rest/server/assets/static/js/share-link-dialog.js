import * as notify from "./notifications.js";

const CLASS_NAMES = {
    title: "modal-dialog__title",
    name: "modal-dialog__value",
    date: "modal-dialog__date",
    submitButton: "modal-dialog__button--primary",
    cancelButton: "modal-dialog__button--secondary",
};

const DOM_IDS = {
    dialog: "share-link-dialog",
    title: "share-link-dialog-title",
    name: "share-link-name",
    expiry: "share-link-expiry",
    datePicker: "share-link-date-picker",
};

const TEXTS = {
    titleDefault: "Create link",
    submitDefault: "Create",
    cancelDefault: "Cancel",
    dateParts: {
        day: "dd",
        month: "mm",
        year: "yyyy",
    },
};

const DIALOG_RESULTS = {
    ok: "ok",
    cancel: "cancel",
};

const EXPIRY_PRESETS = {
    "1d": { days: 1 },
    "7d": { days: 7 },
    "30d": { days: 30 },
    "3m": { months: 3 },
    "1y": { years: 1 },
};

/* ------------------------------------------------------------------ */
/* Helpers                                                             */
/* ------------------------------------------------------------------ */

function getDomElements(dialog) {
    const elements = {
        dialog,
        title: document.getElementById(DOM_IDS.title),
        name: document.getElementById(DOM_IDS.name),
        expiry: document.getElementById(DOM_IDS.expiry),
        datePicker: document.getElementById(DOM_IDS.datePicker),
        datePickerButton: dialog.querySelector("[data-date-picker]"),
        dateParts: {
            day: dialog.querySelector('[data-date-part="day"]'),
            month: dialog.querySelector('[data-date-part="month"]'),
            year: dialog.querySelector('[data-date-part="year"]'),
        },
        presets: dialog.querySelectorAll("[data-expiry-preset]"),
        submitButton: dialog.querySelector("[data-dialog-submit]"),
        cancelButton: dialog.querySelector("[data-dialog-cancel]"),
    };

    const missing = Object.values(elements).some((element) => {
        if (element instanceof NodeList || typeof element === "object" && element !== null && !("nodeType" in element)) {
            return false;
        }

        return element === null;
    });

    const missingDateParts = Object.values(elements.dateParts).some((element) => element === null);

    return missing || missingDateParts ? null : elements;
}

function formatDate(date) {
    const day = String(date.getDate()).padStart(2, "0");
    const month = String(date.getMonth() + 1).padStart(2, "0");
    const year = String(date.getFullYear()).padStart(4, "0");

    return `${year}-${month}-${day}`;
}

function parseDate(value) {
    if (!value) {
        return null;
    }

    const match = value.match(/^(\d{4})-(\d{2})-(\d{2})$/);

    if (!match) {
        return null;
    }

    const [, year, month, day] = match;
    const date = new Date(Number(year), Number(month) - 1, Number(day));

    if (
        date.getFullYear() !== Number(year) ||
        date.getMonth() !== Number(month) - 1 ||
        date.getDate() !== Number(day)
    ) {
        return null;
    }

    return date;
}

function addDate(date, duration) {
    const result = new Date(date);

    if (duration.days) {
        result.setDate(result.getDate() + duration.days);
    }

    if (duration.months || duration.years) {
        const months = (duration.months || 0) + (duration.years || 0) * 12;
        const day = result.getDate();

        result.setDate(1);
        result.setMonth(result.getMonth() + months);

        const lastDay = new Date(
            result.getFullYear(),
            result.getMonth() + 1,
            0
        ).getDate();

        result.setDate(Math.min(day, lastDay));
    }

    return result;
}

function setDate(ctx, value) {
    const { dateParts, datePicker } = ctx.elements;

    const date = value instanceof Date
        ? value
        : parseDate(value);

    if (!date) {
        resetDate(ctx);
        return;
    }

    dateParts.day.textContent = String(date.getDate()).padStart(2, "0");
    dateParts.month.textContent = String(date.getMonth() + 1).padStart(2, "0");
    dateParts.year.textContent = String(date.getFullYear()).padStart(4, "0");

    datePicker.value = formatDate(date);
}

function resetDate(ctx) {
    const { dateParts, datePicker } = ctx.elements;

    Object.entries(dateParts).forEach(([part, element]) => {
        element.textContent = TEXTS.dateParts[part];
    });

    datePicker.value = "";
}

function getDate(ctx) {
    const { dateParts } = ctx.elements;

    const day = dateParts.day.textContent.trim();
    const month = dateParts.month.textContent.trim();
    const year = dateParts.year.textContent.trim();

    if (
        day === TEXTS.dateParts.day ||
        month === TEXTS.dateParts.month ||
        year === TEXTS.dateParts.year ||
        day.length !== 2 ||
        month.length !== 2 ||
        year.length !== 4
    ) {
        return null;
    }

    const date = parseDate(`${year}-${month}-${day}`);

    return date ? formatDate(date) : null;
}

function resetPresets(elements) {
    elements.presets.forEach((button) => {
        button.classList.remove("active");
    });
}

function resetDialog(ctx) {
    const { elements } = ctx;

    elements.title.textContent = TEXTS.titleDefault;
    elements.name.value = "";
    elements.submitButton.textContent = TEXTS.submitDefault;
    elements.cancelButton.textContent = TEXTS.cancelDefault;

    resetPresets(elements);
    resetDate(ctx);
}

function handleDateInput(element, placeholder, maxLength) {
    const value = element.textContent.replace(/\D/g, "").slice(0, maxLength);

    if (element.textContent !== value) {
        element.textContent = value || placeholder;
    }
}

function isDateBeforeOrEqualToday(value) {
    const date = parseDate(value);

    if (!date) {
        return true;
    }

    const now = new Date();
    const today = new Date(now.getFullYear(), now.getMonth(), now.getDate());

    return date <= today;
}

/* ------------------------------------------------------------------ */
/* Dialog                                                              */
/* ------------------------------------------------------------------ */

function bindEvents(ctx) {
    const { dialog, elements, state } = ctx;

    elements.submitButton.addEventListener("click", () => {
        const { dateParts } = elements;

        const isDateEmpty = Object.values(dateParts).every((element) =>
            element.textContent === TEXTS.dateParts[element.dataset.datePart]
        );

        if (isDateEmpty) {
            dialog.close(DIALOG_RESULTS.ok);
            return;
        }

        const expiresAt = getDate(ctx);

        if (!expiresAt) {
            notify.show("Please enter a valid expiration date", notify.notifyType.ERROR);
            dateParts.day.focus();
            return;
        }

        if (isDateBeforeOrEqualToday(expiresAt)) {
            notify.show("Expiration date must be at least one day in the future", notify.notifyType.ERROR);
            dateParts.day.focus();
            return;
        }

        dialog.close(DIALOG_RESULTS.ok);
    });

    elements.cancelButton.addEventListener("click", () => {
        dialog.close(DIALOG_RESULTS.cancel);
    });

    elements.datePickerButton.addEventListener("click", () => {
        if (typeof elements.datePicker.showPicker === "function") {
            elements.datePicker.showPicker();
        } else {
            elements.datePicker.click();
        }
    });

    elements.datePicker.addEventListener("change", () => {
        resetPresets(elements);
        setDate(ctx, elements.datePicker.value);
    });

    Object.entries(elements.dateParts).forEach(([part, element]) => {
        const maxLength = part === "year" ? 4 : 2;
        const placeholder = TEXTS.dateParts[part];

        element.addEventListener("focus", () => {
            if (element.textContent === placeholder) {
                element.textContent = "";
            }
        });

        element.addEventListener("input", () => {
            resetPresets(elements);
            handleDateInput(element, placeholder, maxLength);
        });

        element.addEventListener("blur", () => {
            if (!element.textContent.trim()) {
                element.textContent = placeholder;
            }
        });

        element.addEventListener("keydown", (event) => {
            if (event.key === "Enter") {
                event.preventDefault();
                element.blur();
            }
        });

        element.addEventListener("paste", (event) => {
            event.preventDefault();

            const value = event.clipboardData
                .getData("text")
                .replace(/\D/g, "")
                .slice(0, maxLength);

            element.textContent = value || placeholder;
        });
    });

    elements.presets.forEach((button) => {
        button.addEventListener("click", () => {
            const preset = button.dataset.expiryPreset;

            elements.presets.forEach((item) => {
                item.classList.toggle("active", item === button);
            });

            if (preset === "never") {
                resetDate(ctx);
                return;
            }

            const duration = EXPIRY_PRESETS[preset];

            if (!duration) {
                return;
            }

            setDate(ctx, addDate(new Date(), duration));
        });
    });

    dialog.addEventListener("close", () => {
        const confirmed = dialog.returnValue === "ok";
        const expiresAt = confirmed ? getDate(ctx) : null;

        let ttlDays = null;

        if (confirmed) {
            if (expiresAt) {
                const [year, month, day] = expiresAt.split("-").map(Number);
                const expiryDate = Date.UTC(year, month - 1, day);

                const now = new Date();
                const today = Date.UTC(
                    now.getFullYear(),
                    now.getMonth(),
                    now.getDate()
                );

                ttlDays = Math.max(0, Math.ceil((expiryDate - today) / 86400000));
            } else {
                ttlDays = 0;
            }
        }

        const data = {
            result: confirmed ? DIALOG_RESULTS.ok : DIALOG_RESULTS.cancel,
            expiresAt,
            ttlDays,
        };

        state.resolve?.(data);
        state.resolve = null;
    });
}

let dialogContext = null;

/**
 * Initializes the share link dialog.
 */
export function initShareLinkDialog() {
    const dialog = document.getElementById(DOM_IDS.dialog);

    if (!(dialog instanceof HTMLDialogElement)) {
        return;
    }

    const elements = getDomElements(dialog);

    if (!elements) {
        console.error("Failed to initialize share link dialog.");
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
 * @param {Object} [options]
 * @param {string} [options.title="Create link"]
 * @param {string} [options.name]
 * @param {string} [options.expiresAt] - Date in YYYY-MM-DD format.
 * @param {string} [options.submitText="Create"]
 * @param {string} [options.cancelText="Cancel"]
 * @returns {Promise<{result: string, name: string, expiresAt: string|null, ttlDays: number|null}>}
 */
export async function openShareLinkDialog(options = {}) {
    if (!dialogContext) {
        return {
            result: DIALOG_RESULTS.cancel,
            expiresAt: null,
            ttlDays: null,
        };
    }

    const { dialog, elements, state } = dialogContext;

    if (dialog.open || state.resolve) {
        return {
            result: DIALOG_RESULTS.cancel,
            expiresAt: null,
            ttlDays: null,
        };
    }

    resetDialog(dialogContext);

    elements.title.textContent = options.title ?? TEXTS.titleDefault;
    elements.name.textContent = options.name ?? "";
    elements.submitButton.textContent = options.submitText ?? TEXTS.submitDefault;
    elements.cancelButton.textContent = options.cancelText ?? TEXTS.cancelDefault;

    setDate(dialogContext, options.expiresAt);

    dialog.returnValue = "";

    return await new Promise((resolve) => {
        state.resolve = resolve;
        dialog.showModal();
        dialog.focus();
    });
}