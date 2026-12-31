// The server decides who is allowed to set up a client (ADR 0006): a Trusted user, within their own Rights.
import { $, el, on, setOff } from './core.js';
import { sessionFetch, jsonCall } from './sessionkey.js';
import { check, segmented } from './formbits.js';
import { openShare } from './panelshare.js';
import { shareLabel, hasClient, isPublic, actsSavedNote, actsSwitch, PUBLIC_WARNING } from './panelsrules.js';
import { confirmBox } from './confirmbox.js';
import { guardActs } from './actsguard.js';
import { NUMBERED, draftOf, rightsOf } from './rightsrules.js';
import { laterHint, rightsRouters } from './rightsrouters.js';
import { rightsRows } from './sidebarrules.js';

const EXAMPLES = { sources: '1-8, 12', dsts: '1-8, 12', levels: '1, 2' };

// The signed-in user, so the owner's own panel reads "Only you", as on the panels list.
let me = '';
on('access', (a) => {
  me = a.user || '';
});

const api = jsonCall(sessionFetch, { failed: (s) => `Sode answered ${s}` });

export function createAccessTab(ed) {
  const node = el('div', 'sode-side__tab');
  const acts = segmented(
    'ed-acts',
    'Authentication mode',
    [
      ['session', 'User'],
      ['both', 'Both'],
      ['api', 'API'],
      ['public', 'Public'],
    ],
    async (want) => {
      // A switch that makes or ends the client waits for the Confirm (actsguard.js). A newer choice cancels an open one,
      // and Cancel puts the old mode back.
      guard.cancel();
      const was = ed.fields().acts;
      const sw = actsSwitch(was, want);
      if (!sw) {
        asking = null;
        acts.set(was || 'session');
        return;
      }
      asking = want;
      askedFor = ed.panel()?.id;
      actsNote.textContent = '';
      const go = await guardActs(guard, was, want);
      if (asking !== want) return;
      asking = null;
      if (!go) {
        acts.set(ed.fields().acts);
        return;
      }
      // Authentication mode makes or removes the panel's API client, so it is saved immediately and never left as an unsaved edit. The
      // save carries the panel's other unsaved changes with it. A refusal puts the choice back and says why.
      acts.disable(true);
      actsNote.textContent = 'Saving.';
      ed.setFields({ acts: want });
      const refused = await ed.save();
      if (refused) ed.setFields({ acts: undefined });
      // A switch with no Confirm still says what it kept.
      actsNote.textContent = refused || (sw.confirm ? actsSavedNote(want) : `Saved. ${sw.text}`);
    },
    { full: true },
  );
  let asking = null; // the mode an open Confirm is for; update() shows it until the answer
  let askedFor; // the panel it was asked on: opening another panel cancels it
  const guard = confirmBox(node);
  const actsNote = el('p', 'bl-hint sode__hint');
  actsNote.setAttribute('role', 'status');
  const publicWarn = el('p', 'bl-hint sode__hint', PUBLIC_WARNING);
  // Over the notes that come and go, and shown in every mode, so a press never moves it.
  const hide = check('Hide from public directory', { id: 'ed-hide-directory', onChange: (on) => ed.setFields({ hideFromDirectory: on }) });
  const hideHint = el('span', 'bl-hint sode__hint', 'Leaves this panel out of the Public panels page. Its plain link still opens it. Only for a Public panel.');
  hideHint.id = 'ed-hide-directory-note';
  hide.input.setAttribute('aria-describedby', hideHint.id);
  const hideField = el('div', 'sode__field', hide.label, hideHint);
  const actsField = el('div', 'sode__field', el('span', 'sode__field-label', 'Authentication mode'), acts.node, hideField, guard.node, actsNote, publicWarn);

  const clientBox = el('div', 'sode-side__sec');
  const current = el('p', 'bl-hint sode-side__rights');
  const table = el('dl', 'bl-kv bl-kv--inline sode-side__kv');
  const limit = check('Limit the Rights of this panel', { id: 'ed-limit' });
  const note = el('p', 'bl-hint sode__hint');
  note.setAttribute('role', 'status');
  let draft = null;
  let lists = []; // the shown lists, each with its part of the draft: { part, only, text, example, node }
  const later = laterHint();
  // router: its router with two or more, else null.
  function listField(part, kind, name, hint, router) {
    const all = check(`Only some ${name}`, { id: `ed-rl-${kind}${router ? `-${router.uid}` : ''}`, checked: !part.all });
    const text = el(kind === 'presets' ? 'textarea' : 'input', 'bl-input');
    text.setAttribute('aria-label', router ? `${router.name}: ${name} allowed` : `${name} allowed`);
    text.value = part.text;
    if (kind === 'presets') text.rows = 3;
    // As in the Rights tab: with two or more routers, an empty list says None, and All shows no example.
    const example = () => (!router ? hint : all.input.checked ? `None. Example: ${hint}` : '');
    const l = { part, only: all.input, text, example, node: el('div', 'sode__field', all.label, text) };
    l.only.addEventListener('change', sendRights);
    l.text.addEventListener('input', sendRights);
    lists.push(l);
    return l.node;
  }
  // Rights name presets by id; this list gives the names to type.
  let presets = [];
  api('api/v1/presets')
    .then((r) => (presets = r?.presets || []))
    .catch(() => {});
  const hidden = check('Hide what the client is not allowed to use', { id: 'ed-rl-hidden' });
  const limitLists = el('div', 'sode-side__form');
  const limits = el('div', 'sode-side__form', limitLists, hidden.label);
  limits.hidden = true;
  clientBox.append(current, table, limit.label, limits, note);

  const shareLine = el('p', 'bl-hint sode__hint');
  const shareList = el('ul', 'sode-side__people');
  const shareBtn = $('ed-share'); // in the toolbar
  shareBtn.addEventListener('click', () => {
    openShare(ed.panel(), { api, onSaved: (p) => ed.replaceLoaded(p) });
  });
  const share = el('section', 'sode-side__sec', el('h3', 'bl-section__title sode-side__h', 'Sharing'), shareLine, shareList);
  node.append(el('section', 'sode-side__sec', actsField), clientBox, share);

  // Typing a list sends the Rights as written. A bad list keeps the last good Rights and says why.
  function sendRights() {
    for (const l of lists) Object.assign(l.part, { all: !l.only.checked, text: l.text.value });
    paintLists();
    draft.visibility = hidden.input.checked ? 'hidden' : 'readonly';
    const r = rightsOf(draft, presets);
    note.textContent = r.error || '';
    if (!r.error) ed.setFields({ clientRights: r.rights });
  }
  hidden.input.addEventListener('change', sendRights);
  limit.input.addEventListener('change', () => {
    if (limit.input.checked) {
      draft = draftOf(ed.panel()?.clientRights, rightsRouters(), presets);
      fill();
      sendRights();
    } else {
      ed.setFields({ clientRights: undefined });
    }
  });
  function paintLists() {
    for (const l of lists) l.text.placeholder = l.example();
    later.paint(draft);
  }
  function fill() {
    lists = [];
    const many = draft.byRouter.length > 1;
    const nodes = draft.byRouter.flatMap((b) => {
      const own = NUMBERED.map(([kind, name]) => listField(b[kind], kind, name, EXAMPLES[kind], many ? b.router : null));
      if (!many) return own;
      return [el('fieldset', 'bl-fieldset sode-side__router', el('legend', null, b.router.name), el('div', 'sode-side__form', ...own))];
    });
    limitLists.replaceChildren(...nodes, ...(many ? [later.node] : []), listField(draft.presets, 'presets', 'Presets', 'One name per line'));
    hidden.input.checked = draft.visibility === 'hidden';
    paintLists();
  }

  return {
    node,
    update() {
      const p = ed.panel();
      const ro = ed.readOnly();
      const f = ed.fields();
      if (asking && p?.id !== askedFor) {
        asking = null;
        guard.cancel();
      }
      acts.set(asking ?? f.acts);
      acts.disable(ro);
      publicWarn.hidden = !isPublic(f);
      hide.input.checked = !!f.hideFromDirectory;
      hide.input.disabled = ro || !isPublic(f);
      clientBox.hidden = !hasClient(f);
      if (hasClient(f)) {
        const had = hasClient(p) && p.client;
        current.textContent = had
          ? `API client: ${p.client}. ${f.clientRights ? 'Its unsaved Rights:' : 'Its Rights:'}`
          : 'Saving the panel makes its client, with your own Rights unless you limit them below.';
        table.hidden = !had;
        if (had) {
          const rows = rightsRows(f.clientRights || p.clientRights, rightsRouters());
          table.replaceChildren(...rows.map(([k, v]) => el('div', 'bl-kv__item', el('dt', 'bl-kv__key', k), el('dd', 'bl-kv__val', v))));
        }
        limit.input.disabled = ro;
        limit.input.checked = !!f.clientRights;
        limits.hidden = !limit.input.checked;
        for (const l of lists) l.only.disabled = l.text.disabled = ro;
        hidden.input.disabled = ro;
      }
      const stored = !!p && !ro;
      // Sharing still decides who sees a Public panel on the panels page, not who is allowed to open its link.
      const listedOnly = isPublic(p);
      // Named users are a list; any other choice is one line.
      const named = p?.share?.mode === 'named' && p.share.users?.length ? p.share.users : [];
      const lead = listedOnly ? 'Listed on the panels page for:' : 'Shared with:';
      shareLine.textContent = !p
        ? 'Save the panel first, then choose who can use it.'
        : named.length
          ? lead
          : `${lead} ${shareLabel(p.share, !!me && p.owner?.toLowerCase() === me.toLowerCase())}`;
      shareList.replaceChildren(...named.map((u) => el('li', null, u)));
      shareList.hidden = !named.length;
      setOff(shareBtn, stored ? '' : 'Save the panel first.');
    },
  };
}
