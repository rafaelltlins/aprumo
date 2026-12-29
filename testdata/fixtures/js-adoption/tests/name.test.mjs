import { test } from 'node:test';
import assert from 'node:assert/strict';

const clean = (name) => {
  if (name.trim() === '') throw new Error('empty name');
  return name.trim();
};

// Spec: 001/FR-001
test('rejects an empty name', () => {
  assert.throws(() => clean(' '), /empty name/);
});
