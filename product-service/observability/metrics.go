package observability

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	HTTPRequests = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total HTTP requests processed",
		}, []string{"service", "method", "path", "status"},
	)

	HTTPDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request durations in seconds",
			Buckets: prometheus.DefBuckets,
		}, []string{"service", "method", "path"},
	)

	// optional: track circuit breaker states (0 closed, 1 open, 2 half-open)
	CircuitBreakerState = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "circuit_breaker_state",
			Help: "State of circuit breaker (0=closed,1=open,2=half-open)",
		}, []string{"service", "breaker"},
	)
)

func Init(serviceName string) {
	prometheus.MustRegister(HTTPRequests, HTTPDuration, CircuitBreakerState)
	// set initial CB state if needed
	CircuitBreakerState.WithLabelValues(serviceName, "product").Set(0)
}

func MetricsMiddleware(serviceName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		duration := time.Since(start).Seconds()
		path := c.FullPath()
		if path == "" { // if route not resolved, use raw path
			path = c.Request.URL.Path
		}
		status := fmt.Sprintf("%d", c.Writer.Status())
		HTTPRequests.WithLabelValues(serviceName, c.Request.Method, path, status).Inc()
		HTTPDuration.WithLabelValues(serviceName, c.Request.Method, path).Observe(duration)
	}
}

// Use this to expose /metrics on your router (call once)
func RegisterMetricsEndpoint(r *gin.Engine) {
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))
}
