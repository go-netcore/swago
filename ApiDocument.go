// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package swago

type apiDocument struct {
	Openapi    string                    `json:"openapi"`
	Info       ApiInfo                   `json:"info"`
	Paths      map[string]map[string]any `json:"paths"`
	Components components                `json:"components"`
}

type components struct {
	Schemas         map[string]any               `json:"schemas"`
	SecuritySchemes map[string]ApiSecurityScheme `json:"securitySchemes,omitempty"`
}
