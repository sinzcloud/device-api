package api

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"device-api/repository"
)

func ListDevices(c *gin.Context) {
	devices := repository.ListDevices()
	c.JSON(http.StatusOK, devices)
}

func ActivateDevice(c *gin.Context) {
	var req struct {
		SN string `json:"sn"`
	}
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	res := repository.ActivateDevice(req.SN)
	c.JSON(http.StatusOK, gin.H{"result": res})
}

func GetDevice(c *gin.Context) {
	sn := c.Param("sn")
	status := repository.GetDevice(sn)
	if status == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "device not found"})
		return
	}
	c.JSON(http.StatusOK, status)
}

func SendCommand(c *gin.Context) {
	var req struct {
		SN  string `json:"sn"`
		Cmd string `json:"cmd"`
	}
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	res := repository.SendCommand(req.SN, req.Cmd)
	c.JSON(http.StatusOK, gin.H{"result": res})
}

