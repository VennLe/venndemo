package assert

import (
	"testing"
)

func IAssert(b bool, text string) {
	if !b {
		panic(text)
	}
}

func TestAssert(t *testing.T) {

}
