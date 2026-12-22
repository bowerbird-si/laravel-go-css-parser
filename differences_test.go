package cssparser_test

import (
	"errors"
	"strings"
	"testing"

	cssparser "github.com/bowerbird-si/laravel-go-css-parser"
)

// difference is one case of the `differences` fixture group: what PHP does with the input,
// which the fixture records, and what the port makes of it.
//
// PHP keeps a gap in a list where an item was removed, and replace() and insertBefore() then
// mistake the stored key for a position: they act on a later item, or append. It files each
// declaration under the property name it was added with and keeps searching by that name after
// setPropertyName(). Without multibyte support or in a non-UTF-8 charset it reads single bytes,
// counts positions in bytes and fails with a RuntimeException on most input that is not ASCII.
// Some inputs make it stop with a TypeError or a ValueError instead of one of its exceptions.
//
// The port's lists are dense, it searches by the current property name, it always reads
// characters, and it parses on or returns a typed error where PHP fails.
type difference struct {
	id string
	// phpError is the class PHP fails with, or empty when PHP does not fail.
	phpError string
	// phpRendered is what PHP renders for a case that is only parsed.
	phpRendered string
	// phpMutated is what PHP renders for a case that mutates the document.
	phpMutated string
	// portRendered is what the port renders with the default output format.
	portRendered string
	// portColumn is the port's column of the first declaration, where PHP reports one.
	portColumn int
}

var differences = []difference{
	{id: "diff-replace-after-remove-acts-on-next-item", phpMutated: "p {color: red;}\na, .b {color: red;}", portRendered: "a, .b {color: red;}\nq {color: blue;}"},
	{id: "diff-replace-after-remove-appends", phpMutated: "p {color: red;}\nq {color: blue;}\na, .b {color: red;}", portRendered: "p {color: red;}\na, .b {color: red;}"},
	{id: "diff-insert-before-after-remove-replaces-next", phpMutated: "p {color: red;}\n@import url(\"example.com/x.css\");\np {color: red;}", portRendered: "@import url(\"example.com/x.css\");\np {color: red;}\nq {color: blue;}"},
	{id: "diff-remove-middle-then-replace-appends", phpMutated: "@import url(\"example.com/a.css\");\nq {color: blue;}\n@namespace svg url(\"example.com/ns\");", portRendered: "@import url(\"example.com/a.css\");\n@namespace svg url(\"example.com/ns\");"},
	{id: "diff-replace-after-remove-and-append", phpMutated: "p {color: red;}\na, .b {color: red;}\n@media x;\n@namespace svg url(\"example.com/ns\");", portRendered: "a, .b {color: red;}\n@media x;\nq {color: blue;}\n@namespace svg url(\"example.com/ns\");"},
	{id: "diff-replace-after-two-removes-appends", phpMutated: "q {color: blue;}\n@charset \"utf-8\";", portRendered: "@charset \"utf-8\";"},
	{id: "diff-remove-after-rename-removes-under-old-name", phpMutated: ".a {margin: 0;}", portRendered: ".a {padding: red;margin: 0;}"},
	{id: "diff-remove-after-rename-misses-new-name", phpMutated: ".a {padding: red;margin: 0;}", portRendered: ".a {margin: 0;}"},
	{id: "diff-remove-after-rename-removes-both", phpMutated: ".a {margin: 0;}", portRendered: ".a {padding: red;margin: 0;}"},
	{id: "diff-remove-after-renaming-another-property", phpMutated: ".a {color: 0;}", portRendered: ".a {}"},
	{id: "diff-multibyte-off-non-ascii-value", phpError: "RuntimeException", portRendered: "a {color: red\u00a0;margin: 0;}"},
	{id: "diff-multibyte-off-non-ascii-selector", phpRendered: "a\u00a0b {color: red;}", portRendered: "a\u00a0b {color: red;}", portColumn: 11},
	{id: "diff-charset-rule-non-utf8", phpError: "RuntimeException", portRendered: "@charset \"latin1\";\na {content: é;}"},
	{id: "diff-default-charset-non-utf8", phpError: "RuntimeException", portRendered: "a {content: é;}"},
	{id: "diff-namespace-prefix-is-a-number", phpError: "TypeError"},
	{id: "diff-namespace-url-is-a-colour", phpError: "TypeError"},
	{id: "diff-charset-names-no-encoding", phpError: "ValueError", portRendered: "@charset \"\";\na {b: 1;}"},
	{id: "diff-charset-names-an-unknown-encoding", phpError: "ValueError", portRendered: "@charset \"bogus\";\na {b: 1;}"},
}

// Every case of the `differences` fixture group records what PHP does where the port differs
// on purpose. The README's "Differences from PHP" and the `diverged` rows of parity.toml list
// them.
func TestConformanceDifferences(t *testing.T) {
	cases := loadConformanceGroups(t)["differences"]
	if len(cases) != len(differences) {
		t.Fatalf("differences.json has %d cases, %d are recorded in this test", len(cases), len(differences))
	}
	for _, tc := range cases {
		id, _ := tc["id"].(string)
		t.Run(id, func(t *testing.T) {
			var d difference
			found := false
			for _, candidate := range differences {
				if candidate.id == id {
					d, found = candidate, true
					break
				}
			}
			if !found {
				t.Fatal("no difference is recorded for this case")
			}
			want, _ := tc["out"].(map[string]any)
			got := computeConformanceCase(t, tc)
			phpFailed := want["ok"] == false

			if phpFailed != (d.phpError != "") {
				t.Fatalf("PHP failing changed: the fixture says ok=%v, the test records %q", want["ok"], d.phpError)
			}
			if phpFailed && want["error_class"] != d.phpError {
				t.Fatalf("the class PHP fails with changed: %v, the test records %q", want["error_class"], d.phpError)
			}
			if op, _ := tc["op"].(string); op == "mutate" {
				if want["rendered"] != d.phpMutated {
					t.Fatalf("PHP changed: it renders %q, the test records %q", want["rendered"], d.phpMutated)
				}
				if got["rendered"] != d.portRendered {
					t.Fatalf("the port renders %q, want %q", got["rendered"], d.portRendered)
				}
				return
			}

			phpRendered := ""
			if rendered, ok := want["rendered"].(map[string]any); ok {
				phpRendered, _ = rendered["default"].(string)
			}
			if !phpFailed && phpRendered != d.phpRendered {
				t.Fatalf("PHP changed: it renders %q, the test records %q", phpRendered, d.phpRendered)
			}
			portRendered := ""
			if rendered, ok := got["rendered"].(map[string]any); ok {
				portRendered, _ = rendered["default"].(string)
			}
			if portRendered != d.portRendered {
				t.Fatalf("the port renders %q, want %q", portRendered, d.portRendered)
			}

			switch {
			case d.phpError == "":
				// PHP counts the column in bytes here, the port in characters.
				document := parseForTest(t, tc)
				declarations := document.AllDeclarationBlocks()[0].Declarations()
				if len(declarations) == 0 || declarations[0].ColumnNumber() != d.portColumn {
					t.Fatalf("the port's first declaration is in column %d, want %d", firstColumn(declarations), d.portColumn)
				}
			case strings.HasPrefix(id, "diff-namespace"):
				var sourceError *cssparser.SourceError
				_, err := cssparser.NewParser(extractCSS(t, tc), cssparser.NewSettings().BeStrict()).Parse()
				if !errors.As(err, &sourceError) || sourceError.Kind != cssparser.ErrUnexpectedToken {
					t.Fatalf("strict parsing returns %v, want an UnexpectedToken error", err)
				}
			}
		})
	}
}

func parseForTest(t *testing.T, tc map[string]any) *cssparser.Document {
	t.Helper()
	document, err := cssparser.NewParser(extractCSS(t, tc), buildTestSettings(tc["settings"])).Parse()
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return document
}

func firstColumn(declarations []*cssparser.Declaration) int {
	if len(declarations) == 0 {
		return -1
	}
	return declarations[0].ColumnNumber()
}
