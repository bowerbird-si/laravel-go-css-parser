package laravelcssparser

import (
	"fmt"
	"strings"

	cssparser "github.com/bowerbird-si/laravel-go-css-parser"
)

// DefaultMaxBodyBytes is the default maximum HTTP CSS request or upload body
// size buffered by the Laravel adapter (1 MiB).
const DefaultMaxBodyBytes int64 = 1 * 1024 * 1024

// Config holds application-wide CSS parser, rendering, and HTTP body limit settings.
// Start with DefaultConfig and modify only the fields you need.
type Config struct {
	// LenientParsing controls whether malformed declarations and selectors are skipped
	// instead of returning a parse error. Matches sabberworm/php-css-parser's default (true).
	LenientParsing bool

	// DefaultCharset sets the fallback charset when no @charset rule is present.
	// Defaults to "utf-8".
	DefaultCharset string

	// MultibyteSupport enables UTF-8/multibyte character handling. Defaults to true.
	MultibyteSupport bool

	// MaxInputBytes bounds stylesheet size accepted by the core parser.
	MaxInputBytes int

	// MaxNestingDepth bounds nested at-rules, calc() parens, functions, and selector parens.
	MaxNestingDepth int

	// MaxValues bounds total parsed AST items, declarations, selectors, values, and comments.
	MaxValues int

	// MaxBodyBytes bounds HTTP request body and upload reads.
	MaxBodyBytes int64

	// DefaultOutputFormat is used by Service.Render, Response, and Download when
	// no explicit *cssparser.OutputFormat is passed. Nil uses cssparser.NewOutputFormat().
	DefaultOutputFormat *cssparser.OutputFormat
}

// DefaultConfig returns safe defaults matching sabberworm/php-css-parser v9.5.0
// with bounded untrusted-input resource limits.
func DefaultConfig() Config {
	return Config{
		LenientParsing:   true,
		DefaultCharset:   "utf-8",
		MultibyteSupport: true,
		MaxInputBytes:    cssparser.DefaultMaxInputBytes,
		MaxNestingDepth:  cssparser.DefaultMaxNestingDepth,
		MaxValues:        cssparser.DefaultMaxValues,
		MaxBodyBytes:     DefaultMaxBodyBytes,
	}
}

// Validate checks that parser limits, charset, and HTTP body bounds are valid.
func (c Config) Validate() error {
	if strings.TrimSpace(c.DefaultCharset) == "" {
		return fmt.Errorf("%w: DefaultCharset must not be empty", cssparser.ErrInvalidValue)
	}
	if c.MaxInputBytes < 0 {
		return fmt.Errorf("%w: MaxInputBytes must be >= 0", cssparser.ErrInvalidValue)
	}
	if c.MaxNestingDepth < 0 {
		return fmt.Errorf("%w: MaxNestingDepth must be >= 0", cssparser.ErrInvalidValue)
	}
	if c.MaxValues < 0 {
		return fmt.Errorf("%w: MaxValues must be >= 0", cssparser.ErrInvalidValue)
	}
	if c.MaxBodyBytes < 0 {
		return fmt.Errorf("%w: MaxBodyBytes must be >= 0", cssparser.ErrInvalidValue)
	}
	return nil
}

func (c Config) settings() *cssparser.Settings {
	return cssparser.NewSettings().
		WithLenientParsing(c.LenientParsing).
		WithDefaultCharset(c.DefaultCharset).
		WithMultibyteSupport(c.MultibyteSupport).
		WithMaxInputBytes(c.MaxInputBytes).
		WithMaxNestingDepth(c.MaxNestingDepth).
		WithMaxValues(c.MaxValues)
}

func (c Config) outputFormat(override []*cssparser.OutputFormat) *cssparser.OutputFormat {
	if len(override) > 0 && override[0] != nil {
		return override[0]
	}
	if c.DefaultOutputFormat != nil {
		return c.DefaultOutputFormat.Clone()
	}
	return cssparser.NewOutputFormat()
}
