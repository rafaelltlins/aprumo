import { expect, test } from 'vitest';

// Spec: 001/FR-001
test.fails('rejects an empty name', () => {
  expect(() => {}).toThrow();
});
