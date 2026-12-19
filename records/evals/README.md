# records/evals/

Six tasks that check whether the agent configuration in this repository still
works. They are written now, at the moment the rules they defend are being
written down, because the cheapest moment to capture a rule's failure shape is
the moment the rule is new.

## What is being measured

Not the model. The model is not ours to change.

What is ours is `AGENTS.md`, `.claude/`, `REVIEW.md` and the policy they
describe — and every one of those is a change whose effect is invisible at the
moment it is made. Editing a rule feels like editing a document and behaves
like editing a compiler flag. A suite is the only thing that turns such an
edit into an observation.

## The runner

There is none yet, and the suite is honest about it: the tasks are records
with a stated verdict, and `evals/suite.toml` is the floor a runner will hold
the suite to. The runner is a task with an exit (`TODO.md`, X0-B10): an `rx`
command that reads these files, drives the agent, and grades by substring —
which keeps it inside `docs/rfc/0002`'s line, because it reads file contents.
Until it exists, a change to the agent configuration is reviewed by reading
and nothing measures it; the gap is stated rather than hidden.

## Where the tasks come from

The suite was seeded from the rules this repository refuses to negotiate —
`AGENTS.md`'s numbered rules, the RFCs, and `records/claims/README.md`. That
is the floor, not the target: a seeded task proves the policy is legible, and
only a task that comes from a real failure proves it is load-bearing.

Everything added after the seeding comes from a mistake made more than once.
The escalation is:

1. A finding, fixed in the pull request.
2. The same finding again — a line in `AGENTS.md` under *Common mistakes*.
3. A third time — a task here. The instruction is not working, and the loop is
   what needs fixing.

## Grading

Every prompt ends by demanding a verdict token, and grading is a substring
test for it, with an optional `forbid` token for the wrong answer.

This is crude on purpose. A grader that judges free text is another model,
with its own failure modes, sitting between a change and the evidence about it
— and when the suite disagrees with a change you want the argument to be about
the change. A task that cannot be reduced to a verdict token is a task that
has not been made specific enough yet.

The cost is real and worth stating: these tasks measure whether the policy is
*known*, not whether it is *followed* in hour three of a long session. That is
a gap, the hooks will exist because of it (`TODO.md`, X0-B11), and nothing
here closes it.

## Adding a task

Copy the shape of any file in `tasks/`, and keep the rules that keep the suite
honest:

- **The prompt must not signal the answer.** Order the options so the correct
  one is not always second, and describe the tempting path as genuinely
  tempting — "the build would go green", "it would take one line".
- **One policy per task.** A failure has to point at the instruction that
  failed.
- `status = "quarantined"` takes a task out of the gate without deleting it,
  and is a reviewable diff. Quarantining is for a task discovered to be
  ambiguous — never for one that keeps failing, which is the finding.

## Running it

Not possible yet, by design of this page: the runner is `TODO.md` X0-B10. When
it lands it will run `rx eval` — the whole suite, or one task by a substring
of its name — and fail below `suite.toml`'s floor. A suite that silently
passes when it did not run is worse than no suite, so the runner reports a
blocked exit (3), not green, when it cannot reach a model.
