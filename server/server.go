package server

import "strings"

func Start() {
	out := StartListener()

	for v := range out {
		if v.Typ != "array" || len(v.Array) == 0 {
			continue
		}

		blk := v.Array[0]

		if blk.Typ != "bulk" {
			continue
		}

		cmd := strings.ToUpper(blk.Bulk)
		args := v.Array[1:]
	}
}
