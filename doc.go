// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

// Package swago implements WebAPI documentation extension.
//
// The Swago extension provides the RESTful API documentation based on
// OpenAPI specification to adapt the IoC mode. It's the go language
// implementation of the famous Swagger.
//
// # Requirement
//
// The metadata of the endpoint must contain an instance with key
// '__api_explorer_settings', which must be an instance of the
// IApiExplorerSettings interface.
//
// # Configure and register to the DI container
//
// Use the AddSwaggerGen to configure options and register in DI container,
// Register swagger middleware to HTTP pipeline by UseSwagger:
//
//		AddSwaggerGen(func(options *SwaggerGenOptions) {
//		    // about document, parameters that can be configured multiple times.
//		    versions := []string{ "v1", "v2" }
//		    for _, version := range versions {
//		        options.SwaggerDoc(ApiInfo{
//		            Title:       "document_title",
//		            Version:     version,           # the version automatically maps to the endpoint of the document
//		            Description: "some descriptions",
//		        })
//		    }
//		    // about security
//		    options.AddSecurityDefinition(ApiSecurityScheme{
//		        Type:        "apiKey",
//		        Name:        "Authorization",
//		        In:          "header",
//		        Description: "some descriptions",
//		    })
//		}, services)
//
// # Register the middleware to the pipeline
//
// Register the UI middleware to the HTTP pipeline by the UseSwaggerUI
// method, but must be registered after the UseSwagger method.
//
//		// must be call it before the UseSwaggerUI middleware
//		UseSwagger(app)
//
//		// must be call it after the UseSwagger middleware
//		UseSwaggerUI(func(options *SwaggerUIOptions) {
//		    // configure prefix for JSON document grouping name
//		    options.SwaggerEndpoint("open api", app)
//
// # Swagger-UI
//
// The swaggerUI part in the package was directly used swagger-ui-dist
// @4.15.5(Copyright 2020-2021 SmartBear Software Inc.).
//
// # CoreObject
//
// IApiExplorerSettings
package swago
// @ Create by 2025-2-13