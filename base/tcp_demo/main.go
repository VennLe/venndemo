package main

import (
	"github.com/gin-gonic/gin"
)

func UpdateDatas() gin.HandlerFunc {
	return func(c *gin.Context) {

	}

}

func setEngin() gin.OptionFunc {
	return func(e *gin.Engine) {
	}
}

func main() {

	g := gin.Default()

	g.Handle("POST", "/", UpdateDatas())

	g.Run(":9090")
}
