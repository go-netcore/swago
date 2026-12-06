// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package swago

type SecurityKeyLocation string

const (
	Query  SecurityKeyLocation = "query"
	Header SecurityKeyLocation = "header"
)

type ApiSecurityScheme struct {
	Type        string              `json:"type"`
	Name        string              `json:"name"`
	In          SecurityKeyLocation `json:"in"`
	Description string              `json:"description"`
}
