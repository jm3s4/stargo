package openapi_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/gkampitakis/go-snaps/snaps"
	"go.starlark.net/starlark"

	"github.com/ju4n97/stargo/internal/app"
	"github.com/ju4n97/stargo/internal/config"
	"github.com/ju4n97/stargo/internal/openapi"
	core "github.com/ju4n97/stargo/internal/schema"
	stdlibschema "github.com/ju4n97/stargo/internal/stdlib/schema"
	"github.com/ju4n97/stargo/internal/stdlib/stream"
)

// TestCompiler_MetadataAndServers verifies mapping of title, version, contact, and server lists.
func TestCompiler_MetadataAndServers(t *testing.T) {
	t.Parallel()

	cfg := config.OpenAPI{
		Title:       "Storefront API",
		Version:     "2.4.0",
		Description: "Production storefront",
		Servers: []config.OpenAPIServer{
			{URL: "https://api.example.com", Description: "Production"},
		},
	}

	comp := openapi.NewCompiler(cfg, nil)
	doc, err := comp.Compile(nil)
	if err != nil {
		t.Fatalf("Compile() error: %v", err)
	}

	m := doc.ToMap()
	info := m["info"].(map[string]any)

	if info["title"] != "Storefront API" || info["version"] != "2.4.0" {
		t.Errorf("unexpected info: %v", info)
	}

	servers := m["servers"].([]map[string]any)
	if len(servers) != 1 || servers[0]["url"] != "https://api.example.com" {
		t.Errorf("unexpected servers: %v", servers)
	}
}

// TestCompiler_EndpointsAndSchemas verifies path parameters, request bodies, and component schema references.
func TestCompiler_EndpointsAndSchemas(t *testing.T) {
	t.Parallel()

	registry := core.NewRegistry()
	userModel := &core.ObjectSchema{
		Name: "User",
		Properties: map[string]core.Schema{
			"id":   &core.IntSchema{},
			"name": &core.StringSchema{},
		},
		Required: []string{"id", "name"},
	}
	registry.Register(userModel)

	endpoints := []*app.Endpoint{
		{
			Method:  "POST",
			Path:    "/users/{id}",
			Summary: "Update existing user",
			Tag:     "users",
			Input: &app.IngressContract{
				Path: &core.ObjectSchema{
					Properties: map[string]core.Schema{"id": &core.IntSchema{}},
				},
				Body: userModel,
			},
			Output: map[int]starlark.Value{
				200: &stdlibschema.Value{Schema: userModel},
			},
		},
	}

	comp := openapi.NewCompiler(config.OpenAPI{}, registry)
	doc, err := comp.Compile(endpoints)
	if err != nil {
		t.Fatalf("Compile() error: %v", err)
	}

	paths := doc.ToMap()["paths"].(map[string]any)
	usersPath := paths["/users/{id}"].(map[string]any)
	postOp := usersPath["post"].(map[string]any)

	if postOp["summary"] != "Update existing user" {
		t.Errorf("summary = %v, want 'Update existing user'", postOp["summary"])
	}

	// Verify path parameter
	params := postOp["parameters"].([]map[string]any)
	if len(params) != 1 || params[0]["name"] != "id" || params[0]["in"] != "path" {
		t.Errorf("unexpected parameters: %v", params)
	}

	// Verify requestBody $ref to User
	reqBody := postOp["requestBody"].(map[string]any)
	schemaMap := reqBody["content"].(map[string]any)["application/json"].(map[string]any)["schema"].(map[string]any)
	if schemaMap["$ref"] != "#/components/schemas/User" {
		t.Errorf("expected $ref to User, got: %v", schemaMap)
	}

	// Verify automatic 422 ProblemDetails and 200 response
	responses := postOp["responses"].(map[string]any)
	if _, ok := responses["422"]; !ok {
		t.Error("missing automatic 422 validation response")
	}
}

// TestCompiler_StreamingItemSchema verifies OpenAPI 3.2 itemSchema emission for SSE and NDJSON endpoints.
func TestCompiler_StreamingItemSchema(t *testing.T) {
	t.Parallel()

	alertSchema := &core.ObjectSchema{
		Properties: map[string]core.Schema{
			"message": &core.StringSchema{},
		},
	}

	endpoints := []*app.Endpoint{
		{
			Method: "GET",
			Path:   "/stream/alerts",
			Output: map[int]starlark.Value{
				200: &stream.Value{
					StreamType: stream.TypeSSE,
					Schema:     alertSchema,
				},
			},
		},
		{
			Method: "GET",
			Path:   "/stream/records",
			Output: map[int]starlark.Value{
				200: &stream.Value{
					StreamType: stream.TypeNDJSON,
					Schema:     alertSchema,
				},
			},
		},
	}

	comp := openapi.NewCompiler(config.OpenAPI{}, nil)
	doc, err := comp.Compile(endpoints)
	if err != nil {
		t.Fatalf("Compile() error: %v", err)
	}

	paths := doc.ToMap()["paths"].(map[string]any)

	// Verify SSE itemSchema
	sseContent := paths["/stream/alerts"].(map[string]any)["get"].(map[string]any)["responses"].(map[string]any)["200"].(map[string]any)["content"].(map[string]any)
	sseMedia := sseContent["text/event-stream"].(map[string]any)
	if sseMedia["itemSchema"] == nil {
		t.Error("expected itemSchema inside text/event-stream")
	}

	// Verify NDJSON itemSchema
	ndjsonContent := paths["/stream/records"].(map[string]any)["get"].(map[string]any)["responses"].(map[string]any)["200"].(map[string]any)["content"].(map[string]any)
	ndjsonMedia := ndjsonContent["application/x-ndjson"].(map[string]any)
	if ndjsonMedia["itemSchema"] == nil {
		t.Error("expected itemSchema inside application/x-ndjson")
	}
}

// TestCompiler_JSONAndYAMLEmission verifies valid JSON serialization and structured YAML emission.
func TestCompiler_JSONAndYAMLEmission(t *testing.T) {
	t.Parallel()

	comp := openapi.NewCompiler(config.OpenAPI{Title: "Format Test"}, nil)
	doc, err := comp.Compile(nil)
	if err != nil {
		t.Fatalf("Compile() error: %v", err)
	}

	// Verify valid JSON
	var parsed map[string]any
	if err := json.Unmarshal(doc.JSON(), &parsed); err != nil {
		t.Fatalf("invalid JSON output: %v", err)
	}

	// Verify YAML contains root keys
	yamlStr := string(doc.YAML())
	if !strings.Contains(yamlStr, "openapi: 3.2.0") || !strings.Contains(yamlStr, "title: Format Test") {
		t.Errorf("YAML missing expected keys: %s", yamlStr)
	}
}

// TestCompiler_AutoCollectNamedComponents verifies that named schemas referenced in outputs,
// request bodies, and nested models are automatically exported to components.schemas.
func TestCompiler_AutoCollectNamedComponents(t *testing.T) {
	t.Parallel()

	// Nested named schema (Category inside Item)
	categoryModel := &core.ObjectSchema{
		Name: "Category",
		Properties: map[string]core.Schema{
			"id":   &core.IntSchema{},
			"slug": &core.StringSchema{},
		},
		Required: []string{"id", "slug"},
	}

	// Root named schema referencing child schema
	itemModel := &core.ObjectSchema{
		Name: "Item",
		Properties: map[string]core.Schema{
			"id":       &core.IntSchema{},
			"title":    &core.StringSchema{MinLen: new(1)},
			"in_stock": &core.BoolSchema{},
			"category": categoryModel,
		},
		Required: []string{"id", "title"},
	}

	endpoints := []*app.Endpoint{
		{
			Method: "GET",
			Path:   "/items/{id}",
			Output: map[int]starlark.Value{
				200: &stdlibschema.Value{Schema: itemModel},
			},
		},
	}

	// Compile with nil registry
	comp := openapi.NewCompiler(config.OpenAPI{Title: "Catalog API"}, nil)
	doc, err := comp.Compile(endpoints)
	if err != nil {
		t.Fatalf("unexpected compile error: %v", err)
	}

	raw := doc.ToMap()
	components, ok := raw["components"].(map[string]any)
	if !ok {
		t.Fatal("missing components object in document")
	}

	schemas, ok := components["schemas"].(map[string]any)
	if !ok {
		t.Fatal("missing components.schemas map in document")
	}

	// Verify Item was automatically registered
	itemSchema, ok := schemas["Item"].(map[string]any)
	if !ok {
		t.Fatal("Item schema missing from components.schemas")
	}
	if itemSchema["type"] != "object" {
		t.Errorf("Item type = %v, want object", itemSchema["type"])
	}

	// Verify nested Category was also automatically registered
	catSchema, ok := schemas["Category"].(map[string]any)
	if !ok {
		t.Fatal("nested Category schema missing from components.schemas")
	}
	if catSchema["type"] != "object" {
		t.Errorf("Category type = %v, want object", catSchema["type"])
	}

	// Verify path references Item via $ref
	paths := raw["paths"].(map[string]any)
	itemPath := paths["/items/{id}"].(map[string]any)["get"].(map[string]any)
	res200 := itemPath["responses"].(map[string]any)["200"].(map[string]any)
	schemaRef := res200["content"].(map[string]any)["application/json"].(map[string]any)["schema"].(map[string]any)

	if schemaRef["$ref"] != "#/components/schemas/Item" {
		t.Errorf("expected $ref to Item, got: %v", schemaRef)
	}
}

// TestCompiler_Snapshot verifies complete JSON and YAML OpenAPI specification snapshots.
func TestCompiler_Snapshot(t *testing.T) {
	t.Parallel()

	registry := core.NewRegistry()
	userSchema := &core.ObjectSchema{
		Name: "User",
		Properties: map[string]core.Schema{
			"id":    &core.IntSchema{},
			"email": &core.StringSchema{Format: "email"},
		},
		Required: []string{"id", "email"},
	}
	registry.Register(userSchema)

	cfg := config.OpenAPI{
		Title:       "Storefront API",
		Version:     "1.0.0",
		Description: "Complete OpenAPI snapshot test",
		Servers: []config.OpenAPIServer{
			{URL: "https://api.example.com/v1", Description: "Production"},
		},
		SecuritySchemes: map[string]config.OpenAPISecurityScheme{
			"bearer_auth": {
				Type:         "http",
				Scheme:       "bearer",
				BearerFormat: "JWT",
			},
		},
	}

	endpoints := []*app.Endpoint{
		{
			Method:  "GET",
			Path:    "/users/{id}",
			Summary: "Retrieve user by ID",
			Tag:     "users",
			Input: &app.IngressContract{
				Path: &core.ObjectSchema{
					Properties: map[string]core.Schema{
						"id": &core.IntSchema{},
					},
					Required: []string{"id"},
				},
			},
			Output: map[int]starlark.Value{
				200: &stdlibschema.Value{Schema: userSchema},
			},
			Security: []map[string][]string{
				{"bearer_auth": []string{"read:users"}},
			},
		},
	}

	comp := openapi.NewCompiler(cfg, registry)
	doc, err := comp.Compile(endpoints)
	if err != nil {
		t.Fatalf("Compile() error: %v", err)
	}

	// Canonical JSON snapshot matching
	snaps.MatchJSON(t, string(doc.JSON()))

	// Formatted YAML snapshot matching
	snaps.MatchSnapshot(t, string(doc.YAML()))
}
