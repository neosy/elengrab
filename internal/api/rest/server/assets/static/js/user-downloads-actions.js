import * as notify from "./notifications.js";

const CLEAR_DOWNLOAD_QUEUE_URL = '/downloader/clear-queue';
const CLEAR_INCOMPLETE_DOWNLOADS_URL = '/downloader/clear-incomplete';

/**
 * Clears the download queue of the user whose page is currently open.
 *
 * @param {HTMLButtonElement} button - The button that triggered the action.
 */
export async function clearDownloadQueue(button) {
    const match = window.location.pathname.match(/^\/@([^/]+)\/?$/);

    if (!match) {
        return;
    }

    const userName = decodeURIComponent(match[1]);

    button.disabled = true;
    button.classList.add('button--loading');

    try {
        const response = await fetch(CLEAR_DOWNLOAD_QUEUE_URL, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                scope: 'page-user',
                userName: userName,
            }),
        });

        if (!response.ok) {
            console.error('Failed to clear download queue:', await response.text());
            notify.show(message, notify.notifyType.ERROR);
            return;
        }
    } catch (err) {
        console.error("Failed to clear download queue:", err);
        notify.show(await response.text(), notify.notifyType.ERROR);
    } finally {
        button.disabled = false;
        button.classList.remove('button--loading');
    }
}

/**
 * Clears all incomplete downloads of the user whose page is currently open.
 *
 * @param {HTMLButtonElement} button - The button that triggered the action.
 */
export async function clearIncompleteDownloads(button) {
    const match = window.location.pathname.match(/^\/@([^/]+)\/?$/);

    if (!match) {
        return;
    }

    const userName = decodeURIComponent(match[1]);

    button.disabled = true;
    button.classList.add('button--loading');

    try {
        const response = await fetch(CLEAR_INCOMPLETE_DOWNLOADS_URL, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                scope: 'page-user',
                userName: userName,
            }),
        });

        if (!response.ok) {
            console.error('Failed to clear incomplete downloads:', await response.text());
            notify.show(message, notify.notifyType.ERROR);
            return;
        }
    } catch (err) {
        console.error("Failed to clear incomplete downloads:", err);
        notify.show(await response.text(), notify.notifyType.ERROR);
    } finally {
        button.disabled = false;
        button.classList.remove('button--loading');
    }
}
