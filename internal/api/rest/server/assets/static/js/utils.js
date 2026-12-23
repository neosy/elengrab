// getSelectByName: get select element by name
export function getSelectByName(name) {
    return document.querySelector(`select[name="${name}"]`);
}

/**
 * Converts first-level object values into CSS class selectors.
 *
 * @param {Object} object - Object containing CSS class names.
 * @returns {Object} Object containing CSS selectors.
 */
export function toFlatSelectors(object) {
    return Object.fromEntries(
        Object.entries(object)
            .filter(([, value]) => typeof value === "string")
            .map(([key, value]) => [key, `.${value}`])
    );
}

/**
 * Converts object values into CSS class selectors.
 *
 * @param {Object} object - Object containing CSS class names.
 * @returns {Object} Object containing CSS selectors.
 */
export function toClassSelectors(object) {
    return Object.fromEntries(
        Object.entries(object).map(([key, value]) => [
            key,
            typeof value === "string"
                ? `.${value}`
                : toClassSelectors(value),
        ])
    );
}