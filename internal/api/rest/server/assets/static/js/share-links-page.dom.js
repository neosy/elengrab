import * as consts from './constants.js';

export const CLASS_PREFIXES = {
    ...consts.CLASS_PREFIXES,
}

export const CLASS_NAMES = {
    ...consts.CLASS_NAMES,
};

export const CLASS_SELECTORS = Object.fromEntries(
    Object.entries(CLASS_NAMES)
        .filter(([, value]) => typeof value === "string")
        .map(([key, value]) => [key, `.${value}`])
);

export const DOM_IDS = {
}

export const DOM_ELEMENTS = {
};

export function initDomElements() {    
}