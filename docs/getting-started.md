# Getting started

Install `laravel-go-css-parser`, parse a stylesheet into an AST, mutate its declarations, and register the optional Laravel for Go adapter.

## Prerequisites

- Go 1.27 or newer
- For the optional `laravelcssparser` adapter: a `go.laravel.com` v0.3.0 application

## Installation

```shellscript
go get github.com/bowerbird-si/laravel-go-css-parser@latest
```

The root `cssparser` package imports only the Go standard library. Import `github.com/bowerbird-si/laravel-go-css-parser/laravelcssparser` only when integrating with Laravel for Go.

## Minimal example

Parse a stylesheet, append a `margin: 0px;` declaration to every declaration block, and render compact CSS:

```go
package main

import (
	"fmt"

	cssparser "github.com/bowerbird-si/laravel-go-css-parser"
)

func main() {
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
}
```

Output:

```css
.banner,.hero{color:#0a64e6;font-size:1.5em;margin:0px}
```

## Laravel for Go setup

Register `laravelcssparser.New()` in your `laravel.Options.Packages` slice to attach a configured `*laravelcssparser.Service` to every HTTP request:

```go
app, err := laravel.New(laravel.Options{
	Packages: []laravel.Package{
		laravelcssparser.New(func(cfg *laravelcssparser.Config) {
			cfg.MaxBodyBytes = 512 * 1024
			cfg.DefaultOutputFormat = cssparser.NewCompactOutputFormat()
		}),
	},
})
```

You can also override defaults with environment variables (`CSS_PARSER_LENIENT`, `CSS_PARSER_DEFAULT_CHARSET`, `CSS_PARSER_MULTIBYTE`, `CSS_PARSER_MAX_INPUT_BYTES`, `CSS_PARSER_MAX_NESTING_DEPTH`, `CSS_PARSER_MAX_VALUES`, `CSS_PARSER_MAX_BODY_BYTES`).

## Next

- [Parsing and rendering](parsing-and-rendering.md) covers strict mode, AST types, specificity, and `OutputFormat`.
- [Cookbook](cookbook.md) shows complete end-to-end tasks.
- [Security](security.md) explains the default untrusted-input limits.
