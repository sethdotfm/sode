// PROTOTYPE variant A: crosspoint field (level pies on crosshairs) with square cells, a top bar of level
// chips, fuzzy finds and a big Take. Destination rows and source columns multi-select; a click then
// stages a 1:1 diagonal through the clicked box, either way. Filters sit on their own edge and narrow the
// grid; pinned rows and columns stay stuck at the edges. Enter opens the churning-letter confirm. Right-click jumps to the current source. Edit grid opens a drawer.
import { ROUTER_SRC, ROUTER_DST, LEVELS, PROTECTED, names, label } from './model.js'
import { esc, sig, pie, icon } from './chrome.js'
import { rank, fuzzy } from './fuzzy.js'

export function mount(root, g) {
  let tab = 'srcs'
  let q = ''
  let drag = null
  let focus = null // item highlighted in the drawer after a header click
  const sel = { srcs: new Set(), dsts: new Set() }
  const anchor = { srcs: null, dsts: null }
  let hit = null // { s?, d?, until } cell or header to pulse after a jump
  const cycle = {} // right-click on a source header steps through its destinations
  const fq = { srcs: '', dsts: '' }
  const pin = { srcs: new Set(), dsts: new Set() }
  // What the grid shows: pinned items first (always, filter or not), then the rest in panel order,
  // narrowed by the fuzzy filter.
  // PROTOTYPE switch: where the filters live. pair = both in the top bar, corner = both stacked in the
  // corner cell, one = a single box that filters whichever edge it matches (or the scope you pick).
  const FMODES = { pair: 'Pair in top bar', corner: 'Stacked in corner', one: 'One box' }
  const fmode = FMODES[new URLSearchParams(location.search).get('filters')] ? new URLSearchParams(location.search).get('filters') : 'corner'
  let one = { q: '', scope: 'both' }
  const hits = (kind, q) => g.st[kind].some((n) => !pin[kind].has(n) && fuzzy(q, names(kind)[n].name) >= 0)
  // One box on Both: an edge the text matches nothing on stays whole, so "mon" narrows rows and "cam" columns.
  const qOf = (kind) => (fmode !== 'one' ? fq[kind] : one.scope !== 'both' ? (one.scope === kind ? one.q : '') : hits(kind, one.q) ? one.q : '')
  const vis = (kind) => [...g.st[kind].filter((n) => pin[kind].has(n)), ...g.st[kind].filter((n) => !pin[kind].has(n) && fuzzy(qOf(kind), names(kind)[n].name) >= 0)]
  const pinned = (kind) => g.st[kind].filter((n) => pin[kind].has(n)).length
  let confirm = null // { key, ready } while the confirm is open
  let lastKey = ''
  function oneBox() {
    return `<div class="ga-find ga-find--one" data-kind="one"><input class="pb-input" id="ga-f-one" autocomplete="off" spellcheck="false" placeholder="Filter sources or destinations" aria-label="Filter"><kbd>s d</kbd><span class="ga-count pb-text-muted"></span></div>
      <div class="pb-btn-group ga-scope">${[['both', 'Both'], ['srcs', 'Sources'], ['dsts', 'Destinations']].map(([k, t]) => `<button class="pb-btn pb-btn--sm" data-scope="${k}">${t}</button>`).join('')}</div>`
  }
  function find(k) {
    return `<div class="ga-find" data-kind="${k}"><input class="pb-input" id="ga-f-${k}" autocomplete="off" spellcheck="false" placeholder="Filter ${k === 'srcs' ? 'sources' : 'destinations'}" aria-label="Filter ${k === 'srcs' ? 'sources' : 'destinations'}"><kbd>${k === 'srcs' ? 's' : 'd'}</kbd><span class="ga-count pb-text-muted"></span></div>`
  }
  root.innerHTML = `<div class="ga">
      <div class="ga-top">
        <div class="ga-lvbox"><span class="pb-label">Levels <kbd>f</kbd></span><div class="ga-lv"></div><button class="pb-btn pb-btn--outline pb-btn--sm ga-all" id="ga-all"></button></div>
        <div class="ga-findpair"></div>
        <div class="ga-selinfo"></div><span class="pb-toolbar__spacer"></span><div class="ga-acts"></div>
      </div>
      <div class="ga-srcbar"><span class="ga-side ga-side--src">Sources ${icon('arrow-right', 'pb-icon--sm')}</span><span class="pb-text-muted ga-hint">Top edge. Hover a name to pin it.</span>
        <span class="pb-toolbar__spacer"></span><span class="proto-pill">Filters: ${Object.entries(FMODES).map(([k, t]) => `<a href="?variant=A&filters=${k}" class="${k === fmode ? 'on' : ''}">${t}</a>`).join('')}</span></div>
      <div class="ga-main"></div></div>
    <div class="pb-modal-backdrop ga-scrim" hidden><div class="pb-modal pb-modal--sm" role="dialog" aria-modal="true" aria-labelledby="ga-cf-title" tabindex="-1">
      <div class="pb-modal__header pb-modal__header--error"><span class="pb-modal__title" id="ga-cf-title">Confirm take</span></div>
      <div class="pb-modal__body ga-cf"></div>
      <div class="pb-modal__footer"><button class="pb-btn pb-btn--outline" id="ga-cf-no">Cancel</button><button class="pb-btn pb-btn--danger" id="ga-cf-ok" disabled>Take</button></div></div></div>
    <aside class="pb-drawer pb-drawer--right pb-drawer--wide ga-drawer"><div class="pb-drawer__body"></div></aside>`
  const main = root.querySelector('.ga-main')
  const tmp = document.createElement('div')
  tmp.innerHTML = fmode === 'one' ? oneBox() : find('srcs') + find('dsts')
  const finds = [...tmp.children] // created once so focus and text survive re-renders of the corner
  root.querySelector('.ga').classList.add('ga--f-' + fmode)
  if (fmode !== 'corner') root.querySelector('.ga-findpair').append(...finds)
  const lv = root.querySelector('.ga-lv')
  const allBtn = root.querySelector('#ga-all')
  const acts = root.querySelector('.ga-acts')
  const selinfo = root.querySelector('.ga-selinfo')
  const drawer = root.querySelector('.ga-drawer')
  const live = (t) => Date.now() < (hit?.until || 0) && t

  // Pinned columns and rows are sticky at offsets past the headers; --ci / --ri count them from the edge.
  function field(st) {
    const hs = live(hit?.s != null && hit.d == null) ? hit.s : null
    const hd = live(hit?.d != null && hit.s == null) ? hit.d : null
    const vs = vis('srcs')
    const vd = vis('dsts')
    const ps = pinned('srcs')
    const pd = pinned('dsts')
    const colCls = (ci) => (ci < ps ? ` ga-pc${ci === ps - 1 ? ' ga-pc-last' : ''}` : '')
    const rowCls = (ri) => (ri < pd ? ` ga-pr${ri === pd - 1 ? ' ga-pr-last' : ''}` : '')
    const pinBtn = (kind, n) => (st.edit ? '' : `<button class="ga-pin ${pin[kind].has(n) ? 'on' : ''}" data-pin="${kind}" data-n="${n}" aria-label="${pin[kind].has(n) ? 'Unpin' : 'Pin'}" data-pb-tip="${pin[kind].has(n) ? 'Unpin' : 'Pin to the edge'}">${icon('pin', 'pb-icon--sm')}</button>`)
    let h = `<div class="ga-xp" style="--cols:${vs.length}"><div class="ga-corner"><span class="ga-side ga-side--dst">Destinations ${icon('arrow-down', 'pb-icon--sm')}</span></div>`
    vs.forEach((s, ci) => (h += `<div role="button" tabindex="0" class="pb-btn ga-src${colCls(ci)} ${sel.srcs.has(s) ? 'ga-sel' : ''} ${hs === s ? 'ga-hit' : ''} ${st.edit && focus === 's' + s ? 'ga-focus' : ''}" style="--ci:${ci}" data-s="${s}" data-i="${st.srcs.indexOf(s)}" ${st.edit ? 'draggable="true"' : ''}>${esc(ROUTER_SRC[s].name)}${pinBtn('srcs', s)}</div>`))
    if (st.edit) h += `<button class="pb-btn pb-btn--ghost ga-add" data-add="srcs" data-pb-tip="Add a source">${icon('plus')}</button>`
    vd.forEach((d, ri) => {
      const stg = st.staged.get(d)
      const flash = st.flash[d] && Date.now() - st.flash[d] < 1200
      h += `<div role="button" tabindex="0" class="pb-btn ga-dst${rowCls(ri)} ${sel.dsts.has(d) ? 'ga-sel' : ''} ${hd === d ? 'ga-hit' : ''} ${PROTECTED.has(d) ? 'pb-xpt--protected' : ''} ${st.edit && focus === 'd' + d ? 'ga-focus' : ''} ${flash ? 'ga-flash' : ''}" style="--ri:${ri}" data-d="${d}" data-i="${st.dsts.indexOf(d)}" ${st.edit ? 'draggable="true"' : ''}>${esc(ROUTER_DST[d].name)}${PROTECTED.has(d) ? '<small>protected</small>' : stg ? '<small>staged</small>' : ''}${pinBtn('dsts', d)}</div>`
      vs.forEach((s, ci) => {
        const on = g.on(s, d)
        const pend = stg && stg.src === s
        const band = (sel.dsts.has(d) ? ' ga-band-r' : '') + (sel.srcs.has(s) ? ' ga-band-c' : '')
        const isHit = live(hit?.s === s && hit?.d === d)
        h += `<div class="ga-pt${colCls(ci)}${rowCls(ri)} ${band} ${isHit ? 'ga-hit' : ''}" style="--ci:${ci};--ri:${ri}" data-s="${s}" data-d="${d}">${on.length ? `<i class="ga-dot" style="background:${pie(on)}" title="${on.length === LEVELS.length ? 'All levels' : 'Levels ' + on.join(',')}"></i>` : ''}${pend ? `<i class="ga-ring" style="background:${pie(stg.levels)}"></i>` : ''}</div>`
      })
      if (st.edit) h += '<div></div>'
    })
    if (!vs.length || !vd.length) h += `<div class="ga-none pb-text-muted">Nothing matches the filter.</div>`
    if (st.edit) h += `<button class="pb-btn pb-btn--ghost ga-add ga-add--row" data-add="dsts" data-pb-tip="Add a destination">${icon('plus')}</button>`
    return h + '</div>'
  }

  function top(st) {
    lv.innerHTML = LEVELS.map((l) => `<button class="ga-pick" aria-pressed="${st.levels.has(l.n)}" data-l="${l.n}" style="--c:${sig(l.n)}" data-pb-tip="${l.name}">${l.short}</button>`).join('')
    allBtn.innerHTML = `<span>Select</span><span>${g.follow() ? 'None' : 'All'}</span>`
    const armed = st.staged.size > 0
    acts.innerHTML = `<button class="pb-btn" id="ga-clr">Clear</button>
      <button class="pb-btn pb-btn--commit ga-take ${armed ? 'ga-armed' : ''}" id="ga-take" ${st.mode === 'instant' || !armed ? 'disabled' : ''}>${st.mode === 'instant' ? 'Instant' : 'Take'}${armed ? ` <span class="pb-num">${st.staged.size}</span>` : ''}</button>`
    const nd = sel.dsts.size
    const ns = sel.srcs.size
    selinfo.innerHTML = nd || ns ? `<span class="pb-badge pb-badge--info">${[nd && `${nd} destination${nd > 1 ? 's' : ''}`, ns && `${ns} source${ns > 1 ? 's' : ''}`].filter(Boolean).join(', ')} picked</span><span class="pb-text-muted">Click a box in a picked row or column to patch 1:1 on a diagonal. Esc clears picks, a second Esc clears pending.</span>` : '<span class="pb-text-muted">Click, Shift-click or Cmd-click names to pick rows and columns. Right-click jumps to the current source.</span>'
  }

  function editor(st) {
    const list = st[tab]
    const all = names(tab)
    const avail = rank(q, all.filter((x) => !list.includes(x.n)), (x) => x.name)
    let h = `<div class="pb-header pb-header--sm"><span class="pb-section__title">Edit grid</span><span class="pb-header__actions"><button class="pb-btn pb-btn--sm pb-btn--ok" id="ga-done">Done</button></span></div>
      <div class="pb-tabs" role="tablist">${['srcs', 'dsts'].map((k) => `<button class="pb-tab" role="tab" aria-selected="${k === tab}" data-tab="${k}">${label(k)} <span class="pb-num">${st[k].length}</span></button>`).join('')}</div>
      <p class="pb-hint">${tab === 'srcs' ? 'Left to right on the top edge.' : 'Top to bottom on the left edge.'} Drag to reorder.</p><ol class="ga-list">`
    list.forEach((n, i) => {
      h += `<li draggable="true" data-i="${i}" class="${focus === (tab === 'srcs' ? 's' : 'd') + n ? 'ga-focus' : ''}">${icon('grip-vertical', 'pb-icon--sm ga-grip')}<span class="pb-num pb-text-muted">${i + 1}</span><span class="pb-grow">${esc(all[n].name)}</span>
        <button class="pb-btn pb-btn--ghost pb-btn--icon pb-btn--sm" data-up="${i}" aria-label="Move up">${icon('chevron-up', 'pb-icon--sm')}</button>
        <button class="pb-btn pb-btn--ghost pb-btn--icon pb-btn--sm" data-dn="${i}" aria-label="Move down">${icon('chevron-down', 'pb-icon--sm')}</button>
        <button class="pb-btn pb-btn--ghost pb-btn--icon pb-btn--sm" data-rm="${n}" aria-label="Remove">${icon('x', 'pb-icon--sm')}</button></li>`
    })
    h += `</ol><div class="pb-section__title">Add from the router</div>
      <div class="pb-input-group"><span class="pb-input-group__addon">${icon('search', 'pb-icon--sm')}</span><input class="pb-input" id="ga-q" placeholder="Fuzzy find in ${all.length} router ${label(tab).toLowerCase()}" value="${esc(q)}"></div>
      <div class="ga-avail">${avail.map((x) => `<button class="pb-chip" data-addn="${x.n}">${icon('plus', 'pb-icon--sm')} ${esc(x.name)}</button>`).join('') || '<span class="pb-text-muted">Nothing matches.</span>'}</div>`
    return h
  }

  function render(st) {
    for (const k of ['srcs', 'dsts']) for (const n of sel[k]) if (!st[k].includes(n)) sel[k].delete(n)
    const act = document.activeElement
    const keep = finds.some((f) => f.contains(act)) && act.tagName === 'INPUT' ? act.selectionStart : false
    main.innerHTML = field(st)
    if (fmode === 'corner') main.querySelector('.ga-corner').prepend(...finds) // label sits under them, next to the destinations
    if (keep !== false) { act.focus(); act.setSelectionRange(keep, keep) }
    top(st)
    const cnt = (k) => (qOf(k) ? `${vis(k).length} of ${st[k].length}` : '')
    finds.forEach((b) => {
      const c = b.querySelector('.ga-count')
      if (c) c.textContent = b.dataset.kind === 'one' ? [qOf('srcs') && cnt('srcs') + ' src', qOf('dsts') && cnt('dsts') + ' dst'].filter(Boolean).join(' · ') : cnt(b.dataset.kind)
    })
    finds.forEach((b) => b.querySelectorAll('[data-scope]').forEach((x) => x.classList.toggle('pb-btn--selected', x.dataset.scope === one.scope)))
    drawer.classList.toggle('pb-drawer--open', st.edit)
    root.querySelector('.ga').classList.toggle('ga--edit', st.edit)
    if (st.edit) {
      const had = document.activeElement?.id === 'ga-q'
      drawer.firstElementChild.innerHTML = editor(st)
      if (had) { const i = drawer.querySelector('#ga-q'); i.focus(); i.setSelectionRange(q.length, q.length) }
    }
  }
  g.subscribe(render)

  // Picking rows and columns: click picks one (or clears it), Shift extends, Cmd or Ctrl toggles.
  function pickName(kind, n, e) {
    const list = vis(kind)
    const i = list.indexOf(n)
    const set = sel[kind]
    if (e.shiftKey && anchor[kind] != null) {
      if (!(e.metaKey || e.ctrlKey)) set.clear()
      const [a, b] = [anchor[kind], i].sort((x, y) => x - y)
      list.slice(a, b + 1).forEach((x) => set.add(x))
    } else if (e.metaKey || e.ctrlKey) {
      set.has(n) ? set.delete(n) : set.add(n)
      anchor[kind] = i
    } else {
      const only = set.size === 1 && set.has(n)
      set.clear()
      if (!only) set.add(n)
      anchor[kind] = i
    }
    g.emit()
  }

  // The diagonal goes through the clicked box and runs over the picked rows, the picked columns, or both:
  // each step moves one picked item along and one shown item (or picked item) across.
  function diagonal(s, d) {
    const inRow = sel.dsts.has(d)
    const inCol = sel.srcs.has(s)
    if (!inRow && !inCol) return null // outside the picks a click is a plain single route
    const D = inRow ? vis('dsts').filter((x) => sel.dsts.has(x)) : vis('dsts')
    const S = inCol ? vis('srcs').filter((x) => sel.srcs.has(x)) : vis('srcs')
    const di = D.indexOf(d)
    const si = S.indexOf(s)
    const lead = inRow ? D : S // the picked list sets how long the diagonal is
    const off = inRow ? di : si
    return lead.map((_, k) => [S[si + k - off], D[di + k - off]]).filter(([x, y]) => x != null && y != null)
  }

  // Hover shows what a click would do: each target box ringed (numbered when there are several), and
  // its source and destination names lit, so every pair reads from both edges.
  function ghost(pairs) {
    main.querySelectorAll('.ga-ghost, .ga-hl').forEach((x) => { x.classList.remove('ga-ghost', 'ga-hl'); delete x.dataset.n })
    pairs?.forEach(([s, d], k) => {
      const c = main.querySelector(`.ga-pt[data-s="${s}"][data-d="${d}"]`)
      if (!c) return
      c.classList.add('ga-ghost')
      if (pairs.length > 1) c.dataset.n = k + 1
      main.querySelector(`.ga-src[data-s="${s}"]`)?.classList.add('ga-hl')
      main.querySelector(`.ga-dst[data-d="${d}"]`)?.classList.add('ga-hl')
    })
  }

  // Smooth scroll so a cell sits in the middle of the field, past the sticky headers.
  function jump({ s, d }) {
    const cell = main.querySelector(s != null ? `.ga-pt[data-s="${s}"]${d != null ? `[data-d="${d}"]` : ''}` : `.ga-pt[data-d="${d}"]`)
    if (!cell) return
    const corner = main.querySelector('.ga-corner')
    const hw = corner.offsetWidth + pinned('srcs') * cell.offsetWidth
    const hh = corner.offsetHeight + pinned('dsts') * cell.offsetHeight
    const to = { behavior: 'smooth' }
    // Sticky cells report their stuck position, so measure from the column's or row's header order instead.
    const col = vis('srcs').indexOf(s)
    const row = vis('dsts').indexOf(d)
    if (s != null && !pin.srcs.has(s)) to.left = corner.offsetWidth + col * cell.offsetWidth + cell.offsetWidth / 2 - (hw + main.clientWidth) / 2
    if (d != null && !pin.dsts.has(d)) to.top = corner.offsetHeight + row * cell.offsetHeight + cell.offsetHeight / 2 - (hh + main.clientHeight) / 2
    main.scrollTo(to)
    hit = { s, d, until: Date.now() + 1400 }
    g.emit()
    setTimeout(() => g.emit(), 1450)
  }

  function mate(d) {
    const st = g.st
    const lvl = [...st.levels][0] || 1
    const s = st.tally[d][lvl]
    if (!st.srcs.includes(s)) return g.err(`${ROUTER_DST[d].name} has ${ROUTER_SRC[s].name}, which is not on this grid`)
    if (!vis('srcs').includes(s)) return g.err(`${ROUTER_DST[d].name} has ${ROUTER_SRC[s].name}, hidden by the source filter`)
    jump({ s, d })
  }

  main.addEventListener('click', (e) => {
    const pb = e.target.closest('[data-pin]')
    if (pb) {
      const set = pin[pb.dataset.pin]
      const n = +pb.dataset.n
      set.has(n) ? set.delete(n) : set.add(n)
      return g.emit()
    }
    const pt = e.target.closest('.ga-pt')
    if (pt) {
      const s = +pt.dataset.s
      const d = +pt.dataset.d
      const pairs = diagonal(s, d)
      return pairs ? g.stage(pairs) : g.xpt(s, d)
    }
    const add = e.target.closest('[data-add]')
    if (add) { tab = add.dataset.add; q = ''; return g.emit() }
    const h = e.target.closest('.ga-src,.ga-dst')
    if (!h) return
    const kind = h.dataset.s != null ? 'srcs' : 'dsts'
    const n = +(h.dataset.s ?? h.dataset.d)
    if (g.st.edit) { tab = kind; focus = (kind === 'srcs' ? 's' : 'd') + n; return g.emit() }
    pickName(kind, n, e)
  })
  main.addEventListener('contextmenu', (e) => {
    const t = e.target.closest('.ga-pt,.ga-dst,.ga-src')
    if (!t || g.st.edit) return
    e.preventDefault()
    if (t.dataset.d != null) return mate(+t.dataset.d)
    const s = +t.dataset.s
    const ds = vis('dsts').filter((d) => g.on(s, d).length)
    if (!ds.length) return g.err(`No destination ${fq.dsts ? 'shown' : 'on this grid'} has ${ROUTER_SRC[s].name}`)
    cycle[s] = ((cycle[s] ?? -1) + 1) % ds.length
    jump({ s, d: ds[cycle[s]] })
  })
  main.addEventListener('mouseover', (e) => { const pt = e.target.closest('.ga-pt'); ghost(pt && !g.st.edit ? diagonal(+pt.dataset.s, +pt.dataset.d) || [[+pt.dataset.s, +pt.dataset.d]] : null) })
  main.addEventListener('mouseleave', () => ghost(null))
  // Reorder by dragging headers straight on the grid, too.
  main.addEventListener('dragstart', (e) => { const h = e.target.closest('[data-i]'); drag = { kind: h.dataset.s != null ? 'srcs' : 'dsts', i: +h.dataset.i } })
  main.addEventListener('dragover', (e) => e.preventDefault())
  main.addEventListener('drop', (e) => {
    const h = e.target.closest('.ga-src,.ga-dst')
    if (!h || !drag) return
    const kind = h.dataset.s != null ? 'srcs' : 'dsts'
    if (kind === drag.kind) g.move(kind, drag.i, +h.dataset.i)
    drag = null
  })

  lv.addEventListener('click', (e) => { const b = e.target.closest('[data-l]'); if (b) g.toggleLevel(+b.dataset.l) })
  allBtn.onclick = () => g.toggleLevel('all')
  acts.addEventListener('click', (e) => {
    if (e.target.closest('#ga-take')) g.take()
    if (e.target.closest('#ga-clr')) { sel.srcs.clear(); sel.dsts.clear(); g.clear() }
  })

  // Filters narrow the grid as you type; Esc or Enter leaves the box, Esc also clears it.
  finds.filter((b) => b.classList.contains('ga-find')).forEach((box) => {
    const kind = box.dataset.kind
    const input = box.querySelector('input')
    const set = (v) => (kind === 'one' ? (one.q = v) : (fq[kind] = v))
    input.addEventListener('input', () => { set(input.value); main.scrollTo(kind === 'srcs' ? { left: 0 } : kind === 'dsts' ? { top: 0 } : { left: 0, top: 0 }); g.emit() })
    input.addEventListener('keydown', (e) => {
      if (e.key === 'Escape') { input.value = ''; set(''); g.emit() }
      if (e.key === 'Escape' || e.key === 'Enter') input.blur()
      e.stopPropagation()
    })
  })
  finds.forEach((b) => b.addEventListener('click', (e) => { const x = e.target.closest('[data-scope]'); if (x) { one.scope = x.dataset.scope; g.emit() } }))
  // Same confirm as Sode's main page: a letter that changes every time, locked for 500ms, Esc cancels.
  const scrim = root.querySelector('.ga-scrim')
  const KEYS = 'abcdefghjkmnpqrstuvwxyz'
  function openConfirm() {
    let key
    do key = KEYS[Math.floor(Math.random() * KEYS.length)]
    while (key === lastKey)
    lastKey = key
    confirm = { key, ready: false }
    const n = g.st.staged.size
    scrim.querySelector('.ga-cf').innerHTML = `<div class="pb-label">${n} route${n > 1 ? 's' : ''}</div><ul class="ga-cf-list">${[...g.st.staged].map(([d, x]) => `<li><b>${esc(ROUTER_SRC[x.src].name)}</b> ${icon('arrow-right', 'pb-icon--sm')} <b>${esc(ROUTER_DST[d].name)}</b> <span class="pb-text-muted">${x.levels.length === LEVELS.length ? 'all levels' : 'levels ' + x.levels.join(',')}</span></li>`).join('')}</ul>
      <div class="ga-prompt">Press <kbd class="ga-key ga-key--locked">${key.toUpperCase()}</kbd> to confirm, or Esc to cancel.</div>`
    const ok = scrim.querySelector('#ga-cf-ok')
    ok.textContent = `Take (${key.toUpperCase()})`
    ok.disabled = true
    scrim.hidden = false
    scrim.querySelector('.pb-modal').focus()
    const mine = confirm
    setTimeout(() => {
      if (confirm !== mine) return
      mine.ready = true
      ok.disabled = false
      scrim.querySelector('.ga-key').classList.remove('ga-key--locked')
    }, 500)
  }
  const closeConfirm = () => { confirm = null; scrim.hidden = true }
  const confirmTake = () => { if (confirm?.ready) { closeConfirm(); g.take() } }
  scrim.querySelector('#ga-cf-no').onclick = closeConfirm
  scrim.querySelector('#ga-cf-ok').onclick = confirmTake
  document.addEventListener('keydown', (e) => {
    if (!confirm) return
    e.preventDefault()
    e.stopImmediatePropagation()
    if (e.key === 'Escape') return closeConfirm()
    if (!e.repeat && !e.metaKey && !e.ctrlKey && !e.altKey && e.key.toLowerCase() === confirm.key) confirmTake()
  }, true)

  document.addEventListener('keydown', (e) => {
    if (e.target.closest?.('input,textarea,select') || e.metaKey || e.ctrlKey || g.st.edit) return
    if (e.key === 's' || e.key === 'd') {
      e.preventDefault()
      const kind = e.key === 's' ? 'srcs' : 'dsts'
      if (fmode === 'one') { one.scope = kind; g.emit() }
      root.querySelector(`#ga-f-${fmode === 'one' ? 'one' : kind}`).focus()
    }
    if (e.key === 'f') allBtn.focus()
    if (e.key === 'Enter' && g.st.staged.size && g.st.mode === 'take') openConfirm()
    // First Esc drops the picks; with nothing picked it drops the pending routes.
    if (e.key === 'Escape') {
      if (sel.srcs.size || sel.dsts.size) { sel.srcs.clear(); sel.dsts.clear(); g.emit() }
      else g.clear()
    }
  })

  drawer.addEventListener('click', (e) => {
    const t = e.target.closest('button')
    if (!t) return
    if (t.id === 'ga-done') return g.setEdit(false)
    if (t.dataset.tab) { tab = t.dataset.tab; q = ''; return g.emit() }
    if (t.dataset.up) return g.move(tab, +t.dataset.up, +t.dataset.up - 1)
    if (t.dataset.dn) return g.move(tab, +t.dataset.dn, +t.dataset.dn + 1)
    if (t.dataset.rm) return g.remove(tab, +t.dataset.rm)
    if (t.dataset.addn) return g.add(tab, +t.dataset.addn)
  })
  drawer.addEventListener('input', (e) => { if (e.target.id === 'ga-q') { q = e.target.value; g.emit() } })
  drawer.addEventListener('dragstart', (e) => (drag = { kind: tab, i: +e.target.closest('li').dataset.i }))
  drawer.addEventListener('dragover', (e) => e.preventDefault())
  drawer.addEventListener('drop', (e) => { const li = e.target.closest('li'); if (li && drag) g.move(tab, drag.i, +li.dataset.i); drag = null })
}
