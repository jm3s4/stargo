package openapi

import (
	"crypto/sha256"
	"encoding/hex"
	stdhttp "net/http"
	"strings"
)

// ComputeETag calculates an RFC 9110 compliant entity tag using the SHA-256 hash of data.
func ComputeETag(data []byte) string {
	sum := sha256.Sum256(data)
	return `"` + hex.EncodeToString(sum[:]) + `"`
}

// CheckETag reports whether the incoming request contains an If-None-Match header
// matching the provided entity tag. It supports wildcards and weak validators.
func CheckETag(req *stdhttp.Request, etag string) bool {
	ifNoneMatch := req.Header.Get("If-None-Match")
	if ifNoneMatch == "" {
		return false
	}

	cleanTarget := strings.Trim(etag, `"`)
	for _, candidate := range strings.Split(ifNoneMatch, ",") {
		tag := strings.TrimSpace(candidate)
		if tag == "*" {
			return true
		}
		tag = strings.TrimPrefix(tag, "W/")
		tag = strings.Trim(tag, `"`)
		if tag == cleanTarget {
			return true
		}
	}

	return false
}

// ServeCachedData writes payload bytes with ETag and Cache-Control headers, returning
// an HTTP 304 Not Modified response if the client holds a matching validator.
func ServeCachedData(writer stdhttp.ResponseWriter, req *stdhttp.Request, contentType string, data []byte, etag string) {
	writer.Header().Set("ETag", etag)
	writer.Header().Set("Cache-Control", "public, max-age=0, must-revalidate")

	if CheckETag(req, etag) {
		writer.WriteHeader(stdhttp.StatusNotModified)
		return
	}

	writer.Header().Set("Content-Type", contentType)
	writer.WriteHeader(stdhttp.StatusOK)
	_, _ = writer.Write(data)
}
