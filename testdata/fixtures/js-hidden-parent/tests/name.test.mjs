import { describe, it, test } from 'node:test';

// Node reports a test with subtests as a group, without its own outcome.
// Spec: 001/FR-001
test('rejects empty names', async (t) => {
  await t.test('an empty one', () => {});
  await t.test('a blank one', () => {});
});

describe('accepts valid names', () => {
  // Spec: 001/FR-002
  it('a short one', () => {});
});
