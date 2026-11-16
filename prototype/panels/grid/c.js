// PROTOTYPE variant C: the same grid on Sode's main page, as a Grid tab beside History. Sode's Source,
// Destination and Levels boxes drive it: typing narrows the grid's columns or rows, Enter picks the best
// match and scrolls to it, and a picked pair is staged. A click on the grid fills the boxes back.
import { mountGrid } from './gridview.js'
import { ROUTER_SRC, ROUTER_DST, LEVELS, names } from './model.js'
import { esc, sig, icon } from './chrome.js'
import { rank } from './fuzzy.js'
export const chromeOpts = { edit: false, modeSwitch: false }

export function mount(root, g) {
  let tab = 'grid'
  const box = (k, label, key) => `<div class="gm-box gm-box--${k}"><label class="gm-label" for="gm-${k}">${label}</label>
    <span class="gm-keyed"><input id="gm-${k}" class="pb-input gm-input" autocomplete="off" spellcheck="false"><kbd>${key}</kbd></span><div class="gm-under" data-under="${k}"></div></div>`
  root.innerHTML = `<div class="gm">
      <div class="gm-conn"><span class="pb-status"><span class="pb-dot pb-dot--ok" aria-hidden="true"></span>Server</span><span class="pb-status"><span class="pb-dot pb-dot--ok" aria-hidden="true"></span>Router</span></div>
      <div class="gm-boxes">
        <h1 class="gm-mark">Sode</h1>
        ${box('srcs', 'Source', 's')}<div class="gm-to">${icon('arrow-right')}</div>${box('dsts', 'Destination', 'd')}
        <div class="gm-box gm-box--lv"><span class="gm-label">Levels <kbd>f</kbd></span><div class="ga-lvbox"><div class="ga-lv"></div><button class="pb-btn pb-btn--outline pb-btn--sm ga-all" id="gm-all"></button></div></div>
        <div class="gm-box"><span class="gm-label">&nbsp;</span><button class="pb-btn pb-btn--danger gm-take" id="gm-take">Take</button></div>
      </div>
      <div class="gm-result"></div>
      <div class="gm-tabsbar"><div class="pb-tabs" role="tablist">
        <button class="pb-tab" role="tab" data-tab="hist">${icon('history', 'pb-icon--sm')} History</button>
        <button class="pb-tab" role="tab" data-tab="grid">${icon('grid-3x3', 'pb-icon--sm')} Grid</button></div>
        <span class="pb-text-muted gm-tabhint">Grid can replace History (a Settings choice). Click names to pick, a box to stage, right-click to find the current source.</span></div>
      <ul class="gm-hist" hidden></ul>
      <div class="gm-grid"></div></div>`
  const $ = (q) => root.querySelector(q)
  const inp = { srcs: $('#gm-srcs'), dsts: $('#gm-dsts') }
  const pickd = { srcs: null, dsts: null } // what each box has resolved to
  const lv = $('.ga-lv')
  const allBtn = $('#gm-all')
  const api = mountGrid($('.gm-grid'), g, {
    editor: false,
    topbar: false,
    filters: false,
    focusFind: (k) => inp[k].focus(),
    focusLevels: () => allBtn.focus(),
  })

  function pick(kind, n) {
    pickd[kind] = n
    inp[kind].value = n == null ? '' : names(kind)[n].name
    api.setFilter(kind, '')
    api.pickOnly(kind, n)
    if (n == null) return
    const s = pickd.srcs
    const d = pickd.dsts
    api.jump({ s: kind === 'srcs' ? n : s ?? undefined, d: kind === 'dsts' ? n : d ?? undefined })
    if (s != null && d != null) { g.clear(); g.stage([[s, d]]) }
  }

  for (const kind of ['srcs', 'dsts']) {
    const el = inp[kind]
    el.addEventListener('input', () => { pickd[kind] = null; api.pickOnly(kind, null); api.setFilter(kind, el.value) })
    el.addEventListener('keydown', (e) => {
      e.stopPropagation()
      if (e.key === 'Escape') { pick(kind, null); el.blur(); return }
      if (e.key !== 'Enter') return
      e.preventDefault()
      if (el.value && pickd[kind] == null) {
        const best = rank(el.value, api.vis(kind), (n) => names(kind)[n].name)[0]
        if (best == null) return g.err(`No ${kind === 'srcs' ? 'source' : 'destination'} matches "${el.value}"`)
        pick(kind, best)
        if (kind === 'srcs' && pickd.dsts == null) inp.dsts.focus()
        return
      }
      if (g.st.staged.size && g.st.mode === 'take') { el.blur(); api.openConfirm() }
    })
  }

  let had = 0
  g.subscribe((st) => {
    lv.innerHTML = LEVELS.map((l) => `<button class="ga-pick" aria-pressed="${st.levels.has(l.n)}" data-l="${l.n}" style="--c:${sig(l.n)}" data-pb-tip="${l.name}">${l.short}</button>`).join('')
    allBtn.innerHTML = `<span>Select</span><span>${g.follow() ? 'None' : 'All'}</span>`
    const n = st.staged.size
    if (had && !n) { pickd.srcs = pickd.dsts = null; inp.srcs.value = inp.dsts.value = ''; api.clearPicks() }
    had = n
    // The grid fills the boxes back: one staged route or one picked name shows in its box.
    const one = n === 1 ? [...st.staged][0] : null
    for (const kind of ['srcs', 'dsts']) {
      if (document.activeElement === inp[kind]) continue
      const v = one ? (kind === 'srcs' ? one[1].src : one[0]) : api.sel[kind].size === 1 ? [...api.sel[kind]][0] : null
      if (v != null) inp[kind].value = names(kind)[v].name
      else if (n > 1) inp[kind].value = ''
      inp[kind].placeholder = n > 1 ? `${n} on the grid` : ''
    }
    $('.gm-result').innerHTML = n > 1 ? `<span class="pb-label">${n} routes pending</span> ${[...st.staged].map(([d, x]) => `<span class="pb-chip pb-chip--static">${esc(ROUTER_SRC[x.src].name)} ${icon('arrow-right', 'pb-icon--sm')} ${esc(ROUTER_DST[d].name)}</span>`).join('')}` : ''
    $('#gm-take').disabled = !n
    $('#gm-take').textContent = n > 1 ? `Take ${n}` : 'Take'
    root.querySelectorAll('[data-tab]').forEach((t) => t.setAttribute('aria-selected', t.dataset.tab === tab))
    $('.gm-hist').hidden = tab !== 'hist'
    $('.gm-grid').hidden = tab !== 'grid'
    $('.gm-hist').innerHTML = [...st.log, 'CAM 02 > MON A [all]', 'CCU C > CLRBOXIN 3 [all]', 'REPLAY 1 > AIR [1]'].map((r, i) => `<li class="gm-hrow"><span class="pb-text-muted pb-num">12:${String(59 - i * 3).padStart(2, '0')}</span> ${esc(r)}</li>`).join('')
  })
  lv.addEventListener('click', (e) => { const b = e.target.closest('[data-l]'); if (b) g.toggleLevel(+b.dataset.l) })
  allBtn.onclick = () => g.toggleLevel('all')
  $('#gm-take').onclick = () => g.take()
  root.addEventListener('click', (e) => { const t = e.target.closest('[data-tab]'); if (t) { tab = t.dataset.tab; g.emit() } })
}
