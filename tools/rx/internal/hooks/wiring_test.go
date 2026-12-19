// SPDX-License-Identifier: Apache-2.0 OR MIT

package hooks

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"example.invalid/rex/tools/rx/internal/base"
)

// The weakened test for the hook wiring: it cannot run a session, but it can
// read the settings file and fail when the guard has been silently dropped —
// the matcher narrowed, the commands renamed away from rx, the fail-open
// removed. It runs under `go test` from a checkout; Bazel's sandbox has no
// checkout to find, so it skips there.
func TestSettingsWireTheHooks(t *testing.T) {
	repo, err := base.FindRoot(filepath.Join("..", "..", "..", ".."))
	if err != nil {
		t.Skip("no checkout above the package: running in a sandbox")
	}
	raw, err := os.ReadFile(filepath.Join(repo.Root, ".claude", "settings.json"))
	if err != nil {
		t.Fatalf(".claude/settings.json is not there to read: %v", err)
	}
	text := string(raw)
	for _, want := range []string{
		"PreToolUse", "PostToolUse", "Edit|Write|MultiEdit",
		"rx guard", "rx licence-reminder",
		"|| exit 0", // both commands fail open
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the settings no longer wire %q; a hook has been dropped or renamed", want)
		}
	}
	// The protected paths themselves are not asserted here: they live in the
	// guard, and TestGuardDeniesTheProtectedPaths is their test.
}
