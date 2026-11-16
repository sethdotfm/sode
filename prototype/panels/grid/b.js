// PROTOTYPE variant B: the same grid as a shared panel (/panels/<id>): no editor, a header block that
// names the panel and says how it is shared and what state it is in.
// Pins and lists come from the panel's settings, as A's editor left them.
import { mountGrid } from './gridview.js'
import { icon } from './chrome.js'
export const chromeOpts = { edit: false, modeSwitch: false }
export function mount(root, g) {
  root.innerHTML = `<div class="gsh">
      <header class="gsh-head">
        <div class="gsh-id">
          <h1 class="gsh-title">Studio A colorbox</h1>
          <div class="gsh-meta">
            <span class="pb-badge pb-badge--info">${icon('share-2', 'pb-icon--sm')} Shared with you</span>
            <span>${icon('grid-3x3', 'pb-icon--sm')} Grid panel, ${g.st.srcs.length} sources by ${g.st.dsts.length} destinations</span>
            <span>Can view and take</span>
          </div>
        </div>
        <div class="gsh-stats">
          <div class="gsh-stat"><span class="pb-label">Router</span><span class="gsh-val"><span class="pb-dot pb-dot--ok" aria-hidden="true"></span>Connected</span></div>
          <div class="gsh-stat"><span class="pb-label">Fire</span><span class="gsh-val" data-fire></span></div>
          <div class="gsh-stat"><span class="pb-label">Signed in</span><span class="gsh-val">${icon('users', 'pb-icon--sm')} Guest</span></div>
        </div>
        <button class="pb-btn pb-btn--outline pb-btn--lg gsh-full" aria-label="Full screen">${icon('maximize')} Full screen</button>
      </header>
      <div class="gsh-body"></div></div>`
  g.subscribe((st) => (root.querySelector('[data-fire]').textContent = st.mode === 'take' ? 'Take' : 'Instant'))
  root.querySelector('[aria-label="Full screen"]').onclick = () => document.documentElement.requestFullscreen?.()
  mountGrid(root.querySelector('.gsh-body'), g, { editor: false })
}
