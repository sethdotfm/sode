// One look for one thing on every page (run 2, #1119): the dialog footers and the empty states.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { dirname, join } from 'node:path';

const web = join(dirname(fileURLToPath(import.meta.url)), '..');
const files = readdirSync(web)
  .filter((f) => /\.(js|html)$/.test(f))
  .map((f) => [f, readFileSync(join(web, f), 'utf8')]);

// The text from open to its closing bracket, and the parts of a list split at its own commas.
function inside(s, at) {
  let depth = 0;
  for (let i = at; i < s.length; i++) {
    if ('([{'.includes(s[i])) depth++;
    else if (')]}'.includes(s[i]) && !--depth) return s.slice(at + 1, i);
  }
  return '';
}
function parts(list) {
  const out = [''];
  let depth = 0;
  for (const c of list) {
    if ('([{'.includes(c)) depth++;
    if (')]}'.includes(c)) depth--;
    if (c === ',' && !depth) out.push('');
    else out[out.length - 1] += c;
  }
  return out.map((p) => p.trim()).filter(Boolean);
}

const isButton = (s) => /\bbtn\(|\bbutton\(|bl-btn/.test(s);
const isDismiss = (s) => /bl-btn--outline/.test(s);
// The dismiss button is first, at the left; the actions are after it, the main one last (kit llms.txt, Modal).
// After the Tie line picker, Take must not come under the press on its Next, so those two dialogs keep their own order.
const OWN_ORDER = ['tiepicker.js', 'tieconfirm.js'];

test('each dialog footer starts with its outline dismiss button', () => {
  const bad = [];
  let seen = 0;
  for (const [f, s] of files) {
    if (OWN_ORDER.includes(f)) continue;
    for (const m of s.matchAll(/\bfoot: ?\[/g)) {
      const defs = parts(inside(s, m.index + m[0].length - 1)).map((p) => {
        if (!/^\w+$/.test(p)) return p;
        const at = s.search(new RegExp(`\\b(const|let) ${p}\\b[^;]*?=`));
        return at < 0 ? p : s.slice(at, s.indexOf(';\n', at));
      });
      const buttons = defs.filter(isButton);
      if (!buttons.length) continue;
      seen++;
      if (!isDismiss(buttons[0])) bad.push(`${f}: ${buttons[0].slice(0, 80)}`);
    }
    for (const m of s.matchAll(/<div class="bl-modal__footer/g)) {
      seen++;
      const first = s.slice(m.index).match(/<button[^>]*>/)[0];
      if (!isDismiss(first)) bad.push(`${f}: ${first}`);
    }
  }
  assert.ok(seen > 30, `only ${seen} footers found`);
  assert.deepEqual(bad, []);
});

// One part for a thing that is not there yet: a title with no period, then one sentence with the next step. The Presets
// strip has one line. The notes of an empty History search are in searchbox.js and keep one line for now.
test('each empty state has a title and a message', () => {
  const bad = [];
  for (const [f, s] of files) {
    if (f === 'presetstrip.js' || f === 'searchbox.js') continue;
    for (const m of s.matchAll(/(?<=['"`][^'"`\n]*)\bbl-empty(?![\w-])/g)) {
      if (f === 'panel.html' && s.slice(m.index).startsWith('bl-empty"><p class="bl-empty__title sode-panel__turn-text">')) continue;
      const near = s.slice(m.index, m.index + 600);
      if (/^bl-empty[^'"`]*['"`]\)/.test(near)) continue; // a selector
      if (f === 'index.html' && /sode__sets-empty/.test(near.slice(0, 60))) continue;
      if (!/bl-empty__title|\btitle\b|offlineTitle/.test(near) || !/bl-empty__msg|\bmsg\b|offlineDetail/.test(near)) bad.push(`${f}: ${near.slice(0, 90)}`);
    }
    for (const m of s.matchAll(/\bemptyBox\([^,]+, ('[^']*'|"[^"]*")/g)) if (/\.['"]$/.test(m[1])) bad.push(`${f}: a period in the title ${m[1]}`);
  }
  assert.deepEqual(bad, []);
});
