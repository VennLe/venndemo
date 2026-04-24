package main

import "golang.org/x/time/rate"

func main() {
	rate.NewLimiter(10, 1)
}
