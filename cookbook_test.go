package cssparser_test

import (
	"strings"
	"testing"

	cssparser "github.com/bowerbird-si/laravel-go-css-parser"
)

func TestCookbookScopeSelectors(t *testing.T) {
	t.Parallel()
	doc, err := cssparser.Parse(`
.title, .subtitle { color: #333; }
@media screen { .card > p { margin: 8px; } }
`, cssparser.NewSettings().BeStrict())
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	for _, block := range doc.AllDeclarationBlocks() {
		for _, sel := range block.Selectors() {
			if err := sel.SetSelector("#widget-root " + sel.Selector()); err != nil {
				t.Fatalf("SetSelector failed: %v", err)
			}
		}
	}

	rendered, err := doc.Render(cssparser.NewOutputFormat())
	if err != nil {
		t.Fatalf("render failed: %v", err)
	}
	want := "#widget-root .title, #widget-root .subtitle {color: #333;}\n@media screen {#widget-root .card > p {margin: 8px;}}"
	if rendered != want {
		t.Fatalf("got:\n%s\nwant:\n%s", rendered, want)
	}
}

func TestCookbookScaleSizesAndRewriteURLs(t *testing.T) {
	t.Parallel()
	doc, err := cssparser.Parse(`
.hero {
  width: 200px;
  padding: 5%;
  color: rgb(10, 20, 30);
  background-image: url("/assets/hero.png");
}
`)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	for _, val := range doc.AllValues(nil, "", false) {
		switch v := val.(type) {
		case *cssparser.Size:
			if v.IsSize() && !v.IsRelative() {
				v.SetSize(v.Size() * 2)
			}
		case *cssparser.URL:
			if strings.HasPrefix(v.URL().String(), "/assets/") {
				v.SetURL(cssparser.NewCSSString("https://cdn.example.com" + v.URL().String()))
			}
		}
	}

	rendered, err := doc.Render(cssparser.NewCompactOutputFormat())
	if err != nil {
		t.Fatalf("render failed: %v", err)
	}
	want := `.hero{width:400px;padding:5%;color:#0a141e;background-image:url("https://cdn.example.com/assets/hero.png")}`
	if rendered != want {
		t.Fatalf("got:  %s\nwant: %s", rendered, want)
	}
}

func TestCookbookStripPropertyGroupsAndMinify(t *testing.T) {
	t.Parallel()
	doc, err := cssparser.Parse(`
@font-face { font-family: "Example Sans"; src: url("https://example.com/a.woff2"); }
.btn { font: bold 14px/1.2 sans-serif; font-size: 16px; cursor: pointer; color: #111; }
`)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	for _, rs := range doc.AllRuleSets() {
		rs.RemoveMatchingDeclarations("font-")
		rs.RemoveMatchingDeclarations("cursor")
	}

	rendered, err := doc.Render(cssparser.NewCompactOutputFormat())
	if err != nil {
		t.Fatalf("render failed: %v", err)
	}
	want := `@font-face{src:url("https://example.com/a.woff2")}.btn{color:#111}`
	if rendered != want {
		t.Fatalf("got:  %s\nwant: %s", rendered, want)
	}
}
