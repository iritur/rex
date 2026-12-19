# Claims registry

Every number this project publishes about itself is registered here before it
exists: the target, the threshold, the workload that would produce it, the
machine the workload needs, and a reproduction command. A claim without those
is an anecdote, and this directory is the anecdote filter. The form is F's
(`claims/README.md` in F's tree), and so are the thirty-seven entries.

## What an inherited claim is

Every entry here is inherited from F, taken at F's commit `773b4f4e`
(2026-10-04). The number, the name, the statement, the metrics, the thresholds
and the diagnosis are F's, kept so that a citation in F's documents — and in
rex's own — still names one entry. Where the inherited text names one of F's
decisions, it is written `F's RFC NNNN`, because a bare `RFC NNNN` in this tree
numbers rex's own (`docs/rfc/`).

An inherited claim is a **target on record** and nothing more. It is not a
measurement, it has no history, and it gates nothing. rex has built nothing the
claims are about: there is no workload of rex, no image, and no machine that
could run one. Each file says so in its header, and `rx claim <name>` prints it
rather than a number.

## Status

All thirty-seven entries are `pending`, including the twenty-two F carried as
`gating`.

`gating` means the build fails when a workload in this tree prints a number
outside its bounds. rex has no workload, so a gating row here would be a gate
over nothing — green forever for the worst reason. `tracked` means a series is
being recorded; rex records no series. Both statuses describe something rex
does not have, so `pending` is the only honest value for any inherited entry.
F's status is kept in each file's header comment, because it is evidence about
what F defended and worth keeping.

A status moves when a workload of rex runs the claim, on a machine that can
defend the number, and the owner of the epoch that landed the workload says so
in the same change. The count-versus-time argument F used to decide which
claims gate on an ordinary machine does not transfer: it was about F's workloads,
and rex has none yet. Each claim is re-decided when its workload lands.

## The machine

`runner-class-A.md`, beside this file. Every claim's `[hardware]` block names a
runner class, and this directory's rule is F's: **no measurement may be recorded
on a machine that cannot defend it.** This development machine cannot: it is
below even Rattle's bootstrap requirement, and a timing taken here measures the
emulator and the laptop together. `rx claim <name>` exits 3 today for exactly
this reason, and that is the command working.

The environment variable — F's `F_ENVIRONMENT`, whatever rex's becomes — is an
assertion, not a measurement. Nothing in a tree can tell a class-A machine from
a laptop with the variable set by hand; what the tree can do is refuse
everything else by default and require the record of how each reservation
component was obtained to travel with the number, as F's RFC 0007 requires.

## Reproduction

Every `[reproduce] command` is an `rx` command — today always
`rx claim <name>` — so a stranger with this checkout and the tool can ask what
a claim wants and be told, in as many words, that nothing measures it yet.
`rx lint reproduce` fails on a command that is not one the tool answers to.

## Baselines

Where F compared against a tuned Linux, the baseline configuration lived in
F's tree as `claims/baselines/<name>/` — seven to nine files that run, applied
and verified by scripts. rex carries no shell, so those directories are not
copied; a claim that compares carries the baseline's name and a note saying
where F kept it, and no `path`. Re-creating a baseline as data, with the tool
that applies and verifies it, is owed with the epoch that owns the workload.
A re-tuned baseline is a new versioned directory, never an edit — F's rule 1,
kept before there is a directory to keep it about.

## Milestones

`milestone` is F's — `M0`–`M5` for F's phase 00 and `E1`–`E3` for its epochs —
kept because the claim's own statement and its owner document cite it. Which
rex epoch owes each claim's workload is `TODO.md`'s to say, and the map is one
direction: a claim's milestone never moves to make a schedule look kept.

## The snapshot

`snapshot.json` beside this file holds the registry as one deterministic
document: number, name, status, milestone, primary metric and thresholds,
sorted by number. `rx claims --snapshot` rewrites it; its bytes are the tool's
and are never hand-edited, which is why this one file carries no licence line —
the tool writes the whole file. `rx lint snapshot` fails while it disagrees
with the directory.

## Adding a claim

Copy the shape of any file here. The name must equal the file name's
(`registries.ParseClaim` refuses otherwise), the statement must say what is
true and at what tail, the threshold is written before there is a number to be
tempted by, and the reproduction command goes through `rx`. Distributions, not
summaries; instructions and joules beside nanoseconds; change-point, not
threshold, for regression detection — F's five rules are kept whole, because
rex inherited the registry to inherit the rules with it.

The numbers `0001`–`0099` are F's inheritance, gaps and all. rex's own claims
begin at `0100` (`docs/rfc/0009` is why a number is never reused).
