// SPDX-License-Identifier: Apache-2.0 OR MIT

// Package hooks is the mechanism half of the agent policy: the two stdin
// filters that .claude/settings.json wires between a session and the tree.
//
// The design facts that put them here and not in the settings file: a hook
// command inherits no environment worth trusting, so it fails open — when rx
// is not on the PATH, or the input is not what was expected, the edit is
// allowed. And the decisions live in Go, where they are tested, instead of in
// a shell one-liner whose quoting is the bug.
package hooks

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"strings"
)

// ToolUse is the part of a hook event this package reads. Claude Code posts
// the whole event; the fields past these are ignored.
type ToolUse struct {
	ToolName string `json:"tool_name"`
	Input    struct {
		FilePath string `json:"file_path"`
		Content  string `json:"content"`
	} `json:"tool_input"`
}

// protectedSuffixes are the paths a session does not edit without a
// reviewable decision. A suffix match, so the guard holds wherever the
// checkout is checked out.
var protectedSuffixes = []string{
	"/tools/policy/trusted.bzl",      // widening the base is an RFC (0003)
	"/tools/toolchain/pin.toml",      // a bump is its own commit (0004)
	"/tools/toolchain/rattle.lock",   // written by rx doctor --record only
	"/.bazelversion",                 // a literal, and Rattle's twin of it
	"/tools/policy/determinism.toml", // an exemption is a reviewable diff (0008)
}

// reasons pairs each protected path with the decision that editing it is,
// so the denial says what to do instead of only stopping.
var reasons = map[string]string{
	"/tools/policy/trusted.bzl":      "widening the trusted base is RFC 0003 — state the escape and propose the widening",
	"/tools/toolchain/pin.toml":      "a toolchain bump is its own commit followed by a full claims re-run (RFC 0004)",
	"/tools/toolchain/rattle.lock":   "the lock is written by rx doctor --record, never by hand",
	"/.bazelversion":                 "the file holds one literal; the reason lives in MODULE.bazel's comment",
	"/tools/policy/determinism.toml": "an exemption to the determinism list is proposed to a human first (RFC 0008)",
}

// Guard answers a PreToolUse event: 2 to deny the edit, 0 to allow. Anything
// it cannot parse allows the edit — the guard fails open.
func Guard(stdin []byte) int {
	var event ToolUse
	if err := json.Unmarshal(stdin, &event); err != nil {
		return 0
	}
	norm := path.Clean(strings.ReplaceAll(event.Input.FilePath, "\\", "/"))
	for _, suffix := range protectedSuffixes {
		if strings.HasSuffix(norm, suffix) {
			fmt.Fprintf(os.Stderr, "protected path: %s\n%s\n", suffix, reasons[suffix])
			return 2
		}
	}
	return 0
}

// sourceSuffixes are the kinds of file that start with the licence line
// (rule 7). Markdown, JSON, TOML and the rest do not.
var sourceSuffixes = []string{".rs", ".rt", ".antt", ".go", ".bzl", ".bazel", ".ld", ".S", ".sh"}

// LicenceReminder answers a PostToolUse event: a one-line reminder when the
// written source file does not carry its licence line, and silence when it
// does, when the file is not source, or when anything is unparseable. It
// never denies — PostToolUse cannot — and it is a reminder, not a check:
// `rx lint licensing` is the check.
func LicenceReminder(stdin []byte) string {
	var event ToolUse
	if err := json.Unmarshal(stdin, &event); err != nil {
		return ""
	}
	norm := path.Clean(strings.ReplaceAll(event.Input.FilePath, "\\", "/"))
	source := false
	for _, suffix := range sourceSuffixes {
		if strings.HasSuffix(norm, suffix) {
			source = true
			break
		}
	}
	if !source || strings.Contains(event.Input.Content, "SPDX-License-Identifier") {
		return ""
	}
	return "rule 7: a source file starts with its SPDX line behind its own comment leader (`rx lint licensing` holds the tree to it)"
}
