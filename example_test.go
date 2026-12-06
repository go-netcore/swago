package swago_test

import (
	"fmt"

	"github.com/go-netcore/core"
	"github.com/go-netcore/ginject"
	"github.com/go-netcore/options"
	"github.com/go-netcore/swago"
)

func ExampleAddSwaggerGen() {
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
	// Output: true
}
