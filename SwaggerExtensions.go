// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package swago

import (
	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/core"
	"github.com/go-netcore/ginject"
	"github.com/go-netcore/options"
	"github.com/go-netcore/swago/internal"
)

type SwaggerUIOptions = internal.SwaggerUIOptions

// AddSwaggerGen register components of swagger to DI container.
func AddSwaggerGen(configure func(options *SwaggerGenOptions), services ginject.IServiceCollection) {
	if configure == nil {
		configure = func(options *SwaggerGenOptions) {
			options.SwaggerDoc(ApiInfo{
				Title:       "Swagger document",
				Version:     "v1",
				Description: "Default document, not configured by user",
			})
		}
	} else {
		options.Configure(configure, services)
	}
	ginject.AddSingleton[*swaggerApiDocumentBuilder, *swaggerApiDocumentBuilder](services)
}

// UseSwagger register middleware of swagger to HTTP pipeline.
//
// This method must be registered before UseSwaggerUI.
func UseSwagger(app http.IApplicationBuilder) {
	docs := ginject.GetRequiredService[options.IOptions[*SwaggerGenOptions]](app.ApplicationServices().Get())
	options := core.New[*SwaggerUIOptions]()
	for _, v := range docs.Value()._info {
		options.SwaggerEndpoint(v.Version, v.Title + "-" + v.Version)
	}
	app.UseMiddleware(&swaggerMiddleware{}, options)
}

// UseSwaggerUI register UI endpoints of swagger to HTTP pipeline.
//
// This method must be registered after UseSwagger.
func UseSwaggerUI(prefix string, app http.IApplicationBuilder) {
	docs := ginject.GetRequiredService[options.IOptions[*SwaggerGenOptions]](app.ApplicationServices().Get())
	options := core.New[*SwaggerUIOptions]()
	for _, v := range docs.Value()._info {
		options.SwaggerEndpoint(v.Version, prefix + "-" + v.Version)
	}
	app.UseMiddleware(&swaggerUIMiddleware{}, options)
	//logger := ginject.GetRequiredService[logging.ILogger](app.ApplicationServices().Get())
	//logger.Log(logging.FRAMEWORK, "%c[1;40;33mswagger home page: %s%c[0m", 0x1b, "/swagger/index.html", 0x1b)
	//logger.Log(logging.FRAMEWORK, "%c[1;40;33mswagger json document: %s%c[0m", 0x1b, options.Value().Url().Url, 0x1b)
}
