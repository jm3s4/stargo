package schema_test

import (
	"testing"

	"github.com/ju4n97/stargo/internal/schema"
)

// TestFileSchema_Validate verifies multipart file constraints including size limits and allowed MIME types.
func TestFileSchema_Validate(t *testing.T) {
	t.Parallel()

	fileSchema := &schema.FileSchema{
		MaxSize:      1024 * 1024,
		AllowedTypes: []string{"image/png", "image/jpeg"},
	}

	t.Run("valid upload descriptor", func(t *testing.T) {
		t.Parallel()

		file := &schema.FileDescriptor{
			Filename: "avatar.png",
			Size:     512,
			MIMEType: "image/png",
		}
		if errs := fileSchema.Validate(file, "body.avatar"); len(errs) != 0 {
			t.Fatalf("expected 0 violations, got: %v", errs)
		}
	})

	t.Run("oversized file rejected", func(t *testing.T) {
		t.Parallel()

		file := &schema.FileDescriptor{
			Filename: "large.png",
			Size:     2 * 1024 * 1024,
			MIMEType: "image/png",
		}
		errs := fileSchema.Validate(file, "body.avatar")
		if len(errs) != 1 || errs[0].Code != "validation.file.max_size" {
			t.Fatalf("expected validation.file.max_size, got: %v", errs)
		}
	})

	t.Run("disallowed MIME type rejected", func(t *testing.T) {
		t.Parallel()

		file := &schema.FileDescriptor{
			Filename: "document.pdf",
			Size:     1024,
			MIMEType: "application/pdf",
		}
		errs := fileSchema.Validate(file, "body.avatar")
		if len(errs) != 1 || errs[0].Code != "validation.file.mime_type" {
			t.Fatalf("expected validation.file.mime_type, got: %v", errs)
		}
	})
}
