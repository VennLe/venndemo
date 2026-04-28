package client

import (
	"log"
	"net/http"
)

// 处理WebSocket连接
func HandleWebSocket(chatRoom *ChatRoom, w http.ResponseWriter, r *http.Request) {
	// 将http连接升级为WebSocket连接
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Fatalln(err)
	}
	defer conn.Close()

	// 注册客户端
	client := &Client{
		conn: conn,
		send: make(chan []byte, 1024),
	}

	chatRoom.register <- client

	defer func() {
		chatRoom.unregister <- client
	}()

	go client.writePump()
	client.readPump(chatRoom)
}
