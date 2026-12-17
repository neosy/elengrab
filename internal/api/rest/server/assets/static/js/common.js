import * as notify from './notifications.js';
import { isMobileLandscapeScreen, isMobileScreen } from './browser.js';

export function initHeaderAutoHide() {
    let lastScrollTop = 0;
    let ticking = false;
    const header = document.getElementById('header');
    const hiddenClass = "header--hidden";

    function updateHeader() {
        const scrollTop = window.scrollY || document.documentElement.scrollTop;

        if ((isMobileScreen() || isMobileLandscapeScreen()) && scrollTop > lastScrollTop && scrollTop > 250) {
            header.classList.add(hiddenClass);
        } else {
            header.classList.remove(hiddenClass);
        }

        lastScrollTop = Math.max(scrollTop, 0);
        ticking = false;
    }

    function handleScroll() {
        if (!ticking) {
            requestAnimationFrame(updateHeader);
            ticking = true;
        }
    }

    window.addEventListener('scroll', handleScroll, { passive: true });
}

export function initHTMX() {
    // Guest session created
    htmx.on("guestCreated", (event) => {
        if (event.detail.value === true) {
            // Reload to apply new session (cookie)
            window.location.reload();
        }
    });

    document.body.addEventListener("htmx:responseError", (event) => {
        const xhr = event.detail.xhr;

        // Error handling (HTTP >= 400, except 503)
        if (xhr.status >= 400 && xhr.status !== 503) {
            try {
                const data = JSON.parse(xhr.responseText);

                if (data && typeof data === "object" && "message" in data) {
                    notify.show(data.message, notify.notifyType.ERROR);
                }
            } catch (e) {
                // Ignore non-JSON responses.
            }
        }
    });
}

/**
 * Delays execution for the specified duration.
 *
 * @param {number} duration - Delay duration in milliseconds.
 * @returns {Promise<void>}
 */
export function sleep(duration) {
    return new Promise(resolve => setTimeout(resolve, duration));
}

/**
 * Formats a speed in bytes per second using the appropriate unit.
 * @param {number} bytes
 * @returns {string}
 */
export function speedBytesPerSec(bytes) {
    const KB = 1024;
    const MB = KB * 1024;
    const GB = MB * 1024;
    const TB = GB * 1024;

    switch (true) {
        case bytes >= TB:
            return `${(bytes / TB).toFixed(2)} TB/s`;
        case bytes >= GB:
            return `${(bytes / GB).toFixed(2)} GB/s`;
        case bytes >= MB:
            return `${(bytes / MB).toFixed(2)} MB/s`;
        case bytes >= KB:
            return `${(bytes / KB).toFixed(2)} KB/s`;
        default:
            return `${bytes} B/s`;
    }
}

/**
 * Sets an SVG icon on the specified element.
 * @param {HTMLElement} element
 * @param {string} iconId
 */
export function setSVGIcon(element, iconId) {
    if (!element || !iconId) {
        return;
    }

    const symbol = document.getElementById(iconId);

    if (!symbol || symbol.tagName.toLowerCase() !== "symbol") {
        return;
    }

    element.innerHTML = `<svg width="1em" height="1em" color="inherit"><use href="#${iconId}"></use></svg>`;
}