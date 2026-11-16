// PROTOTYPE variant C: each crosspoint is split into one stripe per level, so breakaways read at a glance.
// Click a stripe to route that level only, the cell's top band to route the chosen levels. Edit grid
// replaces the page with a two-list builder: router on the left, the panel's order on the right.
import { ROUTER_SRC, ROUTER_DST, LEVELS, PROTECTED, names, label } from './model.js'
import { esc, sig, icon } from './chrome.js'

export function mount(root, g) {
  let tab = 'srcs'
  const sel = { L: new Set(), R: new Set() }
  let q = ''
  let range = ''
  let drag = null
  root.innerHTML = '<div class="gc"></div>'
  const el = root.firstChild

  function matrix(st) {
    const armed = st.staged.size > 0
    let h = `<div class="gc-bar"><span class="pb-label">Top band routes</span>${LEVELS.map((l) => `<button class="pb-chip ${st.levels.has(l.n) ? 'pb-chip--selected' : ''}" data-l="${l.n}"><i class="gb-sw" style="background:${sig(l.n)}"></i>${l.name}</button>`).join('')}
      <span class="pb-text-muted">Stripes route one level.</span><span class="pb-toolbar__spacer"></span><button class="pb-btn" id="gc-clr">Clear</button>
      <button class="pb-btn pb-btn--commit ${armed ? 'ga-armed' : ''}" id="gc-take" ${st.mode === 'instant' || !armed ? 'disabled' : ''}>${st.mode === 'instant' ? 'Instant' : 'Take'}${armed ? ` ${st.staged.size}` : ''}</button></div>
      <div class="gc-scroll"><table class="gc-t"><thead><tr><th class="gc-corner"><div class="gc-key">${LEVELS.map((l) => `<i style="background:${sig(l.n)}" title="${l.name}"></i>`).join('')}</div></th>${st.srcs.map((s) => `<th class="gc-src"><span>${esc(ROUTER_SRC[s].name)}</span></th>`).join('')}</tr></thead><tbody>`
    st.dsts.forEach((d) => {
      const stg = st.staged.get(d)
      const flash = st.flash[d] && Date.now() - st.flash[d] < 1200
      h += `<tr><th class="gc-dst ${flash ? 'ga-flash' : ''}">${esc(ROUTER_DST[d].name)}${PROTECTED.has(d) ? ' <span class="pb-badge pb-badge--warn">Protected</span>' : ''}</th>`
      st.srcs.forEach((s) => {
        const pend = stg && stg.src === s ? stg.levels : []
        h += `<td class="gc-x"><div class="gc-in"><button class="gc-band ${pend.length ? 'gc-pend' : ''}" data-s="${s}" data-d="${d}" aria-label="${esc(ROUTER_SRC[s].name)} to ${esc(ROUTER_DST[d].name)}"></button><div class="gc-stripes">${LEVELS.map((l) => {
          const on = st.tally[d][l.n] === s
          const p = pend.includes(l.n)
          return `<button class="gc-st ${on ? 'on' : ''} ${p ? 'gc-pend' : ''}" style="--c:${sig(l.n)}" data-s="${s}" data-d="${d}" data-only="${l.n}" title="${l.name}"></button>`
        }).join('')}</div></div></td>`
      })
      h += '</tr>'
    })
    return h + '</tbody></table></div>'
  }

  function builder(st) {
    const all = names(tab)
    const inn = st[tab]
    const out = all.filter((x) => !inn.includes(x.n) && x.name.toLowerCase().includes(q.toLowerCase()))
    return `<div class="gc-ed"><div class="pb-header"><span class="pb-section__title">Edit grid</span>
      <div class="pb-tabs" role="tablist">${['srcs', 'dsts'].map((k) => `<button class="pb-tab" role="tab" aria-selected="${k === tab}" data-tab="${k}">${label(k)} (${k === 'srcs' ? 'top edge' : 'left edge'})</button>`).join('')}</div>
      <span class="pb-header__actions"><button class="pb-btn pb-btn--ok" id="gc-done">Done</button></span></div>
      <div class="gc-dual">
        <section class="pb-panel gc-pane"><div class="pb-section__title">Router ${label(tab).toLowerCase()} <span class="pb-num pb-text-muted">${out.length}</span></div>
          <input class="pb-input" id="gc-q" placeholder="Filter" value="${esc(q)}">
          <ul class="gc-ul" data-side="L">${out.map((x) => `<li class="${sel.L.has(x.n) ? 'pb-selected' : ''}" data-n="${x.n}"><span class="pb-num pb-text-muted">${x.n + 1}</span>${esc(x.name)}</li>`).join('')}</ul>
          <div class="pb-row"><input class="pb-input pb-w-sm" id="gc-range" placeholder="e.g. 1-6, 19" value="${esc(range)}"><button class="pb-btn pb-btn--sm" id="gc-addrange">Add numbers</button></div></section>
        <div class="gc-mid"><button class="pb-btn" id="gc-add" ${sel.L.size ? '' : 'disabled'}>Add ${icon('arrow-right', 'pb-icon--sm')}</button><button class="pb-btn" id="gc-rm" ${sel.R.size ? '' : 'disabled'}>${icon('arrow-left', 'pb-icon--sm')} Remove</button></div>
        <section class="pb-panel gc-pane"><div class="pb-section__title">In this grid, in order <span class="pb-num pb-text-muted">${inn.length}</span></div>
          <ul class="gc-ul" data-side="R">${inn.map((n, i) => `<li draggable="true" class="${sel.R.has(n) ? 'pb-selected' : ''}" data-n="${n}" data-i="${i}">${icon('grip-vertical', 'pb-icon--sm ga-grip')}<span class="pb-num pb-text-muted">${i + 1}</span>${esc(all[n].name)}</li>`).join('')}</ul>
          <div class="pb-row"><button class="pb-btn pb-btn--sm" data-mv="top" ${sel.R.size ? '' : 'disabled'}>${icon('chevrons-up', 'pb-icon--sm')} Top</button><button class="pb-btn pb-btn--sm" data-mv="-1" ${sel.R.size ? '' : 'disabled'}>${icon('chevron-up', 'pb-icon--sm')} Up</button><button class="pb-btn pb-btn--sm" data-mv="1" ${sel.R.size ? '' : 'disabled'}>${icon('chevron-down', 'pb-icon--sm')} Down</button><button class="pb-btn pb-btn--sm" data-mv="bottom" ${sel.R.size ? '' : 'disabled'}>${icon('chevrons-down', 'pb-icon--sm')} Bottom</button><button class="pb-btn pb-btn--sm" id="gc-sort">Sort by number</button></div></section>
      </div><p class="pb-hint">Click to pick, Shift or Cmd-click for more, double-click to move across. Changes show on the grid when you press Done.</p></div>`
  }

  function render(st) {
    const f = document.activeElement?.id
    el.innerHTML = st.edit ? builder(st) : matrix(st)
    if (f === 'gc-q' || f === 'gc-range') { const i = el.querySelector('#' + f); i.focus(); i.setSelectionRange(i.value.length, i.value.length) }
  }
  g.subscribe(render)

  const moveSel = (how) => {
    const list = [...g.st[tab]]
    const picked = list.filter((n) => sel.R.has(n))
    const rest = list.filter((n) => !sel.R.has(n))
    if (how === 'top') return g.replace(tab, [...picked, ...rest])
    if (how === 'bottom') return g.replace(tab, [...rest, ...picked])
    const d = +how
    const idx = (d < 0 ? list : [...list].reverse()).map((n) => n)
    for (let i = 1; i < idx.length; i++) if (sel.R.has(idx[i]) && !sel.R.has(idx[i - 1])) [idx[i - 1], idx[i]] = [idx[i], idx[i - 1]]
    g.replace(tab, d < 0 ? idx : idx.reverse())
  }
  const parse = (txt) => txt.split(',').flatMap((p) => { const [a, b] = p.trim().split('-').map(Number); return a ? Array.from({ length: (b || a) - a + 1 }, (_, i) => a + i - 1) : [] })

  el.addEventListener('click', (e) => {
    const t = e.target.closest('button,li')
    if (!t) return
    if (t.dataset.l) return g.toggleLevel(+t.dataset.l)
    if (t.dataset.only) return g.xpt(+t.dataset.s, +t.dataset.d, +t.dataset.only)
    if (t.classList.contains('gc-band')) return g.xpt(+t.dataset.s, +t.dataset.d)
    if (t.id === 'gc-take') return g.take()
    if (t.id === 'gc-clr') return g.clear()
    if (t.id === 'gc-done') return g.setEdit(false)
    if (t.dataset.tab) { tab = t.dataset.tab; sel.L.clear(); sel.R.clear(); q = ''; return g.emit() }
    if (t.tagName === 'LI') {
      const side = t.parentElement.dataset.side
      const n = +t.dataset.n
      if (!(e.shiftKey || e.metaKey || e.ctrlKey)) sel[side].clear()
      sel[side].has(n) && (e.metaKey || e.ctrlKey) ? sel[side].delete(n) : sel[side].add(n)
      return g.emit()
    }
    if (t.id === 'gc-add') { sel.L.forEach((n) => g.add(tab, n)); sel.L.clear(); return g.emit() }
    if (t.id === 'gc-rm') { g.replace(tab, g.st[tab].filter((n) => !sel.R.has(n))); sel.R.clear(); return g.emit() }
    if (t.dataset.mv) return moveSel(t.dataset.mv)
    if (t.id === 'gc-sort') return g.replace(tab, [...g.st[tab]].sort((a, b) => a - b))
    if (t.id === 'gc-addrange') { parse(range).filter((n) => names(tab)[n]).forEach((n) => g.add(tab, n)); range = ''; return g.emit() }
  })
  el.addEventListener('dblclick', (e) => {
    const li = e.target.closest('li')
    if (!li) return
    const n = +li.dataset.n
    li.parentElement.dataset.side === 'L' ? g.add(tab, n) : g.remove(tab, n)
    sel.L.clear(); sel.R.clear(); g.emit()
  })
  el.addEventListener('input', (e) => { if (e.target.id === 'gc-q') q = e.target.value; if (e.target.id === 'gc-range') range = e.target.value; if (e.target.id === 'gc-q') g.emit() })
  el.addEventListener('dragstart', (e) => (drag = +e.target.closest('li').dataset.i))
  el.addEventListener('dragover', (e) => e.preventDefault())
  el.addEventListener('drop', (e) => { const li = e.target.closest('li[data-i]'); if (li && drag != null) g.move(tab, drag, +li.dataset.i); drag = null })
}
