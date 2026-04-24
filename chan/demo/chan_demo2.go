package demo

import "fmt"

func ChanDemo2() {
	a := make(chan int, 1)
	writeChan(a)
	fmt.Println(<-a)
}

func writeChan(c chan<- int) {
	c <- 1123
}
