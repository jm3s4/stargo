package openapi

import (
	"embed"
	"fmt"
	"html/template"
	stdhttp "net/http"
)

//go:embed templates/*.html
var templatesFS embed.FS

type uiParams struct {
	Title   string
	SpecURL string
}

// Scalar renders the embedded Scalar interactive documentation viewer.
func Scalar(specURL, title string) stdhttp.Handler {
	return renderEmbeddedTemplate("templates/scalar.html", specURL, title)
}

// Swagger renders the embedded Swagger UI interactive documentation viewer.
func Swagger(specURL, title string) stdhttp.Handler {
	return renderEmbeddedTemplate("templates/swagger.html", specURL, title)
}

// Redoc renders the embedded Redoc API viewer.
func Redoc(specURL, title string) stdhttp.Handler {
	return renderEmbeddedTemplate("templates/redoc.html", specURL, title)
}

// Elements renders the embedded Stoplight Elements API viewer.
func Elements(specURL, title string) stdhttp.Handler {
	return renderEmbeddedTemplate("templates/elements.html", specURL, title)
}

func renderEmbeddedTemplate(tmplPath, specURL, title string) stdhttp.Handler {
	tmpl := template.Must(template.ParseFS(templatesFS, tmplPath))

	return stdhttp.HandlerFunc(func(writer stdhttp.ResponseWriter, req *stdhttp.Request) {
		writer.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = tmpl.Execute(writer, uiParams{Title: title, SpecURL: specURL})
	})
}

// Custom renders a custom HTML documentation portal from a provided template string.
func Custom(templateContent, specURL, title string) (stdhttp.Handler, error) {
	tmpl, err := template.New("custom_portal").Parse(templateContent)
	if err != nil {
		return nil, fmt.Errorf("parse custom portal template: %w", err)
	}

	return stdhttp.HandlerFunc(func(writer stdhttp.ResponseWriter, req *stdhttp.Request) {
		writer.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = tmpl.Execute(writer, uiParams{Title: title, SpecURL: specURL})
	}), nil
}
