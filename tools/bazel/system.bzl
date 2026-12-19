# SPDX-License-Identifier: Apache-2.0 OR MIT

"""System programs the build runs but cannot fetch: QEMU above all.

Rattle asks for `gcc` and Bazelisk on the machine and fetches the rest. QEMU
is of the first kind: it emulates a processor, and a build that downloaded its
own emulator would be measuring the emulator it happened to get. So it is a
prerequisite, `rx doctor` names the version it found, and this rule only makes
what the machine has into a target.
"""

def _system_tool_impl(rctx):
    path = rctx.attr.path if rctx.attr.path else rctx.which(rctx.attr.tool)
    if path == None:
        fail("%s is not on this machine's PATH, and no boot can run without it. Install it; `rx doctor` says what else is missing." % rctx.attr.tool)
    # Bazel 9's `which` hands back a path object, and only the string it names
    # is what startswith and the wrapper below can use.
    path = str(path)
    if not path.startswith("/"):
        path = str(rctx.path(path))
    rctx.file("BUILD.bazel", """exports_files(["tool"])
filegroup(name = "%s", srcs = [":tool"], visibility = ["//visibility:public"])
""" % rctx.attr.tool)
    # A shell wrapper, so the program runs from where the machine keeps it
    # and finds its own data files beside it.
    rctx.file("tool", """#!/bin/sh
exec '%s' "$@"
""" % path, executable = True)

system_tool = repository_rule(
    implementation = _system_tool_impl,
    local = True,
    configure = True,
    doc = "Makes a program on the machine into a target that runs it.",
    attrs = {
        "path": attr.string(doc = "The program's absolute path, when the machine keeps it off PATH."),
        "tool": attr.string(mandatory = True),
    },
)
