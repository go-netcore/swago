// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package swago

import (
	"strings"

	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/abs/http/features"
	"github.com/go-netcore/abs/http/methods"
	absrouting "github.com/go-netcore/abs/routing"
	"github.com/go-netcore/core/threading"
	"github.com/go-netcore/routing"
	"github.com/go-netcore/swago/internal"
)

type swaggerMiddleware struct {
	_options *SwaggerUIOptions
	_urls    map[string]*internal.UrlDescriptor
	_docs    *swaggerApiDocumentBuilder
}

func (t *swaggerMiddleware) Ctor() {
	t._urls = make(map[string]*internal.UrlDescriptor)
}

func (t *swaggerMiddleware) Ctor_(generator *swaggerApiDocumentBuilder, options *SwaggerUIOptions) {
	if generator == nil {
		panic("swagger document builder cannot be nil")
	}
	if options == nil {
		panic("swagger UI options cannot be nil")
	}
	t.Ctor()
	t._docs = generator
	t._options = options
	for _, descriptor := range options.Urls() {
		if descriptor == nil {
			continue
		}
		t._urls[strings.ToLower(descriptor.Url)] = descriptor
	}
}

func (t *swaggerMiddleware) InvokeAsync(ctx http.IHttpContext, next http.RequestHandler) threading.Task {
	if ctx == nil || ctx.Request() == nil {
		return threading.CompletedTask()
	}
	descriptor, matched := t._urls[strings.ToLower(strings.TrimSpace(swaggerRequestPath(ctx)))]
	if !matched {
		if next == nil {
			return threading.CompletedTask()
		}
		return next(ctx)
	}

	feature := internal.SwaggerDocumentFeature{Version: descriptor.Version}
	if routingContext, ok := ctx.(absrouting.IHttpContext); ok {
		if ctx.Features() != nil {
			features.Set[internal.SwaggerDocumentFeature](feature, ctx.Features())
		}
		endpoint := &routing.Endpoint{}
		endpoint.Ctor_(descriptor.Name, t.JsonFileRequestHandler)
		routingContext.SetEndPoint(endpoint)
		if next == nil {
			return threading.CompletedTask()
		}
		return next(ctx)
	}
	return t.writeDocument(ctx, feature.Version)
}

// swaggerRequestPath 返回保持百分号转义的请求路径。文档版本的 URL 由
// url.PathEscape 生成，而 Request.Path 是解码后的路径；版本中包含 '/' 等
// 保留字符时，两者不能直接比较，否则 UI 生成的合法链接会得到 404。
func swaggerRequestPath(context http.IHttpContext) string {
	if context == nil || context.Request() == nil {
		return ""
	}
	if value := context.Request().Url().Get(); value != nil {
		if escaped := value.EscapedPath(); escaped != "" {
			return escaped
		}
	}
	return context.Request().Path().Get()
}

func (t *swaggerMiddleware) JsonFileRequestHandler(context http.IHttpContext) threading.Task {
	if context == nil || context.Request() == nil {
		return threading.CompletedTask()
	}
	version := ""
	if context.Features() != nil {
		version = features.Get[internal.SwaggerDocumentFeature](context.Features()).Version
	}
	return t.writeDocument(context, version)
}

func (t *swaggerMiddleware) writeDocument(context http.IHttpContext, version string) threading.Task {
	if t._docs == nil {
		return writeSwaggerResponse(context, 500, "text/plain", "utf-8", "no-store", []byte("swagger document builder is unavailable"))
	}
	method := context.Request().Method().Get()
	if method != methods.GET && method != methods.HEAD {
		context.Response().Headers().Set("Allow", "GET, HEAD")
		return writeSwaggerResponse(context, 405, "text/plain", "utf-8", "no-store", []byte("method not allowed"))
	}
	document, ok := t._docs.Build()[version]
	if !ok || strings.TrimSpace(document) == "" {
		return writeSwaggerResponse(context, 404, "application/json", "utf-8", "no-store", []byte(`{"error":"swagger document not found"}`))
	}
	return writeSwaggerResponse(context, 200, "application/json", "utf-8", "no-cache", []byte(document))
}
