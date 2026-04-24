package middleware

import (
	"fmt"
	"github.com/gin-gonic/gin"
)

func Register() gin.HandlerFunc {
	return func(c *gin.Context) {
		fmt.Println("中间件  hello register!")
	}
}

func Check() gin.HandlerFunc {
	return func(c *gin.Context) {
		fmt.Println("hello check!")
	}
}

func RegistMiddleware(engine *gin.Engine) {
	engine.Use(Register(), Check())
}
