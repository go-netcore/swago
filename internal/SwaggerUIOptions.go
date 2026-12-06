// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package internal

import (
	"fmt"
	"net/url"
	"path"
	"strings"
	"sync"
)

const (
	default_swagger_prefix  = "/swagger"
	default_swagger_url     = "/swagger/v1/swagger.json"
	default_swagger_api     = "open api"
	default_swagger_title   = "Swagger UI"
	default_swagger_version = "v1"
)

type SwaggerUIOptions struct {
	RoutePreFix   string
	DocumentTitle string

	_locker sync.RWMutex
	_urls   []*UrlDescriptor
}

func (t *SwaggerUIOptions) Ctor() {
	t.RoutePreFix = default_swagger_prefix
	t.DocumentTitle = default_swagger_title
	t._urls = nil
}

// NormalizeRoutePrefix returns a clean absolute URL prefix. An empty value
// falls back to /swagger so a forgotten configuration cannot take over the root
// route of an application.
func NormalizeRoutePrefix(prefix string) string {
	prefix = strings.TrimSpace(prefix)
	if prefix == "" {
		return default_swagger_prefix
	}
	if !strings.HasPrefix(prefix, "/") {
		prefix = "/" + prefix
	}
	prefix = path.Clean(prefix)
	if prefix == "." {
		return "/"
	}
	return prefix
}

func (t *SwaggerUIOptions) NormalizedRoutePrefix() string {
	if t == nil {
		return default_swagger_prefix
	}
	return NormalizeRoutePrefix(t.RoutePreFix)
}

// SwaggerEndpoint adds a document selector entry. Versions that differ only by
// case are rejected because the UI and JSON middleware route paths
// case-insensitively.
func (t *SwaggerUIOptions) SwaggerEndpoint(version, name string) {
	version = strings.TrimSpace(version)
	if version == "" {
		version = default_swagger_version
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = default_swagger_api
	}
	prefix := t.NormalizedRoutePrefix()
	documentURL := joinSwaggerPath(prefix, url.PathEscape(version), "swagger.json")

	t._locker.Lock()
	defer t._locker.Unlock()
	for index, descriptor := range t._urls {
		if descriptor == nil {
			continue
		}
		if descriptor.Version == version {
			t._urls[index] = &UrlDescriptor{Url: documentURL, Name: name, Version: version}
			return
		}
		if strings.EqualFold(descriptor.Version, version) {
			panic(fmt.Sprintf("swagger document versions %q and %q differ only by case; routes are matched case-insensitively", descriptor.Version, version))
		}
	}
	t._urls = append(t._urls, &UrlDescriptor{Url: documentURL, Name: name, Version: version})
}

func (t *SwaggerUIOptions) Urls() []*UrlDescriptor {
	t._locker.RLock()
	defer t._locker.RUnlock()
	if len(t._urls) == 0 {
		prefix := t.NormalizedRoutePrefix()
		fallback := default_swagger_url
		if prefix != default_swagger_prefix {
			fallback = joinSwaggerPath(prefix, default_swagger_version, "swagger.json")
		}
		return []*UrlDescriptor{{
			Url:     fallback,
			Name:    default_swagger_api,
			Version: default_swagger_version,
		}}
	}
	result := make([]*UrlDescriptor, 0, len(t._urls))
	for _, descriptor := range t._urls {
		if descriptor == nil {
			continue
		}
		copy := *descriptor
		result = append(result, &copy)
	}
	return result
}

func joinSwaggerPath(prefix string, parts ...string) string {
	joined := strings.TrimSuffix(prefix, "/")
	for _, part := range parts {
		part = strings.Trim(part, "/")
		if part == "" {
			continue
		}
		joined += "/" + part
	}
	if joined == "" {
		return "/"
	}
	return joined
}
