# Owners

Every headline claim names the subsystem that owns it, so that a claim is
something a person can be asked about rather than a number that appeared. F
pointed each claim at the section of its design corpus that argues the
sentence; rex's design corpus does not exist yet, so the owner of record here
is this file, and each entry records F's pointer beside the rex crates that
inherit the subsystem. When a rex document takes over the argument, the
claim's `[owner] document` moves to it — that move is a reviewable diff, and
it is how the register is meant to decay into the design.

| claim | name | rex crates that inherit it | F's owner document, section |
|---|---|---|---|
| 0001 | ring-submit-latency | kernel/ring, host/bench | ring-scene-boot.html, 06 |
| 0002 | timer-jitter | kernel/frame, kernel/env | deadline-all-the-way-down.html, 02 |
| 0003 | boot-to-m0 | kernel/entry, kernel/frame | the-long-plan.html, 08 |
| 0004 | buffer-registration-cost | kernel/ring, kernel/frame | fast-path.html, 13 |
| 0005 | driver-restart-blast-radius | kernel/frame, host/sim | fast-path.html, 08 |
| 0006 | driver-restart-latency | kernel/frame, host/sim | fast-path.html, 08 |
| 0007 | snapshot-re-entry-saving | host/sim | proving-ground.html, 05 |
| 0008 | hostile-peer-operations | kernel/ring | proving-ground.html, 08 |
| 0009 | entry-validation-coverage | kernel/abi, kernel/ring | proving-ground.html, 08 |
| 0010 | admission-refusals | kernel/abi, host/sim | deadline-all-the-way-down.html, 01 |
| 0011 | reservation-margin | kernel/abi, host/sim | deadline-all-the-way-down.html, 01 |
| 0012 | deadline-overtake | user/virtio_blk, kernel/frame | deadline-all-the-way-down.html, 02 |
| 0013 | deadline-overtake-latency | user/virtio_blk, kernel/frame | deadline-all-the-way-down.html, 02 |
| 0014 | unmap-churn | kernel/frame | fast-path.html, 13 |
| 0015 | unmap-churn-cost | kernel/frame | fast-path.html, 13 |
| 0016 | write-amplification | kernel/zone | deadline-all-the-way-down.html, 04 |
| 0017 | bytes-rechunked-per-byte | kernel/blob, host/bench | deadline-all-the-way-down.html, 04 |
| 0018 | chunk-size-distribution | kernel/blob | deadline-all-the-way-down.html, 04 |
| 0019 | resident-bytes-per-unit-of-work | user/objects | deadline-all-the-way-down.html, 04 |
| 0022 | copies-per-read | user/objects | deadline-all-the-way-down.html, 04 |
| 0023 | blob-verification-refusals | kernel/blob | deadline-all-the-way-down.html, 04 |
| 0024 | index-blocks-per-query | kernel/index | deadline-all-the-way-down.html, 04 |
| 0025 | cut-outcomes | kernel/zone | deadline-all-the-way-down.html, 04 |
| 0026 | collector-invariants | kernel/zone | deadline-all-the-way-down.html, 04 |
| 0027 | topology-renderings-per-root | user/assembler | deadline-all-the-way-down.html, 07 |
| 0028 | generation-roots-across-paths | kernel/generation, tools/rx | deadline-all-the-way-down.html, 07 |
| 0029 | operations-across-a-place-swap | kernel/abi, host/sim | fast-path.html, 10 |
| 0030 | rollback-comparisons | kernel/generation, kernel/frame | deadline-all-the-way-down.html, 07 |
| 0031 | whole-system-divergences-localised | host/sim, kernel/generation | deadline-all-the-way-down.html, 07 |
| 0032 | frame-identities-across-boots | kernel/frame, kernel/entry | deadline-all-the-way-down.html, 07 |
| 0033 | raster-cost-per-rung | kernel/interface | ring-scene-boot.html, 08 |
| 0034 | canvas-escape-rate | kernel/interface | ring-scene-boot.html, 13 |
| 0035 | theme-refusals | kernel/interface | ring-scene-boot.html, 12 |
| 0036 | copies-per-operation | user/virtio_blk, user/virtio_net, user/virtio_gpu, kernel/frame | fast-path.html, 06 |
| 0037 | kernel-entries-per-operation | kernel/frame, user/store | deadline-all-the-way-down.html, 01 |
| 0038 | ring-crossings-per-ui-frame | kernel/frame, user/compositor | ring-scene-boot.html, 09 |
| 0039 | ring-crossings-per-representative-frame | kernel/frame, user/compositor, kernel/scene | ring-scene-boot.html, 09 |

The F page names are F's `docs/design/` corpus and F's `docs/the-long-plan.html`;
they are recorded as citations, not as paths in this tree.
