// The one map from a topic in Sode to its place in the offline Docs (web/docs). Every link to the Docs names a
// topic from here (docs/agents/web-layout.md, The Docs). Pure. web/test/docstopics.test.mjs checks each target.
export const TOPICS = Object.freeze({
  front: 'index.html',
  // Work with routes
  take: 'take.html#one',
  confirm: 'take.html#confirm',
  gridPopup: 'take.html#grid',
  levels: 'levels.html#type',
  levelColors: 'levels.html#colors',
  presets: 'presets.html#make',
  presetsSend: 'presets.html#send',
  presetStrip: 'presets.html#take',
  protect: 'protect.html#set',
  freeProtect: 'protect.html#free',
  history: 'history.html#rows',
  historyFind: 'history.html#find',
  filters: 'history.html#filters',
  keys: 'keyboard.html#anywhere',
  keyboardMode: 'keyboard.html#mode',
  gridKeys: 'grid-panels.html#keys',
  // Panels
  usePanel: 'buttons-panels.html#use',
  panels: 'buttons-panels.html#make',
  editor: 'buttons-panels.html#cells',
  panelAccess: 'buttons-panels.html#access',
  multiview: 'buttons-panels.html#multiview',
  panelInstances: 'buttons-panels.html#wall',
  // People
  myUser: 'users.html#sign-in',
  users: 'users.html#add',
  roles: 'users.html#roles',
  locks: 'users.html#locks',
  profiles: 'users.html#profiles',
  // Settings and logs
  preferences: 'settings.html#preferences',
  lookAndFeel: 'settings.html#look-and-feel',
  results: 'settings.html#confirm',
  routers: 'routers.html#add',
  tieLines: 'routers.html#tie-lines',
  tiePicker: 'routers.html#across',
  server: 'settings.html#server',
  export: 'settings.html#export',
  import: 'settings.html#import',
  scheduledBackup: 'settings.html#restore',
  api: 'assistants.html#api',
  apiKeys: 'assistants.html#keys',
  log: 'logs.html#log',
  // The setup wizard
  setup: 'setup.html#wizard',
  setupRestore: 'setup.html#restore',
  setupCode: 'setup.html#code',
  setupShut: 'troubleshooting.html#settings-gone',
  setupAgain: 'setup.html#again',
  // Something is wrong
  fixServer: 'troubleshooting.html#server',
  fixRouter: 'troubleshooting.html#router',
  fixDegraded: 'troubleshooting.html#degraded',
  fixNotSent: 'troubleshooting.html#not-sent',
  fixFailed: 'troubleshooting.html#failed',
  fixProtect: 'troubleshooting.html#protect',
  fixRights: 'troubleshooting.html#rights',
  fixRole: 'troubleshooting.html#role',
  fixLocked: 'troubleshooting.html#locked',
  fixHistory: 'troubleshooting.html#history',
  fixNotSaved: 'troubleshooting.html#not-saved',
  fixPanelOffline: 'troubleshooting.html#panel-offline',
  fixPanel: 'troubleshooting.html#panel',
  fixPreset: 'troubleshooting.html#preset',
});

// The address of a topic, relative to Sode's root. The panel pages have <base href="../">, so it is right there too.
export function docsHref(topic) {
  if (!Object.hasOwn(TOPICS, topic)) throw new Error(`no Docs topic ${topic}`);
  return `docs/${TOPICS[topic]}`;
}

// The topic of a whole page (pageOf in palettecatalogue.js), for the page header and F1. A panel page has none: a wall
// panel must not leave its page.
export const PAGE_TOPICS = Object.freeze({ main: 'take', log: 'log', panels: 'panels', editor: 'editor', directory: 'usePanel' });

// Whether a page can offer the Docs. A kiosk never does. A panel page does only for a signed-in user: a person at a
// Public panel has no use for it (docs/panels-design.md, The Docs).
export const docsOffered = ({ page, kiosk, user }) => !kiosk && (page !== 'panel' || !!user);

// Words that people type for a section whose text does not hold them, by its address in the search data.
const MORE_WORDS = {
  'index.html': 'manual',
  'troubleshooting.html#pin': 'lost pin forgot pin forgotten pin reset pin',
  'troubleshooting.html#router': 'router offline no connection',
  'take.html#many': 'multiple destinations',
};

const wordsOf = (text) =>
  String(text || '')
    .toLowerCase()
    .split(/[^\p{L}\p{N}]+/u)
    .filter(Boolean);

// A typed word finds a word that starts with it. A plural finds the singular ("presets" and Preset).
const hit = (words, w) => words.some((x) => x.startsWith(w) || (w.length > 3 && w.endsWith('s') && x === w.slice(0, -1)));

// The Palette's Docs rows: up to n entries of the Docs' search data (web/docs/search.js) that hold every typed
// word, best first. strong: the heading, the page name or MORE_WORDS holds them, so Enter can pick it.
export function docsMatches(entries, query, n = 5) {
  const typed = wordsOf(query);
  if (!typed.length || typed.join('').length < 2) return [];
  const found = [];
  entries.forEach((e, i) => {
    const head = wordsOf(e.head || e.page);
    const name = [...head, ...wordsOf(e.page), ...wordsOf(MORE_WORDS[e.href])];
    const strong = typed.every((w) => hit(name, w));
    if (!strong && !typed.every((w) => hit(name, w) || hit((e.words ??= wordsOf(e.text)), w))) return;
    const inHead = typed.filter((w) => hit(head, w)).length;
    const whole = head.join(' ') === typed.join(' ');
    found.push({ e, strong, score: (strong ? 100 : 0) + (whole ? 50 : 0) + (inHead * 40) / typed.length - head.length, i });
  });
  return found
    .sort((a, b) => b.score - a.score || a.i - b.i)
    .slice(0, n)
    .map(({ e, strong }) => ({ href: `docs/${e.href}`, label: e.head || e.page, hint: e.head ? e.page : '', strong }));
}
