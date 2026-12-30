// Census of the button roles (docs/color-roles.md, Buttons). Every bl-btn--commit, bl-btn--ok and bl-btn--danger in
// web/*.js and web/*.html is in ALLOW with its count and its reason. A new use fails until its row says why, and a
// row that no longer matches fails too. A commitLook call with a wish (web/core.js) counts as a commit use.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { dirname, join } from 'node:path';

const dir = join(dirname(fileURLToPath(import.meta.url)), '..');
const files = readdirSync(dir).filter((f) => /\.(js|html)$/.test(f));
const src = new Map(files.map((f) => [f, readFileSync(join(dir, f), 'utf8')]));
const code = (f) =>
  src
    .get(f)
    .split('\n')
    .filter((l) => !/^\s*(\/\/|<!--|\*)/.test(l));

const ROLE = {
  commit: (l) => /bl-btn--commit\b/.test(l) || /commitLook\((?:[^()]|\([^()]*\))*,/.test(l),
  ok: (l) => /bl-btn--ok\b/.test(l),
  danger: (l) => /bl-btn--danger\b/.test(l),
};

// Commit: every Take, and Save while edits are unsaved. Ok: a positive finish. Danger: cannot be undone.
const ALLOW = {
  'core.js': { commit: 2, why: 'commitLook, the one writer of a wished commit look' },
  'desktop.js': { commit: 1, ok: 1, why: 'the main Take; Add while a preset adds patches' },
  'mobile.js': { commit: 1, ok: 1, why: "the phone's Go (Take); Add while a preset adds patches" },
  'gridpopup.js': { commit: 2, ok: 1, why: "the Grid popup's Take; Add while a preset adds patches" },
  'gridpaneltake.js': { commit: 2, why: "the Grid panel's Take" },
  'panelview.js': { commit: 3, why: 'the Take cell of a Buttons panel' },
  'editorview.js': { commit: 1, why: "the panel editor's picture of a Take cell" },
  'index.html': {
    commit: 2,
    danger: 1,
    why: 'the Confirm take, Save of a filter set name; Clear History for everyone (the page Take is amber from desktop.js)',
  },
  'panel.html': { commit: 1, why: 'the Confirm take of a panel page' },
  'panelmount.js': { commit: 1, why: 'the Confirm take of a panel page that has no panel.html markup' },
  'tiepicker.js': { commit: 2, why: 'the Take of the Tie line picker' },
  'tieconfirm.js': { commit: 2, why: 'the Take of the tie confirm page' },
  'mobilehistory.js': { commit: 2, why: "the phone's Undo and Redo sheet buttons (an Undo swipe is amber)" },
  'presetdialog.js': { commit: 1, danger: 1, why: 'Take of the selected preset (its Save is plain, owner 2026-12-21); the armed Delete of a preset' },
  'presetsave.js': { commit: 1, why: 'Save in the Save as preset dialog' },
  'filters.js': { commit: 2, why: 'Save while a filter set has unsaved edits' },
  'settingssave.js': { commit: 3, why: 'Save while Settings has unsaved edits' },
  'savereview.js': { commit: 5, why: 'Save and Save and reconnect in the Settings save review' },
  'pinprompt.js': { commit: 1, ok: 2, why: 'the PIN check of a Save (commit) or of a task it finishes (ok)' },
  'paneleditor.html': { commit: 1, why: "the panel editor's Save" },
  'editorlive.js': { commit: 2, why: "the Live Editor's Save" },
  'panelshare.js': { commit: 1, why: 'Save of the sharing changes' },
  'panelkeytab.js': { commit: 1, ok: 1, danger: 1, why: 'Save networks while edited; Make key; Rotate, Revoke or Replace a key' },
  'panelkeepalive.js': { commit: 1, why: 'Save of a typed device name' },
  'approvalcards.js': { ok: 1, why: 'Approve' },
  'historypick.js': { ok: 1, why: 'Add a preset from History' },
  'itemlinkview.js': { ok: 2, why: 'Copy and Copied' },
  'lock.js': { ok: 1, why: "the Lock's Sign in key" },
  'mykeys.js': { ok: 1, why: 'Make key' },
  'myclients.js': { ok: 1, danger: 2, why: 'Make key; the armed Remove of an API client' },
  'usersclients.js': { ok: 1, why: 'Make key' },
  'panelassign.js': { ok: 2, why: "Assign on each instance's row; Assign or Rename in the name clash dialog" },
  'sendcopy.js': { ok: 1, why: 'Send' },
  'transferdialog.js': { ok: 1, why: 'Export' },
  'setupwizard.js': { ok: 2, why: "the setup wizard's Finish and Open Sode, which end setup" },
  'editorpagecopy.js': { ok: 1, why: 'Copy a page' },
  'editorlayout.js': { ok: 1, why: 'Apply a ready layout to a Page' },
  'editorchanged.js': { commit: 1, danger: 1, why: 'Save my version of a panel that changed elsewhere; Load new copy, which drops the edits' },
  'editorleave.js': { commit: 1, danger: 1, why: 'Save and leave; Leave without saving, which drops the edits' },
  'editornotake.js': { commit: 1, why: 'Save anyway, for a panel with no Take cell' },
  'editorlib.js': { danger: 1, why: 'Delete an icon from the library' },
  'editorpagebar.js': { danger: 1, why: 'Delete a page and its cells' },
  'editortemplates.js': { danger: 1, why: 'the armed Delete of a template' },
  'keyview.js': { danger: 2, why: 'the armed Revoke of an API key' },
  'panelslist.js': { danger: 1, why: 'the armed Delete of a panel' },
  'profiles.js': { danger: 1, why: 'the armed Remove of a preset or a filter set in a Profile' },
  'users.js': { danger: 2, why: 'the armed Remove of a user' },
};

test('every commit, ok and danger button is in ALLOW with its reason', () => {
  const found = {};
  for (const f of files)
    for (const l of code(f))
      for (const [k, is] of Object.entries(ROLE))
        if (is(l)) {
          found[f] ??= {};
          found[f][k] = (found[f][k] || 0) + 1;
        }
  const want = Object.fromEntries(Object.entries(ALLOW).map(([f, r]) => [f, Object.fromEntries(Object.entries(r).filter(([k]) => k !== 'why'))]));
  assert.deepEqual(found, want);
  for (const [f, r] of Object.entries(ALLOW)) assert.ok(r.why?.length > 3, `${f} has no reason`);
});

// An icon-only button is the kit's square ghost button, at one size (docs/color-roles.md). The rows below keep
// another look, each with its reason.
const ICON_ALLOW = {
  'connview.js': { n: 1, why: 'the phone header puts bl-btn--icon on the ghost Routers button of listButton' },
  'banner.js': { n: 1, why: "the result banner's close, kept until the status tone work lands" },
  'brokenbanner.js': { n: 1, why: "the Broken presets banner's close, kept until the status tone work lands" },
  'inbox.js': { n: 1, why: "the kit's toast close (llms.txt Toast) is small" },
  'panelwatch.js': { n: 1, why: "the kit's toast close (llms.txt Toast) is small" },
  'findmode.js': { n: 1, why: 'the find steps inside the Grid field find input, and the same buttons beside the History search boxes' },
  'index.html': {
    n: 3,
    why: 'the raised Grid button and + of the patch boxes (+ on the phone too), in line with Take and Clear',
  },
  'panel.html': { n: 3, why: "the panel page's Kiosk, Full screen and Full width: the bar stays as high as the Lock chip, so the title is on its centre line" },
  'pinshow.js': { n: 1, why: 'the Show PIN eye fits inside the input group of a PIN box' },
  'orderedlist.js': { n: 1, why: 'row tools of the windowed editor lists: a taller row shows fewer rows' },
  'editorgridlist.js': { n: 1, why: 'the tool bar of the Grid editor lists, in step with their rows' },
  'editorrouterlist.js': { n: 1, why: 'the tool bar of the Grid editor router list, in step with its rows' },
};

test('an icon-only button is bl-btn--ghost bl-btn--icon, with no size modifier', () => {
  const odd = {};
  for (const f of files)
    for (const l of code(f))
      for (const m of l.matchAll(/(['"`])([^'"`\n]*\bbl-btn--icon\b[^'"`\n]*)\1/g)) {
        const c = m[2].split(/\s+/);
        if (!c.includes('bl-btn--ghost') || c.some((x) => /^bl-btn--(sm|lg|icon-lg)$/.test(x))) odd[f] = (odd[f] || 0) + 1;
      }
  assert.deepEqual(odd, Object.fromEntries(Object.entries(ICON_ALLOW).map(([f, r]) => [f, r.n])));
});

// The kit's disabled look is the one disabled look: no Sode rule fades or recolors a disabled button. The Sode-owned
// parts (ADR 0015) draw their own.
const OWN_PART = /\.sode-(level|chip)\b/;
test('no Sode CSS changes the look of a disabled button', () => {
  const hits = readdirSync(dir)
    .filter((f) => f.endsWith('.css'))
    .flatMap((f) =>
      (
        readFileSync(join(dir, f), 'utf8')
          .replace(/\/\*[\s\S]*?\*\//g, '')
          .match(/[^{}]+\{[^}]*\}/g) || []
      )
        .filter((r) => /(bl-btn|button)[^{,]*(:disabled|\.disabled|\[disabled\]|\[aria-disabled)/.test(r.split('{')[0]) && !OWN_PART.test(r.split('{')[0]))
        .filter((r) => /(^|[;{\s])(opacity|filter|color|background(-color)?|border(-color)?)\s*:/.test(r.split('{')[1]))
        .map((r) => `${f} ${r.split('{')[0].trim()}`),
    );
  assert.deepEqual(hits, []);
});
