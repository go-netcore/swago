// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package swago

type apiDocument struct {
	Openapi    string                               `json:"openapi"`
	Info       ApiInfo                              `json:"info"`
	Paths      map[string]map[string]map[string]any `json:"paths"`
	Components components                           `json:"components"`
}

func (t *apiDocument) Ctor() {
	t.Openapi = "3.0.1"
	t.Paths = make(map[string]map[string]map[string]any)
}

func (t *apiDocument) Ctor_(info ApiInfo) {
	t.Ctor()
	t.Openapi = "3.0.1"
	t.Info = info
}

type pathDescription struct {
	Tags    []string `json:"tags"`
	Summary string   `json:"summary"`
	Responses map[string]responseDescription `json:"responses"`
	Security  []map[string][]any             `json:"security"`
}

func (t *pathDescription) Ctor() {
	t.Responses = make(map[string]responseDescription)
	security := make(map[string][]any)
	security["oauth2"] = make([]any, 0)
	t.Security = []map[string][]any{security}

}

func (t *pathDescription) Ctor_(tags []string, summary string, body *requestBody) {
	t.Ctor()
	t.Tags = tags
	t.Summary = summary
	//t.RequestBody = *body
}

type requestBody struct {
	Content map[string]map[string]map[string]string `json:"content"`
}

func (t *requestBody) Ctor() {
	t.Content = make(map[string]map[string]map[string]string)
}

type responseDescription struct {
	Description string                                  `json:"description"`
	Content     map[string]map[string]map[string]string `json:"content"`
}

func (t *responseDescription) Ctor() {}

func (t *responseDescription) Ctor_(n string) {
	t.Description = n
}

type components struct {
	Schemas         map[string]schemaDescription `json:"schemas"`
	SecuritySchemes map[string]ApiSecurityScheme `json:"securitySchemes"`
}

func (t *components) Ctor() {
	t.Schemas = make(map[string]schemaDescription)
	t.SecuritySchemes = make(map[string]ApiSecurityScheme)
}

type schemaDescription struct {
	Type                 string         `json:"type"`
	Required			 []string		`json:"required"`
	Properties           map[string]any `json:"properties"`
	AdditionalProperties bool           `json:"additionalProperties"`
}

func (t *schemaDescription) Ctor() {
	t.Properties = make(map[string]any)
}

type property struct {
	Type     string `json:"type"`
	nullable bool   `json:"nullable"`
}
