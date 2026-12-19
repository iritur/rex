# Decisions

An RFC is a decision with its reasons attached: what was decided, what was
true at the time, what it costs, and what would show it wrong. It is the record
a later reader consults to disagree well.

`docs/rfc/NNNN-words.md`, numbered from 0001, and a number is never reused
(RFC 0009). The first line is `# RFC NNNN: Title`; `rx lint registries` reads
it and fails on a file whose name and title disagree. Copy `0000-template.md`.
A decision of F's, the system rex is a rewrite of, is cited as `F's RFC NNNN`
and lives in F's tree.

## The first eleven

| no.   | decides                                                       | status   |
|-------|---------------------------------------------------------------|----------|
| 0001  | The names `rex` and `rx`, and the three directories that are the layers | accepted |
| 0002  | Starlark wherever it can do the job; Go, in `rx`, for what reads a file | accepted |
| 0003  | The trusted base is a registry every rule reads at load time  | draft    |
| 0004  | One file pins the toolchain, and `rx doctor` holds a machine to it | draft |
| 0005  | The dialect first, and contracts after                       | draft    |
| 0006  | One verdict replaces Kani and Verus                           | draft    |
| 0007  | Bare metal in three steps, and no boot before the first      | draft    |
| 0008  | Determinism kept, with F's list and one door                 | draft    |
| 0009  | A registry number belongs to the tree that reached main first | draft   |
| 0010  | One directory walker, told where to look rather than where not to | draft |
| 0011  | A second architecture is owed, not forbidden                 | draft    |

The first two were decided by the project's owner on 2026-12-19. The other nine
were written with the infrastructure that puts them into practice and are
**drafts until they are read**: each says what it costs and what would reverse
it, which is what a reader needs to accept it or to send it back.

## What a draft owes

A draft is in force while it is a draft, because the tree is built to it. That
is a fact about the tree and not a decision: accepting or reversing a draft is
its own commit, and reversing one changes what the tree is built to.
