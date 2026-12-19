// SPDX-License-Identifier: Apache-2.0 OR MIT

//! rex:skeleton

//! The display driver, outside the frame. Speaks the modern virtio transport
//! and copies nothing.
//!
//! The twin of F's `user/virtio-gpu` (`f-virtio-gpu`), and nothing of it is
//! here yet. This file is the slot the port lands in: `rx port import
//! user/virtio-gpu -write` brings F's files across, as Rust in Rattle's
//! dialect. A file that still begins with the `rex:skeleton` line is replaced
//! by that; a file without it is a port in progress and is never touched.

