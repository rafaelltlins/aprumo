import { describe, it, test } from 'node:test';
import assert from 'node:assert/strict';
import { clean } from '../name.mjs';

describe('clean', () => {
  describe('errors (empty)', () => {
    // An empty name and a blank one are the same to us.
    // Spec: 001/FR-001
    it('rejects an empty name', () => {
      assert.throws(() => clean('  '), /empty name/);
    });
  });

  it('[001/FR-002] accepts a valid name', () => {
    assert.equal(clean('Ana'), 'Ana');
  });

  // Spec: 001/FR-003
  it('[001/FR-003] trims spaces, tabs and/or line breaks (both ends)', () => {
    assert.equal(clean(' \tAna\n'), 'Ana');
  });

  it('an older test without a link', () => {});
});

for (const name of ['João', "D'Ávila"]) {
  // Spec: 001/FR-004
  test('keeps "João", D\'Ávila & others > unchanged', () => {
    assert.equal(clean(name), name);
  });
}
