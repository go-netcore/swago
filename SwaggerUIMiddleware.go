// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package swago

import (
	"embed"
	"encoding/json"
	"html"
	"path"
	"strings"

	"github.com/go-netcore/core"

	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/abs/http/methods"
	"github.com/go-netcore/core/threading"
	"github.com/go-netcore/swago/internal"
)

//go:embed internal/index.html
var index_html string

//go:embed internal/swagger-ui-dist/*
var files embed.FS

type swaggerUIMiddleware struct {
	_prefix      string
	_index       []byte
	_urls        map[string]struct{}
	_contentType map[string]string
}

func (t *swaggerUIMiddleware) Ctor() {
	t._urls = make(map[string]struct{})
	t._contentType = map[string]string{
		".js":    "text/javascript",
		".css":   "text/css",
		".html":  "text/html",
		".png":   "image/png",
		".jpg":   "image/jpeg",
		".jpeg":  "image/jpeg",
		".svg":   "image/svg+xml",
		".ico":   "image/x-icon",
		".json":  "application/json",
		".woff":  "font/woff",
		".woff2": "font/woff2",
	}
}

func (t *swaggerUIMiddleware) CtorDefault(options *SwaggerUIOptions) {
	if options == nil {
		panic("swagger UI options cannot be nil")
	}
	t.Ctor()
	t._prefix = options.NormalizedRoutePrefix()
	urls := options.Urls()
	for _, descriptor := range urls {
		if descriptor == nil {
			continue
		}
		t._urls[strings.ToLower(descriptor.Url)] = struct{}{}
	}
	t._index = renderSwaggerIndex(options.DocumentTitle, urls)
}

func renderSwaggerIndex(title string, urls []*internal.UrlDescriptor) []byte {
	title = strings.TrimSpace(title)
	if title == "" {
		title = "Swagger UI"
	}
	config := core.New[*internal.ConfigObject](urls)
	configJSON, err := json.Marshal(config)
	if err != nil {
		configJSON = []byte(`{"urls":[]}`)
	}
	configLiteral, _ := json.Marshal(string(configJSON))
	oauthLiteral, _ := json.Marshal("{}")

	return []byte(strings.NewReplacer(
		"%(DocumentTitle)", html.EscapeString(title),
		"%(ConfigObject)", string(configLiteral),
		"%(OAuthConfigObject)", string(oauthLiteral),
	).Replace(index_html))
}

func (t *swaggerUIMiddleware) InvokeAsync(context http.IHttpContext, next http.RequestHandler) threading.Task {
	if context == nil || context.Request() == nil {
		return threading.CompletedTask()
	}
	requestPath := context.Request().Path().Get()
	if t.isIndexPath(requestPath) {
		if !isGetOrHead(context) {
			return methodNotAllowed(context)
		}
		if t._prefix != "/" && requestPath == t._prefix {
			location := t._prefix + "/"
			if query := context.Request().QueryString(); query != "" {
				location += "?" + query
			}
			return writeSwaggerRedirect(context, location)
		}
		return writeSwaggerResponse(context, 200, "text/html", "utf-8", "no-store", t._index)
	}
	if _, ok := t._urls[strings.ToLower(swaggerRequestPath(context))]; ok {
		if next == nil {
			return threading.CompletedTask()
		}
		return next(context)
	}
	if name, ok := t.assetName(requestPath); ok {
		if !isGetOrHead(context) {
			return methodNotAllowed(context)
		}
		content, err := files.ReadFile("internal/swagger-ui-dist/" + name)
		if err != nil {
			return writeSwaggerResponse(context, 404, "text/plain", "utf-8", "no-store", []byte("swagger asset not found"))
		}
		contentType := t._contentType[strings.ToLower(path.Ext(name))]
		if contentType == "" {
			contentType = "application/octet-stream"
		}
		charset := ""
		if strings.HasPrefix(contentType, "text/") || contentType == "application/json" || contentType == "image/svg+xml" {
			charset = "utf-8"
		}
		return writeSwaggerResponse(context, 200, contentType, charset, "public, max-age=3600", content)
	}
	if t.isUnderPrefix(requestPath) {
		if next == nil {
			return threading.CompletedTask()
		}
		return writeSwaggerResponse(context, 404, "text/plain", "utf-8", "no-store", []byte("swagger resource not found"))
	}
	if next == nil {
		return threading.CompletedTask()
	}
	return next(context)
}

func (t *swaggerUIMiddleware) isIndexPath(requestPath string) bool {
	if t._prefix == "/" {
		return requestPath == "/" || requestPath == "/index.html"
	}
	return requestPath == t._prefix || requestPath == t._prefix+"/" || requestPath == t._prefix+"/index.html"
}

func (t *swaggerUIMiddleware) assetName(requestPath string) (string, bool) {
	if t._prefix == "/" {
		if !strings.HasPrefix(requestPath, "/") {
			return "", false
		}
		name := strings.TrimPrefix(requestPath, "/")
		return name, name != "" && !strings.Contains(name, "/")
	}
	prefix := t._prefix + "/"
	if !strings.HasPrefix(requestPath, prefix) {
		return "", false
	}
	name := strings.TrimPrefix(requestPath, prefix)
	return name, name != "" && !strings.Contains(name, "/")
}

func (t *swaggerUIMiddleware) isUnderPrefix(requestPath string) bool {
	if t._prefix == "/" {
		return true
	}
	return requestPath == t._prefix || strings.HasPrefix(requestPath, t._prefix+"/")
}

func isGetOrHead(context http.IHttpContext) bool {
	method := context.Request().Method().Get()
	return method == methods.GET || method == methods.HEAD
}

func methodNotAllowed(context http.IHttpContext) threading.Task {
	context.Response().Headers().Set("Allow", "GET, HEAD")
	return writeSwaggerResponse(context, 405, "text/plain", "utf-8", "no-store", []byte("method not allowed"))
}
