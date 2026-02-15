package handler

import (
	"MemBase/resp"
	"sync"
)

var Handlers = map[string]func([]resp.Value) resp.Value{
	"PING":    ping,
	"SET":     set,
	"GET":     get,
	"HSET":    hset,
	"HGET":    hget,
	"HGETALL": hgetall,
}

func ping(args []resp.Value) resp.Value {
	if len(args) == 0 {
		return resp.Value{Typ: "string", Str: "PONG"}
	}
	return resp.Value{Typ: "string", Str: args[0].Bulk}
}

var SETs = map[string]string{}
var SERsMu = sync.RWMutex{}

func set(args []resp.Value) resp.Value {
	if len(args) != 2 {
		return resp.Value{Typ: "error", Str: "ERR wrong number of arguments for 'set' command"}
	}

	key := args[0].Bulk
	value := args[1].Bulk

	SERsMu.Lock()
	SETs[key] = value
	SERsMu.Unlock()

	return resp.Value{Typ: "string", Str: "OK"}
}

func get(args []resp.Value) resp.Value {
	if len(args) != 1 {
		return resp.Value{Typ: "error", Str: "ERR wrong number of arguments for 'get' command"}
	}

	key := args[0].Bulk

	SERsMu.RLock()
	value, exists := SETs[key]
	SERsMu.RUnlock()

	if !exists {
		return resp.Value{Typ: "null"}
	}

	return resp.Value{Typ: "bulk", Bulk: value}
}

var HSETs = map[string]map[string]string{}
var HSETsMu = sync.RWMutex{}

func hset(args []resp.Value) resp.Value {
	if len(args) != 3 {
		return resp.Value{Typ: "error", Str: "ERR wrong number of arguments for 'hset' command"}
	}

	hash := args[0].Bulk
	key := args[1].Bulk
	value := args[2].Bulk

	HSETsMu.Lock()
	defer HSETsMu.Unlock()

	if _, exists := HSETs[hash]; !exists {
		HSETs[hash] = make(map[string]string)
	}
	HSETs[hash][key] = value

	return resp.Value{Typ: "string", Str: "OK"}
}

func hget(args []resp.Value) resp.Value {
	if len(args) != 2 {
		return resp.Value{Typ: "error", Str: "ERR wrong number of arguments for 'hget' command"}
	}

	hash := args[0].Bulk
	key := args[1].Bulk

	HSETsMu.RLock()
	value, exists := HSETs[hash][key]
	HSETsMu.RUnlock()

	if !exists {
		return resp.Value{Typ: "null"}
	}

	return resp.Value{Typ: "bulk", Bulk: value}
}

func hgetall(args []resp.Value) resp.Value {
	if len(args) != 1 {
		return resp.Value{
			Typ: "error",
			Str: "ERR wrong number of arguments for 'hgetall' command",
		}
	}

	hash := args[0].Bulk

	HSETsMu.RLock()
	defer HSETsMu.RUnlock()

	hashMap, exists := HSETs[hash]
	if !exists {
		// Redis returns empty array, NOT null
		return resp.Value{
			Typ:   "array",
			Array: []resp.Value{},
		}
	}

	result := make([]resp.Value, 0, len(hashMap)*2)

	for field, value := range hashMap {
		result = append(result, resp.Value{
			Typ:  "bulk",
			Bulk: field,
		})

		result = append(result, resp.Value{
			Typ:  "bulk",
			Bulk: value,
		})
	}

	return resp.Value{
		Typ:   "array",
		Array: result,
	}
}
