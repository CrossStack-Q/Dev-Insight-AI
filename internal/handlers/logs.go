package handlers

import (
	"net/http"

	"devinsight-ai/internal/ai"
	"devinsight-ai/internal/config"

	"github.com/gin-gonic/gin"
)

func AnalyzeLogs(c *gin.Context) {
	var req struct {
		Logs string `json:"logs"`
	}
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	cfg := config.Load()
	resp, err := ai.AnalyzeLogs(cfg.LLMApiKey, req.Logs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"analysis": resp})
}
