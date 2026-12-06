// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package swago

const(
	__default_title = "Swagger document"
	__default_version = "all"
	__default_description = "Swagger document"
)

type SwaggerGenOptions struct {
	_info     []ApiInfo
	_security ApiSecurityScheme
}

func (t *SwaggerGenOptions) Ctor() {
	t._info = []ApiInfo{{ __default_title, __default_version, __default_description + " - " + __default_version }}
}

func (t *SwaggerGenOptions) SwaggerDoc(info ApiInfo) {
	if info.Title == "" {
		info.Title = __default_title
	}
	if info.Version == "" {
		info.Version = __default_version
	}
	if info.Description == "" {
		info.Description = __default_description
	}
	info.Description = info.Description + "-" + info.Version
	t._info = append(t._info, info)
}

func (t *SwaggerGenOptions) AddSecurityDefinition(scheme ApiSecurityScheme) {
	t._security = scheme
}
