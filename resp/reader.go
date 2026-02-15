package resp

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
)

type Value struct {
	Typ   string
	Str   string
	Num   int
	Bulk  string
	Array []Value
}

type Resp struct {
	reader *bufio.Reader
}

func NewResp(r io.Reader) *Resp {
	return &Resp{
		reader: bufio.NewReader(r),
	}
}

func (r *Resp) readLine() (line []byte, n int, err error) {
	line, err = r.reader.ReadBytes('\n')

	if err != nil {
		return nil, 0, err
	}

	n = len(line)

	if n < 2 || line[n-2] != '\r' {
		return nil, 0, fmt.Errorf("protocol error: expected CRLF terminator")
	}

	return line[:n-2], n, nil
}

func (r *Resp) readInteger() (x int, n int, err error) {
	line, n, err := r.readLine()
	if err != nil {
		return 0, 0, err
	}
	num, err := strconv.ParseInt(string(line), 10, 64)
	if err != nil {
		return 0, 0, err
	}

	return int(num), n, nil
}

func (r *Resp) readArray() (Value, error) {
	length, _, err := r.readInteger()
	if err != nil {
		return Value{}, err
	}

	value := make([]Value, length)
	for i := 0; i < length; i++ {
		val, err := r.Read()
		if err != nil {
			return Value{}, err
		}
		value[i] = val
	}

	return Value{Typ: "array", Array: value}, nil
}

func (r *Resp) readBulk() (Value, error) {
	length, _, err := r.readInteger()
	if err != nil {
		return Value{}, err
	}
	bulk := make([]byte, length)

	_, err = r.reader.Read(bulk)

	if err != nil {
		return Value{}, err
	}

	// Read the trailing CRLF
	_, _, err = r.readLine()

	if err != nil {
		return Value{}, err
	}

	return Value{Typ: "bulk", Bulk: string(bulk)}, nil
}

func (r *Resp) Read() (Value, error) {
	_type, err := r.reader.ReadByte()
	if err != nil {
		return Value{}, err
	}

	switch _type {
	case ARRAY:
		return r.readArray()
	case BULK:
		return r.readBulk()

	default:
		return Value{}, fmt.Errorf("protocol error: invalid RESP type byte: %c", _type)
	}
}
