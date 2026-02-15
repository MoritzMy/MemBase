package server

import (
	"MemBase/resp"
	"fmt"
	"net"
)

func StartListener() <-chan resp.Value {
	port := ":6379"
	fmt.Printf("Starting server on port %s\n", port)

	l, err := net.Listen("tcp", port)

	if err != nil {
		fmt.Println(err)
		return nil
	}
	defer l.Close()

	conn, err := l.Accept()
	if err != nil {
		fmt.Println(err)
		return nil
	}
	defer conn.Close()

	ch := make(chan resp.Value)

	go func() {
		for {
			respConn := resp.NewResp(conn)
			value, err := respConn.Read()
			if err != nil {
				fmt.Println(err)
				return
			}

			fmt.Println(value)

			ch <- value
		}
	}()

	return ch
}
