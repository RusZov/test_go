package routers

import (
	"github.com/gin-gonic/gin"

	"userservice/controllers"
)

func SetupUserRoutes(r *gin.Engine, uc *controllers.UserController) {
	userRoutes := r.Group("/api/users")
	{
		userRoutes.POST("/", uc.Create)
		userRoutes.GET("/", uc.GetAll)
		userRoutes.GET("/:id", uc.GetByID)
		userRoutes.PUT("/:id", uc.Update)
		userRoutes.DELETE("/:id", uc.Delete)
	}
}