package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Success bool       `json:"success"`
	Data    any    	   `json:"data,omitempty"`
	Error   *ErrorInfo `json:"error,omitempty"`
}

type ErrorInfo struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}


func OK(c *gin.Context, data any, status int ) {

	var responseStatus int

	if status == 0{
		responseStatus = status	
	} else {
		responseStatus = http.StatusOK
	}

	c.JSON(responseStatus, Response{
		Success: true,
		Data: data,
		Error: nil,
	})
}

func Fail(c *gin.Context, status int, message string) {

	error := &ErrorInfo{
		Code: status,
		Message: message,
	}

	if error.Message == "" {
		error.Message = http.StatusText(status)
	}

	c.JSON(status, Response {
		Success: false,
		Data: nil,
		Error: error,
	},)
}





