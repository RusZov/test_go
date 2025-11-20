package routers

import (
	"github.com/gin-gonic/gin"

	"userservice/controllers"
)

func SetupMetricsRoutes(r *gin.Engine, mc *controllers.MetricsController) {
	r.GET("/metrics", mc.GetMetrics)
}