package copy

import (
	"fmt"
	"testing"
)

func TestCopy(t *testing.T) {
	str1 := []string{"343", "fsdf", "342dfds"}
	str2 := []string{"发射点发生"}
	s1 := make([]string, len(str2)+len(str1))
	copy(s1, str1)
	copy(s1[len(str1):], str2)
	fmt.Printf("s1=%+v\n", s1)
	s1[0] = "111"
	fmt.Printf("str1%+v\n", str1)
}
