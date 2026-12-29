import { describe, expect, it, test } from 'vitest';
import { clean } from './name';

describe('clean (names)', () => {
  // Spec: 001/FR-001
  it('rejects an empty name', () => {
    expect(() => clean('')).toThrow(/empty name/);
  });

  // Spec: 001/FR-002
  it('accepts a valid name', () => {
    expect(clean<string>('Ana')).toBe('Ana');
  });
});

test.each<[string]>([['João'], ['Zoë']])('[001/FR-004] keeps "accents", always', (name) => {
  expect(clean(name).length).toBe(name.length);
});

test('[001/FR-099] links to a requirement that does not exist', () => {});
