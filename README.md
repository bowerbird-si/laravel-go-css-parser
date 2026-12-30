# laravel-go-css-parser

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-css-parser/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-css-parser/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-css-parser) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-css-parser/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%20263%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`sabberworm/php-css-parser`](https://github.com/MyIntervals/PHP-CSS-Parser): CSS parser, document AST, mutation, and OutputFormat renderer. Community package, not affiliated with Laravel.

It reproduces `sabberworm/php-css-parser` v9.5.0 behaviour in a zero-dependency Go core package (`cssparser`) plus a Laravel for Go adapter (`laravelcssparser`), with default input size, nesting depth, and AST element count bounds and zero network or filesystem fetches for `@import` or `url()`.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-css-parser@latest
```

```go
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
```

The same code is in [`example_test.go`](example_test.go); CI compiles and runs it.

## PHP parity

<!-- kit:parity -->
Follows [sabberworm/php-css-parser](https://github.com/MyIntervals/PHP-CSS-Parser) 9.5.0 (commit `f284e63b6e89`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 43 | 39 | 4 | 0 | 263 | 2026-12-22 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-css-parser/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

Of the abilities in `parity.toml`, all but four are covered with PHP fixtures; those four differ on purpose and are listed below with the other practical differences from running the PHP library directly:

- **Default untrusted-input limits:** `Settings` enforces `DefaultMaxInputBytes` (10 MiB), `DefaultMaxNestingDepth` (64), and `DefaultMaxValues` (200,000) and returns `ErrLimitExceeded` even in lenient mode; pass `0` to disable an individual limit.
- **No v8 shorthand methods:** Following `sabberworm/php-css-parser` v9.5.0 (which removed v8's `expandShorthands` / `createShorthands` helpers), shorthand expansion and creation are not included.
- **Pure Go charsets:** Unicode escape conversion supports `utf-8`, `us-ascii`, `iso-8859-1`, `iso-8859-15`, `windows-1252`, `utf-16be`, and `utf-16le` with no C `iconv` dependency. PHP reads the text in the charset that the default charset setting or an `@charset` rule names, wherever that rule appears; the port keeps the text it was given, so decode bytes before parsing.
- **Number formatting:** `Size` uses PHP’s default `precision=14`. Other PHP settings can change the rendered digits.
- **Text is always read as characters:** with multibyte support off, PHP reads single bytes: it counts positions and quoted error snippets in bytes and fails with a `RuntimeException` on most input that is not ASCII. The port keeps reading characters; the setting only limits case folding and whitespace to ASCII.
- **Dense lists after `Remove`:** a PHP list keeps a gap where an item was removed, and `replace()` and `insertBefore()` then act on a later item or append. The port's lists are dense, so both act on the item they are given.
- **Searching after a rename:** PHP files each declaration under the property name it was added with and keeps searching by that name, so a declaration renamed with `SetPropertyName` is still found and removed under its old name. The port searches by the current property name.
- **Inputs that fail inside PHP:** where PHP itself stops with a `TypeError` or a `ValueError` (an `@namespace` rule whose prefix or URL is not a string, an `@charset` rule that names no known encoding), the port parses on or returns a typed error.

See [docs/migrating-from-php.md](docs/migrating-from-php.md) for the full PHP-to-Go mapping.

## Installation and configuration

Install the module with `go get github.com/bowerbird-si/laravel-go-css-parser@latest`. Import `github.com/bowerbird-si/laravel-go-css-parser` for the stdlib-only core package, or register `laravelcssparser.New()` from `github.com/bowerbird-si/laravel-go-css-parser/laravelcssparser` in your Laravel for Go application for environment-driven settings and bounded HTTP helpers.

See the [guide](docs/index.md) for full documentation, cookbook recipes, and security notes.

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-css-parser` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
37 tests · 263 PHP fixtures · 3 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-css-parser`](https://github.com/bowerbird-si/laravel-rust-css-parser): the Rust version of this package.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [sabberworm/php-css-parser](https://github.com/MyIntervals/PHP-CSS-Parser). Its licence notice is in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
