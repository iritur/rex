# `runner-class-A` — the machine a claim may be taken on

Every claim in this registry names this class in its `[hardware]` block. The
class is inherited from F, and so is its specification: F's
`claims/runner-class-A.md` is the authoritative page — required capabilities
with a worked example rather than a part number, the firmware settings that
cannot be undone from an operating system, a kernel command line, a recipe per
reservation component, and a checklist a stranger runs before setting the
environment variable. This note is rex's page about the same class, and it is
shorter for one reason: rex has run nothing, so it has nothing to add and
everything to inherit.

## What the class is

A machine on which all four components of a hard-class reservation are
obtained **by partition**, per F's RFC 0007: a physical core with both SMT
siblings held as a unit, a memory-bandwidth allocation, a last-level cache
partition, and pre-faulted huge pages. F's RFC 0007 permits partitioning by
exclusion where hardware cannot partition; that stays a legitimate reservation
and it is not this class. All four by partition is what makes it class-A, and
it is why no desktop part qualifies: Intel dropped CAT from client silicon
after Skylake-X.

## What rex adds today

Nothing, and the addition is the honest part: **no machine of this project is
runner-class-A, and none is close.** The development machine is below even
Rattle's bootstrap requirement (32 GiB; it has half that), so the compiler that
would build a workload to measure does not exist on it. A timing taken here
would measure a laptop and an emulator, which is why `rx claim <name>` exits 3
and says so instead of printing a number.

When rex has a measurement machine, it is specified the way F specified this
one — a file beside this one, capabilities before part numbers — and it gets
its own class name. Reusing this name for whatever hardware is to hand is
exactly how a class decays into a hope, which is the decay the registry exists
to prevent.

## The standing warning

The environment variable is an assertion, not a measurement. Nothing in any
tree can tell a class-A machine from a workstation with the variable set by
hand. What the trees do is fail closed on everything else and require the
record of how each component was obtained — partition or exclusion — to travel
with every number. A number whose record says "by exclusion" for a component
the class requires by partition was not taken here, whatever the variable said.
