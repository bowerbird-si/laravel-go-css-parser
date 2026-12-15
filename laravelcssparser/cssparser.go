package laravelcssparser

import (
	"context"
	"fmt"
	"slices"

	laravel "go.laravel.com"
	"go.laravel.com/web"

	cssparser "github.com/bowerbird-si/laravel-go-css-parser"
)

// Package installs the CSS parser Service and request middleware in a Laravel
// for Go application. Its zero value installs DefaultConfig.
type Package struct {
	configure []func(*Config)
}

var _ laravel.Package = (*Package)(nil)

// New creates a Laravel package for CSS parsing and rendering.
// Callbacks amend DefaultConfig in order during Register.
func New(configure ...func(*Config)) *Package {
	return &Package{configure: slices.Clone(configure)}
}

type serviceKey struct{}

// Register validates configuration and registers the CSS parser Service and
// global request middleware.
func (p *Package) Register(app *laravel.Registrar) error {
	if p == nil {
		return fmt.Errorf("laravelcssparser: %w: nil package", cssparser.ErrInvalidValue)
	}

	cfg := DefaultConfig()
	if env := app.Env(); env != nil {
		cfg.LenientParsing = env.Bool("CSS_PARSER_LENIENT", cfg.LenientParsing)
		cfg.MultibyteSupport = env.Bool("CSS_PARSER_MULTIBYTE", cfg.MultibyteSupport)
		if v := env.String("CSS_PARSER_DEFAULT_CHARSET", cfg.DefaultCharset); v != "" {
			cfg.DefaultCharset = v
		}
		if v := env.Int("CSS_PARSER_MAX_INPUT_BYTES", cfg.MaxInputBytes); v != cfg.MaxInputBytes {
			cfg.MaxInputBytes = v
		}
		if v := env.Int("CSS_PARSER_MAX_NESTING_DEPTH", cfg.MaxNestingDepth); v != cfg.MaxNestingDepth {
			cfg.MaxNestingDepth = v
		}
		if v := env.Int("CSS_PARSER_MAX_VALUES", cfg.MaxValues); v != cfg.MaxValues {
			cfg.MaxValues = v
		}
		if v := env.Int("CSS_PARSER_MAX_BODY_BYTES", int(cfg.MaxBodyBytes)); int64(v) != cfg.MaxBodyBytes {
			cfg.MaxBodyBytes = int64(v)
		}
	}

	for _, change := range p.configure {
		if change != nil {
			change(&cfg)
		}
	}
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("laravelcssparser: %w", err)
	}

	svc := Service{config: cfg}
	app.Services(svc)
	app.Middleware(func(m *laravel.Middleware) {
		m.Global.Prepend(web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
			return next(r.WithContext(context.WithValue(r.Context(), serviceKey{}, svc)))
		}))
	})
	return nil
}

// Service applies application CSS parser defaults to parsing, rendering, and
// HTTP helpers. Obtain one with From or NewService.
type Service struct {
	config Config
}

// NewService creates a standalone Service from cfg after validating it.
func NewService(cfg Config) (*Service, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Service{config: cfg}, nil
}

// From returns the CSS parser Service attached to r's application, falling back
// to DefaultConfig if the package was not registered or r is nil.
func From(r *web.Request) *Service {
	if r != nil && r.Request != nil {
		if svc, ok := r.Context().Value(serviceKey{}).(Service); ok {
			return &svc
		}
	}
	return &Service{config: DefaultConfig()}
}

// ConfigFrom returns a copy of the Config used by From(r).
func ConfigFrom(r *web.Request) Config {
	return From(r).config
}

// Settings returns a fresh *cssparser.Settings populated from the service's Config.
func (s *Service) Settings() *cssparser.Settings {
	return s.config.settings()
}

// Parser creates a core *cssparser.Parser configured with the service's Settings.
func (s *Service) Parser(text string, lineNumber ...int) *cssparser.Parser {
	return cssparser.NewParser(text, s.Settings(), lineNumber...)
}

// Parse parses a CSS string using the service's configured Settings.
func (s *Service) Parse(text string) (*cssparser.Document, error) {
	return s.Parser(text).Parse()
}

// ParseStrict parses a CSS string in strict mode while preserving the service's
// charset, multibyte, and resource limit settings.
func (s *Service) ParseStrict(text string) (*cssparser.Document, error) {
	return cssparser.NewParser(text, s.Settings().BeStrict()).Parse()
}

// Render renders doc using format, or the service's DefaultOutputFormat when omitted.
func (s *Service) Render(doc *cssparser.Document, format ...*cssparser.OutputFormat) (string, error) {
	if doc == nil {
		return "", fmt.Errorf("%w: nil document", cssparser.ErrInvalidValue)
	}
	return doc.Render(s.config.outputFormat(format))
}

// RenderCompact renders doc using cssparser.NewCompactOutputFormat().
func (s *Service) RenderCompact(doc *cssparser.Document) (string, error) {
	if doc == nil {
		return "", fmt.Errorf("%w: nil document", cssparser.ErrInvalidValue)
	}
	return doc.Render(cssparser.NewCompactOutputFormat())
}

// RenderPretty renders doc using cssparser.NewPrettyOutputFormat().
func (s *Service) RenderPretty(doc *cssparser.Document) (string, error) {
	if doc == nil {
		return "", fmt.Errorf("%w: nil document", cssparser.ErrInvalidValue)
	}
	return doc.Render(cssparser.NewPrettyOutputFormat())
}
