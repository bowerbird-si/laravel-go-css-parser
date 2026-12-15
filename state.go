// Provenance: ported from sabberworm/php-css-parser v9.5.0 (MIT).

package cssparser

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

type parserState struct {
	settings    *Settings
	text        string
	charOffsets []int // byte offsets of each character, len = charCount + 1
	pos         int
	charset     string
	lineNumber  int
	depth       int
	valueCount  int
}

type parserAnchor struct {
	pos   int
	state *parserState
}

func (a parserAnchor) backtrack() {
	a.state.pos = a.pos
}

func newParserState(text string, settings *Settings, lineNumber int) (*parserState, error) {
	if settings == nil {
		settings = NewSettings()
	}
	if maxBytes := settings.MaxInputBytes(); maxBytes > 0 && len(text) > maxBytes {
		return nil, &LimitError{Resource: "input_bytes", Limit: maxBytes}
	}
	if lineNumber < 1 {
		lineNumber = 1
	}
	st := &parserState{
		settings:   settings,
		text:       text,
		lineNumber: lineNumber,
	}
	if err := st.setCharset(settings.DefaultCharset()); err != nil {
		return nil, err
	}
	return st, nil
}

func (s *parserState) setCharset(charset string) error {
	s.charset = charset
	offsets, err := splitCharOffsets(s.text, charset, s.settings.HasMultibyteSupport())
	if err != nil {
		return err
	}
	s.charOffsets = offsets
	return nil
}

func splitCharOffsets(text, charset string, multibyte bool) ([]int, error) {
	if !multibyte {
		offsets := make([]int, len(text)+1)
		for i := range offsets {
			offsets[i] = i
		}
		return offsets, nil
	}
	norm := normalizeCharset(charset)
	switch norm {
	case "utf-8":
		if !utf8.ValidString(text) {
			return nil, ErrInvalidUTF8
		}
		offsets := make([]int, 0, len(text)+1)
		for i := range text {
			offsets = append(offsets, i)
		}
		offsets = append(offsets, len(text))
		return offsets, nil
	case "utf-16be", "utf-16le":
		offsets := make([]int, 0, len(text)/2+1)
		i := 0
		for i < len(text) {
			offsets = append(offsets, i)
			if i+1 >= len(text) {
				break
			}
			var u uint16
			if norm == "utf-16be" {
				u = uint16(text[i])<<8 | uint16(text[i+1])
			} else {
				u = uint16(text[i+1])<<8 | uint16(text[i])
			}
			if u >= 0xD800 && u <= 0xDBFF && i+3 < len(text) {
				i += 4
			} else {
				i += 2
			}
		}
		offsets = append(offsets, len(text))
		return offsets, nil
	default:
		// Single-byte encodings (iso-8859-1, iso-8859-15, windows-1252, us-ascii, etc.)
		offsets := make([]int, len(text)+1)
		for i := range offsets {
			offsets[i] = i
		}
		return offsets, nil
	}
}

func (s *parserState) charCount() int {
	return len(s.charOffsets) - 1
}

func (s *parserState) isEnd() bool {
	return s.pos >= s.charCount()
}

func (s *parserState) currentLine() int {
	return s.lineNumber
}

func (s *parserState) currentColumn() int {
	return s.pos
}

func (s *parserState) anchor() parserAnchor {
	return parserAnchor{pos: s.pos, state: s}
}

func (s *parserState) enterDepth() error {
	s.depth++
	if maxDepth := s.settings.MaxNestingDepth(); maxDepth > 0 && s.depth > maxDepth {
		return &LimitError{Resource: "nesting_depth", Limit: maxDepth}
	}
	return nil
}

func (s *parserState) leaveDepth() {
	if s.depth > 0 {
		s.depth--
	}
}

func (s *parserState) countValue() error {
	s.valueCount++
	if maxVals := s.settings.MaxValues(); maxVals > 0 && s.valueCount > maxVals {
		return &LimitError{Resource: "values", Limit: maxVals}
	}
	return nil
}

func (s *parserState) substr(offset, length int) string {
	n := s.charCount()
	if offset < 0 || offset >= n {
		return ""
	}
	if length < 0 {
		length = n - offset + length
	}
	if length <= 0 {
		return ""
	}
	end := offset + length
	if end > n {
		end = n
	}
	return s.text[s.charOffsets[offset]:s.charOffsets[end]]
}

func (s *parserState) peek(length int, offset int) string {
	pos := s.pos + offset
	if pos < 0 || pos >= s.charCount() {
		return ""
	}
	return s.substr(pos, length)
}

func (s *parserState) peek1() string {
	return s.peek(1, 0)
}

func (s *parserState) comes(str string, caseInsensitive bool) bool {
	if str == "" {
		return false
	}
	// Matches PHP ParserState::comes which peeks \strlen($string) characters.
	p := s.peek(len(str), 0)
	return p != "" && s.streql(p, str, caseInsensitive)
}

func (s *parserState) streql(a, b string, caseInsensitive bool) bool {
	if !caseInsensitive {
		return a == b
	}
	return s.strtolower(a) == s.strtolower(b)
}

func (s *parserState) strtolower(str string) string {
	if s.settings.HasMultibyteSupport() && normalizeCharset(s.charset) == "utf-8" {
		return strings.ToLower(str)
	}
	return asciiToLower(str)
}

func asciiToLower(str string) string {
	var b strings.Builder
	for i := 0; i < len(str); i++ {
		c := str[i]
		if c >= 'A' && c <= 'Z' {
			if b.Len() == 0 {
				b.Grow(len(str))
				b.WriteString(str[:i])
			}
			b.WriteByte(c + ('a' - 'A'))
		} else if b.Len() > 0 {
			b.WriteByte(c)
		}
	}
	if b.Len() == 0 {
		return str
	}
	return b.String()
}

func (s *parserState) strlen(str string) int {
	if s.settings.HasMultibyteSupport() && normalizeCharset(s.charset) == "utf-8" {
		return utf8.RuneCountInString(str)
	}
	return len(str)
}

func (s *parserState) consumeString(value string) (string, error) {
	length := s.strlen(value)
	if !s.streql(s.substr(s.pos, length), value, true) {
		peekLen := length
		if peekLen < 5 {
			peekLen = 5
		}
		return "", newUnexpectedTokenError(value, s.peek(peekLen, 0), "literal", s.lineNumber)
	}
	s.lineNumber += strings.Count(value, "\n")
	s.pos += length
	return value, nil
}

func (s *parserState) consumeCount(count int) (string, error) {
	if s.pos+count > s.charCount() {
		return "", newUnexpectedEOFError(strconv.Itoa(count), s.peek(5, 0), "count", s.lineNumber)
	}
	res := s.substr(s.pos, count)
	s.lineNumber += strings.Count(res, "\n")
	s.pos += count
	return res, nil
}

func (s *parserState) consumeIfComes(nextContent string) bool {
	length := s.strlen(nextContent)
	if !s.streql(s.substr(s.pos, length), nextContent, true) {
		return false
	}
	s.lineNumber += strings.Count(nextContent, "\n")
	s.pos += length
	return true
}

func (s *parserState) backtrack(count int) {
	s.pos -= count
	if s.pos < 0 {
		s.pos = 0
	}
}

func (s *parserState) isWhitespaceChar(ch string) bool {
	if ch == "" {
		return false
	}
	if s.settings.HasMultibyteSupport() && normalizeCharset(s.charset) == "utf-8" {
		r, _ := utf8.DecodeRuneInString(ch)
		return unicode.IsSpace(r)
	}
	c := ch[0]
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' || c == '\v'
}

func isHexDigit(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
}

func (s *parserState) parseCharacter(isForIdentifier bool) (string, bool, error) {
	if s.peek1() == `\` {
		if _, err := s.consumeString(`\`); err != nil {
			return "", false, err
		}
		if s.comes("\n", false) || s.comes("\r", false) {
			return "", true, nil
		}
		p := s.peek1()
		if len(p) == 1 && isHexDigit(p[0]) {
			// Consume 1..6 hex digits
			var hexBuf [6]byte
			nHex := 0
			for nHex < 6 {
				pk := s.peek(1, nHex)
				if len(pk) == 1 && isHexDigit(pk[0]) {
					hexBuf[nHex] = pk[0]
					nHex++
				} else {
					break
				}
			}
			hexStr, err := s.consumeCount(nHex)
			if err != nil {
				return "", false, err
			}
			if nHex < 6 && s.isWhitespaceChar(s.peek1()) {
				if s.comes("\r\n", false) {
					if _, err := s.consumeCount(2); err != nil {
						return "", false, err
					}
				} else {
					if _, err := s.consumeCount(1); err != nil {
						return "", false, err
					}
				}
			}
			cp, err := strconv.ParseUint(hexStr, 16, 32)
			if err != nil {
				return "", false, ErrCharset
			}
			conv, err := encodeCodePointToCharset(uint32(cp), s.charset)
			if err != nil {
				return "", false, err
			}
			return conv, true, nil
		}
		ch, err := s.consumeCount(1)
		if err != nil {
			return "", false, err
		}
		return ch, true, nil
	}

	if isForIdentifier {
		p := s.peek1()
		if p == "" {
			return "", false, nil
		}
		b := p[0]
		if (b >= 'a' && b <= 'z') ||
			(b >= 'A' && b <= 'Z') ||
			(b >= '0' && b <= '9') ||
			b == '-' || b == '_' || b > 0xa1 {
			ch, err := s.consumeCount(1)
			if err != nil {
				return "", false, err
			}
			return ch, true, nil
		}
		return "", false, nil
	}

	ch, err := s.consumeCount(1)
	if err != nil {
		return "", false, err
	}
	return ch, true, nil
}

func isUnescapedIdentifierChar(ch string) bool {
	if ch == "" {
		return false
	}
	r, _ := utf8.DecodeRuneInString(ch)
	return (r >= 'a' && r <= 'z') ||
		(r >= 'A' && r <= 'Z') ||
		(r >= '0' && r <= '9') ||
		r == '_' || r == '-' ||
		(r >= 0x00A0 && r <= 0xFFFF)
}

func (s *parserState) parseIdentifier(ignoreCase bool) (string, error) {
	if s.isEnd() {
		return "", newUnexpectedEOFError("", "", "identifier", s.lineNumber)
	}
	first, ok, err := s.parseCharacter(true)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", newUnexpectedTokenError("", s.peek(5, 0), "identifier", s.lineNumber)
	}
	var b strings.Builder
	b.WriteString(first)
	for !s.isEnd() {
		ch, ok, err := s.parseCharacter(true)
		if err != nil {
			return "", err
		}
		if !ok {
			break
		}
		if ch != "" && isUnescapedIdentifierChar(ch) {
			b.WriteString(ch)
		} else {
			b.WriteByte('\\')
			b.WriteString(ch)
		}
	}
	res := b.String()
	if ignoreCase {
		res = s.strtolower(res)
	}
	return res, nil
}

func (s *parserState) consumeComment() (*Comment, error) {
	lineNumber := s.lineNumber
	if !s.comes("/*", false) {
		return nil, nil
	}
	if _, err := s.consumeCount(1); err != nil { // consume '/'
		return nil, err
	}
	var b strings.Builder
	for {
		ch, err := s.consumeCount(1)
		if err != nil {
			return nil, err
		}
		b.WriteString(ch)
		if s.comes("*/", false) {
			if _, err := s.consumeCount(2); err != nil {
				return nil, err
			}
			break
		}
	}
	if err := s.countValue(); err != nil {
		return nil, err
	}
	raw := b.String()
	// Skip the leading '*' included in the comment.
	text := ""
	if len(raw) > 1 {
		text = raw[1:]
	}
	return NewComment(text, lineNumber), nil
}

func (s *parserState) consumeComments() ([]*Comment, error) {
	var comments []*Comment
	for {
		c, err := s.consumeComment()
		if err != nil {
			return comments, err
		}
		if c == nil {
			return comments, nil
		}
		comments = append(comments, c)
	}
}

func (s *parserState) consumeWhiteSpace(comments *[]*Comment) (string, error) {
	var consumed strings.Builder
	for {
		for s.isWhitespaceChar(s.peek1()) {
			ch, err := s.consumeCount(1)
			if err != nil {
				return "", err
			}
			consumed.WriteString(ch)
		}
		var cm *Comment
		var err error
		if s.settings.UsesLenientParsing() {
			cm, err = s.consumeComment()
			if err != nil {
				if isUnexpectedEOF(err) {
					s.pos = s.charCount()
					break
				}
				return "", err
			}
		} else {
			cm, err = s.consumeComment()
			if err != nil {
				return "", err
			}
		}
		if cm == nil {
			break
		}
		if comments != nil {
			*comments = append(*comments, cm)
		}
	}
	return consumed.String(), nil
}

// consumeUntil consumes characters until one of stopChars is seen (or EOF if allowEOF is true).
// Matches PHP's ParserState::consumeUntil.
func (s *parserState) consumeUntil(stopChars []string, allowEOF bool, includeEnd bool, consumeEnd bool, comments *[]*Comment) (string, error) {
	var consumed strings.Builder
	startPos := s.pos
	startLine := s.lineNumber

	cms, err := s.consumeComments()
	if err != nil {
		return "", err
	}
	if comments != nil && len(cms) > 0 {
		*comments = append(*comments, cms...)
	}

	for !s.isEnd() {
		ch, err := s.consumeCount(1)
		if err != nil {
			return "", err
		}
		matched := false
		for _, stop := range stopChars {
			if ch == stop {
				matched = true
				break
			}
		}
		if matched {
			if includeEnd {
				consumed.WriteString(ch)
			} else if !consumeEnd {
				s.pos -= s.strlen(ch)
				s.lineNumber -= strings.Count(ch, "\n")
			}
			return consumed.String(), nil
		}
		consumed.WriteString(ch)
		cms, err = s.consumeComments()
		if err != nil {
			return "", err
		}
		if comments != nil && len(cms) > 0 {
			*comments = append(*comments, cms...)
		}
	}

	if allowEOF {
		return consumed.String(), nil
	}

	s.pos = startPos
	s.lineNumber = startLine
	expected := `One of ("` + strings.Join(stopChars, `","`) + `")`
	return "", newUnexpectedEOFError(expected, s.peek(5, 0), "search", s.lineNumber)
}

func isUnexpectedToken(err error) bool {
	if se, ok := err.(*SourceError); ok {
		return se.Kind == ErrUnexpectedToken || se.Kind == ErrUnexpectedEOF
	}
	return false
}

func isUnexpectedEOF(err error) bool {
	if se, ok := err.(*SourceError); ok {
		return se.Kind == ErrUnexpectedEOF
	}
	return false
}
