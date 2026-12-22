# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.1.0] - 2026-12-22

### Added

- Framework-free, stdlib-only core CSS parser (`cssparser`) porting `sabberworm/php-css-parser` v9.5.0: lenient and strict parsing, charset handling, escape decoding, line/column tracking, full document AST (at-rules, rule sets, declaration blocks, selectors with specificity, values, functions, colors, URLs, sizes, comments), AST mutation, and `OutputFormat` rendering (default, compact, pretty, and custom).
- Default untrusted-stylesheet safety limits (`DefaultMaxInputBytes`, `DefaultMaxNestingDepth`, `DefaultMaxValues`), linear-time selector validation, invalid UTF-8 rejection, offline `@import`/`url()` handling, threat model (`design/threat-model.md`), and Go fuzz targets with committed seed corpora.
- Laravel for Go adapter package (`laravelcssparser`) for `go.laravel.com` v0.4.0 with `Package` registration, `CSS_PARSER_*` environment configuration, request-scoped `Service`, bounded HTTP request and upload parsing, and CSS response/download helpers with `X-Content-Type-Options: nosniff`.
- Shared PHP parity conformance suite synced from `bowerbird-si/laravel-rust-css-parser` (263 fixtures; of the 43 abilities, 39 are covered and four differ on purpose, each listed in the README) and user documentation (`docs/`, `docs/home.toml`, `README.md`, `cookbook_test.go`).
