# Migrating from PHP

Map `sabberworm/php-css-parser` v9.5.0 classes, methods, and exceptions directly to `laravel-go-css-parser` idioms and review operational differences.

## Before and after

PHP (`sabberworm/php-css-parser` v9.5.0):

```php
use Sabberworm\CSS\OutputFormat;
use Sabberworm\CSS\Parser;
use Sabberworm\CSS\Settings;

$settings = Settings::create()->beStrict();
$document = (new Parser($css, $settings))->parse();

foreach ($document->getAllRuleSets() as $ruleSet) {
    $ruleSet->removeMatchingDeclarations('font-');
}

echo $document->render(OutputFormat::createCompact());
```

Go (`laravel-go-css-parser`):

```go
settings := cssparser.NewSettings().BeStrict()
doc, err := cssparser.NewParser(css, settings).Parse()
if err != nil {
	return err
}

for _, rs := range doc.AllRuleSets() {
	rs.RemoveMatchingDeclarations("font-")
}

out, err := doc.Render(cssparser.NewCompactOutputFormat())
```

## API mapping

| PHP (`Sabberworm\CSS\...`) | Go (`cssparser`) |
| --- | --- |
| `new Parser($css, $settings, $line)` | `cssparser.NewParser(css, settings, line)` |
| `$parser->parse()` | `parser.Parse()` or `cssparser.Parse(css, settings)` |
| `Settings::create()->beStrict()` | `cssparser.NewSettings().BeStrict()` |
| `Settings::withLenientParsing($b)` | `settings.WithLenientParsing(b)` |
| `Settings::withDefaultCharset($c)` | `settings.WithDefaultCharset(c)` |
| `Settings::withMultibyteSupport($b)` | `settings.WithMultibyteSupport(b)` |
| `Document::getContents()` / `append()` / `prepend()` | `doc.Contents()` / `doc.Append()` / `doc.Prepend()` |
| `Document::getAllDeclarationBlocks()` | `doc.AllDeclarationBlocks()` |
| `Document::getAllRuleSets()` | `doc.AllRuleSets()` |
| `Document::getAllValues($el, $pat, $inFn)` | `doc.AllValues(el, inFn, pat)` (omit `$pat` for no pattern) |
| `Document::getSelectorsBySpecificity($q)` | `doc.SelectorsBySpecificity(q)` |
| `CSSList::removeDeclarationBlockBySelector($s, $all)` | `doc.RemoveDeclarationBlockBySelector(sels, all)` or `doc.RemoveDeclarationBlockBySelectorString(s, all)` |
| `DeclarationBlock::getSelectors()` / `setSelectors()` | `block.Selectors()` / `block.SetSelectors()` / `block.SetSelectorsFromString()` |
| `RuleSet::addDeclaration($d, $sib)` | `rs.AddDeclaration(d, sib)` |
| `RuleSet::getDeclarations($pat)` | `rs.Declarations(pat)` |
| `RuleSet::getDeclarationsAssociative($pat)` | `rs.DeclarationsAssociative(pat)` |
| `RuleSet::removeDeclaration($d)` | `rs.RemoveDeclaration(d)` |
| `RuleSet::removeMatchingDeclarations($pat)` | `rs.RemoveMatchingDeclarations(pat)` |
| `Declaration::getPropertyName()` / `getValue()` / `getIsImportant()` | `decl.PropertyName()` / `decl.Value()` / `decl.IsImportant()` |
| Plain PHP `string` declaration values | `cssparser.RawValue` (quoted strings remain `*cssparser.CSSString`) |
| `OutputFormat::create()` / `createCompact()` / `createPretty()` | `cssparser.NewOutputFormat()` / `NewCompactOutputFormat()` / `NewPrettyOutputFormat()` |
| `SpecificityCalculator::calculate($sel)` | `cssparser.CalculateSpecificity(sel)` |

## Error mapping

| PHP exception | Go sentinel (`errors.Is`) |
| --- | --- |
| `SourceException` | `cssparser.ErrSource` (also `*cssparser.SourceError`) |
| `UnexpectedTokenException` | `cssparser.ErrUnexpectedToken` (also matches `ErrSource`) |
| `UnexpectedEOFException` | `cssparser.ErrUnexpectedEOF` (also matches `ErrUnexpectedToken` and `ErrSource`) |
| `OutputException` | `cssparser.ErrOutput` (also matches `ErrSource`) |
| `\UnexpectedValueException` | `cssparser.ErrInvalidValue` |

## Migration notes and differences

- **Four of the 43 abilities differ on purpose:** parse trees, rendered CSS, selector specificity, mutations, and strict-mode error kinds match `sabberworm/php-css-parser` v9.5.0 across 263 PHP-generated fixtures. The four differences follow, and the README lists them with their `parity.toml` rows.
- **No shorthand expand/create helpers:** `sabberworm/php-css-parser` v9.0 removed the v8 shorthand expansion/creation methods (`expandShorthands`, `createShorthands`). Because this port follows v9.5.0, those v8 methods are not present.
- **Default untrusted-input bounds:** `Settings` applies `DefaultMaxInputBytes` (10 MiB), `DefaultMaxNestingDepth` (64), and `DefaultMaxValues` (200,000) by default. Exceeding a cap returns `ErrLimitExceeded` even in lenient mode; pass `0` to disable an individual cap when parsing trusted local files.
- **Dense lists after `Remove`:** a PHP list keeps a gap where an item was removed, and `replace()` and `insertBefore()` then act on a later item or append. Go lists are dense, so both act on the item they are given.
- **Searching after a rename:** PHP files each declaration under the property name it was added with and keeps searching by that name, so a declaration renamed with `setPropertyName()` is still found and removed under its old name. The port's `Declarations(pattern)`, `DeclarationsAssociative(pattern)` and `RemoveMatchingDeclarations(pattern)` go by the current name.
- **Pure Go charsets:** Unicode escape conversion supports `utf-8`, `us-ascii`, `iso-8859-1`, `iso-8859-15`, `windows-1252`, `utf-16be`, and `utf-16le` with no C `iconv` dependency. The parser reads its input as UTF-8 whatever the charset says; PHP reads the text in the charset that the default charset setting or an `@charset` rule names, so decode bytes before parsing.
- **Multibyte support off:** PHP then reads single bytes, counts positions in bytes and fails with a `RuntimeException` on most input that is not ASCII. The port still reads characters; the setting only limits case folding and whitespace to ASCII.
- **Inputs that fail inside PHP:** where PHP stops with a `TypeError` or a `ValueError`, the port parses on or returns a `SourceError`. That is an `@namespace` rule whose prefix or URL is not a string, and an `@charset` rule that names no known encoding.
- **Deprecated `Rule` names:** the `addRule`, `getRules`, `getRulesAssoc`, `setRules`, `removeRule`, `removeMatchingRules` and `removeAllRules` aliases and the `Rule` type are there as `AddRule`, `GetRules`, `GetRulesAssoc`, `SetRules`, `RemoveRule`, `RemoveMatchingRules`, `RemoveAllRules`, `Rule`, `GetRule` and `SetRule`.
- **Unquoted keywords use `RawValue`:** Where PHP returns a raw `string` for keywords like `red`, `bold`, or `sans-serif`, Go returns `cssparser.RawValue("red")`. Quoted CSS strings are `*cssparser.CSSString`.

## Comparing output

Size rendering assumes PHP's default `precision=14`. Set it to 14 when comparing rendered numbers.
With multibyte support off, PHP counts positions and quoted error snippets in bytes. Both ports
count characters, so a five-character snippet can contain more than five bytes.

Go accepts 10 MiB and counts up to 200,000 elements across the document. Rust accepts 4 MiB,
counts up to 100,000 nodes and allows 4,096 values per declaration. Both default to depth 64.
The parsers count different units. Go counts individual components in one budget, while Rust
also tracks declaration length separately. Keep the existing defaults when upgrading, or set
explicit limits if the same stylesheet has to pass both parsers.
