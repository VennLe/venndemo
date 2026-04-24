package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

func main() {
	file, _ := os.OpenFile("demo1.go", os.O_RDONLY, 0644)
	reader := bufio.NewReader(file)
	car := make([]byte, 1024)
	var cont []byte
	for {
		n, err := reader.Read(car)
		if err != nil {
			if err == io.EOF {
				break
			}
			panic(err)
		}
		if n > 0 {
			cont = append(cont, car[:n]...)
		}
	}
	fmt.Println("读取完成！", string(cont))
}
