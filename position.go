// Provenance: ported from sabberworm/php-css-parser v9.5.0 (MIT).

package cssparser

// Positionable is implemented by AST nodes and errors that track their source
// line and optional column number. Matches PHP's Sabberworm\CSS\Position\Positionable.
type Positionable interface {
	// LineNumber returns the 1-based line number, or 0 when unset.
	LineNumber() int
	// HasLineNumber reports whether a source line number is set.
	HasLineNumber() bool
	// ColumnNumber returns the 0-based column offset, or -1 when unset.
	ColumnNumber() int
	// HasColumnNumber reports whether a source column number is set.
	HasColumnNumber() bool
	// SetPosition updates line (1-based; <= 0 clears) and column (0-based; < 0 clears).
	SetPosition(line, column int)
}

type position struct {
	hasLine bool
	line    int
	hasCol  bool
	col     int
}

func makePosition(line, col int) position {
	var p position
	p.SetPosition(line, col)
	return p
}

// LineNumber returns the 1-based line number, or 0 when unset.
// Matches PHP's Position::getLineNumber.
func (p *position) LineNumber() int {
	if p == nil || !p.hasLine {
		return 0
	}
	return p.line
}

// HasLineNumber reports whether a line number has been recorded.
func (p *position) HasLineNumber() bool {
	return p != nil && p.hasLine
}

// ColumnNumber returns the 0-based column number, or -1 when unset.
// Matches PHP's Position::getColumnNumber.
func (p *position) ColumnNumber() int {
	if p == nil || !p.hasCol {
		return -1
	}
	return p.col
}

// HasColumnNumber reports whether a column number has been recorded.
func (p *position) HasColumnNumber() bool {
	return p != nil && p.hasCol
}

// SetPosition records the 1-based line number (<= 0 clears) and 0-based column
// number (< 0 clears). Matches PHP's Position::setPosition.
func (p *position) SetPosition(line, column int) {
	if line > 0 {
		p.hasLine = true
		p.line = line
	} else {
		p.hasLine = false
		p.line = 0
	}
	if column >= 0 {
		p.hasCol = true
		p.col = column
	} else {
		p.hasCol = false
		p.col = 0
	}
}

// SetLineNumber sets the 1-based line number and clears the column number.
func (p *position) SetLineNumber(line int) {
	p.SetPosition(line, -1)
}
