// A picked source or destination, read again after the router sent new names. A pick is an item, and an item keeps the
// name that it had at the pick. The two layouts call this on names and hello.
import { routerData, routerKnown, routerOfItem } from './core.js';
import { showResult } from './banner.js';

// endNow gives the item of now for pick it of side k ('src' or 'dst'), or null when its router no longer has the number.
// A router that gave no list yet, or that is not in Sode, says nothing about the pick, so the pick stays.
export function endNow(k, it) {
  const uid = routerOfItem(it);
  if (!routerKnown(uid)) return it;
  const by = k === 'src' ? routerData(uid).srcBy : routerData(uid).dstBy;
  return by.get(it.n) || (by.size ? null : it);
}

// picksNow reads source src (or null) and destinations dsts again. gone: the labels of the picks that go.
export function picksNow(src, dsts) {
  const gone = [];
  const read = (k, it) => {
    const now = endNow(k, it);
    if (!now) gone.push(it.label);
    return now;
  };
  return { src: src && read('src', src), dsts: dsts.map((d) => read('dst', d)).filter(Boolean), gone };
}

export const sayGone = (gone) => gone.length && showResult('warn', 'Removed from the boxes', `Not on the router now: ${gone.join(', ')}.`);
