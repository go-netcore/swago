// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package swago

import (
	"fmt"
	"strings"
	"sync"
)

const (
	__default_title       = "Swagger document"
	__default_version     = "v1"
	__default_description = "Swagger document"
)

// SwaggerGenOptions contains OpenAPI document metadata and the optional
// security scheme used by generated operations. It is safe to read while the
// application pipeline is serving requests after configuration has completed.
type SwaggerGenOptions struct {
	_locker   sync.RWMutex
	_info     []ApiInfo
	_security ApiSecurityScheme
}

func (t *SwaggerGenOptions) Ctor() {
	t._info = nil
}

// SwaggerDoc adds a document version. Registering the same version again
// replaces the previous definition instead of emitting duplicate documents.
// Document routes are matched case-insensitively, so versions that differ only
// by case are rejected rather than silently sharing the same JSON URL.
func (t *SwaggerGenOptions) SwaggerDoc(info ApiInfo) {
	info.Title = strings.TrimSpace(info.Title)
	if info.Title == "" {
		info.Title = __default_title
	}
	info.Version = strings.TrimSpace(info.Version)
	if info.Version == "" {
		info.Version = __default_version
	}
	info.Description = strings.TrimSpace(info.Description)
	if info.Description == "" {
		info.Description = __default_description
	}

	t._locker.Lock()
	defer t._locker.Unlock()
	for index := range t._info {
		if t._info[index].Version == info.Version {
			t._info[index] = info
			return
		}
		if strings.EqualFold(t._info[index].Version, info.Version) {
			panic(fmt.Sprintf("swagger document versions %q and %q differ only by case; routes are matched case-insensitively", t._info[index].Version, info.Version))
		}
	}
	t._info = append(t._info, info)
}

func (t *SwaggerGenOptions) AddSecurityDefinition(scheme ApiSecurityScheme) {
	scheme.Type = strings.TrimSpace(scheme.Type)
	scheme.Name = strings.TrimSpace(scheme.Name)
	scheme.Description = strings.TrimSpace(scheme.Description)
	t._locker.Lock()
	t._security = scheme
	t._locker.Unlock()
}

func (t *SwaggerGenOptions) documents() []ApiInfo {
	t._locker.RLock()
	defer t._locker.RUnlock()
	if len(t._info) == 0 {
		return []ApiInfo{{
			Title:       __default_title,
			Version:     __default_version,
			Description: __default_description,
		}}
	}
	return append([]ApiInfo(nil), t._info...)
}

func (t *SwaggerGenOptions) security() (ApiSecurityScheme, bool) {
	t._locker.RLock()
	defer t._locker.RUnlock()
	return t._security, t._security.Type != ""
}
