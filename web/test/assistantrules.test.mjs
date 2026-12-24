import { test } from 'node:test';
import assert from 'node:assert/strict';
import { ASSISTANT_SCOPES, ASSISTANT_DEFAULT, LIVE_SCOPES, scopesText, scopesProblem, mcpAddress, connectCommand, byAssistant } from '../assistantrules.js';
import { SCOPES } from '../apirules.js';

test('an assistant key offers all scopes but log and protect', () => {
  assert.deepEqual(
    ASSISTANT_SCOPES.map((s) => s.id),
    SCOPES.map((s) => s.id).filter((id) => id !== 'log' && id !== 'protect'),
  );
});

test('the default scopes can change panels but cannot take, protect or read the log', () => {
  for (const id of ASSISTANT_DEFAULT)
    assert.ok(
      ASSISTANT_SCOPES.some((s) => s.id === id),
      id,
    );
  assert.ok(ASSISTANT_DEFAULT.includes('panelsmanage'));
  for (const id of [...LIVE_SCOPES, 'protect', 'log']) assert.equal(ASSISTANT_DEFAULT.includes(id), false, id);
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

test('the MCP address is on the Sode address and keeps a proxy path', () => {
  assert.equal(mcpAddress('https://sode.example/'), 'https://sode.example/api/v1/mcp');
  assert.equal(mcpAddress('https://tools.example/sode/'), 'https://tools.example/sode/api/v1/mcp');
  assert.equal(mcpAddress('http://10.0.0.5:8080/sode/?a=1#settings'), 'http://10.0.0.5:8080/sode/api/v1/mcp');
});

test('the connect command asks for the key and holds none', () => {
  const c = connectCommand('https://sode.example/api/v1/mcp');
  assert.ok(c.startsWith('read -rs SODE_KEY && '));
  assert.ok(c.includes('--header "Authorization: Bearer $SODE_KEY"'));
  assert.ok(c.endsWith('; unset SODE_KEY'));
  assert.doesNotMatch(c, /sode_[A-Za-z0-9]/);
});

test('the connect command quotes the address and leaves the shell nothing to expand', () => {
  assert.ok(connectCommand('http://h/a b').includes(' "http://h/a b" '));
  const c = connectCommand(mcpAddress('http://h/a$(id)`id`!x/'));
  assert.ok(c.includes(' "http://h/a%24(id)%60id%60%21x/api/v1/mcp" '), c);
});

test('byAssistant marks an entry or a Group that an assistant key made', () => {
  assert.equal(byAssistant({ client: 'Ana' }), false);
  assert.equal(byAssistant({ client: 'Ana', actor: { kind: 'user', name: 'Ana', assistant: true } }), true);
  assert.equal(byAssistant({ entries: [{ client: 'Ana' }, { actor: { assistant: true } }] }), true);
  assert.equal(byAssistant({ entries: [{ client: 'Ana' }] }), false);
});
