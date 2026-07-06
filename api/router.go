package api

import "github.com/gin-gonic/gin"

func Run() {
	r := gin.Default()

	r.POST("/login", Login)

	// JWT Protected Routes
	protected := r.Group("/")
	protected.Use(AuthMiddleware())
	{
		protected.GET("/device/list", ListDevices)
		protected.POST("/device/activate", ActivateDevice)
		protected.GET("/device/status/:sn", GetDevice)
		protected.POST("/device/command", SendCommand)
		protected.POST("/ota/deploy", DeployOTA)
		protected.GET("/monitor/stats", GetStats)
	}

	r.Run("127.0.0.1:8080")
}


