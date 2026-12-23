import * as consts from './constants.js';
import * as utils from './utils.js';

export const CLASS_PREFIXES = {
    ...consts.CLASS_PREFIXES,
}

export const CLASS_NAMES = {
    ...consts.CLASS_NAMES,

    listItem: "list__item",
    listStatus: "list__status",
    listName: "list__name",

    actionButtonCopyLnk: "action-button--copy-link",
};

export const CLASS_SELECTORS = utils.toFlatSelectors(CLASS_NAMES);

export const DATA_ATTRIBUTES = {
    linkUrl: "linkUrl",
};

export const DOM_IDS = {
}

export const DOM_ELEMENTS = {
};

export function initDomElements() {    
};
