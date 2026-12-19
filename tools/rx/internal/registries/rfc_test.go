// SPDX-License-Identifier: Apache-2.0 OR MIT

package registries

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

const rfc0016 = "# RFC 0016: Four words cross a core boundary, and nothing else does\n" +
	"\n" +
	"- Status: accepted\n" +
	"- Date: 2026-08-30\n" +
	"- Affects: `kernel/`\n" +
	"\n" +
	"## Decision\n" +
	"\n" +
	"It narrows RFC 0001 and is narrowed by RFC 0017.\n"

func TestParseRFC(t *testing.T) {
	cases := []struct {
		name string
		path string
		text string
		want RFC
	}{
		{
			name: "a decision",
			path: "docs/rfc/0016-what-crosses-a-core.md",
			text: rfc0016,
			want: RFC{
				Path:         "docs/rfc/0016-what-crosses-a-core.md",
				Number:       "0016",
				StatedNumber: "0016",
				Title:        "Four words cross a core boundary, and nothing else does",
				Status:       "accepted",
			},
		},
		{
			name: "the template",
			path: "docs/rfc/0000-template.md",
			text: "# RFC 0000: Title\n\n- Status: draft | accepted | superseded by RFC NNNN\n- Date: YYYY-MM-DD\n",
			want: RFC{
				Path:         "docs/rfc/0000-template.md",
				Number:       "0000",
				StatedNumber: "0000",
				Title:        "Title",
				Status:       "draft | accepted | superseded by RFC NNNN",
				Template:     true,
			},
		},
		{
			name: "no status bullet",
			path: "docs/rfc/0001-framekernel.md",
			text: "# RFC 0001: Frame kernel\n\n## Decision\n",
			want: RFC{Path: "docs/rfc/0001-framekernel.md", Number: "0001", StatedNumber: "0001", Title: "Frame kernel"},
		},
		{
			name: "the first status bullet is the one read",
			path: "docs/rfc/0002-research-vehicle.md",
			text: "# RFC 0002: Research vehicle\n\n- Status: draft\n- Date: 2026-01-01\n\nAmended later.\n\n- Status: accepted\n",
			want: RFC{Path: "docs/rfc/0002-research-vehicle.md", Number: "0002", StatedNumber: "0002", Title: "Research vehicle", Status: "draft"},
		},
		{
			name: "a status with an amendment after it is kept whole",
			path: "docs/rfc/0003-no-parallel-linux.md",
			text: "# RFC 0003: No parallel Linux\r\n\r\n- Status: accepted; amended by RFC 0066  \r\n",
			want: RFC{Path: "docs/rfc/0003-no-parallel-linux.md", Number: "0003", StatedNumber: "0003", Title: "No parallel Linux", Status: "accepted; amended by RFC 0066"},
		},
		{
			name: "a title that is only spaces",
			path: "docs/rfc/0004-determinism-substrate.md",
			text: "# RFC 0004:   \n",
			want: RFC{Path: "docs/rfc/0004-determinism-substrate.md", Number: "0004", StatedNumber: "0004"},
		},
		{
			name: "a bare file name",
			path: "0016-what-crosses-a-core.md",
			text: rfc0016,
			want: RFC{Path: "0016-what-crosses-a-core.md", Number: "0016", StatedNumber: "0016", Title: "Four words cross a core boundary, and nothing else does", Status: "accepted"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := ParseRFC(c.path, []byte(c.text))
			if err != nil {
				t.Fatalf("ParseRFC: %v", err)
			}
			if got != c.want {
				t.Fatalf("ParseRFC = %+v, want %+v", got, c.want)
			}
		})
	}
}

func TestParseRFCErrors(t *testing.T) {
	cases := []struct {
		name string
		path string
		text string
		want string
	}{
		{
			name: "a name with no number",
			path: "docs/rfc/template.md",
			text: rfc0016,
			want: "docs/rfc/template.md: file name is not NNNN-words.md",
		},
		{
			name: "a number of three digits",
			path: "docs/rfc/016-words.md",
			text: rfc0016,
			want: "file name is not NNNN-words.md",
		},
		{
			name: "no words after the number",
			path: "docs/rfc/0016-.md",
			text: rfc0016,
			want: "file name is not NNNN-words.md",
		},
		{
			name: "not a markdown file",
			path: "docs/rfc/0016-words.txt",
			text: rfc0016,
			want: "file name is not NNNN-words.md",
		},
		{
			name: "the readme beside the decisions",
			path: "docs/rfc/README.md",
			text: "# Decision record\n",
			want: "file name is not NNNN-words.md",
		},
		{
			name: "no title line",
			path: "docs/rfc/0016-words.md",
			text: "## Decision\n",
			want: `docs/rfc/0016-words.md: does not open with "# RFC NNNN: title"`,
		},
		{
			name: "an empty file",
			path: "docs/rfc/0016-words.md",
			text: "",
			want: `docs/rfc/0016-words.md: is empty, so it does not open with "# RFC 0016: title"`,
		},
		{
			name: "a title line with no number",
			path: "docs/rfc/0016-words.md",
			text: "# RFC: Words\n",
			want: `does not open with "# RFC NNNN: title"`,
		},
		{
			name: "a title line still wearing the template's NNNN",
			path: "docs/rfc/0016-words.md",
			text: "# RFC NNNN: Words\n",
			want: `does not open with "# RFC NNNN: title"`,
		},
		{
			name: "a title line whose number has three digits",
			path: "docs/rfc/0016-words.md",
			text: "# RFC 016: Words\n",
			want: `does not open with "# RFC NNNN: title"`,
		},
		{
			name: "a title line that is not the first",
			path: "docs/rfc/0016-words.md",
			text: "\n# RFC 0016: Words\n",
			want: `does not open with "# RFC NNNN: title"`,
		},
		{
			name: "a number the name and the title disagree on",
			path: "docs/rfc/0016-words.md",
			text: "# RFC 0017: Words\n",
			want: "docs/rfc/0016-words.md: is filed under 0016 and its title line says 0017",
		},
		{
			name: "the template's number on a filed RFC",
			path: "docs/rfc/0016-words.md",
			text: "# RFC 0000: Words\n",
			want: "is filed under 0016 and its title line says 0000",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, err := ParseRFC(c.path, []byte(c.text))
			if err == nil {
				t.Fatalf("ParseRFC returned %+v and no error", r)
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Fatalf("the error is %q, and does not say %q", err, c.want)
			}
			if r != (RFC{}) {
				t.Fatalf("ParseRFC returned %+v beside its error", r)
			}
		})
	}
}

func TestRFCRefs(t *testing.T) {
	cases := []struct {
		name string
		text string
		want []string
	}{
		{
			name: "found, sorted, and once each",
			text: "RFC 0016 narrows RFC 0001; RFC 0016 again, and RFC 0009.",
			want: []string{"0001", "0009", "0016"},
		},
		{
			name: "what is not a citation",
			text: "RFCs 0002 and 0003, XRFC 0004, RFC 00160, rfc 0012, docs/rfc/0016-words.md, RFC-0017",
			want: nil,
		},
		{
			name: "a citation that wraps",
			text: "It cites RFC\n0011 in a list, and RFC\t0010 in a table.",
			want: []string{"0010", "0011"},
		},
		{
			name: "a citation at both edges of the text",
			text: "RFC 0001, RFC 0003",
			want: []string{"0001", "0003"},
		},
		{
			name: "possessive and terminal punctuation do not hide one",
			text: "RFC 0009's clock is RFC 0022.",
			want: []string{"0009", "0022"},
		},
		{
			name: "no text",
			text: "",
			want: nil,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := RFCRefs([]byte(c.text)); !slices.Equal(got, c.want) {
				t.Fatalf("RFCRefs = %q, want %q", got, c.want)
			}
		})
	}
}

func TestMissingRFCRefs(t *testing.T) {
	loaded := []RFC{{Number: "0001"}, {Number: "0016"}}
	got := MissingRFCRefs(loaded,
		[]byte("RFC 0001, RFC 0016, RFC 0007 and RFC 0093."),
		[]byte("RFC 0007 again, RFC 0003 and RFC 0016."),
		[]byte("No citation here."),
	)
	want := []string{"0003", "0007", "0093"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("MissingRFCRefs = %q, want %q", got, want)
	}
	if got := MissingRFCRefs(loaded, []byte("RFC 0001 and RFC 0016.")); len(got) != 0 {
		t.Fatalf("MissingRFCRefs = %q for citations that are all loaded", got)
	}
	if got := MissingRFCRefs(loaded); len(got) != 0 {
		t.Fatalf("MissingRFCRefs = %q with no texts", got)
	}
	if got := MissingRFCRefs(nil, []byte("RFC 0001.")); !reflect.DeepEqual(got, []string{"0001"}) {
		t.Fatalf("MissingRFCRefs = %q with nothing loaded, want [0001]", got)
	}
}
