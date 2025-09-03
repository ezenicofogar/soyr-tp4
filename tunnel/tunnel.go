package main

import (
	"crypto/rand"
	"fmt"
	"net"
	"os"
	"sync"
	"time"
)

func fwd(conn_in, conn_out net.Conn, wg *sync.WaitGroup) {
	defer wg.Done()
	buffer := make([]byte, 1)
	random := make([]byte, 2)
	for {
		r, err := conn_out.Read(buffer)
		if err != nil {
			break
		}
		if r != 0 {
			rand.Read(random)
			if random[0] == 0 && random[1] >= 32 {
				buffer[0] = random[1]%50 + 50
			}
			_, err := conn_in.Write(buffer[:r])
			if err != nil {
				break
			}
		}
	}
}

func handle(conn_in net.Conn, forward_to string) {
	defer conn_in.Close()

	conn_out, err := net.Dial("tcp", forward_to)
	if err != nil {
		return
	}
	conn_out.SetDeadline(time.Now().Add(time.Second * 10))
	defer conn_out.Close()

	wg := &sync.WaitGroup{}

	wg.Add(2)
	go fwd(conn_in, conn_out, wg)
	go fwd(conn_out, conn_in, wg)

	wg.Wait()
}

func main() {
	args := os.Args[1:]
	if len(args) != 2 {
		panic("Wrong args")
	}
	listen_at := args[0]
	fmt.Printf("Listen at  [%s]\n", listen_at)
	forward_to := args[1]
	fmt.Printf("Forward to [%s]\n", forward_to)

	listener, err := net.Listen("tcp", listen_at)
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

		go handle(conn, forward_to)
	}

}
