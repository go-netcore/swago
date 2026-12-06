// Copyright (c) 2025 18lii. All rights reserved.
// Use of this source code is governed by the Apache License 2.0
// that can be found in the LICENSE file.

// Package swago generates OpenAPI 3.0 documents and serves Swagger UI for
// GO-NETCORE applications.
//
// The package reads endpoint metadata from the routing data source, builds one
// JSON document per configured version, and exposes that document together with
// embedded Swagger UI assets through HTTP middleware. It does not listen on TCP,
// execute authentication or authorization policies, or replace the host
// application.
//
// # Requirements
//
// Go 1.21 or later, github.com/go-netcore/abs v1.0.2 or a compatible version,
// github.com/go-netcore/core v1.0.2 or a compatible version,
// github.com/go-netcore/ginject v1.0.1 or a compatible version,
// github.com/go-netcore/options v1.0.1 or a compatible version, and
// github.com/go-netcore/routing v1.0.1 or a compatible version are required.
// A host such as ghost, banality, http, or a custom implementation supplies the
// HTTP pipeline and endpoint data source.
//
// Endpoints included in a document must contain the
// "__api_explorer_settings" metadata key, and the value must implement
// IApiExplorerSettings. MVC and compatible modules write this metadata during
// route registration.
//
// # Registration
//
// Register document options before building the service provider:
//
//	services := core.New[*ginject.ServiceCollection]()
//	swago.AddSwaggerGen(func(options *swago.SwaggerGenOptions) {
//		options.SwaggerDoc(swago.ApiInfo{
//			Title:       "Example API",
//			Version:     "v1",
//			Description: "Example OpenAPI document",
//		})
//	}, services)
//
// AddSwaggerGen must be called before the service provider is built. Calling it
// with a nil configure function registers a default v1 document. Registering the
// same version again replaces the prior definition; versions that differ only by
// case are rejected because document routes are matched case-insensitively.
//
// # Middleware
//
// Register the JSON document middleware before the UI middleware:
//
//	swago.UseSwagger(app)
//	swago.UseSwaggerUI("open api", app)
//
// The default JSON route is /swagger/v1/swagger.json and the default UI entry is
// /swagger/. The prefix argument to UseSwaggerUI is a document-selector display
// prefix; it does not change the JSON route prefix.
//
// To customize routing, configure one SwaggerUIOptions and pass it to both
// UseSwaggerWithOptions and UseSwaggerUIWithOptions:
//
//	ui := core.New[*swago.SwaggerUIOptions]()
//	ui.RoutePreFix = "/docs"
//	ui.SwaggerEndpoint("v1", "API v1")
//	swago.UseSwaggerWithOptions(ui, app)
//	swago.UseSwaggerUIWithOptions(ui, app)
//
// Both middleware support GET and HEAD. Requests for a bare non-root prefix are
// redirected with HTTP 308 to the trailing-slash UI path, and unsupported
// methods receive 405 with an Allow header.
//
// # Document generation
//
// SwaggerGenOptions.SwaggerDoc registers document versions. IApiExplorerSettings
// supplies the endpoint display name, parameter and return types, document
// group, whether the endpoint is ignored, and authorization metadata.
// IApiExplorerSettings.ApiExplorerSettings returns the group name and ignore
// flag. A single configured document also includes endpoints with an empty group
// name.
//
// The generator merges methods that share a path, including PATCH. It uses the
// json, form, from, and required field tags to emit query parameters and JSON
// request-body schemas. Schema generation covers primitives, pointers, slices,
// arrays, maps, structures, recursive references, and component $ref values.
// Successful responses use the declared return type, while 401 and 403 responses
// have fixed descriptions.
//
// # Security
//
// SwaggerGenOptions.AddSecurityDefinition configures one ApiSecurityScheme. An
// operation receives a security requirement only when its AuthorizationType is
// non-zero and a scheme is configured. The current OpenAPI generator uses the
// fixed oauth2 scheme key. Security metadata does not perform token validation,
// authentication, or authorization; those responsibilities belong to the host,
// security, and routing modules.
//
// # Lifecycle and concurrency
//
// Finish all document and UI option configuration before building the service
// provider and starting the host. Treat SwaggerGenOptions, SwaggerUIOptions, and
// their contained values as read-only after startup. The first document request
// builds all configured versions once and returns a JSON string snapshot for the
// process lifetime; runtime endpoint additions do not refresh the documents. The
// UI index is rendered when the middleware is constructed, and embedded assets
// are served read-only from embed.FS.
//
// # Current limitations
//
// Documents require IApiExplorerSettings metadata; ordinary handlers are not
// inferred. Request bodies are emitted only as application/json, without
// separate form, multipart, or file-upload schemas. Route parameters, request
// headers, cookies, response headers, and full OpenAPI validation keywords are
// not modeled. Only one security scheme is supported, with the fixed oauth2 key
// and no detailed OAuth2 flows. Generated documents do not hot-reload, and UI
// assets are not precompressed or served with ETags. Complex generics, embedded
// fields, and interface implementations may require additional schema detail.
//
// # Core Objects
//
//	ApiInfo
//	ApiSecurityScheme
//	IApiExplorerSettings
//	SwaggerGenOptions
//	SwaggerUIOptions
//	AddSwaggerGen
//	UseSwagger
//	UseSwaggerUI
package swago
