package server

import (
	"MemBase/resp"
	"net"
)

type Message struct {
	Conn  net.Conn
	Value resp.Value
}
