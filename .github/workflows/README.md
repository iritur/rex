# Workflows

One workflow, and it is the gate: `ci.yml` opens on every pull request, runs
`bazel test //...`, and is the same command a session runs before asking for
review — so "passed locally" and "passed in the gate" are one statement.

There is no scheduled workflow, on purpose. The two things a nightly would run
— the smoke test and the claims — need a compiler and numbers no machine of
this project has, and a schedule whose subject cannot run is a red cross being
trained to be ignored. F learned that twice; `docs/sdlc.md` carries the
reason and the shape the first nightly must take when it is added (a job that
`needs` every other job, runs `if: always()`, and holds `issues: write`).
`rx lint schedules` holds any scheduled workflow to that shape.
