// Whose change an Undo puts back, in words for its Confirm. '' when each one is the person's own. Pure (node-tested).
import { byText } from './lockrules.js';

// entries: the History entries that the plan undoes. own: keys of this tab's takes (stepback.js ownTakes). me: the
// signed-in user. keyOf: entryKey.
export function whoseText(entries, { own, me, users, keyOf }) {
  const nameOf = (x) => byText(x, users);
  const mine = (x) => !x.ext && (own.includes(keyOf(x)) || (!!me && (x.actor?.kind === 'user' ? x.actor.name : x.client) === me));
  const others = [...new Map(entries.map((x) => [x.id, x])).values()].filter((x) => !mine(x));
  if (!others.length) return '';
  const who = new Set(others.map((x) => (x.ext ? 'External' : nameOf(x) || 'made in another browser or tab')));
  const all = others.length === new Set(entries.map((x) => x.id)).size;
  return `${all ? 'Not your change' : 'Not all are your changes'}: ${[...who].join(', ')}`;
}
