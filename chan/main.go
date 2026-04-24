package main

import (
	"fmt"
	"sync"
)

func readArr(arr ...int) <-chan int {
	outChan := make(chan int)
	go func() {
		for _, v := range arr {
			outChan <- v
		}
		close(outChan)
	}()
	return outChan
}

func updateArr(srcChan <-chan int) <-chan int {
	finalChan := make(chan int)
	go func() {
		for v := range srcChan {
			finalChan <- v * v
		}
		close(finalChan)
	}()
	return finalChan
}

var counter = 0
var wg = sync.WaitGroup{}

func worker(ch chan int) {
	wg.Add(1)
	ch <- 1
	counter++
	fmt.Printf("nihao  %v\n", counter)
	<-ch
	wg.Done()
}

func main() {
}
