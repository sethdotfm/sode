// The frame of the manual's pages (web/manual): the head, the page list, "On this page" and the foot. The pages are
// plain HTML with no build step, so each one holds its own copy of the frame. A person edits only what is inside
// <main>, under the line with the Sode version. After a change to a page, to PAGES or to the version, run `node web/test/manualframe.mjs`. It writes the copies and the
// search data (web/manual/search.js). web/test/manual.test.mjs fails while a copy is out of date.
import { readFileSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

export const DIR = join(dirname(fileURLToPath(import.meta.url)), '..', 'manual');

// The version that the pages are for, as Sode says it (VersionLabel in internal/app/version.go). It is in the HTML,
// since the pages also open from GitHub Pages and from file://.
const versionGo = readFileSync(join(DIR, '..', '..', 'internal', 'app', 'version.go'), 'utf8');
const goText = (name) => versionGo.match(new RegExp(`\\b${name}\\s*=\\s*"([^"]+)"`))[1];
export const VERSION = `${goText('Stage')} ${goText('Version')}`;

// The page list, in reading order: [file name, name in the list].
export const PAGES = [
  ['index', 'What Sode is'],
  ['setup', 'First setup'],
  ['take', 'Take a route'],
  ['keyboard', 'Keyboard'],
  ['levels', 'Levels'],
  ['presets', 'Presets'],
  ['protect', 'Protect'],
  ['history', 'History and Undo'],
  ['buttons-panels', 'Buttons panels'],
  ['grid-panels', 'Grid panels'],
  ['users', 'Users and locks'],
  ['routers', 'Routers and tie lines'],
  ['settings', 'Settings'],
  ['logs', 'Logs and status'],
  ['assistants', 'AI assistants and the API'],
  ['troubleshooting', 'Troubleshooting'],
  ['glossary', 'Glossary'],
];

// "On this page" shows from this many headings.
const TOC_FROM = 3;

const plain = (html) =>
  html
    .replace(/<[^>]*>/g, ' ')
    .replace(/&lt;/g, '<')
    .replace(/&gt;/g, '>')
    .replace(/&nbsp;/g, ' ')
    .replace(/&amp;/g, '&')
    .replace(/\s+/g, ' ')
    .replace(/ ([.,:;)])/g, '$1')
    .trim();

// What a person wrote: the inside of <main> without the version line.
export function bodyOf(html) {
  const m = html.match(/<main\b[^>]*>\n([\s\S]*?)<\/main>/);
  if (!m) throw new Error('no <main>');
  return m[1].replace(/^<p class="bl-hint">For Sode [^<]*<\/p>\n/, '');
}

const headings = (body) => [...body.matchAll(/<h2 id="([\w-]+)">([\s\S]*?)<\/h2>/g)].map((m) => ({ id: m[1], text: m[2].trim() }));

// The page list, for the column at the side and for the menu of the Pages button on a phone. The name has two spans: a
// menu item makes the outer one a block, and only a span inside it keeps the browser's underline off.
const links = (name, part) =>
  PAGES.map(
    ([n, l]) =>
      `<a class="${part}${n === name ? ' active' : ''}" href="${n}.html"${n === name ? ' aria-current="page"' : ''}><span><span class="sode-manual__name">${l}</span></span></a>`,
  ).join('\n');

export function pageHtml(name, body, version = VERSION) {
  const label = PAGES.find(([n]) => n === name)[1];
  const heads = headings(body);
  const toc =
    heads.length < TOC_FROM
      ? ''
      : `<nav class="sode-manual__toc" aria-label="On this page">
<p class="bl-label">On this page</p>
<ul>
${heads.map((h) => `<li><a href="#${h.id}">${h.text}</a></li>`).join('\n')}
</ul>
</nav>
`;
  return `<!doctype html>
<html lang="en" class="bl-scroll bl-scroll--lg">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>${label} - Sode manual</title>
<link rel="icon" type="image/png" href="icon.png">
<meta name="color-scheme" content="light dark">
<script src="../vendor/belay-ui/js/prefs.js"></script>
<link rel="stylesheet" href="../vendor/belay-ui/fonts/belay.css">
<link rel="stylesheet" href="../vendor/belay-ui/css/bl.tokens.css">
<link rel="stylesheet" href="../vendor/belay-ui/css/bl.css">
<link rel="stylesheet" href="manual.css">
</head>
<body>
<header class="bl-toolbar sode-manual__bar">
<span class="bl-toolbar__title">Sode manual</span>
<a class="bl-btn bl-btn--ghost" id="manual-sode" href="../" hidden>Open Sode</a>
<span class="bl-toolbar__spacer"></span>
<div class="bl-menu-wrap sode-manual__pages" id="manual-go">
<button type="button" class="bl-btn" id="manual-pages" aria-expanded="false" aria-controls="manual-menu">Pages</button>
<nav class="bl-menu bl-menu--end sode-manual__menu" id="manual-menu" aria-label="Pages" hidden>
${links(name, 'bl-menu__item')}
</nav>
</div>
<div class="bl-menu-wrap sode-manual__find" id="manual-find" role="search">
<input type="search" class="bl-input" id="manual-search" placeholder="Search the manual" aria-label="Search the manual" autocomplete="off" spellcheck="false" role="combobox" aria-expanded="false" aria-controls="manual-found" aria-autocomplete="list">
<div class="bl-menu bl-menu--end sode-manual__found" id="manual-found" role="listbox" aria-label="Matching pages" hidden></div>
<p class="bl-menu bl-menu--end bl-hint sode-manual__none" id="manual-none" role="status" hidden>No match. Try fewer letters or another word.</p>
</div>
</header>
<div class="sode-manual">
<nav class="bl-tabs bl-tabs--vertical sode-manual__list" id="manual-list" aria-label="Pages">
${links(name, 'bl-tab')}
</nav>
<main class="sode-manual__text" id="manual-text">
<p class="bl-hint">For Sode ${version}</p>
${body}</main>
${toc}</div>
<footer class="sode-manual__foot"><p class="bl-hint">An LLM wrote this draft of the manual. If the manual and Sode do not agree, trust Sode.</p></footer>
<script src="search.js"></script>
<script src="manual.js"></script>
</body>
</html>
`;
}

// One search entry for the start of each page and one for each heading in it.
export function searchEntries(pages) {
  return pages.flatMap(([name, body]) => {
    const page = PAGES.find(([n]) => n === name)[1];
    const parts = body.split(/(?=<h2 id=")/);
    return parts.map((part) => {
      const [h] = headings(part);
      return {
        href: `${name}.html${h ? `#${h.id}` : ''}`,
        page,
        head: h ? plain(h.text) : '',
        text: plain(part.replace(/<h[12]\b[\s\S]*?<\/h[12]>/, '')),
      };
    });
  });
}

export const searchJs = (pages) => `// Made by web/test/manualframe.mjs from the pages. Do not edit it by hand.
// prettier-ignore
window.sodeManual = [
${searchEntries(pages)
  .map((e) => `${JSON.stringify(e)},`)
  .join('\n')}
];
`;

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  const pages = PAGES.map(([name]) => [name, bodyOf(readFileSync(join(DIR, `${name}.html`), 'utf8'))]);
  for (const [name, body] of pages) writeFileSync(join(DIR, `${name}.html`), pageHtml(name, body));
  writeFileSync(join(DIR, 'search.js'), searchJs(pages));
}
