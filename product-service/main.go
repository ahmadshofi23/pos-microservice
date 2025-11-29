// package main

// import (
// 	"fmt"
// 	"product-service/database"
// 	"product-service/redis"
// 	"product-service/routes"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"github.com/prometheus/client_golang/prometheus"
// 	"github.com/prometheus/client_golang/prometheus/promhttp"
// )

// var (
// 	httpRequests = prometheus.NewCounterVec(
// 		prometheus.CounterOpts{
// 			Name: "http_requests_total",
// 			Help: "Total HTTP Requests",
// 		}, []string{"service", "method", "path", "status"},
// 	)

// 	httpDuration = prometheus.NewHistogramVec(
// 		prometheus.HistogramOpts{
// 			Name:    "http_request_duration_seconds",
// 			Help:    "Duration of requests",
// 			Buckets: prometheus.DefBuckets,
// 		}, []string{"service", "method", "path"},
// 	)
// )

// func init() {
// 	prometheus.MustRegister(httpRequests, httpDuration)
// }

// func MetricsMiddleware(service string) gin.HandlerFunc {
// 	return func(c *gin.Context) {
// 		start := time.Now()
// 		c.Next()

// 		httpRequests.WithLabelValues(
// 			service,
// 			c.Request.Method,
// 			c.FullPath(),
// 			fmt.Sprintf("%d", c.Writer.Status()),
// 		).Inc()

// 		httpDuration.WithLabelValues(
// 			service,
// 			c.Request.Method,
// 			c.FullPath(),
// 		).Observe(time.Since(start).Seconds())
// 	}
// }

// func main() {
// 	database.ConnectDatabase()
// 	redis.ConnectRedis()
// 	r := routes.SetupRouter() // 🟢 gunakan router milik product-service

// 	r.Use(MetricsMiddleware("product-service"))

// 	// Endpoint metrics
// 	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

// 	r.Run(":8001") // 🔥 sekarang route aktif!
// }

package main

import (
	"product-service/database"
	"product-service/observability"
	"product-service/redis"
	"product-service/routes"

	"github.com/gin-gonic/gin"
)

func main() {

	// CONNECT DATABASE
	database.ConnectDatabase()

	// CONNECT REDIS (WAJIB!)
	redis.ConnectRedis()

	// INIT PROMETHEUS
	observability.Init("product-service")

	// SETUP ROUTER
	r := gin.Default()

	// APPLY METRIC MIDDLEWARE
	r.Use(observability.MetricsMiddleware("product-service"))

	// REGISTER METRICS ENDPOINT
	observability.RegisterMetricsEndpoint(r)

	routes.SetupRouter(r)

	// RUN SERVICE
	r.Run(":8001")
}
