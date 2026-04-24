package main

import (
	"Demo1/gin_/handler"
	"Demo1/gin_/middleware"
	"github.com/gin-gonic/gin"
)

func main() {
	g := gin.New()
	middleware.RegistMiddleware(g)
	// 根节点
	root := g.Group("/")
	root.GET("/:id", handler.Home())
	{
		// 用户
		user := root.Group("/user")
		{
			user.GET("/", handler.UserHandler())
			user.GET("/get_user", handler.GetUserHandler())
			user.POST("/register", handler.RegisterHandler())
			user.POST("/login", handler.LoginHandler())
			// vip用户
			vip := user.Group("/vip")
			{
				vip.GET("/", handler.Home())
				vip.GET("/get_vip", handler.GetUserHandler())
			}
		}
		// 商品

	}
	err := g.Run(":8080")
	if err != nil {
		panic(err)
	}
}
