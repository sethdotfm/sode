// Icons draw from symbols copied into the page, never from a <use> of the external sprite. For every <use> made against
// it, Chrome loads and lays out its own copy of lucide.svg (370 KB, about 16,700 nodes). It frees that copy only at a
// major GC. So a panel that redrew a tick each second climbed past 4 GB (TestChromeRunPageHoldsNoMemory). Imports nothing.
// A `sode-` name comes from sodeicons.svg, the owner-approved Sode-owned icons (AGENTS.md); all others from Lucide.

const SPRITE = new URL('vendor/belay-ui/icons/lucide.svg', import.meta.url).href;
const OWN_SPRITE = new URL('sodeicons.svg', import.meta.url).href;
const OWN = 'sode-';
const NS = 'http://www.w3.org/2000/svg';
const PREFIX = 'bl-i-'; // the page's own ids never collide with an icon name

export const localHref = (name) => `#${PREFIX}${name}`;
export const nameOfHref = (href) => (String(href).startsWith(`#${PREFIX}`) ? String(href).slice(PREFIX.length + 1) : '');

// The one <symbol> for name, renamed to its local id; '' when the sprite has none.
export function symbolMarkup(sprite, name) {
  if (!/^[a-z0-9-]+$/.test(name)) return '';
  const m = new RegExp(`<symbol id="${name}"([\\s>][\\s\\S]*?</symbol>)`).exec(sprite);
  return m ? `<symbol id="${PREFIX}${name}"${m[1]}` : '';
}

const texts = new Map(); // sprite URL to the Promise<string> of its file, read one time
const spriteOf = (name) => (name.startsWith(OWN) ? OWN_SPRITE : SPRITE);
let defs = null;
const asked = new Set();

// The href for a <use>; the symbol joins the page after the sprite is read, and the <use> draws it then.
export function iconHref(name, doc = document) {
  if (!asked.has(name)) {
    asked.add(name);
    const url = spriteOf(name);
    if (!texts.has(url))
      texts.set(
        url,
        fetch(url).then((r) => (r.ok ? r.text() : Promise.reject(new Error(String(r.status))))),
      );
    texts.get(url).then(
      (t) => {
        const m = symbolMarkup(t, name);
        if (!m) return;
        if (!defs?.isConnected) {
          defs = doc.createElementNS(NS, 'svg');
          defs.setAttribute('aria-hidden', 'true');
          defs.setAttribute('width', '0');
          defs.setAttribute('height', '0');
          defs.style.position = 'absolute';
          (doc.body || doc.documentElement).append(defs);
        }
        // Parsed in the <svg>'s context, so no extra document is made for it.
        defs.insertAdjacentHTML('beforeend', m);
      },
      () => {
        // Not read: the next icon asks again.
        texts.delete(url);
        asked.delete(name);
      },
    );
  }
  return localHref(name);
}

// Static markup (index.html) writes <use href="#bl-i-<name>">; this brings in its symbols.
export function adoptIcons(root = document) {
  for (const u of root.querySelectorAll(`use[href^="#${PREFIX}"]`)) iconHref(nameOfHref(u.getAttribute('href')), root.ownerDocument || root);
}
