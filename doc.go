// Package cssparser is a Go port of sabberworm/php-css-parser v9.5.0.
//
// It parses CSS stylesheets in lenient or strict mode into a mutable document
// AST (at-rules, rule sets, declaration blocks, selectors with specificity,
// values, functions, colors, URLs, sizes, and comments) and renders documents
// using default, compact, pretty, or custom OutputFormat settings.
//
// This root package depends only on the Go standard library. It treats all
// stylesheets as untrusted input, enforces configurable bounds on input size,
// nesting depth, and parsed element counts, and never fetches @import or url()
// targets.
//
// Community package, not affiliated with Laravel.
package cssparser
