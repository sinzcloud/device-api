package api

import (
	"net/http"

	"device-api/repository"

	"github.com/gin-gonic/gin"
)

func GetStats(c *gin.Context) {
	online, offline := repository.GetStats()
	c.JSON(http.StatusOK, gin.H{
		"online":  online,
		"offline": offline,
	})
}
