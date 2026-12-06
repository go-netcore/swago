// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package internal

import "github.com/go-netcore/core"

type UrlDescriptor struct {
	Url  	string `json:"url"`
	Name 	string `json:"name"`
	Version string `json:"omitempty"`
}

func (t *UrlDescriptor) Ctor() {}

func (t *UrlDescriptor) CompareTo(target *UrlDescriptor) int {
	if t.Name == target.Name {
		return 0
	}
	return -1
}

func (t *UrlDescriptor) ToString() string {
	return t.Name
}
func (t *UrlDescriptor) GetHashCode() uint32 {
	return core.GetType(t).GetHashCode()
}
