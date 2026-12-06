package swago

import (
	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/ginject"

)

var services ginject.IServiceCollection

func ExampleAddSwaggerGen() {
	// 'services' is instance of ginject.IServiceCollection
	// parameters that can be configured multiple times.
	AddSwaggerGen(func(options *SwaggerGenOptions) {
		// about document, parameters that can be configured multiple times.
		versions := []string{ "v1", "v2" }
		for _, version := range versions {
			options.SwaggerDoc(ApiInfo{
				Title:       "document_title",
				// the value automatically maps to the endpoint of the JSON document
				Version:     version,
				Description: "some descriptions",
			})
		}
		// about security
		options.AddSecurityDefinition(ApiSecurityScheme{
			Type:        "apiKey",
			Name:        "Authorization",
			In:          "header",		// # header or query
			Description: "some descriptions",
		})
	}, services)
}



func ExampleUseSwagger() {
	// 'app' is instance of http.IApplicationBuilder
	var app http.IApplicationBuilder

	// must be call it before UseSwaggerUI
	UseSwagger(app)
}

func ExampleUseSwaggerUI() {
	// 'app' is instance of http.IApplicationBuilder
	var app http.IApplicationBuilder

	// must be call it before UseSwaggerUI
	UseSwagger(app)

	// must be call it after UseSwagger, the parameter 'prefix' represents
	// the endpoint a prefix of .
	UseSwaggerUI("open api", app)
}