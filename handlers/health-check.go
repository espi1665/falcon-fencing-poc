package handlers

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func HeartbeatHandler(c *gin.Context) {
	c.JSON(http.StatusOK, "Heartbeat::OK")
}