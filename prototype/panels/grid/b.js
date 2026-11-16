// PROTOTYPE variant B: every crosspoint is a full button cell. The routed cell fills green with its level
// chips; the destination header says what it has now. Levels sit in a strip above. Edit happens in place:
// headers grow a grip and a remove button, drag them to reorder, and "+" slots between headers insert.
import { ROUTER_SRC, ROUTER_DST, LEVELS, PROTECTED, names } from './model.js'
import { esc, sig, icon } from './chrome.js'

export function mount(root, g) {
  let drag = null
  let pick = null // { kind, at, q } while the add menu is open
  root.innerHTML = `<div class="gb"><div class="gb-top"></div><div class="gb-scroll"></div></div><div class="pb-menu gb-menu" hidden></div>`
  const top = root.querySelector('.gb-top')
  const sc = root.querySelector('.gb-scroll')
  const menu = root.querySelector('.gb-menu')
  const nm = (kind, n) => esc(names(kind)[n].name)
  const slot = (kind, at) => `<button class="gb-slot" data-slot="${kind}" data-at="${at}" data-pb-tip="Insert here">${icon('plus', 'pb-icon--sm')}</button>`

  function render(st) {
    const armed = st.staged.size > 0
    top.innerHTML = `<span class="pb-label">Levels</span>${LEVELS.map((l) => `<button class="pb-chip ${st.levels.has(l.n) ? 'pb-chip--selected' : ''}" data-l="${l.n}"><i class="gb-sw" style="background:${sig(l.n)}"></i>${l.name}</button>`).join('')}
      <button class="pb-chip ${g.follow() ? 'pb-chip--selected' : ''}" data-l="follow">Follow</button><span class="pb-toolbar__spacer"></span>
      <button class="pb-btn" id="gb-clr">Clear</button><button class="pb-btn pb-btn--commit ${armed ? 'ga-armed' : ''}" id="gb-take" ${st.mode === 'instant' || !armed ? 'disabled' : ''}>${st.mode === 'instant' ? 'Instant' : 'Take'}${armed ? ` ${st.staged.size}` : ''}</button>`
    let h = `<div class="gb-mx ${st.edit ? 'gb--edit' : ''}" style="--cols:${st.srcs.length}"><div class="gb-corner"></div>`
    st.srcs.forEach((s, i) => {
      h += `<div class="gb-hd gb-col" data-kind="srcs" data-i="${i}" ${st.edit ? 'draggable="true"' : ''}>${st.edit ? slot('srcs', i) + icon('grip-vertical', 'pb-icon--sm gb-grip') : ''}<span>${nm('srcs', s)}</span>${st.edit ? `<button class="pb-btn pb-btn--ghost pb-btn--icon pb-btn--sm" data-rm="srcs" data-n="${s}" aria-label="Remove">${icon('x', 'pb-icon--sm')}</button>` : ''}</div>`
    })
    if (st.edit) h += `<div class="gb-hd gb-col gb-end">${slot('srcs', st.srcs.length)}</div>`
    st.dsts.forEach((d, r) => {
      const now = st.tally[d]
      const v = ROUTER_SRC[now[1]].name
      const brk = LEVELS.some((l) => now[l.n] !== now[1])
      const flash = st.flash[d] && Date.now() - st.flash[d] < 1200
      h += `<div class="gb-hd gb-row ${PROTECTED.has(d) ? 'gb-prot' : ''} ${flash ? 'ga-flash' : ''}" data-kind="dsts" data-i="${r}" ${st.edit ? 'draggable="true"' : ''}>${st.edit ? slot('dsts', r) + icon('grip-vertical', 'pb-icon--sm gb-grip') : ''}<span class="gb-dn"><b>${nm('dsts', d)}</b><small>${PROTECTED.has(d) ? 'Protected' : esc(v) + (brk ? ' + breakaway' : '')}</small></span>${st.edit ? `<button class="pb-btn pb-btn--ghost pb-btn--icon pb-btn--sm" data-rm="dsts" data-n="${d}" aria-label="Remove">${icon('x', 'pb-icon--sm')}</button>` : ''}</div>`
      const stg = st.staged.get(d)
      st.srcs.forEach((s) => {
        const on = g.on(s, d)
        const pend = stg && stg.src === s
        const cls = pend ? 'gb-pend' : on.length === LEVELS.length ? 'gb-on' : on.length ? 'gb-part' : ''
        h += `<button class="gb-x ${cls}" data-s="${s}" data-d="${d}" ${st.edit ? 'disabled' : ''}>${on.length && on.length < LEVELS.length ? `<span class="gb-lvs">${on.map((l) => `<i style="background:${sig(l)}"></i>`).join('')}</span>` : ''}${pend ? '<small>staged</small>' : ''}</button>`
      })
      if (st.edit) h += '<div></div>'
    })
    if (st.edit) h += `<div class="gb-hd gb-row gb-end">${slot('dsts', st.dsts.length)}</div>`
    sc.innerHTML = h + '</div>'
    renderMenu(st)
  }

  function renderMenu(st) {
    menu.hidden = !pick || !st.edit
    if (menu.hidden) return
    const list = names(pick.kind).filter((x) => !st[pick.kind].includes(x.n) && x.name.toLowerCase().includes(pick.q.toLowerCase()))
    const had = document.activeElement?.id === 'gb-q'
    menu.innerHTML = `<div class="pb-menu__section"><input class="pb-input" id="gb-q" placeholder="Find a ${pick.kind === 'srcs' ? 'source' : 'destination'}" value="${esc(pick.q)}"></div>
      <div class="pb-menu--scroll">${list.map((x) => `<button class="pb-menu__item" data-addn="${x.n}">${esc(x.name)}</button>`).join('') || '<div class="pb-menu__hint">Nothing left to add</div>'}</div>`
    menu.style.left = Math.min(pick.x, innerWidth - menu.offsetWidth - 8) + 'px'
    menu.style.top = pick.y + 'px'
    const i = menu.querySelector('#gb-q')
    if (had || pick.fresh) { i.focus(); i.setSelectionRange(pick.q.length, pick.q.length); pick.fresh = false }
  }
  g.subscribe(render)

  top.addEventListener('click', (e) => {
    const l = e.target.closest('[data-l]')
    if (l) g.toggleLevel(l.dataset.l === 'follow' ? 'follow' : +l.dataset.l)
    if (e.target.closest('#gb-take')) g.take()
    if (e.target.closest('#gb-clr')) g.clear()
  })
  sc.addEventListener('click', (e) => {
    const x = e.target.closest('.gb-x')
    if (x) return g.xpt(+x.dataset.s, +x.dataset.d)
    const s = e.target.closest('[data-slot]')
    if (s) { const r = s.getBoundingClientRect(); pick = { kind: s.dataset.slot, at: +s.dataset.at, q: '', x: r.left, y: r.bottom + 4, fresh: true }; return g.emit() }
    const rm = e.target.closest('[data-rm]')
    if (rm) g.remove(rm.dataset.rm, +rm.dataset.n)
  })
  sc.addEventListener('dragstart', (e) => { const h = e.target.closest('.gb-hd'); drag = { kind: h.dataset.kind, i: +h.dataset.i } })
  sc.addEventListener('dragover', (e) => e.preventDefault())
  sc.addEventListener('drop', (e) => { const h = e.target.closest('.gb-hd[data-i]'); if (h && drag && h.dataset.kind === drag.kind) g.move(drag.kind, drag.i, +h.dataset.i); drag = null })
  menu.addEventListener('click', (e) => { const b = e.target.closest('[data-addn]'); if (b) { g.add(pick.kind, +b.dataset.addn, pick.at); pick.at++; g.emit() } })
  menu.addEventListener('input', (e) => { pick.q = e.target.value; renderMenu(g.st) })
  document.addEventListener('keydown', (e) => { if (e.key === 'Escape' && pick) { pick = null; g.emit() } })
  document.addEventListener('mousedown', (e) => { if (pick && !e.target.closest('.gb-menu,[data-slot]')) { pick = null; renderMenu(g.st) } })
}
