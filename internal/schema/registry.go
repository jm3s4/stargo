package schema

import (
	"sync"
)

// Registry collects and indexes named schemas for OpenAPI #/components/schemas generation.
type Registry struct {
	mu      sync.RWMutex
	schemas map[string]*ObjectSchema
}

// NewRegistry initializes an empty component schema registry.
func NewRegistry() *Registry {
	return &Registry{
		schemas: make(map[string]*ObjectSchema),
	}
}

// Register stores a named schema in the registry. Anonymous schemas are ignored.
func (r *Registry) Register(schema *ObjectSchema) {
	if schema == nil || !schema.IsNamed() {
		return
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	r.schemas[schema.Name] = schema
}

// Get retrieves a registered component schema by name.
func (r *Registry) Get(name string) (*ObjectSchema, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	s, ok := r.schemas[name]
	return s, ok
}

// ExportComponents outputs the map used under components.schemas in OpenAPI 3.2.
func (r *Registry) ExportComponents() map[string]any {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make(map[string]any, len(r.schemas))
	for name, s := range r.schemas {
		out[name] = s.FullSchema()
	}
	return out
}
