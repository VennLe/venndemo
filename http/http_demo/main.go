package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
)

func readData(conn net.Conn) {
	var datas []byte
	var car [1024]byte
	for {
		n, err := conn.Read(car[:])
		if err != nil {
			if err == io.EOF {
				break
			}
			fmt.Printf("write data err!")
		}
		datas = append(datas, car[:n]...)
		if n < len(car) {
			break
		}
	}
}

func main() {
	conn, _ := net.Dial("tcp", ":9090")
	defer conn.Close()
	read := bufio.NewReader(os.Stdin)
	for {
		str, _ := read.ReadString('\n')
		newstr := strings.TrimSpace(str)
		if strings.ToLower(newstr) == "q" {
			return
		}
		_, err := conn.Write([]byte(newstr))
		if err != nil {
			fmt.Println("write data failed!")
		}
		readData(conn)
	}
}
