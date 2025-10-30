package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func generateResponse(c *gin.Context, statusCode int, response any) {
	// This condition is to check if the response code returned by google is
	// non 200.
	if statusCode > 300 {
		errorCode := generateErrorCode(statusCode)
		c.JSON(errorCode, &response)
	} else {
		c.JSON(http.StatusOK, &response)
	}

}

func generateErrorCode(statusCode int) int {
	var errorCode int

	if statusCode >= http.StatusBadRequest && statusCode < http.StatusInternalServerError {
		errorCode = http.StatusBadRequest
	} else if statusCode >= http.StatusInternalServerError {
		errorCode = http.StatusInternalServerError
	}
	return errorCode
}
