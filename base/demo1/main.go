package main

import (
	"fmt"
	"net/http"
	"time"
)

// 处理器接口
type Handler interface {
	ServerHttp(http.ResponseWriter, *http.Request)
}

// 基础处理器
type HelloHandler struct {
}

func (h HelloHandler) ServerHttp(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "hello world")
}

// 日志装饰器
type LoggingHandler struct {
	handler Handler // 嵌套接口
	logger  func(string)
}

func (h LoggingHandler) ServeHttp(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	// 调用被装饰的处理器
	h.handler.ServerHttp(w, r)

	elasped := time.Since(start)
	h.logger(fmt.Sprintf("%s %s - %v", r.Method, r.URL.Path, elasped))
}

// 认证装饰器
type AuthHandler struct {
	handler Handler
	token   string
}

func (h AuthHandler) ServerHttp(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != h.token {
		http.Error(w, "Unthorized", http.StatusUnauthorized)
		return
	}
	h.handler.ServerHttp(w, r)
}

func main() {

}
