// Settings search: pure, no imports (Node-tested), own scorer because core.js `search` needs the DOM.
// RULE: a new settings section needs an entry in DICT under its data-section slug; settingsindex.test.mjs fails otherwise.
// Settings are keyed by their control's id (settingsindex.test.mjs checks each one is on the page).

const both = (k, terms) => ({ ['cfg-' + k]: terms, ['gcfg-' + k]: terms });

export const DICT = {
  // ---- sections
  'this-browser': [
    'this device',
    'this browser',
    'local',
    'personal',
    'preferences',
    'prefs',
    'appearance',
    'display',
    'device',
    'my settings',
    'theme',
    'dark',
    'light',
    'colour',
    'color',
    'clock',
    'time',
    '24h',
    'layout',
    'my default',
    'set as my default',
    'clear my default',
    'profile',
    'follow',
  ],
  'my-user': [
    'me',
    'account',
    'logged in',
    'login',
    'log in',
    'logout',
    'log out',
    'sign in',
    'sign out',
    'lock',
    'lock the screen',
    'profile',
    'my profile',
    'change pin',
    'import',
    'export',
  ],
  'everyone-defaults': ['global', 'everyone', 'default', 'defaults', 'all devices', 'all browsers', 'shared', 'shared settings', 'appearance', 'preferences'],
  'level-colors': ['level colours', 'colour', 'color', 'colors', 'palette', 'hex', 'swatch', 'level', 'levels', 'rgb'],
  'role-colors': ['role colours', 'colour', 'color', 'colors', 'hex', 'rgb', 'source', 'destination', 'preset', 'take', 'commit', 'amber', 'theme'],
  protects: ['protect', 'protects', 'protected', 'router lock', 'free', 'clear', 'hold', 'protect a destination'],
  confirm: ['confirm', 'confirm dialog', 'lockout', 'letter', 'enter', 'delay', 'safety', 'result', 'success', 'banner', 'dismiss'],
  routers: [
    'router',
    'routers',
    'router list',
    'ultrix',
    'add router',
    'remove router',
    'delete router',
    'prefix',
    'router title',
    'ip',
    'address',
    'host',
    'hostname',
    'port',
    'connection',
    'connect',
    'tcp',
    'swp08',
    'sw-p-08',
    'status',
    'level',
    'levels',
    'offset',
    'numbering',
    'matrix',
    'names',
    'router names',
    'reread',
    'poll',
    'refresh',
    'take',
    'takes',
    'multi destination',
    'salvo group',
    'device number',
  ],
  'tie-lines': ['tie line', 'tie lines', 'tie', 'ties', 'cable', 'link', 'between routers', 'stage', 'hop weight', 'cost', 'path'],
  panels: [
    'panel',
    'panels',
    'new panel',
    'authentication',
    'authentication mode',
    'sign in',
    'sode panels',
    'public',
    'public panel',
    'anyone with the link',
    'kiosk',
    'wall tablet',
  ],
  'scheduled-backup': ['backup', 'back up', 'restore', 'nightly', 'automatic', 'schedule', 'recovery', 'disaster', 'data directory', 'zip', 'download'],
  'run-setup-again': ['setup', 'set up', 'wizard', 'first run', 'start again', 'fresh install'],
  locks: [
    'password',
    'pin',
    'lock',
    'locked',
    'unlock',
    'security',
    'admin',
    'passcode',
    'protect',
    'tries',
    'wrong',
    'lockout',
    'timeout',
    'idle',
    'auto lock',
    'auto-lock',
    'permissions',
    'login',
  ],
  proxy: [
    'audit',
    'sode networking',
    'networking',
    'network',
    'proxy',
    'proxies',
    'trusted',
    'x-forwarded-for',
    'forwarded',
    'ip address',
    'client ip',
    'reverse proxy',
    'log',
    'logging',
    'who',
  ],
  history: ['history', 'recent', 'external', 'undo', 'clear', 'delete', 'erase', 'filter', 'filters', 'filter sets', 'set', 'search', 'hidden', 'hide'],
  users: [
    'user',
    'users',
    'people',
    'operators',
    'names',
    'pin',
    'password',
    'passwords',
    'lock',
    'lock screen',
    'auto lock',
    'auto-lock',
    'timeout',
    'idle',
    'inactivity',
    'logout',
    'access',
    'who',
    'accounts',
    'permissions',
  ],
  'export-import': [
    'export',
    'import',
    'backup',
    'restore',
    'file',
    'download',
    'upload',
    'share',
    'move',
    'copy',
    'transfer',
    'another site',
    'studio',
    'pins',
    'save',
    'load',
    'presets',
    'filter sets',
    'zip',
    'users',
    'panels',
    'artwork',
  ],
  'setup-again-open': ['setup', 'set up', 'wizard', 'run setup again', 'router', 'access preset'],
  'xi-open': ['export', 'import', 'backup', 'back up everything', 'restore', 'zip', 'file', 'download', 'include pins', 'transfer', 'copy to another site'],

  // ---- This browser / Defaults
  ...both('theme', ['dark', 'light', 'colour', 'color', 'mode', 'night', 'appearance', 'theme', 'dark mode', 'light mode']),
  ...both('scale', ['scale', 'size', 'zoom', 'bigger', 'smaller', 'text size', 'large text', 'big screen', '4k', 'percent']),
  ...both('density', ['density', 'dense', 'spacing', 'control size', 'touch', 'small', 'large', 'roomy']),
  ...both('layout', ['desktop', 'phone', 'mobile', 'tablet', 'touch', 'size', 'narrow', 'responsive']),
  ...both('clock', ['time', '24h', '24 hour', '12 hour', '12h', 'am pm', 'hours', 'format', 'clock', 'timestamp']),
  ...both('flip', ['order', 'swap', 'reverse', 'destination first', 'source first', 'dst', 'src', 'boxes', 'flip']),
  ...both('hide-history', ['hide history', 'show history', 'history', 'hide', 'centre', 'center', 'middle', 'less']),
  ...both('scrolltop', ['scroll', 'top', 'jump', 'focus', 'page', 'scroll to top']),
  ...both('search-filters', ['quick search', 'search', 'filter', 'filters', 'hidden', 'respect', 'history search']),
  ...both('set-stack', ['stack', 'stacked', 'filter sets', 'sets', 'and', 'or', 'combine', 'all', 'any', 'filter']),
  ...both('stack-gap', ['stack', 'stacked', 'rows', 'gap', 'merge', 'quick changes', 'seconds', 'history', 'off', 'time']),
  ...both('next-mode', ['next', 'increment', 'plus one', 'number', 'fuzzy', 'chip', 'ctrl shift s', 'following']),
  ...both('palette-char', ['palette', 'palette character', 'command', 'search everything', 'greater than', 'ctrl shift p', 'off']),

  // ---- My defaults (per-row buttons shown while signed in)
  ...Object.fromEntries(
    [
      'theme',
      'scale',
      'density',
      'layout',
      'clock',
      'flip',
      'hideHistory',
      'scrollTop',
      'searchFilters',
      'setStack',
      'stackGap',
      'nextMode',
      'paletteChar',
    ].flatMap((n) => [
      ['my-default-' + n, ['my default', 'save as my default', 'set as my default', 'profile', 'personal', 'follow me', 'account']],
      ['my-default-clear-' + n, ['my default', 'clear my default', 'remove', 'profile', 'personal', 'account']],
    ]),
  ),

  // ---- My user (shown while signed in)
  'account-profile': ['profile', 'my profile', 'my settings', 'user settings', 'presets', 'filters', 'filter sets', 'account', 'swap', 'broken', 'name moved'],
  'account-copy': ['copy', 'move', 'this browser', 'my user', 'presets', 'filter sets', 'account'],
  'account-transfer': ['export', 'import', 'backup', 'restore', 'share', 'transfer', 'my settings', 'presets', 'filter sets', 'account'],
  'apply-preset': ['access preset', 'preset', 'open access', 'standard access', 'secured access', 'secure', 'access level'],
  'lock-pages': ['lock', 'lock main screen', 'lock communication log', 'lock log', 'pin', 'users', 'protect', 'screen lock'],
  'cfg-auto-lock': ['auto lock', 'auto-lock', 'idle', 'inactivity', 'timeout', 'minutes', 'lock after', 'hand lock'],
  api: [
    'api',
    'keyless api',
    'keyless scopes',
    'guest api',
    'key caps',
    'rate limit',
    'take cap',
    'log api reads',
    'api reads',
    'assistant takes',
    'assistant',
    'ai',
    'mcp',
    'panel',
    'rest',
    'keys',
    'clients',
  ],
  'api-scopes': ['keyless scopes', 'guest scopes', 'keyless api', 'scopes', 'no key', 'api'],
  'users-manage': [
    'manage users',
    'add user',
    'remove user',
    'edit users',
    'users',
    'pin',
    'trusted',
    'never log out',
    'persistent',
    'sign out everywhere',
    'lock main screen',
    'lock log',
    'auto lock',
    'idle',
    'longest pin',
    'username',
    'shared pin',
    'api client',
    'api clients',
    'api key',
    'api keys',
    'rights',
    'edit user rights',
    'visibility',
    'hidden',
    'no auto-lock',
    'guest',
    'guest scopes',
    'scopes',
    'revoke key',
  ],
  account: ['account', 'logged in', 'login', 'logout', 'log out', 'sign out', 'signout', 'user', 'me', 'my', 'session', 'password', 'pin'],
  'account-keys': [
    'api',
    'api key',
    'api keys',
    'key',
    'keys',
    'my keys',
    'panel',
    'token',
    'qr',
    'qr code',
    'copy key',
    'revoke',
    'expiry',
    'account',
    'assistant',
    'assistant key',
    'ai',
    'mcp',
  ],
  'account-clients': ['api', 'api client', 'api clients', 'client', 'clients', 'my clients', 'app', 'key', 'keys', 'scopes', 'account'],
  'account-pin': ['pin', 'password', 'passcode', 'change', 'my pin', 'account', 'reset'],
  'lock-btn': ['lock', 'lock screen', 'keyboard', 'mashing', 'accidental', 'unlock', 'ctrl+l'],
  'account-login': ['log in', 'login', 'sign in', 'signin', 'user', 'pin', 'account', 'session', 'tab', 'name'],
  'account-stepin': ['step in', 'stepin', 'sign in', 'other user', 'another user', 'my pin', 'borrow', 'visit', 'account'],
  'account-stepout': ['step out', 'stepout', 'sign out', 'return', 'back', 'account'],
  'account-logout': ['logout', 'log out', 'sign out', 'signout', 'session', 'account', 'lock', 'leave', 'ctrl+shift+l'],

  // ---- Names
  'router-names-reread': ['refresh', 'reload', 'update', 're-read', 're read', 'reread', 'poll', 'names', 'now', 'fetch'],
  'cfg-rt-nameRereadSeconds': ['poll', 'interval', 'seconds', 'refresh', 're-read', 're read', 'how often', 'timer', 'off', 'names'],
  'cfg-rt-nameLength': ['length', 'characters', 'chars', 'width', 'short', 'long', '4', '8', '12', '16', 'truncate'],
  'cfg-rt-salvoGroup': ['salvo', 'router salvo', 'native', 'group', 'group number', 'crosspoint list', 'fire mode', 'ultrix', '127'],
  'cfg-rt-fireMode': ['fire mode', 'native', 'router salvo', 'preset', 'sequential', 'multi destination', 'multiple destinations', 'crosspoint list'],
  'cfg-rt-nameRequests': ['standard', 'extended', 'request', 'protocol', 'names', 'sw-p-08', 'swp08', '12 char'],

  // ---- Level colors
  'cfg-colors-reset': ['reset', 'default colours', 'default colors', 'restore'],

  // ---- Takes, Confirm and results
  'cfg-rt-defaultLevels': ['default levels', 'levels', 'all levels', 'which levels', 'preselect', 'v a', 'video audio'],
  'cfg-dismiss': ['banner', 'result', 'success', 'dismiss', 'close', 'auto', 'seconds', 'timeout', 'progress', 'notification'],
  'cfg-lockout': ['confirm', 'lockout', 'letter', 'delay', 'ms', 'milliseconds', 'confirm dialog', 'wait', 'safety', 'accidental'],
  'cfg-rt-tallyResyncSeconds': ['resync', 'reread', 'poll', 'routes', 'tally', 'interval', 'seconds', 'refresh', 'dump'],
  'cfg-enter': ['enter', 'return', 'confirm', 'keyboard', 'key', 'submit', 'confirm dialog'],

  // ---- Router
  'cfg-rt-address': ['router', 'ip', 'address', 'host', 'hostname', 'port', 'tcp', 'connect', 'ultrix', 'host:port'],
  'cfg-rt-title': ['router title', 'router name', 'name', 'label', 'title', 'call it'],
  'cfg-routershow': ['status', 'status bar', 'status label', 'show', 'header', 'display', 'address', 'name', 'connected'],
  'cfg-rt-prefix': ['prefix', 'letter', 'router letter', 'b.69'],
  'cfg-rt-protectDevice': ['protect', 'device number', 'device', 'panel id', 'protect off'],
  'router-add': ['add router', 'new router', 'second router', 'another router'],
  'routers-problems': ['problem', 'down', 'lost', 'error', 'not connected'],

  // ---- Matrix
  'cfg-rt-matrix': ['matrix', 'number', 'id', 'router matrix', 'index', 'zero'],
  'cfg-rt-levels': ['levels', 'count', 'number of levels', 'how many', 'level count', '17'],
  'cfg-rt-levelWireOffset': ['offset', 'wire', 'router level', 'level offset', 'shift', 'level', 'zero based', 'one based'],
  'cfg-rt-lvlnum': ['level numbering', 'level', 'numbering', 'number', 'v', 'va', 'video', 'zero', '0', '1', 'start'],
  'cfg-rt-numberOffset': ['number', 'numbers', 'offset', 'start at 0', 'start at 1', 'zero', 'one', 'sources', 'destinations', 'numbering', 'index'],

  // ---- Locks
  'cfg-pin-waits': ['wrong pin', 'tries', 'attempts', 'lock out', 'lockout', 'brute force', 'incorrect', 'guesses', 'delay', 'wait', 'backoff'],
  'cfg-guest-role': ['guest', 'signed out', 'nobody', 'anonymous', 'role', 'trusted', 'standard', 'visitor'],
  'new-user-defaults': ['new user', 'default', 'never sign out', 'persistent', 'auto-lock', 'idle', 'stay signed in'],

  // ---- Proxy
  'cfg-proxies': [
    'proxy',
    'proxies',
    'trusted',
    'network',
    'x-forwarded-for',
    'forwarded',
    'reverse proxy',
    'nginx',
    'ip',
    'client ip',
    'cidr',
    'tls',
    'https',
  ],
  'cfg-require-https': ['require https', 'https', 'tls', 'ssl', 'secure', 'hsts', 'x-forwarded-proto', 'insecure', 'refuse', 'proxy', 'reset https'],

  // ---- History
  'cfg-hidden': ['hidden', 'hide', 'destinations', 'dst', 'filter', 'global filter', 'panel', 'external', 'external follow', 'mv', 'multiviewer', 'recent'],
  'cfg-hidden-router': ['router', 'hidden', 'destinations', 'number terms', 'numbers', 'filter', 'routers'],
  'clear-history': ['clear', 'delete', 'erase', 'wipe', 'reset', 'undo', 'history', 'recent', 'remove all'],
  'open-log': ['log', 'communication log', 'audit', 'uptime', 'messages', 'sent', 'wire', 'router log', 'events', 'tx', 'ack', 'diagnostics', 'debug', 'graph'],
};

const words = (s) =>
  String(s)
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, ' ')
    .trim()
    .split(' ')
    .filter(Boolean);

function lev(a, b, max) {
  if (Math.abs(a.length - b.length) > max) return max + 1;
  let prev = Array.from({ length: b.length + 1 }, (_, i) => i);
  for (let i = 1; i <= a.length; i++) {
    const cur = [i];
    let low = i;
    for (let j = 1; j <= b.length; j++) {
      cur[j] = Math.min(prev[j] + 1, cur[j - 1] + 1, prev[j - 1] + (a[i - 1] === b[j - 1] ? 0 : 1));
      low = Math.min(low, cur[j]);
    }
    if (low > max) return max + 1;
    prev = cur;
  }
  return prev[b.length];
}

function wordScore(t, w) {
  if (t === w) return 100;
  if (w.startsWith(t)) return 80;
  if (t.length >= 3 && w.includes(t)) return 55;
  if (t.length < 4) return 0;
  const max = t.length >= 7 ? 2 : 1;
  if (lev(t, w, max) <= max) return 40;
  if (w.length > t.length && lev(t, w.slice(0, t.length), 1) <= 1) return 35; // typo in a prefix
  return 0;
}

// Names typed as one word: "tieline" for "Tie lines". For each run of two or more words of s, the run with no spaces.
// past is the length of its first word. t matches a run only when it goes past that word, else the word itself is the
// match. A typo needs two letters past it, so "timer" is not a typo of "time out".
function runs(s) {
  const ws = words(s);
  const out = [];
  for (let i = 0; i < ws.length; i++) {
    let run = ws[i];
    for (let j = i + 1; j < ws.length; j++) out.push({ run: (run += ws[j]), past: ws[i].length });
  }
  return out;
}

function runScore(t, { run, past }) {
  if (t.length <= past) return 0;
  if (t === run) return 100;
  if (run.startsWith(t)) return 80;
  return t.length >= past + 2 ? Math.min(40, wordScore(t, run)) : 0;
}

// list: { words, runs } of a label or of its dictionary terms.
const top = (t, list) =>
  Math.max(
    list.words.reduce((m, w) => Math.max(m, wordScore(t, w)), 0),
    list.runs.reduce((m, r) => Math.max(m, runScore(t, r)), 0),
  );
const terms = (list) => ({ words: list.flatMap(words), runs: list.flatMap(runs) });

// Where a hit is, for its line in the results: the topic, the router of a router's setting, then the section.
export function hitWhere(h) {
  const at = [h.topic, h.router].filter(Boolean);
  if (h.kind !== 'section') at.push(h.section);
  return at.join(' › ');
}

// sections: { id, title, topic?, router?, uid?, settingsOnly?, settings }. A topic's name finds its sections, weaker
// than a section's. A router's settings (router: its name, uid: its UID) come as a part of a section with settingsOnly,
// so the section itself is listed once.
export function buildIndex(sections, dict = DICT) {
  const out = [];
  for (const sec of sections) {
    const sw = terms([sec.title]);
    const pw = terms([sec.topic || '']);
    const mk = (kind, id, label) => ({
      kind,
      id,
      sectionId: sec.id,
      section: sec.title,
      topic: sec.topic,
      router: sec.router,
      uid: sec.uid,
      label,
      lw: terms([label]),
      tw: terms(dict[id] || []),
      sw,
      pw,
    });
    if (!sec.settingsOnly) out.push(mk('section', sec.id, sec.title));
    for (const s of sec.settings || []) out.push(mk('setting', s.id, s.label));
  }
  return out;
}

function scoreEntry(e, toks) {
  let sum = 0;
  for (const t of toks) {
    const s = Math.max(top(t, e.lw), top(t, e.tw) * 0.85, top(t, e.sw) * 0.4, top(t, e.pw) * 0.3);
    if (!s) return 0;
    sum += s;
  }
  return sum;
}

export function find(index, query, n = 8) {
  const toks = words(query);
  const hits = [];
  if (toks.length) {
    index.forEach((e, i) => {
      const s = scoreEntry(e, toks);
      if (s > 0) hits.push([s, i, e]);
    });
    hits.sort((a, b) => b[0] - a[0] || a[1] - b[1]);
  }
  const out = hits.slice(0, n).map((h) => h[2]);
  out.total = hits.length;
  return out;
}
