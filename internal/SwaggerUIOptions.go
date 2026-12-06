// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package internal

const (
	default_swagger_url string = "/swagger/all/swagger.json"
	default_swagger_api string = "open api"
)

type SwaggerUIOptions struct {
	RoutePreFix   string
	DocumentTitle string
	_urls         []*UrlDescriptor
}

func (t *SwaggerUIOptions) Ctor() {
	t.RoutePreFix = "/swagger"
	t.DocumentTitle = "Swagger UI"
	t._urls = make([]*UrlDescriptor, 0)
}

func (t *SwaggerUIOptions) SwaggerEndpoint(version, name string) {
	if name == "" {
		name = default_swagger_api
	}
	t._urls = append(t._urls, &UrlDescriptor{t.RoutePreFix + "/" + version + "/swagger.json", name, version})
}

func (t *SwaggerUIOptions) Urls() []*UrlDescriptor {
	if len(t._urls) == 0 {
		return []*UrlDescriptor{ {default_swagger_url, default_swagger_api, "v1"} }
	}
	return t._urls
}

