package schema

import (
	"fmt"
	"slices"
)

// FileDescriptor contains metadata and byte content for an uploaded multipart file.
type FileDescriptor struct {
	Filename string
	Size     int64
	MIMEType string
	TempPath string
	Data     []byte
}

// FileSchema implements [Schema] for uploaded file descriptors.
type FileSchema struct {
	Desc         string
	MaxSize      int64
	AllowedTypes []string
}

// Kind implements [Schema].
func (s *FileSchema) Kind() Kind {
	return KindFile
}

// Description implements [Schema].
func (s *FileSchema) Description() string {
	return s.Desc
}

// Validate implements [Validator].
func (s *FileSchema) Validate(val any, path string) []InvalidParam {
	if val == nil {
		return []InvalidParam{violation(path, "validation.null")}
	}

	file, ok := val.(*FileDescriptor)
	if !ok {
		return []InvalidParam{violation(path, "validation.type.file")}
	}

	var errs []InvalidParam

	if s.MaxSize > 0 && file.Size > s.MaxSize {
		errs = append(errs, violation(path, "validation.file.max_size", map[string]any{"size": file.Size, "max": s.MaxSize}))
	}

	if len(s.AllowedTypes) > 0 && !slices.Contains(s.AllowedTypes, file.MIMEType) {
		errs = append(
			errs,
			violation(
				path,
				"validation.file.mime_type",
				map[string]any{"mime": file.MIMEType, "choices": fmt.Sprintf("%v", s.AllowedTypes)},
			),
		)
	}

	return errs
}

// Coerce implements [Coercer].
// It ensures the input is a valid *FileDescriptor pointer.
func (s *FileSchema) Coerce(val any) (any, error) {
	if file, ok := val.(*FileDescriptor); ok {
		return file, nil
	}
	return nil, fmt.Errorf("expected *FileDescriptor, received %T", val)
}

// Mask implements [Masker].
func (s *FileSchema) Mask(val any) any {
	return val
}

// OpenAPISchema implements [OpenAPIExporter].
func (s *FileSchema) OpenAPISchema() map[string]any {
	m := map[string]any{
		"type":   "string",
		"format": "binary",
	}

	if s.Desc != "" {
		m["description"] = s.Desc
	}

	return m
}
