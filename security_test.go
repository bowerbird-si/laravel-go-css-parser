package cssparser_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	cssparser "github.com/bowerbird-si/laravel-go-css-parser"
)

func TestSecurityMaxInputBytes(t *testing.T) {
	t.Parallel()
	css := "a { color: red; }"
	settings := cssparser.NewSettings().WithMaxInputBytes(len(css) - 1)
	_, err := cssparser.Parse(css, settings)
	if !errors.Is(err, cssparser.ErrLimitExceeded) {
		t.Fatalf("expected ErrLimitExceeded, got %v", err)
	}
	var le *cssparser.LimitError
	if !errors.As(err, &le) || le.Resource != "input_bytes" {
		t.Fatalf("expected input_bytes LimitError, got %#v", err)
	}
}

func TestSecurityMaxNestingDepthAtRules(t *testing.T) {
	t.Parallel()
	depth := 10
	css := strings.Repeat("@media screen {", depth+2) + "a { color: red; }" + strings.Repeat("}", depth+2)
	for _, lenient := range []bool{true, false} {
		settings := cssparser.NewSettings().WithLenientParsing(lenient).WithMaxNestingDepth(depth)
		_, err := cssparser.Parse(css, settings)
		if !errors.Is(err, cssparser.ErrLimitExceeded) {
			t.Fatalf("lenient=%v: expected ErrLimitExceeded for nested @media, got %v", lenient, err)
		}
	}
}

func TestSecurityMaxNestingDepthCalc(t *testing.T) {
	t.Parallel()
	depth := 8
	css := "a { width: calc(" + strings.Repeat("(", depth+2) + "1px" + strings.Repeat(")", depth+2) + "); }"
	for _, lenient := range []bool{true, false} {
		settings := cssparser.NewSettings().WithLenientParsing(lenient).WithMaxNestingDepth(depth)
		_, err := cssparser.Parse(css, settings)
		if !errors.Is(err, cssparser.ErrLimitExceeded) {
			t.Fatalf("lenient=%v: expected ErrLimitExceeded for nested calc(), got %v", lenient, err)
		}
	}
}

func TestSecurityMaxNestingDepthFunctions(t *testing.T) {
	t.Parallel()
	depth := 8
	css := "a { color: " + strings.Repeat("fn(", depth+2) + "1" + strings.Repeat(")", depth+2) + "; }"
	for _, lenient := range []bool{true, false} {
		settings := cssparser.NewSettings().WithLenientParsing(lenient).WithMaxNestingDepth(depth)
		_, err := cssparser.Parse(css, settings)
		if !errors.Is(err, cssparser.ErrLimitExceeded) {
			t.Fatalf("lenient=%v: expected ErrLimitExceeded for nested functions, got %v", lenient, err)
		}
	}
}

func TestSecurityMaxNestingDepthSelectorParens(t *testing.T) {
	t.Parallel()
	depth := 8
	css := "a" + strings.Repeat(":not(", depth+2) + "b" + strings.Repeat(")", depth+2) + " { color: red; }"
	for _, lenient := range []bool{true, false} {
		settings := cssparser.NewSettings().WithLenientParsing(lenient).WithMaxNestingDepth(depth)
		_, err := cssparser.Parse(css, settings)
		if !errors.Is(err, cssparser.ErrLimitExceeded) {
			t.Fatalf("lenient=%v: expected ErrLimitExceeded for nested selector parens, got %v", lenient, err)
		}
	}
}

func TestSecurityMaxValues(t *testing.T) {
	t.Parallel()
	css := "a { " + strings.Repeat("margin: 1px 2px 3px 4px; ", 20) + "}"
	for _, lenient := range []bool{true, false} {
		settings := cssparser.NewSettings().WithLenientParsing(lenient).WithMaxValues(25)
		_, err := cssparser.Parse(css, settings)
		if !errors.Is(err, cssparser.ErrLimitExceeded) {
			t.Fatalf("lenient=%v: expected ErrLimitExceeded for values, got %v", lenient, err)
		}
	}
}

func TestSecurityInvalidUTF8Rejected(t *testing.T) {
	t.Parallel()
	_, err := cssparser.Parse("a { content: \"\xff\xfe\"; }")
	if !errors.Is(err, cssparser.ErrInvalidUTF8) {
		t.Fatalf("expected ErrInvalidUTF8, got %v", err)
	}
	if _, err := cssparser.IsValidSelector("a\xff"); !errors.Is(err, cssparser.ErrInvalidUTF8) {
		t.Fatalf("expected ErrInvalidUTF8 from IsValidSelector, got %v", err)
	}
	if _, err := cssparser.IsValidKeyframeSelector("a\xff"); !errors.Is(err, cssparser.ErrInvalidUTF8) {
		t.Fatalf("expected ErrInvalidUTF8 from IsValidKeyframeSelector, got %v", err)
	}
}

func TestSecurityLinearTimeSelectorValidation(t *testing.T) {
	t.Parallel()
	// Pathological input that would trigger catastrophic backtracking in naive regexes.
	evil := strings.Repeat("a", 50000) + "\x01"
	start := time.Now()
	valid, err := cssparser.IsValidSelector(evil)
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if valid {
		t.Fatal("expected invalid selector")
	}
	if elapsed > 500*time.Millisecond {
		t.Fatalf("selector validation too slow (%v); possible ReDoS", elapsed)
	}
}

func TestSecurityNeverFetchesImportOrURL(t *testing.T) {
	t.Parallel()
	// Unreachable local/example URLs must parse purely offline without I/O.
	css := `@import url("https://example.com/never-fetched.css") screen;
.card { background-image: url("http://127.0.0.1:1/never-fetched.png"); }`
	doc, err := cssparser.Parse(css, cssparser.NewSettings().BeStrict())
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	out, err := doc.Render(cssparser.NewOutputFormat())
	if err != nil {
		t.Fatalf("render failed: %v", err)
	}
	if !strings.Contains(out, `https://example.com/never-fetched.css`) {
		t.Fatalf("unexpected render output: %s", out)
	}
}
