// SPDX-License-Identifier: Apache-2.0 OR MIT

//! rex:skeleton

//! The frame. The only code in the system permitted to be unsafe.
//!
//! The twin of F's `kernel` (`f-kernel`), and nothing of it is here yet. This
//! file is the slot the port lands in: `rx port import kernel -write` brings
//! F's files across, as Rust in Rattle's dialect. A file that still begins with
//! the `rex:skeleton` line is replaced by that; a file without it is a port in
//! progress and is never touched.
//!
//! F's root is `src/main.rs`; `arch/x86_64` there is the trusted entry layer
//! and is ported into `kernel/entry/`, not here (docs/port/freestanding.md).

