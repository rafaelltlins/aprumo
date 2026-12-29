import { describe, it, test, expect } from 'vitest';

describe('orders', () => {
  describe('totals (net/gross)', () => {
    it('adds, then rounds', () => { expect(1 + 1).toBe(2); });
    it('a > b keeps order', () => { expect(2 > 1).toBe(true); });
  });
  it('accepts "quoted" & \'single\' <names>', () => {});
  it('line one\nline two', () => {});
  it('fails on purpose', () => { expect(1).toBe(2); });
  it.skip('skipped', () => {});
  it.todo('to do');
  it.fails('expected to fail', () => { expect(1).toBe(2); });
});
test('preço válido', () => {});
test('same title', () => {});
