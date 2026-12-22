// Provenance: ported from sabberworm/php-css-parser v9.5.0 (MIT).

package cssparser

import (
	"fmt"
	"slices"
	"strings"
)

// ListItem is any node that can appear inside a CSSList (*Document,
// *AtRuleBlockList, *KeyFrame, *DeclarationBlock, *RuleSet, *AtRuleSet,
// *Charset, *Import, *CSSNamespace, *AtRuleStatement).
// Matches PHP's Sabberworm\CSS\CSSList\CSSListItem.
type ListItem interface {
	Commentable
	Renderable
	Positionable
	cssListItem()
}

// AtRule is implemented by all CSS at-rule AST nodes.
// Matches PHP's Sabberworm\CSS\Property\AtRule.
type AtRule interface {
	ListItem
	// AtRuleName returns the at-rule identifier without the leading "@".
	AtRuleName() string
}

// BlockAtRuleNames are the at-rule names parsed as nested block lists
// (*AtRuleBlockList) rather than declaration rule sets (*AtRuleSet).
// Matches PHP's AtRule::BLOCK_RULES.
var BlockAtRuleNames = []string{
	"media",
	"document",
	"supports",
	"region-style",
	"font-feature-values",
	"container",
	"layer",
	"scope",
	"starting-style",
}

// Charset represents an `@charset "...";` at-rule.
// Matches PHP's Sabberworm\CSS\Property\Charset.
type Charset struct {
	position
	commentContainer
	charset *CSSString
}

// NewCharset creates a Charset at-rule with optional 1-based line number.
// Matches PHP's Charset::__construct.
func NewCharset(charset *CSSString, lineNumber ...int) *Charset {
	if charset == nil {
		charset = NewCSSString("")
	}
	line := 0
	if len(lineNumber) > 0 {
		line = lineNumber[0]
	}
	return &Charset{
		position: makePosition(line, -1),
		charset:  charset,
	}
}

func (*Charset) cssListItem() {}

// Charset returns the charset name string.
// Matches PHP's Charset::getCharset.
func (c *Charset) Charset() string {
	return c.charset.String()
}

// SetCharset updates the charset name string.
// Matches PHP's Charset::setCharset.
func (c *Charset) SetCharset(charset string) {
	c.charset = NewCSSString(charset)
}

// CharsetString returns the underlying *CSSString argument.
// Matches PHP's Charset::atRuleArgs.
func (c *Charset) CharsetString() *CSSString {
	return c.charset
}

// AtRuleName returns "charset".
// Matches PHP's Charset::atRuleName.
func (*Charset) AtRuleName() string {
	return "charset"
}

// Render renders `@charset "...";`.
// Matches PHP's Charset::render.
func (c *Charset) Render(format *OutputFormat) (string, error) {
	of := format.formatter()
	inner, err := c.charset.Render(format)
	if err != nil {
		return "", err
	}
	return of.comments(c) + "@charset " + inner + ";", nil
}

// Import represents an `@import url("...") [media-query];` at-rule.
// Import targets are never fetched or resolved.
// Matches PHP's Sabberworm\CSS\Property\Import.
type Import struct {
	position
	commentContainer
	location      *URL
	mediaQuery    string
	hasMediaQuery bool
}

// NewImport creates an Import at-rule with location, optional mediaQuery
// (empty string means none), and optional 1-based line number.
// Matches PHP's Import::__construct.
func NewImport(location *URL, mediaQuery string, lineNumber ...int) *Import {
	if location == nil {
		location = NewURL(NewCSSString(""))
	}
	line := 0
	if len(lineNumber) > 0 {
		line = lineNumber[0]
	}
	return &Import{
		position:      makePosition(line, -1),
		location:      location,
		mediaQuery:    mediaQuery,
		hasMediaQuery: mediaQuery != "",
	}
}

func (*Import) cssListItem() {}

// Location returns the *URL target of the import rule.
// Matches PHP's Import::getLocation.
func (im *Import) Location() *URL {
	return im.location
}

// SetLocation updates the *URL target of the import rule.
// Matches PHP's Import::setLocation.
func (im *Import) SetLocation(location *URL) {
	if location == nil {
		location = NewURL(NewCSSString(""))
	}
	im.location = location
}

// MediaQuery returns the optional media query string ("" when absent).
// Matches PHP's Import::getMediaQuery.
func (im *Import) MediaQuery() string {
	return im.mediaQuery
}

// HasMediaQuery reports whether a media query is attached to this @import.
func (im *Import) HasMediaQuery() bool {
	return im.hasMediaQuery
}

// AtRuleName returns "import".
// Matches PHP's Import::atRuleName.
func (*Import) AtRuleName() string {
	return "import"
}

// Render renders `@import url("...")[ mediaQuery];`.
// Matches PHP's Import::render.
func (im *Import) Render(format *OutputFormat) (string, error) {
	of := format.formatter()
	loc, err := im.location.Render(format)
	if err != nil {
		return "", err
	}
	mq := ""
	if im.hasMediaQuery {
		mq = " " + im.mediaQuery
	}
	return of.comments(im) + "@import " + loc + mq + ";", nil
}

// CSSNamespace represents an `@namespace [prefix] <string|url>;` at-rule.
// Matches PHP's Sabberworm\CSS\Property\CSSNamespace.
type CSSNamespace struct {
	position
	commentContainer
	url       Value // *CSSString or *URL
	prefix    string
	hasPrefix bool
}

// NewCSSNamespace creates a CSSNamespace at-rule with url (*CSSString or *URL),
// optional prefix ("" means none), and optional 1-based line number.
// Matches PHP's CSSNamespace::__construct.
func NewCSSNamespace(url Value, prefix string, lineNumber ...int) (*CSSNamespace, error) {
	if _, ok := url.(*CSSString); !ok {
		if _, ok := url.(*URL); !ok {
			return nil, fmt.Errorf("%w: namespace url must be *CSSString or *URL", ErrInvalidValue)
		}
	}
	line := 0
	if len(lineNumber) > 0 {
		line = lineNumber[0]
	}
	return &CSSNamespace{
		position:  makePosition(line, -1),
		url:       url,
		prefix:    prefix,
		hasPrefix: prefix != "",
	}, nil
}

func (*CSSNamespace) cssListItem() {}

// URL returns the namespace URI (*CSSString or *URL).
// Matches PHP's CSSNamespace::getUrl.
func (n *CSSNamespace) URL() Value {
	return n.url
}

// SetURL updates the namespace URI (must be *CSSString or *URL).
// Matches PHP's CSSNamespace::setUrl.
func (n *CSSNamespace) SetURL(url Value) error {
	if _, ok := url.(*CSSString); !ok {
		if _, ok := url.(*URL); !ok {
			return fmt.Errorf("%w: namespace url must be *CSSString or *URL", ErrInvalidValue)
		}
	}
	n.url = url
	return nil
}

// Prefix returns the optional namespace prefix ("" when unset).
// Matches PHP's CSSNamespace::getPrefix.
func (n *CSSNamespace) Prefix() string {
	return n.prefix
}

// HasPrefix reports whether a namespace prefix is set.
func (n *CSSNamespace) HasPrefix() bool {
	return n.hasPrefix
}

// SetPrefix sets the namespace prefix.
// Matches PHP's CSSNamespace::setPrefix.
func (n *CSSNamespace) SetPrefix(prefix string) {
	n.prefix = prefix
	n.hasPrefix = true
}

// AtRuleName returns "namespace".
// Matches PHP's CSSNamespace::atRuleName.
func (*CSSNamespace) AtRuleName() string {
	return "namespace"
}

// Render renders `@namespace [prefix ]<uri>;`.
// Matches PHP's CSSNamespace::render (note PHP does not emit comments on CSSNamespace::render).
func (n *CSSNamespace) Render(format *OutputFormat) (string, error) {
	renderedURL, err := n.url.Render(format)
	if err != nil {
		return "", err
	}
	if n.hasPrefix {
		return "@namespace " + n.prefix + " " + renderedURL + ";", nil
	}
	return "@namespace " + renderedURL + ";", nil
}

// AtRuleStatement represents a semicolon-terminated generic at-rule such as
// `@layer reset;` or `@layer base, components;`.
// Matches PHP's Sabberworm\CSS\Property\AtRuleStatement.
type AtRuleStatement struct {
	position
	commentContainer
	ruleType  string
	arguments string
}

// NewAtRuleStatement creates an AtRuleStatement with name, optional arguments,
// and optional 1-based line number.
// Matches PHP's AtRuleStatement::__construct.
func NewAtRuleStatement(ruleType string, arguments string, lineNumber ...int) *AtRuleStatement {
	line := 0
	if len(lineNumber) > 0 {
		line = lineNumber[0]
	}
	return &AtRuleStatement{
		position:  makePosition(line, -1),
		ruleType:  ruleType,
		arguments: arguments,
	}
}

func (*AtRuleStatement) cssListItem() {}

// AtRuleName returns the at-rule identifier without "@".
// Matches PHP's AtRuleStatement::atRuleName.
func (a *AtRuleStatement) AtRuleName() string {
	return a.ruleType
}

// AtRuleArgs returns the at-rule arguments string.
// Matches PHP's AtRuleStatement::atRuleArgs.
func (a *AtRuleStatement) AtRuleArgs() string {
	return a.arguments
}

// Render renders `@type[ arguments];`.
// Matches PHP's AtRuleStatement::render.
func (a *AtRuleStatement) Render(format *OutputFormat) (string, error) {
	of := format.formatter()
	args := ""
	if a.arguments != "" {
		args = " " + a.arguments
	}
	return of.comments(a) + "@" + a.ruleType + args + ";", nil
}

// CSSList is implemented by list containers (*Document, *AtRuleBlockList, *KeyFrame).
// Matches PHP's Sabberworm\CSS\CSSList\CSSList.
type CSSList interface {
	ListItem
	// Contents returns the child items in order.
	Contents() []ListItem
	// SetContents replaces all child items.
	SetContents(contents []ListItem)
	// Prepend inserts an item at the start of the list.
	Prepend(item ListItem)
	// Append adds an item to the end of the list.
	Append(item ListItem)
	// Splice replaces a slice of child items matching PHP's array_splice semantics.
	Splice(offset int, length int, replacement ...ListItem)
	// InsertBefore inserts item before sibling, or appends if sibling is not found.
	InsertBefore(item, sibling ListItem)
	// Remove removes item by identity and reports whether it was found.
	Remove(item ListItem) bool
	// Replace replaces oldItem by identity with zero or more newItems and reports whether it was found.
	Replace(oldItem ListItem, newItems ...ListItem) bool
	// RemoveDeclarationBlockBySelector removes declaration blocks matching all given selectors.
	RemoveDeclarationBlockBySelector(selectors []*Selector, removeAll bool)
	// RemoveDeclarationBlockBySelectorString parses comma-separated selectors and removes matching blocks.
	RemoveDeclarationBlockBySelectorString(selectors string, removeAll bool) error
	// IsRootList reports whether this list is a top-level Document.
	IsRootList() bool
}

type cssListBase struct {
	position
	commentContainer
	contents []ListItem
}

func (*cssListBase) cssListItem() {}

// Contents returns a copy of the list's items.
// Matches PHP's CSSList::getContents.
func (l *cssListBase) Contents() []ListItem {
	return slices.Clone(l.contents)
}

// SetContents replaces all items in the list.
// Matches PHP's CSSList::setContents.
func (l *cssListBase) SetContents(contents []ListItem) {
	l.contents = slices.Clone(contents)
}

// Prepend inserts item at index 0.
// Matches PHP's CSSList::prepend.
func (l *cssListBase) Prepend(item ListItem) {
	l.contents = slices.Insert(l.contents, 0, item)
}

// Append adds item to the end of the list.
// Matches PHP's CSSList::append.
func (l *cssListBase) Append(item ListItem) {
	l.contents = append(l.contents, item)
}

// Splice removes length items starting at offset (negative offset counts from end;
// negative length omits that many items from the end) and inserts replacement items.
// Matches PHP's CSSList::splice / array_splice.
func (l *cssListBase) Splice(offset int, length int, replacement ...ListItem) {
	n := len(l.contents)
	if offset < 0 {
		offset = n + offset
		if offset < 0 {
			offset = 0
		}
	}
	if offset > n {
		offset = n
	}
	var end int
	if length < 0 {
		end = n + length
		if end < offset {
			end = offset
		}
	} else {
		end = offset + length
		if end > n {
			end = n
		}
	}
	out := make([]ListItem, 0, offset+len(replacement)+(n-end))
	out = append(out, l.contents[:offset]...)
	out = append(out, replacement...)
	out = append(out, l.contents[end:]...)
	l.contents = out
}

// InsertBefore inserts item immediately before sibling, or appends item if sibling is absent.
// Matches PHP's CSSList::insertBefore.
func (l *cssListBase) InsertBefore(item, sibling ListItem) {
	if slices.Contains(l.contents, sibling) {
		l.Replace(sibling, item, sibling)
		return
	}
	l.Append(item)
}

// Remove deletes itemToRemove by identity and reports whether it was present.
// Matches PHP's CSSList::remove.
func (l *cssListBase) Remove(itemToRemove ListItem) bool {
	idx := slices.Index(l.contents, itemToRemove)
	if idx < 0 {
		return false
	}
	l.contents = slices.Delete(l.contents, idx, idx+1)
	return true
}

// Replace substitutes oldItem (by identity) with newItems and reports whether oldItem was present.
// Matches PHP's CSSList::replace.
func (l *cssListBase) Replace(oldItem ListItem, newItems ...ListItem) bool {
	idx := slices.Index(l.contents, oldItem)
	if idx < 0 {
		return false
	}
	l.Splice(idx, 1, newItems...)
	return true
}

func selectorsMatch(a, b []*Selector) bool {
	if len(a) != len(b) {
		return false
	}
	sa := make([]string, len(a))
	for i, s := range a {
		sa[i] = s.Selector()
	}
	sb := make([]string, len(b))
	for i, s := range b {
		sb[i] = s.Selector()
	}
	slices.Sort(sa)
	slices.Sort(sb)
	return slices.Equal(sa, sb)
}

// RemoveDeclarationBlockBySelector removes the first (or all, when removeAll is true)
// direct child DeclarationBlock matching the exact set of selectors.
// Matches PHP's CSSList::removeDeclarationBlockBySelector(array<Selector>).
func (l *cssListBase) RemoveDeclarationBlockBySelector(selectors []*Selector, removeAll bool) {
	for i := 0; i < len(l.contents); {
		db, ok := l.contents[i].(*DeclarationBlock)
		if !ok {
			i++
			continue
		}
		if selectorsMatch(db.Selectors(), selectors) {
			l.contents = slices.Delete(l.contents, i, i+1)
			if !removeAll {
				return
			}
			continue
		}
		i++
	}
}

// RemoveDeclarationBlock removes the first (or all) direct child DeclarationBlock
// whose selector set matches block's selectors.
// Matches PHP's CSSList::removeDeclarationBlockBySelector(DeclarationBlock).
func (l *cssListBase) RemoveDeclarationBlock(block *DeclarationBlock, removeAll bool) {
	if block == nil {
		return
	}
	l.RemoveDeclarationBlockBySelector(block.Selectors(), removeAll)
}

// RemoveDeclarationBlockBySelectorString splits selectors on ",", validates each
// selector, and removes matching direct child DeclarationBlocks.
// Matches PHP's CSSList::removeDeclarationBlockBySelector(string).
func (l *cssListBase) RemoveDeclarationBlockBySelectorString(selectors string, removeAll bool) error {
	parts := strings.Split(selectors, ",")
	parsed := make([]*Selector, 0, len(parts))
	for _, raw := range parts {
		ok, err := IsValidSelector(raw)
		if err != nil {
			return err
		}
		if !ok {
			return newUnexpectedTokenError("Selector did not match validation pattern.", raw, "custom", 0)
		}
		sel, err := NewSelector(raw)
		if err != nil {
			return err
		}
		parsed = append(parsed, sel)
	}
	l.RemoveDeclarationBlockBySelector(parsed, removeAll)
	return nil
}

func (l *cssListBase) renderListContents(isRoot bool, format *OutputFormat) (string, error) {
	format = format.normalized()
	nextFormat := format
	if !isRoot {
		nextFormat = format.nextLevel()
	}
	nextOF := nextFormat.formatter()
	of := format.formatter()

	var b strings.Builder
	isFirst := true
	for _, item := range l.contents {
		rendered, ok, err := of.safely(func() (string, error) {
			return item.Render(nextFormat)
		})
		if err != nil {
			return "", err
		}
		if !ok {
			continue
		}
		if isFirst {
			isFirst = false
			b.WriteString(nextOF.spaceBeforeBlocks())
		} else {
			b.WriteString(nextOF.spaceBetweenBlocks())
		}
		b.WriteString(rendered)
	}
	if !isFirst {
		b.WriteString(of.spaceAfterBlocks())
	}
	return b.String(), nil
}

// CSSBlockList is implemented by block-containing CSS lists (*Document and *AtRuleBlockList).
// Matches PHP's Sabberworm\CSS\CSSList\CSSBlockList.
type CSSBlockList interface {
	CSSList
	// AllDeclarationBlocks returns all DeclarationBlock nodes recursively.
	AllDeclarationBlocks() []*DeclarationBlock
	// AllRuleSets returns all RuleSet and AtRuleSet nodes recursively.
	AllRuleSets() []RuleSetItem
	// AllValues returns all non-raw Value nodes recursively, optionally filtered by property
	// name pattern and whether to descend into function arguments.
	AllValues(element any, searchInFunctionArguments bool, ruleSearchPattern ...string) []Value
}

func allDeclarationBlocks(contents []ListItem) []*DeclarationBlock {
	var res []*DeclarationBlock
	for _, item := range contents {
		switch v := item.(type) {
		case *DeclarationBlock:
			res = append(res, v)
		case CSSBlockList:
			res = append(res, v.AllDeclarationBlocks()...)
		}
	}
	return res
}

func allRuleSets(contents []ListItem) []RuleSetItem {
	var res []RuleSetItem
	for _, item := range contents {
		switch v := item.(type) {
		case *RuleSet:
			res = append(res, v)
		case *AtRuleSet:
			res = append(res, v)
		case CSSBlockList:
			res = append(res, v.AllRuleSets()...)
		case *DeclarationBlock:
			res = append(res, v.RuleSet())
		}
	}
	return res
}

// collectValues collects the non-raw values below element. Without a pattern it takes every
// declaration; with one, the declarations whose property name matches it.
func collectValues(element any, hasPattern bool, ruleSearchPattern string, searchInFunctionArguments bool) []Value {
	var res []Value
	switch elem := element.(type) {
	case CSSBlockList:
		for _, item := range elem.Contents() {
			// Statement at-rules and KeyFrame do not implement CSSBlockList/DeclarationList.
			switch item.(type) {
			case CSSBlockList, DeclarationList:
				res = append(res, collectValues(item, hasPattern, ruleSearchPattern, searchInFunctionArguments)...)
			}
		}
	case DeclarationList:
		var declarations []*Declaration
		if hasPattern {
			declarations = elem.Declarations(ruleSearchPattern)
		} else {
			declarations = elem.Declarations()
		}
		for _, decl := range declarations {
			res = append(res, collectValues(decl, hasPattern, ruleSearchPattern, searchInFunctionArguments)...)
		}
	case *Declaration:
		if v := elem.Value(); v != nil {
			if _, isRaw := v.(RawValue); !isRaw {
				res = append(res, collectValues(v, hasPattern, ruleSearchPattern, searchInFunctionArguments)...)
			}
		}
	case ValueList:
		_, isFn := elem.(*CSSFunction)
		_, isCalc := elem.(*CalcFunction)
		_, isColor := elem.(*Color)
		isFunc := isFn || isCalc || isColor
		if searchInFunctionArguments || !isFunc {
			for _, comp := range elem.Components() {
				if comp == nil {
					continue
				}
				if _, isRaw := comp.(RawValue); !isRaw {
					res = append(res, collectValues(comp, hasPattern, ruleSearchPattern, searchInFunctionArguments)...)
				}
			}
		}
	case Value:
		if _, isRaw := elem.(RawValue); !isRaw {
			res = append(res, elem)
		}
	}
	return res
}

// Document represents the root of a parsed CSS stylesheet.
// Matches PHP's Sabberworm\CSS\CSSList\Document.
type Document struct {
	cssListBase
}

// NewDocument creates an empty Document with optional 1-based line number.
// Matches PHP's Document::__construct.
func NewDocument(lineNumber ...int) *Document {
	line := 0
	if len(lineNumber) > 0 {
		line = lineNumber[0]
	}
	return &Document{
		cssListBase: cssListBase{
			position: makePosition(line, -1),
		},
	}
}

// IsRootList returns true for Document.
// Matches PHP's Document::isRootList.
func (*Document) IsRootList() bool {
	return true
}

// AllDeclarationBlocks returns every DeclarationBlock recursively in the document.
// Matches PHP's CSSBlockList::getAllDeclarationBlocks.
func (d *Document) AllDeclarationBlocks() []*DeclarationBlock {
	return allDeclarationBlocks(d.contents)
}

// AllRuleSets returns every RuleSet and AtRuleSet recursively in the document.
// Matches PHP's CSSBlockList::getAllRuleSets.
func (d *Document) AllRuleSets() []RuleSetItem {
	return allRuleSets(d.contents)
}

// AllValues finds all non-raw Value nodes recursively starting from element
// (defaults to d when nil). An optional ruleSearchPattern narrows the search to the
// declarations whose property name matches it; an empty one matches only the empty property
// name. searchInFunctionArguments also descends into function and calc() arguments and colour
// components.
// Matches PHP's CSSBlockList::getAllValues.
func (d *Document) AllValues(element any, searchInFunctionArguments bool, ruleSearchPattern ...string) []Value {
	if element == nil {
		element = d
	}
	hasPattern, pattern := splitSearchPattern(ruleSearchPattern)
	return collectValues(element, hasPattern, pattern, searchInFunctionArguments)
}

// SelectorsBySpecificity returns all Selectors in the document matching an
// optional specificity filter (e.g. "", "100", ">= 100", "< 100", "== 11").
// Matches PHP's Document::getSelectorsBySpecificity.
func (d *Document) SelectorsBySpecificity(specificitySearch ...string) []*Selector {
	if len(specificitySearch) == 0 {
		return d.allSelectors()
	}
	// PHP casts the operand with (int); an explicit empty search means a specificity of 0.
	search := specificitySearch[0]
	var res []*Selector
	for _, block := range d.AllDeclarationBlocks() {
		for _, sel := range block.Selectors() {
			comparator := "==="
			parts := strings.Split(search, " ")
			targetStr := parts[0]
			if len(parts) > 1 {
				comparator = parts[0]
				targetStr = parts[1]
			}
			target := phpIntval(targetStr)
			spec := int64(sel.Specificity())
			var matched bool
			switch comparator {
			case "<=":
				matched = spec <= target
			case "<":
				matched = spec < target
			case ">=":
				matched = spec >= target
			case ">":
				matched = spec > target
			default:
				matched = spec == target
			}
			if matched {
				res = append(res, sel)
			}
		}
	}
	return res
}

// allSelectors returns every selector of every declaration block, in document order.
func (d *Document) allSelectors() []*Selector {
	var res []*Selector
	for _, block := range d.AllDeclarationBlocks() {
		res = append(res, block.Selectors()...)
	}
	return res
}

// Render renders the document using format (defaults to NewOutputFormat() when nil).
// Matches PHP's Document::render.
func (d *Document) Render(format *OutputFormat) (string, error) {
	format = format.normalized()
	body, err := d.renderListContents(true, format)
	if err != nil {
		return "", err
	}
	return format.formatter().comments(d) + body, nil
}

// AtRuleBlockList represents a nested block at-rule such as `@media`, `@supports`,
// `@container`, `@layer`, `@scope`, `@starting-style`, or `@document`.
// Matches PHP's Sabberworm\CSS\CSSList\AtRuleBlockList.
type AtRuleBlockList struct {
	cssListBase
	ruleType  string
	arguments string
}

// NewAtRuleBlockList creates an AtRuleBlockList with name, optional arguments,
// and optional 1-based line number.
// Matches PHP's AtRuleBlockList::__construct.
func NewAtRuleBlockList(ruleType string, arguments string, lineNumber ...int) *AtRuleBlockList {
	line := 0
	if len(lineNumber) > 0 {
		line = lineNumber[0]
	}
	return &AtRuleBlockList{
		cssListBase: cssListBase{position: makePosition(line, -1)},
		ruleType:    ruleType,
		arguments:   arguments,
	}
}

// IsRootList returns false for AtRuleBlockList.
// Matches PHP's AtRuleBlockList::isRootList.
func (*AtRuleBlockList) IsRootList() bool { return false }

// AtRuleName returns the at-rule identifier without "@".
// Matches PHP's AtRuleBlockList::atRuleName.
func (a *AtRuleBlockList) AtRuleName() string { return a.ruleType }

// AtRuleArgs returns the at-rule arguments string.
// Matches PHP's AtRuleBlockList::atRuleArgs.
func (a *AtRuleBlockList) AtRuleArgs() string { return a.arguments }

// AllDeclarationBlocks returns every DeclarationBlock recursively in this block list.
// Matches PHP's CSSBlockList::getAllDeclarationBlocks.
func (a *AtRuleBlockList) AllDeclarationBlocks() []*DeclarationBlock {
	return allDeclarationBlocks(a.contents)
}

// AllRuleSets returns every RuleSet and AtRuleSet recursively in this block list.
// Matches PHP's CSSBlockList::getAllRuleSets.
func (a *AtRuleBlockList) AllRuleSets() []RuleSetItem {
	return allRuleSets(a.contents)
}

// AllValues finds all non-raw Value nodes recursively inside this block list, with the same
// arguments as Document.AllValues.
// Matches PHP's CSSBlockList::getAllValues.
func (a *AtRuleBlockList) AllValues(element any, searchInFunctionArguments bool, ruleSearchPattern ...string) []Value {
	if element == nil {
		element = a
	}
	hasPattern, pattern := splitSearchPattern(ruleSearchPattern)
	return collectValues(element, hasPattern, pattern, searchInFunctionArguments)
}

// Render renders `@type[ arguments] { ... }`.
// Matches PHP's AtRuleBlockList::render.
func (a *AtRuleBlockList) Render(format *OutputFormat) (string, error) {
	format = format.normalized()
	of := format.formatter()
	var b strings.Builder
	b.WriteString(of.comments(a))
	b.WriteString(format.ContentBeforeAtRuleBlock())
	b.WriteByte('@')
	b.WriteString(a.ruleType)
	if a.arguments != "" {
		b.WriteByte(' ')
		b.WriteString(a.arguments)
	}
	b.WriteString(of.spaceBeforeOpeningBrace())
	b.WriteByte('{')
	body, err := a.renderListContents(false, format)
	if err != nil {
		return "", err
	}
	b.WriteString(body)
	b.WriteByte('}')
	b.WriteString(format.ContentAfterAtRuleBlock())
	return b.String(), nil
}

// KeyFrame represents an `@keyframes` (or vendor-prefixed `@-webkit-keyframes`) at-rule.
// Matches PHP's Sabberworm\CSS\CSSList\KeyFrame.
type KeyFrame struct {
	cssListBase
	vendorKeyFrame string
	animationName  string
}

// NewKeyFrame creates a KeyFrame with default vendorKeyFrame "keyframes" and
// animationName "none", and optional 1-based line number.
// Matches PHP's KeyFrame::__construct.
func NewKeyFrame(lineNumber ...int) *KeyFrame {
	line := 0
	if len(lineNumber) > 0 {
		line = lineNumber[0]
	}
	return &KeyFrame{
		cssListBase:    cssListBase{position: makePosition(line, -1)},
		vendorKeyFrame: "keyframes",
		animationName:  "none",
	}
}

// IsRootList returns false for KeyFrame.
// Matches PHP's KeyFrame::isRootList.
func (*KeyFrame) IsRootList() bool { return false }

// VendorKeyFrame returns the keyframes identifier (e.g. "keyframes", "-webkit-keyframes").
// Matches PHP's KeyFrame::getVendorKeyFrame.
func (k *KeyFrame) VendorKeyFrame() string { return k.vendorKeyFrame }

// SetVendorKeyFrame updates the keyframes identifier.
// Matches PHP's KeyFrame::setVendorKeyFrame.
func (k *KeyFrame) SetVendorKeyFrame(vendorKeyFrame string) { k.vendorKeyFrame = vendorKeyFrame }

// AnimationName returns the animation name.
// Matches PHP's KeyFrame::getAnimationName.
func (k *KeyFrame) AnimationName() string { return k.animationName }

// SetAnimationName updates the animation name.
// Matches PHP's KeyFrame::setAnimationName.
func (k *KeyFrame) SetAnimationName(name string) { k.animationName = name }

// AtRuleName returns the keyframes identifier.
// Matches PHP's KeyFrame::atRuleName.
func (k *KeyFrame) AtRuleName() string { return k.vendorKeyFrame }

// AtRuleArgs returns the animation name.
// Matches PHP's KeyFrame::atRuleArgs.
func (k *KeyFrame) AtRuleArgs() string { return k.animationName }

// Render renders `@keyframes name { ... }`.
// Matches PHP's KeyFrame::render.
func (k *KeyFrame) Render(format *OutputFormat) (string, error) {
	format = format.normalized()
	of := format.formatter()
	var b strings.Builder
	b.WriteString(of.comments(k))
	b.WriteByte('@')
	b.WriteString(k.vendorKeyFrame)
	b.WriteByte(' ')
	b.WriteString(k.animationName)
	b.WriteString(of.spaceBeforeOpeningBrace())
	b.WriteByte('{')
	body, err := k.renderListContents(false, format)
	if err != nil {
		return "", err
	}
	b.WriteString(body)
	b.WriteByte('}')
	return b.String(), nil
}

func identifierIs(identifier, match string) bool {
	if strings.EqualFold(identifier, match) {
		return true
	}
	// Match /^(-[A-Za-z0-9_]+-)?<match>$/i
	if !strings.HasPrefix(identifier, "-") {
		return false
	}
	rest := identifier[1:]
	dash := strings.IndexByte(rest, '-')
	if dash <= 0 {
		return false
	}
	prefix := rest[:dash]
	for i := 0; i < len(prefix); i++ {
		c := prefix[i]
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_') {
			return false
		}
	}
	return strings.EqualFold(rest[dash+1:], match)
}

func parseList(st *parserState, list CSSList) error {
	isRoot := list.IsRootList()
	if !isRoot {
		if err := st.enterDepth(); err != nil {
			return err
		}
		defer st.leaveDepth()
	}
	lenient := st.settings.UsesLenientParsing()
	var comments []*Comment
	if _, err := st.consumeWhiteSpace(&comments); err != nil {
		return err
	}
	for !st.isEnd() {
		var item ListItem
		var finished bool
		var err error
		if lenient {
			posBefore := st.currentColumn()
			item, finished, err = parseListItem(st, list)
			if err != nil {
				if !isUnexpectedToken(err) {
					return err
				}
				item = nil
				finished = false
				if st.currentColumn() == posBefore {
					if _, cerr := st.consumeCount(1); cerr != nil {
						return cerr
					}
				}
			}
		} else {
			item, finished, err = parseListItem(st, list)
			if err != nil {
				return err
			}
		}
		if finished {
			return nil
		}
		if item != nil {
			item.AddComments(comments)
			list.Append(item)
		}
		comments = nil
		if _, err := st.consumeWhiteSpace(&comments); err != nil {
			return err
		}
	}
	list.AddComments(comments)
	if !isRoot && !lenient {
		return newSourceError("Unexpected end of document", st.currentLine())
	}
	return nil
}

func parseListItem(st *parserState, list CSSList) (ListItem, bool, error) {
	isRoot := list.IsRootList()
	for st.comes("}", false) {
		if !isRoot {
			// End of non-root list.
			return nil, true, nil
		}
		if !st.settings.UsesLenientParsing() {
			return nil, false, newSourceError("Unopened {", st.currentLine())
		}
		if _, err := st.consumeCount(1); err != nil {
			return nil, false, err
		}
		if st.isEnd() {
			return nil, false, nil
		}
	}
	if st.comes("@", false) {
		atRule, err := parseAtRule(st)
		if err != nil {
			return nil, false, err
		}
		if atRule == nil {
			// Matches PHP: parseAtRule returning null stops list parsing.
			return nil, true, nil
		}
		if cs, ok := atRule.(*Charset); ok {
			if !isRoot {
				return nil, false, newUnexpectedTokenError("@charset may only occur in root document", "", "custom", st.currentLine())
			}
			if len(list.Contents()) > 0 {
				return nil, false, newUnexpectedTokenError("@charset must be the first parseable token in a document", "", "custom", st.currentLine())
			}
			st.setCharset(cs.Charset())
		}
		return atRule, false, nil
	}
	_, isKF := list.(*KeyFrame)
	block, err := parseDeclarationBlock(st, isKF)
	if err != nil {
		return nil, false, err
	}
	if block == nil {
		return nil, false, nil
	}
	return block, false, nil
}

func parseAtRule(st *parserState) (ListItem, error) {
	if _, err := st.consumeString("@"); err != nil {
		return nil, err
	}
	identifier, err := st.parseIdentifier(true)
	if err != nil {
		return nil, err
	}
	lineNumber := st.currentLine()
	if _, err := st.consumeWhiteSpace(nil); err != nil {
		return nil, err
	}

	switch {
	case identifier == "import":
		loc, err := parseURL(st)
		if err != nil {
			return nil, err
		}
		if _, err := st.consumeWhiteSpace(nil); err != nil {
			return nil, err
		}
		mq := ""
		if !st.comes(";", false) {
			rawMQ, err := st.consumeUntil([]string{";"}, true, false, false, nil)
			if err != nil {
				return nil, err
			}
			mq = phpTrim(rawMQ)
		}
		if _, err := st.consumeUntil([]string{";"}, true, true, true, nil); err != nil {
			return nil, err
		}
		if err := st.countValue(); err != nil {
			return nil, err
		}
		return NewImport(loc, mq, lineNumber), nil

	case identifier == "charset":
		csStr, err := parseCSSString(st)
		if err != nil {
			return nil, err
		}
		if _, err := st.consumeWhiteSpace(nil); err != nil {
			return nil, err
		}
		if _, err := st.consumeUntil([]string{";"}, true, true, true, nil); err != nil {
			return nil, err
		}
		if err := st.countValue(); err != nil {
			return nil, err
		}
		return NewCharset(csStr, lineNumber), nil

	case identifierIs(identifier, "keyframes"):
		kf := NewKeyFrame(lineNumber)
		kf.SetVendorKeyFrame(identifier)
		animName, err := st.consumeUntil([]string{"{"}, false, false, true, nil)
		if err != nil {
			return nil, err
		}
		kf.SetAnimationName(phpTrim(animName))
		if err := parseList(st, kf); err != nil {
			return nil, err
		}
		if st.comes("}", false) {
			if _, err := st.consumeString("}"); err != nil {
				return nil, err
			}
		}
		if err := st.countValue(); err != nil {
			return nil, err
		}
		return kf, nil

	case identifier == "namespace":
		var prefixVal Value
		urlVal, err := parsePrimitiveValue(st)
		if err != nil {
			return nil, err
		}
		if !st.comes(";", false) {
			prefixVal = urlVal
			urlVal, err = parsePrimitiveValue(st)
			if err != nil {
				return nil, err
			}
		}
		if _, err := st.consumeUntil([]string{";"}, true, true, true, nil); err != nil {
			return nil, err
		}
		prefixStr := ""
		if prefixVal != nil {
			rv, ok := prefixVal.(RawValue)
			if !ok {
				rendered, _ := prefixVal.Render(NewOutputFormat())
				return nil, newUnexpectedTokenError("Wrong namespace prefix", rendered, "custom", lineNumber)
			}
			prefixStr = string(rv)
		}
		if _, ok := urlVal.(*CSSString); !ok {
			if _, ok := urlVal.(*URL); !ok {
				rendered, _ := urlVal.Render(NewOutputFormat())
				return nil, newUnexpectedTokenError("Wrong namespace url of invalid type", rendered, "custom", lineNumber)
			}
		}
		if err := st.countValue(); err != nil {
			return nil, err
		}
		return NewCSSNamespace(urlVal, prefixStr, lineNumber)

	default:
		rawArgs, err := st.consumeUntil([]string{"{", ";"}, false, false, false, nil)
		if err != nil {
			return nil, err
		}
		args := phpTrim(rawArgs)
		if st.comes(";", false) {
			if _, err := st.consumeString(";"); err != nil {
				return nil, err
			}
			if err := st.countValue(); err != nil {
				return nil, err
			}
			return NewAtRuleStatement(identifier, args, lineNumber), nil
		}
		if _, err := st.consumeString("{"); err != nil {
			return nil, err
		}
		if strings.Count(args, "(") != strings.Count(args, ")") {
			if st.settings.UsesLenientParsing() {
				return nil, nil
			}
			return nil, newSourceError("Unmatched brace count in media query", st.currentLine())
		}
		useRuleSet := true
		for _, blockName := range BlockAtRuleNames {
			if identifierIs(identifier, blockName) {
				useRuleSet = false
				break
			}
		}
		if useRuleSet {
			atRule := NewAtRuleSet(identifier, args, lineNumber)
			if err := parseRuleSet(st, &atRule.RuleSet); err != nil {
				return nil, err
			}
			if err := st.countValue(); err != nil {
				return nil, err
			}
			return atRule, nil
		}
		atRule := NewAtRuleBlockList(identifier, args, lineNumber)
		if err := parseList(st, atRule); err != nil {
			return nil, err
		}
		if st.comes("}", false) {
			if _, err := st.consumeString("}"); err != nil {
				return nil, err
			}
		}
		if err := st.countValue(); err != nil {
			return nil, err
		}
		return atRule, nil
	}
}
