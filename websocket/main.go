package main

import (
	"Demo1/websocket/client"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
)

func handler() gin.HandlerFunc {
	return func(c *gin.Context) {

	}
}

func main() {
	// 初始化聊天室
	chatRoom := client.NewChatRoom()
	go chatRoom.Run()

	// 路由设置
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		client.HandleWebSocket(chatRoom, w, r)
	})

	// 可选：提供静态页面
	http.Handle("/", http.FileServer(http.Dir("../public")))

	// 启动服务
	serverAddr := "localhost:8080"
	log.Printf("WebSocket 服务器启动: ws://%s/ws", serverAddr)
	log.Printf("Web 页面: http://%s", serverAddr)
	log.Fatal(http.ListenAndServe(serverAddr, nil))
}
