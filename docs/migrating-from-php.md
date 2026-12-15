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
| `Document::getAllValues($el, $pat, $inFn)` | `doc.AllValues(el, pat, inFn)` |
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

- **All 38 parity rows are covered (`0` diverged):** Parse trees, rendered CSS, selector specificity, mutations, and strict-mode error kinds match `sabberworm/php-css-parser` v9.5.0 across 112 PHP-generated fixtures.
- **No shorthand expand/create helpers:** `sabberworm/php-css-parser` v9.0 removed the v8 shorthand expansion/creation methods (`expandShorthands`, `createShorthands`). Because this port follows v9.5.0, those v8 methods are not present.
- **Default untrusted-input bounds:** `Settings` applies `DefaultMaxInputBytes` (10 MiB), `DefaultMaxNestingDepth` (64), and `DefaultMaxValues` (200,000) by default. Exceeding a cap returns `ErrLimitExceeded` even in lenient mode; pass `0` to disable an individual cap when parsing trusted local files.
- **Dense list slices:** Go slices remain densely indexed after `Remove()`, so calling `Replace()` after `Remove()` replaces the exact target item rather than shifting by a sparse array key.
- **Pure Go charsets:** Unicode escape conversion supports `utf-8`, `us-ascii`, `iso-8859-1`, `iso-8859-15`, `windows-1252`, `utf-16be`, and `utf-16le` with no C `iconv` dependency.
- **Unquoted keywords use `RawValue`:** Where PHP returns a raw `string` for keywords like `red`, `bold`, or `sans-serif`, Go returns `cssparser.RawValue("red")`. Quoted CSS strings are `*cssparser.CSSString`.
