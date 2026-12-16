// Classic script in <head> (blocks) so there is no flash. Every page gets the theme, scale and density. The main page
// also gets layout and flip; other pages pass data-only="theme".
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
  // The kit's prefs.js (loaded before this file) puts them on <html>; its own stored copy is only a copy. As device.js
  // applyKit(). The kit changes the theme inside a view transition, which runs after the first frame. If its stored
  // copy (or a ?theme= in the URL) is not Sode's theme, the first frame shows the wrong theme. So the theme goes on
  // <html> here first, and the transition then changes nothing.
  const theme = pick('sode-theme', 'theme', ['system', 'light', 'dark'], 'system');
  if (theme === 'system') delete root.dataset.theme;
  else root.dataset.theme = theme;
  const kit = globalThis.blPrefs;
  // The kit drops the transition it starts. A skipped one (hidden tab, a change before the last one ran) then rejects
  // with nobody to catch it. So mark its promises handled. Keep in step with kitSet() in device.js.
  const kitSet = (k, v) => {
    const start = document.startViewTransition;
    if (start)
      document.startViewTransition = (cb) => {
        const t = start.call(document, cb);
        for (const p of [t.ready, t.finished, t.updateCallbackDone]) p?.catch(() => {});
        return t;
      };
    try {
      kit?.set(k, v);
    } finally {
      if (start) delete document.startViewTransition;
    }
  };
  kitSet('theme', theme === 'system' ? 'auto' : theme);
  kitSet('scale', pick('sode-scale', 'scale', ['100', '115', '130', '150'], '100'));
  kitSet('density', pick('sode-density', 'density', ['1', '2', '3'], '2'));
  // The accent is always the kit's. A browser can still keep the accent of the removed page border color.
  try {
    localStorage.removeItem('sode-accent');
  } catch {}
  if (themeOnly) return;
  let layout = pick('sode-layout', 'layout', ['auto', 'phone', 'desktop'], 'auto');
  if (layout === 'auto') layout = matchMedia('(max-width: 700px) and (pointer: coarse)').matches ? 'phone' : 'desktop';
  root.dataset.layout = layout;
  if (layout === 'phone') root.dataset.blLayout = 'phone';
  if (pick('sode-flip', 'flip', ['on', 'off'], 'off') === 'on') root.dataset.flip = '';
})();
