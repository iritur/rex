---
id: 0002
status: done         # draft | in-progress | done | abandoned
spec: ./spec.md
---

# Plan: Starlark where it suffices, Go for file contents

## Files

```
docs/rfc/0002-starlark-first-go-for-contents.md   the decision, recorded
tools/bazel/crates.bzl            the layer rules, refusing at load time
tools/bazel/lint.bzl              a check as a Bazel test
tools/rx/cmd/rx/main.go           the one tool, and its exit-status contract
tools/rx/internal/policy/         the checks that read the tree
```

## Order

1. The line between the two languages, stated as one sentence a person can
   hold: contents versus graph. Everything else follows from it.
2. The rules in Starlark, because they must refuse at load time to be rules.
3. `rx` in Go, for exactly what Starlark cannot do.
4. The RFC, so the decision outlives the conversation that made it.

## Proof

```
bazel test //tools/bazel:all
go test ./tools/rx/...
```

## Risks

The known risk is drift: a check written in Go that is really a question about
the graph, or a rule written in Starlark that quietly wants a file's contents.
The RFC's reversal section is the drift's detector, and review pass 2 is its
enforcement.
