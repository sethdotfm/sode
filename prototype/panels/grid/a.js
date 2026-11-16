// PROTOTYPE variant A: the Grid panel with its editor (Edit grid drawer, pinning).
import { mountGrid } from './gridview.js'
export const chromeOpts = { edit: true, modeSwitch: true }
export function mount(root, g) {
  mountGrid(root, g, { editor: true })
}
