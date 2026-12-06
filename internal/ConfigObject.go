// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package internal

type ConfigObject struct {
	Urls                     []*UrlDescriptor `json:"urls"`
	DefaultModelsExpandDepth int              `json:"defaultModelsExpandDepth"`
	DefaultModelExpandDepth  int              `json:"defaultModelExpandDepth"`
}

func (t *ConfigObject) Ctor() {
	t.DefaultModelsExpandDepth = 1
	t.DefaultModelExpandDepth = 1
	t.Urls = make([]*UrlDescriptor, 0)
}

func (t *ConfigObject) Ctor_(urls []*UrlDescriptor) {
	t.Ctor()
	t.Urls = append([]*UrlDescriptor(nil), urls...)
}
