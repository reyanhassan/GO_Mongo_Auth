package routes

import (
	"go-mongo-auth/config"
	"go-mongo-auth/controllers"
	"go-mongo-auth/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRoutes configures all the routes for the application
func SetupRoutes() *gin.Engine {
	// Connect to MongoDB
	config.ConnectDB()

	// Create Gin router
	router := gin.Default()

	// Enable CORS for frontend requests
	// This allows the HTML pages to make requests to the API
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Serve static files from the ui directory.
	// We will use a React single-page app in ui/index.html.
	router.Static("/ui", "./ui")
	router.StaticFile("/", "./ui/index.html")

	// Public routes (no authentication required)
	api := router.Group("/api")
	{
		// Register endpoint
		api.POST("/register", controllers.Register)

		// Login endpoint
		api.POST("/login", controllers.Login)
	}

	// Protected routes (authentication required)
	protected := api.Group("")
	protected.Use(middleware.AuthMiddleware())
	{
		// Profile endpoint (requires authentication)
		protected.GET("/profile", controllers.GetProfile)

		// Dashboard data: list all users and total count
		protected.GET("/users", controllers.GetAllUsers)
	}

	return router
}
