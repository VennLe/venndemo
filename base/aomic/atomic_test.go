package aomic

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
)

var (
	requestCount uint64
)

func TestAddCount(t *testing.T) {
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			atomic.AddUint64(&requestCount, 1)
		}()
	}
	wg.Wait()
	fmt.Printf("count = %v\n", atomic.LoadUint64(&requestCount))
}

func TestWaitCache(t *testing.T) {
	w := NewWaitCache()
	for i := 0; i < 100; i++ {
		w.Set(i)
	}
	s := w.Get()
	fmt.Println(s)
}

func TestWaitGroup(t *testing.T) {
	var (
		mainWg sync.WaitGroup
		wg     sync.WaitGroup
	)
	mainWg.Add(10)
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer mainWg.Done()
			defer wg.Done()
			fmt.Printf("i=%v\n", i)
			fmt.Println("end")
		}()
		wg.Wait()
	}
	mainWg.Wait()
	fmt.Println("all end!")
}

func TestMutext(t *testing.T) {
}
