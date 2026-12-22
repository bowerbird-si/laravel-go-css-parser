// Provenance: helpers that reproduce the PHP string and number semantics the port follows
// from sabberworm/php-css-parser v9.5.0 (MIT).

package cssparser

import (
	"errors"
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf8"
)

// phpTrim is PHP's trim() with its default character list: space, newline, carriage return,
// tab, vertical tab and NUL. A form feed is not in it.
func phpTrim(s string) string {
	start := 0
	for start < len(s) && isPHPTrimByte(s[start]) {
		start++
	}
	end := len(s)
	for end > start && isPHPTrimByte(s[end-1]) {
		end--
	}
	return s[start:end]
}

func isPHPTrimByte(b byte) bool {
	return b == ' ' || b == '\n' || b == '\r' || b == '\t' || b == '\v' || b == 0
}

// phpFloatToInt is PHP's `(int)` cast of a float on a 64-bit build: the value truncated towards
// zero; NaN and infinity give 0; a value outside the range of a 64-bit integer wraps around.
func phpFloatToInt(f float64) int64 {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0
	}
	if f < 9.223372036854776e18 && f >= -9.223372036854776e18 {
		return int64(f)
	}
	truncated, _ := new(big.Float).SetFloat64(f).Int(nil)
	// The low 64 bits, read as a signed integer, are the wrapped value.
	return int64(truncated.And(truncated, uint64Mask).Uint64())
}

// uint64Mask is 2^64 - 1: phpFloatToInt keeps the low 64 bits of a value that wraps around.
var uint64Mask = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 64), big.NewInt(1))

// lossyUTF8 copies text and replaces each ill-formed UTF-8 sequence with U+FFFD, one per
// maximal part of a sequence, as PHP's JSON encoder does when it records a message.
func lossyUTF8(text string) string {
	if utf8.ValidString(text) {
		return text
	}
	var out strings.Builder
	out.Grow(len(text))
	for i := 0; i < len(text); {
		lead := text[i]
		if lead < 0x80 {
			out.WriteByte(lead)
			i++
			continue
		}
		var size int
		switch {
		case lead >= 0xC2 && lead <= 0xDF:
			size = 2
		case lead >= 0xE0 && lead <= 0xEF:
			size = 3
		case lead >= 0xF0 && lead <= 0xF4:
			size = 4
		default:
			out.WriteRune(utf8.RuneError)
			i++
			continue
		}
		// The bytes of the sequence that are present: the first continuation byte has its
		// own range after a lead byte that ends a plane or the surrogate block.
		present := 0
		if i+1 < len(text) && isContinuationByte(text[i+1]) {
			low, high := byte(0x80), byte(0xBF)
			switch lead {
			case 0xE0:
				low = 0xA0
			case 0xED:
				high = 0x9F
			case 0xF0:
				low = 0x90
			case 0xF4:
				high = 0x8F
			}
			if text[i+1] >= low && text[i+1] <= high {
				present = 2
				for present < size && i+present < len(text) && isContinuationByte(text[i+present]) {
					present++
				}
			}
		}
		if present == size {
			out.WriteString(text[i : i+size])
		} else {
			out.WriteRune(utf8.RuneError)
		}
		i += max(present, 1)
	}
	return out.String()
}

func isContinuationByte(b byte) bool {
	return b&0xC0 == 0x80
}

// splitSearchPattern separates an optional search pattern: false when none was given, as in
// PHP an omitted pattern selects everything and an empty one only the empty name.
func splitSearchPattern(pattern []string) (bool, string) {
	if len(pattern) == 0 {
		return false, ""
	}
	return true, pattern[0]
}

func isASCIIWhitespaceRune(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\v' || r == '\f'
}

// isPCRESpace reports whether r matches `\s` in a PHP regular expression that runs in UTF-8
// mode: ASCII whitespace, U+0085, U+00A0 and the Unicode space separators (U+180E included,
// as the engine still lists it).
func isPCRESpace(r rune) bool {
	return isASCIIWhitespaceRune(r) ||
		(r >= 0x2000 && r <= 0x200A) ||
		r == 0x0085 || r == 0x00A0 || r == 0x1680 || r == 0x180E ||
		r == 0x2028 || r == 0x2029 || r == 0x202F || r == 0x205F || r == 0x3000
}

// phpMBStrlen is PHP's mb_strlen($string, 'UTF-8'): one per character, and one per ill-formed
// byte sequence.
func phpMBStrlen(s string) int {
	count := 0
	for i := 0; i < len(s); {
		width := utf8LeadWidth(s[i])
		if width <= 1 {
			count++
			i++
			continue
		}
		found := 1
		for found < width && i+found < len(s) && s[i+found]&0xC0 == 0x80 {
			found++
		}
		// The lead byte with every continuation byte after it is one sequence, well formed or not.
		count++
		i += found
	}
	return count
}

// utf8LeadWidth returns how many bytes a sequence starting with b would have, or 0 when b is
// not a lead byte.
func utf8LeadWidth(b byte) int {
	switch {
	case b < 0x80:
		return 1
	case b < 0xC2:
		return 0
	case b < 0xE0:
		return 2
	case b < 0xF0:
		return 3
	case b < 0xF5:
		return 4
	default:
		return 0
	}
}

// phpIntval is PHP's `(int)` cast of a string: the leading integer, or the leading number when
// it has a fraction or an exponent; an integer out of range gives the nearest limit.
func phpIntval(text string) int64 {
	i := 0
	for i < len(text) && isASCIIWhitespaceRune(rune(text[i])) {
		i++
	}
	start := i
	if i < len(text) && (text[i] == '+' || text[i] == '-') {
		i++
	}
	digitsStart := i
	for i < len(text) && text[i] >= '0' && text[i] <= '9' {
		i++
	}
	integerEnd := i
	if i < len(text) && text[i] == '.' {
		i++
		for i < len(text) && text[i] >= '0' && text[i] <= '9' {
			i++
		}
	}
	if i < len(text) && (text[i] == 'e' || text[i] == 'E') {
		end := i + 1
		if end < len(text) && (text[end] == '+' || text[end] == '-') {
			end++
		}
		if end < len(text) && text[end] >= '0' && text[end] <= '9' {
			i = end
			for i < len(text) && text[i] >= '0' && text[i] <= '9' {
				i++
			}
		}
	}
	if i == digitsStart {
		return 0
	}
	if i == integerEnd {
		if value, err := strconv.ParseInt(text[start:i], 10, 64); err == nil {
			return value
		}
		if text[start] == '-' {
			return math.MinInt64
		}
		return math.MaxInt64
	}
	number, err := strconv.ParseFloat(text[start:i], 64)
	if err != nil {
		return 0
	}
	if number >= math.MaxInt64 {
		return math.MaxInt64
	}
	if number <= math.MinInt64 {
		return math.MinInt64
	}
	return int64(number)
}

// phpIntvalBase16 is PHP's intval($string, 16): leading whitespace, an optional sign, then the
// leading hexadecimal digits.
func phpIntvalBase16(text string) int64 {
	i := 0
	for i < len(text) && isASCIIWhitespaceRune(rune(text[i])) {
		i++
	}
	negative := false
	if i < len(text) && (text[i] == '+' || text[i] == '-') {
		negative = text[i] == '-'
		i++
	}
	var value int64
	for i < len(text) {
		c := text[i]
		var digit int64
		switch {
		case c >= '0' && c <= '9':
			digit = int64(c - '0')
		case c >= 'a' && c <= 'f':
			digit = int64(c-'a') + 10
		case c >= 'A' && c <= 'F':
			digit = int64(c-'A') + 10
		default:
			i = len(text)
			continue
		}
		value = value*16 + digit
		i++
	}
	if negative {
		return -value
	}
	return value
}

// phpFloat is PHP's `(float)` cast of a string: the longest leading number, 0 when there is none.
func phpFloat(text string) float64 {
	i := 0
	for i < len(text) && isASCIIWhitespaceRune(rune(text[i])) {
		i++
	}
	start := i
	if i < len(text) && (text[i] == '+' || text[i] == '-') {
		i++
	}
	digitsStart := i
	for i < len(text) && text[i] >= '0' && text[i] <= '9' {
		i++
	}
	digits := i - digitsStart
	if i < len(text) && text[i] == '.' {
		fractionStart := i + 1
		end := fractionStart
		for end < len(text) && text[end] >= '0' && text[end] <= '9' {
			end++
		}
		if digits > 0 || end > fractionStart {
			digits += end - fractionStart
			i = end
		}
	}
	if digits == 0 {
		return 0
	}
	if i < len(text) && (text[i] == 'e' || text[i] == 'E') {
		end := i + 1
		if end < len(text) && (text[end] == '+' || text[end] == '-') {
			end++
		}
		exponentStart := end
		for end < len(text) && text[end] >= '0' && text[end] <= '9' {
			end++
		}
		if end > exponentStart {
			i = end
		}
	}
	number, err := strconv.ParseFloat(text[start:i], 64)
	if err != nil && !errors.Is(err, strconv.ErrRange) {
		return 0
	}
	// A number out of range is infinity or zero, as PHP's cast gives.
	return number
}
