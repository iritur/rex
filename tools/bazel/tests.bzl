# SPDX-License-Identifier: Apache-2.0 OR MIT

"""Tests that run a program on a machine and read its exit status.

Rattle's own `tests/defs.bzl` has the rules it tests the compiler with. These
are rex's, and they carry F's contract with the emulator, unchanged so that
every number F published about a boot keeps its meaning: the machine, its
exit device, and which status says what.

A test that fails says what it saw. What the program wrote is kept under the
test's undeclared outputs, which `bazel test` does not print, so a test whose
status is not the one it asked for prints it there, before `exited with N`.
A test that passes prints that line and nothing else: the serial log is what
a trace compares, and none of it is mixed into the test's own output.
"""

# How much of the serial log a boot that did not end as asked shows. The end
# is where an image says why it refused or what it was doing when it panicked.
SERIAL_TAIL = 40

# F's exit device: a write to port 0xf4 ends the machine, and QEMU reports
# the byte shifted left with a 1 in its lowest bit. `kernel/entry/exit.S`
# writes the byte; these are what QEMU then gives the shell.
SUCCESS = 33
FAILURE = 35
PANIC = 37

# The machine every boot of F ran on, as `xtask` wrote it. A test that needs
# another takes it as an attribute and says why beside the target.
MACHINE = [
    "-machine",
    "q35,kernel-irqchip=split",
    "-device",
    "intel-iommu,intremap=on",
    "-smp",
    "2,sockets=1,cores=2,threads=1",
    "-m",
    "128M",
    "-display",
    "none",
    "-net",
    "none",
    "-no-reboot",
    "-device",
    "isa-debug-exit,iobase=0xf4,iosize=0x04",
]

def _script(ctx, text, files):
    script = ctx.actions.declare_file(ctx.label.name + ".sh")
    ctx.actions.write(script, "#!/bin/sh\n" + text, is_executable = True)
    return [DefaultInfo(executable = script, runfiles = ctx.runfiles(files))]

def _status_test_impl(ctx):
    program = ctx.executable.program
    text = """
{variables}{program} {arguments} < /dev/null > "$TEST_UNDECLARED_OUTPUTS_DIR/output.txt"
status=$?
if [ "$status" -ne {status} ]; then
  echo "--- output.txt ---"
  cat "$TEST_UNDECLARED_OUTPUTS_DIR/output.txt"
fi
echo "exited with $status"
[ "$status" -eq {status} ]
""".format(
        variables = "".join(["%s='%s' " % it for it in ctx.attr.variables.items()]),
        program = program.short_path,
        arguments = " ".join(["'%s'" % word for word in ctx.attr.arguments]),
        status = ctx.attr.status,
    )
    return _script(ctx, text, [program] + ctx.files.data)

rx_status_test = rule(
    doc = "Runs a program and passes when its exit status is `status`. " +
          "What the program writes to its output is kept in `output.txt` under the test's undeclared outputs, and the test prints it when the status is not `status`.",
    implementation = _status_test_impl,
    test = True,
    attrs = {
        "arguments": attr.string_list(doc = "The program's arguments."),
        "data": attr.label_list(allow_files = True, doc = "Files it reads, by their runfiles path."),
        "program": attr.label(executable = True, cfg = "target", mandatory = True),
        "status": attr.int(mandatory = True, doc = "The exit status that passes. 33 is a boot that reached its end."),
        "variables": attr.string_dict(doc = "Environment variables, set for the program alone."),
    },
)

def _boot_test_impl(ctx):
    if ctx.attr.status not in [SUCCESS, FAILURE, PANIC]:
        fail("a boot ends by the exit device with 33, 35 or 37, and a test that asks for %d is asking a QEMU that never exits" % ctx.attr.status)

    qemu = ctx.executable._qemu
    words = [qemu.short_path] + MACHINE
    words += ["-kernel", ctx.file.image.short_path]
    if ctx.file.initrd:
        words += ["-initrd", ctx.file.initrd.short_path]
    words += ctx.attr.qemu_args

    # The serial line is the boot log, and it is what a trace compares, so it
    # is kept beside the test's own output and never mixed into it. A boot
    # that did not end as asked prints the end of it anyway: the status says
    # that the image refused, and the log is where it said what. QEMU's own
    # complaints go to a file for the same reason; a loader that refuses the
    # image writes nothing to the serial line.
    text = """
{variables}mkdir -p "$TEST_UNDECLARED_OUTPUTS_DIR"
{qemu} -serial file:"$TEST_UNDECLARED_OUTPUTS_DIR/serial.log" < /dev/null > /dev/null 2> "$TEST_UNDECLARED_OUTPUTS_DIR/qemu.log" &
qemu=$!
status=0
wait $qemu || status=$?
if [ "$status" -ne {status} ]; then
  echo "--- last {tail} lines of serial.log ---"
  tail -n {tail} "$TEST_UNDECLARED_OUTPUTS_DIR/serial.log"
  echo "--- qemu.log ---"
  cat "$TEST_UNDECLARED_OUTPUTS_DIR/qemu.log"
fi
echo "exited with $status"
[ "$status" -eq {status} ]
""".format(
        variables = "".join(["%s='%s' " % it for it in ctx.attr.variables.items()]),
        qemu = " ".join(["'%s'" % word for word in words]),
        status = ctx.attr.status,
        tail = SERIAL_TAIL,
    )
    return _script(ctx, text, [qemu, ctx.file.image] + ctx.files.data)

rx_boot_test = rule(
    doc = "Boots an image in QEMU on F's machine and passes when the exit device says `status`: 33 that it reached its end, 35 that it refused, 37 that it panicked. " +
          "The serial line is kept in `serial.log` under the test's undeclared outputs, and the test prints its last 40 lines when the status is not `status`.",
    implementation = _boot_test_impl,
    test = True,
    attrs = {
        "_qemu": attr.label(default = "@system_qemu//:qemu-system-x86_64", executable = True, cfg = "exec"),
        "data": attr.label_list(allow_files = True, doc = "Other files the machine is handed, such as component files."),
        "image": attr.label(allow_single_file = True, mandatory = True, doc = "The image QEMU's own loader starts: a 32-bit ELF container, as Multiboot 1 needs."),
        "initrd": attr.label(allow_single_file = True, doc = "The boot module the loader hands the kernel."),
        "qemu_args": attr.string_list(doc = "More of QEMU's own arguments, after the machine's. A device a test needs goes here, beside the test that needs it."),
        "status": attr.int(default = SUCCESS, doc = "The exit status that passes."),
        "variables": attr.string_dict(doc = "Environment variables, set for QEMU alone."),
    },
)
