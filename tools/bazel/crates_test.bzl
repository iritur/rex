# SPDX-License-Identifier: Apache-2.0 OR MIT

"""Every refusal of crates.bzl, shown refusing, and shown keeping quiet.

A refusal that cannot be shown to fire is a comment. Each case here is a crate
that broke a rule in a probe against the real build before it became a case.
"""

load("@bazel_skylib//lib:unittest.bzl", "asserts", "unittest")
load(":crates.bzl", "crate_of", "dependency_problem", "escape", "is_trusted", "layer_of", "naming_problem")

_BASE = struct(packages = ["//kernel/entry"], axioms = [])

def _escape_test(ctx):
    env = unittest.begin(ctx)

    # What every crate of rex may do.
    asserts.equals(env, None, escape("//kernel/abi:rx_abi", "//kernel/abi", {}), "an ordinary crate")
    asserts.equals(env, None, escape("//kernel/abi:rx_abi", "//kernel/abi", {"proved": True, "axioms": []}), "saying what is default")
    asserts.equals(env, None, escape("//kernel/abi:rx_abi", "//kernel/abi", {"deps": ["//kernel/env:rx_env"]}), "depending on a crate")

    # What only the trusted base may do.
    asserts.equals(
        env,
        "//kernel/abi:rx_abi sets proved = False. Only the trusted base may, and //kernel/abi is not in it: see tools/policy/trusted.bzl and RFC 0003. If a proof will not go through, the answer is a weaker claim or an open goal, never an escape",
        escape("//kernel/abi:rx_abi", "//kernel/abi", {"proved": False}),
        "an unproved crate",
    )
    asserts.true(env, escape("//kernel/abi:rx_abi", "//kernel/abi", {"unproved": ["ring-unproved"]}) != None, "an unproved module")
    asserts.true(env, escape("//kernel/abi:rx_abi", "//kernel/abi", {"axioms": ["Prim.Axiom.lem"]}) != None, "an axiom")
    asserts.true(env, escape("//kernel/abi:rx_abi", "//kernel/abi", {"cc_deps": []}) != None, "foreign code from C")
    asserts.true(env, escape("//kernel/abi:rx_abi", "//kernel/abi", {"rust_deps": []}) != None, "foreign code from Rust")

    # The trusted base, and a package below one of its entries.
    asserts.equals(env, None, escape("//kernel/entry:rx_entry", "//kernel/entry", {"proved": False}, _BASE), "the base may")
    asserts.equals(env, None, escape("//kernel/entry/boot:rx_boot", "//kernel/entry/boot", {"proved": False}, _BASE), "and so may a package below it")
    asserts.true(env, escape("//kernel/entryway:rx_x", "//kernel/entryway", {"proved": False}, _BASE) != None, "a prefix is not a parent")

    # An axiom the base does not list is refused there too.
    asserts.true(env, escape("//kernel/entry:rx_entry", "//kernel/entry", {"axioms": ["Prim.Axiom.lem"]}, _BASE) != None, "an unlisted axiom")

    return unittest.end(env)

def _naming_test(ctx):
    env = unittest.begin(ctx)
    asserts.equals(env, None, naming_problem("rx_abi"), "a crate of ours")
    asserts.equals(env, None, naming_problem("rx_kernel"), "another")
    asserts.true(env, naming_problem("abi") != None, "no prefix")
    asserts.true(env, naming_problem("core") != None, "a library's name")
    asserts.true(env, naming_problem("RX_ABI") != None, "a prefix that differs in case")
    return unittest.end(env)

def _dependency_test(ctx):
    env = unittest.begin(ctx)

    # What a crate may name at all.
    asserts.equals(env, None, dependency_problem("rx_env", ["//kernel/abi:rx_abi"], "kernel/env"), "a rex crate")
    asserts.equals(env, None, dependency_problem("rx_abi", ["@rattle//library/std"], "kernel/abi"), "Rattle's library")
    asserts.equals(env, None, dependency_problem("rx_abi", ["@rattle//library/std", "@rattle//library/core"], "kernel/abi"), "both of them")
    asserts.true(env, dependency_problem("rx_abi", ["//third_party/harfrust:harfrust"], "kernel/abi") != None, "an import by path")
    asserts.true(env, dependency_problem("rx_abi", ["@some_registry//crate"], "kernel/abi") != None, "a crate from elsewhere")

    # The layers, each naming what is below it.
    asserts.equals(env, None, dependency_problem("rx_zone", ["//kernel/abi:rx_abi", "//kernel/blob:rx_blob"], "kernel/zone"), "a kernel library names kernel libraries")
    asserts.equals(env, None, dependency_problem("rx_panel", ["//kernel/ring:rx_ring", "//user/init:rx_init"], "user/panel"), "a component names kernel libraries and components")
    asserts.equals(env, None, dependency_problem("rx_kernel", ["//kernel/ring:rx_ring", "//user/panel:rx_panel"], "kernel/frame"), "the frame names components")
    asserts.equals(env, None, dependency_problem("rx_sim", ["//kernel/frame:rx_kernel", "//host/bench:rx_bench"], "host/sim"), "a host program names anything")
    asserts.equals(env, None, dependency_problem("rx_smoke_b", ["//tools/smoke/a:rx_smoke_a"], "tools/smoke/b"), "a crate outside the layers")

    # And each refusing what is above it.
    asserts.true(env, dependency_problem("rx_ring", ["//kernel/frame:rx_kernel"], "kernel/ring") != None, "a kernel library names the frame")
    asserts.true(env, dependency_problem("rx_ring", ["//user/panel:rx_panel"], "kernel/ring") != None, "a kernel library names a component")
    asserts.true(env, dependency_problem("rx_panel", ["//kernel/frame:rx_kernel"], "user/panel") != None, "a component names the frame")
    asserts.true(env, dependency_problem("rx_panel", ["//host/bench:rx_bench"], "user/panel") != None, "a component names a host program")
    asserts.true(env, dependency_problem("rx_kernel", ["//host/sim:rx_sim"], "kernel/frame") != None, "the frame names a host program")
    asserts.true(env, dependency_problem("rx_env", ["//user/init:rx_init"], "kernel/env") != None, "the leaf with no edge at all")

    # A helper target is still its crate.
    asserts.equals(env, "rx_env", crate_of("//kernel/env:rx_env.tests"), "a test target")
    asserts.equals(env, "std", crate_of("@rattle//library/std"), "a library")
    return unittest.end(env)

def _layer_test(ctx):
    env = unittest.begin(ctx)
    asserts.equals(env, "kernel", layer_of("kernel/abi"), "a kernel library")
    asserts.equals(env, "kernel", layer_of("kernel/entry/boot"), "the trusted base, a package in kernel/")
    asserts.equals(env, "frame", layer_of("kernel/frame"), "the frame")
    asserts.equals(env, "user", layer_of("user/virtio_blk"), "a component")
    asserts.equals(env, "host", layer_of("host/sim"), "a host program")
    asserts.equals(env, "other", layer_of("tools/smoke/a"), "a crate outside the layers")
    asserts.equals(env, "other", layer_of(""), "the root")

    # A directory is a layer only at the top: a crate's own `src/kernel/` is
    # not a layer, because only a package begins at the root.
    asserts.equals(env, "other", layer_of("tools/smoke/kernel"), "a kernel/ that is not the first directory")
    return unittest.end(env)

def _trusted_test(ctx):
    env = unittest.begin(ctx)
    asserts.true(env, is_trusted("//kernel/entry"), "the base")
    asserts.true(env, is_trusted("//kernel/entry/boot"), "a package below it")
    asserts.false(env, is_trusted("//kernel/frame"), "the frame is proved like any other crate")
    asserts.false(env, is_trusted("//kernel/abi"), "an ordinary crate")
    asserts.false(env, is_trusted("//kernel/entryway"), "a prefix is not a parent")
    return unittest.end(env)

# Each test is a rule, and a rule is defined while the file loads.
escape_test = unittest.make(_escape_test)
naming_test = unittest.make(_naming_test)
dependency_test = unittest.make(_dependency_test)
layer_test = unittest.make(_layer_test)
trusted_test = unittest.make(_trusted_test)

def crates_test_suite():
    unittest.suite(
        "crates_tests",
        escape_test,
        naming_test,
        dependency_test,
        layer_test,
        trusted_test,
    )
