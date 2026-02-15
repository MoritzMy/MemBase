package server

import (
	"MemBase/resp"
	"fmt"
	"io"
	"net"
)

func startListener() <-chan Message {
	port := ":6379"
	fmt.Printf("Starting server on port %s\n", port)

	l, err := net.Listen("tcp", port)

	if err != nil {
		fmt.Println(err)
		return nil
	}

	ch := make(chan Message)

	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				fmt.Println(err)
				continue
			}

			go handleConnection(conn, ch)

		}
	}()

	return ch
}

func handleConnection(conn net.Conn, ch chan Message) {
	defer conn.Close()

	respConn := resp.NewResp(conn)

	for {
		v, err := respConn.Read()
		if err != nil {
			if err == io.EOF {
				fmt.Println("Client disconnected")
			} else {
				fmt.Println("Error reading from client:", err)
			}
			return
		}
		fmt.Println("Received from client:", v)
		ch <- Message{
			Conn:  conn,
			Value: v,
		}
	}
}
