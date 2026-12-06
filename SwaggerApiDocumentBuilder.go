// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package swago

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)
import (
	"github.com/go-netcore/abs/http/methods"
	"github.com/go-netcore/abs/routing"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/logging"
	"github.com/go-netcore/options"
)

type swaggerApiDocumentBuilder struct {
	_source  routing.IEndpointDataSource
	_options *SwaggerGenOptions
	_json    map[string]string
	_logger  logging.ILogger
	_typeMap map[string]string
}

func (t *swaggerApiDocumentBuilder) Ctor() {}
func (t *swaggerApiDocumentBuilder) Ctor_(
	source routing.IEndpointDataSource,
	options options.IOptions[*SwaggerGenOptions],
	logger logging.ILogger) {
	t._source = source
	t._options = options.Value()
	t._logger = logger
	t._json = make(map[string]string)
	t._typeMap = make(map[string]string)
	t._typeMap["int"] = "integer"
	t._typeMap["int8"] = "integer"
	t._typeMap["int16"] = "integer"
	t._typeMap["int32"] = "integer"
	t._typeMap["int64"] = "integer"
	t._typeMap["bool"] = "boolean"
	t._typeMap["string"] = "string"
	t._typeMap["interface {}"] = "object"
}
func (t *swaggerApiDocumentBuilder) Build() map[string]string {
	endpoints := t._source.Endpoints()
	for _, info := range t._options._info {
		doc := core.New[*apiDocument](info)
		cs := core.New[*components]()
		cs.SecuritySchemes["oauth2"] = t._options._security
		cs.Schemas = make(map[string]schemaDescription)
		for k, v := range endpoints {
			for url, ep := range v {
				path := make(map[string]map[string]any)
				var settings IApiExplorerSettings
				if objs := ep.Metadata().Get("__api_explorer_settings"); objs != nil {
					if len(objs) > 0 {
						var ok bool
						settings, ok = objs[0].(IApiExplorerSettings)
						if !ok {
							panic("not found API explorer settings, ensure that the endpoint metadata has an instance of IApiExplorerSettings.")
						}
					}
				}
				if settings == nil { continue }
				group, ignore := settings.ApiExplorerSettings()
				if ignore || (info.Version != t._options._info[0].Version && group != info.Version) {
					continue
				}
				p := make(map[string]any)
				p["tags"] = []any{settings.DisplayName()}
				if settings.AuthorizationType() != 0 {
					p["summary"] = " (Auth)"
				}
				r1, rs1 := t.components(settings.Parameter(), cs.Schemas)
				if r1 != "" {
					cs.Schemas[r1] = rs1
				}
				switch k {
				case methods.GET, methods.DELETE:
					p["parameters"] = t.parameters(settings.Parameter(), false)
					break
				case methods.POST, methods.PUT:
					p["parameters"] = t.parameters(settings.Parameter(), true)
					content := make(map[string]any)
					content["application/json;charset=utf-8"] = t.schemas(r1)
					body := make(map[string]map[string]any)
					body["content"] = content
					p["requestBody"] = body
					break
				}

				r2, rs2 := t.components(settings.Returner(), cs.Schemas)
				if r2 != "" {
					cs.Schemas[r2] = rs2
				}
				success := *core.New[*responseDescription]("Success")
				success.Content = make(map[string]map[string]map[string]string)
				success.Content["application/json;charset=utf-8"] = t.schemas(r2)
				responses := make(map[string]any)
				responses["200"] = success
				responses["401"] = *core.New[*responseDescription]("Unauthorized")
				responses["403"] = *core.New[*responseDescription]("Forbidden")
				p["responses"] = responses
				security := make(map[string]any)
				security["oauth2"] = make([]any, 0)
				p["security"] = []map[string]any{security}
				doc.Paths[url] = path
				path[strings.ToLower(string(k))] = p
			}
			doc.Components = *cs
		}
		if j, err := json.MarshalIndent(doc, "", "  "); err == nil {
			t._json[info.Version] = string(j)
		} else {
			t._logger.Error("generate swagger apis json text failed: %s", err.Error())
		}
	}
	return t._json
}

func (t *swaggerApiDocumentBuilder) parameters(parameter core.ParameterInfo, from bool) []map[string]any {
	if parameter != nil {
		pt := parameter.ParameterType()
		if pt.IsStruct() {
			fields := pt.GetFields()
			params := make([]map[string]any, 0)
			for _, v := range fields {
				if from && v.Tag().Get("from") != "query" { continue }
				elements := make(map[string]any)
				if v.Tag().Get("json") != "" {
					elements["name"] = v.Tag().Get("json")
				} else {
					elements["name"] = v.Name()
				}
				r, err := strconv.ParseBool(v.Tag().Get("required"))
				if err == nil && r  {
					elements["required"] = r
				}
				elements["in"] = "query"
				elements["style"] = "form"
				schema := make(map[string]string)
				schema["type"] = t._typeMap[v.FieldType().Name()]
				schema["format"] = v.FieldType().Name()
				elements["schema"] = schema
				params = append(params, elements)
			}
			return params
		}
		return make([]map[string]any, 0)
	}
	return make([]map[string]any, 0)
}

func (t *swaggerApiDocumentBuilder) schemas(rn string) map[string]map[string]string {
	schema := make(map[string]map[string]string)
	schemaDetail := make(map[string]string)
	if rn != "" {
		schemaDetail["$ref"] = fmt.Sprintf("#/components/schemas/%s", rn)
	}
	schema["schema"] = schemaDetail
	return schema
}

func (t *swaggerApiDocumentBuilder) components(parameter core.ParameterInfo, schemas map[string]schemaDescription) (string, schemaDescription) {
	if parameter != nil {
		return t.buildComponents(parameter.ParameterType(), schemas)
	}
	return "", schemaDescription{}
}

func (t *swaggerApiDocumentBuilder) buildComponents(parameter core.Type, schemas map[string]schemaDescription) (string, schemaDescription) {
	var name string
	names := strings.Split(parameter.Name(), ".")
	if len(names) > 1 {
		name = names[1]
	} else {
		name = names[0]
	}
	if n, ok := t._typeMap[name]; ok {
		name = n
	}
	scd := core.New[*schemaDescription]()
	scd.Type = "object"
	if parameter.IsStruct() {
		fields := parameter.GetFields()
		for _, v := range fields {
			if v.Tag().Get("from") == "query" { continue }
			var field string
			if v.Tag().Get("json") != "" {
				field = v.Tag().Get("json")
			} else {
				field = v.Name()
			}
			if v.Tag().Get("required") == "true" {
				if scd.Required == nil {
					scd.Required = make([]string, 0)
				}
				scd.Required = append(scd.Required, field)
			}
			if v.FieldType().IsStruct() {
				ref := make(map[string]string)
				n, s := t.buildComponents(v.FieldType(), schemas)
				schemas[n] = s
				ref["$ref"] = fmt.Sprintf("#/components/schemas/%s", n)
				scd.Properties[field] = ref
			} else {
				scd.Properties[field] = property{t._typeMap[v.FieldType().Name()], v.Tag().Get("required") == "false"}
			}
		}
	}
	return name, *scd
}
