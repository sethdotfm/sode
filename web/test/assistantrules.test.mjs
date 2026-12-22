import { test } from 'node:test';
import assert from 'node:assert/strict';
import { ASSISTANT_SCOPES, ASSISTANT_DEFAULT, LIVE_SCOPES, scopesText, scopesProblem, mcpAddress, byAssistant } from '../assistantrules.js';
import { SCOPES } from '../apirules.js';

test('an assistant key offers every scope of a user key, which is all but log', () => {
  assert.deepEqual(
    ASSISTANT_SCOPES.map((s) => s.id),
    SCOPES.map((s) => s.id).filter((id) => id !== 'log'),
  );
});

test('the default scopes can change panels but cannot take, protect or read the log', () => {
  for (const id of ASSISTANT_DEFAULT)
    assert.ok(
      ASSISTANT_SCOPES.some((s) => s.id === id),
      id,
    );
  assert.ok(ASSISTANT_DEFAULT.includes('panelsmanage'));
  for (const id of [...LIVE_SCOPES, 'log']) assert.equal(ASSISTANT_DEFAULT.includes(id), false, id);
});

test('scopesText names the scopes in page order', () => {
  assert.equal(scopesText(['panels', 'names']), 'Names, Read panels');
  assert.equal(scopesText([]), 'None');
  assert.equal(scopesText(undefined), 'None');
});

test('an assistant key needs one or more scopes', () => {
  assert.ok(scopesProblem([]));
  assert.equal(scopesProblem(['names']), '');
});

test('the MCP address is on the Sode address', () => {
  assert.equal(mcpAddress('https://sode.example'), 'https://sode.example/api/v1/mcp');
});

test('byAssistant marks an entry or a Group that an assistant key made', () => {
  assert.equal(byAssistant({ client: 'Ana' }), false);
  assert.equal(byAssistant({ client: 'Ana', actor: { kind: 'user', name: 'Ana', assistant: true } }), true);
  assert.equal(byAssistant({ entries: [{ client: 'Ana' }, { actor: { assistant: true } }] }), true);
  assert.equal(byAssistant({ entries: [{ client: 'Ana' }] }), false);
});
