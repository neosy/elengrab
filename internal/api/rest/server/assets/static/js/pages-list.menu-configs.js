import { CLASS_NAMES as CONSTS_CLASS_NAMES } from './constants.js';
import * as share from './share.js';
import { initMenu, positionFloatingMenu} from './menu.js';
import * as notify from './notifications.js';
import * as view from './pages-list.view.js';
import { DOM_IDS as GRAB_FORM_DOM_IDS } from './pages-list.grab-form.js';
import { DIALOG_RESULTS }from "./dialog.js";
import { showLinkSharedDialog } from "./message-dialog.js"
import { openShareLinkDialog } from "./share-link-dialog.js";


const CLASS_NAMES = {
  ...CONSTS_CLASS_NAMES,
}

const DOM_IDS = {
  ...GRAB_FORM_DOM_IDS,
}

const DOM_ELEMENTS = {
  mediaURLInput: null,
}

function initDomElements() {
  DOM_ELEMENTS.mediaURLInput = document.getElementById(DOM_IDS.mediaURLInput);
}

// Account menu config
const accountMenuConfig = {
  triggerSelector: '#user-avatar',
  menuId: 'accountMenu',

  actions: {
    default(item) {
      if (item.dataset.url) {
        window.location.href = item.dataset.url;
      }
    }
  },

  shouldOpen(trigger) {
    if (trigger.dataset.action !== 'menu') return false;
    return true;
  },

  beforeOpen(menu, trigger) {
    return true;
  }
};

// Settings footer menu config
const settingsMenuConfig = {
  triggerSelector: '#footerSettingsLink',
  menuId: 'settingsMenu',

  actions: {
    gridView(item) {
      view.toggleGridView();
    }
  },

  beforeRenderElement(el, id) {
    if (!el ) return;

    if (id === "grid-view") {
      const span = el.querySelector('.menu-action__content-text-value');
      let text = el.dataset.text

      if (span && text) {
        text = `${text}: ${view.getGridView() ? 'on' : 'off'}`;
        span.textContent = text;
      }
    }
  },

  position(menu, btn) {
    const rect = btn.getBoundingClientRect();

    menu.style.left = 'auto';
    menu.style.right = `${window.innerWidth - rect.right}px`;

    requestAnimationFrame(() => {
      menu.style.bottom = `${window.innerHeight - rect.top + 6}px`;
      menu.style.top = 'auto';      
    });
  },

  isMobile() {
    return false;
  },

  isOverlay: false,

  shouldOpen(trigger) {
    if (trigger.dataset.action !== 'menu') return false;
    return true;
  },

  beforeOpen(menu, trigger) {
    return true;
  }
};

// Row menu config
const rowMenuConfig = {
  triggerSelector: '.media-result__menu-button',
  menuId: 'rowMenu',

  actions: {
    async errorInfo(item) {
      const errorText = item.dataset.text;
      if (errorText) {
        notify.show(errorText, notify.notifyType.ERROR, 7*1000);
      } else {
        notify.show('Error information is not available', notify.notifyType.ERROR);
      }
    },

    async createShortLink(item) {
      const res = await fetch(item.dataset.url, { method: 'POST' });
      if (!res.ok) {
        const data = await res.json();
        if (data && typeof data === "object" && "message" in data) {
            notify.show(data.message, notify.notifyType.ERROR);
        }
        throw new Error('Request failed');
      }

      const data = await res.json();

      if (navigator.clipboard?.writeText) {
        await navigator.clipboard.writeText(data.url);
        notify.show("Link copied.", notify.notifyType.SUCCESS);
        console.log('Link copied:', data.url);
      } else {
        notify.show("Clipboard API not supported", notify.notifyType.ERROR);
        notify.show('Copy this link: ' + data.url, notify.notifyType.INFO, 8000);
        console.log('Link not copied (Clipboard API not supported):', data.url);
        //alert('Clipboard API not supported');
      }
    },

    async copyShortLink(item) {
      const res = await fetch(item.dataset.url, { method: 'GET' });
      if (!res.ok) {
        const data = await res.json();
        if (data && typeof data === "object" && "message" in data) {
            notify.show(data.message, notify.notifyType.ERROR);
        }
        throw new Error('Request failed');
      }

      const data = await res.json();

      if (navigator.clipboard?.writeText) {
        await navigator.clipboard.writeText(data.url);
        notify.show("Link copied.", notify.notifyType.SUCCESS);
        console.log('Link copied:', data.url);
      } else {
        notify.show("Clipboard API not supported", notify.notifyType.ERROR);
        notify.show('Copy this link: ' + data.url, notify.notifyType.INFO, 8000);
        console.log('Link not copied (Clipboard API not supported):', data.url);
      }
    },

    async deleteShortLink(item) {
      const res = await fetch(item.dataset.url, { method: 'DELETE' });
      if (!res.ok) {
        const data = await res.json();
        if (data && typeof data === "object" && "message" in data) {
            notify.show(data.message, notify.notifyType.ERROR);
        }
        throw new Error('Request failed');
      }

      notify.show("Link deleted.", notify.notifyType.SUCCESS);
    },

    async share(item) {
      const dialogResult = await openShareLinkDialog({
          title: "Create share link",
          name: "Allow everyone who has the link to view",
          submitText: "Create link",
      });

      if (dialogResult.result !== DIALOG_RESULTS.ok) {
          return;
      }

      const { expiresAt, ttlDays } = dialogResult;

      const result = await share.share({
        endpoint: item.dataset.url,
        method: 'POST',
        fetchOptions: {
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({
              ttlDays: ttlDays,
              nonDeterministic: true,
            })
        }
      });      

      switch (result.status) {
        case 'shared':
          notify.show("Link shared", notify.notifyType.SUCCESS);
          console.log('Shared:', result.url);
          await showLinkSharedDialog(result.url);
          break;

        case 'error':
          if (result.error !== "") {
            notify.show(result.error.message, notify.notifyType.ERROR);  
          } else {
            notify.show("Failed to share link", notify.notifyType.ERROR);  
          }
          console.error('Share error:', result.error);
          break;
      }
    },

    async shareVia(item) {
      const result = await share.shareVia({
        endpoint: item.dataset.url,
        method: 'POST',
        title: "Elengrab",
        text: '',
        fetchOptions: {
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({})
        }
      });      

      switch (result.status) {
        case 'shared':
          notify.show("Link shared", notify.notifyType.SUCCESS);
          console.log('Shared:', result.url);
          break;

        case 'copied':
          notify.show("Link copied", notify.notifyType.SUCCESS);
          console.log('Link copied:', result.url);
          break;

        case 'manual':
          notify.show('Copy this link: ' + result.url, notify.notifyType.INFO, 8000);
          console.log('Copy this link:', result.url);
          break;

        case 'error':
          if (result.error !== "") {
            notify.show(result.error.message, notify.notifyType.ERROR);  
          } else {
            notify.show("Failed to share link", notify.notifyType.ERROR);  
          }
          console.error('Share error:', result.error);
          break;
      }
    },

    async refresh(item) {
      const res = await fetch(item.dataset.url, { method: 'POST' });
      if (!res.ok) {
        const data = await res.json();
        if (data && typeof data === "object" && "message" in data) {
            notify.show(data.message, notify.notifyType.ERROR);
        }
        notify.show('Request failed', notify.notifyType.ERROR);
        throw new Error('Request failed');
      }
    },

    async delete(item) {
      const res = await fetch(item.dataset.url, { method: 'DELETE' });
      if (!res.ok) {
        const data = await res.json();
        if (data && typeof data === "object" && "message" in data) {
            notify.show(data.message, notify.notifyType.ERROR);
        }
        notify.show('Request failed', notify.notifyType.ERROR);
        throw new Error('Request failed');
      }
    }
  },

  position(menu, btn) {
    positionFloatingMenu(menu, btn);
  },

  buildUrl(menu, btn) {
    let url = menu.dataset.menuUrl;
    const itemId = btn.dataset.itemId;

    if (!url || !itemId) return null;

    return url.replace('%7bitemId%7d', itemId);
  },

  beforeOpen(menu, trigger) {
    document.documentElement.classList.add(CLASS_NAMES.ui.blockingActive);
    document.body.classList.add(CLASS_NAMES.ui.blockingActive);
    return true;
  },

  afterClose(menu) {
    document.documentElement.classList.remove(CLASS_NAMES.ui.blockingActive);
    document.body.classList.remove(CLASS_NAMES.ui.blockingActive);
    return true;
  }
};

// Upload menu config
const uploadMenuConfig = {
  triggerSelector: '#header-actions-upload-menu-button',
  menuId: 'upload-menu',
  isStatic: true,

  actions: {
    uploadUrl(item) {
      if (!DOM_ELEMENTS.mediaURLInput) return;

      DOM_ELEMENTS.mediaURLInput.scrollIntoView({
          behavior: "smooth",
          block: "center",
      });

      DOM_ELEMENTS.mediaURLInput.focus({ preventScroll: true });
    },

    uploadFile(item) {
    }
  },

  shouldOpen(trigger) {
    return true;
  },

  beforeOpen(menu, trigger) {
    return true;
  }
};

// Initialize index page menus
export function initIndexMenus() {
  initDomElements();

  initMenu(accountMenuConfig);
  initMenu(settingsMenuConfig);
  initMenu(rowMenuConfig);
  initMenu(uploadMenuConfig);
}

// Initialize channel page menus
export function initChannelMenus() {
  initMenu(accountMenuConfig);
  initMenu(settingsMenuConfig);
  initMenu(rowMenuConfig);
}

// Initialize user downloads page menus
export function initUserDownloadsMenus() {
  initDomElements();

  initMenu(accountMenuConfig);
  initMenu(settingsMenuConfig);
  initMenu(rowMenuConfig);
  initMenu(uploadMenuConfig);
}