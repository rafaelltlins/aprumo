import { describe, it } from 'node:test';
import assert from 'node:assert/strict';

const clean = (name) => {
  if (name === '') throw new Error('empty name');
  return name.toUpperCase();
};

describe('clean', () => {
  // Spec: 001/FR-001
  it('rejects an empty name', () => {
    assert.throws(() => clean(''));
  });

  // Spec: 001/FR-002
  it('accepts a valid name', () => {
    assert.equal(clean('Ana'), 'Ana');
  });

  it('[001/FR-099] links to a requirement that does not exist', () => {});
});
