# JavaScript and TypeScript result files

Every JUnit file used to test the JavaScript adapter comes from a real run of the runner (spec 004,
RO-005). Two places have them:

- `testdata/fixtures/js-*` and the JavaScript part of `testdata/fixtures/mixed-*`: sample
  repositories, listed here as they are added.
- `internal/javascript/testdata/reports/`: one report per supported runner version, all from the
  invented tests in its `source/` folder.

## Rules

- Never edit a result file by hand to make a test pass. Change the tests, run them again and replace
  the whole file.
- Only these replacements are made, by a script, right after the run:
  - the folder where the tests ran becomes `/repo`, with `/` as the separator of that path;
  - the machine name in `hostname` becomes `machine`;
  - line ends become LF.
- Relative paths stay as the runner wrote them, so the Jest reports, made on Windows, have `\`.
- The tests are invented. Never copy a test, a title or a report from another project.

## Runner reports (`internal/javascript/testdata/reports/`)

All were made on Windows on 2026-12-29. Run the commands in the matching folder of `source/`, with
the runner installed next to it.

| File | Runner | Command |
|---|---|---|
| `node-20.20.2.xml` | Node 20.20.2 | N |
| `node-22.24.0.xml` | Node 22.24.0 | N |
| `node-24.11.1.xml` | Node 24.11.1, the first 24 that names the file | N |
| `node-24.24.0.xml` | Node 24.24.0 | N |
| `node-26.15.1.xml` | Node 26.15.1 | N |
| `vitest-3.2.7.xml` | Vitest 3.2.7 | V |
| `vitest-4.1.12.xml` | Vitest 4.1.12 | V |
| `vitest-5.1.2.xml` | Vitest 5.1.2 | V |
| `jest-29.7.0.xml` | Jest 29.7.0, jest-junit 16.0.0 | J |
| `jest-30.5.2.xml` | Jest 30.5.2, jest-junit 17.0.0 | J |
| `jest-29.7.0-default.xml` | Jest 29.7.0, jest-junit 16.0.0, default settings | D |
| `jest-30.5.2-default.xml` | Jest 30.5.2, jest-junit 17.0.0, default settings | D |

```sh
# N
node --test --test-reporter=junit --test-reporter-destination=node.xml tests/orders.test.mjs tests/other.test.mjs
# V
npx vitest run --reporter=junit --outputFile=TestResults/vitest.xml
# J
npx jest -c jest.config.js
# D
npx jest -c default.config.js
```

The runs end with a failure on purpose: the sources have a failing test. In Node before 24.24 the
test marked `expectFailure` may also fail, because those versions do not know the option.

## Fixtures (`testdata/fixtures/`)

Run in the fixture's folder, with the report renamed to the file listed.

| File | Runner | Command |
|---|---|---|
| `js-node-clean/TestResults/node.xml` | Node 22.24.0 | F |
| `js-node-drift/TestResults/node.xml` | Node 22.24.0 | F |
| `js-skipped/TestResults/node.xml` | Node 22.24.0 | F |
| `js-malformed-link/TestResults/node.xml` | Node 22.24.0 | F |
| `js-commented-out/TestResults/node.xml` | Node 22.24.0 | F |
| `js-adoption/TestResults/node.xml` | Node 22.24.0 | F |
| `js-repeated-title/TestResults/node.xml` | Node 22.24.0 | F |
| `js-repeated-title-files/TestResults/node.xml` | Node 24.24.0 | F |
| `js-hidden-parent/TestResults/node.xml` | Node 22.24.0 | F |
| `js-repeated-title-other-file/TestResults/node.xml` | Node 22.24.0 | F with `tests/checks.mjs` as the only file |
| `js-no-result/TestResults/node.xml` | Node 22.24.0 | F, when the second test was called `accepts a name` |
| `js-compiled/TestResults/compiled.xml` | Node 24.24.0 | F with `"dist/**/*.test.js"`, after `tsc -p .` (TypeScript 5.9.3) |
| `js-compiled/TestResults/source-maps.xml` | Node 24.24.0 | the same, with `--enable-source-maps` |
| `js-vitest/TestResults/vitest.xml` | Vitest 5.1.2 | V |
| `js-partly-skipped/TestResults/vitest.xml` | Vitest 5.1.2 | V |
| `js-expected-failure/TestResults/vitest.xml` | Vitest 5.1.2 | V |
| `js-monorepo/packages/*/TestResults/vitest.xml` | Vitest 5.1.2 | V in each package's folder |
| `js-monorepo-excluded/TestResults/people.xml` | Vitest 5.1.2 | V in `packages/people`, with the report moved to the root |
| `js-jest/TestResults/jest.xml` | Jest 30.5.2, jest-junit 17.0.0 | J |
| `js-jest-default/TestResults/jest.xml` | Jest 30.5.2, jest-junit 17.0.0 | J |
| `js-custom-files/TestResults/node.xml` | Node 22.24.0 | F with `"checks/*.mjs"` |
| `mixed-three-languages/TestResults/node.xml` | Node 22.24.0 | F with `"web/*.test.mjs"` |

`js-link-mismatch`, `js-runtime-title` and `js-link-on-group` have no report: their audits stop
before reading results.

```sh
# F
node --test --test-reporter=junit --test-reporter-destination=TestResults/node.xml "tests/**/*.test.mjs"
```
