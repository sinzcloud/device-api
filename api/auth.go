package api

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"device-api/repository"
	"device-api/service"
)

func Login(c *gin.Context) {
	var req struct {
		User     string `json:"user"`
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON request"})
		return
	}

	username := req.Username
	if username == "" {
		username = req.User
	}

	// Verify credentials against DB users table
	valid, err := repository.VerifyCredentials(username, req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to verify credentials"})
		return
	}
	if !valid {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized: invalid username or password"})
		return
	}

	token, err := service.Login(username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}


