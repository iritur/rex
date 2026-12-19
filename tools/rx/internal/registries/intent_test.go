// SPDX-License-Identifier: Apache-2.0 OR MIT

package registries

import (
	"bytes"
	"strings"
	"testing"
)

// intent0003 is an intent directory with the three files the README names.
// A dashed rule stands in the body too, after the front matter has closed.
var intent0003 = map[string][]byte{
	"intent.md": []byte("---\n" +
		"id: 0003\n" +
		"status: shipped      # draft | accepted | withdrawn | shipped\n" +
		"originator: Dmitri Chudinov\n" +
		"todo: E0-B11, E0-P08\n" +
		"---\n" +
		"\n" +
		"# Authority that can be taken back\n" +
		"\n" +
		"## Problem\n" +
		"\n" +
		"What is wrong now.\n" +
		"\n" +
		"---\n" +
		"\n" +
		"And a rule in the body.\n"),
	"spec.md": []byte("# What we agreed\n"),
	"plan.md": []byte("# How it gets built\n"),
}

func TestParseIntent(t *testing.T) {
	cases := []struct {
		name  string
		dir   string
		files map[string][]byte
		want  Intent
	}{
		{
			name:  "a shipped intent",
			dir:   "intent/0003-authority-that-can-be-taken-back",
			files: intent0003,
			want: Intent{
				ID:     "0003",
				Status: "shipped",
				Title:  "Authority that can be taken back",
				Dir:    "intent/0003-authority-that-can-be-taken-back",
			},
		},
		{
			name: "the template, whose empty fields are only comments",
			dir:  "intent/0000-template",
			files: map[string][]byte{
				"intent.md": []byte("---\n" +
					"id: 0000\n" +
					"status: draft        # draft | accepted | withdrawn | shipped\n" +
					"originator:          # who wants this. A name, not a role.\n" +
					"todo:                # TODO.md task IDs, once there are any\n" +
					"---\n" +
					"\n" +
					"# Title, as the person asking would say it\n" +
					"\n" +
					"## Problem\n"),
			},
			want: Intent{ID: "0000", Status: "draft", Title: "Title, as the person asking would say it", Dir: "intent/0000-template"},
		},
		{
			name: "a quoted status, and a comment after it",
			dir:  "intent/0004-a-second-core",
			files: map[string][]byte{
				"intent.md": []byte("---\nid: 0004\nstatus: \"withdrawn\" # the second core was refused\n---\n# A second core\n"),
			},
			want: Intent{ID: "0004", Status: "withdrawn", Title: "A second core", Dir: "intent/0004-a-second-core"},
		},
		{
			name: "a hash inside a quoted status is text",
			dir:  "intent/0005-the-datapath",
			files: map[string][]byte{
				"intent.md": []byte("---\nid: 0005\nstatus: 'accepted #1'\n---\n# The datapath\n"),
			},
			want: Intent{ID: "0005", Status: "accepted #1", Title: "The datapath", Dir: "intent/0005-the-datapath"},
		},
		{
			name: "a status that is only a comment is no status",
			dir:  "intent/0006-state",
			files: map[string][]byte{
				"intent.md": []byte("---\nid: 0006\nstatus:   # draft | accepted | withdrawn | shipped\n---\n# State\n"),
			},
			want: Intent{ID: "0006", Title: "State", Dir: "intent/0006-state"},
		},
		{
			name: "no status and no title",
			dir:  "intent/0007-a-bound-nothing-compares",
			files: map[string][]byte{
				"intent.md": []byte("---\nid: 0007\n---\n\nOnly prose.\n"),
			},
			want: Intent{ID: "0007", Dir: "intent/0007-a-bound-nothing-compares"},
		},
		{
			name: "a comment in the front matter is not the title, nor a smaller heading",
			dir:  "intent/0008-the-numbers-that-were-going-to-gate",
			files: map[string][]byte{
				"intent.md": []byte("---\n# a comment that looks like a heading\nid: 0008\nstatus: draft\n---\n## Problem\n\n### Smaller\n\n# The numbers that were going to gate\n"),
			},
			want: Intent{ID: "0008", Status: "draft", Title: "The numbers that were going to gate", Dir: "intent/0008-the-numbers-that-were-going-to-gate"},
		},
		{
			name: "CRLF endings and a blank line above the front matter",
			dir:  "intent/0009-pages-that-still-say-the-old-thing",
			files: map[string][]byte{
				"intent.md": []byte("\r\n---\r\nid: 0009\r\nstatus: draft\r\n---\r\n# Pages that still say the old thing\r\n"),
			},
			want: Intent{ID: "0009", Status: "draft", Title: "Pages that still say the old thing", Dir: "intent/0009-pages-that-still-say-the-old-thing"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := ParseIntent(c.dir, c.files)
			if err != nil {
				t.Fatalf("ParseIntent: %v", err)
			}
			if got != c.want {
				t.Fatalf("ParseIntent = %+v, want %+v", got, c.want)
			}
		})
	}
}

func TestParseIntentErrors(t *testing.T) {
	broken := map[string][]byte{
		"intent.md": []byte(intent0003["intent.md"]),
		"spec.md":   []byte("# What we agreed\n"),
	}
	cases := []struct {
		name  string
		dir   string
		files func() map[string][]byte
		want  string
	}{
		{
			name:  "no intent.md",
			dir:   "intent/0003-authority-that-can-be-taken-back",
			files: func() map[string][]byte { return map[string][]byte{"spec.md": broken["spec.md"]} },
			want:  "intent/0003-authority-that-can-be-taken-back: has no intent.md",
		},
		{
			name:  "no files at all",
			dir:   "intent/0003-authority-that-can-be-taken-back",
			files: func() map[string][]byte { return nil },
			want:  "has no intent.md",
		},
		{
			name: "an id that is not the directory's",
			dir:  "intent/0004-a-second-core",
			files: func() map[string][]byte {
				return map[string][]byte{"intent.md": broken["intent.md"]}
			},
			want: "intent/0004-a-second-core/intent.md: states id 0003, and its directory is 0004",
		},
		{
			name: "no id",
			dir:  "intent/0003-authority-that-can-be-taken-back",
			files: func() map[string][]byte {
				return map[string][]byte{"intent.md": []byte("---\nstatus: shipped\n---\n# Title\n")}
			},
			want: "front matter states no id",
		},
		{
			name: "no front matter",
			dir:  "intent/0003-authority-that-can-be-taken-back",
			files: func() map[string][]byte {
				return map[string][]byte{"intent.md": []byte("# Authority\n\nid: 0003\n")}
			},
			want: `no front matter between two lines that are "---"`,
		},
		{
			name: "front matter never closed",
			dir:  "intent/0003-authority-that-can-be-taken-back",
			files: func() map[string][]byte {
				return map[string][]byte{"intent.md": []byte("---\nid: 0003\nstatus: shipped\n\n# Authority\n")}
			},
			want: `no front matter between two lines that are "---"`,
		},
		{
			name: "a directory with no number",
			dir:  "intent/template",
			files: func() map[string][]byte {
				return map[string][]byte{"intent.md": broken["intent.md"]}
			},
			want: "intent/template: directory name is not NNNN-short-name",
		},
		{
			name: "a directory with three digits",
			dir:  "intent/003-authority",
			files: func() map[string][]byte {
				return map[string][]byte{"intent.md": broken["intent.md"]}
			},
			want: "directory name is not NNNN-short-name",
		},
		{
			name: "a file with a name that is nearly intent.md",
			dir:  "intent/0003-authority-that-can-be-taken-back",
			files: func() map[string][]byte {
				return map[string][]byte{"Intent.md": broken["intent.md"]}
			},
			want: "has no intent.md",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := ParseIntent(c.dir, c.files())
			if err == nil {
				t.Fatalf("ParseIntent returned %+v and no error", got)
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Fatalf("the error is %q, and does not say %q", err, c.want)
			}
			if got != (Intent{}) {
				t.Fatalf("ParseIntent returned %+v beside its error", got)
			}
		})
	}
}

// The caller's map is read and never written: one directory's files are often
// kept and handed to several readers.
func TestParseIntentLeavesFilesAlone(t *testing.T) {
	before := make(map[string][]byte, len(intent0003))
	for name, src := range intent0003 {
		before[name] = bytes.Clone(src)
	}
	if _, err := ParseIntent("intent/0003-authority-that-can-be-taken-back", intent0003); err != nil {
		t.Fatalf("ParseIntent: %v", err)
	}
	if len(intent0003) != len(before) {
		t.Fatalf("ParseIntent left %d file(s) where there were %d", len(intent0003), len(before))
	}
	for name, src := range intent0003 {
		if !bytes.Equal(src, before[name]) {
			t.Fatalf("ParseIntent changed %s", name)
		}
	}
}
