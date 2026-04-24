package demo

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

var mu sync.Mutex
var wg sync.WaitGroup

var index = 0

func TestCond(t *testing.T) {
	cond := sync.NewCond(&mu)

	wg.Add(4)

	for i := 0; i < 3; i++ {
		go func() {
			defer wg.Done()
			mu.Lock()
			for index <= 100 {
				cond.Wait()
			}
			fmt.Println("wake up!")
			mu.Unlock()
		}()
	}

	go func() {
		defer wg.Done()
		for {
			mu.Lock()
			index++
			mu.Unlock()
			if index > 100 {
				cond.Broadcast()
				break
			}
			time.Sleep(time.Millisecond * 10)
		}
	}()
	wg.Wait()
}
