package laravelcssparser

import (
	"fmt"
	"io"
	"mime"
	"os"
	"strings"

	"go.laravel.com/web"

	cssparser "github.com/bowerbird-si/laravel-go-css-parser"
)

const cssContentType = "text/css; charset=utf-8"

// ParseRequest reads the HTTP request body of r (bounded by Config.MaxBodyBytes)
// and parses it as a CSS *cssparser.Document.
func (s *Service) ParseRequest(r *web.Request) (*cssparser.Document, error) {
	if r == nil || r.Request == nil || r.Body == nil {
		return nil, fmt.Errorf("%w: nil request body", cssparser.ErrInvalidValue)
	}
	body, err := readBounded(r.Body, s.config.MaxBodyBytes)
	if err != nil {
		return nil, err
	}
	return s.Parse(string(body))
}

// ParseUpload opens a Laravel multipart upload (verifying it is a regular file
// and bounding reads by Config.MaxBodyBytes) and parses it as a CSS *cssparser.Document.
func (s *Service) ParseUpload(upload *web.Upload) (*cssparser.Document, error) {
	if upload == nil {
		return nil, fmt.Errorf("%w: nil upload", cssparser.ErrInvalidValue)
	}
	f, err := os.Open(upload.Path())
	if err != nil {
		return nil, fmt.Errorf("%w: open upload: %v", cssparser.ErrSource, err)
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%w: upload is not a regular file", cssparser.ErrInvalidValue)
	}

	body, err := readBounded(f, s.config.MaxBodyBytes)
	if err != nil {
		return nil, err
	}
	return s.Parse(string(body))
}

// Response renders doc as CSS and returns a Laravel HTTP response with
// Content-Type: text/css; charset=utf-8 and X-Content-Type-Options: nosniff.
func (s *Service) Response(doc *cssparser.Document, format ...*cssparser.OutputFormat) (*web.Response, error) {
	body, err := s.Render(doc, format...)
	if err != nil {
		return nil, err
	}
	return web.Text(body).
		WithHeader("Content-Type", cssContentType).
		WithHeader("X-Content-Type-Options", "nosniff"), nil
}

// Download renders doc as CSS and returns an attachment download response.
// filename must not contain path separators or control characters.
func (s *Service) Download(filename string, doc *cssparser.Document, format ...*cssparser.OutputFormat) (*web.Response, error) {
	if filename == "" || strings.ContainsAny(filename, "/\\\x00\r\n") {
		return nil, fmt.Errorf("%w: invalid download filename", cssparser.ErrInvalidValue)
	}
	res, err := s.Response(doc, format...)
	if err != nil {
		return nil, err
	}
	cd := mime.FormatMediaType("attachment", map[string]string{"filename": filename})
	if cd == "" {
		return nil, fmt.Errorf("%w: invalid download filename", cssparser.ErrInvalidValue)
	}
	return res.WithHeader("Content-Disposition", cd), nil
}

// ParseRequest parses the request body using the CSS parser service attached to r.
func ParseRequest(r *web.Request) (*cssparser.Document, error) {
	return From(r).ParseRequest(r)
}

// Response renders doc as a CSS HTTP response using DefaultConfig.
func Response(doc *cssparser.Document, format ...*cssparser.OutputFormat) (*web.Response, error) {
	return From(nil).Response(doc, format...)
}

// Download renders doc as a downloadable CSS attachment using DefaultConfig.
func Download(filename string, doc *cssparser.Document, format ...*cssparser.OutputFormat) (*web.Response, error) {
	return From(nil).Download(filename, doc, format...)
}

func readBounded(r io.Reader, limit int64) ([]byte, error) {
	if limit > 0 {
		data, err := io.ReadAll(io.LimitReader(r, limit+1))
		if err != nil {
			return nil, fmt.Errorf("%w: read body: %v", cssparser.ErrSource, err)
		}
		if int64(len(data)) > limit {
			return nil, &cssparser.LimitError{Resource: "body_bytes", Limit: int(limit)}
		}
		return data, nil
	}
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("%w: read body: %v", cssparser.ErrSource, err)
	}
	return data, nil
}
