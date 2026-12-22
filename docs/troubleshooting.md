# Troubleshooting

Diagnose and fix common parse errors, strict-mode rejections, rendering errors, and resource-limit failures in `laravel-go-css-parser`.

## Parse and render failures

### `ErrUnexpectedToken` inside `calc()` expressions

- **Symptom:** Strict mode fails on `width: calc(100%-20px);` or `width: calc(100% +20px);` with `ErrUnexpectedToken`.
- **Cause:** CSS requires whitespace on both sides of binary `+` and `-` operators inside `calc()`. `*` and `/` do not require surrounding spaces.
- **Fix:** Add spaces around `+` and `-` (`calc(100% - 20px)`), or keep lenient mode enabled if you need to skip invalid declarations in external CSS.

### `ErrUnexpectedToken` on `@charset`

- **Symptom:** Strict mode returns `@charset must be the first parseable token in a document` or `@charset may only occur in root document`.
- **Cause:** A `@charset` rule appeared after another rule or inside a nested block such as `@media`.
- **Fix:** Place `@charset` as the first rule at the root of the stylesheet.

### `ErrOutput` when calling `Document.Render`

- **Symptom:** `doc.Render(format)` fails with `ErrOutput` (`Attempt to print declaration block with missing selector`).
- **Cause:** Every selector was removed from a `*DeclarationBlock` via `RemoveSelector` or `SetSelectors(nil)`.
- **Fix:** Remove empty blocks from their parent list (`doc.Remove(block)`), or call `format.BeLenient()` / `format.SetIgnoreExceptions(true)` to skip selector-less blocks during rendering.

### `ErrLimitExceeded` on large or deeply nested CSS

- **Symptom:** `Parse` or `laravelcssparser.ParseRequest` fails with `ErrLimitExceeded` (`input_bytes`, `nesting_depth`, `values`, or `body_bytes`), even in lenient mode.
- **Cause:** The stylesheet exceeded one of the default safety limits (`10 MiB` input, depth `64`, `200,000` AST elements, or `1 MiB` HTTP body).
- **Fix:** For trusted, larger stylesheets, raise the relevant cap on `Settings` (`WithMaxInputBytes`, `WithMaxNestingDepth`, `WithMaxValues`) or `laravelcssparser.Config` (`MaxBodyBytes`). Keep explicit bounds for untrusted input.

### `ErrInvalidUTF8` on non-UTF-8 stylesheets

- **Symptom:** `Parse` returns `ErrInvalidUTF8` (`the CSS is not valid UTF-8`).
- **Cause:** The input is not valid UTF-8, for example bytes in a legacy charset such as `windows-1252` or `iso-8859-1`. The port reads its text as UTF-8 whatever the charset settings say; PHP reads the text in the charset of the default setting or of an `@charset` rule.
- **Fix:** Decode the input to UTF-8 before parsing. The charset settings only affect case folding and escape decoding.

### `ErrCharset` on Unicode escapes

- **Symptom:** `Parse` returns `ErrCharset` when parsing `\1D11E` or another high code point.
- **Cause:** The active charset (for example `iso-8859-1` or `us-ascii`) cannot represent that Unicode code point, or the charset name is unsupported.
- **Fix:** Use `"utf-8"` as the default or `@charset` encoding.

## FAQ

### Why do `rgb(0, 119, 0)` and `#007700` render as `#070`?

By default, `OutputFormat` has `RGBHashNotation` enabled, matching `sabberworm/php-css-parser`. Disable it with `cssparser.NewOutputFormat().SetRGBHashNotation(false)` to keep `rgb(0,119,0)`.

### Why are comments missing from default `doc.Render(nil)` output?

`NewOutputFormat()` and `NewCompactOutputFormat()` omit comments by default, matching PHP. Use `NewPrettyOutputFormat()` or call `.SetRenderComments(true)` on your `OutputFormat` to preserve comments.

### Does the parser resolve `@import` files or `url()` assets?

No. `@import` and `url()` are parsed into AST nodes only; the package never opens network connections or reads referenced paths from disk.
