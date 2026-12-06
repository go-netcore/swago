# GO-NETCORE SWAGO

[![Go Reference](https://pkg.go.dev/badge/github.com/go-netcore/swago.svg)](https://pkg.go.dev/github.com/go-netcore/swago)
[![Go 1.21+](https://img.shields.io/badge/Go-1.21%2B-00ADD8?logo=go&style=flat-square)](https://go.dev/dl/)
[![Apache-2.0 License](https://img.shields.io/badge/license-Apache--2.0-blue.svg?style=flat-square)](LICENSE)
[![Latest Tag](https://img.shields.io/github/v/tag/go-netcore/swago.svg?style=flat-square)](https://github.com/go-netcore/swago/tags)

<div align="left">

[中文](README.md) | English

</div>

`swago` provides OpenAPI 3.0 JSON document generation and Swagger UI static assets
for GO-NETCORE. It reads `IApiExplorerSettings` metadata from `routing` endpoint
data sources, generates one JSON document per configured version, and serves the
Swagger UI and document routes through middleware.

The module depends on `routing`, `http`, and dependency injection. It does not
listen on TCP, authenticate requests, execute MVC actions, or replace the host
application.

## Requirements

- Go 1.21 or later.
- `github.com/go-netcore/abs v1.0.2` or a compatible version.
- `github.com/go-netcore/core v1.0.2` or a compatible version.
- `github.com/go-netcore/ginject v1.0.1` or a compatible version.
- `github.com/go-netcore/options v1.0.1` or a compatible version.
- `github.com/go-netcore/routing v1.0.1` or a compatible version.
- A runtime host such as `ghost`, `banality`, `http`, or a custom implementation.

Documented endpoints must contain `__api_explorer_settings` metadata whose value
implements `swago.IApiExplorerSettings`. MVC and compatible modules write this
metadata during route registration.

## Installation

```bash
go get github.com/go-netcore/swago@latest
```

## Quick Start

The program below registers an OpenAPI document and resolves its configuration
from the dependency-injection container:

```go
package main

import (
	"fmt"

	"github.com/go-netcore/core"
	"github.com/go-netcore/ginject"
	"github.com/go-netcore/options"
	"github.com/go-netcore/swago"
)

func main() {
	services := core.New[*ginject.ServiceCollection]()
	swago.AddSwaggerGen(func(options *swago.SwaggerGenOptions) {
		options.SwaggerDoc(swago.ApiInfo{
			Title:       "Example API",
			Version:     "v1",
			Description: "Example OpenAPI document",
		})
	}, services)

	provider := services.BuildServiceProvider(nil)
	configured := ginject.GetRequiredService[options.IOptions[*swago.SwaggerGenOptions]](provider)
	fmt.Println(configured.Value() != nil)
}
```

Output:

```text
true
```

The quick start verifies document registration only. Register both middleware
below to serve Swagger UI and the JSON document.

## Host Integration

Call `AddSwaggerGen` during service configuration, then register `UseSwagger`
before `UseSwaggerUI` in the HTTP pipeline:

```go
swago.AddSwaggerGen(func(options *swago.SwaggerGenOptions) {
	options.SwaggerDoc(swago.ApiInfo{
		Title:       "Example API",
		Version:     "v1",
		Description: "Example OpenAPI document",
	})
}, services)

swago.UseSwagger(app)
swago.UseSwaggerUI("open api", app)
```

The default JSON route is `/swagger/v1/swagger.json` and the UI entry is
`/swagger/`. The first argument to `UseSwaggerUI` is a document-selector display
prefix; it does not change the JSON route prefix.

To customize the route prefix, pass the same `SwaggerUIOptions` to both
options-aware methods:

```go
ui := core.New[*swago.SwaggerUIOptions]()
ui.RoutePreFix = "/docs"
ui.SwaggerEndpoint("v1", "API v1")

swago.UseSwaggerWithOptions(ui, app)
swago.UseSwaggerUIWithOptions(ui, app)
```

An empty `RoutePreFix` falls back to `/swagger`, and document versions that
differ only by case are rejected. The middleware supports GET and HEAD, and a
bare prefix redirects with HTTP 308 to the trailing-slash UI path.

## Document Generation

- Generates one OpenAPI document for each version registered by
  `SwaggerGenOptions.SwaggerDoc`.
- Merges different HTTP methods on the same path, including PATCH operations.
- Uses `json`, `form`, `from`, and `required` field tags to emit query parameters
  and request-body schemas.
- Handles primitives, pointers, slices, arrays, maps, structures, recursive
  references, and reusable component `$ref` values.
- Emits the return schema in the `200` response and fixed `401` and `403`
  descriptions.
- Builds the document once on first use and returns a JSON string snapshot.

`IApiExplorerSettings.ApiExplorerSettings()` selects the document group. When a
single document is configured, an empty group is included in that version.
`swago` does not discover controllers or scan application code independently.

## Security

`AddSecurityDefinition` configures one OpenAPI security scheme. An operation
receives a security requirement only when its `AuthorizationType()` is non-zero
and a scheme is configured. The generator currently uses the fixed `oauth2`
scheme key:

```go
options.AddSecurityDefinition(swago.ApiSecurityScheme{
	Type:        "apiKey",
	Name:        "Authorization",
	In:          swago.Header,
	Description: "Bearer access token",
})
```

This describes OpenAPI security metadata only. It does not validate tokens or
execute authorization policies.

## Lifecycle and Concurrency

Complete `AddSwaggerGen`, `SwaggerDoc`, `AddSecurityDefinition`, and UI option
configuration before building the service provider and starting the host. Treat
all options as read-only after startup. Generated documents are cached for the
process lifetime; endpoints added at runtime do not refresh the documents. The
UI index is rendered when the middleware is constructed, and static assets are
served from `embed.FS`.

## Current Limitations

- Requires `IApiExplorerSettings` metadata; ordinary handlers are not inferred.
- Request bodies are emitted only as `application/json`; form, multipart, and
  file-upload schemas are not generated separately.
- Route parameters, request headers, cookies, response headers, and full OpenAPI
  validation keywords are not modeled.
- Supports one security scheme with the fixed `oauth2` key and no detailed OAuth2
  flow modeling.
- Document generation is cached for the process lifetime and does not hot-reload;
  UI assets are not precompressed or served with ETags.
- Complex generics, embedded-field flattening, and interface implementations may
  require caller-supplied schema detail.

## Documentation

- [API reference](https://pkg.go.dev/github.com/go-netcore/swago)
- [Guide](https://doc.go-netcore.net/swago)
- [Source repository](https://github.com/go-netcore/swago)

## License

This project is licensed under the [Apache License 2.0](LICENSE). Embedded
Swagger UI assets remain subject to
[LICENSE-of-Swagger-UI](LICENSE-of-Swagger-UI) and [NOTICE](NOTICE).
