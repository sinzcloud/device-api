package api

import (
	"net/http"

	"device-api/repository"

	"github.com/gin-gonic/gin"
)

func DeployOTA(c *gin.Context) {
	var req struct {
		Version string `json:"version"`
	}
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	res := repository.DeployOTA(req.Version)
	c.JSON(http.StatusOK, gin.H{"result": res})
}
