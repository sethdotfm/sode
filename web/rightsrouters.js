// The routers of a Rights editor (draftOf in rightsrules.js), in the order of the hello. Each has its name, its
// numberOffset and its count of levels. Before the first hello it is one router with no UID.
import { S, el, routerData, showSlot } from './core.js';
import { routerName } from './routerlinkrules.js';
import { LATER_TEXTS, laterText } from './rightsrules.js';

const row = (rt) => ({ uid: rt.uid, prefix: rt.prefix, name: routerName(rt), off: rt.off, levels: rt.levels.length });

export const rightsRouters = () => (S.routers.length ? S.routers.map((r) => row(routerData(r.uid))) : [row(routerData(''))]);

// The line under the boxes of two or more routers: what a router added later gets. All the lines share one place, so the
// longest one keeps the room and a change of a list moves nothing. paint(draft) shows the line that applies.
export function laterHint() {
  const lines = LATER_TEXTS.map(([, , text]) => el('span', 'bl-hint', text));
  return {
    node: el('div', 'sode__later', ...lines),
    paint(d) {
      for (const l of lines) showSlot(l, l.textContent === laterText(d));
    },
  };
}
