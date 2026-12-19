// SPDX-License-Identifier: Apache-2.0 OR MIT

//! rex:skeleton

//! The input driver, outside the frame. A virtio-input device under an
//! emulator, drained, stamped once, and submitted as entries somebody else
//! consumes.
//!
//! The twin of F's `user/virtio-input` (`f-virtio-input`), and nothing of it
//! is here yet. This file is the slot the port lands in: `rx port import
//! user/virtio-input -write` brings F's files across, as Rust in Rattle's
//! dialect. A file that still begins with the `rex:skeleton` line is replaced
//! by that; a file without it is a port in progress and is never touched.

