package main

import (
	"log"
	"net/http"

	"devinsight-ai/internal/config"
	"devinsight-ai/internal/db"
	"devinsight-ai/internal/handlers"
	"devinsight-ai/internal/telemetry"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()
	dbConn := db.Connect(cfg)
	defer dbConn.Close()

	telemetry.Init(cfg)

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	r.POST("/analyze", handlers.AnalyzeLogs)

	log.Println("🚀 DevInsight AI running on :8080")
	r.Run(":8080")
}
