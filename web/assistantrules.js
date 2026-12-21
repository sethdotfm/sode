// Assistant keys (ADR 0016), pure so Node tests them. Keep in step with assistantDefaultScopes, assistantLiveScopes and
// userKeyScopes in internal/app.

import { SCOPES } from './apirules.js';

// A user key never has log, so an assistant key cannot have it either.
export const ASSISTANT_SCOPES = SCOPES.filter((s) => s.id !== 'log');
export const ASSISTANT_DEFAULT = ['names', 'tally', 'protected', 'status', 'presets', 'history', 'layouts', 'panels', 'panelsmanage'];
// These also need Settings > Access > API > Assistant takes.
export const LIVE_SCOPES = ['take', 'protect'];

export const AI_TIP = 'Made with an assistant key';

export const scopesText = (ids) =>
  ids?.length
    ? ASSISTANT_SCOPES.filter((s) => ids.includes(s.id))
        .map((s) => s.text)
        .join(', ')
    : 'None';

export const scopesProblem = (ids) => (ids.length ? '' : 'Tick one or more scopes for the assistant key.');

export const mcpAddress = (origin) => `${origin}/api/v1/mcp`;

// A History entry or Group ({entries}): true when an assistant key made one of its entries.
export const byAssistant = (x) => (x.entries || [x]).some((e) => !!e.actor?.assistant);
