package path

import (
	"fmt"
	"path"
	"testing"
)

func lastChar(s string) uint8 {
	if len(s) == 0 {
		panic("The length of the string can't be 0")
	}
	return s[len(s)-1]
}

func TestCalcuPath(t *testing.T) {
	root := "localhost:9090/home/"
	user := "/user/"
	joinStr := path.Join(root, user)
	if lastChar(user) == '/' && lastChar(joinStr) != '/' {
		fmt.Println("哈哈哈")
		fmt.Println(joinStr + "/")
		return
	}
	fmt.Println(joinStr)
}
