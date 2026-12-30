// Provenance: ported from sabberworm/php-css-parser v9.5.0 (MIT).

package cssparser

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// pcreSpace is what `\s` matches in PHP's regular expressions for specificity, which do not
// run in UTF-8 mode: ASCII whitespace, the vertical tab included. Go's `\s` leaves that one out.
const pcreSpace = `\t\n\x0B\f\r `

var (
	nonIDAttributesAndPseudoClassesRx = regexp.MustCompile(`(\.[\w]+)|\[(\w+)|(:(link|visited|active|hover|focus|lang|target|enabled|disabled|checked|indeterminate|root|nth-child|nth-last-child|nth-of-type|nth-last-of-type|first-child|last-child|first-of-type|last-of-type|only-child|only-of-type|empty|contains))`)
	// The element class is PHP's `[\s\+>\~]+` with `\s` spelled out.
	elementsAndPseudoElementsRx = regexp.MustCompile(`((^|[` + pcreSpace + `+>~]+)[\w]+|:{1,2}(after|before|first-letter|first-line|selection))`)
)

// CalculateSpecificity computes the numeric CSS specificity of a selector string
// (IDs*100 + classes/attributes/pseudo-classes*10 + elements/pseudo-elements).
// Matches PHP's Sabberworm\CSS\Property\Selector\SpecificityCalculator::calculate.
func CalculateSpecificity(selector string) int {
	// PHP uses /i without /u. Fold only ASCII so ſ and K stay outside
	// both the keyword alternatives and the ASCII word class.
	selector = strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' {
			return r + ('a' - 'A')
		}
		return r
	}, selector)
	b := strings.Count(selector, "#")
	c := len(nonIDAttributesAndPseudoClassesRx.FindAllStringIndex(selector, -1))
	d := len(elementsAndPseudoElementsRx.FindAllStringIndex(selector, -1))
	return (b * 100) + (c * 10) + d
}

// SelectorComponent is a part of a parsed Selector: either a *CompoundSelector
// or a *Combinator. Matches PHP's Sabberworm\CSS\Property\Selector\Component.
type SelectorComponent interface {
	Renderable
	// Value returns the component string.
	Value() string
	// Specificity returns the specificity contribution of this component.
	Specificity() int
	selectorComponent()
}

// Combinator represents a CSS selector combinator (" ", ">", "+", or "~").
// Matches PHP's Sabberworm\CSS\Property\Selector\Combinator.
type Combinator struct {
	value string
}

// NewCombinator constructs a Combinator after validating value is one of " ", ">", "+", or "~".
// Matches PHP's Combinator::__construct.
func NewCombinator(value string) (*Combinator, error) {
	c := &Combinator{}
	if err := c.SetValue(value); err != nil {
		return nil, err
	}
	return c, nil
}

func (*Combinator) selectorComponent() {}

// Value returns the combinator symbol (" ", ">", "+", or "~").
// Matches PHP's Combinator::getValue.
func (c *Combinator) Value() string {
	return c.value
}

// SetValue updates the combinator symbol. Returns ErrInvalidValue if invalid.
// Matches PHP's Combinator::setValue.
func (c *Combinator) SetValue(value string) error {
	switch value {
	case " ", ">", "+", "~":
		c.value = value
		return nil
	default:
		return fmt.Errorf("%w: `%s` is not a valid selector combinator", ErrInvalidValue, value)
	}
}

// Specificity returns 0 because combinators contribute no specificity.
// Matches PHP's Combinator::getSpecificity.
func (*Combinator) Specificity() int {
	return 0
}

// Render formats the combinator using outputFormat's SpaceAroundSelectorCombinator.
// Matches PHP's Combinator::render.
func (c *Combinator) Render(format *OutputFormat) (string, error) {
	spacing := format.normalized().SpaceAroundSelectorCombinator()
	if c.value == " " {
		if spacing != "" {
			return spacing, nil
		}
		return " ", nil
	}
	return spacing + c.value + spacing, nil
}

func parseCombinator(st *parserState, comments *[]*Comment) (*Combinator, error) {
	ws, err := st.consumeWhiteSpace(comments)
	if err != nil {
		return nil, err
	}
	next := st.peek1()
	var val string
	if next == ">" || next == "+" || next == "~" {
		val = next
		if _, err := st.consumeCount(1); err != nil {
			return nil, err
		}
		if _, err := st.consumeWhiteSpace(comments); err != nil {
			return nil, err
		}
	} else if ws != "" {
		val = " "
	} else {
		return nil, newUnexpectedTokenError("combinator", next, "literal", st.currentLine())
	}
	if err := st.countValue(); err != nil {
		return nil, err
	}
	return &Combinator{value: val}, nil
}

// CompoundSelector represents a single compound CSS selector between combinators.
// Matches PHP's Sabberworm\CSS\Property\Selector\CompoundSelector.
type CompoundSelector struct {
	value string
}

// NewCompoundSelector creates a CompoundSelector after validating value.
// Matches PHP's CompoundSelector::__construct.
func NewCompoundSelector(value string) (*CompoundSelector, error) {
	cs := &CompoundSelector{}
	if err := cs.SetValue(value); err != nil {
		return nil, err
	}
	return cs, nil
}

func (*CompoundSelector) selectorComponent() {}

// Value returns the compound selector text.
// Matches PHP's CompoundSelector::getValue.
func (cs *CompoundSelector) Value() string {
	return cs.value
}

// SetValue updates the compound selector text after validating it.
// Matches PHP's CompoundSelector::setValue.
func (cs *CompoundSelector) SetValue(value string) error {
	ok, err := isValidCompoundSelector(value)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: `%s` is not a valid compound selector", ErrInvalidValue, value)
	}
	cs.value = value
	return nil
}

// Specificity calculates the specificity of this compound selector.
// Matches PHP's CompoundSelector::getSpecificity.
func (cs *CompoundSelector) Specificity() int {
	return CalculateSpecificity(cs.value)
}

// Render returns the compound selector text unchanged.
// Matches PHP's CompoundSelector::render.
func (cs *CompoundSelector) Render(_ *OutputFormat) (string, error) {
	return cs.value, nil
}

var compoundSelectorStopChars = []string{
	"{", "}", "'", `"`, "(", ")", "[", "]", ",",
	" ", "\t", "\n", "\r", ">", "+", "~",
}

func parseCompoundSelector(st *parserState, comments *[]*Comment) (*CompoundSelector, error) {
	var parts []string
	var stringWrapper byte
	functionNestingLevel := 0
	isWithinAttribute := false
	defer func() {
		for functionNestingLevel > 0 {
			st.leaveDepth()
			functionNestingLevel--
		}
	}()

	var nextChar string
	for {
		chunk, err := st.consumeUntil(compoundSelectorStopChars, true, false, false, comments)
		if err != nil {
			return nil, err
		}
		parts = append(parts, chunk)
		nextChar = st.peek1()
		stop := false
		switch nextChar {
		case "":
			stop = true
		case "'", `"`:
			lastPart := parts[len(parts)-1]
			bsCount := 0
			for i := len(lastPart) - 1; i >= 0 && lastPart[i] == '\\'; i-- {
				bsCount++
			}
			quoteIsEscaped := (bsCount % 2) == 1
			if !quoteIsEscaped {
				if stringWrapper == 0 {
					stringWrapper = nextChar[0]
				} else if stringWrapper == nextChar[0] {
					stringWrapper = 0
				}
			}
		case "(":
			if stringWrapper == 0 {
				if err := st.enterDepth(); err != nil {
					return nil, err
				}
				functionNestingLevel++
			}
		case ")":
			if stringWrapper == 0 {
				if functionNestingLevel <= 0 {
					return nil, newUnexpectedTokenError("anything but", ")", "literal", st.currentLine())
				}
				functionNestingLevel--
				st.leaveDepth()
			}
		case "[":
			if stringWrapper == 0 {
				if isWithinAttribute {
					return nil, newUnexpectedTokenError("anything but", "[", "literal", st.currentLine())
				}
				isWithinAttribute = true
			}
		case "]":
			if stringWrapper == 0 {
				if !isWithinAttribute {
					return nil, newUnexpectedTokenError("anything but", "]", "literal", st.currentLine())
				}
				isWithinAttribute = false
			}
		case "{", "}":
			if stringWrapper == 0 {
				stop = true
			}
		case ",", " ", "\t", "\n", "\r", ">", "+", "~":
			if stringWrapper == 0 && functionNestingLevel == 0 && !isWithinAttribute {
				stop = true
			}
		}
		if stop {
			break
		}
		ch, err := st.consumeCount(1)
		if err != nil {
			return nil, err
		}
		parts = append(parts, ch)
	}

	if functionNestingLevel != 0 {
		return nil, newUnexpectedTokenError(")", nextChar, "literal", st.currentLine())
	}
	if stringWrapper != 0 {
		return nil, newUnexpectedTokenError(string(stringWrapper), nextChar, "literal", st.currentLine())
	}

	val := strings.Join(parts, "")
	if val == "" {
		return nil, newUnexpectedTokenError("selector", nextChar, "literal", st.currentLine())
	}
	ok, err := isValidCompoundSelector(val)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, newUnexpectedTokenError("Selector component is not valid:", "`"+val+"`", "custom", st.currentLine())
	}
	if err := st.countValue(); err != nil {
		return nil, err
	}
	return &CompoundSelector{value: val}, nil
}

// Selector represents a single CSS selector (or keyframe selector when IsKeyframe is true).
// Matches PHP's Sabberworm\CSS\Property\Selector and KeyframeSelector.
type Selector struct {
	components []SelectorComponent
	keyframe   bool
}

// NewSelector parses and validates a single CSS selector string.
// Matches PHP's Selector::__construct(string).
func NewSelector(selector string) (*Selector, error) {
	sel := &Selector{}
	if err := sel.SetSelector(selector); err != nil {
		return nil, err
	}
	return sel, nil
}

// NewKeyframeSelector parses and validates a single keyframe selector string (such as "from", "to", or "50%").
// Matches PHP's KeyframeSelector::__construct(string).
func NewKeyframeSelector(selector string) (*Selector, error) {
	sel := &Selector{keyframe: true}
	if err := sel.SetSelector(selector); err != nil {
		return nil, err
	}
	return sel, nil
}

// NewSelectorFromComponents creates a Selector from an explicit slice of components.
// Matches PHP's Selector::__construct(array).
func NewSelectorFromComponents(components []SelectorComponent) (*Selector, error) {
	if len(components) == 0 {
		return nil, fmt.Errorf("%w: selector requires at least one component", ErrInvalidValue)
	}
	return &Selector{components: slices.Clone(components)}, nil
}

// NewKeyframeSelectorFromComponents creates a keyframe Selector from an explicit slice of components.
// Matches PHP's KeyframeSelector::__construct(array).
func NewKeyframeSelectorFromComponents(components []SelectorComponent) (*Selector, error) {
	if len(components) == 0 {
		return nil, fmt.Errorf("%w: keyframe selector requires at least one component", ErrInvalidValue)
	}
	return &Selector{components: slices.Clone(components), keyframe: true}, nil
}

// IsKeyframe reports whether this selector is a KeyframeSelector.
func (s *Selector) IsKeyframe() bool {
	return s.keyframe
}

// Components returns the alternating CompoundSelector and Combinator components.
// Matches PHP's Selector::getComponents.
func (s *Selector) Components() []SelectorComponent {
	return slices.Clone(s.components)
}

// SetComponents replaces the selector's components.
// Matches PHP's Selector::setComponents.
func (s *Selector) SetComponents(components []SelectorComponent) *Selector {
	s.components = slices.Clone(components)
	return s
}

// Selector renders the selector using the default OutputFormat.
// Matches PHP's Selector::getSelector.
func (s *Selector) Selector() string {
	out, _ := s.Render(NewOutputFormat())
	return out
}

// SetSelector parses and replaces the selector from a string.
// Matches PHP's Selector::setSelector.
func (s *Selector) SetSelector(selector string) error {
	st, err := newParserState(selector, NewSettings(), 1)
	if err != nil {
		return err
	}
	components, err := parseSelectorComponents(st, nil)
	if err != nil {
		return err
	}
	if !st.isEnd() {
		return newUnexpectedTokenError("EOF", st.peek(5, 0), "literal", 0)
	}
	s.components = components
	return nil
}

// Specificity returns the sum of specificities of all selector components.
// Matches PHP's Selector::getSpecificity.
func (s *Selector) Specificity() int {
	total := 0
	for _, c := range s.components {
		total += c.Specificity()
	}
	return total
}

// Render renders all components concatenated using format.
// Matches PHP's Selector::render.
func (s *Selector) Render(format *OutputFormat) (string, error) {
	var b strings.Builder
	for _, c := range s.components {
		out, err := c.Render(format)
		if err != nil {
			return "", err
		}
		b.WriteString(out)
	}
	return b.String(), nil
}

func parseSelectorComponents(st *parserState, comments *[]*Comment) ([]SelectorComponent, error) {
	if _, err := st.consumeWhiteSpace(comments); err != nil {
		return nil, err
	}
	var parts []SelectorComponent
	for {
		comp, err := parseCompoundSelector(st, comments)
		if err != nil {
			if isUnexpectedToken(err) && len(parts) > 0 && parts[len(parts)-1].Value() == " " {
				parts = parts[:len(parts)-1]
				break
			}
			return nil, err
		}
		parts = append(parts, comp)

		comb, err := parseCombinator(st, comments)
		if err != nil {
			if isUnexpectedToken(err) {
				break
			}
			return nil, err
		}
		parts = append(parts, comb)
	}
	return parts, nil
}

func parseSelector(st *parserState, isKeyframe bool, comments *[]*Comment) (*Selector, error) {
	parts, err := parseSelectorComponents(st, comments)
	if err != nil {
		return nil, err
	}
	pk := st.peek1()
	if pk != "{" && pk != "}" && pk != "," && pk != "" {
		return nil, newUnexpectedTokenError("`,`, `{`, `}` or EOF", st.peek(5, 0), "literal", st.currentLine())
	}
	if err := st.countValue(); err != nil {
		return nil, err
	}
	return &Selector{components: parts, keyframe: isKeyframe}, nil
}

// IsValidSelector validates a selector string against PHP's Selector::SELECTOR_VALIDATION_RX
// using a linear-time scanner. Matches PHP's Selector::isValid.
func IsValidSelector(selector string) (bool, error) {
	if !utf8.ValidString(selector) {
		return false, ErrInvalidUTF8
	}
	if isAllWhitespace(selector) {
		return false, nil
	}
	return scanSelectorRunes(selector, true), nil
}

// IsValidKeyframeSelector validates a keyframe selector string against PHP's
// KeyframeSelector::SELECTOR_VALIDATION_RX using a linear-time scanner.
// Matches PHP's KeyframeSelector::isValid.
func IsValidKeyframeSelector(selector string) (bool, error) {
	if !utf8.ValidString(selector) {
		return false, ErrInvalidUTF8
	}
	if isKeyframePercent(selector, true) {
		return true, nil
	}
	return scanSelectorRunes(selector, false), nil
}

func isValidCompoundSelector(value string) (bool, error) {
	if !utf8.ValidString(value) {
		return false, ErrInvalidUTF8
	}
	if value == "" {
		return false, nil
	}
	firstRune, _ := utf8.DecodeRuneInString(value)
	lastRune, _ := utf8.DecodeLastRuneInString(value)
	if isPCRESpace(firstRune) || isPCRESpace(lastRune) {
		return false, nil
	}
	if isKeyframePercent(value, false) {
		return true, nil
	}
	return scanSelectorRunes(value, true), nil
}

func isAllWhitespace(s string) bool {
	for _, r := range s {
		if !isPCRESpace(r) {
			return false
		}
	}
	return true
}

func isKeyframePercent(s string, allowSurroundingSpace bool) bool {
	if allowSurroundingSpace {
		s = strings.TrimFunc(s, isPCRESpace)
	}
	if len(s) < 2 || s[len(s)-1] != '%' {
		return false
	}
	for i := 0; i < len(s)-1; i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func isValidSelectorUnescapedRune(r rune, allowComma bool) bool {
	if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
		return true
	}
	if r >= 0x00A0 && r <= 0xFFFF {
		return true
	}
	if isPCRESpace(r) {
		return true
	}
	switch r {
	case '_', '^', '$', '|', '*', '=', '~', '[', ']', '(', ')', '-', '.', ':', '#', '+', '>':
		return true
	case ',':
		return allowComma
	default:
		return false
	}
}

func scanSelectorRunes(s string, allowComma bool) bool {
	i := 0
	for i < len(s) {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == '\\' {
			i += size
			if i >= len(s) {
				return false
			}
			esc, escSize := utf8.DecodeRuneInString(s[i:])
			if esc == '\n' {
				return false
			}
			i += escSize
			continue
		}
		if r == '\'' || r == '"' {
			quote := r
			i += size
			for i < len(s) {
				qr, qsize := utf8.DecodeRuneInString(s[i:])
				if qr == quote {
					i += qsize
					break
				}
				if qr == '\\' {
					i += qsize
					if i >= len(s) {
						return false
					}
					esc, escSize := utf8.DecodeRuneInString(s[i:])
					if esc == '\n' {
						return false
					}
					i += escSize
					continue
				}
				if qr == '\n' {
					if i+qsize < len(s) {
						return false
					}
					break
				}
				i += qsize
			}
			continue
		}
		if isValidSelectorUnescapedRune(r, allowComma) {
			i += size
			continue
		}
		return false
	}
	return true
}
