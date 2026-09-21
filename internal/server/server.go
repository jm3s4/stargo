package server

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	stdhttp "net/http"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/ju4n97/stargo/internal/config"
	"github.com/ju4n97/stargo/internal/i18n"
	"github.com/ju4n97/stargo/internal/runtime"
	"github.com/ju4n97/stargo/internal/stdlib/route"
)

// Server coordinates listener lifecycle, CORS, and endpoint dispatch.
type Server struct {
	cfg        config.Server
	pipeline   *Pipeline
	endpoints  []*route.Endpoint
	httpServer *stdhttp.Server
}

// NewServer constructs an HTTP server with strict network limits.
func NewServer(cfg config.Server, engine *runtime.Engine, bundle *i18n.Bundle, endpoints []*route.Endpoint) *Server {
	if bundle == nil {
		bundle = i18n.DefaultBundle()
	}

	pipeline := NewPipeline(engine, bundle, cfg.MaxBodySize.Bytes())
	s := &Server{
		cfg:       cfg,
		pipeline:  pipeline,
		endpoints: endpoints,
	}

	s.httpServer = &stdhttp.Server{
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

// Handler returns the root HTTP handler wrapped with CORS middleware.
func (s *Server) Handler() stdhttp.Handler {
	return s.httpServer.Handler
}

func (s *Server) routesHandler() stdhttp.Handler {
	mux := stdhttp.NewServeMux()

	for _, ep := range s.endpoints {
		pattern := ep.Method + " " + ep.Path
		capturedEndpoint := ep

		mux.HandleFunc(pattern, func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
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

	// Root catch-all
	mux.HandleFunc("/", func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		allowed := s.findAllowedMethods(r.URL.Path)
		if len(allowed) > 0 {
			w.Header().Set("Allow", strings.Join(allowed, ", "))
			s.pipeline.writeProblem(
				w,
				r,
				stdhttp.StatusMethodNotAllowed,
				fmt.Sprintf("Method %s not allowed for %s", r.Method, r.URL.Path),
				nil,
			)
			return
		}
		s.pipeline.writeProblem(w, r, stdhttp.StatusNotFound, fmt.Sprintf("Route %s not found", r.URL.Path), nil)
	})

	return s.corsMiddleware(mux)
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
		if err != nil && !errors.Is(err, stdhttp.ErrServerClosed) {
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

func (s *Server) corsMiddleware(next stdhttp.Handler) stdhttp.Handler {
	if !s.cfg.CORS.Enabled {
		return next
	}

	cors := s.cfg.CORS
	return stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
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

		if r.Method == stdhttp.MethodOptions {
			if len(cors.AllowedMethods) > 0 {
				w.Header().Set("Access-Control-Allow-Methods", strings.Join(cors.AllowedMethods, ", "))
			}
			if len(cors.AllowedHeaders) > 0 {
				w.Header().Set("Access-Control-Allow-Headers", strings.Join(cors.AllowedHeaders, ", "))
			}
			if cors.MaxAge > 0 {
				w.Header().Set("Access-Control-Max-Age", strconv.Itoa(int(cors.MaxAge.Duration().Seconds())))
			}
			w.WriteHeader(stdhttp.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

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

func pathMatches(routePattern, reqPath string) bool {
	rSegs := strings.Split(strings.Trim(routePattern, "/"), "/")
	uSegs := strings.Split(strings.Trim(reqPath, "/"), "/")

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
