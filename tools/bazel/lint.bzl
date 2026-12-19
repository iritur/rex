# SPDX-License-Identifier: Apache-2.0 OR MIT

"""A policy check as a test: `bazel test //tools/rx/lint:determinism`.

`rx lint NAME` is the check; this rule makes it a target, so that
`bazel test //...` runs it and a session cannot forget to.

The check reads the checkout itself, and the rule says so rather than
pretending otherwise. A whole-tree check cannot be fed its files through
Bazel's runfiles: a `glob` does not cross a package boundary and every crate
is a package, so a check handed the root's glob would see no crate at all,
and pass. (F's walkers had the same failure in another shape: the ones that
forgot `.claude` reported against four other checkouts.)

So the test asks for one file by name, the repository's MODULE.bazel. In the
runfiles that is a link to the real file; `rx` follows it back to the
checkout and walks that. The price is that Bazel cannot know which change
should re-run the check, so the test is `local` and never cached: it runs
every time it is asked for. The gain is that it can never pass for having
seen nothing: `rx` exits 3, and the test fails, when it cannot find a
checkout.
"""

load("//tools/bazel:tests.bzl", "rx_status_test")

def rx_lint(name, command):
    """Runs `rx COMMAND` as a test.

    Args:
      name: the target's name, which is the check's without `lint-`.
      command: what follows `rx` on its command line, such as `lint determinism`.
    """
    rx_status_test(
        name = name,
        arguments = command.split(" "),
        # The one file: a link back to the checkout, as the module docstring says.
        data = ["//:MODULE.bazel"],
        program = "//tools/rx/cmd/rx",
        size = "small",
        status = 0,
        # Unsandboxed, so that it may read the checkout; and never cached, so
        # that a change Bazel cannot see still reaches it.
        tags = ["local", "no-cache"],
    )
