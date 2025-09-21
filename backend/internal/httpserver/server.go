package httpserver

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type HttpServer struct {
	host   string
	port   string
	debug  bool
	server *http.Server
	ge     *gin.Engine
}

func NewHttpServer(host string, port string, debug bool) *HttpServer {

	if !debug {

		gin.SetMode(gin.ReleaseMode)
	}

	ge := gin.New()

	ge.Use(gin.Recovery())

	ge.SetTrustedProxies(nil)

	ge.Use(corsMiddleware())

	return &HttpServer{
		host:  host,
		port:  port,
		debug: debug,
		server: &http.Server{
			Addr:    host + ":" + port,
			Handler: ge,
		},
		ge: ge,
	}
}

// corsMiddleware returns a middleware function that disables CORS
// by allowing all origins, methods, and headers
func corsMiddleware() gin.HandlerFunc {

	return func(c *gin.Context) {

		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, HEAD, PATCH")
		c.Header("Access-Control-Allow-Headers", "*")
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Max-Age", "86400")

		// Handle preflight requests
		if c.Request.Method == "OPTIONS" {

			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
