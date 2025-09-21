package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func (a *Api) RegisterRoutes() {

	a.hs.RegisterGetRoute("/health", a.healthHandler)
}

func (a *Api) healthHandler(c *gin.Context) {

	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now().Unix(),
		"service":   "telegram-mini-app-backend",
	})
}
