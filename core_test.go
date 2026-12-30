package cssparser_test

import (
	"errors"
	"strings"
	"testing"

	cssparser "github.com/bowerbird-si/laravel-go-css-parser"
)

func TestParseAndRenderBasic(t *testing.T) {
	t.Parallel()
	css := `@charset "utf-8";
@import url("https://example.com/base.css") screen;
@font-face {
  font-family: "Example Sans";
  src: url("https://example.com/font.woff2");
}
html, body {
  font-size: 1.6em;
  color: rgb(10, 100, 230);
}
@keyframes slide {
  from { top: 0px; }
  to { top: 200px; }
}`
	doc, err := cssparser.Parse(css, cssparser.NewSettings().BeStrict())
	if err != nil {
		t.Fatalf("strict parse failed: %v", err)
	}

	rendered, err := doc.Render(cssparser.NewOutputFormat())
	if err != nil {
		t.Fatalf("render failed: %v", err)
	}
	want := "@charset \"utf-8\";\n" +
		"@import url(\"https://example.com/base.css\") screen;\n" +
		"@font-face {font-family: \"Example Sans\";src: url(\"https://example.com/font.woff2\");}\n" +
		"html, body {font-size: 1.6em;color: #0a64e6;}\n" +
		"@keyframes slide {from {top: 0px;}\n\tto {top: 200px;}}"
	if rendered != want {
		t.Fatalf("render mismatch:\ngot:\n%s\nwant:\n%s", rendered, want)
	}
}

func TestOutputFormatPresetsAndOptions(t *testing.T) {
	t.Parallel()
	input := "\n.main, .test {\n\tfont: italic normal bold 16px/1.2 \"Example Sans\", sans-serif;\n\tbackground: white;\n}\n\n@media screen {\n\t.main {\n\t\tbackground-size: 100% 100%;\n\t\tfont-size: 1.3em;\n\t\tbackground-color: #fff;\n\t}\n}\n"
	doc, err := cssparser.Parse(input)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	pretty, err := doc.Render(cssparser.NewPrettyOutputFormat())
	if err != nil {
		t.Fatalf("pretty render failed: %v", err)
	}
	if pretty != input {
		t.Fatalf("pretty mismatch:\ngot:\n%q\nwant:\n%q", pretty, input)
	}

	compact, err := doc.Render(cssparser.NewCompactOutputFormat())
	if err != nil {
		t.Fatalf("compact render failed: %v", err)
	}
	wantCompact := `.main,.test{font:italic normal bold 16px/1.2 "Example Sans",sans-serif;background:white}@media screen{.main{background-size:100% 100%;font-size:1.3em;background-color:#fff}}`
	if compact != wantCompact {
		t.Fatalf("compact mismatch:\ngot:  %q\nwant: %q", compact, wantCompact)
	}
}

func TestOutputExceptionAndIgnoreExceptions(t *testing.T) {
	t.Parallel()
	doc, err := cssparser.Parse(".a { color: red; } .b { color: blue; }")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	blocks := doc.AllDeclarationBlocks()
	if !blocks[0].RemoveSelector(".a") {
		t.Fatal("expected RemoveSelector(.a) to return true")
	}

	_, err = doc.Render(cssparser.NewOutputFormat())
	if !errors.Is(err, cssparser.ErrOutput) || !errors.Is(err, cssparser.ErrSource) {
		t.Fatalf("expected ErrOutput/ErrSource, got %v", err)
	}

	out, err := doc.Render(cssparser.NewOutputFormat().BeLenient())
	if err != nil {
		t.Fatalf("lenient render failed: %v", err)
	}
	if out != ".b {color: blue;}" {
		t.Fatalf("got %q, want %q", out, ".b {color: blue;}")
	}
}

func TestStrictErrorsAndLineNumbers(t *testing.T) {
	t.Parallel()
	_, err := cssparser.Parse("\ntest: 1;", cssparser.NewSettings().BeStrict())
	if !errors.Is(err, cssparser.ErrUnexpectedToken) {
		t.Fatalf("expected ErrUnexpectedToken, got %v", err)
	}
	var se *cssparser.SourceError
	if !errors.As(err, &se) || se.LineNumber() != 2 {
		t.Fatalf("expected line 2 SourceError, got %#v", err)
	}

	_, err = cssparser.Parse("a { color: red; } }", cssparser.NewSettings().BeStrict())
	if !errors.Is(err, cssparser.ErrSource) {
		t.Fatalf("expected ErrSource for unopened }, got %v", err)
	}
	if !strings.Contains(err.Error(), "Unopened {") {
		t.Fatalf("unexpected error message: %v", err)
	}
}

func TestSpecificityFoldsOnlyASCII(t *testing.T) {
	for selector, want := range map[string]int{"a:viſited": 1, "a:VISITED": 11, "a::ſelection": 1, "a:linK": 1, ".ſ": 0, "#a:FOCUS": 110} {
		if got := cssparser.CalculateSpecificity(selector); got != want {
			t.Errorf("%q: got %d, want %d", selector, got, want)
		}
	}
}
