// The phone header's user button: the name of who is signed in, with Lock and Sign out, or Sign in for a guest. The rules
// are those of Settings > My user (devicesettings.js). It reads the access state only, so nothing new goes out before a
// sign-in.
import { el, on, emit, icon } from './core.js';
import { signInOffered } from './lockrules.js';
import { menuButton } from './menubutton.js';

export function phoneUser(box) {
  let shown = null;
  let menu = null;
  on('access', (L) => {
    const what = L.user ? `user ${L.user}` : signInOffered(L) ? 'guest' : '';
    if (what === shown) return;
    shown = what;
    menu = null;
    if (L.user) {
      const m = menuButton(
        el('span', 'bl-truncate', L.user),
        [
          { id: 'lock', ic: 'lock', text: 'Lock', run: () => emit('localLock') },
          { id: 'signout', ic: 'user-round-x', text: 'Sign out', run: () => emit('logout') },
        ],
        { ic: '', cls: 'bl-btn--ghost sode-m__user-btn', name: `Signed in as ${L.user}` },
      );
      m.button.setAttribute('aria-label', `Signed in as ${L.user}. Lock and Sign out`);
      menu = m;
      box.replaceChildren(m.wrap);
    } else if (what) {
      const b = el('button', { class: 'bl-btn sode-m__user-btn', type: 'button' }, icon('user-round'), 'Sign in');
      b.addEventListener('click', () => emit('login'));
      box.replaceChildren(b);
    } else box.replaceChildren();
  });
  on('locking', () => menu?.close(false));
}
