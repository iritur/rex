// SPDX-License-Identifier: Apache-2.0 OR MIT

//! rex:skeleton

//! The compositor: a component that holds the retained scene graph and takes a
//! client's deltas across one ring.
//!
//! The twin of F's `user/compositor` (`f-compositor`), and nothing of it is
//! here yet. This file is the slot the port lands in: `rx port import
//! user/compositor -write` brings F's files across, as Rust in Rattle's
//! dialect. A file that still begins with the `rex:skeleton` line is replaced
//! by that; a file without it is a port in progress and is never touched.

