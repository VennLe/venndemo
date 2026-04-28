package main

import (
	"Demo1/websocket/client"
	"log"
	"net/http"
)

const (
	serverAddr = "localhost:9090"
)

func main() {
	//初始化聊天室
	chatRoom := client.NewChatRoom()
	go chatRoom.Run()

	// 路由设置
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		client.HandleWebSocket(chatRoom, w, r)
	})

	// 启动服务
	log.Fatalln(http.ListenAndServe(serverAddr, nil))

}
