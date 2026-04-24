package demo1_test

import (
	"fmt"
	"testing"
)

func SliceExtend() {
	var s []int
	s1 := append(s, 1)
	s2 := append(s1, 2)
	fmt.Println(&s1 == &s2)
}

func SliceExpress() {

}

type User struct {
	Name string
}

func TestSliceExtend(t *testing.T) {
	//SliceExtend()
	var u User
	u.Name = "jack"
	fmt.Println(u)
	fmt.Printf("%+v", &u)
}

func TestSliceExpress(t *testing.T) {
	orderLen := 5
	order := make([]uint16, 2*orderLen)

	pollorder := order[:orderLen:orderLen]
	lockorder := order[orderLen:][:orderLen:orderLen]

	fmt.Println("len(pollOredr) = ", len(pollorder))
	fmt.Println("cap(pollOredr) = ", cap(pollorder))
	fmt.Println("len(lockOredr) = ", len(lockorder))
	fmt.Println("cap(lockOredr) = ", cap(lockorder))
}
