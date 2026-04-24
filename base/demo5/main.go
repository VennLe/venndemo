package main

import (
	"fmt"
)

type User struct {
	name string
	age  int
}

func New(name string, age int) *User {
	return &User{
		name: name,
		age:  age,
	}
}

func (u *User) GetName() string {
	return u.name
}

func (u *User) GetAge() int {
	return u.age
}

func (u *User) SetAge(age1 int) {
	u.age = age1
}

func (u *User) SetName(name1 string) {
	u.name = name1
}
func main() {
	s := New("venn", 30)
	s.SetName("li")
	fmt.Printf("%+v", s)
}
