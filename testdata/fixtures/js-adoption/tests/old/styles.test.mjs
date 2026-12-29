import test from 'node:test';
import assert from 'node:assert/strict';

const label = 'dynamic';
/* Spec: this block comment is about an old document. */

// Spec: see chapter 1 of the old manual
test(`${label} title 1`, () => {
  assert.match("it's [a/b] 0", /[/'"`(]\/b\] \d$/);
});
test("[slow] [EN/FR] quoted 'title' 1", async (t) => {
  await t.test(`sub ${label}`, () => {});
});
test('plain' + ' joined 1', () => assert.ok(1 / 2 / 1 < 1));
test.skip('skipped 1', () => {});

// Spec: see chapter 2 of the old manual
test(`${label} title 2`, () => {
  assert.match("it's [a/b] 1", /[/'"`(]\/b\] \d$/);
});
test("[slow] [EN/FR] quoted 'title' 2", async (t) => {
  await t.test(`sub ${label}`, () => {});
});
test('plain' + ' joined 2', () => assert.ok(1 / 2 / 2 < 1));
test.skip('skipped 2', () => {});

// Spec: see chapter 3 of the old manual
test(`${label} title 3`, () => {
  assert.match("it's [a/b] 2", /[/'"`(]\/b\] \d$/);
});
test("[slow] [EN/FR] quoted 'title' 3", async (t) => {
  await t.test(`sub ${label}`, () => {});
});
test('plain' + ' joined 3', () => assert.ok(1 / 2 / 3 < 1));
test.skip('skipped 3', () => {});

// Spec: see chapter 4 of the old manual
test(`${label} title 4`, () => {
  assert.match("it's [a/b] 3", /[/'"`(]\/b\] \d$/);
});
test("[slow] [EN/FR] quoted 'title' 4", async (t) => {
  await t.test(`sub ${label}`, () => {});
});
test('plain' + ' joined 4', () => assert.ok(1 / 2 / 4 < 1));
test.skip('skipped 4', () => {});

// Spec: see chapter 5 of the old manual
test(`${label} title 5`, () => {
  assert.match("it's [a/b] 4", /[/'"`(]\/b\] \d$/);
});
test("[slow] [EN/FR] quoted 'title' 5", async (t) => {
  await t.test(`sub ${label}`, () => {});
});
test('plain' + ' joined 5', () => assert.ok(1 / 2 / 5 < 1));
test.skip('skipped 5', () => {});

// Spec: see chapter 6 of the old manual
test(`${label} title 6`, () => {
  assert.match("it's [a/b] 5", /[/'"`(]\/b\] \d$/);
});
test("[slow] [EN/FR] quoted 'title' 6", async (t) => {
  await t.test(`sub ${label}`, () => {});
});
test('plain' + ' joined 6', () => assert.ok(1 / 2 / 6 < 1));
test.skip('skipped 6', () => {});

// Spec: see chapter 7 of the old manual
test(`${label} title 7`, () => {
  assert.match("it's [a/b] 6", /[/'"`(]\/b\] \d$/);
});
test("[slow] [EN/FR] quoted 'title' 7", async (t) => {
  await t.test(`sub ${label}`, () => {});
});
test('plain' + ' joined 7', () => assert.ok(1 / 2 / 7 < 1));
test.skip('skipped 7', () => {});

// Spec: see chapter 8 of the old manual
test(`${label} title 8`, () => {
  assert.match("it's [a/b] 7", /[/'"`(]\/b\] \d$/);
});
test("[slow] [EN/FR] quoted 'title' 8", async (t) => {
  await t.test(`sub ${label}`, () => {});
});
test('plain' + ' joined 8', () => assert.ok(1 / 2 / 8 < 1));
test.skip('skipped 8', () => {});

// Spec: see chapter 9 of the old manual
test(`${label} title 9`, () => {
  assert.match("it's [a/b] 8", /[/'"`(]\/b\] \d$/);
});
test("[slow] [EN/FR] quoted 'title' 9", async (t) => {
  await t.test(`sub ${label}`, () => {});
});
test('plain' + ' joined 9', () => assert.ok(1 / 2 / 9 < 1));
test.skip('skipped 9', () => {});

// Spec: see chapter 10 of the old manual
test(`${label} title 10`, () => {
  assert.match("it's [a/b] 9", /[/'"`(]\/b\] \d$/);
});
test("[slow] [EN/FR] quoted 'title' 10", async (t) => {
  await t.test(`sub ${label}`, () => {});
});
test('plain' + ' joined 10', () => assert.ok(1 / 2 / 10 < 1));
test.skip('skipped 10', () => {});
