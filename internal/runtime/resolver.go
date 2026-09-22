package runtime

import (
	"errors"
	"fmt"
	"path"
	"strings"
)

// ModuleCategory identifies the origin domain of an imported module.
type ModuleCategory int

// Supported module categories.
const (
	CategoryInvalid      ModuleCategory = iota
	CategoryStd                         // @std//<module>.star
	CategoryNative                      // @native//<module>
	CategoryRootRelative                // //<path>.star
	CategoryRelative                    // ./<path>.star or ../<path>.star
	CategoryPackage                     // @<pkg>//<path>.star
)

// String returns the canonical category name.
func (c ModuleCategory) String() string {
	switch c {
	case CategoryStd:
		return "std"
	case CategoryNative:
		return "native"
	case CategoryRootRelative:
		return "root-relative"
	case CategoryRelative:
		return "relative"
	case CategoryPackage:
		return "package"
	default:
		return "invalid"
	}
}

// ResolvedModule represents a validated, normalized import specification.
type ResolvedModule struct {
	Category  ModuleCategory
	Name      string // Identifier: package name, std module, or native plugin
	Path      string // Normalized file path within its domain
	Canonical string // Globally unique cache key
}

// Resolver parses Starlark load() statements under a strict, universal grammar:
//
//	@[scope]//[filepath].[ext]
type Resolver struct {
	projectRoot string
}

// NewResolver initializes a new Resolver.
func NewResolver(projectRoot string) *Resolver {
	return &Resolver{projectRoot: path.Clean(projectRoot)}
}

// Resolve normalizes an import path and validates domain boundaries.
func (r *Resolver) Resolve(importPath, currentFile string) (ResolvedModule, error) {
	raw := strings.TrimSpace(importPath)
	if raw == "" {
		return ResolvedModule{}, errors.New("import path cannot be empty")
	}

	switch {
	// Standard library: @std//<name>.star
	case strings.HasPrefix(raw, "@std//"):
		name := strings.TrimPrefix(raw, "@std//")
		if !strings.HasSuffix(name, ".star") {
			return ResolvedModule{}, fmt.Errorf("standard library import %q must end with .star", raw)
		}
		name = strings.TrimSuffix(name, ".star")
		if name == "" || strings.Contains(name, "/") {
			return ResolvedModule{}, fmt.Errorf("invalid standard library module %q", raw)
		}
		return ResolvedModule{
			Category:  CategoryStd,
			Name:      name,
			Path:      name + ".star",
			Canonical: "@std//" + name + ".star",
		}, nil

	// Native Go module: @native//<name>
	case strings.HasPrefix(raw, "@native//"):
		name := strings.TrimPrefix(raw, "@native//")
		if name == "" || strings.Contains(name, "/") || strings.HasSuffix(name, ".star") {
			return ResolvedModule{}, fmt.Errorf("invalid native module %q: must be @native//<name> without .star", raw)
		}
		return ResolvedModule{
			Category:  CategoryNative,
			Name:      name,
			Path:      name,
			Canonical: "@native//" + name,
		}, nil

	// Project root import: //<path>.star
	case strings.HasPrefix(raw, "//"):
		subPath := strings.TrimLeft(strings.TrimPrefix(raw, "//"), "/")
		if !strings.HasSuffix(subPath, ".star") {
			return ResolvedModule{}, fmt.Errorf("project import %q must end with .star", raw)
		}
		clean, err := cleanSubpath(subPath)
		if err != nil {
			return ResolvedModule{}, fmt.Errorf("project import %q escapes workspace root", raw)
		}
		return ResolvedModule{
			Category:  CategoryRootRelative,
			Path:      clean,
			Canonical: "//" + clean,
		}, nil

	// Relative import: ./<path>.star or ../<path>.star
	case strings.HasPrefix(raw, "./"), strings.HasPrefix(raw, "../"):
		if currentFile == "" {
			return ResolvedModule{}, fmt.Errorf("relative import %q requires non-empty caller path", raw)
		}
		if !strings.HasSuffix(raw, ".star") {
			return ResolvedModule{}, fmt.Errorf("relative import %q must end with .star", raw)
		}
		callerDir := path.Dir(strings.TrimPrefix(currentFile, "//"))
		target := path.Clean(path.Join(callerDir, raw))
		if strings.HasPrefix(target, "..") || target == "." {
			return ResolvedModule{}, fmt.Errorf("relative import %q escapes workspace root", raw)
		}
		return ResolvedModule{
			Category:  CategoryRelative,
			Path:      target,
			Canonical: "//" + target,
		}, nil

	// External package: @<pkg>//<path>.star
	case strings.HasPrefix(raw, "@"):
		afterAt := strings.TrimPrefix(raw, "@")
		pkgName, subPath, hasDoubleSlash := strings.Cut(afterAt, "//")

		if !hasDoubleSlash || pkgName == "" || strings.Contains(pkgName, "/") {
			return ResolvedModule{}, fmt.Errorf("invalid package import %q: must follow @<pkg>//<file>.star", raw)
		}
		if !strings.HasSuffix(subPath, ".star") {
			return ResolvedModule{}, fmt.Errorf("package import %q must end with .star", raw)
		}

		clean, err := cleanSubpath(subPath)
		if err != nil {
			return ResolvedModule{}, fmt.Errorf("package import %q escapes package root", raw)
		}

		if strings.HasPrefix(clean, "internal/") || strings.HasPrefix(path.Base(clean), "_") {
			return ResolvedModule{}, fmt.Errorf("cannot import private module %q from package @%s", clean, pkgName)
		}

		return ResolvedModule{
			Category:  CategoryPackage,
			Name:      pkgName,
			Path:      clean,
			Canonical: fmt.Sprintf("@%s//%s", pkgName, clean),
		}, nil

	default:
		return ResolvedModule{}, fmt.Errorf("unrecognized import syntax %q: must start with @std//, @native//, //, ./, or @<pkg>//", raw)
	}
}

// cleanSubpath prevents directory traversal attacks.
func cleanSubpath(p string) (string, error) {
	clean := path.Clean(p)
	if clean == ".." || strings.HasPrefix(clean, "../") {
		return "", errors.New("path escapes boundary")
	}
	return clean, nil
}
