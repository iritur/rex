---
id: 0002
status: agreed       # draft | agreed | superseded
reviewed_by:         # the project's owner, on 2026-12-19
skills:
---

# Spec: Starlark where it suffices, Go for file contents

One paragraph restating the intent: development scripting is Starlark first;
Go survives only as `rx`, the one tool whose job is reading file contents;
Bash and Python exist nowhere in the tree.

## Behaviour

Observable today: `tools/bazel/*.bzl` refuse at load time what the rules
refuse; `tools/rx/` reads files for the policy checks, the registries, the map
and the machine check; `find` over the tree shows no `.sh` and no `.py`. The
rule's text and its reasoning are `docs/rfc/0002`, accepted.

## Policy applied

This intent is the origin of `AGENTS.md` rule 1 and of `docs/rfc/0002`; the
policy and the intent are the same decision recorded twice, once as a rule and
once as a request with its words kept.

## Not in scope

Choosing Starlark's or Go's style conventions — the formatters decide. And
not deciding whether `rx` grows commands that need no file contents: it does
not, because a command that needs no file contents belongs to Bazel.

## Evidence

`go test ./tools/rx/...` and `bazel test //tools/bazel:all` pass; the tree
holds no script file in any other language. The checks that could catch a
relapse — licensing's SPDX walk, frame's stray-source finding — are tests in
`bazel test //...`.

## Risks and reversal

The reversal is `docs/rfc/0002`'s own: the day Bazel can read a file's
contents at load time, the checks move into Starlark; the day `rx` grows a
second opinion about the dependency graph, one of the two is deleted. The
failure to guard against is a third language arriving by convenience — a
one-line shell script in a workflow that grows into `ops/`. The rule says no,
and `AGENTS.md` rule 14 is its backstop.
