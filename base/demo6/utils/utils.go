package utils

import (
	"fmt"
	"os"
)

func Exit(errInfo any) {
	fmt.Printf("errInfo: %v", errInfo)
	os.Exit(-1)
}
