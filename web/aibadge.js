// The AI badge on what an assistant key made or is (ADR 0016). Text, so it never relies on color.

import { el } from './core.js';
import { AI_TIP } from './assistantrules.js';

export const aiBadge = (cls = '', tip = AI_TIP) => el('span', { class: `bl-badge ${cls}`.trim(), tip }, 'AI');
