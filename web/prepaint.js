// Classic script in <head> (blocks) so there is no flash. Every page gets the theme, scale, density and
// layout. The main page also gets flip and Hide History; other pages pass data-only="theme".
// Repeats prefs.js resolve() and cachedProfile() inline; web/test/prepaint.test.mjs fails if they disagree.
(() => {
  const root = document.documentElement;
  const themeOnly = document.currentScript?.dataset.only === 'theme';
  // v2 reads no v1 keys: the first v2 load clears every sode-* key, then stamps. First on every
  // page, so nothing reads a v1 key before it goes. The stamp rises with config.Format only when old keys would mislead.
  try {
    if (localStorage.getItem('sode-format') !== '2') {
      for (let i = localStorage.length - 1; i >= 0; i--) {
        const k = localStorage.key(i);
        if (k?.startsWith('sode-')) localStorage.removeItem(k);
      }
      localStorage.setItem('sode-format', '2');
    }
  } catch {}
  let g = {};
  const get = (k) => {
    try {
      return localStorage.getItem(k);
    } catch {
      return null;
    }
  };
  try {
    g = JSON.parse(get('sode-browser-defaults')) || {};
  } catch {}
  let mine = {};
  try {
    // Only with a session token kept (else this load is a guest): as cachedProfile() in prefs.js.
    let tab = null;
    try {
      tab = sessionStorage.getItem('sode-tab-session');
    } catch {}
    const c = JSON.parse(get('sode-profile-prefs'));
    if ((get('sode-session') || tab) && c && typeof c.user === 'string' && c.user && c.prefs && typeof c.prefs === 'object') mine = c.prefs;
  } catch {}
  const word = (v) => (typeof v === 'boolean' ? (v ? 'on' : 'off') : v);
  const pick = (key, name, ok, def) => {
    const own = get(key);
    if (ok.includes(own)) return own;
    for (const v of [word(mine[name]), word(g[name])]) if (ok.includes(v)) return v;
    return def;
  };
  // The one bridge to the kit's prefs.js (loaded before this file), which puts Theme, Scale and Density on <html>.
  // Sode's prefs win: the kit's own stored copy is only a copy. device.js calls sodeKit.apply after each change.
  const KIT_THEME = { system: 'auto', light: 'light', dark: 'dark' };
  // The kit drops the view transition it starts for a theme change. A skipped one (hidden tab, a change before the last
  // one ran) then rejects with nobody to catch it. So mark its promises handled, only for the time of the set call.
  const kitSet = (kit, k, v) => {
    const start = document.startViewTransition;
    if (start)
      document.startViewTransition = (cb) => {
        const t = start.call(document, cb);
        for (const p of [t.ready, t.finished, t.updateCallbackDone]) p?.catch(() => {});
        return t;
      };
    try {
      kit.set(k, v);
    } finally {
      if (start) delete document.startViewTransition;
    }
  };
  // theme is the Sode theme pref; held is 'light' or 'dark' while a page holds its own theme (a panel that stores one).
  const apply = ({ theme, scale, density, held }) => {
    const kit = globalThis.blPrefs;
    if (!kit) return;
    kitSet(kit, 'theme', KIT_THEME[held || theme]);
    kitSet(kit, 'scale', scale);
    kitSet(kit, 'density', density);
    // The kit stores each value it is given, and has no way to apply one without that. A held theme belongs to this
    // page, not to the viewer. So the stored copy keeps the viewer's theme, and the next page paints it first.
    if (!held) return;
    try {
      const copy = JSON.parse(localStorage.getItem('belay-ui-prefs'));
      if (copy && typeof copy === 'object') localStorage.setItem('belay-ui-prefs', JSON.stringify({ ...copy, theme: KIT_THEME[theme] }));
    } catch {}
  };
  globalThis.sodeKit = { apply };
  // The kit changes the theme inside a view transition, which runs after the first frame. If its stored copy (or a
  // ?theme= in the URL) is not Sode's theme, the first frame shows the wrong theme. So the theme goes on <html> here
  // first, and the transition then changes nothing. This is the one place Sode sets data-theme.
  const theme = pick('sode-theme', 'theme', ['system', 'light', 'dark'], 'system');
  if (theme === 'system') delete root.dataset.theme;
  else root.dataset.theme = theme;
  apply({
    theme,
    scale: pick('sode-scale', 'scale', ['100', '115', '130', '150'], '100'),
    density: pick('sode-density', 'density', ['1', '2', '3'], '2'),
    held: '',
  });
  // A v2 browser can still hold these removed keys (docs/persisted-names.md). sode-accent is the accent of the removed
  // page border color. sode-bookmarks and sode-preset-keys are lists that the Presets strip order replaced.
  try {
    for (const k of ['sode-accent', 'sode-bookmarks', 'sode-preset-keys']) localStorage.removeItem(k);
  } catch {}
  let layout = pick('sode-layout', 'layout', ['auto', 'phone', 'desktop'], 'auto');
  if (layout === 'auto') layout = matchMedia('(max-width: 700px) and (pointer: coarse)').matches ? 'phone' : 'desktop';
  root.dataset.layout = layout;
  if (layout === 'phone') root.dataset.blLayout = 'phone';
  if (themeOnly) return;
  if (pick('sode-flip', 'flip', ['on', 'off'], 'off') === 'on') root.dataset.flip = '';
  if (pick('sode-hide-history', 'hideHistory', ['on', 'off'], 'off') === 'on') root.dataset.sodeHideHistory = '';
})();
