// Assistant keys (ADR 0016), pure so Node tests them. Keep in step with assistantDefaultScopes, assistantLiveScopes and
// assistantKeyScopes in internal/app.

import { SCOPES } from './apirules.js';

// A user key never has log, so an assistant key cannot have it either. Only a person sets and frees Protects.
export const ASSISTANT_SCOPES = SCOPES.filter((s) => s.id !== 'log' && s.id !== 'protect');
export const ASSISTANT_DEFAULT = ['names', 'tally', 'protected', 'status', 'presets', 'history', 'layouts', 'panels', 'panelsmanage'];
// Needs Settings > Access > API > Assistant takes too.
export const LIVE_SCOPES = ['take'];

export const AI_TIP = 'Made with an assistant key';

export const scopesText = (ids) =>
  ids?.length
    ? ASSISTANT_SCOPES.filter((s) => ids.includes(s.id))
        .map((s) => s.text)
        .join(', ')
    : 'None';

export const scopesProblem = (ids) => (ids.length ? '' : 'Tick one or more scopes for the assistant key.');

// base is document.baseURI, so a proxy path stays in the address.
export const mcpAddress = (base) => new URL('api/v1/mcp', base).href;

// The terminal command that adds Sode to Claude Code. It holds no key: read asks for it and shows nothing.
// A URL can keep $ and !, which bash and zsh expand inside double quotes, so they go as percent codes.
export const connectCommand = (address) => {
  const safe = address.replace(/[$`"\\!]/g, (c) => `%${c.charCodeAt(0).toString(16).toUpperCase()}`);
  return `read -rs SODE_KEY && claude mcp add --transport http sode "${safe}" --header "Authorization: Bearer $SODE_KEY"; unset SODE_KEY`;
};

// A History entry or Group ({entries}): true when an assistant key made one of its entries.
export const byAssistant = (x) => (x.entries || [x]).some((e) => !!e.actor?.assistant);
