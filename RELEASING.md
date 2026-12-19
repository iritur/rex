# Releasing

There is no release, and there will not be one for a while. This file exists
so that the first one is made on purpose.

## Why there is none

A release of an operating system is an image that boots, with the claims it
makes about itself measured on a machine named beside them. rex has no image
that boots from Rattle code (RFC 0007) and no claim that has measured
anything of rex (`records/claims/`). A tag today would name a tree that does
neither.

## The contract for the first one

When there is a release, it is a tag on a commit for which all of this is
true, and the release notes say where each was observed:

1. `bazel test //...` is green on a machine named in the notes, with the
   compiler's sum in `tools/toolchain/rattle.lock` equal to the one the notes
   name.
2. `bazel test //tools/smoke:smoke` is green on that machine: the toolchain
   proved what it is asked to prove.
3. A boot test passes against the image in the release, on F's machine, with
   the serial log in the notes.
4. Every gating claim (`records/claims/`, status `gating`) has a run on that
   machine within its bounds, and every claim outside its bounds is named in
   the notes rather than left out.
5. Every path in the archive is at most 100 bytes, so `tar` writes it without
   an extension header (`rx lint paths` exists for this).
6. `NOTICE.md` is in the archive, and it names everything the image links that
   is not ours: Rattle's library and its own notice first.

## What a release contains

Decided at the first one, with the manifest it ships (`TODO.md`, X3 and X4).
What is known: the image, the component files, the manifest that names them,
the claims with their runs, and `NOTICE.md`.

## A toolchain bump is not a release

Bumping `tools/toolchain/pin.toml` is its own commit, followed by a full
re-run of the claims (RFC 0004). A release is tagged on a commit whose numbers
were all measured on one compiler, and the lock says which.
