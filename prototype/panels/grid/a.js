// PROTOTYPE variant A: crosspoint field (dots on crosshairs) like a classic router grid, with a level
// column and Take on the right. Edit grid opens a drawer with ordered lists and an add-from-router search.
import { ROUTER_SRC, ROUTER_DST, LEVELS, PROTECTED, names, label } from './model.js'
import { esc, sig, pie, icon } from './chrome.js'

export function mount(root, g) {
  let tab = 'srcs'
  let q = ''
  let drag = null
  let focus = null // item highlighted in the drawer after a header click
  root.innerHTML = `<div class="ga"><div class="ga-main"></div><aside class="ga-side"></aside></div>
    <aside class="pb-drawer pb-drawer--right pb-drawer--wide ga-drawer"><div class="pb-drawer__body"></div></aside>`
  const main = root.querySelector('.ga-main')
  const side = root.querySelector('.ga-side')
  const drawer = root.querySelector('.ga-drawer')

  function field(st) {
    const cols = st.srcs.length
    let h = `<div class="ga-xp" style="--cols:${cols}"><div class="ga-corner">${st.edit ? 'Click a name to edit it' : 'Dest \\ Source'}</div>`
    st.srcs.forEach((s, i) => (h += `<button class="pb-btn ga-src ${st.edit && focus === 's' + s ? 'ga-focus' : ''}" data-s="${s}" data-i="${i}" ${st.edit ? 'draggable="true"' : ''}>${esc(ROUTER_SRC[s].name)}</button>`))
    if (st.edit) h += `<button class="pb-btn pb-btn--ghost ga-add" data-add="srcs" data-pb-tip="Add a source">${icon('plus')}</button>`
    st.dsts.forEach((d, r) => {
      const stg = st.staged.get(d)
      const flash = st.flash[d] && Date.now() - st.flash[d] < 1200
      h += `<button class="pb-btn ga-dst ${PROTECTED.has(d) ? 'pb-xpt--protected' : ''} ${st.edit && focus === 'd' + d ? 'ga-focus' : ''} ${flash ? 'ga-flash' : ''}" data-d="${d}" data-i="${r}" ${st.edit ? 'draggable="true"' : ''}>${esc(ROUTER_DST[d].name)}${stg ? '<small>staged</small>' : ''}</button>`
      st.srcs.forEach((s) => {
        const on = g.on(s, d)
        const pend = stg && stg.src === s
        h += `<div class="ga-pt" data-s="${s}" data-d="${d}">${on.length ? `<i class="ga-dot" style="background:${pie(on)}" title="${on.length === LEVELS.length ? 'All levels' : 'Levels ' + on.join(',')}"></i>` : ''}${pend ? `<i class="ga-ring" style="background:${pie(stg.levels)}"></i>` : ''}</div>`
      })
      if (st.edit) h += '<div></div>'
    })
    if (st.edit) h += `<button class="pb-btn pb-btn--ghost ga-add ga-add--row" data-add="dsts" data-pb-tip="Add a destination">${icon('plus')}</button>`
    return h + '</div>'
  }

  function levels(st) {
    let h = '<div class="ga-lv">'
    LEVELS.forEach((l) => (h += `<button class="pb-btn ga-lvb ${st.levels.has(l.n) ? 'pb-btn--selected' : ''}" data-l="${l.n}"><i style="background:${sig(l.n)}"></i>${l.name}</button>`))
    h += `<button class="pb-btn ga-lvb ${g.follow() ? 'pb-btn--selected' : ''}" data-l="follow">Follow (all)</button></div>`
    const armed = st.staged.size > 0
    h += `<div class="ga-acts"><button class="pb-btn pb-btn--lg pb-btn--commit pb-btn--block ${armed ? 'ga-armed' : ''}" id="ga-take" ${st.mode === 'instant' || !armed ? 'disabled' : ''}>${st.mode === 'instant' ? 'Instant' : 'Take'}${armed ? ` (${st.staged.size})` : ''}</button>
      <button class="pb-btn pb-btn--block" id="ga-clr">Clear</button></div>`
    return h
  }

  function editor(st) {
    const list = st[tab]
    const all = names(tab)
    const avail = all.filter((x) => !list.includes(x.n) && x.name.toLowerCase().includes(q.toLowerCase()))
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
      <div class="pb-input-group"><span class="pb-input-group__addon">${icon('search', 'pb-icon--sm')}</span><input class="pb-input" id="ga-q" placeholder="Filter ${all.length} router ${label(tab).toLowerCase()}" value="${esc(q)}"></div>
      <div class="ga-avail">${avail.map((x) => `<button class="pb-chip" data-addn="${x.n}">${icon('plus', 'pb-icon--sm')} ${esc(x.name)}</button>`).join('') || '<span class="pb-text-muted">All are in the grid.</span>'}</div>`
    return h
  }

  function render(st) {
    main.innerHTML = field(st)
    side.innerHTML = levels(st)
    drawer.classList.toggle('pb-drawer--open', st.edit)
    root.querySelector('.ga').classList.toggle('ga--edit', st.edit)
    if (st.edit) {
      const had = document.activeElement?.id === 'ga-q'
      drawer.firstElementChild.innerHTML = editor(st)
      if (had) { const i = drawer.querySelector('#ga-q'); i.focus(); i.setSelectionRange(q.length, q.length) }
    }
  }
  g.subscribe(render)

  main.addEventListener('click', (e) => {
    const pt = e.target.closest('.ga-pt')
    if (pt) return g.xpt(+pt.dataset.s, +pt.dataset.d)
    const add = e.target.closest('[data-add]')
    if (add) { tab = add.dataset.add; q = ''; return g.emit() }
    const h = e.target.closest('.ga-src,.ga-dst')
    if (h && g.st.edit) { tab = h.dataset.s != null ? 'srcs' : 'dsts'; focus = h.dataset.s != null ? 's' + h.dataset.s : 'd' + h.dataset.d; g.emit() }
  })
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
  side.addEventListener('click', (e) => {
    const l = e.target.closest('[data-l]')
    if (l) g.toggleLevel(l.dataset.l === 'follow' ? 'follow' : +l.dataset.l)
    if (e.target.closest('#ga-take')) g.take()
    if (e.target.closest('#ga-clr')) g.clear()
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
