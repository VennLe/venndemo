package handler

import (
	"Demo1/gin_/model"
	"Demo1/gin_/utils"
	"github.com/gin-gonic/gin"
)

func UserHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		utils.Success(c)
	}
}

func GetUserHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := model.User{
			Name: "venn",
			Age:  29,
		}
		utils.SuccessWithData(c, user)
	}
}

func LoginHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.GetRawData()
	}
}

func RegisterHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
	}
}
