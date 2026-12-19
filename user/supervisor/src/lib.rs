// SPDX-License-Identifier: Apache-2.0 OR MIT

//! rex:skeleton

//! The component that spawns and stops the others. RFC 0008's supervisor,
//! above the frame.
//!
//! The twin of F's `user/supervisor` (`f-supervisor`), and nothing of it is
//! here yet. This file is the slot the port lands in: `rx port import
//! user/supervisor -write` brings F's files across, as Rust in Rattle's
//! dialect. A file that still begins with the `rex:skeleton` line is replaced
//! by that; a file without it is a port in progress and is never touched.

