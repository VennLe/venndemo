package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	client  *http.Client
	baseURL string
}

type Server struct {
	server *http.Server
}

func NewClient(baseURL string, timeout time.Duration) *Client {
	return &Client{client: &http.Client{
		Timeout: timeout,
	}, baseURL: baseURL}
}

func (c *Client) Do(method, path string, body io.Reader) ([]byte, error) {
	req, err := http.NewRequest(method, c.baseURL+path, body)
	if err != nil {
		return nil, err
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

func main() {
	c := NewClient("http://localhost:8080", 30*time.Second)
	reader := strings.NewReader("dsdsd")
	by, err := c.Do("GET", "", reader)
	if err != nil {
		log.Fatalf("err = %v", err)
	}

	http.HandleFunc()
	fmt.Println(string(by))
}
