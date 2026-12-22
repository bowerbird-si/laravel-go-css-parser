package cssparser_test

import (
	"errors"
	"strings"
	"testing"

	cssparser "github.com/bowerbird-si/laravel-go-css-parser"
)

// The places where the port differs from PHP on purpose (the `diverged` rows of parity.toml,
// listed in the README under "Differences from PHP"). Each test shows the port's behaviour;
// the `differences` fixtures hold PHP's answer for the same kinds of input
// (TestConformanceDifferences).

func parseDivergenceDocument(t *testing.T, css string, settings *cssparser.Settings) *cssparser.Document {
	t.Helper()
	document, err := cssparser.NewParser(css, settings).Parse()
	if err != nil {
		t.Fatalf("parse %q: %v", css, err)
	}
	return document
}

func renderDivergenceDocument(t *testing.T, document *cssparser.Document) string {
	t.Helper()
	rendered, err := document.Render(cssparser.NewOutputFormat())
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	return rendered
}

// PHP without multibyte support reads single bytes: it counts positions in bytes and fails
// with a RuntimeException on most non-ASCII input. The port keeps reading characters.
func TestWithoutMultibyteSupportThePortStillReadsCharacters(t *testing.T) {
	settings := cssparser.NewSettings().WithMultibyteSupport(false)

	document := parseDivergenceDocument(t, "a\u00a0b { color: red; }", settings)
	if got, want := renderDivergenceDocument(t, document), "a\u00a0b {color: red;}"; got != want {
		t.Fatalf("rendered %q, want %q", got, want)
	}
	declaration := document.AllDeclarationBlocks()[0].Declarations()[0]
	if declaration.ColumnNumber() != 11 {
		t.Fatalf("column %d, want 11 (counted in characters; PHP says 12, in bytes)", declaration.ColumnNumber())
	}

	document = parseDivergenceDocument(t, "a { color: red\u00a0; margin: 0; }", settings)
	if got, want := renderDivergenceDocument(t, document), "a {color: red\u00a0;margin: 0;}"; got != want {
		t.Fatalf("rendered %q, want %q", got, want)
	}
}

// PHP reads the text in the charset of a default charset setting or an `@charset` rule, and
// fails with a RuntimeException on most non-ASCII input when it is not UTF-8. The port keeps
// the text it was given and treats the rule as data.
func TestCharsetRulesAndDefaultCharsetDoNotChangeHowTextIsRead(t *testing.T) {
	css := "@charset \"latin1\"; a { content: é; }"
	want := "@charset \"latin1\";\na {content: é;}"
	for _, settings := range []*cssparser.Settings{
		cssparser.NewSettings(),
		cssparser.NewSettings().WithDefaultCharset("latin1"),
	} {
		document := parseDivergenceDocument(t, css, settings)
		if got := renderDivergenceDocument(t, document); got != want {
			t.Fatalf("default charset %q: rendered %q, want %q", settings.DefaultCharset(), got, want)
		}
	}
}

// Where PHP itself fails with a TypeError or a ValueError, the port parses on or returns a
// typed error.
func TestInputsThatFailInsidePHPGetATypedError(t *testing.T) {
	strict := cssparser.NewSettings().BeStrict()

	_, err := cssparser.NewParser("@namespace 1;", strict).Parse()
	var sourceError *cssparser.SourceError
	if !errors.As(err, &sourceError) || sourceError.Kind != cssparser.ErrUnexpectedToken {
		t.Fatalf("strict parse of @namespace 1; returned %v, want an UnexpectedToken error", err)
	}
	if !strings.Contains(err.Error(), "Wrong namespace url of invalid type 1") {
		t.Fatalf("error %q", err.Error())
	}
	if document := parseDivergenceDocument(t, "@namespace 1;", cssparser.NewSettings()); len(document.Contents()) != 0 {
		t.Fatalf("lenient parse of @namespace 1; kept %d items", len(document.Contents()))
	}

	for css, want := range map[string]string{
		"@charset \"\"; a { b: 1; }":      "@charset \"\";\na {b: 1;}",
		"@charset \"bogus\"; a { b: 1; }": "@charset \"bogus\";\na {b: 1;}",
	} {
		if got := renderDivergenceDocument(t, parseDivergenceDocument(t, css, strict)); got != want {
			t.Fatalf("strict parse of %q rendered %q, want %q", css, got, want)
		}
	}
}

// PHP's list keeps a gap where an item was removed, and replace() and insertBefore() then
// mistake the stored key for a position. The port's lists are dense, so both act on the item
// they are given.
func TestReplaceAndInsertBeforeActOnTheItemAfterARemove(t *testing.T) {
	const css = "i{a:b}p{c:d}q{e:f}"
	document := parseDivergenceDocument(t, css, cssparser.NewSettings())
	first, second, third := document.Contents()[0], document.Contents()[1], document.Contents()[2]

	if !document.Remove(first) || document.Remove(first) {
		t.Fatal("Remove must report the item present the first time only")
	}
	replacement := cssparser.NewDeclarationBlock()
	if err := replacement.SetSelectorsFromString("a, .b"); err != nil {
		t.Fatalf("set selectors: %v", err)
	}
	if !document.Replace(second, replacement) {
		t.Fatal("Replace must find the item after an earlier removal")
	}
	if got, want := renderDivergenceDocument(t, document), "a, .b {}\nq {e: f;}"; got != want {
		t.Fatalf("after replace: rendered %q, want %q", got, want)
	}
	if !document.Replace(third, replacement) {
		t.Fatal("Replace must find the last item")
	}

	document = parseDivergenceDocument(t, css, cssparser.NewSettings())
	first, second = document.Contents()[0], document.Contents()[1]
	document.Remove(first)
	document.InsertBefore(cssparser.NewImport(cssparser.NewURL(cssparser.NewCSSString("example.com/x.css")), ""), second)
	if got, want := renderDivergenceDocument(t, document), "@import url(\"example.com/x.css\");\np {c: d;}\nq {e: f;}"; got != want {
		t.Fatalf("after insertBefore: rendered %q, want %q", got, want)
	}
}

// PHP files each declaration under the property name it was added with and keeps searching by
// that name. The port searches by the current property name.
func TestSearchUsesTheCurrentPropertyName(t *testing.T) {
	document := parseDivergenceDocument(t, ".a { color: red; margin: 0; }", cssparser.NewSettings())
	block := document.AllDeclarationBlocks()[0]

	color := block.Declarations("color")
	if len(color) != 1 {
		t.Fatalf("%d declarations named color, want 1", len(color))
	}
	color[0].SetPropertyName("padding")
	if got := len(block.Declarations("color")); got != 0 {
		t.Fatalf("%d declarations named color after the rename, want 0", got)
	}
	if got := len(block.Declarations("padding")); got != 1 {
		t.Fatalf("%d declarations named padding after the rename, want 1", got)
	}
	if got, want := len(block.DeclarationsAssociative("padding")), 1; got != want {
		t.Fatalf("%d declarations in the associative map for padding, want %d", got, want)
	}

	block.RemoveMatchingDeclarations("color")
	if got, want := renderDivergenceDocument(t, document), ".a {padding: red;margin: 0;}"; got != want {
		t.Fatalf("after removing color: rendered %q, want %q", got, want)
	}
	block.RemoveMatchingDeclarations("padding")
	if got, want := renderDivergenceDocument(t, document), ".a {margin: 0;}"; got != want {
		t.Fatalf("after removing padding: rendered %q, want %q", got, want)
	}
}
