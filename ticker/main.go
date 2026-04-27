package main

import (
	"fmt"
	"time"
)

func main() {
	var ma = time.NewTicker(10 * time.Second)
	var ticker = time.NewTicker(3 * time.Second)
	defer func() {
		ma.Stop()
		ticker.Stop()
	}()
	var done = true
	for done {
		select {
		case <-ma.C:
			done = false
		case <-ticker.C:
			fmt.Println("hello")
		}
	}
}
