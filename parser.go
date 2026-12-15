// Provenance: ported from sabberworm/php-css-parser v9.5.0 (MIT).

package cssparser

// Parser parses CSS text into a mutable *Document AST.
// Matches PHP's Sabberworm\CSS\Parser.
type Parser struct {
	text       string
	settings   *Settings
	lineNumber int
}

// NewParser creates a CSS Parser for text with optional settings (defaults to
// NewSettings() when nil) and optional starting 1-based line number (defaults to 1).
// Matches PHP's Parser::__construct.
func NewParser(text string, settings *Settings, lineNumber ...int) *Parser {
	if settings == nil {
		settings = NewSettings()
	} else {
		settings = settings.Clone()
	}
	line := 1
	if len(lineNumber) > 0 && lineNumber[0] > 0 {
		line = lineNumber[0]
	}
	return &Parser{
		text:       text,
		settings:   settings,
		lineNumber: line,
	}
}

// Parse parses the stylesheet into a *Document AST.
// Matches PHP's Parser::parse.
func (p *Parser) Parse() (*Document, error) {
	st, err := newParserState(p.text, p.settings, p.lineNumber)
	if err != nil {
		return nil, err
	}
	doc := NewDocument(st.currentLine())
	if err := parseList(st, doc); err != nil {
		return nil, err
	}
	return doc, nil
}

// Parse is a convenience function that constructs a Parser with optional
// Settings and parses text into a *Document.
func Parse(text string, settings ...*Settings) (*Document, error) {
	var s *Settings
	if len(settings) > 0 {
		s = settings[0]
	}
	return NewParser(text, s).Parse()
}
