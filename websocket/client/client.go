package client

import (
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket" // 使用最流行的 gorilla/websocket 库
)

// 定义一个websocket的upgrader
var upgrader = websocket.Upgrader{
	ReadBufferSize:  0,
	WriteBufferSize: 0,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// 客户端连接结构
type Client struct {
	conn *websocket.Conn
	send chan []byte
}

// 聊天室管理器
type ChatRoom struct {
	clients    map[*Client]bool // 记录聊天室当前有哪些客户端,以及是否处于连接状态
	broadcast  chan []byte      // 广播发送消息，向其他还正常连接的客户端
	register   chan *Client     // 聊天室连接客户端通知状态
	unregister chan *Client     // 聊天室断开客户端连接状态
}

// 初始化聊天室
func NewChatRoom() *ChatRoom {
	return &ChatRoom{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan []byte, 1024),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

func (cr *ChatRoom) Run() {
	for {
		select {
		case client := <-cr.register:
			cr.clients[client] = true
			log.Println("新客户连接，当前在线：%d", len(cr.clients))

		case client := <-cr.unregister:
			if _, ok := cr.clients[client]; ok {
				delete(cr.clients, client)
				close(client.send)
				log.Printf("客户端断开，当前在线：%d", len(cr.clients))
			}

		case message := <-cr.broadcast:
			// 把消息广播发给所有客户端
			for client := range cr.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(cr.clients, client)
				}
			}
		}
	}
}

func (c *Client) readPump(chatRoom *ChatRoom) {
	defer func() {
		c.conn.Close()
	}()

	// 设置读取超时
	c.conn.SetReadLimit(1024) // 限制消息大小
	c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		// 读取消息
		messageType, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Println("读取错误：%v", err)
			}
			break
		}
		// 处理消息类型
		switch messageType {
		case websocket.TextMessage:
			log.Println("收到文本消息:")
			// 广播给所有客户端
			chatRoom.broadcast <- []byte(string(message))

		case websocket.BinaryMessage:
			log.Println("收到二进制消息,长度: %d", len(message))

		case websocket.PingMessage:
			// 相应Ping
			c.conn.WriteMessage(websocket.PongMessage, nil)

		case websocket.CloseMessage:
			log.Println("收到关闭消息")
			return
		}
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(54 * time.Second) // 心跳
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()
	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				// 通道关闭,发送关闭贞，通知客户端优雅地关闭
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			//
			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				log.Println("写入错误：%v", err)
				return
			}

		case <-ticker.C:
			// 发送心跳 Ping
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				log.Println("心跳失败：%v", err)
				return
			}
		}
	}
}
