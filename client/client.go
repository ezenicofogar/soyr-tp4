package main

import (
	"bufio"
	"fmt"
	"net"
	"time"

	"github.com/sirupsen/logrus"
)

func main() {
	logrus.SetLevel(logrus.TraceLevel)

	conn, err := net.Dial("tcp", ":8000")
	if err != nil {
		logrus.Fatalf("%s", err.Error())
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(time.Second * 1))
	reader := bufio.NewReader(conn)
	var count int = 0
	for {
		_, err := conn.Write([]byte(fmt.Sprintf("Message %d\x00", count)))
		if err != nil {
			break
		}
		count++
		re, err := reader.ReadString(0)
		if err != nil {
			break
		}
		logrus.Info(re)
		time.Sleep(time.Millisecond * 90)
	}
}
