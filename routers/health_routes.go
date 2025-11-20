package routers

import (
	"github.com/gin-gonic/gin"

	"userservice/controllers"
)

func SetupHealthRoutes(r *gin.Engine, hc *controllers.HealthController) {
	r.GET("/health", hc.HealthCheck)
}