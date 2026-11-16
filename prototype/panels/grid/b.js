// PROTOTYPE variant B: the same grid as a shared panel (/panels/<id>): no editor, the panel's own header.
// Pins and lists come from the panel's settings, as A's editor left them.
import { mountGrid } from './gridview.js'
import { icon } from './chrome.js'
export const chromeOpts = { edit: false, modeSwitch: false }
export function mount(root, g) {
  root.innerHTML = `<div class="gsh">
      <header class="gsh-head">
        <span class="gsh-title">Studio A colorbox</span><span class="pb-badge">Grid</span>
        <span class="pb-text-muted gsh-sub">${icon('share-2', 'pb-icon--sm')} Shared with you</span>
        <span class="pb-toolbar__spacer"></span>
        <span class="pb-status"><span class="pb-dot pb-dot--ok" aria-hidden="true"></span>Router</span>
        <span class="pb-text-muted">Guest</span>
        <button class="pb-btn pb-btn--ghost pb-btn--icon" aria-label="Full screen" data-pb-tip="Full screen">${icon('maximize')}</button>
      </header>
      <div class="gsh-body"></div></div>`
  root.querySelector('[aria-label="Full screen"]').onclick = () => document.documentElement.requestFullscreen?.()
  mountGrid(root.querySelector('.gsh-body'), g, { editor: false })
}
