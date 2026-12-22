// Provenance: ported from sabberworm/php-css-parser v9.5.0 (MIT).

package cssparser

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// Value represents a CSS property value or value list component.
// Concrete implementations are RawValue, *Size, *CSSString, *URL, *RuleValueList,
// *CalcRuleValueList, *LineName, *CSSFunction, *CalcFunction, and *Color.
// Matches PHP's Sabberworm\CSS\Value\Value (plus string values via RawValue).
type Value interface {
	Renderable
	cssValue()
}

// RawValue represents an unquoted CSS keyword, identifier, operator, or unicode
// range (corresponding to plain PHP string values in Sabberworm\CSS).
type RawValue string

func (RawValue) cssValue() {}

// String returns the underlying raw value string.
func (r RawValue) String() string {
	return string(r)
}

// Render returns the raw value string unchanged.
func (r RawValue) Render(_ *OutputFormat) (string, error) {
	return string(r), nil
}

// ValueList is implemented by list-like CSS values (*RuleValueList,
// *CalcRuleValueList, *LineName, *CSSFunction, *CalcFunction, *Color).
// Matches PHP's Sabberworm\CSS\Value\ValueList.
type ValueList interface {
	Value
	Positionable
	// Components returns the elements of the value list.
	Components() []Value
	// SetComponents replaces the elements of the value list.
	SetComponents(components []Value)
	// AddComponent appends an element to the value list.
	AddComponent(component Value)
	// Separator returns the list separator string (e.g. ",", " ", "/", "=").
	Separator() string
	// SetSeparator changes the list separator string.
	SetSeparator(separator string)
}

// RuleValueList represents a separated list of CSS values such as
// `10px 2em 1cm 2%` or `Verdana, Helvetica, sans-serif`.
// Matches PHP's Sabberworm\CSS\Value\RuleValueList.
type RuleValueList struct {
	position
	components []Value
	separator  string
}

// NewRuleValueList creates an empty RuleValueList with the given separator ("," for a
// comma-separated list; the empty string is a separator of its own) and optional 1-based line
// number.
// Matches PHP's RuleValueList::__construct.
func NewRuleValueList(separator string, lineNumber ...int) *RuleValueList {
	line := 0
	if len(lineNumber) > 0 {
		line = lineNumber[0]
	}
	return &RuleValueList{
		position:  makePosition(line, -1),
		separator: separator,
	}
}

func (*RuleValueList) cssValue() {}

// Components returns the components of the list.
// Matches PHP's ValueList::getListComponents.
func (l *RuleValueList) Components() []Value {
	return slices.Clone(l.components)
}

// SetComponents replaces the components of the list.
// Matches PHP's ValueList::setListComponents.
func (l *RuleValueList) SetComponents(components []Value) {
	l.components = slices.Clone(components)
}

// AddComponent appends a component to the list.
// Matches PHP's ValueList::addListComponent.
func (l *RuleValueList) AddComponent(component Value) {
	l.components = append(l.components, component)
}

// Separator returns the list separator.
// Matches PHP's ValueList::getListSeparator.
func (l *RuleValueList) Separator() string {
	return l.separator
}

// SetSeparator updates the list separator.
// Matches PHP's ValueList::setListSeparator.
func (l *RuleValueList) SetSeparator(separator string) {
	l.separator = separator
}

// Render serializes the list components joined by the configured separator spacing.
// Matches PHP's ValueList::render.
func (l *RuleValueList) Render(format *OutputFormat) (string, error) {
	of := format.formatter()
	sep := of.spaceBeforeListArgumentSeparator(l.separator) +
		l.separator +
		of.spaceAfterListArgumentSeparator(l.separator)
	return of.implodeValues(sep, l.components)
}

// CalcRuleValueList holds the space-separated operands and operators inside a calc() call.
// Matches PHP's Sabberworm\CSS\Value\CalcRuleValueList.
type CalcRuleValueList struct {
	RuleValueList
}

// NewCalcRuleValueList creates an empty CalcRuleValueList with optional 1-based line number.
// Matches PHP's CalcRuleValueList::__construct.
func NewCalcRuleValueList(lineNumber ...int) *CalcRuleValueList {
	return &CalcRuleValueList{
		RuleValueList: *NewRuleValueList(",", lineNumber...),
	}
}

// Render joins calc() tokens with a single space.
// Matches PHP's CalcRuleValueList::render.
func (c *CalcRuleValueList) Render(format *OutputFormat) (string, error) {
	return format.formatter().implodeValues(" ", c.components)
}

// LineName represents a named CSS Grid line list like `[linename1 linename2]`.
// Matches PHP's Sabberworm\CSS\Value\LineName.
type LineName struct {
	RuleValueList
}

// NewLineName creates a LineName from grid line identifier names and optional 1-based line number.
// Matches PHP's LineName::__construct.
func NewLineName(names []string, lineNumber ...int) *LineName {
	rvl := NewRuleValueList(" ", lineNumber...)
	for _, n := range names {
		rvl.AddComponent(RawValue(n))
	}
	return &LineName{RuleValueList: *rvl}
}

// Render renders the grid line names wrapped in square brackets using compact spacing.
// Matches PHP's LineName::render.
func (ln *LineName) Render(_ *OutputFormat) (string, error) {
	inner, err := ln.RuleValueList.Render(NewCompactOutputFormat())
	if err != nil {
		return "", err
	}
	return "[" + inner + "]", nil
}

func parseLineName(st *parserState) (*LineName, error) {
	if _, err := st.consumeString("["); err != nil {
		return nil, err
	}
	if _, err := st.consumeWhiteSpace(nil); err != nil {
		return nil, err
	}
	var names []string
	for {
		if st.settings.UsesLenientParsing() {
			name, err := st.parseIdentifier(true)
			if err != nil {
				if isUnexpectedToken(err) && st.comes("]", false) {
					// Empty [] allowed in lenient mode.
				} else {
					return nil, err
				}
			} else {
				names = append(names, name)
			}
		} else {
			name, err := st.parseIdentifier(true)
			if err != nil {
				return nil, err
			}
			names = append(names, name)
		}
		if _, err := st.consumeWhiteSpace(nil); err != nil {
			return nil, err
		}
		if st.comes("]", false) {
			break
		}
	}
	if _, err := st.consumeString("]"); err != nil {
		return nil, err
	}
	if err := st.countValue(); err != nil {
		return nil, err
	}
	return NewLineName(names, st.currentLine()), nil
}

// CSSString represents a quoted CSS string value.
// Matches PHP's Sabberworm\CSS\Value\CSSString.
type CSSString struct {
	position
	value string
}

// NewCSSString creates a CSSString with optional 1-based line number.
// Matches PHP's CSSString::__construct.
func NewCSSString(value string, lineNumber ...int) *CSSString {
	line := 0
	if len(lineNumber) > 0 {
		line = lineNumber[0]
	}
	return &CSSString{
		position: makePosition(line, -1),
		value:    value,
	}
}

func (*CSSString) cssValue() {}

// String returns the unquoted string contents.
// Matches PHP's CSSString::getString.
func (s *CSSString) String() string {
	return s.value
}

// SetString replaces the unquoted string contents.
// Matches PHP's CSSString::setString.
func (s *CSSString) SetString(value string) {
	s.value = value
}

// Render renders the string wrapped in format's quote character with escapes applied.
// Matches PHP's CSSString::render.
func (s *CSSString) Render(format *OutputFormat) (string, error) {
	q := format.normalized().StringQuotingType()
	var b strings.Builder
	b.WriteString(q)
	for i := 0; i < len(s.value); i++ {
		c := s.value[i]
		switch {
		case c == '\\':
			b.WriteString(`\\`)
		case len(q) == 1 && c == q[0]:
			b.WriteByte('\\')
			b.WriteByte(c)
		case c == '\n':
			b.WriteString(`\A`)
		default:
			b.WriteByte(c)
		}
	}
	b.WriteString(q)
	return b.String(), nil
}

func parseCSSString(st *parserState) (*CSSString, error) {
	begin := st.peek1()
	quote := ""
	if begin == "'" || begin == `"` {
		quote = begin
		if _, err := st.consumeString(quote); err != nil {
			return nil, err
		}
	}
	var b strings.Builder
	if quote == "" {
		// Unquoted strings end in whitespace or with braces, brackets, parentheses, angle brackets.
		// PHP reads one more character, so they cannot end at the end of the input.
		for {
			p := st.peek1()
			if p == "" {
				return nil, newUnexpectedEOFError("1", st.peek(5, 0), "count", st.lineNumber)
			}
			if st.isWhitespaceChar(p) || p == "{" || p == "}" || p == "(" || p == ")" || p == "<" || p == ">" || p == "[" || p == "]" {
				break
			}
			ch, ok, err := st.parseCharacter(false)
			if err != nil {
				return nil, err
			}
			if !ok {
				break
			}
			b.WriteString(ch)
		}
	} else {
		for !st.comes(quote, false) {
			ch, ok, err := st.parseCharacter(false)
			if err != nil {
				return nil, err
			}
			if !ok {
				return nil, newSourceError("Non-well-formed quoted string "+st.peek(3, 0), st.currentLine())
			}
			b.WriteString(ch)
		}
		if _, err := st.consumeString(quote); err != nil {
			return nil, err
		}
	}
	if err := st.countValue(); err != nil {
		return nil, err
	}
	return NewCSSString(b.String(), st.currentLine()), nil
}

// URL represents a CSS url(...) value. URL targets are never fetched or resolved.
// Matches PHP's Sabberworm\CSS\Value\URL.
type URL struct {
	position
	url *CSSString
}

// NewURL creates a URL value wrapping a *CSSString with optional 1-based line number.
// Matches PHP's URL::__construct.
func NewURL(url *CSSString, lineNumber ...int) *URL {
	if url == nil {
		url = NewCSSString("")
	}
	line := 0
	if len(lineNumber) > 0 {
		line = lineNumber[0]
	}
	return &URL{
		position: makePosition(line, -1),
		url:      url,
	}
}

func (*URL) cssValue() {}

// URL returns the inner *CSSString.
// Matches PHP's URL::getURL.
func (u *URL) URL() *CSSString {
	return u.url
}

// SetURL replaces the inner *CSSString.
// Matches PHP's URL::setURL.
func (u *URL) SetURL(url *CSSString) {
	if url == nil {
		url = NewCSSString("")
	}
	u.url = url
}

// Render renders the URL in url("...") notation.
// Matches PHP's URL::render.
func (u *URL) Render(format *OutputFormat) (string, error) {
	inner, err := u.url.Render(format)
	if err != nil {
		return "", err
	}
	return "url(" + inner + ")", nil
}

func parseURL(st *parserState) (*URL, error) {
	anc := st.anchor()
	var idBuf strings.Builder
	for i := 0; i < 3; i++ {
		ch, ok, err := st.parseCharacter(true)
		if err != nil {
			return nil, err
		}
		if !ok {
			break
		}
		idBuf.WriteString(ch)
	}
	useURL := st.streql(idBuf.String(), "url", true)
	if useURL {
		if _, err := st.consumeWhiteSpace(nil); err != nil {
			return nil, err
		}
		if _, err := st.consumeString("("); err != nil {
			return nil, err
		}
	} else {
		anc.backtrack()
	}
	if _, err := st.consumeWhiteSpace(nil); err != nil {
		return nil, err
	}
	cssStr, err := parseCSSString(st)
	if err != nil {
		return nil, err
	}
	res := NewURL(cssStr, st.currentLine())
	if useURL {
		if _, err := st.consumeWhiteSpace(nil); err != nil {
			return nil, err
		}
		if _, err := st.consumeString(")"); err != nil {
			return nil, err
		}
	}
	if err := st.countValue(); err != nil {
		return nil, err
	}
	return res, nil
}

// Size represents a CSS numeric dimension, percentage, angle, duration,
// frequency, or unitless number.
// Matches PHP's Sabberworm\CSS\Value\Size.
type Size struct {
	position
	size             float64
	unit             string
	hasUnit          bool
	isColorComponent bool
}

var (
	absoluteSizeUnits = []string{
		"px", "pt", "pc", "cm", "mm", "mozmm", "in",
		"vh", "dvh", "svh", "lvh", "vw", "vmin", "vmax", "rem",
	}
	relativeSizeUnits = []string{"%", "em", "ex", "ch", "fr"}
	nonSizeUnits      = []string{"deg", "grad", "rad", "s", "ms", "turn", "Hz", "kHz"}

	// sizeUnitsByLength maps length (descending) to lowercase->canonical unit names.
	sizeUnitLengths = []int{5, 4, 3, 2, 1}
	sizeUnitsByLen  map[int]map[string]string
)

func init() {
	sizeUnitsByLen = make(map[int]map[string]string)
	all := make([]string, 0, len(absoluteSizeUnits)+len(relativeSizeUnits)+len(nonSizeUnits))
	all = append(all, absoluteSizeUnits...)
	all = append(all, relativeSizeUnits...)
	all = append(all, nonSizeUnits...)
	for _, u := range all {
		l := len(u)
		if sizeUnitsByLen[l] == nil {
			sizeUnitsByLen[l] = make(map[string]string)
		}
		sizeUnitsByLen[l][strings.ToLower(u)] = u
	}
}

// NewSize creates a Size with value, optional unit (empty means unitless),
// isColorComponent flag, and optional 1-based line number.
// Matches PHP's Size::__construct.
func NewSize(size float64, unit string, isColorComponent bool, lineNumber ...int) *Size {
	line := 0
	if len(lineNumber) > 0 {
		line = lineNumber[0]
	}
	return &Size{
		position:         makePosition(line, -1),
		size:             size,
		unit:             unit,
		hasUnit:          unit != "",
		isColorComponent: isColorComponent,
	}
}

func (*Size) cssValue() {}

// Size returns the numeric value.
// Matches PHP's Size::getSize.
func (s *Size) Size() float64 {
	return s.size
}

// SetSize updates the numeric value.
// Matches PHP's Size::setSize.
func (s *Size) SetSize(size float64) {
	s.size = size
}

// Unit returns the unit string, or "" if unitless.
// Matches PHP's Size::getUnit.
func (s *Size) Unit() string {
	return s.unit
}

// HasUnit reports whether this Size carries a unit.
func (s *Size) HasUnit() bool {
	return s.hasUnit
}

// SetUnit updates the unit. As in PHP, the empty string is a unit of its own, distinct from
// no unit: a size with it is not relative.
// Matches PHP's Size::setUnit.
func (s *Size) SetUnit(unit string) {
	s.unit = unit
	s.hasUnit = true
}

// ClearUnit makes this size unitless.
func (s *Size) ClearUnit() {
	s.unit = ""
	s.hasUnit = false
}

// IsColorComponent reports whether this Size is a channel inside a Color.
// Matches PHP's Size::isColorComponent.
func (s *Size) IsColorComponent() bool {
	return s.isColorComponent
}

// IsSize reports whether this Size represents a screen dimension (not an angle,
// duration, frequency, or color component).
// Matches PHP's Size::isSize.
func (s *Size) IsSize() bool {
	if s.hasUnit && slices.Contains(nonSizeUnits, s.unit) {
		return false
	}
	return !s.isColorComponent
}

// IsRelative reports whether this Size uses a relative unit (%, em, ex, ch, fr)
// or is a non-zero unitless number.
// Matches PHP's Size::isRelative.
func (s *Size) IsRelative() bool {
	if s.hasUnit && slices.Contains(relativeSizeUnits, s.unit) {
		return true
	}
	if !s.hasUnit && s.size != 0 {
		return true
	}
	return false
}

// Render formats the number matching PHP's Size::render (dropping leading zero
// before decimal point and expanding scientific notation) followed by the unit.
// Matches PHP's Size::render.
func (s *Size) Render(_ *OutputFormat) (string, error) {
	val := s.size
	if math.IsNaN(val) {
		return "NAN" + s.unit, nil
	}
	if math.IsInf(val, 0) {
		if val < 0 {
			return "-INF" + s.unit, nil
		}
		return "INF" + s.unit, nil
	}
	// Format like PHP's (string)$float (14 significant digits).
	raw := strconv.FormatFloat(val, 'G', 14, 64)
	if strings.ContainsAny(raw, "eE") {
		fixed := fmt.Sprintf("%f", val)
		// Strip trailing fractional zeros and optional decimal point, matching
		// PHP's preg_replace("/\\.?0+$/", "", sprintf('%f', $this->size)).
		if dot := strings.IndexByte(fixed, '.'); dot >= 0 {
			end := len(fixed)
			for end > dot+1 && fixed[end-1] == '0' {
				end--
			}
			if end == dot+1 {
				end = dot
			}
			raw = fixed[:end]
		} else {
			raw = fixed
		}
	}
	if strings.HasPrefix(raw, "0.") {
		raw = raw[1:]
	} else if strings.HasPrefix(raw, "-0.") {
		raw = "-" + raw[2:]
	}
	if s.hasUnit {
		return raw + s.unit, nil
	}
	return raw, nil
}

func isASCIIDigitString(s string) bool {
	return len(s) == 1 && s[0] >= '0' && s[0] <= '9'
}

func parseSize(st *parserState, isColorComponent bool) (*Size, error) {
	var b strings.Builder
	if st.comes("-", false) {
		ch, err := st.consumeString("-")
		if err != nil {
			return nil, err
		}
		b.WriteString(ch)
	}
	for isASCIIDigitString(st.peek1()) || st.comes(".", false) || st.comes("e", true) {
		if st.comes(".", false) {
			ch, err := st.consumeString(".")
			if err != nil {
				return nil, err
			}
			b.WriteString(ch)
		} else if st.comes("e", true) {
			la := st.peek(1, 1)
			if isASCIIDigitString(la) || la == "+" || la == "-" {
				ch, err := st.consumeCount(2)
				if err != nil {
					return nil, err
				}
				b.WriteString(ch)
			} else {
				break
			}
		} else {
			ch, err := st.consumeCount(1)
			if err != nil {
				return nil, err
			}
			b.WriteString(ch)
		}
	}

	unit := ""
	for _, length := range sizeUnitLengths {
		m := sizeUnitsByLen[length]
		key := strings.ToLower(st.peek(length, 0))
		if canon, ok := m[key]; ok {
			if _, err := st.consumeCount(length); err != nil {
				return nil, err
			}
			unit = canon
			break
		}
	}

	num := phpFloat(b.String())
	if err := st.countValue(); err != nil {
		return nil, err
	}
	return NewSize(num, unit, isColorComponent, st.currentLine()), nil
}

// CSSFunction represents a CSS function call value such as `rotate(90deg)` or
// `linear-gradient(#000, #fff)`.
// Matches PHP's Sabberworm\CSS\Value\CSSFunction.
type CSSFunction struct {
	RuleValueList
	name string
}

// NewCSSFunction creates a CSSFunction with name, arguments, separator (default ","),
// and optional 1-based line number. If arguments is a single *RuleValueList, its
// components and separator are unpacked matching PHP's CSSFunction::__construct.
func NewCSSFunction(name string, arguments []Value, separator string, lineNumber ...int) *CSSFunction {
	if separator == "" {
		separator = ","
	}
	if len(arguments) == 1 {
		if rvl, ok := arguments[0].(*RuleValueList); ok {
			separator = rvl.Separator()
			arguments = rvl.Components()
		}
	}
	rvl := NewRuleValueList(separator, lineNumber...)
	rvl.SetComponents(arguments)
	return &CSSFunction{
		RuleValueList: *rvl,
		name:          name,
	}
}

// Name returns the function name.
// Matches PHP's CSSFunction::getName.
func (f *CSSFunction) Name() string {
	return f.name
}

// SetName updates the function name.
// Matches PHP's CSSFunction::setName.
func (f *CSSFunction) SetName(name string) {
	f.name = name
}

// Arguments returns the function arguments (same slice as Components).
// Matches PHP's CSSFunction::getArguments.
func (f *CSSFunction) Arguments() []Value {
	return f.Components()
}

// Render renders `name(args)`.
// Matches PHP's CSSFunction::render.
func (f *CSSFunction) Render(format *OutputFormat) (string, error) {
	args, err := f.RuleValueList.Render(format)
	if err != nil {
		return "", err
	}
	return f.name + "(" + args + ")", nil
}

func parseCSSFunction(st *parserState, ignoreCase bool) (*CSSFunction, error) {
	if err := st.enterDepth(); err != nil {
		return nil, err
	}
	defer st.leaveDepth()

	name, err := st.parseIdentifier(ignoreCase)
	if err != nil {
		return nil, err
	}
	if _, err := st.consumeString("("); err != nil {
		return nil, err
	}
	argVal, err := parseValue(st, []string{"=", " ", ","})
	if err != nil {
		return nil, err
	}
	var fn *CSSFunction
	if rvl, ok := argVal.(*RuleValueList); ok {
		fn = NewCSSFunction(name, rvl.Components(), rvl.Separator(), st.currentLine())
	} else {
		fn = NewCSSFunction(name, []Value{argVal}, ",", st.currentLine())
	}
	if _, err := st.consumeString(")"); err != nil {
		return nil, err
	}
	if err := st.countValue(); err != nil {
		return nil, err
	}
	return fn, nil
}

// CalcFunction represents a CSS calc(...) expression.
// Matches PHP's Sabberworm\CSS\Value\CalcFunction.
type CalcFunction struct {
	CSSFunction
}

// NewCalcFunction creates a CalcFunction wrapping its argument list and optional 1-based line number.
// Matches PHP's CalcFunction::__construct.
func NewCalcFunction(name string, arguments []Value, separator string, lineNumber ...int) *CalcFunction {
	return &CalcFunction{
		CSSFunction: *NewCSSFunction(name, arguments, separator, lineNumber...),
	}
}

func parseCalcFunction(st *parserState) (*CalcFunction, error) {
	if err := st.enterDepth(); err != nil {
		return nil, err
	}
	defer st.leaveDepth()

	const (
		tOperand  = 1
		tOperator = 2
	)
	fnName, err := st.parseIdentifier(true)
	if err != nil {
		return nil, err
	}
	if st.peek1() != "(" {
		return nil, newUnexpectedTokenError("(", st.peek1(), "literal", st.currentLine())
	}
	if fnName != "calc" {
		return nil, newUnexpectedTokenError("calc", fnName, "literal", st.currentLine())
	}
	if _, err := st.consumeString("("); err != nil {
		return nil, err
	}

	calcList := NewCalcRuleValueList(st.currentLine())
	nestingLevel := 0
	defer func() {
		for nestingLevel > 0 {
			st.leaveDepth()
			nestingLevel--
		}
	}()
	lastComponentType := 0

	for !st.comes(")", false) || nestingLevel > 0 {
		if st.isEnd() {
			if nestingLevel == 0 {
				break
			}
			return nil, newUnexpectedEOFError(")", "", "literal", st.currentLine())
		}
		if _, err := st.consumeWhiteSpace(nil); err != nil {
			return nil, err
		}
		if st.comes("(", false) {
			if err := st.enterDepth(); err != nil {
				return nil, err
			}
			nestingLevel++
			ch, err := st.consumeCount(1)
			if err != nil {
				return nil, err
			}
			calcList.AddComponent(RawValue(ch))
			if _, err := st.consumeWhiteSpace(nil); err != nil {
				return nil, err
			}
			continue
		}
		if st.comes(")", false) {
			if nestingLevel > 0 {
				nestingLevel--
				st.leaveDepth()
			}
			ch, err := st.consumeCount(1)
			if err != nil {
				return nil, err
			}
			calcList.AddComponent(RawValue(ch))
			if _, err := st.consumeWhiteSpace(nil); err != nil {
				return nil, err
			}
			continue
		}

		if lastComponentType != tOperand {
			val, err := parsePrimitiveValue(st)
			if err != nil {
				return nil, err
			}
			calcList.AddComponent(val)
			lastComponentType = tOperand
		} else {
			pk := st.peek1()
			if pk == "+" || pk == "-" || pk == "*" || pk == "/" {
				if pk == "-" || pk == "+" {
					before := st.peek(1, -1)
					after := st.peek(1, 1)
					if !st.isASCIIWhitespaceChar(before) || !st.isASCIIWhitespaceChar(after) {
						return nil, newUnexpectedTokenError(
							" "+pk+" ",
							before+st.peek(2, 0),
							"literal",
							st.currentLine(),
						)
					}
				}
				ch, err := st.consumeCount(1)
				if err != nil {
					return nil, err
				}
				calcList.AddComponent(RawValue(ch))
				lastComponentType = tOperator
			} else {
				return nil, newUnexpectedTokenError(
					fmt.Sprintf(`Next token was expected to be an operand of type +, -, *, /. Instead "%s" was found.`, pk),
					"",
					"custom",
					st.currentLine(),
				)
			}
		}
		if _, err := st.consumeWhiteSpace(nil); err != nil {
			return nil, err
		}
	}

	if !st.isEnd() {
		if _, err := st.consumeString(")"); err != nil {
			return nil, err
		}
	}
	if err := st.countValue(); err != nil {
		return nil, err
	}
	return NewCalcFunction(fnName, []Value{calcList}, ",", st.currentLine()), nil
}

// Color represents a CSS color parsed from hex (#rgb, #rgba, #rrggbb, #rrggbbaa)
// or color functions (rgb(), rgba(), hsl(), hsla()) in legacy or CSS Color 4 modern syntax.
// Matches PHP's Sabberworm\CSS\Value\Color.
type Color struct {
	CSSFunction
	keys []string // preserves channel insertion order (e.g. ["r","g","b"] or ["h","s","l","a"])
}

// NewColor creates a Color from ordered channel keys and values with optional 1-based line number.
// Matches PHP's Color::__construct.
func NewColor(keys []string, values map[string]Value, lineNumber ...int) *Color {
	comps := make([]Value, 0, len(keys))
	orderedKeys := make([]string, 0, len(keys))
	for _, k := range keys {
		orderedKeys = append(orderedKeys, k)
		comps = append(comps, values[k])
	}
	name := strings.Join(orderedKeys, "")
	return &Color{
		CSSFunction: *NewCSSFunction(name, comps, ",", lineNumber...),
		keys:        orderedKeys,
	}
}

// ChannelOrder returns the ordered channel keys (e.g. ["r", "g", "b"]).
func (c *Color) ChannelOrder() []string {
	return slices.Clone(c.keys)
}

// Color returns a map of channel key to component Value.
// Matches PHP's Color::getColor.
func (c *Color) Color() map[string]Value {
	res := make(map[string]Value, len(c.keys))
	for i, k := range c.keys {
		if i < len(c.components) {
			res[k] = c.components[i]
		}
	}
	return res
}

// SetColor replaces the color channels and updates the color description/name.
// Matches PHP's Color::setColor.
func (c *Color) SetColor(keys []string, values map[string]Value) {
	c.keys = slices.Clone(keys)
	comps := make([]Value, 0, len(keys))
	for _, k := range keys {
		comps = append(comps, values[k])
	}
	c.SetName(strings.Join(c.keys, ""))
	c.SetComponents(comps)
}

// ColorDescription returns the color mode name (e.g. "rgb", "rgba", "hsl", "hsla").
// Matches PHP's Color::getColorDescription.
func (c *Color) ColorDescription() string {
	return c.Name()
}

func (c *Color) realName() string {
	return strings.Join(c.keys, "")
}

func (c *Color) allComponentsAreNumbers() bool {
	if len(c.components) == 0 {
		return false
	}
	for _, comp := range c.components {
		sz, ok := comp.(*Size)
		if !ok || sz.HasUnit() {
			return false
		}
	}
	return true
}

func (c *Color) shouldRenderAsHex(format *OutputFormat) bool {
	return format.normalized().UsesRGBHashNotation() &&
		c.realName() == "rgb" &&
		c.allComponentsAreNumbers()
}

func (c *Color) renderAsHex() string {
	vals := c.Color()
	hex := fmt.Sprintf("%02x%02x%02x",
		uint64(phpFloatToInt(vals["r"].(*Size).Size())),
		uint64(phpFloatToInt(vals["g"].(*Size).Size())),
		uint64(phpFloatToInt(vals["b"].(*Size).Size())))
	if hex[0] == hex[1] && hex[2] == hex[3] && hex[4] == hex[5] {
		return "#" + string([]byte{hex[0], hex[2], hex[4]})
	}
	return "#" + hex
}

func (c *Color) hasNoneAsComponentValue() bool {
	for _, comp := range c.components {
		if rv, ok := comp.(RawValue); ok && string(rv) == "none" {
			return true
		}
	}
	return false
}

func (c *Color) shouldRenderInModernSyntax() bool {
	if c.hasNoneAsComponentValue() {
		return true
	}
	rn := c.realName()
	if rn != "rgb" && rn != "rgba" {
		return false
	}
	hasPercentage := false
	hasNumber := false
	for i, k := range c.keys {
		if k == "a" {
			break
		}
		if i >= len(c.components) {
			return false
		}
		sz, ok := c.components[i].(*Size)
		if !ok {
			return false
		}
		if !sz.HasUnit() {
			hasNumber = true
		} else if sz.Unit() == "%" {
			hasPercentage = true
		} else {
			return false
		}
	}
	return hasPercentage && hasNumber
}

func (c *Color) renderInModernSyntax(format *OutputFormat) (string, error) {
	of := format.formatter()
	comps := slices.Clone(c.components)
	var alpha Value
	hasAlpha := false
	if len(c.keys) > 0 && c.keys[len(c.keys)-1] == "a" && len(comps) == len(c.keys) {
		alpha = comps[len(comps)-1]
		comps = comps[:len(comps)-1]
		hasAlpha = true
	}
	args, err := of.implodeValues(" ", comps)
	if err != nil {
		return "", err
	}
	if hasAlpha {
		alphaStr, err := alpha.Render(format)
		if err != nil {
			return "", err
		}
		sep := of.spaceBeforeListArgumentSeparator("/") + "/" + of.spaceAfterListArgumentSeparator("/")
		args = args + sep + alphaStr
	}
	return c.Name() + "(" + args + ")", nil
}

// Render renders the Color as hex (when enabled and applicable), CSS Color 4
// modern syntax (when using `none` or mixed %/number RGB), or legacy function syntax.
// Matches PHP's Color::render.
func (c *Color) Render(format *OutputFormat) (string, error) {
	if c.shouldRenderAsHex(format) {
		return c.renderAsHex(), nil
	}
	if c.shouldRenderInModernSyntax() {
		return c.renderInModernSyntax(format)
	}
	return c.CSSFunction.Render(format)
}

func parseColor(st *parserState) (Value, error) {
	if st.comes("#", false) {
		return parseHexColor(st)
	}
	return parseColorFunction(st)
}

func parseHexColor(st *parserState) (*Color, error) {
	if _, err := st.consumeString("#"); err != nil {
		return nil, err
	}
	hexVal, err := st.parseIdentifier(false)
	if err != nil {
		return nil, err
	}
	// PHP measures the identifier with strlen() (characters, bytes without multibyte support),
	// expands it by byte offset, then measures the result again. Each step is mirrored, so every
	// identifier yields the colour PHP computes or its "Invalid hex color value" error.
	strlen := func(text string) int {
		if st.settings.HasMultibyteSupport() {
			return phpMBStrlen(text)
		}
		return len(text)
	}
	if n := strlen(hexVal); n == 3 || n == 4 {
		expanded := make([]byte, 0, n*2)
		for i := 0; i < n; i++ {
			expanded = append(expanded, hexVal[i], hexVal[i])
		}
		hexVal = string(expanded)
	}
	n := strlen(hexVal)
	line := st.currentLine()
	var keys []string
	vals := make(map[string]Value, 4)
	switch n {
	case 8:
		keys = []string{"r", "g", "b", "a"}
		vals["r"] = NewSize(float64(phpIntvalBase16(hexVal[0:2])), "", true, line)
		vals["g"] = NewSize(float64(phpIntvalBase16(hexVal[2:4])), "", true, line)
		vals["b"] = NewSize(float64(phpIntvalBase16(hexVal[4:6])), "", true, line)
		alphaRaw := float64(phpIntvalBase16(hexVal[6:8])) / 255.0
		alpha := math.Round(alphaRaw*100) / 100
		vals["a"] = NewSize(alpha, "", true, line)
	case 6:
		keys = []string{"r", "g", "b"}
		vals["r"] = NewSize(float64(phpIntvalBase16(hexVal[0:2])), "", true, line)
		vals["g"] = NewSize(float64(phpIntvalBase16(hexVal[2:4])), "", true, line)
		vals["b"] = NewSize(float64(phpIntvalBase16(hexVal[4:6])), "", true, line)
	default:
		return nil, newUnexpectedTokenError("Invalid hex color value", lossyUTF8(hexVal), "custom", line)
	}
	if err := st.countValue(); err != nil {
		return nil, err
	}
	return NewColor(keys, vals, line), nil
}

func parseColorFunction(st *parserState) (Value, error) {
	if err := st.enterDepth(); err != nil {
		return nil, err
	}
	defer st.leaveDepth()

	colorMode, err := st.parseIdentifier(true)
	if err != nil {
		return nil, err
	}
	if _, err := st.consumeWhiteSpace(nil); err != nil {
		return nil, err
	}
	if _, err := st.consumeString("("); err != nil {
		return nil, err
	}

	var colorModeForParsing string
	var mayHaveOptionalAlpha bool
	switch colorMode {
	case "rgb":
		colorModeForParsing = "rgba"
		mayHaveOptionalAlpha = true
	case "hsl":
		colorModeForParsing = "hsla"
		mayHaveOptionalAlpha = true
	case "rgba", "hsla":
		colorModeForParsing = colorMode
		mayHaveOptionalAlpha = true
	default:
		colorModeForParsing = colorMode
		mayHaveOptionalAlpha = false
	}

	containsVar := false
	containsNone := false
	isLegacySyntax := false
	expectedCount := len(colorModeForParsing)
	keys := make([]string, 0, expectedCount)
	vals := make(map[string]Value, expectedCount)

	for i := 0; i < expectedCount; i++ {
		if _, err := st.consumeWhiteSpace(nil); err != nil {
			return nil, err
		}
		key := string(colorModeForParsing[i])
		var v Value
		if st.comes("var", false) {
			v, err = parseIdentifierOrFunction(st, false)
			if err != nil {
				return nil, err
			}
			containsVar = true
		} else if !isLegacySyntax && st.comes("none", false) {
			id, err := st.parseIdentifier(true)
			if err != nil {
				return nil, err
			}
			v = RawValue(id)
			containsNone = true
		} else {
			v, err = parseSize(st, true)
			if err != nil {
				return nil, err
			}
		}
		keys = append(keys, key)
		vals[key] = v

		if _, err := st.consumeWhiteSpace(nil); err != nil {
			return nil, err
		}

		canCloseNow := containsVar || (mayHaveOptionalAlpha && i >= expectedCount-2)
		if canCloseNow && st.comes(")", false) {
			break
		}

		if i == 0 && !containsNone {
			if st.comes(")", false) {
				return nil, newUnexpectedTokenError("Color function with no arguments", "", "custom", st.currentLine())
			}
			isLegacySyntax = st.comes(",", false)
		}

		if isLegacySyntax && i < expectedCount-1 {
			if _, err := st.consumeString(","); err != nil {
				return nil, err
			}
		}

		if !isLegacySyntax {
			if containsVar {
				if st.comes("/", false) {
					if _, err := st.consumeString("/"); err != nil {
						return nil, err
					}
				}
			} else if i+1 < len(colorModeForParsing) && colorModeForParsing[i+1] == 'a' {
				if _, err := st.consumeString("/"); err != nil {
					return nil, err
				}
			}
		}
	}

	if _, err := st.consumeString(")"); err != nil {
		return nil, err
	}
	if err := st.countValue(); err != nil {
		return nil, err
	}
	if containsVar {
		args := make([]Value, 0, len(keys))
		for _, k := range keys {
			args = append(args, vals[k])
		}
		return NewCSSFunction(colorMode, args, ",", st.currentLine()), nil
	}
	return NewColor(keys, vals, st.currentLine()), nil
}

func parseValue(st *parserState, listDelimiters []string) (Value, error) {
	// PHP keeps keywords and operators as plain strings next to the separators and compares
	// them with separators as strings, so one whose text equals a separator takes that
	// separator's place.
	type stackElem struct {
		isDelim bool
		delim   string
		val     Value
	}
	isSeparator := func(e stackElem, separator string) bool {
		if e.isDelim {
			return e.delim == separator
		}
		raw, isRaw := e.val.(RawValue)
		return isRaw && string(raw) == separator
	}
	component := func(e stackElem) Value {
		if e.isDelim {
			return RawValue(e.delim)
		}
		return e.val
	}
	var stack []stackElem
	if _, err := st.consumeWhiteSpace(nil); err != nil {
		return nil, err
	}

	for !(st.comes("}", false) || st.comes(";", false) || st.comes("!", false) || st.comes(")", false) || st.isEnd()) {
		if len(stack) > 0 {
			foundDelim := false
			for _, d := range listDelimiters {
				if st.comes(d, false) {
					consumed, err := st.consumeString(d)
					if err != nil {
						return nil, err
					}
					if _, err := st.consumeWhiteSpace(nil); err != nil {
						return nil, err
					}
					stack = append(stack, stackElem{isDelim: true, delim: consumed})
					foundDelim = true
					break
				}
			}
			if !foundDelim {
				stack = append(stack, stackElem{isDelim: true, delim: " "})
			}
		}
		pv, err := parsePrimitiveValue(st)
		if err != nil {
			return nil, err
		}
		stack = append(stack, stackElem{val: pv})
		if _, err := st.consumeWhiteSpace(nil); err != nil {
			return nil, err
		}
	}

	for _, d := range listDelimiters {
		n := len(stack)
		if n == 1 {
			return component(stack[0]), nil
		}
		var newStack []stackElem
		for offset := 0; offset < n; offset++ {
			if offset == n-1 || !isSeparator(stack[offset+1], d) {
				newStack = append(newStack, stack[offset])
				continue
			}
			length := 2
			for i := offset + 3; i < n; i += 2 {
				if !isSeparator(stack[i], d) {
					break
				}
				length++
			}
			list := NewRuleValueList(d, st.currentLine())
			for i := offset; i-offset < length*2; i += 2 {
				// For some inputs PHP reads past the end of its stack here and gets null.
				if i >= n {
					list.AddComponent(RawValue(""))
					continue
				}
				list.AddComponent(component(stack[i]))
			}
			if err := st.countValue(); err != nil {
				return nil, err
			}
			newStack = append(newStack, stackElem{val: list})
			offset += length*2 - 2
		}
		stack = newStack
	}

	if len(stack) == 0 {
		return nil, newUnexpectedTokenError(
			" "+st.peek1()+" ",
			st.peek(1, -1)+st.peek(2, 0),
			"literal",
			st.currentLine(),
		)
	}
	return component(stack[0]), nil
}

func parseIdentifierOrFunction(st *parserState, ignoreCase bool) (Value, error) {
	anc := st.anchor()
	res, err := st.parseIdentifier(ignoreCase)
	if err != nil {
		return nil, err
	}
	if st.comes("(", false) {
		anc.backtrack()
		if st.streql("url", res, true) {
			return parseURL(st)
		}
		if st.streql("calc", res, true) {
			return parseCalcFunction(st)
		}
		return parseCSSFunction(st, ignoreCase)
	}
	if err := st.countValue(); err != nil {
		return nil, err
	}
	return RawValue(res), nil
}

func parsePrimitiveValue(st *parserState) (Value, error) {
	if _, err := st.consumeWhiteSpace(nil); err != nil {
		return nil, err
	}
	var val Value
	var err error
	p0 := st.peek1()
	if isASCIIDigitString(p0) ||
		(st.comes("-.", false) && isASCIIDigitString(st.peek(1, 2))) ||
		((st.comes("-", false) || st.comes(".", false)) && isASCIIDigitString(st.peek(1, 1))) {
		val, err = parseSize(st, false)
	} else if st.comes("#", false) || st.comes("rgb", true) || st.comes("hsl", true) {
		val, err = parseColor(st)
	} else if st.comes("'", false) || st.comes(`"`, false) {
		val, err = parseCSSString(st)
	} else if st.comes("progid:", false) && st.settings.UsesLenientParsing() {
		val, err = parseMicrosoftFilter(st)
	} else if st.comes("[", false) {
		val, err = parseLineName(st)
	} else if st.comes("U+", false) {
		val, err = parseUnicodeRangeValue(st)
	} else {
		nextChar := st.peek1()
		val, err = parseIdentifierOrFunction(st, false)
		if err != nil && isUnexpectedToken(err) {
			if nextChar == "+" || nextChar == "-" || nextChar == "*" || nextChar == "/" {
				ch, cerr := st.consumeCount(1)
				if cerr != nil {
					return nil, cerr
				}
				if lerr := st.countValue(); lerr != nil {
					return nil, lerr
				}
				val = RawValue(ch)
				err = nil
			}
		}
	}
	if err != nil {
		return nil, err
	}
	if _, err := st.consumeWhiteSpace(nil); err != nil {
		return nil, err
	}
	return val, nil
}

func parseMicrosoftFilter(st *parserState) (*CSSFunction, error) {
	if err := st.enterDepth(); err != nil {
		return nil, err
	}
	defer st.leaveDepth()

	fn, err := st.consumeUntil([]string{"("}, false, false, true, nil)
	if err != nil {
		return nil, err
	}
	args, err := parseValue(st, []string{",", "="})
	if err != nil {
		return nil, err
	}
	if err := st.countValue(); err != nil {
		return nil, err
	}
	if rvl, ok := args.(*RuleValueList); ok {
		return NewCSSFunction(fn, rvl.Components(), rvl.Separator(), st.currentLine()), nil
	}
	return NewCSSFunction(fn, []Value{args}, ",", st.currentLine()), nil
}

func isUnicodeRangeChar(ch string) bool {
	if len(ch) != 1 {
		return false
	}
	c := ch[0]
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F') || c == '?' || c == '-'
}

func parseUnicodeRangeValue(st *parserState) (RawValue, error) {
	maxLen := 6
	var b strings.Builder
	if _, err := st.consumeString("U+"); err != nil {
		return "", err
	}
	for {
		if st.comes("-", false) {
			maxLen = 13
		}
		ch, err := st.consumeCount(1)
		if err != nil {
			return "", err
		}
		b.WriteString(ch)
		if b.Len() >= maxLen {
			break
		}
		if !isUnicodeRangeChar(st.peek1()) {
			break
		}
	}
	if err := st.countValue(); err != nil {
		return "", err
	}
	return RawValue("U+" + b.String()), nil
}
