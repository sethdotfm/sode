// A sign-out empties the composer of both layouts, so the next person does not take what the last one picked. The Lock
// keeps the session, and a step-in is only a visit, so both keep the picks. A sign-in by a Guest keeps them too.
import { on } from './core.js';
import { steppedIn } from './stepin.js';
import { clearComposers } from './presets.js';

let who = '';
on('access', (L) => {
  if (L.held || steppedIn()) return;
  if (who && L.user !== who) clearComposers();
  who = L.user;
});
