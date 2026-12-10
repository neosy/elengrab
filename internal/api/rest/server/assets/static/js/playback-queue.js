import storage from './storage-state.js';

const PLAYBACK_MODES = {
    sequential: 'sequential',
    shuffle: 'shuffle',
};

/**
 * @typedef {Object} PlaybackItem
 * @property {string} id
 * @property {string} url
 * @property {string} title
 * @property {number} duration
 * @property {string} thumbnailUrl
 * @property {boolean} thumbnailIsPortrait
 * @property {boolean} isAudio
*/

/**
 * @typedef {Object} PlaybackQueueData
 * @property {number} version
 * @property {PlaybackItem[]} items
 * @property {number[]} playbackOrder
 * @property {number} currentIndex
 * @property {string} playMode
 * @property {boolean} repeat
 */
export class PlaybackQueue {
    /**
     * @param {Object} [options]
     * @param {number} [options.version=1] Playback queue data format version.
     * @param {string} options.storageKey Local storage key.
     */
    constructor(options = {}) {
        const {
            version = 1,
            storageKey,
        } = options;

        this.version = version;
        this.storageKey = storageKey;
        this.items = [];
        this.playbackOrder = [];
        this.currentIndex  = -1;
        this.playMode = PLAYBACK_MODES.sequential;
        this.repeat = false;

        this.load();
    }

    /**
     * @returns {boolean}
     */
    isEmpty() {
        return this.items.length === 0;
    }

    /**
     * @returns {number}
     */
    count() {
        return this.items.length;
    }

    /**
     * Converts a playback order index to an item index.
     *
     * @param {number} playbackIndex
     * @returns {number} Item index, or -1 if the playback index is invalid.
     */
    playbackIndexToItemIndex(playbackIndex) {
        return this.playbackOrder[playbackIndex] ?? -1;
    }

    /**
     * Converts an item index to a playback order index.
     *
     * @param {number} itemIndex
     * @returns {number} Playback order index, or -1 if the item is not found.
     */
    itemIndexToPlaybackIndex(itemIndex) {
        return this.playbackOrder.indexOf(itemIndex);
    }

    /**
     * @returns {boolean} Whether a current item is selected.
     */
    hasCurrentItem() {
        return this.currentIndex !== -1;
    }

    /**
     * @returns {number} Index of the current item in playbackOrder, or -1 if not found.
     */
    currentPlaybackIndex() {
        return this.playbackOrder.indexOf(this.currentIndex);
    }
    
    /**
     * @returns {number} 1-based playback position, or 0 if no item is selected.
     */
    currentNumber() {
        return this.currentPlaybackIndex() + 1;
    }

    /**
     * @returns {PlaybackItem|null}
     */
    currentItem() {
        return this.items[this.currentIndex] ?? null;
    }

    /**
     * @returns {PlaybackItem|null}
     */
    firstItem() {
        const index = this.playbackOrder[0];

        return index === undefined ? null : this.items[index] ?? null;
    }

    /**
     * @returns {PlaybackItem|null}
     */
    currentOrFirstItem() {
        return this.currentItem() ?? this.firstItem();
    }

    /**
     * Finds an item index by its ID.
     *
     * @param {string} itemId
     * @returns {number} Item index, or -1 if not found.
     */
    findItemIndex(itemId) {
        return this.items.findIndex(item => item.id === itemId);
    }
        
    /**
     * Finds a playback item by ID.
     *
     * @param {string} itemId
     * @returns {PlaybackItem|null}
     */
    findItem(itemId) {
        return this.items.find(item => item.id === itemId) ?? null;
    }

    /**
     * Finds a playback item by its index.
     *
     * @param {number} itemIndex
     * @returns {PlaybackItem|null}
     */
    findItemByIndex(itemIndex) {
        return this.items[itemIndex] ?? null;
    }
        
    /**
     * Checks whether a playback item exists.
     *
     * @param {string} itemId
     * @returns {boolean}
     */
    hasItem(itemId) {
        return this.items.some(item => item.id === itemId);
    }

    /**
     * Checks whether a playback item exists at the specified index.
     *
     * @param {number} itemIndex
     * @returns {boolean}
     */
    hasItemByIndex(itemIndex) {
        return itemIndex >= 0 && itemIndex < this.items.length;
    }
        
    /**
     * @param {PlaybackItem} item
     * @param {boolean} next
     */
    addItem(item, next = false) {
        const itemIndex = this.items.length;
        const currentPlaybackIndex = this.currentPlaybackIndex();

        this.items.push(item);

        switch (this.playMode) {
            case PLAYBACK_MODES.sequential:
                if (next && this.hasCurrentItem()) {
                    this.playbackOrder.splice(currentPlaybackIndex + 1, 0, itemIndex);
                } else {
                    this.playbackOrder.push(itemIndex);
                }
                break;

            case PLAYBACK_MODES.shuffle:
                if (next && this.hasCurrentItem()) {
                    this.playbackOrder.splice(currentPlaybackIndex + 1, 0, itemIndex);
                } else {
                    const insertIndex = currentPlaybackIndex + 1 +
                        Math.floor(
                            Math.random() * (this.playbackOrder.length - currentPlaybackIndex)
                        );

                    this.playbackOrder.splice(insertIndex, 0, itemIndex);
                }
                break;
        }

        if (!this.hasCurrentItem()) {
            this.currentIndex = 0;
        }

        this.save();
    }

    /**
     * @param {number} itemIndex
     * @returns {boolean}
     */
    removeItem(itemIndex) {
        if (itemIndex < 0 || itemIndex >= this.items.length) {
            return false;
        }

        this.items.splice(itemIndex, 1);

        this.playbackOrder = this.playbackOrder
            .filter(index => index !== itemIndex)
            .map(index => index > itemIndex ? index - 1 : index);

        if (this.currentIndex === itemIndex) {
            this.currentIndex = -1;
        } else if (this.currentIndex > itemIndex) {
            this.currentIndex--;
        }

        this.save();

        return true;
    }

    buildPlaybackOrder() {
        switch (this.playMode) {
            case PLAYBACK_MODES.sequential:
                this.playbackOrder = this.items.map((_, index) => index);
                break;

            case PLAYBACK_MODES.shuffle:
                this.playbackOrder = this.items.map((_, index) => index);

                for (let i = this.playbackOrder.length - 1; i > 0; i--) {
                    const randomIndex = Math.floor(Math.random() * (i + 1));

                    [this.playbackOrder[i], this.playbackOrder[randomIndex]] =
                        [this.playbackOrder[randomIndex], this.playbackOrder[i]];
                }
                break;
        }

        this.save();
    }
           
    /**
     * @returns {number} Index of the next item in playbackOrder, or -1 if there is no next item.
     */
    nextPlaybackIndex() {
        if (this.isEmpty()) {
            return -1;
        }

        const nextPlaybackIndex = this.currentPlaybackIndex() + 1;

        if (nextPlaybackIndex < this.playbackOrder.length) {
            return nextPlaybackIndex;
        }

        if (this.repeat) {
            return 0;
        }

        return -1;
    }

    /**
     * @returns {number} Index of the previous item in playbackOrder, or -1 if there is no previous item.
     */
    prevPlaybackIndex() {
        if (this.isEmpty()) {
            return -1;
        }

        const previousPlaybackIndex = this.currentPlaybackIndex() - 1;

        if (previousPlaybackIndex >= 0) {
            return previousPlaybackIndex;
        }

        if (this.repeat) {
            return this.playbackOrder.length - 1;
        }

        return -1;
    }

    /**
     * @returns {number} Index of the next item in items, or -1 if there is no next item.
     */
    nextIndex() {
        return this.playbackIndexToItemIndex(this.nextPlaybackIndex());
    }

    /**
     * @returns {number} Index of the previous item in items, or -1 if there is no previous item.
     */
    prevIndex() {
        return this.playbackIndexToItemIndex(this.prevPlaybackIndex());
    }

    /**
     * @returns {number} Playback position of the next item, or 0 if there is no next item.
     */
    nextPlaybackNumber() {
        return this.nextPlaybackIndex() + 1;
    }

    /**
     * @returns {PlaybackItem|null}
     */
    nextItem() {
        if (this.isEmpty()) {
            return null;
        }

        return this.items[this.nextIndex()] ?? null;
    }

    /**
     * @returns {PlaybackItem|null}
     */
    prevItem() {
        if (this.isEmpty()) {
            return null;
        }

        return this.items[this.prevIndex()] ?? null;
    }

    /**
     * @param {number} itemIndex
     */
    setCurrentIndex(itemIndex) {
        const item = this.items[itemIndex];

        if (!item) {
            return null;
        }

        this.currentIndex = itemIndex;

        this.save();
    }

    /**
     * @returns {PlaybackItem|null}
     */
    getAndSetNextItem() {
        const nextIndex = this.nextIndex()

        if (nextIndex === -1) {
            return null;
        }

        this.setCurrentIndex(nextIndex)

        return this.items[nextIndex] ?? null;
    }

    /**
     * @param {boolean} [save=true]
     */
    clear(save = true) {
        this.items = [];
        this.playbackOrder = [];
        this.currentIndex = -1;

        if (save) {
            this.save();
        }
    }

    /**
     * @returns {PlaybackQueueData}
     */
    toJSON() {
        return {
            version: this.version,
            items: this.items,
            playbackOrder: this.playbackOrder,
            currentIndex: this.currentIndex,
            playMode: this.playMode,
            repeat: this.repeat,
        };
    }    

    /**
     * @param {PlaybackQueueData} json
     */
    fromJSON(json) {
        this.clear(false);

        if (typeof json === "string") {
            try {
                json = JSON.parse(json);
            } catch {
                this.save();
                return;
            }
        }

        if (!json || Number(json.version) !== this.version) {
            this.save();
            return;
        }

        this.items = Array.isArray(json.items) ? json.items : [];
        this.playbackOrder = Array.isArray(json.playbackOrder) ? json.playbackOrder : [];
        this.currentIndex = json.currentIndex ?? -1;
        this.playMode = Object.values(PLAYBACK_MODES).includes(json.playMode)
            ? json.playMode
            : PLAYBACK_MODES.sequential;
        this.repeat = Boolean(json.repeat);
    }

    save() {
        if (!this.storageKey) return;

        if (!this.isEmpty()) {
            storage.set(this.storageKey, this.toJSON());
        } else {
            storage.remove(this.storageKey);
        }
    }

    load() {
        if (!this.storageKey) return;

        this.fromJSON(storage.get(this.storageKey, null))
    }
}
