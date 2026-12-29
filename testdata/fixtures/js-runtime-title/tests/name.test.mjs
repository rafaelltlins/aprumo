import { describe, it } from 'node:test';

for (const name of ['', ' ']) {
  describe('clean', () => {
    it(`has an old test for "${name}"`, () => {});

    // Spec: 001/FR-001
    it(`rejects "${name}"`, () => {});
  });
}
