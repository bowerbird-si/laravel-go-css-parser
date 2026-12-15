package laravelcssparser_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
	"go.laravel.com/webtest"

	cssparser "github.com/bowerbird-si/laravel-go-css-parser"
	"github.com/bowerbird-si/laravel-go-css-parser/laravelcssparser"
)

func TestPackageHTTPParseUploadResponseAndDownload(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{
			laravelcssparser.New(func(cfg *laravelcssparser.Config) {
				cfg.MaxBodyBytes = 256
				cfg.DefaultOutputFormat = cssparser.NewCompactOutputFormat()
			}),
		},
		Routes: laravel.Routes{
			Bare: func(r *routing.Router, _ *config.Config) {
				r.Post("/minify", func(req *web.Request) *web.Response {
					doc, err := laravelcssparser.ParseRequest(req)
					if err != nil {
						res := web.Text(err.Error())
						res.Status = http.StatusBadRequest
						return res
					}
					res, err := laravelcssparser.From(req).Response(doc)
					if err != nil {
						return web.Fail(err)
					}
					return res
				})
				r.Post("/upload", func(req *web.Request) *web.Response {
					type uploadForm struct {
						Stylesheet *web.Upload `json:"stylesheet"`
					}
					form, err := req.Bind[uploadForm]()
					if err != nil {
						res := web.Text(err.Error())
						res.Status = http.StatusBadRequest
						return res
					}
					doc, err := laravelcssparser.From(req).ParseUpload(form.Stylesheet)
					if err != nil {
						res := web.Text(err.Error())
						res.Status = http.StatusBadRequest
						return res
					}
					res, err := laravelcssparser.From(req).Response(doc)
					if err != nil {
						return web.Fail(err)
					}
					return res
				})
				r.Get("/export", func(req *web.Request) *web.Response {
					doc, err := laravelcssparser.From(req).Parse(".card { color: rgb(0, 119, 0); }")
					if err != nil {
						return web.Fail(err)
					}
					res, err := laravelcssparser.From(req).Download("theme.css", doc)
					if err != nil {
						return web.Fail(err)
					}
					return res
				})
			},
		},
	})

	// Valid CSS POST request minified by DefaultOutputFormat.
	res := client.PostBody("/minify", "text/css", []byte(".hero > .title {\n  color: rgb(10, 100, 230);\n}\n"))
	res.AssertStatus(http.StatusOK)
	if ct := res.Header.Get("Content-Type"); ct != "text/css; charset=utf-8" {
		t.Errorf("Content-Type = %q", ct)
	}
	if nosniff := res.Header.Get("X-Content-Type-Options"); nosniff != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q", nosniff)
	}
	if res.Body != ".hero>.title{color:#0a64e6}" {
		t.Errorf("unexpected response body: %q", res.Body)
	}

	// Oversized request rejected with 400.
	bigRes := client.PostBody("/minify", "text/css", []byte(".x { content: \""+strings.Repeat("a", 300)+"\"; }"))
	bigRes.AssertStatus(http.StatusBadRequest)

	// Multipart upload parsed via ParseUpload.
	upRes := client.Upload("/upload", nil, webtest.File{
		Field:   "stylesheet",
		Name:    "theme.css",
		Content: []byte("body { margin: 0px; }\n"),
	})
	upRes.AssertStatus(http.StatusOK)
	if upRes.Body != "body{margin:0px}" {
		t.Errorf("unexpected upload response: %q", upRes.Body)
	}

	// Download response sets Content-Disposition and nosniff.
	dlRes := client.Get("/export")
	dlRes.AssertStatus(http.StatusOK)
	if cd := dlRes.Header.Get("Content-Disposition"); !strings.Contains(cd, "attachment") || !strings.Contains(cd, "theme.css") {
		t.Errorf("Content-Disposition = %q", cd)
	}
	if dlRes.Body != ".card{color:#070}" {
		t.Errorf("unexpected download body: %q", dlRes.Body)
	}
}

func TestServiceStrictAndConfigValidation(t *testing.T) {
	cfg := laravelcssparser.DefaultConfig()
	cfg.DefaultCharset = ""
	if err := cfg.Validate(); !errors.Is(err, cssparser.ErrInvalidValue) {
		t.Fatalf("expected ErrInvalidValue for empty charset, got %v", err)
	}

	cfg = laravelcssparser.DefaultConfig()
	cfg.MaxBodyBytes = -1
	if err := cfg.Validate(); !errors.Is(err, cssparser.ErrInvalidValue) {
		t.Fatalf("expected ErrInvalidValue for negative MaxBodyBytes, got %v", err)
	}

	svc, err := laravelcssparser.NewService(laravelcssparser.DefaultConfig())
	if err != nil {
		t.Fatalf("NewService failed: %v", err)
	}
	if _, err := svc.ParseStrict("div { color: ; }"); !errors.Is(err, cssparser.ErrUnexpectedToken) {
		t.Fatalf("expected ErrUnexpectedToken from ParseStrict, got %v", err)
	}

	doc, err := svc.Parse(".a { color: #fff; }")
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if _, err := laravelcssparser.Download("../evil.css", doc); !errors.Is(err, cssparser.ErrInvalidValue) {
		t.Fatalf("expected ErrInvalidValue for path traversal filename, got %v", err)
	}
}
