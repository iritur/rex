# SPDX-License-Identifier: Apache-2.0 OR MIT

"""rex's crates: Rattle's rules, held to what `tools/policy/trusted.bzl` permits.

The policy is enforced where the build answers, at load time, so a crate that
breaks it cannot be built at all, by anybody, for any target. That is the same
standing F gave `unsafe_code = "forbid"` at its workspace root, and for the
same reason: a rule kept by a lint somebody has to run is a rule somebody
forgets to run. `rx lint frame` still reads the sources, because a build file
cannot see an `asm fn` written inside one.

The directories are half of the policy. `kernel/` is the frame and the
libraries it links, `user/` the components above it, and `host/` the programs
that run on the build machine; which of the three a crate stands in says what
it may depend on, and `dependency_problem` refuses a crate that reaches above
its layer.

Each decision is a function that returns its reason, so that crates_test.bzl
can show every one of them refusing. A policy that has never refused anything
is indistinguishable from one that cannot.
"""

load("@rattle//bazel:rules.bzl", _rattle_binary = "rattle_binary", _rattle_library = "rattle_library", _rattle_test = "rattle_test")
load("//tools/policy:trusted.bzl", "TRUSTED")

# What a verdict does not cover, as attributes of a rule.
_UNPROVED = "proved = False"

# The crates of Rattle's own library, by the names a program gives them.
_LIBRARY = ["core", "alloc", "std", "os", "heap", "access", "arena", "bump", "global"]

def is_trusted(package, trusted = TRUSTED):
    """Whether a package is in the trusted base, or below one that is."""
    for allowed in trusted.packages:
        if package == allowed or package.startswith(allowed + "/"):
            return True
    return False

def escape(where, package, kwargs, trusted = TRUSTED):
    """Why a rule breaks the trusted base, or None when it keeps to it."""
    escapes = []
    if kwargs.get("proved", True) == False:
        escapes.append(_UNPROVED)
    if kwargs.get("unproved"):
        escapes.append("`unproved`")
    if kwargs.get("axioms"):
        escapes.append("`axioms`")
    if kwargs.get("cc_deps") != None or kwargs.get("rust_deps") != None:
        escapes.append("foreign code")
    if escapes and not is_trusted(package, trusted):
        return "%s sets %s. Only the trusted base may, and %s is not in it: see tools/policy/trusted.bzl and RFC 0003. If a proof will not go through, the answer is a weaker claim or an open goal, never an escape" % (
            where,
            " and ".join(escapes),
            package,
        )

    # The base may hold code no verdict covers; it may not assume what it likes.
    # So an axiom is refused there unless the base lists it, as everywhere else.
    for axiom in kwargs.get("axioms", []):
        if axiom not in trusted.axioms:
            return "%s uses the axiom %s, which tools/policy/trusted.bzl does not list" % (where, axiom)
    return None

def naming_problem(name):
    """Why a crate's name will not do, or None."""
    return None if name.startswith("rx_") else ":%s is a crate, and a crate is named `rx_…`, after the kernel's short form. A program knows a crate by its name alone, so no crate of ours may be mistaken for one of Rattle's" % name

def crate_of(dep):
    """The crate a dependency names: its target's name, up to the first dot."""
    return Label(dep).name.partition(".")[0]

def layer_of(package):
    """The layer a package stands in: kernel, frame, user, host or other."""
    parts = package.split("/")
    if parts[0] == "kernel":
        return "frame" if len(parts) > 1 and parts[1] == "frame" else "kernel"
    if parts[0] == "user" or parts[0] == "host":
        return parts[0]
    return "other"

# What each layer may name. A kernel library names only kernel libraries, so
# nothing below the frame can pull something above it in. The frame is the one
# crate below a component that names one, and that is F's own design (its RFC
# 0008): the frame links the components it routes into being, for `routing` and
# never for `policy`. `host` may name the frame, because a program on the build
# machine is where the frame's pure logic is tested. Nothing that boots names
# `host`.
_ABOVE = {
    "kernel": ["kernel"],
    "frame": ["kernel", "user"],
    "user": ["kernel", "user"],
    "host": ["kernel", "frame", "user", "host"],
    "other": ["kernel", "frame", "user", "host", "other"],
}

def dependency_problem(name, deps, package):
    """Why a crate's dependencies will not do, or None.

    `package` is the directory the crate is declared in, which is what says
    which layer it is in.
    """
    layer = layer_of(package)
    for dep in deps:
        crate = crate_of(dep)
        if not crate.startswith("rx_") and crate not in _LIBRARY:
            return "%s depends on %s, which is neither a rex crate (`rx_…`) nor one of Rattle's libraries. Nothing else enters a program" % (name, dep)
        if crate.startswith("rx_") and not str(dep).startswith("@"):
            of = layer_of(Label(dep).package)
            if of not in _ABOVE[layer]:
                return "%s is in the %s layer and depends on %s, which is above it. A library in kernel/ names only kernel/; a component in user/ names kernel/ and user/; only the frame and a program in host/ name the frame, and nothing that boots names host/" % (name, layer, dep)
    return None

def _held(name, kwargs):
    package = "//" + native.package_name()
    reason = escape("%s:%s" % (package, name), package, kwargs)
    if reason != None:
        fail(reason)

def _dependencies(name, deps):
    reason = dependency_problem(name, deps, native.package_name())
    if reason != None:
        fail(reason)

def rx_library(name, deps = [], test_deps = [], **kwargs):
    """A crate that others may depend on, in Rattle, with its proofs checked.

    It is `@rattle//bazel:rules.bzl`'s `rattle_library` with rex's rules read
    at load time: the name starts with `rx_`, every dependency is a rex crate
    of its layer or below, or Rattle's library, and nothing outside the trusted
    base escapes a verdict. `test_deps` are the crates only its `#[cfg(test)]`
    modules name — F's dev-dependencies — and they hold to the same layer rule,
    because a test a layer may not call at run time it may not call at all.
    """
    reason = naming_problem(name)
    if reason != None:
        fail(reason)
    _held(name, kwargs)
    _dependencies(name, deps)
    _dependencies(name, test_deps)
    _rattle_library(name = name, deps = deps, test_deps = test_deps, **kwargs)

def rx_binary(name, deps = [], test_deps = [], **kwargs):
    """A crate with a `main`, linked into an executable, with its verdict."""
    reason = naming_problem(name)
    if reason != None:
        fail(reason)
    _held(name, kwargs)
    _dependencies(name, deps)
    _dependencies(name, test_deps)
    _rattle_binary(name = name, deps = deps, test_deps = test_deps, **kwargs)

def rx_test(name, crate, **kwargs):
    """Runs a crate's `#[test]` functions. Each is proved like any other function."""
    _held(name, kwargs)
    _rattle_test(name = name, crate = crate, **kwargs)
