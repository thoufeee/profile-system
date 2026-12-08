package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/thoufeee/profile-system/handlers"
)

// service router
func NewRouter(
	router *gin.Engine,
	userHandler *handlers.UserProfileHandler,
	trainerHandler *handlers.TrainerProfileHandler,
	authMiddleware gin.HandlerFunc,
	trainerRoleMiddleware gin.HandlerFunc,
) *gin.Engine {

	// Public health-check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"success": true,
			"message": "Profile service is healthy",
		})
	})

	// User profile routes
	userRoutes := router.Group("/v1/profile")
	userRoutes.Use(authMiddleware)
	{
		userRoutes.GET("/user", userHandler.GetProfile)
		userRoutes.PUT("/user", userHandler.UpdateProfile)
	}

	// Trainer profile routes
	trainerRoutes := router.Group("/v1/profile")
	trainerRoutes.Use(authMiddleware, trainerRoleMiddleware)
	{
		trainerRoutes.GET("/trainer", trainerHandler.GetTrainerProfile)
		trainerRoutes.PUT("/trainer", trainerHandler.UpdateTrainerProfile)
	}

	return router
}
