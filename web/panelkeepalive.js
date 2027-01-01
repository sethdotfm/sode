// An open panel page is an instance of the panel (docs/panels-design.md, Monitoring). A held stream tells Sode at once when the
// page closes; the keepalive is the fallback when a proxy or browser will not hold it.
import { readStr, writeStr } from './store.js';
import { selfReload } from './leaveguard.js';
import { KEEPALIVE_MS, deviceFrom, keepaliveBody, streamPath, retryMs, renameTo } from './panelwatchrules.js';
import { splitLines, assignOf, keylessPath, renameOf, renamedSearch } from './panelassignrules.js';
import { instanceFrom } from './panellink.js';
import { moveInstanceId } from './instanceid.js';
import { lineType } from './panelbackrules.js';

export const DEVICE_KEY = 'sode-panel-device';

// A keyless stream also hears public lines and stays open. A rename opens a new hold under the new name.
async function hold(open, gate, onAssign, onRename = () => {}, onPublic = () => {}) {
  for (let tries = 0; !gate.ctl.signal.aborted; tries++) {
    try {
      const r = await open(gate.ctl.signal);
      if (r.ok && r.body) {
        tries = 0;
        const rd = r.body.pipeThrough(new TextDecoderStream()).getReader();
        let rest = '';
        for (let got = await rd.read(); !got.done; got = await rd.read()) {
          const split = splitLines(rest, got.value);
          rest = split.rest;
          for (const line of split.lines) {
            const msg = assignOf(line);
            if (msg) return onAssign(msg);
            const t = lineType(line);
            // Same address, same stored key and name; a Public page asks for a new key at open.
            if (t === 'reload') return selfReload();
            if (t === 'public') {
              onPublic();
              continue;
            }
            const name = renameOf(line);
            if (name) return onRename(name);
          }
        }
      }
    } catch {}
    await new Promise((ok) => setTimeout(ok, retryMs(tries)));
  }
}

// A page left for another address can stay frozen in the back/forward cache with its hold open. Sode would then show
// a closed page as online. Leaving ends the hold; coming back reloads, as a reload line does.
function endOnLeave(stop) {
  window.addEventListener(
    'pagehide',
    () => {
      stop();
      window.addEventListener('pageshow', (e) => e.persisted && selfReload(), { once: true });
    },
    { once: true },
  );
}

// No key rides the keyless announcement. A rename from the panels page is kept in this browser and reopens it.
export function announceKeyless(seg, ended, onAssign, onPublic = () => {}) {
  const gate = { ctl: new AbortController() };
  let device = deviceFrom(instanceFrom(location.search)) || deviceFrom(readStr(DEVICE_KEY));
  const open = () =>
    hold(
      (signal) => fetch(keylessPath(seg, device, ended), { signal, cache: 'no-store' }),
      gate,
      (msg) => {
        gate.ctl.abort();
        onAssign(msg);
      },
      (name) => {
        device = keepName(name);
        open();
      },
      onPublic,
    );
  open();
  const stop = () => gate.ctl.abort();
  endOnLeave(stop);
  return { stop };
}

// A name from the panels page. A link's name lives in the address, so the address carries the new one for a reload;
// any other name is stored. Its #key= is left alone, since one still there is one the browser could not store.
function keepName(name) {
  const was = instanceFrom(location.search);
  if (was) {
    moveInstanceId(was, name);
    history.replaceState(null, '', `${location.pathname}${renamedSearch(location.search, name)}${location.hash}`);
  } else writeStr(DEVICE_KEY, name);
  return name;
}

// call(path, init): the page's keyed fetch. form: the name input and its Save button. preset: the link's ?instance= name,
// never stored, renamed only from the panels page. onName(device, editable) and onAssign(msg) hear changes. ask false
// (settings.askInstanceName): no form; the page beats with '' and Sode names it by address. Returns { rename(name), stop() }.
export function startKeepalive(call, id, form, preset = '', onName = () => {}, onAssign = () => {}, ask = true) {
  let device = deviceFrom(preset) || deviceFrom(readStr(DEVICE_KEY));
  let timer = 0;
  let gate = null;
  // noWait: a beat under the Lock has no key. It is dropped, or a night of them would go out together at the sign-in.
  const beat = () =>
    call(`api/v1/panels/${id}/instances`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: keepaliveBody(device),
      noWait: true,
    }).catch(() => {});
  let stopped = false;
  const run = () => {
    if (stopped) return;
    clearInterval(timer);
    gate?.ctl.abort();
    gate = { ctl: new AbortController() };
    hold(
      (signal) => call(streamPath(id, device), { signal }),
      gate,
      (msg) => {
        stop();
        onAssign(msg);
      },
      renamed,
    );
    beat();
    timer = setInterval(beat, KEEPALIVE_MS);
    onName(device, !preset);
  };
  const rename = (input) => {
    const next = preset ? '' : renameTo(device, input);
    if (!next) return false;
    device = next;
    writeStr(DEVICE_KEY, device);
    run();
    return true;
  };
  function renamed(name) {
    if (preset) preset = name;
    device = keepName(name);
    run();
  }
  // The page's key ended: no more beats or holds.
  const stop = () => {
    clearInterval(timer);
    gate?.ctl.abort();
    stopped = true;
  };
  const api = { rename, stop };
  endOnLeave(stop);
  if (device || !ask) {
    run();
    return api;
  }
  const input = form.querySelector('input');
  const saveBtn = form.querySelector('button');
  // Commit only while a typed name waits to be saved (llms.txt: commit = unsaved edits exist).
  input.addEventListener('input', () => saveBtn.classList.toggle('bl-btn--commit', !!deviceFrom(input.value)));
  const save = () => {
    device = deviceFrom(input.value);
    if (!device) return input.focus();
    writeStr(DEVICE_KEY, device);
    form.hidden = true;
    run();
  };
  form.hidden = false;
  saveBtn.addEventListener('click', save);
  input.addEventListener('keydown', (e) => {
    if (e.key === 'Enter') save();
  });
  return api;
}
