// PROTOTYPE variant A: crosspoint field (level pies on crosshairs) with square cells, a top bar of level
// chips, fuzzy finds and a big Take. Destination rows and source columns multi-select; a click then
// stages a 1:1 diagonal through the clicked box. Right-click jumps to the current source. Edit grid opens a drawer.
import { ROUTER_SRC, ROUTER_DST, LEVELS, PROTECTED, names, label } from './model.js'
import { esc, sig, pie, icon } from './chrome.js'
import { rank } from './fuzzy.js'

export function mount(root, g) {
  let tab = 'srcs'
  let q = ''
  let drag = null
  let focus = null // item highlighted in the drawer after a header click
  const sel = { srcs: new Set(), dsts: new Set() }
  const anchor = { srcs: null, dsts: null }
  let hit = null // { s?, d?, until } cell or header to pulse after a jump
  const cycle = {} // right-click on a source header steps through its destinations
  root.innerHTML = `<div class="ga">
      <div class="ga-top">
        <div class="ga-lvbox"><span class="pb-label">Levels <kbd>f</kbd></span><div class="ga-lv"></div><button class="pb-btn pb-btn--outline pb-btn--sm ga-all" id="ga-all"></button></div>
        ${['srcs', 'dsts'].map((k) => `<div class="ga-find" data-kind="${k}"><label class="pb-label" for="ga-f-${k}">${k === 'srcs' ? 'Source' : 'Destination'} <kbd>${k === 'srcs' ? 's' : 'd'}</kbd></label>
          <input class="pb-input" id="ga-f-${k}" autocomplete="off" spellcheck="false" placeholder="Find ${k === 'srcs' ? 'a source' : 'a destination'}"><div class="pb-menu ga-res" hidden></div></div>`).join('')}
        <div class="ga-selinfo"></div><span class="pb-toolbar__spacer"></span><div class="ga-acts"></div>
      </div>
      <div class="ga-main"></div></div>
    <aside class="pb-drawer pb-drawer--right pb-drawer--wide ga-drawer"><div class="pb-drawer__body"></div></aside>`
  const main = root.querySelector('.ga-main')
  const lv = root.querySelector('.ga-lv')
  const allBtn = root.querySelector('#ga-all')
  const acts = root.querySelector('.ga-acts')
  const selinfo = root.querySelector('.ga-selinfo')
  const drawer = root.querySelector('.ga-drawer')
  const live = (t) => Date.now() < (hit?.until || 0) && t

  function field(st) {
    const hs = live(hit?.s != null && hit.d == null) ? hit.s : null
    const hd = live(hit?.d != null && hit.s == null) ? hit.d : null
    let h = `<div class="ga-xp" style="--cols:${st.srcs.length}"><div class="ga-corner">${st.edit ? 'Click a name to edit it' : 'Right-click: jump to source'}</div>`
    st.srcs.forEach((s, i) => (h += `<button class="pb-btn ga-src ${sel.srcs.has(s) ? 'ga-sel' : ''} ${hs === s ? 'ga-hit' : ''} ${st.edit && focus === 's' + s ? 'ga-focus' : ''}" data-s="${s}" data-i="${i}" ${st.edit ? 'draggable="true"' : ''}>${esc(ROUTER_SRC[s].name)}</button>`))
    if (st.edit) h += `<button class="pb-btn pb-btn--ghost ga-add" data-add="srcs" data-pb-tip="Add a source">${icon('plus')}</button>`
    st.dsts.forEach((d, r) => {
      const stg = st.staged.get(d)
      const flash = st.flash[d] && Date.now() - st.flash[d] < 1200
      h += `<button class="pb-btn ga-dst ${sel.dsts.has(d) ? 'ga-sel' : ''} ${hd === d ? 'ga-hit' : ''} ${PROTECTED.has(d) ? 'pb-xpt--protected' : ''} ${st.edit && focus === 'd' + d ? 'ga-focus' : ''} ${flash ? 'ga-flash' : ''}" data-d="${d}" data-i="${r}" ${st.edit ? 'draggable="true"' : ''}>${esc(ROUTER_DST[d].name)}${PROTECTED.has(d) ? '<small>protected</small>' : stg ? '<small>staged</small>' : ''}</button>`
      st.srcs.forEach((s) => {
        const on = g.on(s, d)
        const pend = stg && stg.src === s
        const band = sel.dsts.has(d) || sel.srcs.has(s)
        const isHit = live(hit?.s === s && hit?.d === d)
        h += `<div class="ga-pt ${band ? 'ga-band' : ''} ${isHit ? 'ga-hit' : ''}" data-s="${s}" data-d="${d}">${on.length ? `<i class="ga-dot" style="background:${pie(on)}" title="${on.length === LEVELS.length ? 'All levels' : 'Levels ' + on.join(',')}"></i>` : ''}${pend ? `<i class="ga-ring" style="background:${pie(stg.levels)}"></i>` : ''}</div>`
      })
      if (st.edit) h += '<div></div>'
    })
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
    selinfo.innerHTML = nd || ns ? `<span class="pb-badge pb-badge--info">${[nd && `${nd} destination${nd > 1 ? 's' : ''}`, ns && `${ns} source${ns > 1 ? 's' : ''}`].filter(Boolean).join(', ')} picked</span><span class="pb-text-muted">${nd ? 'Click a box to patch 1:1 on a diagonal.' : 'Pick destination rows too.'} Esc clears.</span>` : '<span class="pb-text-muted">Click, Shift-click or Cmd-click names to pick rows and columns.</span>'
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
    main.innerHTML = field(st)
    top(st)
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
    const list = g.st[kind]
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

  // The diagonal goes through the clicked box: the clicked row gets the clicked source, and each other
  // picked row steps one source column per picked row away from it.
  function diagonal(s, d) {
    const st = g.st
    const D = st.dsts.filter((x) => sel.dsts.has(x))
    if (!sel.dsts.has(d)) return null // outside the picked rows a click is a plain single route
    let S = st.srcs.filter((x) => sel.srcs.has(x))
    if (!S.includes(s)) S = st.srcs
    const off = D.indexOf(d)
    const start = S.indexOf(s)
    return D.map((dd, k) => [S[start + k - off], dd]).filter(([x]) => x != null)
  }

  function ghost(pairs) {
    main.querySelectorAll('.ga-ghost').forEach((x) => x.classList.remove('ga-ghost'))
    pairs?.forEach(([s, d]) => main.querySelector(`.ga-pt[data-s="${s}"][data-d="${d}"]`)?.classList.add('ga-ghost'))
  }

  // Smooth scroll so a cell sits in the middle of the field, past the sticky headers.
  function jump({ s, d }) {
    const cell = main.querySelector(s != null ? `.ga-pt[data-s="${s}"]${d != null ? `[data-d="${d}"]` : ''}` : `.ga-pt[data-d="${d}"]`)
    if (!cell) return
    const hw = main.querySelector('.ga-corner').offsetWidth
    const hh = main.querySelector('.ga-corner').offsetHeight
    const to = { behavior: 'smooth' }
    if (s != null) to.left = cell.offsetLeft + cell.offsetWidth / 2 - (hw + main.clientWidth) / 2
    if (d != null) to.top = cell.offsetTop + cell.offsetHeight / 2 - (hh + main.clientHeight) / 2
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
    jump({ s, d })
  }

  main.addEventListener('click', (e) => {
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
    const ds = g.st.dsts.filter((d) => g.on(s, d).length)
    if (!ds.length) return g.err(`No destination on this grid has ${ROUTER_SRC[s].name}`)
    cycle[s] = ((cycle[s] ?? -1) + 1) % ds.length
    jump({ s, d: ds[cycle[s]] })
  })
  main.addEventListener('mouseover', (e) => { const pt = e.target.closest('.ga-pt'); ghost(pt && !g.st.edit ? diagonal(+pt.dataset.s, +pt.dataset.d) : null) })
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

  // Fuzzy finds over the panel's own lists. Enter jumps there and picks it; Shift+Enter adds to the pick.
  root.querySelectorAll('.ga-find').forEach((box) => {
    const kind = box.dataset.kind
    const input = box.querySelector('input')
    const res = box.querySelector('.ga-res')
    let hits = []
    let at = 0
    const show = () => {
      hits = input.value ? rank(input.value, g.st[kind], (n) => names(kind)[n].name).slice(0, 8) : []
      at = Math.min(at, Math.max(0, hits.length - 1))
      res.hidden = !input.value
      res.innerHTML = hits.map((n, i) => `<button class="pb-menu__item ${i === at ? 'pb-selected' : ''}" data-n="${n}">${esc(names(kind)[n].name)}</button>`).join('') || '<div class="pb-menu__hint">Not on this grid</div>'
    }
    const choose = (n, add) => {
      if (n == null) return
      if (!add) sel[kind].clear()
      sel[kind].add(n)
      anchor[kind] = g.st[kind].indexOf(n)
      input.value = ''
      res.hidden = true
      input.blur()
      jump(kind === 'srcs' ? { s: n } : { d: n })
    }
    input.addEventListener('input', () => { at = 0; show() })
    input.addEventListener('keydown', (e) => {
      if (e.key === 'ArrowDown' || e.key === 'ArrowUp') { e.preventDefault(); at = (at + (e.key === 'ArrowDown' ? 1 : -1) + hits.length) % Math.max(1, hits.length); show() }
      if (e.key === 'Enter') choose(hits[at], e.shiftKey)
      if (e.key === 'Escape') { input.value = ''; res.hidden = true; input.blur() }
      e.stopPropagation()
    })
    input.addEventListener('blur', () => setTimeout(() => (res.hidden = true), 150))
    res.addEventListener('mousedown', (e) => { const b = e.target.closest('[data-n]'); if (b) choose(+b.dataset.n, e.shiftKey) })
  })
  document.addEventListener('keydown', (e) => {
    if (e.target.closest('input,textarea,select') || e.metaKey || e.ctrlKey || g.st.edit) return
    if (e.key === 's' || e.key === 'd') { e.preventDefault(); root.querySelector(`#ga-f-${e.key === 's' ? 'srcs' : 'dsts'}`).focus() }
    if (e.key === 'f') allBtn.focus()
    if (e.key === 'Enter' && g.st.staged.size) g.take()
    if (e.key === 'Escape') { sel.srcs.clear(); sel.dsts.clear(); g.emit() }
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
