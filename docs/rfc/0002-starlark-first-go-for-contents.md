# RFC 0002: Starlark wherever it can do the job, and Go for what reads a file

- Status: accepted
- Date: 2026-12-19
- Affects: everything under `tools/`: `tools/bazel/` (Starlark) and
  `tools/rx/` (Go); `CONTRIBUTING.md`; every rule that writes a test's script

## Decision

Development scripting is written in Starlark first. Where Starlark cannot do
the job, it is written in Go, as part of one tool, `rx`. Nothing is written in
Bash or Python, and no script file in either language is in the tree.

The line between the two is one a person can hold in their head: **if it needs
the contents of a file it is `rx`; if it needs the dependency graph it is a
BUILD file.** The build graph, the toolchains, what depends on what and what is
proved when: Bazel's, and `rx` never repeats it. Whether a construct is a
source of nondeterminism, whether a registry number is cited and does not
exist, how far a port has come, whether this machine can build the tree: these
read files, and they are `rx`.

## Context

The request was that development scripting be in Mojo or Go, whichever fitted,
and Bazel beside it. Then the question that decided this record: if Starlark is
sufficient, remove Go.

Starlark is sufficient for everything about the build graph, and that is not a
small everything: Rattle's whole proof pipeline exists only as Bazel rules, so
a verified build *is* a Bazel build, and the rules that hold rex to its policy
are Starlark because they must refuse at load time (RFC 0003).

Starlark cannot read the contents of a file while a BUILD file loads. It has no
regular expressions and no TOML or YAML reader, and a Bazel `glob` does not
cross a package boundary. A lint that must say whether `HashMap` appears
outside a comment cannot be written in it at all. So Go stays, and only for
that.

Mojo was set aside without a trial: nothing in the toolchain uses it, and a
third language to build one tool would have been a cost with nothing bought.

## Consequences

One tool answers every question that reads a file, and its exit status means
the same thing everywhere: 0 pass, 1 a check failed, 2 a wrong call, 3 blocked
because something the stage needs is not there.

The tree has no shell script of its own. It does have two places where Starlark
writes a `#!/bin/sh` file at analysis time (`tools/bazel/tests.bzl`, and the
QEMU wrapper of `system.bzl`), because a Bazel test is an executable and the
smallest honest one is three lines of shell. Those lines are written by
Starlark, in one place each, and are read by nobody as a script.

A rule that lives in Starlark and a check that lives in Go can disagree about
the policy. Where both exist they read one file: `tools/policy/trusted.bzl` is
read by the rules at load time and by `rx lint frame` from the source tree.

## What would reverse this

The day Bazel lets a BUILD file read a source file's contents at load time,
the checks that only need a file's text move into Starlark and `rx` keeps the
commands that need a parser or a regular expression.

The day `rx` grows a second opinion about what depends on what, this record
has been broken and the graph has two truths; the fix is to delete one, not to
reconcile them.
