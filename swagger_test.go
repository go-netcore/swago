package swago

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/abs/http/features"
	"github.com/go-netcore/abs/http/header"
	"github.com/go-netcore/abs/http/methods"
	"github.com/go-netcore/abs/http/status"
	absrouting "github.com/go-netcore/abs/routing"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/logging"
	"github.com/go-netcore/core/threading"
	"github.com/go-netcore/ginject"
	"github.com/go-netcore/options"
)

type testLogger struct {
	locker   sync.Mutex
	warnings []string
	errors   []string
}

func (t *testLogger) IsEnabled(logging.LogLevel) bool                     { return true }
func (t *testLogger) Log(logging.LogLevel, string, ...any)                {}
func (t *testLogger) Information(string, ...any)                          {}
func (t *testLogger) Debug(string, ...any)                                {}
func (t *testLogger) LogCore(core.Type, logging.LogLevel, string, ...any) {}

func (t *testLogger) Warning(format string, args ...any) {
	t.locker.Lock()
	t.warnings = append(t.warnings, fmt.Sprintf(format, args...))
	t.locker.Unlock()
}

func (t *testLogger) Error(format string, args ...any) {
	t.locker.Lock()
	t.errors = append(t.errors, fmt.Sprintf(format, args...))
	t.locker.Unlock()
}

type testOptions[T any] struct{ value T }

func (t testOptions[T]) Value() T { return t.value }

type testMetadata struct {
	locker sync.RWMutex
	values map[string][]any
}

func (t *testMetadata) Get(key string) []any {
	t.locker.RLock()
	defer t.locker.RUnlock()
	return append([]any(nil), t.values[key]...)
}

func (t *testMetadata) Set(key string, value any) {
	t.locker.Lock()
	defer t.locker.Unlock()
	if t.values == nil {
		t.values = make(map[string][]any)
	}
	t.values[key] = append(t.values[key], value)
}

type testEndpoint struct {
	name     string
	metadata absrouting.IEndpointMetadata
}

func (t *testEndpoint) DisplayName() string                    { return t.name }
func (t *testEndpoint) Metadata() absrouting.IEndpointMetadata { return t.metadata }
func (t *testEndpoint) RequestHandler() http.RequestHandler {
	return func(http.IHttpContext) threading.Task { return threading.CompletedTask() }
}

type testEndpointSource struct {
	endpoints map[methods.HttpMethod]map[string]absrouting.IEndpoint
}

func (t *testEndpointSource) Endpoints() map[methods.HttpMethod]map[string]absrouting.IEndpoint {
	result := make(map[methods.HttpMethod]map[string]absrouting.IEndpoint, len(t.endpoints))
	for method, routes := range t.endpoints {
		copied := make(map[string]absrouting.IEndpoint, len(routes))
		for path, endpoint := range routes {
			copied[path] = endpoint
		}
		result[method] = copied
	}
	return result
}

type testParameter struct{ typ core.Type }

func (t testParameter) IsIn() bool               { return true }
func (t testParameter) IsOut() bool              { return false }
func (t testParameter) Position() int            { return 0 }
func (t testParameter) ParameterType() core.Type { return t.typ }

type testExplorerSettings struct {
	group       string
	ignore      bool
	displayName string
	parameter   core.ParameterInfo
	returner    core.ParameterInfo
	authType    uint
}

func (t *testExplorerSettings) ApiExplorerSettings() (string, bool) { return t.group, t.ignore }
func (t *testExplorerSettings) DisplayName() string                 { return t.displayName }
func (t *testExplorerSettings) Parameter() core.ParameterInfo       { return t.parameter }
func (t *testExplorerSettings) Returner() core.ParameterInfo        { return t.returner }
func (t *testExplorerSettings) AuthorizationType() uint             { return t.authType }

type testAddress struct {
	Street string `json:"street" required:"true"`
}

type testNode struct {
	Value string    `json:"value"`
	Next  *testNode `json:"next,omitempty"`
}

type testCreateRequest struct {
	Name       string            `json:"name" required:"true"`
	Query      string            `json:"q,omitempty" from:"query"`
	Age        int               `json:"age"`
	Count      uint              `json:"count"`
	Score      float64           `json:"score"`
	Tags       []string          `json:"tags"`
	Attributes map[string]string `json:"attributes"`
	Primary    *testAddress      `json:"primary,omitempty"`
	Child      *testNode         `json:"child,omitempty"`
	HiddenBody string            `json:"hidden" from:"body"`
	Ignored    string            `json:"-"`
}

type testListResponse struct {
	Items []testAddress `json:"items"`
}

func newTestBuilder(source absrouting.IEndpointDataSource, opts *SwaggerGenOptions, logger logging.ILogger) *swaggerApiDocumentBuilder {
	builder := core.New[*swaggerApiDocumentBuilder](source, testOptions[*SwaggerGenOptions]{value: opts}, logger)
	return builder
}

func testSettings(group, path, display string) *testExplorerSettings {
	return &testExplorerSettings{
		group:       group,
		displayName: display,
		parameter:   testParameter{typ: core.TypeOf[*testCreateRequest]()},
		returner:    testParameter{typ: core.TypeOf[*testListResponse]()},
	}
}

func sourceWithSettings(method methods.HttpMethod, path, display string, settings IApiExplorerSettings) *testEndpointSource {
	metadata := &testMetadata{}
	metadata.Set(apiExplorerSettingsMetadataKey, settings)
	return &testEndpointSource{endpoints: map[methods.HttpMethod]map[string]absrouting.IEndpoint{
		method: {path: &testEndpoint{name: display, metadata: metadata}},
	}}
}

func decodeTestDocument(t *testing.T, value string) map[string]any {
	t.Helper()
	var document map[string]any
	if err := json.Unmarshal([]byte(value), &document); err != nil {
		t.Fatalf("document is not valid JSON: %v\n%s", err, value)
	}
	return document
}

func objectAt(t *testing.T, value any, path ...string) map[string]any {
	t.Helper()
	current, ok := value.(map[string]any)
	if !ok {
		t.Fatalf("value at %v is %T, want object", path, value)
	}
	for _, key := range path {
		next, ok := current[key]
		if !ok {
			t.Fatalf("missing %v in object", append(path[:len(path)-1], key))
		}
		current, ok = next.(map[string]any)
		if !ok {
			t.Fatalf("value at %v is %T, want object", path, next)
		}
	}
	return current
}

func walkJSON(value any, visit func(map[string]any)) {
	switch typed := value.(type) {
	case map[string]any:
		visit(typed)
		for _, child := range typed {
			walkJSON(child, visit)
		}
	case []any:
		for _, child := range typed {
			walkJSON(child, visit)
		}
	}
}

func assertReferencesResolve(t *testing.T, document map[string]any) {
	t.Helper()
	schemas := objectAt(t, document, "components", "schemas")
	walkJSON(document, func(object map[string]any) {
		reference, ok := object["$ref"].(string)
		if !ok {
			return
		}
		const prefix = "#/components/schemas/"
		if !strings.HasPrefix(reference, prefix) {
			t.Fatalf("unsupported reference %q", reference)
		}
		name := strings.TrimPrefix(reference, prefix)
		name = strings.ReplaceAll(name, "~1", "/")
		name = strings.ReplaceAll(name, "~0", "~")
		if _, ok := schemas[name]; !ok {
			t.Fatalf("reference %q does not resolve", reference)
		}
	})
}

func TestSwaggerGenOptionsDefaultsAndDeduplicatesDocuments(t *testing.T) {
	opts := core.New[*SwaggerGenOptions]()
	documents := opts.documents()
	if len(documents) != 1 || documents[0].Version != "v1" {
		t.Fatalf("unexpected default documents: %+v", documents)
	}

	opts.SwaggerDoc(ApiInfo{Title: "first", Version: "v1", Description: "first description"})
	opts.SwaggerDoc(ApiInfo{Title: "second", Version: "v1", Description: "second description"})
	documents = opts.documents()
	if len(documents) != 1 || documents[0].Title != "second" || documents[0].Description != "second description" {
		t.Fatalf("duplicate version was not replaced: %+v", documents)
	}
}

func TestBuildMergesMethodsIncludesPatchAndProducesSchemas(t *testing.T) {
	settings := testSettings("v1", "/api/items", "items")
	source := &testEndpointSource{endpoints: map[methods.HttpMethod]map[string]absrouting.IEndpoint{
		methods.GET:    {"/api/items": &testEndpoint{name: "items", metadata: metadataWithSettings(settings)}},
		methods.POST:   {"/api/items": &testEndpoint{name: "items", metadata: metadataWithSettings(settings)}},
		methods.PATCH:  {"/api/items": &testEndpoint{name: "items", metadata: metadataWithSettings(settings)}},
		methods.DELETE: {"/api/items": &testEndpoint{name: "items", metadata: metadataWithSettings(settings)}},
	}}
	opts := core.New[*SwaggerGenOptions]()
	opts.SwaggerDoc(ApiInfo{Title: "items", Version: "v1"})
	logger := &testLogger{}
	document := decodeTestDocument(t, newTestBuilder(source, opts, logger).Build()["v1"])
	if document["openapi"] != "3.0.1" {
		t.Fatalf("unexpected OpenAPI version: %v", document["openapi"])
	}
	assertReferencesResolve(t, document)
	if _, ok := document["components"].(map[string]any)["securitySchemes"]; ok {
		t.Fatal("unconfigured security scheme must not be emitted")
	}

	pathObject := objectAt(t, document, "paths", "/api/items")
	for _, method := range []string{"get", "post", "patch", "delete"} {
		if _, ok := pathObject[method]; !ok {
			t.Fatalf("method %s was removed from %v", method, pathObject)
		}
	}

	getParameters := objectAt(t, pathObject, "get")["parameters"].([]any)
	names := make(map[string]bool)
	for _, item := range getParameters {
		names[item.(map[string]any)["name"].(string)] = true
	}
	for _, expected := range []string{"name", "q", "age", "count", "score", "tags", "attributes", "primary", "child"} {
		if !names[expected] {
			t.Fatalf("GET parameter %q is missing: %v", expected, names)
		}
	}
	if names["hidden"] || names["Ignored"] {
		t.Fatalf("GET parameters contain excluded fields: %v", names)
	}

	postParameters := objectAt(t, pathObject, "post")["parameters"].([]any)
	if len(postParameters) != 1 || postParameters[0].(map[string]any)["name"] != "q" {
		t.Fatalf("POST must expose only explicit query parameters: %v", postParameters)
	}
	if _, ok := objectAt(t, pathObject, "get")["requestBody"]; ok {
		t.Fatal("GET must not have a request body")
	}
	for _, method := range []string{"post", "patch"} {
		body := objectAt(t, pathObject, method, "requestBody", "content", jsonMediaType)
		if body["schema"] == nil {
			t.Fatalf("%s request body schema is missing", method)
		}
	}

	components := objectAt(t, document, "components", "schemas")
	var requestComponent map[string]any
	for name, value := range components {
		if strings.Contains(name, "testCreateRequest") {
			requestComponent = value.(map[string]any)
			if !strings.Contains(name, "github_com_go-netcore_swago") {
				t.Fatalf("component name is not package-qualified: %q", name)
			}
		}
	}
	if requestComponent == nil {
		t.Fatalf("request component is missing: %v", components)
	}
	properties := requestComponent["properties"].(map[string]any)
	for _, excluded := range []string{"q", "Ignored"} {
		if _, ok := properties[excluded]; ok {
			t.Fatalf("body schema contains excluded field %q", excluded)
		}
	}
	for _, expected := range []string{"name", "age", "count", "score", "tags", "attributes", "primary", "child", "hidden"} {
		if _, ok := properties[expected]; !ok {
			t.Fatalf("body schema field %q is missing", expected)
		}
	}
	required := requestComponent["required"].([]any)
	if len(required) != 1 || required[0] != "name" {
		t.Fatalf("unexpected required fields: %v", required)
	}
	if properties["tags"].(map[string]any)["type"] != "array" {
		t.Fatalf("slice schema is not an array: %v", properties["tags"])
	}
	if properties["attributes"].(map[string]any)["additionalProperties"].(map[string]any)["type"] != "string" {
		t.Fatalf("map schema is incorrect: %v", properties["attributes"])
	}

	nodeFound := false
	for name, value := range components {
		if !strings.Contains(name, "testNode") {
			continue
		}
		nodeFound = true
		next := value.(map[string]any)["properties"].(map[string]any)["next"].(map[string]any)
		if next["nullable"] != true || len(next["allOf"].([]any)) != 1 {
			t.Fatalf("recursive pointer schema is incorrect: %v", next)
		}
	}
	if !nodeFound {
		t.Fatal("recursive node component is missing")
	}
}

func TestBuildEmitsSecurityOnlyWhenConfigured(t *testing.T) {
	settings := testSettings("v1", "/secured", "secured")
	settings.authType = 1
	source := sourceWithSettings(methods.GET, "/secured", "secured", settings)
	opts := core.New[*SwaggerGenOptions]()
	opts.SwaggerDoc(ApiInfo{Title: "secured", Version: "v1"})
	opts.AddSecurityDefinition(ApiSecurityScheme{Type: "apiKey", Name: "Authorization", In: Header})
	document := decodeTestDocument(t, newTestBuilder(source, opts, &testLogger{}).Build()["v1"])
	assertReferencesResolve(t, document)

	schemes := objectAt(t, document, "components", "securitySchemes")
	if _, ok := schemes[securitySchemeName]; !ok {
		t.Fatalf("security scheme is missing: %v", schemes)
	}
	operation := objectAt(t, document, "paths", "/secured", "get")
	security, ok := operation["security"].([]any)
	if !ok || len(security) != 1 {
		t.Fatalf("operation security requirement is missing: %v", operation)
	}
}

func metadataWithSettings(settings IApiExplorerSettings) absrouting.IEndpointMetadata {
	metadata := &testMetadata{}
	metadata.Set(apiExplorerSettingsMetadataKey, settings)
	return metadata
}

func TestBuildFiltersDocumentVersions(t *testing.T) {
	v1 := &testExplorerSettings{group: "v1", displayName: "v1"}
	v2 := &testExplorerSettings{group: "v2", displayName: "v2"}
	source := &testEndpointSource{endpoints: map[methods.HttpMethod]map[string]absrouting.IEndpoint{
		methods.GET: {
			"/v1": &testEndpoint{name: "v1", metadata: metadataWithSettings(v1)},
			"/v2": &testEndpoint{name: "v2", metadata: metadataWithSettings(v2)},
		},
	}}
	opts := core.New[*SwaggerGenOptions]()
	opts.SwaggerDoc(ApiInfo{Title: "v1", Version: "v1"})
	opts.SwaggerDoc(ApiInfo{Title: "v2", Version: "v2"})
	opts.SwaggerDoc(ApiInfo{Title: "all", Version: "all"})
	documents := newTestBuilder(source, opts, &testLogger{}).Build()

	v1Paths := objectAt(t, decodeTestDocument(t, documents["v1"]), "paths")
	if _, ok := v1Paths["/v1"]; !ok {
		t.Fatal("v1 document lost its grouped endpoint")
	}
	if _, ok := v1Paths["/v2"]; ok {
		t.Fatal("v1 document contains a v2 endpoint")
	}
	allPaths := objectAt(t, decodeTestDocument(t, documents["all"]), "paths")
	if _, ok := allPaths["/v1"]; !ok {
		t.Fatal("all document lost /v1")
	}
	if _, ok := allPaths["/v2"]; !ok {
		t.Fatal("all document lost /v2")
	}
}

func TestBuildIsConcurrentAndReturnsSnapshot(t *testing.T) {
	source := sourceWithSettings(methods.GET, "/api/items", "items", testSettings("v1", "/api/items", "items"))
	opts := core.New[*SwaggerGenOptions]()
	opts.SwaggerDoc(ApiInfo{Title: "items", Version: "v1"})
	builder := newTestBuilder(source, opts, &testLogger{})

	const workers = 64
	results := make(chan string, workers)
	var wait sync.WaitGroup
	wait.Add(workers)
	for index := 0; index < workers; index++ {
		go func() {
			defer wait.Done()
			results <- builder.Build()["v1"]
		}()
	}
	wait.Wait()
	close(results)
	baseline := ""
	for result := range results {
		if baseline == "" {
			baseline = result
		}
		if result != baseline || result == "" {
			t.Fatal("concurrent Build returned inconsistent documents")
		}
	}

	first := builder.Build()
	first["v1"] = "mutated"
	if second := builder.Build(); second["v1"] != baseline {
		t.Fatal("Build returned the internal map instead of a snapshot")
	}
}

func TestBuildSkipsUnexpectedMetadataTypeWithoutPanicking(t *testing.T) {
	metadata := &testMetadata{}
	metadata.Set(apiExplorerSettingsMetadataKey, "not settings")
	source := &testEndpointSource{endpoints: map[methods.HttpMethod]map[string]absrouting.IEndpoint{
		methods.GET: {"/bad": &testEndpoint{name: "bad", metadata: metadata}},
	}}
	opts := core.New[*SwaggerGenOptions]()
	opts.SwaggerDoc(ApiInfo{Title: "test", Version: "v1"})
	logger := &testLogger{}
	documents := newTestBuilder(source, opts, logger).Build()
	if len(objectAt(t, decodeTestDocument(t, documents["v1"]), "paths")) != 0 {
		t.Fatal("invalid metadata endpoint must not be documented")
	}
	if len(logger.warnings) == 0 {
		t.Fatal("invalid metadata must produce a diagnostic warning")
	}
}

func TestAddSwaggerGenNilRegistersResolvableOptions(t *testing.T) {
	services := core.New[*ginject.ServiceCollection]()
	logger := &testLogger{}
	source := &testEndpointSource{endpoints: map[methods.HttpMethod]map[string]absrouting.IEndpoint{}}
	services.AddsSingletonByInstance(core.TypeOf[absrouting.IEndpointDataSource](), source)
	services.AddsSingletonByInstance(core.TypeOf[logging.ILogger](), logger)

	AddSwaggerGen(nil, services)
	provider := services.BuildServiceProvider(nil)
	opts := ginject.GetRequiredService[options.IOptions[*SwaggerGenOptions]](provider)
	if opts == nil || opts.Value() == nil {
		t.Fatal("AddSwaggerGen(nil) did not register swagger options")
	}
	if documents := opts.Value().documents(); len(documents) != 1 || documents[0].Version != "v1" {
		t.Fatalf("unexpected default swagger options: %+v", documents)
	}
	builder := ginject.GetRequiredService[*swaggerApiDocumentBuilder](provider)
	if _, ok := builder.Build()["v1"]; !ok {
		t.Fatal("singleton swagger document builder is not resolvable")
	}
}

type testHTTPContext struct {
	http.IHttpContext
	request  *testHTTPRequest
	response *testHTTPResponse
	features features.IFeatureCollection
	aborted  *threading.CancellationToken
}

func (t *testHTTPContext) Request() http.IHttpRequest            { return t.request }
func (t *testHTTPContext) Response() http.IHttpResponse          { return t.response }
func (t *testHTTPContext) Features() features.IFeatureCollection { return t.features }
func (t *testHTTPContext) RequestAborted() core.Property[*threading.CancellationToken] {
	return core.PropertyFactory(func() *threading.CancellationToken { return t.aborted }, func(value *threading.CancellationToken) { t.aborted = value })
}

type testHTTPRequest struct {
	http.IHttpRequest
	method methods.HttpMethod
	path   string
	url    *url.URL
}

func (t *testHTTPRequest) Method() core.Property[methods.HttpMethod] {
	return core.PropertyFactory(func() methods.HttpMethod { return t.method }, func(value methods.HttpMethod) { t.method = value })
}

func (t *testHTTPRequest) Path() core.Property[string] {
	return core.PropertyFactory(func() string { return t.path }, func(value string) { t.path = value })
}

func (t *testHTTPRequest) Url() core.Property[*url.URL] {
	return core.PropertyFactory(func() *url.URL { return t.url }, func(value *url.URL) { t.url = value })
}

func (t *testHTTPRequest) QueryString() string {
	if t.url == nil {
		return ""
	}
	return t.url.RawQuery
}

type testHTTPResponse struct {
	http.IHttpResponse
	status      int
	headers     *header.DefaultHeader
	body        string
	contentType string
	started     bool
	writeToken  *threading.CancellationToken
}

func (t *testHTTPResponse) StatusCode() core.Property[int] {
	return core.PropertyFactory(func() int { return t.status }, func(value int) { t.status = value })
}

func (t *testHTTPResponse) Headers() header.IHeader { return t.headers }

func (t *testHTTPResponse) WriteAsync(content, contentType, charset string, token *threading.CancellationToken) threading.Task {
	t.body = content
	t.contentType = contentType
	t.writeToken = token
	if charset != "" {
		t.contentType += "; charset=" + charset
	}
	t.started = true
	return threading.CompletedTask()
}

func (t *testHTTPResponse) CompleteAsync() threading.Task {
	t.started = true
	return threading.CompletedTask()
}

func (t *testHTTPResponse) HasStarted() bool { return t.started }

func newTestHTTPContext(method methods.HttpMethod, path string) *testHTTPContext {
	collection := core.New[*features.FeatureCollection]()
	parsed, err := url.Parse("http://example.com" + path)
	if err != nil {
		panic(err)
	}
	return &testHTTPContext{
		request:  &testHTTPRequest{method: method, path: parsed.Path, url: parsed},
		response: &testHTTPResponse{status: 200, headers: header.NewDefaultHeader()},
		features: collection,
	}
}

func assertPanics(t *testing.T, action func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	action()
}

func noopNext() (http.RequestHandler, *int) {
	calls := 0
	return func(http.IHttpContext) threading.Task {
		calls++
		return threading.CompletedTask()
	}, &calls
}

func TestSwaggerUIIndexEscapesInjectedValues(t *testing.T) {
	opts := core.New[*SwaggerUIOptions]()
	opts.DocumentTitle = `</title><script>alert("title")</script>`
	opts.SwaggerEndpoint("v1", `</script><script>alert("name")</script>`)
	middleware := core.New[*swaggerUIMiddleware](opts)
	context := newTestHTTPContext(methods.GET, "/swagger/")
	next, _ := noopNext()
	middleware.InvokeAsync(context, next).Wait()

	if strings.Contains(context.response.body, `</title><script>alert`) {
		t.Fatal("document title was not HTML-escaped")
	}
	if strings.Contains(context.response.body, `</script><script>alert("name")`) {
		t.Fatal("Swagger UI configuration can terminate the script element")
	}
	if strings.Contains(context.response.body, "%(DocumentTitle)") || strings.Contains(context.response.body, "%(ConfigObject)") {
		t.Fatal("index template placeholders were not replaced")
	}
	if !strings.Contains(context.response.body, `\u003c/script`) && !strings.Contains(context.response.body, `\\u003c/script`) {
		t.Fatal("JSON configuration was not script-safe escaped")
	}
}

func TestSwaggerUIIndexIsStableUnderConcurrency(t *testing.T) {
	opts := core.New[*SwaggerUIOptions]()
	opts.DocumentTitle = "Concurrent UI"
	opts.SwaggerEndpoint("v1", "v1")
	middleware := core.New[*swaggerUIMiddleware](opts)

	const workers = 64
	results := make(chan string, workers)
	var wait sync.WaitGroup
	wait.Add(workers)
	for index := 0; index < workers; index++ {
		go func() {
			defer wait.Done()
			context := newTestHTTPContext(methods.GET, "/swagger/")
			next, _ := noopNext()
			middleware.InvokeAsync(context, next).Wait()
			results <- context.response.body
		}()
	}
	wait.Wait()
	close(results)
	baseline := ""
	for result := range results {
		if baseline == "" {
			baseline = result
		}
		if result != baseline || result == "" {
			t.Fatal("concurrent UI responses differ")
		}
	}
}

func TestSwaggerUIServesAssetsAndSupportsHEAD(t *testing.T) {
	opts := core.New[*SwaggerUIOptions]()
	middleware := core.New[*swaggerUIMiddleware](opts)

	getContext := newTestHTTPContext(methods.GET, "/swagger/swagger-ui.css")
	next, _ := noopNext()
	middleware.InvokeAsync(getContext, next).Wait()
	if getContext.response.status != 200 || !strings.HasPrefix(getContext.response.contentType, "text/css") || getContext.response.body == "" {
		t.Fatalf("unexpected CSS response: status=%d type=%q body=%d", getContext.response.status, getContext.response.contentType, len(getContext.response.body))
	}
	if getContext.response.headers.Get("Content-Length") == "" || getContext.response.headers.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("security/cache headers are missing: %v", getContext.response.headers)
	}

	headContext := newTestHTTPContext(methods.HEAD, "/swagger/swagger-ui.css")
	middleware.InvokeAsync(headContext, next).Wait()
	if headContext.response.body != "" || headContext.response.headers.Get("Content-Length") == "" {
		t.Fatalf("HEAD response is incorrect: body=%d headers=%v", len(headContext.response.body), headContext.response.headers)
	}
}

func TestSwaggerUIRejectsUnsupportedMethodsAndDelegatesJSONPaths(t *testing.T) {
	opts := core.New[*SwaggerUIOptions]()
	opts.SwaggerEndpoint("v1", "v1")
	middleware := core.New[*swaggerUIMiddleware](opts)

	postContext := newTestHTTPContext(methods.POST, "/swagger/")
	next, _ := noopNext()
	middleware.InvokeAsync(postContext, next).Wait()
	if postContext.response.status != 405 || postContext.response.headers.Get("Allow") != "GET, HEAD" {
		t.Fatalf("POST must be rejected: status=%d headers=%v", postContext.response.status, postContext.response.headers)
	}

	jsonContext := newTestHTTPContext(methods.GET, "/swagger/V1/swagger.json")
	next, calls := noopNext()
	middleware.InvokeAsync(jsonContext, next).Wait()
	if *calls != 1 {
		t.Fatalf("JSON route was not delegated, calls=%d", *calls)
	}
}

func TestSwaggerUIHonorsNormalizedCustomRoutePrefix(t *testing.T) {
	opts := core.New[*SwaggerUIOptions]()
	opts.RoutePreFix = "docs/"
	opts.DocumentTitle = "Docs"
	opts.SwaggerEndpoint("v1", "v1")
	middleware := core.New[*swaggerUIMiddleware](opts)

	indexContext := newTestHTTPContext(methods.GET, "/docs/")
	next, _ := noopNext()
	middleware.InvokeAsync(indexContext, next).Wait()
	if indexContext.response.status != 200 || indexContext.response.body == "" {
		t.Fatalf("custom prefix index is unavailable: status=%d", indexContext.response.status)
	}
	if !strings.Contains(indexContext.response.body, "/docs/v1/swagger.json") {
		t.Fatal("Swagger UI configuration does not use the normalized custom prefix")
	}

	jsonContext := newTestHTTPContext(methods.GET, "/docs/v1/swagger.json")
	next, calls := noopNext()
	middleware.InvokeAsync(jsonContext, next).Wait()
	if *calls != 1 {
		t.Fatalf("custom JSON route was not delegated, calls=%d", *calls)
	}
}

func TestSwaggerUIBarePrefixRedirectsAndKeepsQuery(t *testing.T) {
	opts := core.New[*SwaggerUIOptions]()
	opts.RoutePreFix = "docs/"
	opts.SwaggerEndpoint("v1", "v1")
	middleware := core.New[*swaggerUIMiddleware](opts)

	context := newTestHTTPContext(methods.GET, "/docs?urls.primaryName=v1")
	next, calls := noopNext()
	middleware.InvokeAsync(context, next).Wait()
	if context.response.status != status.PermanentRedirect {
		t.Fatalf("bare prefix status = %d, want %d", context.response.status, status.PermanentRedirect)
	}
	if location := context.response.headers.Get(header.Location); location != "/docs/?urls.primaryName=v1" {
		t.Fatalf("redirect location = %q", location)
	}
	if context.response.body != "" || *calls != 0 {
		t.Fatalf("redirect must not write a body or call next: body=%q calls=%d", context.response.body, *calls)
	}
}

func TestSwaggerRoutesEscapedDocumentVersions(t *testing.T) {
	uiOptions := core.New[*SwaggerUIOptions]()
	uiOptions.SwaggerEndpoint("feature/one", "feature")
	uiMiddleware := core.New[*swaggerUIMiddleware](uiOptions)

	uiContext := newTestHTTPContext(methods.GET, "/swagger/feature%2Fone/swagger.json")
	next, calls := noopNext()
	uiMiddleware.InvokeAsync(uiContext, next).Wait()
	if *calls != 1 {
		t.Fatalf("escaped JSON route was not delegated: calls=%d status=%d", *calls, uiContext.response.status)
	}

	genOptions := core.New[*SwaggerGenOptions]()
	genOptions.SwaggerDoc(ApiInfo{Title: "feature", Version: "feature/one"})
	builder := newTestBuilder(&testEndpointSource{endpoints: map[methods.HttpMethod]map[string]absrouting.IEndpoint{}}, genOptions, &testLogger{})
	jsonMiddleware := core.New[*swaggerMiddleware](builder, uiOptions)
	jsonContext := newTestHTTPContext(methods.GET, "/swagger/feature%2Fone/swagger.json")
	jsonMiddleware.InvokeAsync(jsonContext, func(http.IHttpContext) threading.Task { return threading.CompletedTask() }).Wait()
	if jsonContext.response.status != status.OK {
		t.Fatalf("escaped version document status = %d body=%q", jsonContext.response.status, jsonContext.response.body)
	}
	document := decodeTestDocument(t, jsonContext.response.body)
	if objectAt(t, document, "info")["version"] != "feature/one" {
		t.Fatalf("wrong document served: %v", document["info"])
	}
}

func TestSwaggerVersionsRejectCaseInsensitiveDuplicates(t *testing.T) {
	options := core.New[*SwaggerGenOptions]()
	options.SwaggerDoc(ApiInfo{Title: "lower", Version: "v1"})
	assertPanics(t, func() {
		options.SwaggerDoc(ApiInfo{Title: "upper", Version: "V1"})
	})

	uiOptions := core.New[*SwaggerUIOptions]()
	uiOptions.SwaggerEndpoint("v1", "lower")
	assertPanics(t, func() {
		uiOptions.SwaggerEndpoint("V1", "upper")
	})
}

func TestSwaggerResponseUsesRequestAbortedToken(t *testing.T) {
	source := threading.NewCancellationTokenSource()
	defer source.Dispose()
	opts := core.New[*SwaggerUIOptions]()
	opts.SwaggerEndpoint("v1", "v1")
	middleware := core.New[*swaggerUIMiddleware](opts)

	context := newTestHTTPContext(methods.GET, "/swagger/")
	context.aborted = source.Token()
	next, _ := noopNext()
	middleware.InvokeAsync(context, next).Wait()
	if context.response.writeToken != context.aborted {
		t.Fatal("swagger response did not propagate RequestAborted")
	}
}

func TestSwaggerMiddlewareServesDocumentAndHonorsHEAD(t *testing.T) {
	opts := core.New[*SwaggerGenOptions]()
	opts.SwaggerDoc(ApiInfo{Title: "test", Version: "v1"})
	source := &testEndpointSource{endpoints: map[methods.HttpMethod]map[string]absrouting.IEndpoint{}}
	builder := newTestBuilder(source, opts, &testLogger{})
	uiOptions := core.New[*SwaggerUIOptions]()
	uiOptions.SwaggerEndpoint("v1", "v1")
	middleware := core.New[*swaggerMiddleware](builder, uiOptions)

	getContext := newTestHTTPContext(methods.GET, "/swagger/v1/swagger.json")
	next, _ := noopNext()
	middleware.InvokeAsync(getContext, next).Wait()
	if getContext.response.status != 200 || getContext.response.contentType != "application/json; charset=utf-8" {
		t.Fatalf("unexpected JSON response: status=%d type=%q", getContext.response.status, getContext.response.contentType)
	}
	_ = decodeTestDocument(t, getContext.response.body)

	headContext := newTestHTTPContext(methods.HEAD, "/swagger/v1/swagger.json")
	middleware.InvokeAsync(headContext, next).Wait()
	if headContext.response.body != "" || headContext.response.headers.Get("Content-Length") == "" {
		t.Fatalf("HEAD JSON response is incorrect: body=%d headers=%v", len(headContext.response.body), headContext.response.headers)
	}
}
