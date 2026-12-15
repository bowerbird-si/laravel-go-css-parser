# Laravel Go CSS Parser

Go port of `sabberworm/php-css-parser` v9.5.0 for parsing CSS stylesheets into a mutable AST, querying selectors and values, and rendering formatted output.

It ships a zero-dependency Go core package (`cssparser`) backed by 112 PHP-generated parity fixtures and a Laravel for Go adapter (`laravelcssparser`) with bounded HTTP request parsing and CSS response helpers.

## Reading order

| If you want to... | Read |
| --- | --- |
| Install the module and parse your first stylesheet | [Getting started](getting-started.md) |
| Understand parser settings, AST nodes, selectors, and `OutputFormat` | [Parsing and rendering](parsing-and-rendering.md) |
| Follow end-to-end recipes for scoping, rewriting, and HTTP endpoints | [Cookbook](cookbook.md) |
| Move code from PHP `sabberworm/php-css-parser` to Go | [Migrating from PHP](migrating-from-php.md) |
| Fix parse errors, `calc()` failures, or resource limit errors | [Troubleshooting](troubleshooting.md) |
| Review trust boundaries, resource limits, and safe CSS output | [Security](security.md) |

Community package, not affiliated with Laravel.
