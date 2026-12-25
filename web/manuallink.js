// Links to the offline manual. Each one names a topic (manualrules.js) and opens a new tab, so unsaved edits and staged
// routes stay. docs/agents/web-layout.md (The manual) says how to add one.
import { el, on, icon, setTip } from './core.js';
import { pageOf } from './palettecatalogue.js';
import { manualHref, manualOffered } from './manualrules.js';

const root = document.documentElement;
// The Node tests have no location.
export const PAGE = typeof location === 'undefined' ? 'main' : pageOf(location.pathname.slice(new URL('./', document.baseURI).pathname.length));

let user = '';
export const canOffer = () =>
  // The address flag counts before the panel is read (panelfull.js initChrome).
  manualOffered({ page: PAGE, kiosk: root.hasAttribute('data-sode-kiosk') || /(?:^#|&)kiosk=1(?:&|$)/.test(globalThis.location?.hash || ''), user });

function paint() {
  const off = !canOffer();
  for (const a of document.querySelectorAll('a[data-manual]')) a.hidden = off;
}
on('access', (a) => {
  user = a.user || '';
  if (PAGE === 'panel') paint();
});
if (PAGE === 'panel') {
  globalThis.addEventListener?.('hashchange', paint);
  new MutationObserver(paint).observe(root, { attributes: true, attributeFilter: ['data-sode-kiosk'] });
}

// The service worker keeps troubleshooting.html (sw.js). Without the worker there is no manual while Sode does not answer.
export const keptOffline = () => !!globalThis.navigator?.serviceWorker?.controller;

export function setTopic(a, topic) {
  a.href = manualHref(topic);
  a.dataset.manual = topic;
}

function link(topic, cls, text, name) {
  const a = el('a', cls, text);
  setTopic(a, topic);
  a.target = '_blank';
  a.rel = 'noopener';
  a.setAttribute('aria-label', `${text}${name ? `: ${name}` : ''} (opens a new tab)`);
  a.hidden = !canOffer();
  return a;
}

// The Manual link of a heading or a dialog header. name: what it explains, for a screen reader.
export const manualLink = (topic, name, cls = 'sode-manual-link') => link(topic, `bl-hint ${cls}`, 'Manual', name);

// A click on a in the next ms does nothing: it can be the second press on what was there before.
const quietUntil = new WeakMap();
export function quiet(a, ms = 400) {
  if (!quietUntil.has(a)) a.addEventListener('click', (e) => performance.now() < quietUntil.get(a) && e.preventDefault());
  quietUntil.set(a, performance.now() + ms);
  return a;
}

// The link of a message that a person meets under pressure. Its topic is a group of troubleshooting.html.
export function fixLink(topic, name = '', quietMs = 400) {
  return quiet(link(topic, 'bl-btn bl-btn--outline bl-btn--sm sode-fix-link', 'How to fix this', name), quietMs);
}

// The same link where a button with words has no room.
export function fixIcon(topic) {
  const a = fixLink(topic);
  a.className = 'bl-btn bl-btn--ghost bl-btn--icon sode-fix-link';
  a.replaceChildren(icon('circle-help'));
  setTip(a, 'How to fix this');
  return a;
}

// Puts the link in the header of a dialog that the page's HTML holds. The text of titleId is its name.
export function headerLink(titleId, topic) {
  const title = document.getElementById(titleId);
  if (title) title.after(manualLink(topic, title.textContent));
}

export const openManual = (href) => window.open(new URL(href, document.baseURI), '_blank', 'noopener');

// The link of the Lost link banner (renderDown in core.js), or null. While the Server link is down, Sode does not serve
// the manual, so the link shows only where the service worker keeps the page.
export function downLink({ links }) {
  if (links?.[0] === false) return keptOffline() ? fixLink('fixServer') : null;
  return fixLink(links ? 'fixRouter' : 'routers');
}
