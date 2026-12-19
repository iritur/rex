# SPDX-License-Identifier: Apache-2.0 OR MIT

# The development image. Every version is tools/toolchain/pin.toml's; the sums
# are the pin's too, and a version changed here without the pin is exactly the
# drift the pin exists to prevent.
FROM ubuntu:24.04

ENV DEBIAN=noninteractive
RUN apt-get update && apt-get install -y --no-install-recommends \
        ca-certificates \
        curl \
        git \
        bash \
        gcc \
        libc6-dev \
        make \
        sudo \
        xz-utils \
        qemu-system-x86 \
    && rm -rf /var/lib/apt/lists/*

# A user, so the container is not root; passwordless sudo, because the image
# is a development tool and the pin installs to /usr/local.
RUN useradd -m -s /bin/bash dev \
    && echo "dev ALL=(ALL) NOPASSWD:ALL" > /etc/sudoers.d/dev

# Bazelisk, at the version and sum tools/toolchain/pin.toml names. It reads
# .bazelversion and fetches Bazel itself; the sum here is checked at build
# time, so an image built from a tampered mirror fails before it runs anything.
ARG BAZELISK_VERSION=1.31.0
ARG BAZELISK_SHA256=37c6c243a5a0d2cb6a16a74012c108c47ae9eb5c0455251881e66e7f393a4ce1
RUN curl -fsSL "https://github.com/bazelbuild/bazelisk/releases/download/v${BAZELISK_VERSION}/bazelisk-linux-amd64" \
        -o /tmp/bazelisk \
    && echo "${BAZELISK_SHA256}  /tmp/bazelisk" | sha256sum --check - \
    && chmod +x /tmp/bazelisk \
    && mv /tmp/bazelisk /usr/local/bin/bazel

# Go, at the version and sum the pin names, for `go test` outside Bazel and
# for editing with the Go tooling. The build itself does not need it: Bazel
# fetches its own, from go.mod, checked by go.sum.
ARG GO_VERSION=1.27.5
ARG GO_SHA256=174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91
RUN curl -fsSL "https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz" \
        -o /tmp/go.tar.gz \
    && echo "${GO_SHA256}  /tmp/go.tar.gz" | sha256sum --check - \
    && tar -C /usr/local -xzf /tmp/go.tar.gz \
    && rm /tmp/go.tar.gz
ENV PATH="/usr/local/go/bin:${PATH}"

# The nightly Rust that AnTT, and so the compiler, is built with, and its musl
# target, per the pin. The nightly is pinned by name; rustup's own fetches are
# not summed here, which is stated rather than hidden — the compiler's bytes
# are pinned by the lock (`rx doctor --record`) once a bootstrap has run.
ARG RUST_NIGHTLY=nightly-2026-08-15
ARG RUST_MUSL_TARGET=x86_64-unknown-linux-musl
ENV RUSTUP_HOME=/usr/local/rustup \
    CARGO_HOME=/usr/local/cargo \
    PATH="/usr/local/cargo/bin:${PATH}"
RUN curl -fsSL https://sh.rustup.rs -o /tmp/rustup-init.sh \
    && sh /tmp/rustup-init.sh -y --profile minimal \
    && rustup toolchain install "${RUST_NIGHTLY}" --profile minimal \
    && rustup target add "${RUST_MUSL_TARGET}" --toolchain "${RUST_NIGHTLY}" \
    && rm /tmp/rustup-init.sh

USER dev
WORKDIR /workspaces/rex
