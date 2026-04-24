package handler

import (
	"Demo1/gin_/utils"
	"fmt"
	"github.com/gin-gonic/gin"
)

func Home() gin.HandlerFunc {
	return func(c *gin.Context) {
		param := c.Param("id")
		fmt.Println(param)
		utils.Success(c)
	}
}
