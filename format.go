// Provenance: ported from sabberworm/php-css-parser v9.5.0 (MIT).

package cssparser

import (
	"errors"
	"maps"
	"strings"
)

// Renderable is implemented by AST nodes that render to CSS text.
// Matches PHP's Sabberworm\CSS\Renderable.
type Renderable interface {
	// Render serializes the node to CSS using the provided OutputFormat.
	// If format is nil, NewOutputFormat() is used.
	Render(format *OutputFormat) (string, error)
}

// OutputFormat configures how a CSS Document and its AST nodes are rendered.
// Matches PHP's Sabberworm\CSS\OutputFormat.
type OutputFormat struct {
	stringQuotingType                     string
	usesRGBHashNotation                   bool
	renderSemicolonAfterLastRule          bool
	spaceAfterRuleName                    string
	spaceBeforeRules                      string
	spaceAfterRules                       string
	spaceBetweenRules                     string
	spaceBeforeBlocks                     string
	spaceAfterBlocks                      string
	spaceBetweenBlocks                    string
	contentBeforeAtRuleBlock              string
	contentAfterAtRuleBlock               string
	spaceBeforeSelectorSeparator          string
	spaceAfterSelectorSeparator           string
	spaceAroundSelectorCombinator         string
	spaceBeforeListArgumentSeparator      string
	spaceBeforeListArgumentSeparators     map[string]string
	spaceAfterListArgumentSeparator       string
	spaceAfterListArgumentSeparators      map[string]string
	spaceBeforeOpeningBrace               string
	contentBeforeDeclarationBlock         string
	contentAfterDeclarationBlockSelectors string
	contentAfterDeclarationBlock          string
	indentation                           string
	shouldIgnoreExceptions                bool
	shouldRenderComments                  bool
	indentationLevel                      int
}

// NewOutputFormat returns the default OutputFormat.
// Matches PHP's OutputFormat::create().
func NewOutputFormat() *OutputFormat {
	return &OutputFormat{
		stringQuotingType:             `"`,
		usesRGBHashNotation:           true,
		renderSemicolonAfterLastRule:  true,
		spaceAfterRuleName:            " ",
		spaceBetweenBlocks:            "\n",
		spaceAfterSelectorSeparator:   " ",
		spaceAroundSelectorCombinator: " ",
		spaceBeforeOpeningBrace:       " ",
		indentation:                   "\t",
	}
}

// NewCompactOutputFormat returns a minified OutputFormat preset.
// Matches PHP's OutputFormat::createCompact().
func NewCompactOutputFormat() *OutputFormat {
	return NewOutputFormat().
		SetSpaceBeforeRules("").
		SetSpaceBetweenRules("").
		SetSpaceAfterRules("").
		SetSpaceBeforeBlocks("").
		SetSpaceBetweenBlocks("").
		SetSpaceAfterBlocks("").
		SetSpaceAfterRuleName("").
		SetSpaceBeforeOpeningBrace("").
		SetSpaceAfterSelectorSeparator("").
		SetSpaceAroundSelectorCombinator("").
		SetSemicolonAfterLastRule(false).
		SetRenderComments(false)
}

// NewPrettyOutputFormat returns a human-readable, indented OutputFormat preset.
// Matches PHP's OutputFormat::createPretty().
func NewPrettyOutputFormat() *OutputFormat {
	return NewOutputFormat().
		SetSpaceBeforeRules("\n").
		SetSpaceBetweenRules("\n").
		SetSpaceAfterRules("\n").
		SetSpaceBeforeBlocks("\n").
		SetSpaceBetweenBlocks("\n\n").
		SetSpaceAfterBlocks("\n").
		SetSpaceAfterListArgumentSeparators(map[string]string{",": " "}).
		SetRenderComments(true)
}

// Clone returns an independent copy of f.
func (f *OutputFormat) Clone() *OutputFormat {
	if f == nil {
		return NewOutputFormat()
	}
	cp := *f
	if f.spaceBeforeListArgumentSeparators != nil {
		cp.spaceBeforeListArgumentSeparators = maps.Clone(f.spaceBeforeListArgumentSeparators)
	}
	if f.spaceAfterListArgumentSeparators != nil {
		cp.spaceAfterListArgumentSeparators = maps.Clone(f.spaceAfterListArgumentSeparators)
	}
	return &cp
}

func (f *OutputFormat) normalized() *OutputFormat {
	if f == nil {
		return NewOutputFormat()
	}
	return f
}

func (f *OutputFormat) nextLevel() *OutputFormat {
	cp := f.Clone()
	cp.indentationLevel++
	return cp
}

// StringQuotingType returns the quote character used when rendering CSSString values.
// Matches PHP's OutputFormat::getStringQuotingType.
func (f *OutputFormat) StringQuotingType() string {
	return f.normalized().stringQuotingType
}

// SetStringQuotingType sets the quote character (`"` or `'`) used when rendering CSSString values.
// Matches PHP's OutputFormat::setStringQuotingType.
func (f *OutputFormat) SetStringQuotingType(quotingType string) *OutputFormat {
	if quotingType == `"` || quotingType == "'" {
		f.stringQuotingType = quotingType
	}
	return f
}

// UsesRGBHashNotation reports whether numeric RGB colors render in #rgb/#rrggbb notation.
// Matches PHP's OutputFormat::usesRgbHashNotation.
func (f *OutputFormat) UsesRGBHashNotation() bool {
	return f.normalized().usesRGBHashNotation
}

// SetRGBHashNotation controls whether numeric RGB colors render in #rgb/#rrggbb notation.
// Matches PHP's OutputFormat::setRGBHashNotation.
func (f *OutputFormat) SetRGBHashNotation(enabled bool) *OutputFormat {
	f.usesRGBHashNotation = enabled
	return f
}

// ShouldRenderSemicolonAfterLastRule reports whether a trailing semicolon is kept after the last declaration.
// Matches PHP's OutputFormat::shouldRenderSemicolonAfterLastRule.
func (f *OutputFormat) ShouldRenderSemicolonAfterLastRule() bool {
	return f.normalized().renderSemicolonAfterLastRule
}

// SetSemicolonAfterLastRule controls whether a trailing semicolon is rendered after the last declaration.
// Matches PHP's OutputFormat::setSemicolonAfterLastRule.
func (f *OutputFormat) SetSemicolonAfterLastRule(enabled bool) *OutputFormat {
	f.renderSemicolonAfterLastRule = enabled
	return f
}

// SpaceAfterRuleName returns the whitespace inserted after ":" in a declaration.
// Matches PHP's OutputFormat::getSpaceAfterRuleName.
func (f *OutputFormat) SpaceAfterRuleName() string { return f.normalized().spaceAfterRuleName }

// SetSpaceAfterRuleName sets the whitespace inserted after ":" in a declaration.
// Matches PHP's OutputFormat::setSpaceAfterRuleName.
func (f *OutputFormat) SetSpaceAfterRuleName(ws string) *OutputFormat {
	f.spaceAfterRuleName = ws
	return f
}

// SpaceBeforeRules returns the whitespace inserted before the first declaration in a rule set.
// Matches PHP's OutputFormat::getSpaceBeforeRules.
func (f *OutputFormat) SpaceBeforeRules() string { return f.normalized().spaceBeforeRules }

// SetSpaceBeforeRules sets the whitespace inserted before the first declaration in a rule set.
// Matches PHP's OutputFormat::setSpaceBeforeRules.
func (f *OutputFormat) SetSpaceBeforeRules(ws string) *OutputFormat {
	f.spaceBeforeRules = ws
	return f
}

// SpaceAfterRules returns the whitespace inserted after the last declaration in a rule set.
// Matches PHP's OutputFormat::getSpaceAfterRules.
func (f *OutputFormat) SpaceAfterRules() string { return f.normalized().spaceAfterRules }

// SetSpaceAfterRules sets the whitespace inserted after the last declaration in a rule set.
// Matches PHP's OutputFormat::setSpaceAfterRules.
func (f *OutputFormat) SetSpaceAfterRules(ws string) *OutputFormat {
	f.spaceAfterRules = ws
	return f
}

// SpaceBetweenRules returns the whitespace inserted between declarations in a rule set.
// Matches PHP's OutputFormat::getSpaceBetweenRules.
func (f *OutputFormat) SpaceBetweenRules() string { return f.normalized().spaceBetweenRules }

// SetSpaceBetweenRules sets the whitespace inserted between declarations in a rule set.
// Matches PHP's OutputFormat::setSpaceBetweenRules.
func (f *OutputFormat) SetSpaceBetweenRules(ws string) *OutputFormat {
	f.spaceBetweenRules = ws
	return f
}

// SpaceBeforeBlocks returns the whitespace inserted before the first block in a list.
// Matches PHP's OutputFormat::getSpaceBeforeBlocks.
func (f *OutputFormat) SpaceBeforeBlocks() string { return f.normalized().spaceBeforeBlocks }

// SetSpaceBeforeBlocks sets the whitespace inserted before the first block in a list.
// Matches PHP's OutputFormat::setSpaceBeforeBlocks.
func (f *OutputFormat) SetSpaceBeforeBlocks(ws string) *OutputFormat {
	f.spaceBeforeBlocks = ws
	return f
}

// SpaceAfterBlocks returns the whitespace inserted after the last block in a list.
// Matches PHP's OutputFormat::getSpaceAfterBlocks.
func (f *OutputFormat) SpaceAfterBlocks() string { return f.normalized().spaceAfterBlocks }

// SetSpaceAfterBlocks sets the whitespace inserted after the last block in a list.
// Matches PHP's OutputFormat::setSpaceAfterBlocks.
func (f *OutputFormat) SetSpaceAfterBlocks(ws string) *OutputFormat {
	f.spaceAfterBlocks = ws
	return f
}

// SpaceBetweenBlocks returns the whitespace inserted between blocks in a list.
// Matches PHP's OutputFormat::getSpaceBetweenBlocks.
func (f *OutputFormat) SpaceBetweenBlocks() string { return f.normalized().spaceBetweenBlocks }

// SetSpaceBetweenBlocks sets the whitespace inserted between blocks in a list.
// Matches PHP's OutputFormat::setSpaceBetweenBlocks.
func (f *OutputFormat) SetSpaceBetweenBlocks(ws string) *OutputFormat {
	f.spaceBetweenBlocks = ws
	return f
}

// ContentBeforeAtRuleBlock returns content injected before each AtRuleBlockList.
// Matches PHP's OutputFormat::getContentBeforeAtRuleBlock.
func (f *OutputFormat) ContentBeforeAtRuleBlock() string {
	return f.normalized().contentBeforeAtRuleBlock
}

// SetBeforeAtRuleBlock sets content injected before each AtRuleBlockList.
// Matches PHP's OutputFormat::setBeforeAtRuleBlock.
func (f *OutputFormat) SetBeforeAtRuleBlock(content string) *OutputFormat {
	f.contentBeforeAtRuleBlock = content
	return f
}

// ContentAfterAtRuleBlock returns content injected after each AtRuleBlockList.
// Matches PHP's OutputFormat::getContentAfterAtRuleBlock.
func (f *OutputFormat) ContentAfterAtRuleBlock() string {
	return f.normalized().contentAfterAtRuleBlock
}

// SetAfterAtRuleBlock sets content injected after each AtRuleBlockList.
// Matches PHP's OutputFormat::setAfterAtRuleBlock.
func (f *OutputFormat) SetAfterAtRuleBlock(content string) *OutputFormat {
	f.contentAfterAtRuleBlock = content
	return f
}

// SpaceBeforeSelectorSeparator returns the whitespace inserted before "," between selectors.
// Matches PHP's OutputFormat::getSpaceBeforeSelectorSeparator.
func (f *OutputFormat) SpaceBeforeSelectorSeparator() string {
	return f.normalized().spaceBeforeSelectorSeparator
}

// SetSpaceBeforeSelectorSeparator sets the whitespace inserted before "," between selectors.
// Matches PHP's OutputFormat::setSpaceBeforeSelectorSeparator.
func (f *OutputFormat) SetSpaceBeforeSelectorSeparator(ws string) *OutputFormat {
	f.spaceBeforeSelectorSeparator = ws
	return f
}

// SpaceAfterSelectorSeparator returns the whitespace inserted after "," between selectors.
// Matches PHP's OutputFormat::getSpaceAfterSelectorSeparator.
func (f *OutputFormat) SpaceAfterSelectorSeparator() string {
	return f.normalized().spaceAfterSelectorSeparator
}

// SetSpaceAfterSelectorSeparator sets the whitespace inserted after "," between selectors.
// Matches PHP's OutputFormat::setSpaceAfterSelectorSeparator.
func (f *OutputFormat) SetSpaceAfterSelectorSeparator(ws string) *OutputFormat {
	f.spaceAfterSelectorSeparator = ws
	return f
}

// SpaceAroundSelectorCombinator returns the whitespace inserted around selector combinators.
// Matches PHP's OutputFormat::getSpaceAroundSelectorCombinator.
func (f *OutputFormat) SpaceAroundSelectorCombinator() string {
	return f.normalized().spaceAroundSelectorCombinator
}

// SetSpaceAroundSelectorCombinator sets the whitespace inserted around selector combinators.
// Matches PHP's OutputFormat::setSpaceAroundSelectorCombinator.
func (f *OutputFormat) SetSpaceAroundSelectorCombinator(ws string) *OutputFormat {
	f.spaceAroundSelectorCombinator = ws
	return f
}

// SpaceBeforeListArgumentSeparator returns the default whitespace before a value list separator.
// Matches PHP's OutputFormat::getSpaceBeforeListArgumentSeparator.
func (f *OutputFormat) SpaceBeforeListArgumentSeparator() string {
	return f.normalized().spaceBeforeListArgumentSeparator
}

// SetSpaceBeforeListArgumentSeparator sets the default whitespace before a value list separator.
// Matches PHP's OutputFormat::setSpaceBeforeListArgumentSeparator.
func (f *OutputFormat) SetSpaceBeforeListArgumentSeparator(ws string) *OutputFormat {
	f.spaceBeforeListArgumentSeparator = ws
	return f
}

// SpaceBeforeListArgumentSeparators returns per-separator whitespace before value list separators.
// Matches PHP's OutputFormat::getSpaceBeforeListArgumentSeparators.
func (f *OutputFormat) SpaceBeforeListArgumentSeparators() map[string]string {
	return maps.Clone(f.normalized().spaceBeforeListArgumentSeparators)
}

// SetSpaceBeforeListArgumentSeparators sets per-separator whitespace before value list separators.
// Matches PHP's OutputFormat::setSpaceBeforeListArgumentSeparators.
func (f *OutputFormat) SetSpaceBeforeListArgumentSeparators(m map[string]string) *OutputFormat {
	f.spaceBeforeListArgumentSeparators = maps.Clone(m)
	return f
}

// SpaceAfterListArgumentSeparator returns the default whitespace after a value list separator.
// Matches PHP's OutputFormat::getSpaceAfterListArgumentSeparator.
func (f *OutputFormat) SpaceAfterListArgumentSeparator() string {
	return f.normalized().spaceAfterListArgumentSeparator
}

// SetSpaceAfterListArgumentSeparator sets the default whitespace after a value list separator.
// Matches PHP's OutputFormat::setSpaceAfterListArgumentSeparator.
func (f *OutputFormat) SetSpaceAfterListArgumentSeparator(ws string) *OutputFormat {
	f.spaceAfterListArgumentSeparator = ws
	return f
}

// SpaceAfterListArgumentSeparators returns per-separator whitespace after value list separators.
// Matches PHP's OutputFormat::getSpaceAfterListArgumentSeparators.
func (f *OutputFormat) SpaceAfterListArgumentSeparators() map[string]string {
	return maps.Clone(f.normalized().spaceAfterListArgumentSeparators)
}

// SetSpaceAfterListArgumentSeparators sets per-separator whitespace after value list separators.
// Matches PHP's OutputFormat::setSpaceAfterListArgumentSeparators.
func (f *OutputFormat) SetSpaceAfterListArgumentSeparators(m map[string]string) *OutputFormat {
	f.spaceAfterListArgumentSeparators = maps.Clone(m)
	return f
}

// SpaceBeforeOpeningBrace returns the whitespace inserted before "{".
// Matches PHP's OutputFormat::getSpaceBeforeOpeningBrace.
func (f *OutputFormat) SpaceBeforeOpeningBrace() string {
	return f.normalized().spaceBeforeOpeningBrace
}

// SetSpaceBeforeOpeningBrace sets the whitespace inserted before "{".
// Matches PHP's OutputFormat::setSpaceBeforeOpeningBrace.
func (f *OutputFormat) SetSpaceBeforeOpeningBrace(ws string) *OutputFormat {
	f.spaceBeforeOpeningBrace = ws
	return f
}

// ContentBeforeDeclarationBlock returns content injected before each DeclarationBlock.
// Matches PHP's OutputFormat::getContentBeforeDeclarationBlock.
func (f *OutputFormat) ContentBeforeDeclarationBlock() string {
	return f.normalized().contentBeforeDeclarationBlock
}

// SetBeforeDeclarationBlock sets content injected before each DeclarationBlock.
// Matches PHP's OutputFormat::setBeforeDeclarationBlock.
func (f *OutputFormat) SetBeforeDeclarationBlock(content string) *OutputFormat {
	f.contentBeforeDeclarationBlock = content
	return f
}

// ContentAfterDeclarationBlockSelectors returns content injected after selectors in a DeclarationBlock.
// Matches PHP's OutputFormat::getContentAfterDeclarationBlockSelectors.
func (f *OutputFormat) ContentAfterDeclarationBlockSelectors() string {
	return f.normalized().contentAfterDeclarationBlockSelectors
}

// SetAfterDeclarationBlockSelectors sets content injected after selectors in a DeclarationBlock.
// Matches PHP's OutputFormat::setAfterDeclarationBlockSelectors.
func (f *OutputFormat) SetAfterDeclarationBlockSelectors(content string) *OutputFormat {
	f.contentAfterDeclarationBlockSelectors = content
	return f
}

// ContentAfterDeclarationBlock returns content injected after each DeclarationBlock.
// Matches PHP's OutputFormat::getContentAfterDeclarationBlock.
func (f *OutputFormat) ContentAfterDeclarationBlock() string {
	return f.normalized().contentAfterDeclarationBlock
}

// SetAfterDeclarationBlock sets content injected after each DeclarationBlock.
// Matches PHP's OutputFormat::setAfterDeclarationBlock.
func (f *OutputFormat) SetAfterDeclarationBlock(content string) *OutputFormat {
	f.contentAfterDeclarationBlock = content
	return f
}

// Indentation returns the indentation string per nesting level.
// Matches PHP's OutputFormat::getIndentation.
func (f *OutputFormat) Indentation() string { return f.normalized().indentation }

// SetIndentation sets the indentation string per nesting level.
// Matches PHP's OutputFormat::setIndentation.
func (f *OutputFormat) SetIndentation(indent string) *OutputFormat {
	f.indentation = indent
	return f
}

// IndentWithTabs sets indentation to count tab characters (default 1 if count <= 0).
// Matches PHP's OutputFormat::indentWithTabs.
func (f *OutputFormat) IndentWithTabs(count int) *OutputFormat {
	if count <= 0 {
		count = 1
	}
	return f.SetIndentation(strings.Repeat("\t", count))
}

// IndentWithSpaces sets indentation to count space characters (default 2 if count <= 0).
// Matches PHP's OutputFormat::indentWithSpaces.
func (f *OutputFormat) IndentWithSpaces(count int) *OutputFormat {
	if count <= 0 {
		count = 2
	}
	return f.SetIndentation(strings.Repeat(" ", count))
}

// ShouldIgnoreExceptions reports whether OutputError items are skipped during rendering.
// Matches PHP's OutputFormat::shouldIgnoreExceptions.
func (f *OutputFormat) ShouldIgnoreExceptions() bool {
	return f.normalized().shouldIgnoreExceptions
}

// SetIgnoreExceptions controls whether OutputError items are skipped during rendering.
// Matches PHP's OutputFormat::setIgnoreExceptions.
func (f *OutputFormat) SetIgnoreExceptions(ignore bool) *OutputFormat {
	f.shouldIgnoreExceptions = ignore
	return f
}

// BeLenient configures rendering to ignore OutputError items (such as selector-less declaration blocks).
// Matches PHP's OutputFormat::beLenient.
func (f *OutputFormat) BeLenient() *OutputFormat {
	f.shouldIgnoreExceptions = true
	return f
}

// ShouldRenderComments reports whether comments are emitted in rendered CSS.
// Matches PHP's OutputFormat::shouldRenderComments.
func (f *OutputFormat) ShouldRenderComments() bool {
	return f.normalized().shouldRenderComments
}

// SetRenderComments controls whether comments are emitted in rendered CSS.
// Matches PHP's OutputFormat::setRenderComments.
func (f *OutputFormat) SetRenderComments(render bool) *OutputFormat {
	f.shouldRenderComments = render
	return f
}

// IndentationLevel returns the current nesting indentation depth.
// Matches PHP's OutputFormat::getIndentationLevel.
func (f *OutputFormat) IndentationLevel() int {
	return f.normalized().indentationLevel
}

type outputFormatter struct {
	format *OutputFormat
}

func (f *OutputFormat) formatter() outputFormatter {
	return outputFormatter{format: f.normalized()}
}

func (of outputFormatter) indent() string {
	if of.format.indentationLevel <= 0 || of.format.indentation == "" {
		return ""
	}
	return strings.Repeat(of.format.indentation, of.format.indentationLevel)
}

func (of outputFormatter) prepareSpace(spaceString string) string {
	if spaceString == "" {
		return ""
	}
	ind := of.indent()
	if ind == "" {
		return spaceString
	}
	return strings.ReplaceAll(spaceString, "\n", "\n"+ind)
}

func (of outputFormatter) spaceAfterRuleName() string {
	return of.prepareSpace(of.format.spaceAfterRuleName)
}
func (of outputFormatter) spaceBeforeRules() string {
	return of.prepareSpace(of.format.spaceBeforeRules)
}
func (of outputFormatter) spaceAfterRules() string {
	return of.prepareSpace(of.format.spaceAfterRules)
}
func (of outputFormatter) spaceBetweenRules() string {
	return of.prepareSpace(of.format.spaceBetweenRules)
}
func (of outputFormatter) spaceBeforeBlocks() string {
	return of.prepareSpace(of.format.spaceBeforeBlocks)
}
func (of outputFormatter) spaceAfterBlocks() string {
	return of.prepareSpace(of.format.spaceAfterBlocks)
}
func (of outputFormatter) spaceBetweenBlocks() string {
	return of.prepareSpace(of.format.spaceBetweenBlocks)
}
func (of outputFormatter) spaceBeforeSelectorSeparator() string {
	return of.prepareSpace(of.format.spaceBeforeSelectorSeparator)
}
func (of outputFormatter) spaceAfterSelectorSeparator() string {
	return of.prepareSpace(of.format.spaceAfterSelectorSeparator)
}
func (of outputFormatter) spaceBeforeOpeningBrace() string {
	return of.prepareSpace(of.format.spaceBeforeOpeningBrace)
}

func (of outputFormatter) spaceBeforeListArgumentSeparator(sep string) string {
	if v, ok := of.format.spaceBeforeListArgumentSeparators[sep]; ok {
		return v
	}
	return of.prepareSpace(of.format.spaceBeforeListArgumentSeparator)
}

func (of outputFormatter) spaceAfterListArgumentSeparator(sep string) string {
	if v, ok := of.format.spaceAfterListArgumentSeparators[sep]; ok {
		return v
	}
	return of.prepareSpace(of.format.spaceAfterListArgumentSeparator)
}

func (of outputFormatter) safely(fn func() (string, error)) (string, bool, error) {
	out, err := fn()
	if err != nil {
		if of.format.shouldIgnoreExceptions && errors.Is(err, ErrOutput) {
			return "", false, nil
		}
		return "", false, err
	}
	return out, true, nil
}

func (of outputFormatter) removeLastSemicolon(s string) string {
	if of.format.renderSemicolonAfterLastRule {
		return s
	}
	idx := strings.LastIndexByte(s, ';')
	if idx < 0 {
		return s
	}
	return s[:idx] + s[idx+1:]
}

func (of outputFormatter) comments(c Commentable) string {
	if !of.format.shouldRenderComments || c == nil {
		return ""
	}
	comments := c.Comments()
	if len(comments) == 0 {
		return ""
	}
	var b strings.Builder
	last := len(comments) - 1
	for i, cm := range comments {
		if cm == nil {
			continue
		}
		out, _ := cm.Render(of.format)
		b.WriteString(out)
		if i == last {
			b.WriteString(of.spaceAfterBlocks())
		} else {
			b.WriteString(of.spaceBetweenBlocks())
		}
	}
	return b.String()
}

func (of outputFormatter) implodeValues(sep string, values []Value) (string, error) {
	var b strings.Builder
	for i, v := range values {
		if i > 0 {
			b.WriteString(sep)
		}
		if v == nil {
			continue
		}
		out, err := v.Render(of.format)
		if err != nil {
			return "", err
		}
		b.WriteString(out)
	}
	return b.String(), nil
}
