import { defineConfig } from 'vitest/config';

export default defineConfig({
  test: {
    projects: [
      { test: { name: 'desktop', include: ['src/**/*.test.ts'], env: { DEVICE: 'desktop' } } },
      { test: { name: 'phone', include: ['src/**/*.test.ts'], env: { DEVICE: 'phone' } } },
    ],
  },
});
