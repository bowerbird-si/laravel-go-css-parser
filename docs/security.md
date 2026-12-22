# Security

Review the trust boundaries, default resource limits, and application-level responsibilities when parsing untrusted CSS stylesheets.

For vulnerability disclosure instructions and supported release lines, see [SECURITY.md](../SECURITY.md). For the full threat analysis, see [design/threat-model.md](../design/threat-model.md).

## Trust boundaries

This package treats all CSS input as untrusted. It is a **parser, AST, and renderer** — not a CSS sanitizer. Applications that render parsed CSS into HTML pages or serve user-supplied themes to other users must apply their own allowlists and output encoding.

## What this package enforces

- **Input size limit (`DefaultMaxInputBytes` = 10 MiB):** Checked before tokenization; configurable via `Settings.WithMaxInputBytes`.
- **Nesting depth limit (`DefaultMaxNestingDepth` = 64):** Enforced across nested block at-rules (`@media`, `@supports`, `@layer`, etc.), `calc()` parentheses, nested CSS functions, color functions, and selector parentheses.
- **AST element limit (`DefaultMaxValues` = 200,000):** Caps total parsed list items, declarations, selectors, values, and comments per parse to prevent CPU or memory amplification from flat stylesheets.
- **Limits hold in lenient mode:** Exceeding any resource bound always returns `cssparser.ErrLimitExceeded` (`*cssparser.LimitError`) and is never swallowed by lenient error recovery.
- **Strictly offline parsing:** `@import` and `url()` directives are stored as inert AST nodes (`*Import`, `*URL`). Neither the core package nor the adapter performs network requests or filesystem reads on CSS URLs.
- **No recursion on input size:** nesting is the only thing that recurses, and the depth limit bounds it. Every other loop, including the lenient recovery from stray closing braces, malformed values and unterminated strings, advances through the input.
- **Every value checked:** a hex colour is measured before anything indexes it, whatever characters it holds.
- **Linear-time selector validation:** `IsValidSelector`, `IsValidKeyframeSelector`, and compound selector parsing use linear-time scanners without backtracking regular expressions.
- **Bounded HTTP reads and safe CSS headers:** `laravelcssparser.Service.ParseRequest` and `ParseUpload` cap reads with `Config.MaxBodyBytes` (default 1 MiB). `Service.Response` sets `Content-Type: text/css; charset=utf-8` and `X-Content-Type-Options: nosniff`, and `Download` rejects path separators and control characters in filenames.

## What your application must still do

- **Filter `url()` and `@import` targets:** Inspect `*cssparser.Import` and `*cssparser.URL` nodes and enforce an explicit scheme/origin allowlist (for example `https://` only, rejecting `javascript:`, `data:`, and internal hosts) before serving CSS to browsers.
- **Prevent `</style>` breakout in HTML:** If you embed rendered CSS inside an inline `<style>` tag, escape or reject `</style` sequences, or serve CSS from an external endpoint with `Content-Type: text/css; charset=utf-8` and a Content-Security-Policy (`style-src`).
- **Allowlist properties and selectors:** If untrusted users can style shared pages, strip unexpected properties (such as `position: fixed`, `z-index`, or `content` data exfiltration patterns) and scope selectors to an isolated container.
- **Keep resource caps tight for public endpoints:** Lower `MaxBodyBytes`, `MaxInputBytes`, `MaxNestingDepth`, and `MaxValues` to match the largest stylesheet your endpoint actually expects.
