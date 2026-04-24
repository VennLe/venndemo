package main

import "fmt"

func A(a chan<- struct{}) {
	fmt.Println("执行了A!")
	a <- struct{}{}
}

func B() {
	fmt.Println("执行了B!")

}

func C() {
	fmt.Println("执行了A!")
}

func main() {
	ch := make(chan struct{})
	go A(ch)

}
