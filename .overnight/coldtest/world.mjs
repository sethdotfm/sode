// The invented world of the cold test. Commands: names | routes <sim port> | state <sim port> | seed <sim port> <sode port> <world>
import net from 'node:net';

const cams = Array.from({ length: 8 }, (_, i) => `CAM ${i + 1}`);
export const SOURCES = [
  'BLACK', 'BARS', ...cams, 'CAM 5 SLOMO', 'ROOF CAM', 'CRANE CAM', 'TUNNEL CAM', 'BEAUTY CAM', 'REPLAY A', 'REPLAY B',
  'GFX 1', 'GFX 1 KEY', 'GFX 2', 'GFX 2 KEY', 'CLOCK', 'SCORE BUG', 'LOGO', 'PROGRAM', 'PREVIEW', 'CLEAN FEED', 'BACKUP PGM',
  'STUDIO 1', 'STUDIO 2', 'REMOTE 1', 'REMOTE 2', 'REMOTE 3', 'LAPTOP 1', 'LAPTOP 2', 'PLAYER 1', 'PLAYER 2', 'PLAYER 3',
  'TEST 1', 'TEST 2',
];
const WINDOWS = ['BIG', 'TOP RIGHT', 'RIGHT 2', 'RIGHT 3', 'BOTTOM 1', 'BOTTOM 2', 'BOTTOM 3', 'BOTTOM 4'].map((w) => `MV 3 ${w}`);
// Destination, then its source at the start.
export const START = Object.entries({
  'PGM OUT': 'PROGRAM', 'PVW OUT': 'PREVIEW', 'TX 1': 'PROGRAM', 'TX 2': 'CLEAN FEED',
  'RECORD 1': 'PROGRAM', 'RECORD 2': 'CLEAN FEED', 'RECORD 3': 'CAM 1', 'RECORD 4': 'CAM 2',
  'REPLAY IN 1': 'CAM 1', 'REPLAY IN 2': 'CAM 2', 'REPLAY IN 3': 'CAM 5 SLOMO', 'REPLAY IN 4': 'CAM 4',
  'DIRECTOR MON 1': 'PROGRAM', 'DIRECTOR MON 2': 'PREVIEW', 'PRODUCER MON': 'PROGRAM', 'GFX MON': 'GFX 1',
  'SOUND MON': 'PROGRAM', 'STUDIO MON 1': 'PROGRAM', 'STUDIO MON 2': 'CLOCK',
  'MV 1 TOP LEFT': 'PROGRAM', 'MV 1 TOP RIGHT': 'PREVIEW', 'MV 1 LOW LEFT': 'CAM 1', 'MV 1 LOW RIGHT': 'CAM 2',
  'MV 3 BIG': 'PROGRAM', 'MV 3 TOP RIGHT': 'CLOCK', 'MV 3 RIGHT 2': 'REPLAY B', 'MV 3 RIGHT 3': 'GFX 1',
  'MV 3 BOTTOM 1': 'CAM 1', 'MV 3 BOTTOM 2': 'CAM 2', 'MV 3 BOTTOM 3': 'CAM 5', 'MV 3 BOTTOM 4': 'CAM 4',
  'LOBBY TV': 'PROGRAM', 'GREEN ROOM TV': 'PROGRAM', 'TRUCK TV': 'CLEAN FEED', 'REMOTE RET 1': 'PROGRAM',
  'REMOTE RET 2': 'PROGRAM', 'REMOTE RET 3': 'PROGRAM', 'WAVEFORM': 'CAM 3', 'TEST MON 1': 'BARS', 'TEST MON 2': 'BLACK',
});
export const LEVELS = 4;
export const USER = { name: 'Robin Vale', pin: process.env.COLD_PIN };

const src = (name) => index(SOURCES, name);
const dst = (name) => index(START.map(([d]) => d), name);
function index(list, name) {
  const i = list.indexOf(name);
  if (i < 0) throw new Error(`no name ${name}`);
  return i;
}
for (const list of [SOURCES, START.map(([d]) => d)]) {
  if (list.length !== 40 || new Set(list).size !== 40 || list.some((n) => n.length > 16)) throw new Error(`the world is wrong: ${list.length} names`);
}

// SW-P-08: DLE STX, data, count, checksum, DLE ETX, with each DLE in the body sent twice.
function frame(msg) {
  const body = [...msg, msg.length];
  body.push(-body.reduce((a, b) => a + b, 0) & 0xff);
  return Buffer.from([0x10, 2, ...body.flatMap((b) => (b === 0x10 ? [0x10, 0x10] : [b])), 0x10, 3]);
}
function* messages(buf) {
  for (let i = 0; i + 1 < buf.length; i++) {
    if (buf[i] !== 0x10 || buf[i + 1] !== 2) continue;
    const out = [];
    for (i += 2; i + 1 < buf.length; i++) {
      if (buf[i] !== 0x10) out.push(buf[i]);
      else if (buf[i + 1] === 0x10) out.push(buf[i++]);
      else {
        yield out.slice(0, -2);
        i++;
        break;
      }
    }
  }
}
// The sources of each destination on each level, as the router itself answers. Sends connects first, when there are any.
function router(port, connects = []) {
  return new Promise((ok, bad) => {
    const found = new Map();
    let buf = Buffer.alloc(0);
    const c = net.connect(port, '127.0.0.1', () => {
      const word = (n) => [n >> 8, n & 0xff];
      const all = connects.map(([l, d, s]) => frame([0x82, 0, l, ...word(d), ...word(s)]));
      for (let l = 0; l < LEVELS; l++) for (let d = 0; d < START.length; d++) all.push(frame([0x81, 0, l, ...word(d)]));
      c.write(Buffer.concat(all));
    });
    c.setTimeout(8000, () => c.destroy(new Error('the simulator does not answer')));
    c.on('error', bad);
    c.on('data', (b) => {
      buf = Buffer.concat([buf, b]);
      found.clear();
      for (const m of messages(buf)) if (m[0] === 0x83) found.set(`${m[2]}/${m[3] * 256 + m[4]}`, m[5] * 256 + m[6]);
      if (found.size < LEVELS * START.length) return;
      c.destroy();
      ok(START.map((_, d) => Array.from({ length: LEVELS }, (_, l) => found.get(`${l}/${d}`))));
    });
  });
}

async function state(port) {
  const now = await router(port);
  const name = (s) => SOURCES[s] ?? 'no source';
  const say = (levels) => (new Set(levels).size === 1 ? name(levels[0]) : `MIXED: ${levels.map(name).join(', ')}`);
  for (const w of WINDOWS) {
    const s = say(now[dst(w)]);
    const was = START[dst(w)][1];
    console.log(`  ${w.padEnd(16)} ${s.padEnd(14)}${s === was ? '' : ` CHANGED, was ${was}`}`);
  }
  const other = START.flatMap(([d, was], i) => (WINDOWS.includes(d) || say(now[i]) === was ? [] : [`  ${d}: ${say(now[i])} CHANGED, was ${was}`]));
  console.log(other.length ? other.join('\n') : '  No other destination changed.');
}

const S = (r, c, name) => ({ r, c, kind: 'source', n: src(name) });
const W = (r, c, name, more) => ({ r, c, kind: 'destination', n: dst(`MV 3 ${name}`), page: 'sources', ...more });
const H = (r, c, caption, more) => ({ r, c, kind: 'info', show: ['heading'], caption, ...more });
const TAKE = { r: 4, c: 5, cs: 2, kind: 'take' };
const PANEL = {
  name: 'MV 3 windows', slug: 'mv3', type: 'buttons', acts: 'public', share: { mode: 'everyone' }, rows: 4, cols: 6,
  settings: { mode: 'take', guard: 'none', multiview: true, askInstanceName: false, cellShape: '16:9' },
  pages: [
    { id: 'windows', name: 'MV 3', enabled: true, defaultArt: false, cells: [
      W(1, 1, 'BIG', { rs: 3, cs: 3 }), W(1, 4, 'TOP RIGHT'), W(2, 4, 'RIGHT 2'), W(3, 4, 'RIGHT 3'),
      W(4, 1, 'BOTTOM 1'), W(4, 2, 'BOTTOM 2'), W(4, 3, 'BOTTOM 3'), W(4, 4, 'BOTTOM 4'), TAKE,
    ] },
    { id: 'sources', name: 'Sources', enabled: true, defaultArt: false, cells: [
      H(1, 1, 'Cameras', { rs: 2 }), ...cams.map((n, i) => S(1 + Math.floor(i / 4), 2 + (i % 4), n)), { r: 1, c: 6, kind: 'backToMultiview' },
      H(3, 1, 'Replay'), S(3, 2, 'REPLAY A'), S(3, 3, 'REPLAY B'), H(3, 4, 'Graphics'), S(3, 5, 'GFX 1'), S(3, 6, 'CLOCK'),
      H(4, 1, 'Program'), S(4, 2, 'PROGRAM'), S(4, 3, 'PREVIEW'), S(4, 4, 'CLEAN FEED'), TAKE,
    ] },
  ],
};

// Finishes the real setup wizard over the socket, then makes the panel over the API with the user's own session key.
async function seed(simPort, sodePort, world) {
  const at = `127.0.0.1:${sodePort}`;
  const ws = new WebSocket(`ws://${at}/ws`);
  const seen = [];
  let wake = () => {};
  ws.onmessage = (e) => (seen.push(JSON.parse(e.data)), wake());
  const answer = async (t) => {
    const end = Date.now() + 15000;
    for (;;) {
      const m = seen.find((x) => x.t === t);
      if (m) {
        if (m.ok === false) throw new Error(`${t}: ${m.err}`);
        return m;
      }
      if (Date.now() > end) throw new Error(`Sode sent no ${t}, only ${[...new Set(seen.map((x) => x.t))]}`);
      await new Promise((r) => ((wake = r), setTimeout(r, 500)));
    }
  };
  await new Promise((ok, bad) => ((ws.onopen = ok), (ws.onerror = () => bad(new Error('no socket')))));
  ws.send(JSON.stringify({ t: 'hi' }));
  await answer('hello');
  ws.send(JSON.stringify({ t: 'setupFinish', id: 1, setup: {
    name: USER.name, pin: USER.pin, title: 'Main router', router: `127.0.0.1:${simPort}`, levels: LEVELS, levelNumbering: '1',
    numberOffset: 1, fireMode: 'sequential', group: 1, protectDevice: 1, preset: 'standard',
  } }));
  await answer('setupFinishResult');
  ws.send(JSON.stringify({ t: 'sessionKey', id: 2 }));
  const { key } = await answer('sessionKeyResult');
  const call = async (path, body) => {
    const r = await fetch(`http://${at}/api/v1${path}`, { method: body ? 'POST' : 'GET', body: body && JSON.stringify(body), headers: { Authorization: `Bearer ${key}`, 'Content-Type': 'application/json' } });
    if (!r.ok) throw new Error(`${path}: ${r.status} ${await r.text()}`);
    return r.json();
  };
  // The names and the routes must be there before a tester looks.
  for (let i = 0; ; i++) {
    const n = JSON.stringify(await call('/names'));
    if (START.every(([d]) => n.includes(`"${d}"`)) && SOURCES.every((s) => n.includes(`"${s}"`))) break;
    if (i > 60) throw new Error(`Sode did not read the names: ${n.slice(0, 300)}`);
    await new Promise((r) => setTimeout(r, 500));
  }
  if (world !== 'builder') await call('/panels', PANEL);
  ws.close();
}

const [cmd, ...args] = process.argv.slice(2);
if (cmd === 'names') console.log([...SOURCES.map((n, i) => `src ${i} ${n}`), ...START.map(([n], i) => `dst ${i} ${n}`)].join('\n'));
else if (cmd === 'routes') {
  const want = START.map(([, s]) => src(s));
  // One level more than Sode uses, as the simulator has.
  const now = await router(+args[0], want.flatMap((s, d) => Array.from({ length: LEVELS + 1 }, (_, l) => [l, d, s])));
  if (now.some((levels, d) => levels.some((s) => s !== want[d]))) throw new Error('the simulator did not take the start routes');
} else if (cmd === 'state') await state(+args[0]);
else if (cmd === 'seed') await seed(+args[0], +args[1], args[2]);
else throw new Error(`unknown command ${cmd}`);
process.exit(0);
