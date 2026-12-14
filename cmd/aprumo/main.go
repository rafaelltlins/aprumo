// Command aprumo audits a repository that uses GitHub Spec Kit and fails when
// spec, tasks, tests and code drift apart. See contracts/cli.md in specs/001.
package main

import "os"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
