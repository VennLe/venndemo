package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	timeout, cancelFunc := context.WithTimeout(context.Background(), time.Second*10)
	defer cancelFunc()
	for {
		func() {
			fmt.Println("hello")
		}()
		select {
		case <-timeout.Done():
			fmt.Println("over")
			return
		case <-time.After(1 * time.Second):
		}
	}
}
