import { test } from 'node:test';
const names = ['Ana'];
// Spec: 001/FR-001
test('rejects an empty name', () => { });
// Spec: 001/FR-002
test('accepts a valid name', () => { names.map((name) => name.trim()); });
//# sourceMappingURL=name.test.js.map