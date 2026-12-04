// Package server builds the Gofi router for the service and owns its
// lifecycle.
package server

import (
	"context"
	"log/slog"
	"time"

	"github.com/michaelolof/gofi"
	"github.com/michaelolof/gofi/fluid"
	gofimw "github.com/michaelolof/gofi/middleware"

	"example.com/projectsvc/internal/http/deps"
	"example.com/projectsvc/internal/http/middleware"
	"example.com/projectsvc/internal/http/routes"
	"example.com/projectsvc/internal/http/schemas"
)

type Args struct {
	Addr        string
	CORSOrigins string
	Deps        deps.Deps
	Log         *slog.Logger
}

type Server struct {
	router gofi.Router
	addr   string
}

// New builds the router: limits, specs, dependencies, global middleware, error
// handler, routes and docs, in that order.
func New(args Args) (*Server, error) {
	cors, err := gofimw.CORS(gofimw.CORSConfig{
		AllowOrigins: args.CORSOrigins,
		AllowHeaders: "authorization, content-type",
	})
	if err != nil {
		return nil, err
	}

	r := gofi.NewRouter()
	r.Configure(gofi.Config{
		BodyLimit:      4 << 20,
		ReadTimeout:    30 * time.Second,
		WriteTimeout:   60 * time.Second,
		IdleTimeout:    60 * time.Second,
		MaxConnections: 5000,
	})
	r.RegisterSpec(schemas.ProjectIDSpec, schemas.MoneySpec)
	deps.Register(r, args.Deps)

	r.Use(gofimw.Recover())
	r.Use(middleware.RequestID)
	r.Use(cors)
	r.UseErrorHandler(middleware.ErrorHandler(args.Log))

	routes.RegisterAPIRoutes(r, args.Deps)

	if err := gofi.ServeDocs(r, DocsOptions()); err != nil {
		return nil, err
	}
	return &Server{router: r, addr: args.Addr}, nil
}

// DocsOptions describes the API for the docs UI and the spec export tool.
// Every route requires BearerAuth unless its Info.Security says otherwise.
func DocsOptions() gofi.DocsOptions {
	return gofi.DocsOptions{
		Info: gofi.DocsInfoOptions{Title: "Projects API", Version: "1.0.0"},
		SecuritySchemes: map[string]any{
			"BearerAuth": fluid.BearerAuth(
				fluid.WithBearerFormat(""),
				fluid.WithSecurityDescription("Opaque access token issued to the caller."),
			),
		},
		Security: []gofi.SecurityRequirement{{"BearerAuth": nil}},
		Views: []gofi.DocsView{
			{RoutePrefix: "/docs", Template: gofi.StopLight()},
		},
	}
}

// Start serves until Shutdown is called.
func (s *Server) Start() error { return s.router.Listen(s.addr) }

// Shutdown stops accepting connections and waits for in-flight requests
// until ctx is done.
func (s *Server) Shutdown(ctx context.Context) error { return s.router.ShutdownWithContext(ctx) }

// Router returns the router, for tests (Router().Test) and the spec export tool.
func (s *Server) Router() gofi.Router { return s.router }
