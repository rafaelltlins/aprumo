// Package javascript is the JavaScript and TypeScript adapter: it finds tests
// in source files by reading test calls, reads their requirement links from
// "// Spec:" comments and titles, and ties JUnit XML entries of Node's own
// runner, Vitest and Jest to those tests. It never runs Node.js or any code of
// the audited repository.
package javascript
