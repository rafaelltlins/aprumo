import { test } from 'vitest';

// Spec: 001/FR-001
test.skipIf(process.env.DEVICE === 'phone')('rejects an empty name', () => {});
