# Cookbook

Task-oriented recipes for scoping selectors, rewriting lengths and URLs, filtering declarations, and serving bounded CSS transformations in Laravel for Go.

Every Go snippet below is compiled and verified in [`cookbook_test.go`](../cookbook_test.go).

## 1. Scope every selector under a widget root

**Goal:** Prefix every selector in a third-party stylesheet with `#widget-root ` so its rules cannot leak outside a container element.

```go
doc, err := cssparser.Parse(`
.title, .subtitle { color: #333; }
@media screen { .card > p { margin: 8px; } }
`, cssparser.NewSettings().BeStrict())
if err != nil {
	return err
}

for _, block := range doc.AllDeclarationBlocks() {
	for _, sel := range block.Selectors() {
		if err := sel.SetSelector("#widget-root " + sel.Selector()); err != nil {
			return err
		}
	}
}

rendered, err := doc.Render(cssparser.NewOutputFormat())
```

**How it works and pitfalls:** `AllDeclarationBlocks` recurses into `@media`, `@supports`, `@container`, and `@layer` blocks, but does not touch `@keyframes` stops (`from`, `to`, `50%`). Always inspect the error from `SetSelector` when interpolating untrusted prefixes.

## 2. Scale absolute lengths and rewrite asset URLs

**Goal:** Double all absolute CSS lengths (such as `px` and `pt`) while leaving relative units (`%`, `em`) and color components untouched, and rewrite relative asset URLs onto a CDN host.

```go
doc, err := cssparser.Parse(`
.hero {
  width: 200px;
  padding: 5%;
  color: rgb(10, 20, 30);
  background-image: url("/assets/hero.png");
}
`)
if err != nil {
	return err
}

for _, val := range doc.AllValues(nil, "", false) {
	switch v := val.(type) {
	case *cssparser.Size:
		if v.IsSize() && !v.IsRelative() {
			v.SetSize(v.Size() * 2)
		}
	case *cssparser.URL:
		if strings.HasPrefix(v.URL().String(), "/assets/") {
			v.SetURL(cssparser.NewCSSString("https://cdn.example.com" + v.URL().String()))
		}
	}
}

rendered, err := doc.Render(cssparser.NewCompactOutputFormat())
```

**How it works and pitfalls:** Checking `v.IsSize() && !v.IsRelative()` skips angles (`deg`), durations (`ms`), frequencies (`Hz`), color channels, percentages, and unitless numbers. Pass `true` as the third argument to `AllValues` if you also want to traverse arguments inside functions such as `linear-gradient(...)` or `calc(...)`.

## 3. Strip unwanted property groups and minify

**Goal:** Remove all `font` / `font-*` and `cursor` declarations across every rule set in a stylesheet (including `@font-face` and nested media queries) and output compact CSS.

```go
doc, err := cssparser.Parse(`
@font-face { font-family: "Example Sans"; src: url("https://example.com/a.woff2"); }
.btn { font: bold 14px/1.2 sans-serif; font-size: 16px; cursor: pointer; color: #111; }
`)
if err != nil {
	return err
}

for _, rs := range doc.AllRuleSets() {
	rs.RemoveMatchingDeclarations("font-")
	rs.RemoveMatchingDeclarations("cursor")
}

rendered, err := doc.Render(cssparser.NewCompactOutputFormat())
```

**How it works and pitfalls:** A trailing `-` in `RemoveMatchingDeclarations("font-")` removes both prefixed properties (`font-family`, `font-size`) and the base shorthand property (`font`).

## 4. Minify uploaded CSS in a Laravel for Go route

**Goal:** Accept a CSS POST body or multipart upload inside a `go.laravel.com` route with strict size and nesting caps, and return minified CSS with safe response headers.

**Setup:** Register `laravelcssparser.New(...)` in `laravel.Options.Packages`.

```go
r.Post("/css/minify", func(req *web.Request) *web.Response {
	doc, err := laravelcssparser.ParseRequest(req)
	if err != nil {
		res := web.Text(err.Error())
		res.Status = http.StatusBadRequest
		return res
	}
	res, err := laravelcssparser.From(req).Response(doc, cssparser.NewCompactOutputFormat())
	if err != nil {
		return web.Fail(err)
	}
	return res
})
```

**How it works and pitfalls:** `ParseRequest` bounds request reads to `Config.MaxBodyBytes` (default 1 MiB) before parsing, and `Response` sets `Content-Type: text/css; charset=utf-8` and `X-Content-Type-Options: nosniff`. See [Security](security.md) before serving untrusted CSS to browsers.
