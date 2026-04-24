package utils

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

type Res struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data,omitempty"`
}

func Success(c *gin.Context) {
	c.JSON(http.StatusOK, Res{
		Code: 0,
		Msg:  "success",
	})
}

func SuccessWithData(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Res{
		Code: 0,
		Msg:  "success",
		Data: data,
	})
}

func Fail(c *gin.Context, code int, errMsg string) {
	c.JSON(http.StatusOK, Res{
		Code: code,
		Msg:  errMsg,
		Data: nil,
	})
}
