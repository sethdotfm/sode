// Runs one panel: the page /panels/<id>, or embedded in the Live Editor with its own ui and call (no keepalive, no
// instance). The key is the user's session key, the link's key, or a Public panel's short-lived key (panelpublic.go).
import { el, emit, on, S, showNote, routerData } from './core.js';
import { askWhileStaged, selfReload } from './leaveguard.js';
import { tone } from './tones.js';
import { sessionFetch, jsonCall, startSession, signInAgain, onSessionKey, nameSessionKey } from './sessionkey.js';
import { pageUi } from './panelmount.js';
import { paintOffline, waitForSode } from './panelwait.js';
import { fixLink } from './docslink.js';
import { startKeepalive, announceKeyless } from './panelkeepalive.js';
import { withKey, guardFetch } from './sessionkeyrules.js';
import { fromPanel } from './panelwatchrules.js';
import { keyFromHash, openFailText, sessionNote, offlineOf } from './panelrules.js';
import { setupFromHash, pollFail, publicFetch, withoutKey } from './panelkeyrules.js';
import { exchangeSetup, storedKey, forgetKey, askPublic, askPublicAtOpen, keepLinkKey, followAssign, markBack } from './panelsetup.js';
import { backWaitMs } from './panelbackrules.js';
import { showStopped } from './panelstopped.js';
import { buttonsBody } from './panelbuttons.js';
import { gridBody } from './gridpanelrun.js';
import { isGridPanel } from './gridpaneledges.js';
import { panelIn, placesUsed } from './panelitems.js';
import { makePlaces, mergeTally, mergeProtected, mergeNames, wireRoutes, undoIn, undoResultsIn, presetsIn } from './routerids.js';
import { crossing, planOf as tiePlanOf, withTies, storedClash, bare } from './paneltierules.js';
import { lookOf } from './panellook.js';
import { holdTheme } from './device.js';
import { createArt } from './panelart.js';
import { createWake, enterFullscreen, featureNotes, wantsFullscreen } from './panelfeel.js';
import { watchPanel } from './panellive.js';
import { withEtag } from './etagfetch.js';
import { limitFetch, withLimits, takeLimitMs, NAMES_LIMIT_MS } from './fetchlimit.js';
import * as F from './paneltally.js';
import { instanceFrom } from './panellink.js';
import { instanceId } from './instanceid.js';
import { isPublic } from './panelsrules.js';
import { initChrome, refusedChrome } from './panelfull.js';
import { initName } from './panelname.js';

// The small reads are polled while the WebSocket carries the tally. The poll finds a revoked key or a lost Sode API,
// which the socket does not show.
const POLL_MS = 2000;
// A panel opens only after GET /routers answers (d.open).
const ROUTERS_UNKNOWN = 'Sode did not give its router list. The panel is not open. Sode tries again in 5 seconds.';
const ROUTERS_RETRY_MS = 5000;
// The header shows after this even if a read at open has no answer (panels.css data-opening).
const OPEN_LIMIT_MS = 5000;
const NAMES_MS = 30000;
// The names come on their own clock (tallyFeed). After a failed read the page waits this long.
const NAMES_RETRY_MS = 10000;
// The first draw waits this long for the names, then shows numbers.
const NAMES_WAIT_MS = 2000;
// A poll with no answer for this long: Sode possibly hangs, so no queued press goes (panelbuttons.js).
const LATE_MS = 2000;
// Frames that come close together (a Group or a Preset) are drawn as one.
const FRAME_MS = 30;
const ID_BYTES = 8;

// A random key per press: a retry of the same request replays its answer instead of a second take.
function takeKey() {
  const b = crypto.getRandomValues(new Uint8Array(ID_BYTES));
  return `panel-${Array.from(b, (x) => x.toString(16).padStart(2, '0')).join('')}`;
}

const endedCode = (code) => code === 'key_revoked' || code === 'key_expired';

// Returns { stop, show } at once; stop ends every timer, for an embedded run that goes away. show(patch) draws the
// panel with those fields changed (the editor's unsaved lists), and a patch with rev marks that saved copy as seen.
export function runPanel(seg, opts = {}) {
  // Before the panel is read, a show waits in early.
  const run = {
    stop: () => {},
    show: (patch) => (run.early = { ...run.early, ...patch }),
  };
  start(seg, opts, run);
  return run;
}

// The page's key and the calls made with it. d.ended: the key is gone or refused, or an embedded run was stopped;
// only a new link or start helps. While the page has no working key it is a Keyless instance: listed for an Assign,
// never sent anything else.
function makeDoor(seg, ui, embedded, given, run) {
  const d = { ended: false, id: seg, instance: '', key: null, keyIsPublic: false, stored: false, linked: false, keyless: null, backTimer: 0 };
  // The routers in the order of GET /routers, for item numbers (routerids.js). Read one time, before the panel.
  d.places = makePlaces();
  let placesRead = false;
  // lock.js drops the page lock's PIN pad for a Public panel, never for the editor's live test.
  d.tellLock = (on) => embedded || emit('publicPanel', { on });
  d.unannounce = () => {
    d.keyless?.stop();
    d.keyless = null;
  };
  // A public line: it is possible that the panel is Public again. After a random wait the page reloads and asks one
  // time at open, a marked ask. Refused, it is a keyless page again and waits for the next line.
  const comeBack = () => {
    d.backTimer ||= setTimeout(() => {
      markBack(seg);
      selfReload();
    }, backWaitMs());
  };
  const assigned = (msg) => {
    run.stop();
    followAssign(msg);
  };
  d.announce = (keyEnded) => {
    if (embedded || (d.keyless && d.keyless.keyEnded === keyEnded)) return;
    d.unannounce();
    d.keyless = { keyEnded, ...announceKeyless(seg, keyEnded, assigned, comeBack) };
  };
  d.assigned = assigned;
  // Every call names its panel and instance for the Communication Log; the editor's live test is no instance.
  // The page keeps the ID it opened with, also when a rename changes the address.
  let ownId = null;
  const tag = (init) => fromPanel(init, d.id, d.instance, embedded ? '' : (ownId ??= instanceId(instanceFrom(location.search))));
  const limited = limitFetch(fetch);
  const sendKeyed = (path, init, k) => limited(path, withKey(tag(init), k));
  const keyFetch = (k, pub) =>
    guardFetch(pub ? publicFetch(k, { ask: () => askPublic(seg), send: sendKeyed }) : (path, init) => sendKeyed(path, init, k), {
      final: (s) => s === 401,
    });
  let keyed = null;

  // Resolves the panel, or null when the page cannot open it (a note says why).
  d.open = async () => {
    let key = embedded ? null : keyFromHash(location.hash);
    const setup = embedded ? '' : setupFromHash(location.hash);
    if (!key && setup) {
      const got = await exchangeSetup(seg, setup);
      if (d.ended) return null;
      if (got.error) {
        d.announce(false);
        showNote(ui.note, got.error);
        return null;
      }
      key = got.key;
    }
    d.linked = !!key;
    // A key that sits in this browser's storage, so an ended one is forgotten there.
    d.stored = !key && !embedded;
    if (d.stored) key = storedKey(seg);
    // The page cannot read the mode without a key, so with none it asks whether the panel is Public before a session.
    if (!key && !embedded) {
      key = await askPublicAtOpen(seg);
      if (d.ended) return null;
      d.keyIsPublic = !!key;
      if (d.keyIsPublic) d.tellLock(true);
    }
    // Before the first read: a Session-mode page waits there for a sign-in. It is possible that the sign-in never comes.
    if (!key) d.announce(false);
    d.key = key;
    keyed = key && keyFetch(key, d.keyIsPublic);
    d.call = given || (key ? (path, init = {}) => keyed(path, init) : (path, init = {}) => sessionFetch(path, tag(init)));
    // Only the reads that carry an ETag are kept and sent with If-None-Match; a 304 gives the same body again. The
    // tally, protected and names replies are only read, so a 304 gives the same object too.
    d.callJSON = jsonCall(withLimits(withEtag(d.call, (p) => /^api\/v1\/(tally|protected|names)(\?|$)/.test(p))));

    if (!key && !embedded) {
      ui.signin.addEventListener('click', signInAgain);
      onSessionKey((k, step, err) => {
        if (step === 'ended') d.announce(true);
        const n = sessionNote(step, err);
        ui.signin.hidden = !n.retry;
        if (k) showNote(ui.note, d.feature || '');
        else if (n.text) showNote(ui.note, n.text);
      });
      nameSessionKey(`Panel ${seg}`);
      startSession();
    }

    const lost = pollFail().text;
    for (;;) {
      try {
        if (!placesRead) {
          const r = await d.callJSON('api/v1/routers').catch(() => null);
          if (r?.routers) [d.places, placesRead] = [makePlaces(r.routers), true];
        }
        const read = await d.callJSON(`api/v1/panels/${seg}`);
        if (d.ended) return null;
        // Without the router list, an item of another router would read and take as the first router's. The panel
        // read comes first, so a refused key still gets its own note.
        if (!placesRead) {
          showNote(ui.note, ROUTERS_UNKNOWN);
          await new Promise((ok) => setTimeout(ok, ROUTERS_RETRY_MS));
          if (d.ended) return null;
          continue;
        }
        if ([ROUTERS_UNKNOWN, lost].includes(ui.note.textContent)) showNote(ui.note, '');
        const panel = panelIn(read, d.places);
        // Back to the editor came before the panel did: nothing after this is allowed to start a timer or a watch.
        // Kept only after it worked, so a mistyped or ended key never replaces a stored one.
        if (d.linked) d.stored = keepLinkKey(seg, d.key);
        if (panel.acts === 'api' && !d.key && !embedded) {
          showNote(ui.note, 'API panel: open its link with the key.');
          return null;
        }
        d.id = panel.id;
        return panel;
      } catch (e) {
        if (e.status === undefined) {
          showNote(ui.note, lost);
          await new Promise((ok) => setTimeout(ok, POLL_MS));
          if (d.ended) return null;
          continue;
        }
        // A 404 forgets too: a short name that moved to another panel must not keep sending the old panel's key.
        if ((e.status === 401 || e.status === 404) && d.stored && d.key) forgetKey(seg);
        // A stale key on a panel that is now Public: an old saved address still opens it.
        const pub = e.status === 401 && d.key && !d.keyIsPublic && !embedded ? await askPublicAtOpen(seg) : '';
        if (d.ended) return null;
        if (pub) {
          history.replaceState(null, '', `${location.pathname}${location.search}${withoutKey(location.hash)}`);
          // A Public key lives in memory only, never in this browser's storage.
          Object.assign(d, { key: pub, keyIsPublic: true, stored: false, linked: false });
          keyed = keyFetch(pub, true);
          d.tellLock(true);
          continue;
        }
        if (e.status === 401) d.announce(endedCode(e.code));
        showNote(ui.note, e.status === 403 && e.code === 'network_not_allowed' ? e.message : openFailText(e.status, !!d.key));
        if (ui.toPanels) {
          ui.toPanels.append(fixLink('fixPanel'));
          ui.toPanels.hidden = false;
        }
        return null;
      }
    }
  };
  return d;
}

// Title, header, font scale and theme come from the stored panel, so a live update runs it again. Auto is the device
// setting as it is now, which the theme key (themekey.js) changes. A stored theme marks the page, and the key then
// does nothing.
// A stored theme is held with device.js holdTheme, so the kit's prefs.js shows it and the viewer's Theme pref does not
// change (KIT-FEEDBACK.md).
function lookApplier(ui, embedded) {
  const root = document.documentElement;
  const chrome = embedded ? null : initChrome(ui);
  const setTheme = (t) => {
    // Embedded, the panel's tokens switch with color-scheme and the editor around it keeps its own theme.
    if (embedded) {
      ui.main.style.colorScheme = t === 'auto' ? '' : t;
      return;
    }
    root.toggleAttribute('data-sode-panel-theme', t !== 'auto');
    holdTheme(t === 'auto' ? '' : t);
  };
  return (p) => {
    const look = lookOf(p.settings || {});
    if (!embedded) {
      chrome.show(p, look.titleBar, isGridPanel(p));
      document.title = p.name;
      root.toggleAttribute('data-sode-landscape', look.landscape);
    }
    ui.title.textContent = p.name;
    for (const n of [ui.grid, ui.ends]) n?.style.setProperty('--panel-fs', look.scale);
    ui.status.parentElement.style.setProperty('--sode-line-scale', look.scale);
    setTheme(look.theme);
    return look;
  };
}

// The tally, protected list, names and router link, kept current by the poll and the WebSocket's frames (the feed
// rules are paneltally.js). onFail(e) handles a failed poll; it returns true when the page stops. The frames carry every
// router, and each router that the panel uses (used(), places) has its own feed. The poll reads a router's tally only
// when its feed asks (F.wantsRead), and the small reads of each router every time. The body gets one answer of each
// kind on item numbers.
function tallyFeed({ door, body, ui, rights, used, showOffline, onFail }) {
  // A take that Sode did not answer yet, or did not answer at all.
  const takeOut = () => {
    const p = body.pending();
    return !!(p.busy || p.lost);
  };
  const feeds = F.makeFeeds(S.wsState === 'up' && !!S.cfg, rights);
  let polling = false;
  let pollAt = 0;
  // A take's answer asks for a poll; one already in flight can carry the tally from before the take.
  let again = false;
  let ready = false;
  let prot = null;
  let link = null;
  let rowsTimer = 0;
  // The other routers' last answers: place -> { prot }.
  let more = new Map();
  let presets = {};
  // The names and the presets are the one large read, so they are not part of a poll. A slow link must not read as a
  // hang. namesDue: when to read them next. namesRetry: no read before this. newNames: the body has not seen the last.
  let namesDue = 0;
  let namesRetry = 0;
  let drawn = false;
  let namesRead = null;
  let newNames = false;
  let names = new Map(); // place -> GET /names
  const q = (place) => (door.places.many ? `?router=${encodeURIComponent(door.places.uid(place))}` : '');
  const others = () => (door.places.many ? used().filter((p) => p > 0) : []);
  const replyOf = (place, k) => (k === 'tally' ? feeds.of(place).shown : k === 'names' ? names.get(place) : more.get(place)?.[k]);
  const parts = (k) => others().flatMap((place) => (replyOf(place, k) ? [{ place, reply: replyOf(place, k) }] : []));
  // The place of the router with this UID, else -1. With one router, its UID can change (a setup restore), and the
  // reads name no router.
  const placeOfFrame = (uid) => {
    if (!door.places.many) return uid === routerData('').uid ? 0 : -1;
    return door.places.routers.findIndex((r) => r.uid === uid);
  };
  // The same answers give the same objects, so an unchanged poll skips the body's work (withEtag gives the same
  // objects on a 304).
  const memo = (fn) => {
    let was = [];
    let out = null;
    return (...args) => {
      const key = args.flatMap((a) => (Array.isArray(a) ? a.map((x) => x.reply) : [a]));
      if (key.length !== was.length || key.some((x, i) => x !== was[i])) [was, out] = [key, fn(...args)];
      return out;
    };
  };
  const tallyOf = memo(mergeTally);
  const protOf = memo(mergeProtected);
  const namesOf = memo((first, list) => mergeNames(first, list, door.places));
  // A router of the panel is up (GET /status routers). With one router, its link counts. No answer yet is up.
  const anyUp = (l) => {
    if (!l) return true;
    if (!door.places.many) return !!l.routers?.[0]?.routerUp;
    return used().some((p) => l.routers?.find((r) => r.uid === door.places.uid(p))?.routerUp);
  };
  // One answer for the body, with the names only when they are new.
  const shown = (first) => {
    const fresh = newNames;
    newNames = false;
    return {
      tally: tallyOf(feeds.of(0).shown, parts('tally')),
      prot: protOf(prot, parts('prot')),
      nm: fresh ? namesOf(names.get(0), parts('names')) : null,
      pr: fresh ? presets : null,
      link,
      first,
    };
  };
  async function askNames(all) {
    const limit = { limitMs: NAMES_LIMIT_MS };
    const [pr, ...list] = await Promise.all([
      // A key without the presets scope gets 403: its Preset cells then show as unavailable.
      door
        .callJSON('api/v1/presets', limit)
        .then((r) => presetsIn(r, door.places))
        .catch((e) => (e.status === undefined || e.status >= 500 ? presets : {})),
      ...all.map((place) => door.callJSON(`api/v1/names${q(place)}`, limit)),
    ]);
    // sessionFetch gives null for a read that a sign-out stopped.
    if (list.some((x) => !x)) throw new Error('no names');
    presets = pr;
    names = new Map(all.map((place, i) => [place, list[i]]));
    newNames = true;
  }
  // A failed read shows nothing: the poll's own reads say when Sode is gone or the key has ended.
  function readNames(all) {
    const now = Date.now();
    if (namesRead || (now < namesDue && (now < namesRetry || all.every((place) => names.has(place))))) return;
    namesDue = now + NAMES_MS;
    namesRead = askNames(all)
      .catch(() => (namesDue = namesRetry = Date.now() + NAMES_RETRY_MS))
      .finally(() => {
        namesRead = null;
        if (door.ended || !newNames || !ready) return;
        body.data(shown(false));
        body.render();
      });
  }
  async function poll() {
    if (door.ended) return;
    if (polling) {
      again = true;
      return;
    }
    polling = true;
    pollAt = Date.now();
    again = false;
    const rest = others();
    const all = [0, ...rest];
    feeds.keep(all);
    const now = Date.now();
    const reads = new Map(all.map((place) => [place, F.wantsRead(feeds.of(place), now)]));
    for (const [place, read] of reads) feeds.set(place, F.readStarts(feeds.of(place), read));
    const hellos = new Map(all.map((place) => [place, feeds.of(place).hellos]));
    const readTally = (place) => (reads.get(place) ? door.callJSON(`api/v1/tally${q(place)}`) : null);
    try {
      readNames(all);
      const [tally, p, l, read] = await Promise.all([
        readTally(0),
        door.callJSON(`api/v1/protected${q(0)}`),
        // A key without the status scope gets 403: the router link is then unknown, not down.
        door.callJSON('api/v1/status').catch((e) => {
          if (e.status === undefined || e.status >= 500) throw e;
          return null;
        }),
        Promise.all(rest.map((place) => Promise.all([readTally(place), door.callJSON(`api/v1/protected${q(place)}`)]))),
      ]);
      more = new Map(rest.map((place, i) => [place, { prot: read[i][1] }]));
      [prot, link] = [p, l];
      [tally, ...read.map((x) => x[0])].forEach((t, i) => {
        if (t) feeds.set(all[i], F.readCame(feeds.of(all[i]), t, hellos.get(all[i]), Date.now()));
      });
      const off = offlineOf({ failed: false, routerUp: anyUp(link), out: takeOut() });
      showOffline(off);
      if (!drawn && namesRead) await Promise.race([namesRead, new Promise((ok) => setTimeout(ok, NAMES_WAIT_MS))]);
      if (door.ended) return;
      if (!drawn && !newNames) body.noNames();
      drawn = true;
      body.data(shown(!ready && !off));
      ready = !off;
      showNote(ui.note, door.feature);
    } catch (e) {
      ready = false;
      if (!names.size) body.noNames();
      if (!onFail(e) && (e.status === undefined || e.status >= 500)) showOffline(offlineOf({ failed: true, routerUp: true, out: takeOut() }));
    }
    polling = false;
    feeds.each(F.readEnds);
    body.render();
    if (again) poll();
  }
  const putRows = () => {
    rowsTimer = 0;
    if (!feeds.draw() || door.ended) return;
    body.data(shown(false));
    body.render();
  };
  let router = routerData('').link;
  const offs = [
    on('tallyRows', (u, uid) => {
      if (door.ended) return;
      const act = feeds.frames(placeOfFrame(uid), u, [0, ...others()]);
      if (act === 'poll') poll();
      else if (act === 'queue') rowsTimer ||= setTimeout(putRows, FRAME_MS);
    }),
    // A hello after a (re)connect: frames from now on are whole only from a full read made after it.
    on('hello', () => {
      feeds.each(F.helloCame);
      poll();
    }),
    on('wsclose', () => feeds.each(F.socketClosed)),
    on('viaRows', () => {
      if (door.ended) return;
      feeds.each(F.viaCame);
      poll();
    }),
    on('protectedRows', () => poll()),
    on('names', () => {
      namesDue = 0;
      poll();
    }),
    on('conn', () => {
      if (routerData('').link === router) return;
      router = routerData('').link;
      if (feeds.of(0).live) poll();
    }),
  ];
  return {
    poll,
    ready: () => ready,
    // Whether the poll on its way has had no answer for LATE_MS.
    late: () => polling && Date.now() - pollAt > LATE_MS,
    rights: (r) => feeds.each((f) => F.rightsCame(f, r)),
    stop() {
      offs.forEach((off) => off());
      clearTimeout(rowsTimer);
    },
  };
}

// page is the Page an embedded run opens on (the editor's focused Page); a page of its own opens on the kept one.
async function start(seg, { ui = pageUi(), call: given, embedded = !!given, page = '' } = {}, run) {
  const door = makeDoor(seg, ui, embedded, given, run);
  const timers = [];
  let stopWatch = () => {};
  let art = null;
  let body = null; // panelbuttons.js or gridpanelrun.js, by the panel's type
  let feed = null;
  let wake = null;
  let keep = null;
  const unguard = embedded ? () => {} : askWhileStaged(() => !!body?.pending().staged);
  door.feature = ''; // the wake lock note, which a good poll keeps on screen.
  // Nothing calls Sode after this: no poll, update check or keepalive.
  const halt = () => {
    door.ended = true;
    timers.forEach(clearInterval);
    stopWatch();
    unguard();
    feed?.stop();
    body?.stop();
    keep?.stop();
  };
  run.stop = () => {
    halt();
    wake?.off();
    art?.revoke();
    door.unannounce();
    clearTimeout(door.backTimer);
  };

  // The header has its place when this runs (panels.css). A Grid panel's deck has it with the grid, which the first
  // poll draws.
  const opened = () => {
    clearTimeout(openLimit);
    ui.main.removeAttribute('data-opening');
  };
  const openLimit = setTimeout(opened, OPEN_LIMIT_MS);
  if (!embedded) await waitForSode(ui, () => door.ended);
  let panel = await door.open();
  if (!panel) {
    if (!embedded) refusedChrome(ui);
    return opened();
  }
  const { call, id } = door;
  const places = door.places;
  // The bodies work on item numbers (routerids.js). The Undo cell's answer comes in on them. A take goes out as router
  // references, and its results come back on the item numbers it was sent with.
  const callJSON = async (path, init) => {
    const r = await door.callJSON(path, init);
    return (init?.method || 'GET') === 'GET' && /^api\/v1\/panels\/[^/]+\/undo$/.test(path) && r ? { ...r, undo: undoIn(r.undo, places) } : r;
  };
  // A route across routers goes on the panel's Reserved tie lines (paneltierules.js). The plan is a POST /takes/plan.
  // The server sends nothing and writes no log row. It answers 409 tie_line_needed with the path, or refuses.
  // A Preset cell's route keeps the preset's tie lines: a plan through other tie lines refuses the take (storedClash).
  const tiePlan = async (routes) => {
    let plan = null;
    try {
      await callJSON('api/v1/takes/plan', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ routes: wireRoutes(bare(routes), places) }),
      });
    } catch (e) {
      plan = e.status === 409 && e.code === 'tie_line_needed' ? tiePlanOf(e.body) : null;
      if (!plan) throw e;
    }
    const clash = storedClash(routes, plan);
    if (clash) throw Object.assign(new Error(clash), { status: 409, code: 'conflict' });
    return plan;
  };
  // sent.plan is the plan that the confirm showed; without one (Instant mode, no confirm), the take asks it first.
  // An undo sends an id only, so its routes come apart (undoes), for the time limit and the item numbers of its results.
  const postTake = async (path, { plan, ...sent }, init, undoes) => {
    if (path !== 'api/v1/takes' || !Array.isArray(sent.routes)) {
      const r = await callJSON(path, { ...init, limitMs: takeLimitMs(undoes), body: JSON.stringify(sent) });
      return Array.isArray(r?.results) && undoes ? { ...r, results: undoResultsIn(r.results, undoes) } : r;
    }
    const ties = plan || (crossing(sent.routes) ? await tiePlan(sent.routes) : null);
    const routes = withTies(wireRoutes(bare(sent.routes), places), ties);
    const r = await callJSON(path, { ...init, limitMs: takeLimitMs(routes), body: JSON.stringify({ ...sent, routes }) });
    if (!Array.isArray(r?.results)) return r;
    return { ...r, results: r.results.map((x, i) => (sent.routes[i] ? { ...x, src: sent.routes[i].src, dst: sent.routes[i].dst } : x)) };
  };
  door.tellLock(isPublic(panel));
  art = createArt(call, id);
  const applyLook = lookApplier(ui, embedded);
  let look = applyLook(panel);
  if (!embedded) {
    if (look.wake) {
      wake = createWake(navigator, document);
      wake.on();
    }
    door.feature = featureNotes(look, navigator, window.isSecureContext).join(' ');
    showNote(ui.note, door.feature);
  }

  // The adapter a body gets from the run. A panel's type never changes, so a live update keeps its body.
  const ctx = {
    ui,
    art,
    // The editor's live test gives a Grid panel the page's header parts (panelmount.js liveUi), so the grid runs as
    // on its own page. The run stays embedded all the same: no key, no instance, no keepalive.
    embedded: embedded && !(isGridPanel(panel) && ui.name),
    page,
    id,
    call,
    callJSON,
    places: () => places,
    // Each confirm sends one POST with one Idempotency-Key.
    post: (path, sent, undoes) =>
      postTake(
        path,
        sent,
        {
          method: 'POST',
          headers: { 'Content-Type': 'application/json', 'Idempotency-Key': takeKey() },
          noWait: true,
        },
        undoes,
      ),
    // The plan of a take with a route across routers, for the confirm (affectedLines); null when it has none.
    tiePlan: (routes) => (crossing(routes) ? tiePlan(routes) : Promise.resolve(null)),
    poll: () => feed?.poll(),
    ended: () => door.ended,
    ready: () => !!feed?.ready(),
    late: () => !!feed?.late(),
    instance: () => door.instance,
    keyed: () => !!door.key,
    touched() {
      wake?.retry();
      if (wantsFullscreen(look) && !embedded) enterFullscreen(document, look.landscape);
    },
  };
  // A Grid panel's header keeps the room of the instance name (gridpanel.css) while the page has none yet.
  const asks = !embedded && panel.settings?.askInstanceName !== false;
  ui.main.toggleAttribute('data-sode-asks', asks);
  if (asks && isGridPanel(panel)) ui.name.hidden = false;
  body = (isGridPanel(panel) ? gridBody : buttonsBody)(ctx, panel);
  if (!isGridPanel(panel)) opened();

  feed = tallyFeed({
    door,
    body,
    ui,
    rights: panel.rights,
    used: () => placesUsed(panel, places),
    showOffline: (o) => paintOffline(ui, o),
    onFail(e) {
      const f = pollFail(e.status, e.code, e.status === undefined ? undefined : e.message || undefined, !!door.key && !door.keyIsPublic, door.keyIsPublic);
      showNote(ui.note, f.text);
      if (!f.stop) return false;
      // The page stops for good, so the note is the kit's error alert, not a hint. The note is a <p>, so the alert's
      // inner box is a span (a flex item, so it lays out as the kit's div does).
      ui.note.className = `${tone('error', 'alert')} sode-panel__note`;
      ui.note.setAttribute('role', 'alert');
      ui.note.replaceChildren(el('span', null, f.text));
      halt();
      door.tellLock(false);
      if (door.stored && f.forget) forgetKey(seg);
      // Only the keyless announcement, which carries no key.
      if (e.status === 401) door.announce(endedCode(e.code));
      if (e.status === 401 && door.keyIsPublic) showStopped(ui);
      return true;
    },
  });

  if (!embedded) {
    // The page runs with a key now and is an instance, so it is no longer listed as keyless.
    door.unannounce();
    const showName = initName(ui.name, (name) => keep.rename(name));
    const ask = panel.settings?.askInstanceName !== false;
    const named = (name, editable) => {
      const renamed = name !== door.instance;
      door.instance = name;
      if (ask) showName(name, editable);
      body.renamed(renamed);
    };
    keep = startKeepalive(call, id, ui.device, instanceFrom(location.search), named, door.assigned, ask);
  }
  // A newer saved copy. The watcher counts down and waits out staged routes first.
  const watch = watchPanel({
    ui,
    id,
    panel,
    // Every read carries the caller's Rights and the confirm settings, which a layout update waiting on staged
    // routes must not hold back.
    get: async (path) => {
      const p = panelIn(await callJSON(path), places);
      if (p) feed.rights(p.rights);
      if (p) body.read?.(p);
      return p;
    },
    state: () => body.pending(),
    apply(p) {
      panel = p;
      feed.rights(p.rights);
      door.tellLock(isPublic(p));
      look = applyLook(p);
      body.apply(p);
    },
  });
  stopWatch = watch;
  run.show = (patch) => {
    if (door.ended) return;
    panel = panelIn({ ...panel, ...patch }, places);
    body.apply(panel);
    if (patch.rev !== undefined) watch.seen(panel);
  };
  if (run.early) run.show(run.early);
  // Results and errors fade on their own clocks, so the body is redrawn every second.
  timers.push(
    setInterval(feed.poll, POLL_MS),
    setInterval(() => body.render(), 1000),
  );
  feed.poll().finally(opened);
}
