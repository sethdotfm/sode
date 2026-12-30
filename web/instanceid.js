// The random ID of an instance. Sode keeps it with each take, so Undo finds the takes of this page with no name and
// after a rename (internal/app/panelundo.go). It goes to the server only, in a header, and no page shows it: whoever
// reads it can undo the takes of this page.
import { readJSON, writeJSON } from './store.js';
import { deviceFrom } from './panelwatchrules.js';

// An object of IDs by the ?instance= name of the link, in lower case. '' is the page that uses the stored device name.
export const INSTANCE_ID_KEY = 'sode-panel-instance-id';

const keyOf = (name) => deviceFrom(name).toLowerCase();
const good = (id) => typeof id === 'string' && /^[0-9a-f]{32}$/.test(id);

// randomUUID needs HTTPS, and Sode often runs without it.
const make = () => Array.from(crypto.getRandomValues(new Uint8Array(16)), (b) => b.toString(16).padStart(2, '0')).join('');

// A Map, since a name can be "__proto__".
const read = () => new Map(Object.entries(readJSON(INSTANCE_ID_KEY) ?? {}).filter(([, id]) => good(id)));
const write = (ids) => writeJSON(INSTANCE_ID_KEY, Object.fromEntries(ids));

let unkept = '';

// link is the ?instance= name, or ''. With blocked storage a reload would lose the ID. So a page with a name in its link
// sends none, and Sode goes by the name. A page with no name has one until it closes.
export function instanceId(link) {
  const ids = read();
  const key = keyOf(link);
  if (ids.has(key)) return ids.get(key);
  const id = make();
  if (write(ids.set(key, id))) return id;
  return key ? '' : (unkept ||= id);
}

// The address got another ?instance= name (a rename or an Assign), and the instance stays the same one.
export function moveInstanceId(from, to) {
  const ids = read();
  const [was, now] = [keyOf(from), keyOf(to)];
  if (was === now || !ids.has(was)) return;
  ids.set(now, ids.get(was));
  ids.delete(was);
  write(ids);
}
