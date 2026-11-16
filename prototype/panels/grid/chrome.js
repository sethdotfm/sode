// PROTOTYPE: page chrome shared by the Grid variants: toolbar, toasts, variant switcher.
import { ROUTER_SRC, ROUTER_DST, LEVELS } from './model.js'
export const esc = (s) => String(s).replace(/[&<>"]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' })[c])
export const sig = (l) => `var(--pb-signal-${LEVELS.find((x) => x.n === l).tok})`
// Pie of the levels of one source on one destination, one wedge per router level.
export function pie(on) {
  const step = 360 / LEVELS.length
  return 'conic-gradient(' + LEVELS.map((l, i) => `${on.includes(l.n) ? sig(l.n) : 'transparent'} ${i * step}deg ${(i + 1) * step}deg`).join(',') + ')'
}
export const icon = (id, cls = '') => `<svg class="pb-icon ${cls}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><use href="/vendor/patchbay/icons/lucide.svg#${id}"></use></svg>`

export function chrome(g, variants, current, opts = {}) {
  const { edit = true, modeSwitch = true } = opts
  const bar = document.createElement('div')
  bar.className = 'pb-toolbar'
  bar.innerHTML = `<span class="pb-toolbar__title">Prototype: Grid panel mode</span>
    <div class="pb-toolbar__group" ${modeSwitch ? '' : 'hidden'}><span class="pb-label">Panel mode</span>
      <div class="pb-btn-group"><button class="pb-btn pb-btn--sm" id="t-buttons" data-pb-tip="The 4x8 button panel from variant C on :8103">Buttons</button><button class="pb-btn pb-btn--sm pb-btn--selected">Grid</button></div></div>
    <div class="pb-toolbar__group"><span class="pb-label">Fire</span>
      <div class="pb-btn-group"><button class="pb-btn pb-btn--sm" data-m="take">Take</button><button class="pb-btn pb-btn--sm" data-m="instant">Instant</button></div></div>
    <label class="pb-check"><input type="checkbox" class="pb-check__input" id="t-light"><span class="pb-check__label">Light</span></label>
    <span class="pb-toolbar__spacer"></span><span id="t-log" class="pb-text-muted pb-truncate"></span>
    <button class="pb-btn pb-btn--sm" id="t-edit" ${edit ? '' : 'hidden'}>${icon('pencil', 'pb-icon--sm')} Edit grid</button>`
  document.body.prepend(bar)
  bar.querySelector('#t-buttons').onclick = () => (location.href = `http://${location.hostname}:8103/`)
  bar.querySelectorAll('[data-m]').forEach((b) => (b.onclick = () => g.setMode(b.dataset.m)))
  bar.querySelector('#t-edit').onclick = () => g.setEdit(!g.st.edit)
  bar.querySelector('#t-light').onchange = (e) => (document.documentElement.dataset.theme = e.target.checked ? 'light' : 'dark')
  document.documentElement.dataset.theme = 'dark'
  const stack = document.createElement('div')
  stack.className = 'pb-toast-stack'
  document.body.append(stack)
  const box = document.createElement('details')
  box.className = 'proto-state'
  box.innerHTML = '<summary>State</summary><pre></pre>'
  document.body.append(box)
  const state = box.querySelector('pre')
  g.subscribe((st) => {
    bar.querySelectorAll('[data-m]').forEach((b) => b.classList.toggle('pb-btn--selected', b.dataset.m === st.mode))
    const e = bar.querySelector('#t-edit')
    e.classList.toggle('pb-btn--selected', st.edit)
    e.lastChild.textContent = st.edit ? ' Done editing' : ' Edit grid'
    bar.querySelector('#t-log').textContent = st.log[0] ? 'Last take: ' + st.log[0] : ''
    stack.innerHTML = st.error ? `<div class="pb-toast pb-toast--error" role="alert"><div class="pb-toast__body"><div class="pb-toast__msg">${esc(st.error)}</div></div></div>` : ''
    state.textContent = `srcs: ${st.srcs.map((n) => ROUTER_SRC[n].name).join(', ')}\ndsts: ${st.dsts.map((n) => ROUTER_DST[n].name).join(', ')}\nlevels: ${[...st.levels].join(',')}  staged: ${[...st.staged].map(([d, x]) => `${ROUTER_DST[d].name}<${ROUTER_SRC[x.src].name}[${x.levels.join(',')}]`).join(' ') || '-'}`
  })
  // Floating switcher: arrows or ←/→ cycle ?variant=.
  const sw = document.createElement('div')
  sw.className = 'proto-switch'
  const i = variants.findIndex((v) => v.key === current)
  const go = (d) => { const v = variants[(i + d + variants.length) % variants.length]; const u = new URL(location.href); u.searchParams.set('variant', v.key); location.replace(u) }
  sw.innerHTML = `<button aria-label="Previous variant">◀</button><span>${current} (${esc(variants[i].name)})</span><button aria-label="Next variant">▶</button>`
  sw.children[0].onclick = () => go(-1)
  sw.children[2].onclick = () => go(1)
  document.addEventListener('keydown', (e) => {
    if (e.target.closest?.('input,textarea,select,[contenteditable]')) return
    if (e.key === 'ArrowLeft') go(-1)
    if (e.key === 'ArrowRight') go(1)
  })
  document.body.append(sw)
}
