package main

import (
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

func main() {
	mensaje := "correct horse battery staple$argon2id$v=19$m=65536,t=3,p=4$naKazWZBrmYJnYaU8n25Dg$ojymH+MoYGwdij7DAoiKJ8fsbo5dxTweaU6ioIESjcM"
	slice := strings.Split(mensaje, "$")
	if len(slice) != 6 {
		panic("wrong hash")
	}
	salt, _ := base64.RawStdEncoding.DecodeString(slice[4])
	originHash, _ := base64.RawStdEncoding.DecodeString(slice[5])
	newHash := argon2.IDKey([]byte(slice[0]), salt, 3, 65536, 4, uint32(len(originHash)))
	fmt.Println(base64.RawStdEncoding.EncodeToString(originHash))
	fmt.Println(base64.RawStdEncoding.EncodeToString(newHash))
	if subtle.ConstantTimeCompare(originHash, newHash) == 1 {
		fmt.Println("Ta bien")
	} else {
		fmt.Println("Ta mal")
	}
}
