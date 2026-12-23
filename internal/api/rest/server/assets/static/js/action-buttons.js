import { ICONS, STORAGE_KEYS } from './constants.js';
import StorageState from './storage-state.js';

// -------------------------------------------------------------
// Set SVG icon for the action button
// -------------------------------------------------------------
const svgCache = {}; //cache for loaded SVGs

/**
 * Set SVG icon on the given button
 * @param {HTMLElement} btn - the button element
 * @param {string} url - path to the SVG file
 * @param {string} alt - text for aria-label
 */
function setIcon(btn, url, alt) {
    if (!btn) return;

    // use cached SVG if available
    if (svgCache[url]) {
        btn.innerHTML = svgCache[url];
        btn.setAttribute('aria-label', alt);
        btn.setAttribute('title', alt);
        return;
    }

    // fetch SVG from the server
    fetch(url)
        .then(res => {
            if (!res.ok) throw new Error(`Failed to load SVG: ${url}`);
            return res.text();
        })
        .then(svgText => {
            svgCache[url] = svgText; // cache the SVG
            btn.innerHTML = svgText;
            btn.setAttribute('aria-label', alt);
            btn.setAttribute('title', alt);
        })
        .catch(err => console.error(err));
}

/**
 * Update button state for paste/clear behavior.
 * @param {HTMLInputElement} input
 * @param {HTMLElement} btn
 */
async function updateInputPasteClearButton(input, btn) {
    if (!input || !btn) return;

    const showPaste = !input.value.trim();

    if (showPaste) {
        // Paste button only if Clipboard API is available
        if (!navigator.clipboard || !navigator.clipboard.readText) {
            btn.style.display = 'none';
            btn.dataset.state = 'none';
            return;
        } else {
            btn.style.display = '';
        }

        setIcon(btn, ICONS.paste, 'Paste from clipboard');
        btn.dataset.state = 'paste';

        btn.onclick = async () => {
            try {
                input.focus();
                const text = await navigator.clipboard.readText();
                input.value = text;
                input.dispatchEvent(new Event("input", { bubbles: true }));
            } catch (e) {
                console.error('Clipboard read failed', e);
                btn.style.display = 'none';
                btn.dataset.state = 'none';
            }
        };
    } else {
        // Clear button
        btn.style.display = '';
        setIcon(btn, ICONS.clear, 'Clear input');
        btn.dataset.state = 'clear';

        btn.onclick = () => {
            input.value = '';
            input.focus();
            input.dispatchEvent(new Event("input", { bubbles: true }));
        };
    }
}

/**
 * Initialize action button for the specified input.
 * @param {HTMLInputElement} input
 * @param {HTMLElement} btn
 * @returns {{ update: () => void }}
 */
export function initInputPasteClearButton(input, btn) {
    if (!input || !btn) return;

    const update = () => updateInputPasteClearButton(input, btn);

    // Initial setup
    update();

    // Attach input listener
    input.addEventListener('input', () => {
        update();
    });

    return { update };
}

/**
* Function: initInputClearButton
* Adds a clear (×) button to any input field inside a wrapper
* wrapperSelector — CSS selector of the container that contains the input + button
 * @param {HTMLDivElement} wrapper
 * @param {HTMLButtonElement} btn
*/
export function initInputClearButton(wrapper, btn) {
    if (!wrapper || !btn) return;

    const input = wrapper.querySelector('input');

    if (!input || !btn) return;

    const updateState = () => {
        const hasValue = input.value.trim() !== '';
        wrapper.classList.toggle('has-value', hasValue);
        input.classList.toggle('has-value', hasValue);
    };

    input.addEventListener('input', updateState);

    btn.addEventListener('click', () => {
        clear();
    });

    // Initialization during loading (for example, auto-completion)
    updateState();

    function clear() {
        input.value = '';
        input.focus();
        updateState();
        input.dispatchEvent(new Event('input', { bubbles: true }));
    }

    function clearInputOnly() {
        input.value = '';
        updateState();
    }

    return {
        clear,
        clearInputOnly,
    }  
}

/**
 * Initialize 'settings' action button.
 * @param {HTMLElement} btn
 * @param {HTMLDivElement} collapse
 * @param {HTMLDivElement} options
 */
export function initInputSettingsButton(btn, collapse, options) {
    if (!btn || !collapse || !options) return;

    const KEY = STORAGE_KEYS.grabOptionsCollapsed;
    const collapsed = StorageState.get(KEY, true);

    const selects = {
        codec: options.querySelector('[name="quality-codec"]'),
        resolution: options.querySelector('[name="quality-resolution"]'),
        format: options.querySelector('[name="format"]'),
    };
    const defaults = {
        codec: getDefaultValue(selects.codec),
        resolution: getDefaultValue(selects.resolution),
        format: getDefaultValue(selects.format),
    };

    applyState(collapsed);
    updateButtonState();

    btn.addEventListener('click', () => {
        const isCollapsedNext = !StorageState.get(KEY, true);

        StorageState.set(KEY, isCollapsedNext);

        applyState(isCollapsedNext);
    });    

    Object.values(selects).forEach((el) => {
        el.addEventListener('change', updateButtonState);
    });

    function applyState(collapsed) {
        collapse.classList.toggle('is-collapsed', collapsed);
        btn.classList.toggle('is-active', !collapsed);

        btn.setAttribute('aria-expanded', String(!collapsed));
    }

    function getDefaultValue(select) {
        const selected = select.querySelector('option[selected]');
        return selected ? selected.value : select.value;
    }
    
    function isDirty() {
        return (
            selects.codec.value !== defaults.codec ||
            selects.resolution.value !== defaults.resolution ||
            selects.format.value !== defaults.format
        );
    }

    function updateButtonState() {
        btn.classList.toggle('is-dirty', isDirty());
    }
}

export function initCopyUrlButtons(onCopied, onError) {
    if (!navigator.clipboard?.writeText) {
        console.info("Clipboard API is not supported. Copy buttons are hidden.");

        const buttons = document.querySelectorAll('[data-action="copy-url"]');

        buttons.forEach(button => {
            button.style.display = "none";
            button.dataset.state = "none";
        });

        return;
    }
        
    document.addEventListener("click", async (event) => {
        const button = event.target.closest('[data-action="copy-url"]');

        if (!button) {
            return;
        }

        const container = button.closest(".copy-target");
        const link = container?.querySelector("a");

        if (!link) {
            return;
        }

        try {
            await navigator.clipboard.writeText(link.href);
            if (onCopied) {
                onCopied(link.href);

                button.classList.add("copied");

                setTimeout(() => {
                    button.classList.remove("copied");
                }, 1500);
            }
        } catch (error) {
            if (onError) {
                onError(link.href);
            }
            console.error("Failed to copy URL:", error);
        }
    });
}

/**
 * Initializes delegated click handlers for action buttons.
 *
 * @param {string} selector - CSS selector for action buttons.
 * @param {Object<string, Function>} actions - Action handlers keyed by action name.
 */
export function initActionButtons(selector, actions) {
    document.addEventListener('click', event => {
        const button = event.target.closest(selector);

        if (!button) {
            return;
        }

        const action = actions[button.dataset.action];

        if (typeof action === 'function') {
            action(button);
        }
    });
}

/**
 * Initializes delegated click handlers for copy buttons.
 *
 * @param {string} selector - CSS selector for copy buttons.
 * @param {string} dataAttribute - Dataset property containing the value to copy.
 * @param {Function|null} [onCopied=null] - Callback called after successful copying.
 * @param {Function|null} [onError=null] - Callback called when copying fails.
 */
export function initCopyButtons(selector, dataAttribute, onCopied = null, onError = null) {
    if (!navigator.clipboard?.writeText) {
        console.info("Clipboard API is not supported. Copy buttons are hidden.");

        const buttons = document.querySelectorAll(selector);

        buttons.forEach(button => {
            button.style.display = "none";
            button.dataset.state = "none";
        });

        return;
    }

    document.addEventListener("click", async event => {
        const button = event.target.closest(selector);

        if (!button) {
            return;
        }

        const value = button.dataset[dataAttribute];

        if (!value) {
            return;
        }

        try {
            await navigator.clipboard.writeText(value);

            console.info("Copied to clipboard:", value);

            if (onCopied) {
                onCopied(value);
            }

            button.classList.add("copied");

            setTimeout(() => {
                button.classList.remove("copied");
            }, 1500);
        } catch (error) {
            if (onError) {
                onError(value);
            }

            console.error("Failed to copy value:", error);
        }
    });
}