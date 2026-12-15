package cssparser_test

import (
	"testing"

	cssparser "github.com/bowerbird-si/laravel-go-css-parser"
)

func FuzzParseLenient(f *testing.F) {
	seeds := []string{
		"",
		"a { color: red; }",
		"@charset \"utf-8\";\n@import url(\"https://example.com/a.css\") screen;\n.x > .y:hover { margin: 10px 2em; color: rgba(10, 20, 30, .5); }",
		"@media screen and (min-width: 600px) { .card { width: calc((100% - 20px) / 2); } }",
		"@keyframes pulse { 0% { opacity: 0; } 100% { opacity: 1; } }",
		"@layer base, components; @layer base { :root { --accent: #0707; } }",
		"/* unclosed comment",
		"div { width: calc((((1px)))); color: rgb(none 50% 0 / .5); }",
		"a[href=\"https://example.com/{\"] { content: \"\\20\\1D11E\"; }",
		"}}}} @media (( { .a { : ; } }",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	settings := cssparser.NewSettings().
		WithLenientParsing(true).
		WithMaxInputBytes(64 * 1024).
		WithMaxNestingDepth(32).
		WithMaxValues(5000)

	f.Fuzz(func(t *testing.T, input string) {
		doc, err := cssparser.Parse(input, settings)
		if err != nil {
			return
		}
		_, _ = doc.Render(cssparser.NewOutputFormat())
		_, _ = doc.Render(cssparser.NewCompactOutputFormat())
		_, _ = doc.Render(cssparser.NewPrettyOutputFormat())
	})
}

func FuzzParseStrict(f *testing.F) {
	seeds := []string{
		"",
		".a { color: #0a64e6 !important; }",
		"@namespace svg url(\"https://example.com/svg\"); svg|rect { fill: hsl(120 100% 25% / .5); }",
		"div { grid-template-columns: [start main] 1fr [end]; }",
		"@font-face { font-family: \"Example\"; unicode-range: U+0025-00FF, U+4??; }",
		"div { width: calc(100%-20px); }",
		"@charset \"utf-8\"; @charset \"utf-16\";",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	settings := cssparser.NewSettings().
		BeStrict().
		WithMaxInputBytes(64 * 1024).
		WithMaxNestingDepth(32).
		WithMaxValues(5000)

	f.Fuzz(func(t *testing.T, input string) {
		doc, err := cssparser.Parse(input, settings)
		if err != nil {
			return
		}
		_, _ = doc.Render(cssparser.NewOutputFormat())
	})
}

func FuzzSelector(f *testing.F) {
	seeds := []string{
		"a",
		"#hero .title > span:hover",
		`a[data-x="val\"ue"]:not(.hidden)`,
		"50%",
		"from",
		"   ",
		"a(((",
		`.col-1\/2`,
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, input string) {
		_, _ = cssparser.IsValidSelector(input)
		_, _ = cssparser.IsValidKeyframeSelector(input)
		_ = cssparser.CalculateSpecificity(input)
		sel, err := cssparser.NewSelector(input)
		if err == nil {
			_, _ = sel.Render(cssparser.NewOutputFormat())
			_ = sel.Specificity()
		}
	})
}
