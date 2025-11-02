package routes

import (
	"repo_compare/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	// Endpoints principales
	phones := r.Group("/phones")
	{
		phones.GET("", controllers.GetPhones)
		phones.GET("/:id", controllers.GetPhoneByID)
		phones.POST("", controllers.CreatePhone)
		phones.PUT("/:id", controllers.UpdatePhone)
		phones.DELETE("/:id", controllers.DeletePhone)
		phones.GET("/compare", controllers.ComparePhones)
	}
	// Health endpoint
	r.GET("/health", controllers.Health)
}
