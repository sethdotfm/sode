// Whose change an Undo puts back, in words for its Confirm. '' when each one is the person's own. Pure (node-tested).
import { byText, actorUser } from './lockrules.js';

// entries: the History entries that the plan undoes. own: keys of this tab's takes (stepback.js ownTakes). me: the
// signed-in user. keyOf: entryKey.
export function whoseText(entries, { own, me, users, keyOf }) {
  // The person who reads this can be a Guest too, so Guest alone does not say that it was somebody else.
  const elsewhere = 'in another browser or tab';
  const nameOf = (x) => byText(x, users).replace(/^by Guest$/, `by Guest, ${elsewhere}`);
  // A named user comes before the tab's list: that list can hold takes of a person who was signed in before.
  const mine = (x) => {
    if (x.ext) return false;
    const user = actorUser(x.actor?.kind === 'user' ? x.actor.name : x.client, users);
    return user ? user === me : own.includes(keyOf(x));
  };
  const others = [...new Map(entries.map((x) => [x.id, x])).values()].filter((x) => !mine(x));
  if (!others.length) return '';
  const who = new Set(others.map((x) => (x.ext ? 'External' : nameOf(x) || `made ${elsewhere}`)));
  const all = others.length === new Set(entries.map((x) => x.id)).size;
  return `${all ? 'Not your change' : 'Not all are your changes'}: ${[...who].join(', ')}`;
}
