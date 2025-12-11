package handlers

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "github.com/fletiszi/server/config"
)

func DBStats(c *gin.Context) {
    db := config.GetDB()
    if db == nil {
        c.JSON(http.StatusServiceUnavailable, gin.H{"error": "db not initialized"})
        return
    }

    sqlDB, err := db.DB()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    stats := sqlDB.Stats()
    c.JSON(http.StatusOK, gin.H{
        "max_open_connections": stats.MaxOpenConnections,
        "open_connections":     stats.OpenConnections,
        "in_use":               stats.InUse,
        "idle":                 stats.Idle,
        "wait_count":           stats.WaitCount,
        "wait_duration_ms":     stats.WaitDuration.Milliseconds(),
        "max_idle_closed":      stats.MaxIdleClosed,
        "max_lifetime_closed":  stats.MaxLifetimeClosed,
    })
}