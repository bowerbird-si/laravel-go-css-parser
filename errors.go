// Provenance: ported from sabberworm/php-css-parser v9.5.0 (MIT).

package cssparser

import (
	"errors"
	"fmt"
	"strings"
)

var (
	// ErrSource matches PHP's Sabberworm\CSS\Parsing\SourceException.
	ErrSource = errors.New("css source error")

	// ErrUnexpectedToken matches PHP's Sabberworm\CSS\Parsing\UnexpectedTokenException.
	// Errors matching ErrUnexpectedToken also match ErrSource via errors.Is.
	ErrUnexpectedToken = errors.New("unexpected token")

	// ErrUnexpectedEOF matches PHP's Sabberworm\CSS\Parsing\UnexpectedEOFException.
	// Errors matching ErrUnexpectedEOF also match ErrUnexpectedToken and ErrSource via errors.Is.
	ErrUnexpectedEOF = errors.New("unexpected end of input")

	// ErrOutput matches PHP's Sabberworm\CSS\Parsing\OutputException.
	// Errors matching ErrOutput also match ErrSource via errors.Is.
	ErrOutput = errors.New("css output error")

	// ErrInvalidValue matches PHP's UnexpectedValueException / InvalidArgumentException
	// when mutating AST nodes with invalid values (such as an invalid combinator or selector).
	ErrInvalidValue = errors.New("invalid css value")

	// ErrInvalidUTF8 is returned when multibyte UTF-8 parsing encounters invalid UTF-8 bytes.
	ErrInvalidUTF8 = errors.New("the CSS is not valid UTF-8")

	// ErrCharset is returned when a Unicode escape cannot be converted to the active charset.
	ErrCharset = errors.New("charset conversion error")

	// ErrLimitExceeded is returned when an untrusted stylesheet exceeds configured
	// input size, nesting depth, or parsed element count limits.
	ErrLimitExceeded = errors.New("css parser limit exceeded")
)

// SourceError is a structured parse or render error carrying the source line
// number (1-based, or 0 when unknown) and matching PHP's SourceException hierarchy.
type SourceError struct {
	// Kind is one of ErrSource, ErrUnexpectedToken, ErrUnexpectedEOF, or ErrOutput.
	Kind error
	// Message is the formatted error message without the trailing line suffix.
	Message string
	// Line is the 1-based source line number, or 0 if unavailable.
	Line int
	// Expected is the expected token description when applicable.
	Expected string
	// Found is the unexpected input snippet when applicable.
	Found string
	// MatchType is the match mode ("literal", "identifier", "count", "expression", "search", "custom").
	MatchType string
}

// Error formats the error message, appending " [line no: N]" when Line > 0
// to match PHP's SourceException.
func (e *SourceError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Line > 0 {
		return fmt.Sprintf("%s [line no: %d]", e.Message, e.Line)
	}
	return e.Message
}

// LineNumber returns the 1-based line number, or 0 when unavailable.
// Matches PHP's SourceException::getLineNumber.
func (e *SourceError) LineNumber() int {
	if e == nil {
		return 0
	}
	return e.Line
}

// Is supports errors.Is checks across PHP's exception inheritance hierarchy:
// ErrUnexpectedEOF -> ErrUnexpectedToken -> ErrSource, and ErrOutput -> ErrSource.
func (e *SourceError) Is(target error) bool {
	if e == nil {
		return false
	}
	if target == e.Kind {
		return true
	}
	switch e.Kind {
	case ErrUnexpectedEOF:
		return target == ErrUnexpectedToken || target == ErrSource
	case ErrUnexpectedToken:
		return target == ErrSource
	case ErrOutput:
		return target == ErrSource
	default:
		return false
	}
}

func newSourceError(message string, line int) *SourceError {
	return &SourceError{
		Kind:    ErrSource,
		Message: message,
		Line:    line,
	}
}

func newOutputError(message string, line int) *SourceError {
	return &SourceError{
		Kind:    ErrOutput,
		Message: message,
		Line:    line,
	}
}

func formatUnexpectedTokenMessage(expected, found, matchType string) string {
	switch matchType {
	case "search":
		return fmt.Sprintf("Search for “%s” returned no results. Context: “%s”.", expected, found)
	case "count":
		return fmt.Sprintf("Next token was expected to have %s chars. Context: “%s”.", expected, found)
	case "identifier":
		return fmt.Sprintf("Identifier expected. Got “%s”", found)
	case "custom":
		return strings.TrimSpace(expected + " " + found)
	default:
		return fmt.Sprintf("Token “%s” (%s) not found. Got “%s”.", expected, matchType, found)
	}
}

func newUnexpectedTokenError(expected, found, matchType string, line int) *SourceError {
	if matchType == "" {
		matchType = "literal"
	}
	return &SourceError{
		Kind:      ErrUnexpectedToken,
		Message:   formatUnexpectedTokenMessage(expected, found, matchType),
		Line:      line,
		Expected:  expected,
		Found:     found,
		MatchType: matchType,
	}
}

func newUnexpectedEOFError(expected, found, matchType string, line int) *SourceError {
	if matchType == "" {
		matchType = "literal"
	}
	return &SourceError{
		Kind:      ErrUnexpectedEOF,
		Message:   formatUnexpectedTokenMessage(expected, found, matchType),
		Line:      line,
		Expected:  expected,
		Found:     found,
		MatchType: matchType,
	}
}

// LimitError reports which safety bound was exceeded while parsing untrusted CSS.
type LimitError struct {
	// Resource identifies the limit: "input_bytes", "nesting_depth", or "values".
	Resource string
	// Limit is the configured upper bound that was exceeded.
	Limit int
}

// Error returns a concise description of the exceeded safety limit.
func (e *LimitError) Error() string {
	if e == nil {
		return "<nil>"
	}
	return fmt.Sprintf("%s: %s limit of %d exceeded", ErrLimitExceeded.Error(), e.Resource, e.Limit)
}

// Unwrap allows errors.Is(err, ErrLimitExceeded) to match LimitError.
func (e *LimitError) Unwrap() error {
	return ErrLimitExceeded
}
