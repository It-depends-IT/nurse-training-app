package main

import (
	"backend/shared/health"
	"backend/shared/httpserver"
	"backend/shared/logging"
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	serviceName      = "docs"
	defaultUpstreams = "CMS=http://localhost:8002/api/cms/openapi-3.0.json," +
		"Courses=http://localhost:8003/api/courses/openapi-3.0.json," +
		"Auth=http://localhost:8001/api/auth/openapi-3.0.json"
	cacheTTL = 10 * time.Second
)

func main() {
	health.RunProbeIfRequested()

	logger := logging.New(serviceName)

	raw := os.Getenv("DOCS_UPSTREAMS")
	if raw == "" {
		raw = defaultUpstreams
	}
	upstreams, err := parseUpstreams(raw)
	if err != nil {
		logger.Error("invalid DOCS_UPSTREAMS", "error", err)
		os.Exit(1)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	r := newRouter(NewAggregator(upstreams, cacheTTL, logger), logger)

	if err := httpserver.Run(ctx, port, r, logger); err != nil {
		logger.Error("failed to start server", "error", err)
		os.Exit(1)
	}
}

func newRouter(agg *Aggregator, logger *slog.Logger) *gin.Engine {
	r := httpserver.NewRouter(logger)
	r.GET(health.Path, gin.WrapH(health.Handler(nil)))

	r.GET("/", func(c *gin.Context) { c.Redirect(http.StatusFound, "/api/docs") })
	definitions := []definition{{Name: "All services", URL: "/api/docs/openapi.json"}}
	for _, name := range agg.Names() {
		definitions = append(definitions, definition{Name: name, URL: "/api/docs/" + name + "/openapi.json"})
	}

	r.GET("/api/docs", swaggerUI("Nurse Training App API", definitions))
	r.GET("/api/docs/openapi.json", func(c *gin.Context) {
		c.Data(http.StatusOK, "application/json", agg.Spec(c.Request.Context()))
	})
	r.GET("/api/docs/:service/openapi.json", func(c *gin.Context) {
		spec, ok := agg.ServiceSpec(c.Request.Context(), c.Param("service"))
		if !ok {
			c.JSON(http.StatusNotFound, gin.H{"error": "unknown service"})
			return
		}
		c.Data(http.StatusOK, "application/json", spec)
	})

	r.NoRoute(func(c *gin.Context) {
		up := agg.Route(c.Request.Context(), c.Request.URL.Path)
		if up == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "no service serves this path"})
			return
		}
		up.proxy.ServeHTTP(c.Writer, c.Request)
	})

	return r
}
