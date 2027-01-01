// Keeps each Panels icon on the page that the person can open (panelsHref).
import { S, on } from './core.js';
import { panelsHref } from './panelchromerules.js';

// The last access event (lock.js), for what starts after it.
let who = null;
export const whoNow = () => who;
const links = new Set();
const paint = () => links.forEach((a) => a.setAttribute('href', panelsHref({ user: who?.user, cfg: S.cfg })));
on('access', (a) => {
  who = a;
  paint();
});
on('hello', paint);

export function followPanels(a) {
  links.add(a);
  paint();
}
