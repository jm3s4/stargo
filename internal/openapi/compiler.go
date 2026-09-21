package openapi

import (
	"encoding/json"
	"fmt"
	stdhttp "net/http"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/ju4n97/stargo/internal/config"
	core "github.com/ju4n97/stargo/internal/schema"
	"github.com/ju4n97/stargo/internal/stdlib/problem"
	"github.com/ju4n97/stargo/internal/stdlib/route"
	stdlibschema "github.com/ju4n97/stargo/internal/stdlib/schema"
	"github.com/ju4n97/stargo/internal/stdlib/stream"
)

// Document wraps a compiled OpenAPI 3.2 specification tree.
type Document struct {
	raw  map[string]any
	json []byte
	yaml []byte
	etag string
}

// ToMap returns the compiled OpenAPI document as a generic map.
func (d *Document) ToMap() map[string]any {
	return d.raw
}

// JSON returns the compiled OpenAPI document encoded as formatted JSON.
func (d *Document) JSON() []byte {
	return d.json
}

// YAML returns the compiled OpenAPI document encoded as YAML.
func (d *Document) YAML() []byte {
	return d.yaml
}

// ETag returns the entity tag associated with the compiled document.
func (d *Document) ETag() string {
	return d.etag
}

// Compiler builds OpenAPI 3.2 documents from routes, schemas, and configuration.
type Compiler struct {
	cfg      config.OpenAPI
	registry *core.Registry
}

// NewCompiler initializes a Compiler instance.
func NewCompiler(cfg config.OpenAPI, registry *core.Registry) *Compiler {
	if registry == nil {
		registry = core.NewRegistry()
	}
	return &Compiler{
		cfg:      cfg,
		registry: registry,
	}
}

// Compile compiles registered endpoints into an immutable OpenAPI 3.2 Document.
func (c *Compiler) Compile(endpoints []*route.Endpoint) (*Document, error) {
	doc := make(map[string]any)
	doc["openapi"] = "3.2.0"

	// Info
	info := make(map[string]any)
	title := c.cfg.Title
	if title == "" {
		title = "StarGo API"
	}
	info["title"] = title

	version := c.cfg.Version
	if version == "" {
		version = "1.0.0"
	}
	info["version"] = version

	if c.cfg.Description != "" {
		info["description"] = c.cfg.Description
	}
	if c.cfg.TermsOfService != "" {
		info["termsOfService"] = c.cfg.TermsOfService
	}
	if c.cfg.Contact.Name != "" || c.cfg.Contact.Email != "" || c.cfg.Contact.URL != "" {
		contact := make(map[string]any)
		if c.cfg.Contact.Name != "" {
			contact["name"] = c.cfg.Contact.Name
		}
		if c.cfg.Contact.Email != "" {
			contact["email"] = c.cfg.Contact.Email
		}
		if c.cfg.Contact.URL != "" {
			contact["url"] = c.cfg.Contact.URL
		}
		info["contact"] = contact
	}
	if c.cfg.License.Name != "" {
		lic := map[string]any{"name": c.cfg.License.Name}
		if c.cfg.License.URL != "" {
			lic["url"] = c.cfg.License.URL
		}
		info["license"] = lic
	}
	doc["info"] = info

	// Servers
	if len(c.cfg.Servers) > 0 {
		var servers []map[string]any
		for _, s := range c.cfg.Servers {
			srv := map[string]any{"url": s.URL}
			if s.Description != "" {
				srv["description"] = s.Description
			}
			servers = append(servers, srv)
		}
		doc["servers"] = servers
	}

	// Paths & Operations
	pathsMap := make(map[string]any)
	tagsSeen := make(map[string]bool)
	hasProblemResponses := false

	for _, ep := range endpoints {
		if isDocumentationRoute(ep.Path) {
			continue
		}

		pathItem, exists := pathsMap[ep.Path].(map[string]any)
		if !exists {
			pathItem = make(map[string]any)
			pathsMap[ep.Path] = pathItem
		}

		methodKey := strings.ToLower(ep.Method)
		op := make(map[string]any)

		opID := ep.OperationID
		if opID == "" {
			opID = generateOperationID(ep.Method, ep.Path)
		}
		op["operationId"] = opID

		if ep.Summary != "" {
			op["summary"] = ep.Summary
		}
		if ep.Tag != "" {
			op["tags"] = []string{ep.Tag}
			tagsSeen[ep.Tag] = true
		}

		params := c.compileParameters(ep.Input)
		if len(params) > 0 {
			op["parameters"] = params
		}

		if ep.Input != nil && ep.Input.Body != nil {
			op["requestBody"] = c.compileRequestBody(ep.Input.Body)
		}

		responses, needsProblem := c.compileResponses(ep)
		if needsProblem {
			hasProblemResponses = true
		}
		op["responses"] = responses

		if len(ep.Security) > 0 {
			op["security"] = ep.Security
		}

		pathItem[methodKey] = op
	}
	doc["paths"] = pathsMap

	// Root tags catalog
	if len(tagsSeen) > 0 {
		var tagList []map[string]any
		var sortedTags []string
		for t := range tagsSeen {
			sortedTags = append(sortedTags, t)
		}
		sort.Strings(sortedTags)
		for _, t := range sortedTags {
			tagList = append(tagList, map[string]any{"name": t})
		}
		doc["tags"] = tagList
	}

	// Components
	components := make(map[string]any)
	componentSchemas := c.registry.ExportComponents()

	if hasProblemResponses {
		componentSchemas["ProblemDetails"] = problemDetailsSchema()
	}

	if len(componentSchemas) > 0 {
		components["schemas"] = componentSchemas
	}

	if len(c.cfg.SecuritySchemes) > 0 {
		secSchemes := make(map[string]any, len(c.cfg.SecuritySchemes))
		for name, ss := range c.cfg.SecuritySchemes {
			schemeObj := map[string]any{"type": ss.Type}
			if ss.Scheme != "" {
				schemeObj["scheme"] = ss.Scheme
			}
			if ss.BearerFormat != "" {
				schemeObj["bearerFormat"] = ss.BearerFormat
			}
			if ss.Description != "" {
				schemeObj["description"] = ss.Description
			}
			secSchemes[name] = schemeObj
		}
		components["securitySchemes"] = secSchemes
	}

	if len(components) > 0 {
		doc["components"] = components
	}

	jsonBytes, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("serialize openapi json: %w", err)
	}

	yamlBytes := []byte(emitYAML(doc, 0))
	etag := ComputeETag(jsonBytes)

	return &Document{
		raw:  doc,
		json: jsonBytes,
		yaml: yamlBytes,
		etag: etag,
	}, nil
}

// compileParameters converts path, query, and header schemas into OpenAPI parameter definitions.
func (c *Compiler) compileParameters(input *route.IngressContract) []map[string]any {
	if input == nil {
		return nil
	}

	var params []map[string]any

	if input.Path != nil {
		if obj, ok := input.Path.(*core.ObjectSchema); ok {
			for name, s := range obj.Properties {
				p := map[string]any{
					"name":     name,
					"in":       "path",
					"required": true,
					"schema":   s.OpenAPISchema(),
				}
				if s.Description() != "" {
					p["description"] = s.Description()
				}
				params = append(params, p)
			}
		}
	}

	if input.Query != nil {
		if obj, ok := input.Query.(*core.ObjectSchema); ok {
			for name, s := range obj.Properties {
				p := map[string]any{
					"name":     name,
					"in":       "query",
					"required": slices.Contains(obj.Required, name),
					"schema":   s.OpenAPISchema(),
				}
				if s.Description() != "" {
					p["description"] = s.Description()
				}
				params = append(params, p)
			}
		}
	}

	if input.Header != nil {
		if obj, ok := input.Header.(*core.ObjectSchema); ok {
			for name, s := range obj.Properties {
				p := map[string]any{
					"name":     name,
					"in":       "header",
					"required": slices.Contains(obj.Required, name),
					"schema":   s.OpenAPISchema(),
				}
				if s.Description() != "" {
					p["description"] = s.Description()
				}
				params = append(params, p)
			}
		}
	}

	return params
}

// compileRequestBody converts a request body schema into an OpenAPI requestBody definition.
func (c *Compiler) compileRequestBody(bodySchema core.Schema) map[string]any {
	rb := make(map[string]any)
	rb["required"] = true

	content := make(map[string]any)
	if bodySchema.Kind() == core.KindFile {
		content["multipart/form-data"] = map[string]any{
			"schema": bodySchema.OpenAPISchema(),
		}
	} else {
		content["application/json"] = map[string]any{
			"schema": bodySchema.OpenAPISchema(),
		}
	}

	rb["content"] = content
	if bodySchema.Description() != "" {
		rb["description"] = bodySchema.Description()
	}
	return rb
}

// compileResponses converts an endpoint's output definitions into OpenAPI response objects.
func (c *Compiler) compileResponses(ep *route.Endpoint) (map[string]any, bool) {
	responses := make(map[string]any)
	needsProblem := false

	if ep.Input != nil && (ep.Input.Path != nil || ep.Input.Query != nil || ep.Input.Header != nil || ep.Input.Body != nil) {
		responses["422"] = map[string]any{
			"description": "Validation failure",
			"content": map[string]any{
				"application/problem+json": map[string]any{
					"schema": map[string]any{"$ref": "#/components/schemas/ProblemDetails"},
				},
			},
		}
		needsProblem = true
	}

	for status, outVal := range ep.Output {
		codeStr := strconv.Itoa(status)
		desc := stdhttp.StatusText(status)
		if desc == "" {
			desc = "Response " + codeStr
		}

		respObj := map[string]any{"description": desc}
		content := make(map[string]any)

		if schemaVal, ok := stdlibschema.ExtractSchema(outVal); ok == nil {
			content["application/json"] = map[string]any{
				"schema": schemaVal.OpenAPISchema(),
			}
			respObj["content"] = content
		} else if streamVal, ok := stream.ExtractStream(outVal); ok {
			switch streamVal.StreamType {
			case stream.TypeSSE:
				media := make(map[string]any)
				if streamVal.Schema != nil {
					media["itemSchema"] = streamVal.Schema.OpenAPISchema()
				}
				content["text/event-stream"] = media
			case stream.TypeNDJSON:
				media := make(map[string]any)
				if streamVal.Schema != nil {
					media["itemSchema"] = streamVal.Schema.OpenAPISchema()
				}
				content["application/x-ndjson"] = media
			case stream.TypeRaw:
				ct := streamVal.ContentType
				if ct == "" {
					ct = "application/octet-stream"
				}
				content[ct] = map[string]any{
					"schema": map[string]any{"type": "string", "format": "binary"},
				}
			}
			respObj["content"] = content
		} else if _, isProblem := problem.ExtractProblem(outVal); isProblem || status >= 400 {
			content["application/problem+json"] = map[string]any{
				"schema": map[string]any{"$ref": "#/components/schemas/ProblemDetails"},
			}
			respObj["content"] = content
			needsProblem = true
		}

		responses[codeStr] = respObj
	}

	if len(responses) == 0 {
		responses["200"] = map[string]any{"description": "OK"}
	}

	return responses, needsProblem
}

// generateOperationID generates a stable operation ID from an HTTP method and route path.
func generateOperationID(method, routePath string) string {
	parts := strings.Split(strings.Trim(routePath, "/"), "/")
	var cleaned []string
	for _, p := range parts {
		if strings.HasPrefix(p, "{") && strings.HasSuffix(p, "}") {
			cleaned = append(cleaned, "by", strings.TrimSuffix(strings.TrimPrefix(p, "{"), "}"))
		} else {
			cleaned = append(cleaned, p)
		}
	}
	return strings.ToLower(method) + "_" + strings.Join(cleaned, "_")
}

// problemDetailsSchema returns the OpenAPI schema for RFC 9457-style problem details responses.
func problemDetailsSchema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"type":     map[string]any{"type": "string", "format": "uri"},
			"title":    map[string]any{"type": "string"},
			"status":   map[string]any{"type": "integer"},
			"detail":   map[string]any{"type": "string"},
			"instance": map[string]any{"type": "string", "format": "uri"},
			"invalid_params": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"name":   map[string]any{"type": "string"},
						"code":   map[string]any{"type": "string"},
						"reason": map[string]any{"type": "string"},
					},
					"required": []string{"name", "code", "reason"},
				},
			},
		},
		"required": []string{"type", "title", "status"},
	}
}

// isDocumentationRoute reports whether the path is reserved for API documentation endpoints.
func isDocumentationRoute(p string) bool {
	clean := strings.ToLower(p)
	return strings.HasSuffix(clean, "/openapi.json") ||
		strings.HasSuffix(clean, "/openapi.yaml") ||
		strings.HasSuffix(clean, "/docs") ||
		strings.HasSuffix(clean, "/swagger") ||
		strings.HasSuffix(clean, "/redoc") ||
		strings.HasSuffix(clean, "/elements")
}

// emitYAML formats an arbitrary data structure into clean, indented YAML text.
// It uses reflection to ensure slices of concrete types (e.g. []map[string]any)
// format as valid YAML lists rather than raw Go debug text.
func emitYAML(data any, depth int) string {
	if data == nil {
		return "null\n"
	}

	val := reflect.ValueOf(data)
	indent := strings.Repeat("  ", depth)

	switch val.Kind() {
	case reflect.Map:
		if val.Len() == 0 {
			return "{}\n"
		}
		var sb strings.Builder
		if depth > 0 {
			sb.WriteString("\n")
		}

		keys := make([]string, 0, val.Len())
		for _, k := range val.MapKeys() {
			keys = append(keys, fmt.Sprintf("%v", k.Interface()))
		}
		sort.Strings(keys)

		for _, k := range keys {
			v := val.MapIndex(reflect.ValueOf(k)).Interface()
			sb.WriteString(indent)
			sb.WriteString(k)
			sb.WriteString(": ")
			vVal := reflect.ValueOf(v)
			if vVal.IsValid() && (vVal.Kind() == reflect.Map || vVal.Kind() == reflect.Slice) {
				sb.WriteString(emitYAML(v, depth+1))
			} else {
				sb.WriteString(formatYAMLScalar(v))
				sb.WriteString("\n")
			}
		}
		return sb.String()

	case reflect.Slice:
		if val.Len() == 0 {
			return "[]\n"
		}
		var sb strings.Builder
		sb.WriteString("\n")
		for i := 0; i < val.Len(); i++ {
			item := val.Index(i).Interface()
			itemVal := reflect.ValueOf(item)
			sb.WriteString(indent)
			sb.WriteString("- ")

			if itemVal.IsValid() && itemVal.Kind() == reflect.Map {
				// Format map elements inline under the list marker
				itemYAML := emitYAML(item, depth+1)
				trimmed := strings.TrimPrefix(itemYAML, "\n"+indent+"  ")
				sb.WriteString(trimmed)
			} else if itemVal.IsValid() && itemVal.Kind() == reflect.Slice {
				sb.WriteString(emitYAML(item, depth+1))
			} else {
				sb.WriteString(formatYAMLScalar(item))
				sb.WriteString("\n")
			}
		}
		return sb.String()

	default:
		return formatYAMLScalar(data) + "\n"
	}
}

// formatYAMLScalar converts a scalar value into its YAML representation.
func formatYAMLScalar(val any) string {
	if val == nil {
		return "null"
	}
	switch v := val.(type) {
	case string:
		if strings.ContainsAny(v, ":#{}[]\n,*&?|-<>=!%@`") || v == "" || v == "true" || v == "false" || v == "null" {
			return `"` + strings.ReplaceAll(v, `"`, `\"`) + `"`
		}
		return v
	case bool:
		if v {
			return "true"
		}
		return "false"
	default:
		return fmt.Sprintf("%v", v)
	}
}
