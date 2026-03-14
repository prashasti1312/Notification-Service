package routes

import (
	"net/http"

	"github.com/NotificationService/internal/handlers"
	"github.com/NotificationService/internal/middlewares"
	"github.com/gin-gonic/gin"
)

const serverAddr = ":3333"

func SetUpRoutes(authToken string) {
	router := gin.Default()

	router.GET("/health", healthHandler)

	v1 := router.Group("/v1", middlewares.AuthCheck(authToken), middlewares.TraceMiddleware())

	// SMS routes
	sms := v1.Group("/sms")
	sms.POST("/send", handlers.SendSmsController)
	sms.GET("/:request_id", handlers.GetSmsController)

	// Blacklist routes
	blacklist := v1.Group("/blacklist")
	blacklist.GET("", handlers.GetBlacklistController)
	blacklist.POST("", handlers.AddToBlacklistController)
	blacklist.DELETE("", handlers.RemoveFromBlacklistController)

	router.Run(serverAddr)
}

func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "up"})
}
