import { test, describe, it } from 'node:test';
import assert from 'node:assert/strict';

describe('orders', () => {
  describe('totals (net/gross)', () => {
    it('adds, then rounds', () => assert.equal(1 + 1, 2));
    it('a > b keeps order', () => assert.ok(2 > 1));
  });
  it('accepts "quoted" & \'single\' <names>', () => {});
  it('line one\nline two', () => {});
  it('fails on purpose', () => assert.equal(1, 2));
  it('skipped by option', { skip: true }, () => {});
  it('to do by option', { todo: true }, () => {});
  it('to do that fails', { todo: 'later' }, () => assert.equal(1, 2));
  it('expected to fail', { expectFailure: true }, () => assert.equal(1, 2));
});
test('preço válido', () => {});
test('skips itself', (t) => t.skip('no browser here'));
test('parent with subtests', async (t) => {
  await t.test('inner step', () => {});
  assert.equal(1, 2);
});
test('same title', () => {});
