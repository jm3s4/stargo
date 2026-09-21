package schema

import (
	"encoding/json"
	"errors"
	"fmt"
)

// ListSchema implements [Schema] for arrays.
type ListSchema struct {
	Desc        string
	Item        Schema
	MinItems    *int
	MaxItems    *int
	UniqueItems bool
}

// Kind implements [Schema].
func (s *ListSchema) Kind() Kind {
	return KindList
}

// Description implements [Schema].
func (s *ListSchema) Description() string {
	return s.Desc
}

// Validate implements [Validator].
// It checks array lengths, uniqueness, and validates elements recursively.
func (s *ListSchema) Validate(val any, path string) []InvalidParam {
	if val == nil {
		return []InvalidParam{violation(path, "validation.null")}
	}

	list, ok := val.([]any)
	if !ok {
		return []InvalidParam{violation(path, "validation.type.array", map[string]any{"received": fmt.Sprintf("%T", val)})}
	}

	var errs []InvalidParam
	count := len(list)

	if s.MinItems != nil && count < *s.MinItems {
		errs = append(errs, violation(path, "validation.array.min_items", map[string]any{"min": *s.MinItems, "actual": count}))
	}

	if s.MaxItems != nil && count > *s.MaxItems {
		errs = append(errs, violation(path, "validation.array.max_items", map[string]any{"max": *s.MaxItems, "actual": count}))
	}

	if s.UniqueItems && count > 1 {
		seen := make(map[string]int)
		for i, item := range list {
			serialized, err := json.Marshal(item)
			if err != nil {
				continue
			}
			key := string(serialized)
			if prevIndex, exists := seen[key]; exists {
				errs = append(
					errs,
					violation(fmt.Sprintf("%s[%d]", path, i), "validation.array.unique_items", map[string]any{"index": prevIndex}),
				)
				break
			}
			seen[key] = i
		}
	}

	for i, item := range list {
		indexPath := fmt.Sprintf("%s[%d]", path, i)
		itemErrs := s.Item.Validate(item, indexPath)
		errs = append(errs, itemErrs...)
	}

	return errs
}

// Coerce implements [Coercer].
// It coerces each slice item using the Item schema.
func (s *ListSchema) Coerce(val any) (any, error) {
	if val == nil {
		return nil, errors.New("array value is required")
	}

	switch list := val.(type) {
	case []any:
		out := make([]any, len(list))
		for i, item := range list {
			coerced, err := s.Item.Coerce(item)
			if err != nil {
				return nil, fmt.Errorf("item [%d]: %w", i, err)
			}
			out[i] = coerced
		}
		return out, nil
	case []string:
		out := make([]any, len(list))
		for i, item := range list {
			coerced, err := s.Item.Coerce(item)
			if err != nil {
				return nil, fmt.Errorf("item [%d]: %w", i, err)
			}
			out[i] = coerced
		}
		return out, nil
	default:
		return nil, fmt.Errorf("cannot coerce type %T to array", val)
	}
}

// Mask implements [Masker].
// It strips undeclared fields across all slice items.
func (s *ListSchema) Mask(val any) any {
	if val == nil {
		return nil
	}

	srcList, ok := val.([]any)
	if !ok {
		return val
	}

	out := make([]any, len(srcList))
	for i, item := range srcList {
		out[i] = s.Item.Mask(item)
	}

	return out
}

// OpenAPISchema implements [OpenAPIExporter].
func (s *ListSchema) OpenAPISchema() map[string]any {
	m := map[string]any{
		"type":  "array",
		"items": s.Item.OpenAPISchema(),
	}

	if s.Desc != "" {
		m["description"] = s.Desc
	}
	if s.MinItems != nil {
		m["minItems"] = *s.MinItems
	}
	if s.MaxItems != nil {
		m["maxItems"] = *s.MaxItems
	}
	if s.UniqueItems {
		m["uniqueItems"] = true
	}

	return m
}
