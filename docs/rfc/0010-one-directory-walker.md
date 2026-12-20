# RFC 0010: One directory walker, and it says where to look

- Status: accepted
- Date: 2026-12-19
- Affects: `tools/rx/internal/base/repo.go`, every check in
  `tools/rx/internal/policy/`, `tools/bazel/lint.bzl`, `tools/rx/lint/`

## Decision

`rx` walks the tree with one walker (`base.Repo.Walk`), every check reads what
it walked, and the walker is told **where to look** rather than where not to.

- The system's source is whatever has a source extension under the three
  layers, `kernel/`, `user/` and `host/` (RFC 0001). Anything with a source
  extension anywhere else is a finding, not a skip.
- What is not read is one list, and it is short because it has to be: the
  version-control directories, the build output, the Bazel convenience links,
  the caches.
- A check that cannot find a checkout **fails**. It never passes for having
  seen nothing: `rx` exits 3 and a test that ran it is red.

A whole-tree check cannot be handed its files through Bazel's runfiles. A
`glob` does not cross a package boundary and every crate is a package, so a
check given the root's `glob` would have seen no crate at all, and passed. So
the test asks for one file by name, the repository's `MODULE.bazel`; in the
runfiles that is a link to the real file; `rx` follows it back to the checkout
and walks that. The test is `local` and never cached, which is the price: it
runs every time it is asked for.

## Context

F wrote five directory walkers and four of them forgot a directory. The ones
that forgot `.claude` reported their findings against four other checkouts
(F's own words, in its CLAUDE.md). A denylist is a promise to remember every
future directory; an allowlist is a fact about the present one.

The runfiles failure is the same failure in Bazel's shape. It was found before
it could pass silently, by asking what a check would see if it were handed a
glob from the root package: nothing, green.

## Consequences

A new directory is covered by default if it is a layer and flagged by default
if it holds source and is not one. Neither outcome depends on anybody
remembering it.

The lint tests are the slowest tests in `bazel test //...` after the first
run, because seventeen of them walk the tree and none of them is cached. On a
tree of this size that is a second each.

A check that needs Bazel's view of the graph is in the wrong place: it belongs
in a BUILD file, where the graph is (RFC 0002).

## What would reverse this

The day Bazel can declare a whole tree as one test's inputs across package
boundaries, the checks declare their inputs, the tests stop being `local`, and
this record's third paragraph is obsolete. The first two do not reverse.

**Read 2026-12-20:** one walker, every whole-tree check reading the checkout
through it, exit 3 when nothing is found — exercised by seventeen lint tests
and the runfiles discovery in every Bazel-run gate.
