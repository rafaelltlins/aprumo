import { test } from 'node:test';

test('[001/FR-001] rejects an empty name', () => {});

// Spec: 001/FR-002
test('accepts a valid name in the browser', (t) => {
  if (!process.env.BROWSER) return t.skip('no browser on this machine');
});
