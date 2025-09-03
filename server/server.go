package main

import (
	"fmt"
	"net"
	"strings"
	"time"
)

func handle(conn net.Conn) {
	conn.SetDeadline(time.Now().Add(time.Second * 1))
	defer conn.Close()
	fmt.Println("Connection opened")
	buf := strings.Builder{}

	// reader := bufio.NewReader(conn)
	buffer := make([]byte, 1)
	for {
		r, err := conn.Read(buffer)
		if err != nil {
			fmt.Println("Read error: ", err.Error())
			break
		}
		if r != 0 {
			buf.WriteByte(buffer[0])
			if buffer[0] == 0 {
				break
			}
		}
	}
	fmt.Println("Message: ", buf.String())
	conn.Write([]byte(buf.String()))
	fmt.Println("Connection closed")
}

func main() {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		panic(err)
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println(err.Error())
			continue
		}
		go handle(conn)
	}
}
