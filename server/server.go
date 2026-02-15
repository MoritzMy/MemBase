package server

import (
	"MemBase/aof"
	"MemBase/handler"
	"MemBase/resp"
	"fmt"
	"strings"
)

func Start() {
	in := startListener()
	_aof, err := aof.NewAof("database.aof")
	if err != nil {
		fmt.Println("Error initializing AOF:", err)
		return
	}
	defer _aof.Close()

	_aof.Read(func(value resp.Value) {
		command := strings.ToUpper(value.Array[0].Bulk)
		args := value.Array[1:]

		handler, ok := handler.Handlers[command]
		if !ok {
			fmt.Println("Invalid command: ", command)
			return
		}

		handler(args)
	})

	for msg := range in {
		conn := msg.Conn
		v := msg.Value

		if v.Typ != "array" || len(v.Array) == 0 {
			continue
		}

		blk := v.Array[0]

		if blk.Typ != "bulk" {
			continue
		}

		cmd := strings.ToUpper(blk.Bulk)
		args := v.Array[1:]

		writer := resp.NewWriter(conn)

		handler, ok := handler.Handlers[cmd]
		if !ok {
			writer.Write(resp.Value{Typ: "error", Str: "ERR unknown command '" + cmd + "'"})
			fmt.Println("Unknown command:", cmd)
			continue
		}

		if cmd == "SET" || cmd == "HSET" {
			_aof.Write(v)
		}

		result := handler(args)
		writer.Write(result)
	}
}
