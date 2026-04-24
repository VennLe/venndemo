package main

import (
	"fmt"
	"github.com/samber/lo"
)

type User struct {
	id   string
	name string
}

func main() {
	users := []User{{"1", "venn"}, {"2", "jack"}}
	a := lo.SliceToMap(users, func(u User) (string, User) {
		return u.id, u
	})
	fmt.Println(a)
}
