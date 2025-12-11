package router

import (
    "github.com/gin-gonic/gin"
    "github.com/fletiszi/server/handlers"
    "github.com/fletiszi/server/middleware"
)

func InitializeRouter() *gin.Engine {
    r := gin.Default()

    // Health check
    // r.GET("/ping", handlers.PingHandler)

    r.GET("/dbstatus", handlers.DBStats)

    r.GET("/healthz", handlers.HealthCheck)
    // Auth
    r.POST("/login", handlers.Login)

    // Clients
    clients := r.Group("/clients")
    {
        clients.GET("", handlers.GetAllClients)
        clients.GET("/:id", handlers.GetClientByID)
        clients.GET("/search", handlers.SearchClients)

        clients.Use(middleware.AuthMiddleware())
        {
            clients.POST("", middleware.RequirePermission("admin"), handlers.CreateClient)
            clients.PUT("/:id", middleware.RequirePermission("admin"), handlers.UpdateClient)
            clients.DELETE("/:id", middleware.RequirePermission("admin"), handlers.DeleteClient)
        }
    }

    return r
}