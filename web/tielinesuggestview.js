// Suggested tie lines in Settings > Routers > Tie lines. It shows a group for each link direction, a check box on each
// row, and the buttons that act on many suggestions. Only the DOM is here: the rules are in tielinesuggest.js, and
// settingstielines.js owns the list, the save and the dismissed suggestions.
import { $, el, S } from './core.js';
import { btn } from './formbits.js';
import { suggestSig, acceptName, acceptMany } from './tielinesuggest.js';
import { plural } from './gridmodel.js';

const suggestBox = $('tielines-suggest');
const suggestList = $('tielines-suggest-list');
const pickAll = $('tielines-suggest-all');
const pickAllLabel = pickAll.closest('label').querySelector('.bl-check__label');
const acceptPicked = $('tielines-suggest-accept');
const dismissPicked = $('tielines-suggest-dismiss');

const suggestionsText = (n) => plural(n, 'suggestion', 'suggestions');
const tieLinesText = (n) => plural(n, 'tie line', 'tie lines');

// suggestView: the view, given what settingstielines.js owns. save(next, done) gives '' when it saved. tieLines() is
// the list now. endText(end, kind) is an end as shown. dismiss(keys) keeps the keys as dismissed, then draws the page
// again. say(text) writes the status line. Gives show(groups), which draws the groups of suggestGroups.
export function suggestView({ save, tieLines, endText, dismiss, say }) {
  let groups = []; // the groups that show now
  const every = () => groups.flatMap((g) => g.all);
  // The checked suggestions, by key, also the ones that do not show. A suggestion that goes is no longer checked.
  const picked = new Set();
  // After one Accept or Dismiss the next suggestion comes into the same row: {pair, at, act, top}. When the list is
  // built again, the page scrolls by what that row moved (an Accept adds a row to the table above). The focus goes to
  // the same button. So a person can click or press Enter again and again.
  let anchor = null;

  function holdRow(li, act) {
    const button = li.querySelector(`[data-act="${act}"]`);
    anchor = { pair: li.closest('[data-pair]').dataset.pair, at: [...li.parentNode.children].indexOf(li), act, top: button.getBoundingClientRect().top };
  }

  function scroller(node) {
    for (let n = node.parentElement; n; n = n.parentElement) {
      const o = getComputedStyle(n).overflowY;
      if ((o === 'auto' || o === 'scroll') && n.scrollHeight > n.clientHeight) return n;
    }
    return document.scrollingElement;
  }

  // The button of the held row, or of the nearest row with a suggestion when the held one is empty.
  function heldButton(was) {
    const rows = [...(suggestList.querySelector(`[data-pair="${CSS.escape(was.pair)}"] ul`)?.children || [])];
    const order = [...rows.slice(was.at), ...rows.slice(0, was.at).reverse()];
    for (const row of order) {
      const button = row.querySelector(`[data-act="${was.act}"]`);
      if (button) return button;
    }
    return null;
  }

  function restoreRow() {
    const was = anchor;
    anchor = null;
    if (!was) return;
    const button = heldButton(was);
    if (!button) {
      if (!suggestBox.hidden) pickAll.focus({ preventScroll: true });
      return;
    }
    const moved = button.getBoundingClientRect().top - was.top;
    if (moved) scroller(button).scrollTop += moved;
    button.focus({ preventScroll: true });
  }

  function suggestRow(s) {
    const pick = el('input', 'bl-check__input');
    pick.type = 'checkbox';
    pick.checked = picked.has(s.key);
    pick.addEventListener('change', () => {
      if (pick.checked) picked.add(s.key);
      else picked.delete(s.key);
      showPicked();
    });
    const accept = btn('bl-btn--sm', 'Accept', async () => {
      const name = acceptName(s.name, tieLines());
      holdRow(li, 'accept');
      if (await save(acceptMany(tieLines(), [s]), `Added ${name}.`)) anchor = null;
    });
    accept.setAttribute('aria-label', `Accept ${s.name}`);
    accept.dataset.act = 'accept';
    const dismissButton = btn('bl-btn--sm', 'Dismiss', () => {
      holdRow(li, 'dismiss');
      dismiss([s.key]);
    });
    dismissButton.setAttribute('aria-label', `Dismiss ${s.name}`);
    dismissButton.dataset.act = 'dismiss';
    const li = el(
      'li',
      'sode__tielines-row',
      el('label', 'bl-check', pick, el('span', 'bl-check__label', el('strong', null, s.name))),
      el('span', 'bl-hint sode__hint', `${endText(s.from, 'dst')} feeds ${endText(s.to, 'src')}`),
      accept,
      dismissButton,
    );
    li.dataset.ends = s.key;
    return li;
  }

  // An empty row holds the place of a suggestion that went, with nothing to fill it, so the rows below do not move. It
  // has the parts of a row, so it is as tall, but it does not show and the keyboard does not go into it.
  const emptyRow = () =>
    el(
      'li',
      { class: 'sode__tielines-row sode__tsuggest-empty', 'aria-hidden': 'true', inert: '' },
      el('span', 'bl-check', el('span', 'bl-check__label', '-')),
      el('span', 'bl-hint sode__hint', '-'),
      el('span', 'bl-btn bl-btn--sm', '-'),
      el('span', 'bl-btn bl-btn--sm', '-'),
    );

  // A group of one link direction: the heading with Accept all and Dismiss all, the rows, and how many more there are.
  function suggestGroup(g) {
    const routerOf = (uid) => S.routers.find((x) => x.uid === uid) || { prefix: '?', title: '' };
    const from = routerOf(g.from);
    const to = routerOf(g.to);
    const pair = `${from.prefix} to ${to.prefix}`;
    const now = () => groups.find((x) => x.key === g.key) || g;
    const acceptAll = btn('bl-btn--sm', 'Accept all', () => {
      const list = now().all;
      if (list.length) save(acceptMany(tieLines(), list), `Added ${tieLinesText(list.length)}.`);
    });
    acceptAll.setAttribute('aria-label', `Accept all ${suggestionsText(g.total)} from ${pair}`);
    const dismissAll = btn('bl-btn--sm', 'Dismiss all', () => {
      const list = now().all;
      if (!list.length) return;
      dismiss(list.map((s) => s.key));
      say(`Dismissed ${suggestionsText(list.length)}.`);
    });
    dismissAll.setAttribute('aria-label', `Dismiss all ${suggestionsText(g.total)} from ${pair}`);
    acceptAll.disabled = dismissAll.disabled = !g.total;
    const head = el(
      'div',
      'sode__tsuggest-head',
      el('strong', null, `${pair}, ${suggestionsText(g.total)}`),
      el('span', 'bl-hint sode__hint', `${from.title || `Router ${from.prefix}`} to ${to.title || `Router ${to.prefix}`}`),
      el('span', 'sode__tsuggest-gap'),
      acceptAll,
      dismissAll,
    );
    const rows = g.shown.map((s) => (s ? suggestRow(s) : emptyRow()));
    const box = el('div', { role: 'group', 'aria-label': pair }, head, el('ul', 'sode__tielines', ...rows));
    // The line is always there, so the groups below do not move when the last hidden suggestion comes in.
    const moreText = g.more
      ? `${plural(g.more, 'more suggestion', 'more suggestions')}. Accept or dismiss a suggestion to show the next one.`
      : 'No more suggestions.';
    box.append(el('p', 'bl-hint sode__hint', moreText));
    box.dataset.pair = g.key;
    return box;
  }

  // Select all names how many it selects, also the suggestions that do not show. Accept selected and Dismiss selected
  // are on while one is checked.
  function showPicked() {
    const all = every();
    const n = all.filter((s) => picked.has(s.key)).length;
    pickAllLabel.textContent = `Select all ${all.length}`;
    pickAll.checked = n > 0 && n === all.length;
    pickAll.indeterminate = n > 0 && !pickAll.checked;
    acceptPicked.disabled = dismissPicked.disabled = !n;
  }

  pickAll.addEventListener('change', () => {
    for (const s of every()) {
      if (pickAll.checked) picked.add(s.key);
      else picked.delete(s.key);
    }
    for (const c of suggestList.querySelectorAll('[data-ends] .bl-check__input')) c.checked = pickAll.checked;
    showPicked();
  });

  const pickedSuggestions = () => every().filter((s) => picked.has(s.key));

  acceptPicked.addEventListener('click', async () => {
    const list = pickedSuggestions();
    if (!list.length) return;
    if (!(await save(acceptMany(tieLines(), list), `Added ${tieLinesText(list.length)}.`))) picked.clear();
    showPicked();
  });

  dismissPicked.addEventListener('click', () => {
    const list = pickedSuggestions();
    if (!list.length) return;
    picked.clear();
    dismiss(list.map((s) => s.key));
    say(`Dismissed ${suggestionsText(list.length)}.`);
  });

  // A names or hello event that changes no suggestion keeps the rows, and the focus on them.
  let shownSig = '';
  function show(found) {
    const sig = suggestSig(found, (s) => `${endText(s.from, 'dst')}|${endText(s.to, 'src')}`);
    groups = found;
    if (sig === shownSig) return;
    shownSig = sig;
    const keys = new Set(every().map((s) => s.key));
    for (const k of picked) if (!keys.has(k)) picked.delete(k);
    suggestBox.hidden = !found.length;
    suggestList.replaceChildren(...found.map(suggestGroup));
    showPicked();
    restoreRow();
  }

  return { show, shown: () => groups };
}
