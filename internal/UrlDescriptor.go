// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package internal

import "strings"

type UrlDescriptor struct {
	Url     string `json:"url"`
	Name    string `json:"name"`
	Version string `json:"version,omitempty"`
}

func (t *UrlDescriptor) Ctor() {}

func (t *UrlDescriptor) CompareTo(target *UrlDescriptor) int {
	if t == target {
		return 0
	}
	if t == nil {
		return -1
	}
	if target == nil {
		return 1
	}
	if compared := strings.Compare(t.Url, target.Url); compared != 0 {
		return compared
	}
	if compared := strings.Compare(t.Name, target.Name); compared != 0 {
		return compared
	}
	return strings.Compare(t.Version, target.Version)
}

func (t *UrlDescriptor) ToString() string {
	return t.Name
}
func (t *UrlDescriptor) GetHashCode() uint32 {
	if t == nil {
		return 0
	}
	const offset32 = 2166136261
	const prime32 = 16777619
	hash := uint32(offset32)
	for _, value := range []string{t.Url, t.Name, t.Version} {
		for index := 0; index < len(value); index++ {
			hash ^= uint32(value[index])
			hash *= prime32
		}
		hash ^= 0
		hash *= prime32
	}
	return hash
}
