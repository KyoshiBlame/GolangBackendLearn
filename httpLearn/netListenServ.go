package main

import (
	"bufio"
	"fmt"
	"net"
)

func Conne(conn net.Conn) {
	name := conn.RemoteAddr().String() //имя хоста что коннектиться

	fmt.Printf("+v connected\n", name)
	conn.Write([]byte("Hello" + name + "\nr"))

	defer conn.Close()

	for {
		scanner := bufio.NewScanner(conn)
		for scanner.Scan() {
			text := scanner.Text()
			if text == "Exit" {
				conn.Write([]byte("Bye\nr"))
				fmt.Printf("%s disconnected", name)
				break
			} else if text != "" {
				conn.Write([]byte(text))
				fmt.Printf("Enter user : %v", text)
			}
		}
	}
}

func main() {
	list, err := net.Listen("tcp", ":8080")
	if err != nil {
		panic(err)
	}

	for {
		conn, err := list.Accept()
		if err != nil {
			panic(err)
		}
		go Conne(conn)
	}
}
