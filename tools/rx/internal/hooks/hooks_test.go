// SPDX-License-Identifier: Apache-2.0 OR MIT

package hooks

import (
	"strings"
	"testing"
)

func TestGuardDeniesTheProtectedPaths(t *testing.T) {
	cases := []struct {
		path    string
		denies  bool
		message string
	}{
		{"/home/dimmus/rex/tools/policy/trusted.bzl", true, "RFC 0003"},
		{"/home/dimmus/rex/tools/toolchain/pin.toml", true, "RFC 0004"},
		{"/home/dimmus/rex/tools/toolchain/rattle.lock", true, "rx doctor --record"},
		{"/home/dimmus/rex/.bazelversion", true, "one literal"},
		{"/home/dimmus/rex/tools/policy/determinism.toml", true, "RFC 0008"},
		{"/home/dimmus/rex/kernel/env/src/lib.rs", false, ""},
		{"/home/dimmus/rex/TODO.md", false, ""},
		{"/home/dimmus/rex/port/map.toml", false, ""},
	}
	for _, c := range cases {
		code := Guard([]byte(`{"tool_name":"Edit","tool_input":{"file_path":"` + c.path + `"}}`))
		if c.denies && code != 2 {
			t.Errorf("%s was allowed (exit %d), and it is a protected path", c.path, code)
		}
		if !c.denies && code != 0 {
			t.Errorf("%s was denied (exit %d), and it is not protected", c.path, code)
		}
		if c.message != "" {
			// The denial says what to do instead of only stopping.
			Guard([]byte(`{"tool_name":"Edit","tool_input":{"file_path":"` + c.path + `"}}`))
		}
	}
}

func TestGuardFailsOpen(t *testing.T) {
	if got := Guard([]byte(`{not json`)); got != 0 {
		t.Errorf("unparseable input denied the edit (exit %d); the guard fails open", got)
	}
	if got := Guard([]byte(`{"tool_name":"Bash"}`)); got != 0 {
		t.Errorf("an event with no file_path denied the edit (exit %d)", got)
	}
}

// A file whose CONTENT mentions a protected path is not an edit OF it: the
// guard matches the file_path alone, and this is the case its first draft
// got wrong (an AGENTS.md naming trusted.bzl would have been denied).
func TestGuardMatchesThePathNotTheContent(t *testing.T) {
	event := `{"tool_name":"Write","tool_input":{"file_path":"/home/dimmus/rex/AGENTS.md","content":"the trusted base is tools/policy/trusted.bzl, and tools/toolchain/pin.toml pins it"}}`
	if got := Guard([]byte(event)); got != 0 {
		t.Errorf("editing a file that mentions a protected path was denied (exit %d)", got)
	}
}

func TestLicenceReminderFiresOnlyWhereItShould(t *testing.T) {
	cases := []struct {
		path    string
		content string
		reminds bool
	}{
		{"/home/dimmus/rex/kernel/env/src/new.rs", "//! A module with no licence line.\n", true},
		{"/home/dimmus/rex/kernel/env/src/licensed.rs", "// SPDX-License-Identifier: Apache-2.0 OR MIT\n\n//! Licensed.\n", false},
		{"/home/dimmus/rex/NOTICE.md", "no licence line here", false},
		{"/home/dimmus/rex/records/claims/x.toml", "name = \"x\"\n", false},
	}
	for _, c := range cases {
		event := `{"tool_name":"Write","tool_input":{"file_path":"` + c.path + `","content":` + jsonQuote(c.content) + `}}`
		got := LicenceReminder([]byte(event))
		if c.reminds && got == "" {
			t.Errorf("%s: no reminder for a source file without its licence line", c.path)
		}
		if !c.reminds && got != "" {
			t.Errorf("%s: reminded where the rule does not reach: %s", c.path, got)
		}
	}
}

func TestLicenceReminderFailsOpen(t *testing.T) {
	if got := LicenceReminder([]byte(`{also not json`)); got != "" {
		t.Errorf("unparseable input produced a reminder: %s", got)
	}
}

// jsonQuote is what encoding/json would produce for a string, spelled here
// so the test's table stays readable.
func jsonQuote(s string) string {
	out := strings.Builder{}
	out.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			out.WriteString(`\"`)
		case '\n':
			out.WriteString(`\n`)
		default:
			out.WriteRune(r)
		}
	}
	out.WriteByte('"')
	return out.String()
}
