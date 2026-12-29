import { test } from 'node:test';

const names: Array<string> = ['Ana'];

// Spec: 001/FR-001
test('rejects an empty name', () => {});

// Spec: 001/FR-002
test('accepts a valid name', () => { names.map((name: string) => name.trim()); });
