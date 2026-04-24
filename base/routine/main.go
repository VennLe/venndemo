package main

import (
	"fmt"
	"sync"
)

func Hello() {
	defer wg.Done()
	fmt.Println("hello world!3")
}

var wg sync.WaitGroup

func printHello() {
	wg.Add(2)
	go fmt.Println("hello world1！")
	go Hello()
	go func() {
		defer wg.Done()
		fmt.Println("hello world！2")
	}()
	wg.Wait()
	fmt.Println("结束！")
}

func producer(writeChan chan<- int) {
	defer close(writeChan)
	for i := 1; i <= 20; i++ {
		writeChan <- i
	}
}

func consumer(readChan <-chan int) {
	for i := 1; i <= 30; i++ {
		fmt.Printf("消费了%v\n", <-readChan)
	}
}

func main() {
	ch := make(chan int, 100)
	go producer(ch)
	consumer(ch)
}
