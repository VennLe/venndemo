package main

import "fmt"

func main() {
	var s any
	fmt.Println(s.(chan struct{}))
}
