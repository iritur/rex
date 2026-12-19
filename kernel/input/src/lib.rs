// SPDX-License-Identifier: Apache-2.0 OR MIT

//! rex:skeleton

//! One timestamp, taken at the driver at interrupt time, and the prediction
//! forward to the next scanout that is derived from it.
//!
//! The twin of F's `input` (`f-input`), and nothing of it is here yet. This
//! file is the slot the port lands in: `rx port import input -write` brings
//! F's files across, as Rust in Rattle's dialect. A file that still begins with
//! the `rex:skeleton` line is replaced by that; a file without it is a port in
//! progress and is never touched.

