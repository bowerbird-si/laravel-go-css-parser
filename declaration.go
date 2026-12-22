// Provenance: ported from sabberworm/php-css-parser v9.5.0 (MIT).

package cssparser

import (
	"fmt"
	"slices"
	"strings"
)

// Declaration represents a single CSS `property: value [!important];` declaration.
// Matches PHP's Sabberworm\CSS\Property\Declaration (and deprecated Rule\Rule).
type Declaration struct {
	position
	commentContainer
	propertyName string
	value        Value
	isImportant  bool
}

// NewDeclaration creates a Declaration with propertyName and optional 1-based
// lineNumber and 0-based columnNumber.
// Matches PHP's Declaration::__construct.
func NewDeclaration(propertyName string, pos ...int) *Declaration {
	line := 0
	col := -1
	if len(pos) > 0 {
		line = pos[0]
	}
	if len(pos) > 1 {
		col = pos[1]
	}
	return &Declaration{
		position:     makePosition(line, col),
		propertyName: propertyName,
	}
}

// PropertyName returns the CSS property name.
// Matches PHP's Declaration::getPropertyName.
func (d *Declaration) PropertyName() string {
	return d.propertyName
}

// SetPropertyName updates the CSS property name.
// Matches PHP's Declaration::setPropertyName.
func (d *Declaration) SetPropertyName(propertyName string) {
	d.propertyName = propertyName
}

// Value returns the declaration value (may be nil).
// Matches PHP's Declaration::getValue.
func (d *Declaration) Value() Value {
	return d.value
}

// SetValue sets the declaration value.
// Matches PHP's Declaration::setValue.
func (d *Declaration) SetValue(v Value) {
	d.value = v
}

// AddValue appends one or more values to the declaration, wrapping or extending
// a *RuleValueList with the given list separator (a space when none is given).
// Matches PHP's Declaration::addValue.
func (d *Declaration) AddValue(values []Value, separator ...string) {
	sep := " "
	if len(separator) > 0 {
		sep = separator[0]
	}
	rvl, ok := d.value.(*RuleValueList)
	if !ok || rvl.Separator() != sep {
		current := d.value
		rvl = NewRuleValueList(sep, d.LineNumber())
		if current != nil {
			if rv, isRaw := current.(RawValue); !isRaw || string(rv) != "" {
				rvl.AddComponent(current)
			}
		}
		d.value = rvl
	}
	for _, v := range values {
		rvl.AddComponent(v)
	}
}

// IsImportant reports whether this declaration carries `!important`.
// Matches PHP's Declaration::getIsImportant.
func (d *Declaration) IsImportant() bool {
	return d.isImportant
}

// SetIsImportant toggles the `!important` flag.
// Matches PHP's Declaration::setIsImportant.
func (d *Declaration) SetIsImportant(important bool) {
	d.isImportant = important
}

// Render serializes the declaration as `property: value[!important];`.
// Matches PHP's Declaration::render.
func (d *Declaration) Render(format *OutputFormat) (string, error) {
	of := format.formatter()
	var b strings.Builder
	b.WriteString(of.comments(d))
	b.WriteString(d.propertyName)
	b.WriteByte(':')
	b.WriteString(of.spaceAfterRuleName())
	if d.value != nil {
		rendered, err := d.value.Render(format)
		if err != nil {
			return "", err
		}
		b.WriteString(rendered)
	}
	if d.isImportant {
		b.WriteString(" !important")
	}
	b.WriteByte(';')
	return b.String(), nil
}

func delimitersForPropertyValue(propertyName string) []string {
	if propertyName == "font" || strings.HasPrefix(propertyName, "font-") {
		return []string{",", "/", " "}
	}
	if propertyName == "src" {
		return []string{" ", ","}
	}
	return []string{",", " ", "/"}
}

func parseDeclaration(st *parserState, commentsBefore []*Comment) (*Declaration, error) {
	comments := slices.Clone(commentsBefore)
	if _, err := st.consumeWhiteSpace(&comments); err != nil {
		return nil, err
	}
	ignoreCase := !st.comes("--", false)
	propName, err := st.parseIdentifier(ignoreCase)
	if err != nil {
		return nil, err
	}
	decl := NewDeclaration(propName, st.currentLine(), st.currentColumn())
	if _, err := st.consumeWhiteSpace(&comments); err != nil {
		return nil, err
	}
	decl.SetComments(comments)
	if _, err := st.consumeString(":"); err != nil {
		return nil, err
	}
	val, err := parseValue(st, delimitersForPropertyValue(propName))
	if err != nil {
		return nil, err
	}
	decl.SetValue(val)
	if _, err := st.consumeWhiteSpace(nil); err != nil {
		return nil, err
	}
	if st.comes("!", false) {
		if _, err := st.consumeString("!"); err != nil {
			return nil, err
		}
		if _, err := st.consumeWhiteSpace(nil); err != nil {
			return nil, err
		}
		if _, err := st.consumeString("important"); err != nil {
			return nil, err
		}
		decl.SetIsImportant(true)
	}
	if _, err := st.consumeWhiteSpace(nil); err != nil {
		return nil, err
	}
	for st.comes(";", false) {
		if _, err := st.consumeString(";"); err != nil {
			return nil, err
		}
	}
	if err := st.countValue(); err != nil {
		return nil, err
	}
	return decl, nil
}

// DeclarationList is implemented by containers of CSS declarations (*RuleSet,
// *AtRuleSet, and *DeclarationBlock).
// Matches PHP's Sabberworm\CSS\RuleSet\DeclarationList (and deprecated RuleContainer).
type DeclarationList interface {
	// AddDeclaration inserts decl, optionally immediately before sibling.
	AddDeclaration(decl *Declaration, sibling ...*Declaration)
	// Declarations returns declarations matching an optional property pattern (or all when empty).
	// A pattern ending in "-" matches both the prefix (e.g. "font-size") and the base property ("font").
	Declarations(searchPattern ...string) []*Declaration
	// SetDeclarations replaces all declarations in this container.
	SetDeclarations(declarations []*Declaration)
	// DeclarationsAssociative returns the last declaration per matching property name.
	DeclarationsAssociative(searchPattern ...string) map[string]*Declaration
	// RemoveDeclaration removes a specific declaration by pointer identity.
	RemoveDeclaration(decl *Declaration)
	// RemoveMatchingDeclarations removes all declarations matching searchPattern.
	RemoveMatchingDeclarations(searchPattern string)
	// RemoveAllDeclarations removes every declaration from this container.
	RemoveAllDeclarations()
}

// RuleSetItem is implemented by *RuleSet and *AtRuleSet (the nodes returned by
// CSSBlockList.AllRuleSets). It combines ListItem (Renderable, Commentable,
// Positionable) with DeclarationList so callers can render or mutate any rule set
// polymorphically.
type RuleSetItem interface {
	ListItem
	DeclarationList
	ruleSetItem()
}

// RuleSet is a container of CSS Declarations.
// Matches PHP's Sabberworm\CSS\RuleSet\RuleSet.
type RuleSet struct {
	position
	commentContainer
	// declarations holds them in the order they were added; searches go by the current
	// property name and sort by position.
	declarations []*Declaration
}

// NewRuleSet creates an empty RuleSet with optional 1-based line number.
// Matches PHP's RuleSet::__construct.
func NewRuleSet(lineNumber ...int) *RuleSet {
	line := 0
	if len(lineNumber) > 0 {
		line = lineNumber[0]
	}
	return &RuleSet{
		position: makePosition(line, -1),
	}
}

func (*RuleSet) cssListItem() {}
func (*RuleSet) ruleSetItem() {}

func comparePositionable(a, b Positionable) int {
	al := a.LineNumber()
	bl := b.LineNumber()
	if al == bl {
		return a.ColumnNumber() - b.ColumnNumber()
	}
	return al - bl
}

// AddDeclaration adds a Declaration to the RuleSet. When sibling is given and is in this rule
// set, the declarations on its line from its column on move one column to the right, and the new
// declaration takes its position. A declaration without a line number goes on the line after
// the last one.
// Matches PHP's RuleSet::addDeclaration (and legacy addRule).
func (rs *RuleSet) AddDeclaration(decl *Declaration, sibling ...*Declaration) {
	if decl == nil {
		return
	}
	var siblingDecl *Declaration
	if len(sibling) > 0 {
		siblingDecl = sibling[0]
	}
	if siblingDecl != nil && slices.Contains(rs.declarations, siblingDecl) {
		siblingLine, siblingColumn := siblingDecl.LineNumber(), siblingDecl.ColumnNumber()
		fromColumn := max(siblingColumn, 0)
		for _, existing := range rs.declarations {
			if existing.LineNumber() == siblingLine && existing.ColumnNumber() >= fromColumn {
				existing.SetPosition(siblingLine, existing.ColumnNumber()+1)
			}
		}
		decl.SetPosition(siblingLine, siblingColumn)
	}

	if !decl.HasLineNumber() {
		column := max(decl.ColumnNumber(), 0)
		sorted := rs.Declarations()
		if len(sorted) > 0 {
			decl.SetPosition(sorted[len(sorted)-1].LineNumber()+1, column)
		} else {
			decl.SetPosition(1, column)
		}
	} else if !decl.HasColumnNumber() {
		decl.SetPosition(decl.LineNumber(), 0)
	}

	rs.declarations = append(rs.declarations, decl)
}

// matchesPropertyPattern reports whether a property name matches a search pattern: the name
// itself, or with a pattern ending in `-` the name without the dash and every name with that
// prefix.
func matchesPropertyPattern(propertyName, pattern string) bool {
	if propertyName == pattern {
		return true
	}
	if strings.HasSuffix(pattern, "-") {
		base := pattern[:len(pattern)-1]
		return strings.HasPrefix(propertyName, pattern) || propertyName == base
	}
	return false
}

// Declarations returns the declarations whose property name matches the optional search
// pattern, ordered by (line, column). Without a pattern every declaration is returned; an
// empty pattern matches only the empty property name.
// Matches PHP's RuleSet::getDeclarations (and legacy getRules).
func (rs *RuleSet) Declarations(searchPattern ...string) []*Declaration {
	hasPattern, pattern := splitSearchPattern(searchPattern)
	var res []*Declaration
	for _, decl := range rs.declarations {
		if !hasPattern || matchesPropertyPattern(decl.PropertyName(), pattern) {
			res = append(res, decl)
		}
	}
	slices.SortStableFunc(res, func(a, b *Declaration) int { return comparePositionable(a, b) })
	return res
}

// SetDeclarations replaces all declarations in the RuleSet.
// Matches PHP's RuleSet::setDeclarations (and legacy setRules).
func (rs *RuleSet) SetDeclarations(declarations []*Declaration) {
	rs.declarations = nil
	for _, d := range declarations {
		rs.AddDeclaration(d)
	}
}

// DeclarationsAssociative returns a map from property name to the last matching Declaration.
// Matches PHP's RuleSet::getDeclarationsAssociative (and legacy getRulesAssoc).
func (rs *RuleSet) DeclarationsAssociative(searchPattern ...string) map[string]*Declaration {
	res := make(map[string]*Declaration)
	for _, d := range rs.Declarations(searchPattern...) {
		res[d.PropertyName()] = d
	}
	return res
}

// RemoveDeclaration removes a Declaration by pointer identity.
// Matches PHP's RuleSet::removeDeclaration (and legacy removeRule).
func (rs *RuleSet) RemoveDeclaration(decl *Declaration) {
	if decl == nil {
		return
	}
	rs.declarations = slices.DeleteFunc(rs.declarations, func(d *Declaration) bool {
		return d == decl
	})
}

// RemoveMatchingDeclarations removes every declaration whose property name matches
// searchPattern.
// Matches PHP's RuleSet::removeMatchingDeclarations (and legacy removeMatchingRules).
func (rs *RuleSet) RemoveMatchingDeclarations(searchPattern string) {
	rs.declarations = slices.DeleteFunc(rs.declarations, func(d *Declaration) bool {
		return matchesPropertyPattern(d.PropertyName(), searchPattern)
	})
}

// RemoveAllDeclarations clears every declaration from the RuleSet.
// Matches PHP's RuleSet::removeAllDeclarations (and legacy removeAllRules).
func (rs *RuleSet) RemoveAllDeclarations() {
	rs.declarations = nil
}

// Render serializes the declarations in the RuleSet.
// Matches PHP's RuleSet::render.
func (rs *RuleSet) Render(format *OutputFormat) (string, error) {
	return rs.renderDeclarations(format)
}

func (rs *RuleSet) renderDeclarations(format *OutputFormat) (string, error) {
	format = format.normalized()
	nextFormat := format.nextLevel()
	nextOF := nextFormat.formatter()
	of := format.formatter()

	var b strings.Builder
	isFirst := true
	for _, decl := range rs.Declarations() {
		rendered, ok, err := nextOF.safely(func() (string, error) {
			return decl.Render(nextFormat)
		})
		if err != nil {
			return "", err
		}
		if !ok {
			continue
		}
		if isFirst {
			isFirst = false
			b.WriteString(nextOF.spaceBeforeRules())
		} else {
			b.WriteString(nextOF.spaceBetweenRules())
		}
		b.WriteString(rendered)
	}
	if !isFirst {
		b.WriteString(of.spaceAfterRules())
	}
	return of.removeLastSemicolon(b.String()), nil
}

func parseRuleSet(st *parserState, rs *RuleSet) error {
	for st.comes(";", false) {
		if _, err := st.consumeString(";"); err != nil {
			return err
		}
	}
	for {
		var commentsBefore []*Comment
		if _, err := st.consumeWhiteSpace(&commentsBefore); err != nil {
			return err
		}
		if st.comes("}", false) {
			break
		}
		var decl *Declaration
		var err error
		if st.settings.UsesLenientParsing() {
			decl, err = parseDeclaration(st, commentsBefore)
			if err != nil {
				if !isUnexpectedToken(err) {
					return err
				}
				consumed, cerr := st.consumeUntil([]string{"\n", ";", "}"}, false, true, false, nil)
				if cerr != nil {
					if isUnexpectedToken(cerr) {
						// Reached end of document; close RuleSet.
						return nil
					}
					return cerr
				}
				if len(consumed) > 0 && st.streql(consumed[len(consumed)-1:], "}", true) {
					st.backtrack(1)
				} else {
					for st.comes(";", false) {
						if _, err := st.consumeString(";"); err != nil {
							return err
						}
					}
				}
			}
		} else {
			decl, err = parseDeclaration(st, commentsBefore)
			if err != nil {
				return err
			}
		}
		if decl != nil {
			rs.AddDeclaration(decl)
		}
	}
	_, err := st.consumeString("}")
	return err
}

// AtRuleSet represents a rule-set at-rule such as `@font-face` or `@page`.
// Matches PHP's Sabberworm\CSS\RuleSet\AtRuleSet.
type AtRuleSet struct {
	RuleSet
	ruleType  string
	arguments string
}

// NewAtRuleSet creates an AtRuleSet with name, optional arguments, and optional 1-based line number.
// Matches PHP's AtRuleSet::__construct.
func NewAtRuleSet(ruleType string, arguments string, lineNumber ...int) *AtRuleSet {
	return &AtRuleSet{
		RuleSet:   *NewRuleSet(lineNumber...),
		ruleType:  ruleType,
		arguments: arguments,
	}
}

// AtRuleName returns the at-rule identifier without "@".
// Matches PHP's AtRuleSet::atRuleName.
func (a *AtRuleSet) AtRuleName() string {
	return a.ruleType
}

// AtRuleArgs returns the at-rule arguments string.
// Matches PHP's AtRuleSet::atRuleArgs.
func (a *AtRuleSet) AtRuleArgs() string {
	return a.arguments
}

// Render renders `@type[ arguments] { declarations }`.
// Matches PHP's AtRuleSet::render.
func (a *AtRuleSet) Render(format *OutputFormat) (string, error) {
	of := format.formatter()
	var b strings.Builder
	b.WriteString(of.comments(a))
	b.WriteByte('@')
	b.WriteString(a.ruleType)
	if a.arguments != "" {
		b.WriteByte(' ')
		b.WriteString(a.arguments)
	}
	b.WriteString(of.spaceBeforeOpeningBrace())
	b.WriteByte('{')
	decls, err := a.renderDeclarations(format)
	if err != nil {
		return "", err
	}
	b.WriteString(decls)
	b.WriteByte('}')
	return b.String(), nil
}

// DeclarationBlock represents a CSS rule constrained by one or more selectors.
// Matches PHP's Sabberworm\CSS\RuleSet\DeclarationBlock.
type DeclarationBlock struct {
	position
	commentContainer
	selectors []*Selector
	ruleSet   *RuleSet
}

// NewDeclarationBlock creates an empty DeclarationBlock with optional 1-based line number.
// Matches PHP's DeclarationBlock::__construct.
func NewDeclarationBlock(lineNumber ...int) *DeclarationBlock {
	line := 0
	if len(lineNumber) > 0 {
		line = lineNumber[0]
	}
	return &DeclarationBlock{
		position: makePosition(line, -1),
		ruleSet:  NewRuleSet(line),
	}
}

func (*DeclarationBlock) cssListItem() {}

// Selectors returns the block's selector list.
// Matches PHP's DeclarationBlock::getSelectors.
func (db *DeclarationBlock) Selectors() []*Selector {
	return slices.Clone(db.selectors)
}

// SetSelectors replaces the block's selector list.
// Matches PHP's DeclarationBlock::setSelectors(array<Selector>).
func (db *DeclarationBlock) SetSelectors(selectors []*Selector) {
	db.selectors = slices.Clone(selectors)
}

// SetSelectorsFromString parses a comma-separated selector string and replaces the block's selectors.
// Set inKeyFrame to true for keyframe selector validation.
// Matches PHP's DeclarationBlock::setSelectors(string).
func (db *DeclarationBlock) SetSelectorsFromString(selectors string, inKeyFrame ...bool) error {
	isKF := len(inKeyFrame) > 0 && inKeyFrame[0]
	st, err := newParserState(selectors, NewSettings(), 1)
	if err != nil {
		return err
	}
	parsed, err := parseSelectors(st, isKF, nil)
	if err != nil || !st.isEnd() {
		return newUnexpectedTokenError("Selector(s) string is not valid.", selectors, "custom", 0)
	}
	db.selectors = parsed
	return nil
}

// RemoveSelector removes the first selector whose rendered string equals selectorToRemove.
// Matches PHP's DeclarationBlock::removeSelector.
func (db *DeclarationBlock) RemoveSelector(selectorToRemove string) bool {
	for i, sel := range db.selectors {
		if sel.Selector() == selectorToRemove {
			db.selectors = slices.Delete(db.selectors, i, i+1)
			return true
		}
	}
	return false
}

// RemoveSelectorNode removes the first selector matching sel's rendered string.
// Matches PHP's DeclarationBlock::removeSelector(Selector).
func (db *DeclarationBlock) RemoveSelectorNode(sel *Selector) bool {
	if sel == nil {
		return false
	}
	return db.RemoveSelector(sel.Selector())
}

// RuleSet returns the underlying *RuleSet holding this block's declarations.
// Matches PHP's DeclarationBlock::getRuleSet.
func (db *DeclarationBlock) RuleSet() *RuleSet {
	if db.ruleSet == nil {
		db.ruleSet = NewRuleSet(db.LineNumber())
	}
	return db.ruleSet
}

// AddDeclaration delegates to the underlying RuleSet.
// Matches PHP's DeclarationBlock::addDeclaration.
func (db *DeclarationBlock) AddDeclaration(decl *Declaration, sibling ...*Declaration) {
	db.RuleSet().AddDeclaration(decl, sibling...)
}

// Declarations delegates to the underlying RuleSet.
// Matches PHP's DeclarationBlock::getDeclarations.
func (db *DeclarationBlock) Declarations(searchPattern ...string) []*Declaration {
	return db.RuleSet().Declarations(searchPattern...)
}

// SetDeclarations delegates to the underlying RuleSet.
// Matches PHP's DeclarationBlock::setDeclarations.
func (db *DeclarationBlock) SetDeclarations(declarations []*Declaration) {
	db.RuleSet().SetDeclarations(declarations)
}

// DeclarationsAssociative delegates to the underlying RuleSet.
// Matches PHP's DeclarationBlock::getDeclarationsAssociative.
func (db *DeclarationBlock) DeclarationsAssociative(searchPattern ...string) map[string]*Declaration {
	return db.RuleSet().DeclarationsAssociative(searchPattern...)
}

// RemoveDeclaration delegates to the underlying RuleSet.
// Matches PHP's DeclarationBlock::removeDeclaration.
func (db *DeclarationBlock) RemoveDeclaration(decl *Declaration) {
	db.RuleSet().RemoveDeclaration(decl)
}

// RemoveMatchingDeclarations delegates to the underlying RuleSet.
// Matches PHP's DeclarationBlock::removeMatchingDeclarations.
func (db *DeclarationBlock) RemoveMatchingDeclarations(searchPattern string) {
	db.RuleSet().RemoveMatchingDeclarations(searchPattern)
}

// RemoveAllDeclarations delegates to the underlying RuleSet.
// Matches PHP's DeclarationBlock::removeAllDeclarations.
func (db *DeclarationBlock) RemoveAllDeclarations() {
	db.RuleSet().RemoveAllDeclarations()
}

// Render serializes the declaration block. Returns ErrOutput if no selectors remain.
// Matches PHP's DeclarationBlock::render.
func (db *DeclarationBlock) Render(format *OutputFormat) (string, error) {
	format = format.normalized()
	of := format.formatter()
	var b strings.Builder
	b.WriteString(of.comments(db))
	if len(db.selectors) == 0 {
		return "", newOutputError("Attempt to print declaration block with missing selector", db.LineNumber())
	}
	b.WriteString(format.ContentBeforeDeclarationBlock())
	selSep := of.spaceBeforeSelectorSeparator() + "," + of.spaceAfterSelectorSeparator()
	for i, sel := range db.selectors {
		if i > 0 {
			b.WriteString(selSep)
		}
		rendered, err := sel.Render(format)
		if err != nil {
			return "", err
		}
		b.WriteString(rendered)
	}
	b.WriteString(format.ContentAfterDeclarationBlockSelectors())
	b.WriteString(of.spaceBeforeOpeningBrace())
	b.WriteByte('{')
	rules, err := db.RuleSet().Render(format)
	if err != nil {
		return "", err
	}
	b.WriteString(rules)
	b.WriteByte('}')
	b.WriteString(format.ContentAfterDeclarationBlock())
	return b.String(), nil
}

func parseSelectors(st *parserState, isKeyframe bool, comments *[]*Comment) ([]*Selector, error) {
	var selectors []*Selector
	for {
		sel, err := parseSelector(st, isKeyframe, comments)
		if err != nil {
			return nil, err
		}
		selectors = append(selectors, sel)
		if !st.consumeIfComes(",") {
			break
		}
	}
	return selectors, nil
}

func parseDeclarationBlock(st *parserState, isKeyframe bool) (*DeclarationBlock, error) {
	var comments []*Comment
	result := NewDeclarationBlock(st.currentLine())

	selectors, err := parseSelectors(st, isKeyframe, &comments)
	if err == nil {
		result.SetSelectors(selectors)
		if st.comes("{", false) {
			_, err = st.consumeCount(1)
		}
	}
	if err != nil {
		if isUnexpectedToken(err) && st.settings.UsesLenientParsing() {
			if !st.consumeIfComes("}") {
				if _, cerr := st.consumeUntil([]string{"}"}, true, false, true, nil); cerr != nil {
					return nil, cerr
				}
			}
			return nil, nil
		}
		return nil, err
	}

	result.SetComments(comments)
	if err := parseRuleSet(st, result.RuleSet()); err != nil {
		return nil, err
	}
	if err := st.countValue(); err != nil {
		return nil, err
	}
	return result, nil
}

// FormatErrorHelper ensures fmt is referenced if needed.
var _ = fmt.Sprintf

// Rule is the name Declaration had before sabberworm/php-css-parser 9.2; it is still an alias
// there until v10.0. Matches PHP's Sabberworm\CSS\Rule\Rule.
type Rule = *Declaration

// GetRule is the name PropertyName had before sabberworm/php-css-parser 9.2.
// Matches PHP's Rule::getRule.
func (d *Declaration) GetRule() string {
	return d.PropertyName()
}

// SetRule is the name SetPropertyName had before sabberworm/php-css-parser 9.2.
// Matches PHP's Rule::setRule.
func (d *Declaration) SetRule(propertyName string) {
	d.SetPropertyName(propertyName)
}

// The deprecated `Rule` names of the declaration methods, kept until v10.0 of the PHP package.
// Each one is the method named in its comment.

// AddRule matches PHP's RuleSet::addRule.
func (rs *RuleSet) AddRule(declaration *Declaration, sibling ...*Declaration) {
	rs.AddDeclaration(declaration, sibling...)
}

// GetRules matches PHP's RuleSet::getRules.
func (rs *RuleSet) GetRules(searchPattern ...string) []*Declaration {
	return rs.Declarations(searchPattern...)
}

// GetRulesAssoc matches PHP's RuleSet::getRulesAssoc.
func (rs *RuleSet) GetRulesAssoc(searchPattern ...string) map[string]*Declaration {
	return rs.DeclarationsAssociative(searchPattern...)
}

// SetRules matches PHP's RuleSet::setRules.
func (rs *RuleSet) SetRules(declarations []*Declaration) {
	rs.SetDeclarations(declarations)
}

// RemoveRule matches PHP's RuleSet::removeRule.
func (rs *RuleSet) RemoveRule(declaration *Declaration) {
	rs.RemoveDeclaration(declaration)
}

// RemoveMatchingRules matches PHP's RuleSet::removeMatchingRules.
func (rs *RuleSet) RemoveMatchingRules(searchPattern string) {
	rs.RemoveMatchingDeclarations(searchPattern)
}

// RemoveAllRules matches PHP's RuleSet::removeAllRules.
func (rs *RuleSet) RemoveAllRules() {
	rs.RemoveAllDeclarations()
}

// AddRule matches PHP's DeclarationBlock::addRule.
func (db *DeclarationBlock) AddRule(declaration *Declaration, sibling ...*Declaration) {
	db.AddDeclaration(declaration, sibling...)
}

// GetRules matches PHP's DeclarationBlock::getRules.
func (db *DeclarationBlock) GetRules(searchPattern ...string) []*Declaration {
	return db.RuleSet().GetRules(searchPattern...)
}

// GetRulesAssoc matches PHP's DeclarationBlock::getRulesAssoc.
func (db *DeclarationBlock) GetRulesAssoc(searchPattern ...string) map[string]*Declaration {
	return db.RuleSet().GetRulesAssoc(searchPattern...)
}

// SetRules matches PHP's DeclarationBlock::setRules.
func (db *DeclarationBlock) SetRules(declarations []*Declaration) {
	db.RuleSet().SetRules(declarations)
}

// RemoveRule matches PHP's DeclarationBlock::removeRule.
func (db *DeclarationBlock) RemoveRule(declaration *Declaration) {
	db.RuleSet().RemoveRule(declaration)
}

// RemoveMatchingRules matches PHP's DeclarationBlock::removeMatchingRules.
func (db *DeclarationBlock) RemoveMatchingRules(searchPattern string) {
	db.RuleSet().RemoveMatchingRules(searchPattern)
}

// RemoveAllRules matches PHP's DeclarationBlock::removeAllRules.
func (db *DeclarationBlock) RemoveAllRules() {
	db.RuleSet().RemoveAllRules()
}
