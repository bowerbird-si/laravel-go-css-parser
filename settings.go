// Provenance: ported from sabberworm/php-css-parser v9.5.0 (MIT).

package cssparser

import (
	"fmt"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

const (
	// DefaultMaxInputBytes is the default upper bound on CSS input size (10 MiB).
	DefaultMaxInputBytes = 10 * 1024 * 1024

	// DefaultMaxNestingDepth is the default maximum nesting depth for at-rule
	// blocks, calc() parentheses, nested functions, and selector parentheses.
	DefaultMaxNestingDepth = 64

	// DefaultMaxValues is the default maximum total count of parsed AST elements
	// (list items, declarations, selectors, values, and comments) in a document.
	DefaultMaxValues = 200_000
)

// Settings configures CSS parser behaviour and untrusted-input resource limits.
// Matches PHP's Sabberworm\CSS\Settings.
type Settings struct {
	multibyteSupport bool
	defaultCharset   string
	lenientParsing   bool
	maxInputBytes    int
	maxNestingDepth  int
	maxValues        int
}

// NewSettings returns default parser settings matching PHP's Settings::create():
// multibyte support enabled, default charset "utf-8", lenient parsing enabled,
// and default resource limits applied.
func NewSettings() *Settings {
	return &Settings{
		multibyteSupport: true,
		defaultCharset:   "utf-8",
		lenientParsing:   true,
		maxInputBytes:    DefaultMaxInputBytes,
		maxNestingDepth:  DefaultMaxNestingDepth,
		maxValues:        DefaultMaxValues,
	}
}

// Clone returns an independent copy of s.
func (s *Settings) Clone() *Settings {
	if s == nil {
		return NewSettings()
	}
	cp := *s
	return &cp
}

// WithMultibyteSupport turns Unicode case folding and Unicode whitespace on or off. The text is
// always read as UTF-8 characters; off, only ASCII letters are folded and only ASCII whitespace
// separates tokens.
// Matches PHP's Settings::withMultibyteSupport.
func (s *Settings) WithMultibyteSupport(enabled bool) *Settings {
	s.multibyteSupport = enabled
	return s
}

// WithDefaultCharset sets the charset used for case folding and escape decoding. PHP also reads
// the text in it; the port always reads UTF-8.
// Empty values are ignored. Matches PHP's Settings::withDefaultCharset.
func (s *Settings) WithDefaultCharset(charset string) *Settings {
	if charset != "" {
		s.defaultCharset = charset
	}
	return s
}

// WithLenientParsing configures whether invalid rules and tokens are ignored.
// Matches PHP's Settings::withLenientParsing.
func (s *Settings) WithLenientParsing(lenient bool) *Settings {
	s.lenientParsing = lenient
	return s
}

// BeStrict configures the parser to return an error on invalid rules and tokens.
// Matches PHP's Settings::beStrict.
func (s *Settings) BeStrict() *Settings {
	return s.WithLenientParsing(false)
}

// WithMaxInputBytes sets the maximum stylesheet size in bytes.
// A non-positive value disables the limit.
func (s *Settings) WithMaxInputBytes(limit int) *Settings {
	s.maxInputBytes = limit
	return s
}

// WithMaxNestingDepth sets the maximum nesting depth for blocks, functions,
// calc() parentheses, and selector parentheses. A non-positive value disables the limit.
func (s *Settings) WithMaxNestingDepth(limit int) *Settings {
	s.maxNestingDepth = limit
	return s
}

// WithMaxValues sets the maximum total parsed AST items, declarations, selectors,
// values, and comments per parse. A non-positive value disables the limit.
func (s *Settings) WithMaxValues(limit int) *Settings {
	s.maxValues = limit
	return s
}

// HasMultibyteSupport reports whether multibyte string handling is enabled.
// Matches PHP's Settings::hasMultibyteSupport.
func (s *Settings) HasMultibyteSupport() bool {
	if s == nil {
		return true
	}
	return s.multibyteSupport
}

// DefaultCharset returns the configured default charset.
// Matches PHP's Settings::getDefaultCharset.
func (s *Settings) DefaultCharset() string {
	if s == nil || s.defaultCharset == "" {
		return "utf-8"
	}
	return s.defaultCharset
}

// UsesLenientParsing reports whether lenient parsing is enabled.
// Matches PHP's Settings::usesLenientParsing.
func (s *Settings) UsesLenientParsing() bool {
	if s == nil {
		return true
	}
	return s.lenientParsing
}

// MaxInputBytes returns the configured maximum stylesheet size in bytes (0 means unlimited).
func (s *Settings) MaxInputBytes() int {
	if s == nil {
		return DefaultMaxInputBytes
	}
	return s.maxInputBytes
}

// MaxNestingDepth returns the configured maximum nesting depth (0 means unlimited).
func (s *Settings) MaxNestingDepth() int {
	if s == nil {
		return DefaultMaxNestingDepth
	}
	return s.maxNestingDepth
}

// MaxValues returns the configured maximum parsed AST element count (0 means unlimited).
func (s *Settings) MaxValues() int {
	if s == nil {
		return DefaultMaxValues
	}
	return s.maxValues
}

// normalizeCharset canonicalizes a CSS charset identifier for lookup.
func normalizeCharset(charset string) string {
	c := strings.ToLower(strings.TrimSpace(charset))
	switch c {
	case "utf8", "utf-8":
		return "utf-8"
	case "iso-8859-1", "iso8859-1", "iso88591", "latin1", "latin-1":
		return "iso-8859-1"
	case "iso-8859-15", "iso8859-15", "iso885915", "latin9", "latin-9":
		return "iso-8859-15"
	case "windows-1252", "cp1252", "win-1252":
		return "windows-1252"
	case "ascii", "us-ascii":
		return "us-ascii"
	case "utf-16", "utf16", "utf-16be", "utf16be":
		return "utf-16be"
	case "utf-16le", "utf16le":
		return "utf-16le"
	default:
		return c
	}
}

// cp1252Extras maps Unicode code points in the 0x80..0x9F Windows-1252 range to byte values.
var cp1252Extras = map[rune]byte{
	0x20AC: 0x80, 0x201A: 0x82, 0x0192: 0x83, 0x201E: 0x84,
	0x2026: 0x85, 0x2020: 0x86, 0x2021: 0x87, 0x02C6: 0x88,
	0x2030: 0x89, 0x0160: 0x8A, 0x2039: 0x8B, 0x0152: 0x8C,
	0x017D: 0x8E, 0x2018: 0x91, 0x2019: 0x92, 0x201C: 0x93,
	0x201D: 0x94, 0x2022: 0x95, 0x2013: 0x96, 0x2014: 0x97,
	0x02DC: 0x98, 0x2122: 0x99, 0x0161: 0x9A, 0x203A: 0x9B,
	0x0153: 0x9C, 0x017E: 0x9E, 0x0178: 0x9F,
}

// iso885915Overrides maps Unicode code points where ISO-8859-15 differs from ISO-8859-1.
var iso885915Overrides = map[rune]byte{
	0x20AC: 0xA4, 0x0160: 0xA6, 0x0161: 0xA8, 0x017D: 0xB4,
	0x017E: 0xB8, 0x0152: 0xBC, 0x0153: 0xBD, 0x0178: 0xBE,
}

// encodeCodePointToCharset converts a Unicode code point to bytes in the target charset,
// matching PHP's iconv('utf-32le', $charset, ...).
func encodeCodePointToCharset(codePoint uint32, charset string) (string, error) {
	if codePoint > utf8.MaxRune || (codePoint >= 0xD800 && codePoint <= 0xDFFF) {
		return "", fmt.Errorf("%w: code point U+%X cannot be encoded in %s", ErrCharset, codePoint, charset)
	}
	r := rune(codePoint)
	switch normalizeCharset(charset) {
	case "utf-8":
		var buf [utf8.UTFMax]byte
		n := utf8.EncodeRune(buf[:], r)
		return string(buf[:n]), nil
	case "us-ascii":
		if r <= 0x7F {
			return string([]byte{byte(r)}), nil
		}
		return "", fmt.Errorf("%w: U+%X out of US-ASCII range", ErrCharset, codePoint)
	case "iso-8859-1":
		if r <= 0xFF {
			return string([]byte{byte(r)}), nil
		}
		return "", fmt.Errorf("%w: U+%X out of ISO-8859-1 range", ErrCharset, codePoint)
	case "iso-8859-15":
		if b, ok := iso885915Overrides[r]; ok {
			return string([]byte{b}), nil
		}
		switch r {
		case 0xA4, 0xA6, 0xA8, 0xB4, 0xB8, 0xBC, 0xBD, 0xBE:
			return "", fmt.Errorf("%w: U+%X not representable in ISO-8859-15", ErrCharset, codePoint)
		}
		if r <= 0xFF {
			return string([]byte{byte(r)}), nil
		}
		return "", fmt.Errorf("%w: U+%X out of ISO-8859-15 range", ErrCharset, codePoint)
	case "windows-1252":
		if b, ok := cp1252Extras[r]; ok {
			return string([]byte{b}), nil
		}
		if r <= 0xFF && (r < 0x80 || r > 0x9F || r == 0x81 || r == 0x8D || r == 0x8F || r == 0x90 || r == 0x9D) {
			return string([]byte{byte(r)}), nil
		}
		return "", fmt.Errorf("%w: U+%X out of Windows-1252 range", ErrCharset, codePoint)
	case "utf-16be":
		units := utf16.Encode([]rune{r})
		out := make([]byte, 0, len(units)*2)
		for _, u := range units {
			out = append(out, byte(u>>8), byte(u))
		}
		return string(out), nil
	case "utf-16le":
		units := utf16.Encode([]rune{r})
		out := make([]byte, 0, len(units)*2)
		for _, u := range units {
			out = append(out, byte(u), byte(u>>8))
		}
		return string(out), nil
	default:
		return "", fmt.Errorf("%w: unsupported charset %q", ErrCharset, charset)
	}
}
