// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package swago

import (
	"github.com/go-netcore/abs/http/features"
	"github.com/go-netcore/routing"
	"github.com/go-netcore/swago/internal"
	"strings"
)
import (
	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/threading"
)
import routing2 "github.com/go-netcore/abs/routing"

type swaggerMiddleware struct {
	_options	*SwaggerUIOptions
	_urls		map[string]*internal.UrlDescriptor
	_docs		*swaggerApiDocumentBuilder
}

func (t *swaggerMiddleware) Ctor() {
	t._urls = make(map[string]*internal.UrlDescriptor)
}

func (t *swaggerMiddleware) Ctor_(generator *swaggerApiDocumentBuilder, options *SwaggerUIOptions) {
	t.Ctor()
	t._docs = generator
	t._options = options
	for _, v := range options.Urls() {
		t._urls[v.Url] = v
	}
}

func (t *swaggerMiddleware) InvokeAsync(ctx http.IHttpContext, next http.RequestHandler) threading.Task {
	if context, ok := ctx.(routing2.IHttpContext); ok {
		if k, o := t._urls[strings.ToLower(context.Request().Path().Get())]; o {
			features.Set[internal.SwaggerDocumentFeature](internal.SwaggerDocumentFeature{ Version: k.Version }, context.Features())
			context.SetEndPoint(core.New[*routing.Endpoint](k.Name, t.JsonFileRequestHandler))
			context.Features().Set(core.TypeOf[internal.SwaggerDocumentFeature](), internal.SwaggerDocumentFeature{ Version: k.Version })
		}
	}
	return next(ctx)
}

func (t *swaggerMiddleware) JsonFileRequestHandler(context http.IHttpContext) threading.Task {
	return context.Response().WriteAsync(t._docs.Build()[features.Get[internal.SwaggerDocumentFeature](context.Features()).Version], "text/json", "utf-8", nil)
}