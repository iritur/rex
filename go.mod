// SPDX-License-Identifier: Apache-2.0 OR MIT

// `rx`, the tool for everything that reads a file's contents. Nothing here
// goes to a registry: this is an operating system's own tooling. Bazel reads
// this file to fetch the same Go SDK and the same modules, checked by go.sum.
module example.invalid/rex

go 1.27.5

require (
	github.com/BurntSushi/toml v1.6.0
	gopkg.in/yaml.v3 v3.0.1
)
