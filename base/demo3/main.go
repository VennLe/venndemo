package main

import (
	"fmt"
	"sync"
)

var (
	pub = make(chan string, 2)
	wg  = sync.WaitGroup{}
)

func A() {
	defer wg.Done()
	data := "hello"
	pub <- data
}

func B() {
	defer wg.Done()
	fmt.Println(<-pub)
}

func main() {
	wg.Add(2)
	go A()
	go B()
	wg.Wait()
}
