// Rules for el() in core.js. Pure, so node tests import it with no DOM.

// Keys that parse their value as HTML. el() takes text and nodes only.
const HTML_KEYS = new Set(['innerhtml', 'outerhtml', 'srcdoc']);
// Keys that load or run a URL.
const URL_KEYS = new Set(['href', 'src', 'action', 'formaction', 'xlink:href', 'data', 'poster']);

// The URL parser drops these before it reads the scheme (WHATWG URL: C0 controls and space, tab and newline anywhere).
const scriptURL = (v) => /^javascript:/i.test(String(v).replace(/[\u0000- ]/g, ''));

// tagRefusal: why el() must not make tag, or '' when the tag is good. Every caller gives a plain lower-case name.
export function tagRefusal(tag) {
  return typeof tag === 'string' && /^[a-z][a-z0-9-]*$/.test(tag) ? '' : `el() makes only a plain lower-case tag, not ${String(tag)}`;
}

// propRefusal: why el() must not set key k to v, or '' when it can. Handlers go on with addEventListener.
export function propRefusal(k, v) {
  const key = String(k).toLowerCase();
  if (HTML_KEYS.has(key)) return `el() does not set ${k}: give text or nodes`;
  if (key.startsWith('on')) return `el() does not set ${k}: use addEventListener`;
  if (URL_KEYS.has(key) && scriptURL(v)) return `el() does not set ${k} to a javascript: URL`;
  return '';
}
