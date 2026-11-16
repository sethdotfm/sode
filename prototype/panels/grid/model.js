// PROTOTYPE: stub router plus a Grid-mode panel, in memory only.
const pad = (n) => String(n).padStart(2, '0')
export const ROUTER_SRC = [
  ...[1, 2, 3, 4, 5, 6].map((n) => `CAM ${pad(n)}`), 'UDX CAM1', 'UDX CAM2', 'UDX CAM3', 'UDX CAM4',
  ...'ABCDEF'.split('').map((c) => `CCU ${c}`), 'RED', 'BLUE', 'BARS', 'BLACK', 'PGM', 'PVW', 'CLEAN',
  ...[1, 2, 3, 4].map((n) => `GFX ${n}`), ...[1, 2, 3, 4].map((n) => `REPLAY ${n}`), ...[1, 2, 3].map((n) => `VT ${n}`),
  ...[1, 2].map((n) => `SAT ${n}`), ...[1, 2, 3, 4].map((n) => `TIE IN ${n}`), 'ZOOM 1', 'ZOOM 2', 'MV OUT',
  ...[1, 2, 3, 4, 5, 6, 7, 8].map((n) => `EVS ${n}`), ...[1, 2, 3, 4, 5, 6].map((n) => `KEY ${n}`), ...[1, 2, 3, 4, 5, 6].map((n) => `FS ${n}`),
].map((name, n) => ({ n, name }))
export const ROUTER_DST = [
  ...[1, 2, 3, 4].map((n) => `CLRBOXIN ${n}`), ...'ABCD'.split('').map((c) => `MON ${c}`), 'REC 1', 'REC 2', 'REC 3', 'AIR',
  ...[1, 2, 3, 4, 5, 6, 7, 8].map((n) => `MV ${n}`), 'STREAM 1', 'STREAM 2', ...[1, 2, 3, 4].map((n) => `TIE OUT ${n}`), 'ZOOM IN 1', 'ZOOM IN 2',
  ...[1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12].map((n) => `SWR IN ${n}`), ...[1, 2, 3, 4, 5, 6].map((n) => `EVS IN ${n}`), ...[1, 2, 3, 4].map((n) => `DSK ${n}`),
].map((name, n) => ({ n, name }))
// 17 levels as in the studios: level 1 is video, 2..17 are audio 1..16. tok picks the patchbay signal colour.
export const LEVELS = [{ n: 1, name: 'VID', short: 'V', tok: 'video' }, ...Array.from({ length: 16 }, (_, i) => ({ n: i + 2, name: `AUD ${i + 1}`, short: String(i + 1), tok: pad(i + 1) }))]
export const PROTECTED = new Set([11])

export function createGrid() {
  const L = LEVELS.map((l) => l.n)
  const st = {
    mode: 'take',
    edit: false,
    srcs: [0, 1, 2, 3, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, ...Array.from({ length: 40 }, (_, i) => i + 18)], // panel order, router numbers
    dsts: Array.from({ length: 46 }, (_, i) => i),
    levels: new Set(L), // levels a click routes; all = Follow
    tally: {}, // dst -> { level: src }
    staged: new Map(), // dst -> { src, levels[] }
    pins: { srcs: new Set(), dsts: new Set([0]) }, // panel setting: stuck at the edge while scrolling
    error: null,
    log: [],
    flash: {},
  }
  ROUTER_DST.forEach((d) => (st.tally[d.n] = Object.fromEntries(L.map((l) => [l, (d.n * 7 + 3) % ROUTER_SRC.length]))))
  ;[[0, 10], [1, 11], [2, 12], [3, 13]].forEach(([d, s]) => L.forEach((l) => (st.tally[d][l] = s)))
  ;[3, 4, 9, 10].forEach((l) => (st.tally[2][l] = 14)) // CLRBOXIN 3 has some audio broken away
  const subs = new Set()
  const emit = () => subs.forEach((f) => f(st))
  const err = (m) => {
    st.error = m
    emit()
    setTimeout(() => { if (st.error === m) { st.error = null; emit() } }, 2500)
  }
  const moveIn = (arr, from, to) => { const [x] = arr.splice(from, 1); arr.splice(to, 0, x) }
  const api = {
    st,
    subscribe(f) { subs.add(f); f(st) },
    emit,
    follow: () => st.levels.size === L.length,
    // Which levels of src are on dst now.
    on: (s, d) => L.filter((l) => st.tally[d][l] === s),
    xpt(s, d, only) {
      if (st.edit) return
      if (PROTECTED.has(d)) return err(`${ROUTER_DST[d].name} is protected`)
      if (!only && !st.levels.size) return err('Pick at least one level')
      const levels = only ? [only] : [...st.levels]
      const cur = st.staged.get(d)
      if (cur && cur.src === s && !only) st.staged.delete(d)
      else st.staged.set(d, { src: s, levels })
      if (st.mode === 'instant') return api.take()
      emit()
    },
    toggleLevel(n) {
      if (n === 'follow' || n === 'all') st.levels = new Set(api.follow() ? [] : L)
      else if (st.levels.has(n)) st.levels.delete(n)
      else st.levels.add(n)
      emit()
    },
    // Stage many routes in one go (diagonal patch); protected ones are skipped and reported.
    stage(pairs) {
      if (st.edit || !pairs.length) return
      if (!st.levels.size) return err('Pick at least one level')
      const skip = pairs.filter(([, d]) => PROTECTED.has(d))
      pairs.filter(([, d]) => !PROTECTED.has(d)).forEach(([s, d]) => st.staged.set(d, { src: s, levels: [...st.levels] }))
      if (st.mode === 'instant') api.take()
      if (skip.length) return err(`Skipped protected: ${skip.map(([, d]) => ROUTER_DST[d].name).join(', ')}`)
      emit()
    },
    err,
    take() {
      if (!st.staged.size) return
      const done = []
      for (const [d, { src, levels }] of st.staged) {
        levels.forEach((l) => (st.tally[d][l] = src))
        st.flash[d] = Date.now()
        done.push(`${ROUTER_SRC[src].name} > ${ROUTER_DST[d].name} [${levels.length === L.length ? 'all' : levels.join(',')}]`)
      }
      st.log.unshift(done.join(', '))
      st.staged.clear()
      emit()
      setTimeout(emit, 1300)
    },
    clear() { st.staged.clear(); emit() },
    setMode(m) { st.mode = m; st.staged.clear(); emit() },
    setEdit(on) { st.edit = on; st.staged.clear(); emit() },
    // Editing: kind is 'srcs' or 'dsts'; positions are panel order.
    add(kind, n, at = st[kind].length) { if (!st[kind].includes(n)) st[kind].splice(at, 0, n); emit() },
    remove(kind, n) { st[kind] = st[kind].filter((x) => x !== n); emit() },
    move(kind, from, to) { if (to < 0 || to >= st[kind].length) return; moveIn(st[kind], from, to); emit() },
    replace(kind, list) { st[kind] = [...list]; emit() },
    togglePin(kind, n) { const p = st.pins[kind]; p.has(n) ? p.delete(n) : p.add(n); emit() },
  }
  return api
}
export const names = (kind) => (kind === 'srcs' ? ROUTER_SRC : ROUTER_DST)
export const label = (kind) => (kind === 'srcs' ? 'Sources' : 'Destinations')
