package cssparser_test

import (
	"fmt"

	cssparser "github.com/bowerbird-si/laravel-go-css-parser"
)

func Example() {
	css := `
.banner, .hero {
    color: rgb(10, 100, 230);
    font-size: 1.5em;
}
`
	doc, err := cssparser.Parse(css)
	if err != nil {
		panic(err)
	}

	for _, block := range doc.AllDeclarationBlocks() {
		decl := cssparser.NewDeclaration("margin")
		decl.SetValue(cssparser.NewSize(0, "px", false))
		block.AddDeclaration(decl)
	}

	out, err := doc.Render(cssparser.NewCompactOutputFormat())
	if err != nil {
		panic(err)
	}
	fmt.Println(out)
	// Output:
	// .banner,.hero{color:#0a64e6;font-size:1.5em;margin:0px}
}

func ExampleDocument_SelectorsBySpecificity() {
	css := `
#hero .title { color: red; }
.title:hover { color: blue; }
p { margin: 0; }
`
	doc, err := cssparser.Parse(css)
	if err != nil {
		panic(err)
	}
	for _, sel := range doc.SelectorsBySpecificity(">= 20") {
		fmt.Printf("%s => %d\n", sel.Selector(), sel.Specificity())
	}
	// Output:
	// #hero .title => 110
	// .title:hover => 20
}
