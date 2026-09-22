package server

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ju4n97/stargo/internal/app"
	"github.com/ju4n97/stargo/internal/config"
	"github.com/ju4n97/stargo/internal/i18n"
	"github.com/ju4n97/stargo/internal/openapi"
	"github.com/ju4n97/stargo/internal/runtime"
)

// Server coordinates listener lifecycle, access logging, CORS, and endpoint dispatch.
type Server struct {
	cfg        config.Server
	pipeline   *Pipeline
	endpoints  []*app.Endpoint
	openAPIDoc *openapi.Document
	httpServer *http.Server
}

// NewServer constructs an HTTP server with strict network limits and compiled OpenAPI assets.
func NewServer(
	cfg config.Server,
	engine *runtime.Engine,
	bundle *i18n.Bundle,
	endpoints []*app.Endpoint,
	openAPIDoc *openapi.Document,
) *Server {
	if bundle == nil {
		bundle = i18n.DefaultBundle()
	}

	pipeline := NewPipeline(engine, bundle, cfg.MaxBodySize.Bytes())
	s := &Server{
		cfg:        cfg,
		pipeline:   pipeline,
		endpoints:  endpoints,
		openAPIDoc: openAPIDoc,
	}

	s.httpServer = &http.Server{
		Addr:              net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
		Handler:           s.routesHandler(),
		ReadHeaderTimeout: cfg.ReadHeaderTimeout.Duration(),
		ReadTimeout:       cfg.ReadTimeout.Duration(),
		WriteTimeout:      cfg.WriteTimeout.Duration(),
		IdleTimeout:       cfg.IdleTimeout.Duration(),
	}

	if cfg.TLS.Enabled {
		s.httpServer.TLSConfig = &tls.Config{
			MinVersion: tls.VersionTLS13,
		}
	}

	return s
}

// Handler returns the root HTTP handler wrapped with middleware.
func (s *Server) Handler() http.Handler {
	return s.httpServer.Handler
}

// routesHandler builds the ServeMux with native spec caching, UI portals, and pipeline dispatch.
func (s *Server) routesHandler() http.Handler {
	mux := http.NewServeMux()

	for _, ep := range s.endpoints {
		routePath := ep.Path
		if strings.HasSuffix(routePath, "/") {
			routePath += "{$}"
		}
		pattern := ep.Method + " " + routePath
		capturedEndpoint := ep

		// Direct native OpenAPI specification handler
		if specHandler, ok := ep.Handler.(*openapi.SpecHandler); ok {
			mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
				if s.openAPIDoc == nil {
					http.Error(w, "OpenAPI specification not available", http.StatusServiceUnavailable)
					return
				}
				if specHandler.Format == openapi.FormatYAML {
					openapi.ServeCachedData(w, r, "application/yaml", s.openAPIDoc.YAML(), s.openAPIDoc.ETag())
				} else {
					openapi.ServeCachedData(w, r, "application/json", s.openAPIDoc.JSON(), s.openAPIDoc.ETag())
				}
			})
			continue
		}

		// Direct native UI Portal handler
		if uiHandler, ok := ep.Handler.(*openapi.UIHandler); ok {
			nativeHandler, err := uiHandler.HTTPHandler()
			if err != nil {
				slog.Error("failed to construct UI portal handler", "error", err, "path", ep.Path)
				continue
			}
			mux.Handle(pattern, nativeHandler)
			continue
		}

		// User procedural Starlark handlers
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			pathParams := make(map[string]any)
			for seg := range strings.SplitSeq(capturedEndpoint.Path, "/") {
				if strings.HasPrefix(seg, "{") && strings.HasSuffix(seg, "}") {
					name := strings.TrimSuffix(strings.TrimPrefix(seg, "{"), "}")
					name = strings.TrimSuffix(name, "...")
					pathParams[name] = r.PathValue(name)
				}
			}
			s.pipeline.ServeEndpoint(w, r, capturedEndpoint, pathParams)
		})
	}

	// Root catch-all for 405 and 404
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		allowed := s.findAllowedMethods(r.URL.Path)
		if len(allowed) > 0 {
			w.Header().Set("Allow", strings.Join(allowed, ", "))
			s.pipeline.writeProblem(
				w,
				r,
				http.StatusMethodNotAllowed,
				fmt.Sprintf("Method %s not allowed for %s", r.Method, r.URL.Path),
				nil,
			)
			return
		}
		s.pipeline.writeProblem(w, r, http.StatusNotFound, fmt.Sprintf("Route %s not found", r.URL.Path), nil)
	})

	return s.accessLogMiddleware(s.corsMiddleware(mux))
}

// accessLogMiddleware logs incoming requests with status code, duration, and client IP.
func (s *Server) accessLogMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(sw, r)

		duration := time.Since(start)
		slog.InfoContext(r.Context(), "http_request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", sw.status,
			"duration", duration,
			"ip", r.RemoteAddr,
		)
	})
}

// statusWriter intercepts WriteHeader to record the HTTP status code.
type statusWriter struct {
	http.ResponseWriter
	status int
}

// WriteHeader captures the status code before forwarding.
func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

// Flush implements http.Flusher if supported by the underlying writer.
func (w *statusWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Start listens on the network address and blocks until ctx is canceled.
func (s *Server) Start(ctx context.Context) error {
	errChan := make(chan error, 1)

	go func() {
		var err error
		if s.cfg.TLS.Enabled {
			err = s.httpServer.ListenAndServeTLS(s.cfg.TLS.CertFile, s.cfg.TLS.KeyFile)
		} else {
			err = s.httpServer.ListenAndServe()
		}
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			errChan <- err
		}
		close(errChan)
	}()

	select {
	case err := <-errChan:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), s.cfg.ShutdownTimeout.Duration())
		defer cancel()
		return s.httpServer.Shutdown(shutdownCtx)
	}
}

// corsMiddleware sets CORS headers and handles preflight OPTIONS requests.
func (s *Server) corsMiddleware(next http.Handler) http.Handler {
	if !s.cfg.CORS.Enabled {
		return next
	}

	cors := s.cfg.CORS
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == "" {
			next.ServeHTTP(w, r)
			return
		}

		originAllowed := slices.Contains(cors.AllowedOrigins, "*") || slices.Contains(cors.AllowedOrigins, origin)
		if !originAllowed {
			next.ServeHTTP(w, r)
			return
		}

		if cors.AllowCredentials {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Vary", "Origin")
		} else if slices.Contains(cors.AllowedOrigins, "*") {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		} else {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
		}

		if len(cors.ExposedHeaders) > 0 {
			w.Header().Set("Access-Control-Expose-Headers", strings.Join(cors.ExposedHeaders, ", "))
		}

		if r.Method == http.MethodOptions {
			if len(cors.AllowedMethods) > 0 {
				w.Header().Set("Access-Control-Allow-Methods", strings.Join(cors.AllowedMethods, ", "))
			}
			if len(cors.AllowedHeaders) > 0 {
				w.Header().Set("Access-Control-Allow-Headers", strings.Join(cors.AllowedHeaders, ", "))
			}
			if cors.MaxAge > 0 {
				w.Header().Set("Access-Control-Max-Age", strconv.Itoa(int(cors.MaxAge.Duration().Seconds())))
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// findAllowedMethods returns all HTTP methods registered for the specified path pattern.
func (s *Server) findAllowedMethods(reqPath string) []string {
	var allowed []string
	cleanTarget := path.Clean("/" + strings.Trim(reqPath, "/"))

	for _, ep := range s.endpoints {
		if pathMatches(ep.Path, cleanTarget) {
			if !slices.Contains(allowed, ep.Method) {
				allowed = append(allowed, ep.Method)
			}
		}
	}
	slices.Sort(allowed)
	return allowed
}

// pathMatches checks if a request path satisfies a route pattern.
func pathMatches(routePattern, reqPath string) bool {
	cleanPattern := path.Clean("/" + strings.Trim(routePattern, "/"))
	cleanReq := path.Clean("/" + strings.Trim(reqPath, "/"))

	if cleanPattern == cleanReq {
		return true
	}

	rSegs := strings.Split(strings.Trim(cleanPattern, "/"), "/")
	uSegs := strings.Split(strings.Trim(cleanReq, "/"), "/")

	if len(rSegs) != len(uSegs) {
		return false
	}

	for i := range rSegs {
		if strings.HasPrefix(rSegs[i], "{") && strings.HasSuffix(rSegs[i], "}") {
			continue
		}
		if rSegs[i] != uSegs[i] {
			return false
		}
	}
	return true
}
