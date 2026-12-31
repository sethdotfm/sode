// The Presets dialog's Add routes from patch boxes and from History (docs/agents/presets.md). The dialog steps aside
// while the patch boxes or History stay live, and comes back when the session ends.

import { S, on, routerKnown } from './core.js';
import { canRedo } from './plans.js';
import { startPick, endPick } from './historypick.js';
import { presetAdd, routesIn } from './presetadd.js';
import { boxHost } from './presets.js';
import { itemsToAdd, itemsFromEntries } from './presetstore.js';
import { across } from './presetref.js';
import { chooseTies } from './presetrow.js';

// hooks: { label(), items(), add(items), hide(), show(), note(text, error) }.
export function presetAdders(h) {
  let added = 0;
  // A lock ends the pick first ('locking' below).
  let picking = false;
  const addedText = () => `Added ${added} ${added === 1 ? 'route' : 'routes'}. The preset has ${routesIn(h.items())}.`;

  // The one add of the session, for the boxes' Take and the Grid popup. Rows already there go, and a problem the new rows
  // would make at Save is refused now (itemsToAdd). text is the count of the routes so far, or why nothing was added.
  // A route across routers with no tie lines opens the picker first (docs/tielines-design.md, Presets, rule 1), one
  // route after the other. Each is added after its pick.
  function addToPreset(items) {
    const ask = items.filter((it) => across(it) && !it.ties?.length);
    const now = items.filter((it) => !ask.includes(it));
    const r = now.length ? addNow(now) : null;
    if (!ask.length) return r;
    if (r && !r.ok) return r;
    pickEach(ask);
    return { ok: true, rows: r?.rows || 0, text: 'Choose the tie lines of the route across routers.' };
  }
  function addNow(items) {
    const r = itemsToAdd(h.items(), items);
    const text = r.err || (r.items.length ? '' : 'Already in the preset.');
    if (text) return { ok: false, rows: 0, text };
    h.add(r.items);
    added += routesIn(r.items);
    return { ok: true, rows: r.items.length, text: addedText() };
  }
  function pickEach(list) {
    const [it, ...rest] = list;
    if (!it) return;
    chooseTies(it, {
      done: (ties) => {
        const r = addNow([{ ...it, ties }]);
        presetAdd.say(r.ok ? addedText() : r.text);
        pickEach(rest);
      },
      refused: (t) => presetAdd.say(t),
    });
  }

  function fromBoxes() {
    const host = boxHost();
    if (!host) return h.note('The patch boxes are not showing.', true);
    picking = true;
    added = 0;
    h.hide();
    presetAdd.start({
      label: h.label(),
      rows: h.items,
      add: addToPreset,
      onDone: () => {
        picking = false;
        if (!h.show()) return;
        if (added) h.note(addedText());
      },
    });
    host.focus();
  }

  function fromHistory() {
    if (!S.hist.length) return h.note('No takes made in Sode yet.', true);
    picking = true;
    h.hide();
    const back = () => {
      picking = false;
      return h.show();
    };
    startPick({
      label: h.label(),
      ok: (e) => canRedo(e) && routerKnown(e.origin?.router),
      onCancel: back,
      onAdd: (entries) => {
        back();
        const { items, left } = itemsFromEntries(entries);
        const out = left ? `${left} left out: a preset stores saved tie lines only.` : '';
        if (!items.length) return h.note(out, true);
        const r = itemsToAdd(h.items(), items);
        if (r.err) return h.note(r.err, true);
        if (!r.items.length) return h.note(['Already in the preset.', out].filter(Boolean).join(' '));
        h.add(r.items);
        const n = entries.length - left;
        h.note([`Added ${n} ${n === 1 ? 'entry' : 'entries'} from History.`, out].filter(Boolean).join(' '));
      },
    });
  }

  on('locking', () => {
    if (!picking) return;
    picking = false;
    endPick();
    presetAdd.end();
  });

  return { fromBoxes, fromHistory, picking: () => picking };
}
