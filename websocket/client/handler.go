package client

import (
	"log"
	"net/http"
)

// 处理WebSocket连接
func HandleWebSocket1(chatRoom *ChatRoom, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket升级失败：%v", err)
		return
	}
	defer conn.Close()
}

// 处理 WebSocket 连接
func HandleWebSocket(chatRoom *ChatRoom, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket 升级失败: %v", err)
		return
	}
	defer conn.Close()

	//  Use conn to send and receive messages.

	client := &Client{
		conn: conn,
		send: make(chan []byte, 256),
	}

	// 注册客户端
	chatRoom.register <- client
	defer func() {
		chatRoom.unregister <- client
	}()

	// 启动读写协程
	go client.writePump()
	client.readPump(chatRoom)
}
