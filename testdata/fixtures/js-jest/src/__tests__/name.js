const clean = (name) => {
  if (name === '') throw new Error('empty name');
  return name;
};

describe('clean (names)', () => {
  // Spec: 001/FR-001
  it('rejects an empty name', () => {
    expect(() => clean('')).toThrow(/empty name/);
  });

  // jest-junit reports a to-do test as an ordinary one.
  // Spec: 001/FR-002
  it.todo('accepts a valid name');
});

// Spec: 001/FR-004
test('keeps "accents", always', () => {
  expect(clean('João')).toBe('João');
});

test('[001/FR-099] links to a requirement that does not exist', () => {});
