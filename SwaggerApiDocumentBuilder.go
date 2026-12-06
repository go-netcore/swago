// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package swago

import (
	"encoding/json"
	"reflect"
	"strconv"
	"strings"
	"sync"
)

import (
	"github.com/go-netcore/abs/http/methods"
	"github.com/go-netcore/abs/routing"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/logging"
	"github.com/go-netcore/options"
)

const (
	apiExplorerSettingsMetadataKey = "__api_explorer_settings"
	securitySchemeName             = "oauth2"
	jsonMediaType                  = "application/json"
)

type swaggerApiDocumentBuilder struct {
	_source  routing.IEndpointDataSource
	_options *SwaggerGenOptions
	_logger  logging.ILogger
	_once    sync.Once
	_json    map[string]string
}

func (t *swaggerApiDocumentBuilder) Ctor() {}

func (t *swaggerApiDocumentBuilder) Ctor_(
	source routing.IEndpointDataSource,
	options options.IOptions[*SwaggerGenOptions],
	logger logging.ILogger) {
	if source == nil {
		panic("swagger endpoint data source cannot be nil")
	}
	if options == nil || options.Value() == nil {
		panic("swagger generator options cannot be nil; call AddSwaggerGen before building the service provider")
	}
	t._source = source
	t._options = options.Value()
	t._logger = logger
}

// Build returns a copy of the generated version-to-JSON map. Generation runs
// exactly once for the configured endpoint snapshot, making concurrent requests
// safe and keeping request latency predictable after the first document build.
func (t *swaggerApiDocumentBuilder) Build() map[string]string {
	t._once.Do(func() {
		t._json = t.buildDocuments()
	})
	result := make(map[string]string, len(t._json))
	for version, document := range t._json {
		result[version] = document
	}
	return result
}

func (t *swaggerApiDocumentBuilder) buildDocuments() map[string]string {
	documents := t._options.documents()
	endpoints := t._source.Endpoints()
	result := make(map[string]string, len(documents))
	securityScheme, hasSecurityScheme := t._options.security()

	for _, info := range documents {
		document := &apiDocument{
			Openapi: "3.0.1",
			Info:    info,
			Paths:   make(map[string]map[string]any),
			Components: components{
				Schemas:         make(map[string]any),
				SecuritySchemes: make(map[string]ApiSecurityScheme),
			},
		}
		if hasSecurityScheme {
			document.Components.SecuritySchemes[securitySchemeName] = securityScheme
		}

		for method, routes := range endpoints {
			for endpointPath, endpoint := range routes {
				if endpoint == nil {
					continue
				}
				settings := t.explorerSettings(endpoint)
				if settings == nil {
					continue
				}
				group, ignore := settings.ApiExplorerSettings()
				if ignore || !documentIncludesVersion(info.Version, group, len(documents)) {
					continue
				}

				path := normalizeDocumentPath(endpointPath)
				operation := t.operation(method, settings, document.Components.Schemas)
				if document.Paths[path] == nil {
					document.Paths[path] = make(map[string]any)
				}
				document.Paths[path][strings.ToLower(string(method))] = operation
			}
		}

		data, err := json.MarshalIndent(document, "", "  ")
		if err != nil {
			t.error("generate swagger api document %q failed: %v", info.Version, err)
			continue
		}
		result[info.Version] = string(data)
	}
	return result
}

func documentIncludesVersion(documentVersion, endpointGroup string, documentCount int) bool {
	documentVersion = strings.TrimSpace(documentVersion)
	endpointGroup = strings.TrimSpace(endpointGroup)
	return documentVersion == "all" || endpointGroup == documentVersion || (documentCount == 1 && endpointGroup == "")
}

func normalizeDocumentPath(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "/"
	}
	if !strings.HasPrefix(value, "/") {
		value = "/" + value
	}
	for len(value) > 1 && strings.HasSuffix(value, "/") {
		value = strings.TrimSuffix(value, "/")
	}
	return value
}

func (t *swaggerApiDocumentBuilder) explorerSettings(endpoint routing.IEndpoint) IApiExplorerSettings {
	metadata := endpoint.Metadata()
	if metadata == nil {
		return nil
	}
	values := metadata.Get(apiExplorerSettingsMetadataKey)
	if len(values) == 0 || values[0] == nil {
		return nil
	}
	settings, ok := values[0].(IApiExplorerSettings)
	if !ok {
		t.warning("endpoint %q metadata %q has unexpected type %T; expected swago.IApiExplorerSettings", endpoint.DisplayName(), apiExplorerSettingsMetadataKey, values[0])
		return nil
	}
	return settings
}

func (t *swaggerApiDocumentBuilder) operation(method methods.HttpMethod, settings IApiExplorerSettings, schemas map[string]any) map[string]any {
	operation := make(map[string]any)
	if displayName := strings.TrimSpace(settings.DisplayName()); displayName != "" {
		operation["tags"] = []string{displayName}
	}
	authorizationType := settings.AuthorizationType()
	if authorizationType != 0 {
		operation["summary"] = "(Auth)"
	}

	parameter := settings.Parameter()
	returner := settings.Returner()
	bodyMethod := isRequestBodyMethod(method)
	if bodyMethod && parameter != nil {
		if schema := t.schemaForParameter(parameter, schemas); schema != nil {
			operation["requestBody"] = map[string]any{
				"required": true,
				"content": map[string]any{
					jsonMediaType: map[string]any{"schema": schema},
				},
			}
		}
	}
	if parameters := t.queryParameters(parameter, bodyMethod, schemas); len(parameters) > 0 {
		operation["parameters"] = parameters
	}

	success := map[string]any{"description": "Success"}
	if returner != nil {
		if schema := t.schemaForParameter(returner, schemas); schema != nil {
			success["content"] = map[string]any{
				jsonMediaType: map[string]any{"schema": schema},
			}
		}
	}
	operation["responses"] = map[string]any{
		"200": success,
		"401": map[string]any{"description": "Unauthorized"},
		"403": map[string]any{"description": "Forbidden"},
	}

	if authorizationType != 0 && t.optionsHaveSecurityScheme() {
		operation["security"] = []any{map[string]any{securitySchemeName: []any{}}}
	}
	return operation
}

func (t *swaggerApiDocumentBuilder) optionsHaveSecurityScheme() bool {
	_, ok := t._options.security()
	return ok
}

func isRequestBodyMethod(method methods.HttpMethod) bool {
	switch method {
	case methods.POST, methods.PUT, methods.PATCH:
		return true
	default:
		return false
	}
}

func (t *swaggerApiDocumentBuilder) queryParameters(parameter core.ParameterInfo, bodyMethod bool, schemas map[string]any) []any {
	if parameter == nil || parameter.ParameterType() == nil || !parameter.ParameterType().IsStruct() {
		return nil
	}
	fields := parameter.ParameterType().GetFields()
	parameters := make([]any, 0, len(fields))
	for _, field := range fields {
		if field == nil {
			continue
		}
		name, skip := bindingFieldName(field.Tag(), field.Name())
		if skip {
			continue
		}
		source := strings.ToLower(strings.TrimSpace(field.Tag().Get("from")))
		if source == "body" || source == "form" {
			continue
		}
		if source != "" && source != "query" {
			t.warning("field %q has unsupported binding source %q in swagger metadata", field.Name(), source)
			continue
		}
		if bodyMethod && source != "query" {
			continue
		}
		schema := t.schemaForType(field.FieldType(), schemas)
		if schema == nil {
			continue
		}
		item := map[string]any{
			"name":   name,
			"in":     "query",
			"schema": schema,
			"style":  "form",
		}
		if t.fieldRequired(field.Name(), field.Tag()) {
			item["required"] = true
		}
		parameters = append(parameters, item)
	}
	return parameters
}

func (t *swaggerApiDocumentBuilder) schemaForParameter(parameter core.ParameterInfo, schemas map[string]any) any {
	if parameter == nil {
		return nil
	}
	return t.schemaForType(parameter.ParameterType(), schemas)
}

func (t *swaggerApiDocumentBuilder) schemaForType(typ core.Type, schemas map[string]any) any {
	if typ == nil {
		return nil
	}
	return t.schemaForReflect(typ.ReflectionReference(), schemas)
}

func (t *swaggerApiDocumentBuilder) schemaForReflect(typ reflect.Type, schemas map[string]any) any {
	if typ == nil {
		return nil
	}
	if typ.Kind() == reflect.Pointer {
		return nullableSchema(t.schemaForReflect(typ.Elem(), schemas))
	}

	if typ.PkgPath() == "time" && typ.Name() == "Time" {
		return map[string]any{"type": "string", "format": "date-time"}
	}

	switch typ.Kind() {
	case reflect.Bool:
		return map[string]any{"type": "boolean"}
	case reflect.Int, reflect.Int64:
		return map[string]any{"type": "integer", "format": "int64"}
	case reflect.Int8, reflect.Int16, reflect.Int32:
		return map[string]any{"type": "integer", "format": "int32"}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return map[string]any{"type": "integer", "format": "int64", "minimum": 0}
	case reflect.Float32:
		return map[string]any{"type": "number", "format": "float"}
	case reflect.Float64:
		return map[string]any{"type": "number", "format": "double"}
	case reflect.String:
		return map[string]any{"type": "string"}
	case reflect.Slice, reflect.Array:
		if typ.Elem().Kind() == reflect.Uint8 {
			return map[string]any{"type": "string", "format": "byte"}
		}
		return map[string]any{
			"type":  "array",
			"items": t.schemaForReflect(typ.Elem(), schemas),
		}
	case reflect.Map:
		return map[string]any{
			"type":                 "object",
			"additionalProperties": t.schemaForReflect(typ.Elem(), schemas),
		}
	case reflect.Interface:
		return map[string]any{"type": "object", "additionalProperties": true}
	case reflect.Struct:
		name := componentName(typ)
		if name == "" {
			return t.structSchema(typ, schemas)
		}
		if _, exists := schemas[name]; !exists {
			schemas[name] = map[string]any{"type": "object"}
			schemas[name] = t.structSchema(typ, schemas)
		}
		return map[string]any{"$ref": "#/components/schemas/" + escapeJSONPointer(name)}
	default:
		return map[string]any{"type": "object"}
	}
}

func (t *swaggerApiDocumentBuilder) structSchema(typ reflect.Type, schemas map[string]any) map[string]any {
	properties := make(map[string]any)
	required := make([]string, 0)
	for index := 0; index < typ.NumField(); index++ {
		field := typ.Field(index)
		if field.PkgPath != "" {
			continue
		}
		name, skip := bindingFieldName(field.Tag, field.Name)
		if skip {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(field.Tag.Get("from")), "query") {
			continue
		}
		properties[name] = t.schemaForReflect(field.Type, schemas)
		if t.fieldRequired(field.Name, field.Tag) {
			required = append(required, name)
		}
	}
	schema := map[string]any{
		"type":       "object",
		"properties": properties,
	}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

func nullableSchema(schema any) any {
	if schema == nil {
		return map[string]any{"nullable": true}
	}
	value, ok := schema.(map[string]any)
	if !ok {
		return schema
	}
	if _, isReference := value["$ref"]; isReference {
		return map[string]any{
			"nullable": true,
			"allOf":    []any{value},
		}
	}
	result := make(map[string]any, len(value)+1)
	for key, item := range value {
		result[key] = item
	}
	result["nullable"] = true
	return result
}

func componentName(typ reflect.Type) string {
	if typ.Name() == "" {
		return ""
	}
	pkgPath := strings.TrimSpace(typ.PkgPath())
	if pkgPath == "" {
		return typ.Name()
	}
	replacer := strings.NewReplacer("/", "_", "\\", "_", ".", "_", " ", "_", "~", "_", "#", "_")
	return replacer.Replace(pkgPath) + "." + typ.Name()
}

func escapeJSONPointer(value string) string {
	value = strings.ReplaceAll(value, "~", "~0")
	return strings.ReplaceAll(value, "/", "~1")
}

func bindingFieldName(tag reflect.StructTag, fallback string) (string, bool) {
	if name, skip := tagName(tag.Get("json")); skip {
		return "", true
	} else if name != "" {
		return name, false
	}
	if name, skip := tagName(tag.Get("form")); skip {
		return "", true
	} else if name != "" {
		return name, false
	}
	return fallback, false
}

func tagName(value string) (string, bool) {
	if value == "" {
		return "", false
	}
	name, _, _ := strings.Cut(value, ",")
	name = strings.TrimSpace(name)
	if name == "-" {
		return "", true
	}
	return name, false
}

func (t *swaggerApiDocumentBuilder) fieldRequired(fieldName string, tag reflect.StructTag) bool {
	value := strings.TrimSpace(tag.Get("required"))
	if value == "" {
		return false
	}
	required, err := strconv.ParseBool(value)
	if err != nil {
		t.warning("field %q has invalid required tag %q", fieldName, value)
		return false
	}
	return required
}

func (t *swaggerApiDocumentBuilder) warning(format string, args ...any) {
	if t._logger != nil {
		t._logger.Warning(format, args...)
	}
}

func (t *swaggerApiDocumentBuilder) error(format string, args ...any) {
	if t._logger != nil {
		t._logger.Error(format, args...)
	}
}
