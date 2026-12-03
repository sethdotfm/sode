import test from 'node:test';
import assert from 'node:assert/strict';
import { propRefusal, tagRefusal } from '../elrules.js';

test('el() refuses keys that parse HTML, set a handler or run a URL', () => {
  for (const [k, v] of [
    ['innerHTML', '<b>x</b>'],
    ['OUTERHTML', 'x'],
    ['srcdoc', '<p>'],
    ['onclick', 'alert(1)'],
    ['onClick', () => {}],
    ['href', 'javascript:alert(1)'],
    ['href', ' JaVa\tScRiPt:alert(1)'],
    ['src', 'javascript:x'],
    ['formAction', 'javascript:x'],
  ])
    assert.notEqual(propRefusal(k, v), '', `${k}=${v}`);
});

test('el() still sets the keys Sode uses', () => {
  for (const [k, v] of [
    ['class', 'pb-btn'],
    ['href', './#settings'],
    ['href', 'log'],
    ['href', 'https://example.com/a?javascript:x'],
    ['textContent', '<b>shown as text</b>'],
    ['type', 'button'],
    ['data-pb-tip', 'Tip'],
  ])
    assert.equal(propRefusal(k, v), '', `${k}=${v}`);
});

test('el() makes only a plain lower-case tag', () => {
  for (const t of ['div', 'button', 'h2', 'sode-x']) assert.equal(tagRefusal(t), '', t);
  for (const t of ['', 'DIV', 'img src=x onerror=alert(1)', '<b>', 'a/b', null, 3]) assert.notEqual(tagRefusal(t), '', String(t));
});
