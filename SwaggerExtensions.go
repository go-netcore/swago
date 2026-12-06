// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package swago

import (
	"strings"

	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/core"
	"github.com/go-netcore/ginject"
	"github.com/go-netcore/options"
	"github.com/go-netcore/swago/internal"
)

type SwaggerUIOptions = internal.SwaggerUIOptions

// AddSwaggerGen registers components of swagger to the DI container.
func AddSwaggerGen(configure func(options *SwaggerGenOptions), services ginject.IServiceCollection) {
	if services == nil {
		panic("swagger service collection cannot be nil")
	}
	if configure == nil {
		configure = func(options *SwaggerGenOptions) {
			options.SwaggerDoc(ApiInfo{
				Title:       __default_title,
				Version:     __default_version,
				Description: "Default document, not configured by user",
			})
		}
	}
	options.Configure(configure, services)
	services.TryAdd(core.TypeOf[*swaggerApiDocumentBuilder](), core.TypeOf[*swaggerApiDocumentBuilder](), ginject.Singleton)
}

// UseSwagger registers the JSON document middleware. It must be registered
// before UseSwaggerUI.
func UseSwagger(app http.IApplicationBuilder) {
	if app == nil {
		panic("swagger application builder cannot be nil")
	}
	uiOptions := core.New[*SwaggerUIOptions]()
	for _, document := range swaggerDocuments(app) {
		uiOptions.SwaggerEndpoint(document.Version, document.Title+"-"+document.Version)
	}
	UseSwaggerWithOptions(uiOptions, app)
}

// UseSwaggerWithOptions registers the JSON document middleware with caller
// supplied UI options. The caller is responsible for adding every document
// version with SwaggerEndpoint before registering the middleware.
func UseSwaggerWithOptions(uiOptions *SwaggerUIOptions, app http.IApplicationBuilder) {
	if app == nil {
		panic("swagger application builder cannot be nil")
	}
	if uiOptions == nil {
		panic("swagger UI options cannot be nil")
	}
	app.UseMiddleware(&swaggerMiddleware{}, uiOptions)
}

func swaggerDocuments(app http.IApplicationBuilder) []ApiInfo {
	docs := ginject.GetRequiredService[options.IOptions[*SwaggerGenOptions]](app.ApplicationServices().Get())
	if docs == nil || docs.Value() == nil {
		panic("swagger options are unavailable; call AddSwaggerGen first")
	}
	return docs.Value().documents()
}

// UseSwaggerUI registers the Swagger UI middleware. It must be registered after
// UseSwagger.
//
// The prefix argument is a display-name prefix used in the document selector; it
// does not change the JSON route prefix. Use UseSwaggerWithOptions and
// UseSwaggerUIWithOptions with the same SwaggerUIOptions to customize RoutePreFix.
func UseSwaggerUI(prefix string, app http.IApplicationBuilder) {
	if app == nil {
		panic("swagger application builder cannot be nil")
	}
	prefix = strings.TrimSpace(prefix)
	uiOptions := core.New[*SwaggerUIOptions]()
	for _, document := range swaggerDocuments(app) {
		name := document.Version
		if prefix != "" {
			name = prefix + "-" + document.Version
		}
		uiOptions.SwaggerEndpoint(document.Version, name)
	}
	UseSwaggerUIWithOptions(uiOptions, app)
}

// UseSwaggerUIWithOptions registers the Swagger UI middleware with caller
// supplied UI options. Use the same RoutePreFix and endpoints as
// UseSwaggerWithOptions.
func UseSwaggerUIWithOptions(uiOptions *SwaggerUIOptions, app http.IApplicationBuilder) {
	if app == nil {
		panic("swagger application builder cannot be nil")
	}
	if uiOptions == nil {
		panic("swagger UI options cannot be nil")
	}
	app.UseMiddleware(&swaggerUIMiddleware{}, uiOptions)
}
