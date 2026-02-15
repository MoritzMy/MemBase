package resp

import "strconv"

func (v Value) Marshal() []byte {
	switch v.Typ {
	case "array":
		return v.marshalArray()
	case "bulk":
		return v.marshalBulk()
	case "string":
		return v.marshalString()
	case "error":
		return v.marshalError()
	case "integer":
		return v.marshalInteger()
	default:
		return []byte{}
	}
}

func (v Value) marshalString() []byte {
	return []byte(string(STRING) + v.Str + "\r\n")
}

func (v Value) marshalInteger() []byte {
	return []byte(string(INTEGER) + strconv.Itoa(v.num) + "\r\n")
}

func (v Value) marshalBulk() []byte {
	return []byte(string(BULK) + strconv.Itoa(len(v.bulk)) + "\r\n" + v.bulk + "\r\n")
}

func (v Value) marshalArray() []byte {
	result := string(ARRAY) + strconv.Itoa(len(v.arr)) + "\r\n"
	for _, elem := range v.arr {
		result += string(elem.Marshal())
	}
	return []byte(result)
}

func (v Value) marshalError() []byte {
	return []byte(string(ERROR) + v.Str + "\r\n")
}

func (v Value) marshallNull() []byte {
	return []byte("$-1\r\n")
}
