# Parsing and rendering

Configure lenient or strict parsing with `Settings`, traverse and mutate the document AST, and format output with `OutputFormat`.

## Parser settings

Start from `cssparser.NewSettings()` and chain only the options you need:

| Method | Default | Purpose |
| --- | --- | --- |
| `WithLenientParsing(bool)` | `true` | Skip malformed declarations, invalid selectors, and unclosed comments |
| `BeStrict()` | — | Shortcut for `WithLenientParsing(false)`; returns typed errors on syntax issues |
| `WithDefaultCharset(string)` | `"utf-8"` | Charset for case folding and escape decoding; the text is always read as UTF-8 |
| `WithMultibyteSupport(bool)` | `true` | Unicode case folding and Unicode whitespace; off, ASCII only |
| `WithMaxInputBytes(int)` | `10 MiB` | Upper bound on input size in bytes (`<= 0` disables) |
| `WithMaxNestingDepth(int)` | `64` | Maximum nesting depth for at-rules, `calc()`, functions, and selector parens |
| `WithMaxValues(int)` | `200000` | Maximum total parsed AST items, declarations, selectors, values, and comments |

Pass `*Settings` to `cssparser.Parse(css, settings)` or `cssparser.NewParser(css, settings, startLine)`.

## Document AST

`Parser.Parse` returns a `*cssparser.Document` whose child items implement `cssparser.ListItem`:

- **At-rules:** `*Charset` (`@charset`), `*Import` (`@import`), `*CSSNamespace` (`@namespace`), `*KeyFrame` (`@keyframes` and vendor-prefixed variants), `*AtRuleBlockList` (`@media`, `@supports`, `@container`, `@layer` blocks, `@scope`, `@starting-style`, `@document`, `@region-style`, `@font-feature-values`), `*AtRuleSet` (`@font-face`, `@page`, and generic block at-rules with declarations), and `*AtRuleStatement` (semicolon-terminated at-rules such as `@layer base, theme;`).
- **Declaration blocks and rule sets:** `*DeclarationBlock` holds `[]*Selector` and a `*RuleSet`. Both `*DeclarationBlock`, `*RuleSet`, and `*AtRuleSet` implement `DeclarationList`.
- **Declarations:** `*Declaration` stores `PropertyName()`, `Value()`, `IsImportant()`, `Comments()`, and source `(LineNumber(), ColumnNumber())`. Custom properties (`--token-Name`) preserve case; regular properties are lowercased.
- **Values:** `RawValue` (unquoted keywords, operators, and unicode ranges), `*Size`, `*Color`, `*CSSString`, `*URL`, `*RuleValueList`, `*CalcRuleValueList`, `*LineName`, `*CSSFunction`, and `*CalcFunction`.

### Query helpers

On `*Document` and `*AtRuleBlockList`:

- `AllDeclarationBlocks()` returns every `*DeclarationBlock` recursively.
- `AllRuleSets()` returns every `RuleSetItem` (`*RuleSet` and `*AtRuleSet`) recursively.
- `AllValues(element, searchInFunctionArguments, ruleSearchPattern...)` collects non-raw `Value` nodes recursively. Without a pattern it takes every declaration; an empty pattern takes only the declarations with an empty property name. A pattern ending in `-` (for example `"font-"`) matches both `"font"` and `"font-*"`.
- `Document.SelectorsBySpecificity(filter)` filters selectors across the document using `""`, `"100"`, `"== 11"`, `"< 100"`, `"<= 100"`, `"> 100"`, or `">= 100"`.

## OutputFormat presets and options

Pass an `*OutputFormat` to `doc.Render(format)`:

- `cssparser.NewOutputFormat()`: default single-line blocks separated by `\n`, RGB hex shorthand enabled, comments omitted.
- `cssparser.NewCompactOutputFormat()`: minified CSS with no trailing semicolon on the last declaration in each block.
- `cssparser.NewPrettyOutputFormat()`: indented multi-line blocks with `, ` list spacing and comments enabled.

Custom formatting methods on `*OutputFormat`:

- Spacing: `SetSpaceAfterRuleName`, `SetSpaceBeforeRules`, `SetSpaceBetweenRules`, `SetSpaceAfterRules`, `SetSpaceBeforeBlocks`, `SetSpaceBetweenBlocks`, `SetSpaceAfterBlocks`, `SetSpaceBeforeOpeningBrace`, `SetSpaceBeforeSelectorSeparator`, `SetSpaceAfterSelectorSeparator`, `SetSpaceAroundSelectorCombinator`, `SetSpaceBeforeListArgumentSeparator`, `SetSpaceBeforeListArgumentSeparators`, `SetSpaceAfterListArgumentSeparator`, `SetSpaceAfterListArgumentSeparators`.
- Indentation: `SetIndentation`, `IndentWithTabs`, `IndentWithSpaces`.
- Content hooks: `SetBeforeAtRuleBlock`, `SetAfterAtRuleBlock`, `SetBeforeDeclarationBlock`, `SetAfterDeclarationBlockSelectors`, `SetAfterDeclarationBlock`.
- Options: `SetStringQuotingType` (`"` or `'`), `SetRGBHashNotation`, `SetSemicolonAfterLastRule`, `SetRenderComments`, `SetIgnoreExceptions`, `BeLenient`.

## Error handling

Parse and render failures return typed errors matched with `errors.Is`:

- `cssparser.ErrSource`: base sentinel for syntax and output errors (`*cssparser.SourceError` carries `LineNumber()`).
- `cssparser.ErrUnexpectedToken`: wraps `ErrSource` for unexpected tokens.
- `cssparser.ErrUnexpectedEOF`: wraps `ErrUnexpectedToken` and `ErrSource` for truncated input.
- `cssparser.ErrOutput`: wraps `ErrSource` when rendering fails (for example a `DeclarationBlock` with no selectors unless `OutputFormat.BeLenient()` is enabled).
- `cssparser.ErrLimitExceeded`: wraps `*cssparser.LimitError` (`Resource`, `Limit`) even in lenient mode.
- `cssparser.ErrInvalidUTF8` and `cssparser.ErrCharset`: invalid UTF-8 bytes or unencodable Unicode escape sequences.
