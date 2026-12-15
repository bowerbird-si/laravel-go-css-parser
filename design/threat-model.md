# Threat model: laravel-go-css-parser

This document defines the security boundaries, threats, and mitigations for
`github.com/bowerbird-si/laravel-go-css-parser` (core package `cssparser` and
Laravel for Go adapter `laravelcssparser`).

## Assets and trust boundaries

- **Untrusted input:** CSS stylesheets supplied by external users, uploaded theme
  files, third-party HTML emails, or HTTP request bodies.
- **Trusted callers:** Application code that parses stylesheets into an AST,
  inspects or mutates declarations and selectors, and renders CSS output.
- **Out of scope:** CSS sanitization (deciding which properties, selectors, or
  URLs are safe for browser execution) is the application's responsibility. This
  package is a parser, AST, and renderer, not an HTML/CSS sanitizer.

## Threat analysis and mitigations

| Threat | Attack vector | Mitigation in this package |
| --- | --- | --- |
| **Memory exhaustion via oversized stylesheets** | Multi-hundred-megabyte CSS input or HTTP request body | Core enforces `DefaultMaxInputBytes` (10 MiB, configurable via `Settings.WithMaxInputBytes`) before tokenization. Adapter `ParseRequest` enforces `Config.MaxBodyBytes` (1 MiB default) via `io.LimitReader`. |
| **Stack overflow via deep nesting** | Thousands of nested `@media { @media { ...`, `calc((((...`, nested CSS functions `fn(fn(...`, or nested selector parentheses `:not(:not(...` | Core enforces `DefaultMaxNestingDepth` (64, configurable via `Settings.WithMaxNestingDepth`) across at-rule blocks, `calc()`, function calls, color functions, and selector parentheses. Exceeding the limit returns `ErrLimitExceeded` even in lenient mode. |
| **CPU/memory amplification via huge flat stylesheets** | Hundreds of thousands of rules, declarations, values, or comments | Core enforces `DefaultMaxValues` (200,000, configurable via `Settings.WithMaxValues`) across parsed list items, declarations, selectors, values, and comments. Exceeding the limit returns `ErrLimitExceeded` even in lenient mode. |
| **SSRF / local file disclosure via CSS directives** | `@import url("http://169.254.169.254/...")` or `background: url("file:///etc/passwd")` | The parser is purely in-memory and never opens network connections, spawns processes, or reads filesystem paths referenced by `@import` or `url()`. Root package `cssparser` imports only Go standard library packages and zero `net`/`os` I/O packages. |
| **ReDoS in selector validation or specificity** | Pathological selectors with long runs of quotes, escapes, or invalid trailing characters | `IsValidSelector`, `IsValidKeyframeSelector`, and compound selector validation use linear-time O(n) hand-written scanners with zero backtracking. `CalculateSpecificity` uses Go's RE2 `regexp` engine, which guarantees linear-time matching. |
| **Infinite loops in lenient error recovery** | Malformed tokens, unclosed comments, unclosed strings, or stray braces | Lenient recovery in `parseList` always advances by at least one character if a failed parse consumes nothing, unclosed comments jump to EOF, and unclosed `calc()` parentheses terminate cleanly on EOF. All three parsers have committed fuzz targets. |
| **Invalid UTF-8 smuggling** | Raw non-UTF-8 byte sequences in UTF-8 mode | When multibyte support is enabled with UTF-8 charset, `utf8.ValidString` is verified upfront and invalid bytes fail with `ErrInvalidUTF8`. |
| **MIME sniffing on CSS HTTP responses** | Browser misinterpreting rendered CSS served by an HTTP endpoint | Adapter `Service.Response` sets `Content-Type: text/css; charset=utf-8` and `X-Content-Type-Options: nosniff`. |
| **CSS injection / XSS when embedding rendered CSS in HTML** | Unsanitized user CSS containing `</style>` or `javascript:` URLs rendered into an inline `<style>` tag | Documented in `docs/security.md`: applications must validate URL schemes (`url()` and `@import`) and escape or serve rendered CSS as an external stylesheet with CSP rather than raw inline `<style>` text. |

## Verification

- Unit tests in `security_test.go` exercise all resource limits (in both strict
  and lenient modes), invalid UTF-8 rejection, linear-time selector validation,
  and offline `@import`/`url()` handling.
- Fuzz targets in `fuzz_test.go` (`FuzzParseLenient`, `FuzzParseStrict`,
  `FuzzSelector`) exercise malformed inputs with committed seed corpora under
  `testdata/fuzz/`.
- `stdlib_test.go` enforces that the root `cssparser` package imports only the Go
  standard library.
