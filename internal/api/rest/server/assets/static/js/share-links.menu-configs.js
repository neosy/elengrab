import { initMenu} from './menu.js';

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

// Initialize user downloads page menus
export function initMenus() {
  initMenu(accountMenuConfig);
}