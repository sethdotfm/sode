// More words for the icon search of the two pickers (editorart.js, editorarttool.js): what broadcast people type for a
// picture that Lucide gives a different name. Pure. The tip still shows the icon's own name.
import { wordsOf } from './sidebarrules.js';

const TURN = 'tape vtr evs reel replay rewind';
const SCREEN = 'screen display multiviewer program preview pgm pvw';
const CLIP = 'movie clip slate vt tape playback';
const GRAPHICS = 'graphics cg key fill overlay lower third stack';

export const ICON_WORDS = Object.freeze({
  'arrow-right-from-line': 'source input feed',
  'arrow-right-to-line': 'destination output',
  layers: `levels ${GRAPHICS}`,
  zap: 'take cut instant fast power',
  eraser: 'clear delete clean',
  'undo-2': `back revert ${TURN}`,
  eye: 'view watch confidence look viewer',
  'panels-top-left': 'page panel layout window',
  'tablet-smartphone': 'phone tablet mobile ipad device',
  'file-type': 'text caption label title font',
  info: 'help about details',
  'file-symlink': 'go to page link jump',
  'chevron-right': 'next forward',
  'chevron-left': 'previous back',
  check: 'ok done yes ready approved',
  equal: 'same match matched',
  x: 'close no cancel off black',
  search: 'find zoom magnifier qc',
  'redo-2': `again repeat ${TURN}`,
  'refresh-cw': `reload loop again sync ${TURN}`,
  'rotate-ccw': `reset back again ${TURN}`,
  'arrow-left-right': 'swap exchange bidirectional two way',
  'arrow-up-down': 'swap sort vertical',
  'arrow-up': 'uplink send north',
  'arrow-down': 'downlink receive south',
  'arrow-left': 'back previous return west',
  'arrow-right': 'next forward send east',
  plus: 'add new more',
  minus: 'remove less',
  combine: 'mix merge mux join',
  split: 'distribution da demux divide fork',
  hand: 'stop hold manual wave',
  pointer: 'touch press tap click telestrator',
  video: 'camera cam film ptz handheld jib',
  tv: `television ${SCREEN}`,
  monitor: `computer pc ${SCREEN}`,
  camera: 'cam ptz video still photo handheld jib',
  clapperboard: `film video ${CLIP}`,
  film: `video ${CLIP}`,
  projector: 'led wall stage screen beamer',
  cast: 'stream streaming encoder web srt',
  mic: 'microphone audio sound talent lav announcer voiceover',
  headphones: 'comms intercom ifb pl headset audio listen cans',
  'volume-2': 'audio sound speaker loud level',
  speaker: 'audio sound loudspeaker pa monitor',
  radio: 'rf wireless tally antenna transmitter microwave',
  music: 'audio song playout sting',
  play: 'playback playout start roll vt server clip',
  pause: 'hold freeze still',
  square: 'stop box black',
  circle: 'record rec dot tally iso',
  star: 'favorite main hero',
  flag: 'mark marker sport country',
  bell: 'alarm alert call',
  power: 'on off standby',
  lock: 'secure safe closed',
  'shield-check': 'protect safe backup',
  'triangle-alert': 'warning caution emergency fault',
  wifi: 'wireless network rf bonded cellular',
  cable: 'sdi fiber fibre tie line patch bnc wire',
  globe: 'remote web feed internet world network',
  'layers-3': GRAPHICS,
  'layout-grid': 'multiviewer quad split grid mosaic',
  users: 'guests audience talent crew people panel',
  user: 'guest talent host presenter anchor person',
  house: 'home studio in-house venue foh',
  sun: 'day outdoor light weather bright',
  moon: 'night dark overnight',
  clock: 'time countdown timer delay timecode',
  image: 'still slate logo picture photo graphics bug',
});

// Icons whose name holds every typed word come first, then those that need one of the words above. A typed word finds
// a word that starts with it, so that "key" does not find "monkey". Each part keeps the order given.
export function iconFilter(names, text) {
  const typed = wordsOf(text);
  const byName = names.filter((n) => typed.every((w) => n.includes(w)));
  const rest = names.filter((n) => !byName.includes(n));
  return [...byName, ...rest.filter((n) => typed.every((w) => n.includes(w) || wordsOf(ICON_WORDS[n]).some((x) => x.startsWith(w))))];
}
