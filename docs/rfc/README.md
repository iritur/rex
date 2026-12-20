# Decisions

An RFC is a decision with its reasons attached: what was decided, what was
true at the time, what it costs, and what would show it wrong. It is the record
a later reader consults to disagree well.

`docs/rfc/NNNN-words.md`, numbered from 0001, and a number is never reused
(RFC 0009). The first line is `# RFC NNNN: Title`; `rx lint registries` reads
it and fails on a file whose name and title disagree. Copy `0000-template.md`.
A decision of F's, the system rex is a rewrite of, is cited as `F's RFC NNNN`
and lives in F's tree.

## The first twelve

| no.   | decides                                                       | status   |
|-------|---------------------------------------------------------------|----------|
| 0001  | The names `rex` and `rx`, and the three directories that are the layers | accepted |
| 0002  | Starlark wherever it can do the job; Go, in `rx`, for what reads a file | accepted |
| 0003  | The trusted base is a registry every rule reads at load time  | accepted |
| 0004  | One file pins the toolchain, and `rx doctor` holds a machine to it | accepted |
| 0005  | The dialect first, and contracts after                       | accepted |
| 0006  | One verdict replaces Kani and Verus                           | accepted |
| 0007  | Bare metal in three steps, and no boot before the first      | accepted |
| 0008  | Determinism kept, with F's list and one door                 | accepted |
| 0009  | A registry number belongs to the tree that reached main first | accepted |
| 0010  | One directory walker, told where to look rather than where not to | accepted |
| 0011  | A second architecture is owed, not forbidden                 | accepted |
| 0012  | A granted region is bytes the caller owns                     | accepted |

The first eleven were accepted on 2026-12-20, each with the night's evidence
recorded in its body — nine of them read against a tree that had already built
to them, two decided by the owner on 2026-12-19. The twelfth was decided by
the owner the same day, on evidence put to the compiler: the first by-hand
price of `ring` showed that what it waited on was not effort but a model. A
record says what it costs and what would reverse it, which is what a reader
needs to accept it or to send it back.

## What a draft owes

A draft is in force while it is a draft, because the tree is built to it. That
is a fact about the tree and not a decision: accepting or reversing a draft is
its own commit, and reversing one changes what the tree is built to.
