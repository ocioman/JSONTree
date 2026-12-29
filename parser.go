package JSONTree

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
)

func skipJSONWhitespace(r *bufio.Reader) error {
	for {
		b, err := r.ReadByte()
		if err != nil {
			return err
		}

		switch b {
		case ' ', '\t', '\n', '\r':
			continue
		default:
			return r.UnreadByte()
		}
	}
}

func checkChar(wanted rune, obtained byte) error {
	if rune(obtained) != wanted {
		return fmt.Errorf("error: wanted '%c', got '%c' instead", wanted, rune(obtained))
	}

	return nil
}

func handleEscaping(next byte, str *[]rune, r *bufio.Reader) error {
	var toEscape byte
	var err error

	for next != '"' {
		if next == '\\' {
			toEscape, err = r.ReadByte()

			if err != nil {
				return err
			}

			switch toEscape {
			case 'n':
				*str = append(*str, '\n')
			case '"':
				*str = append(*str, '"')
			case 't':
				*str = append(*str, '\t')
			case '\\':
				*str = append(*str, '\\')
			case '/':
				*str = append(*str, '/')
			case 'b':
				*str = append(*str, '\b')
			case 'r':
				*str = append(*str, '\r')
			case 'f':
				*str = append(*str, '\f')
			default:
				return fmt.Errorf("error: invalid escape sequence")
			}
		} else {
			*str = append(*str, rune(next))
		}

		next, err = r.ReadByte()

		if err != nil {
			return err
		}
	}

	return err
}

func readKey(r *bufio.Reader) (string, error) {
	next, err := r.ReadByte()

	if err != nil {
		return "", err
	}

	err = checkChar('"', next)

	if err != nil {
		return "", err
	}

	if c, err := r.Peek(1); err == nil {
		if c[0] == '"' {
			return "", fmt.Errorf("error: key is empty")
		}
	} else {
		return "", err
	}

	var key []rune

	next = ' '

	err = handleEscaping(next, &key, r)

	if err != nil {
		return "", err
	}

	key = key[1:]

	return string(key), nil
}

func checkKind(r *bufio.Reader) (Kind, error) {

	next, err := r.Peek(1)

	if err != nil {
		return invalid, err
	}

	switch next[0] {
	case '"':
		return str, err
	case '[':
		return array, err
	case 't':
		return boolean, err
	case 'f':
		return boolean, err
	case '{':
		return object, err
	default:
		if next[0] >= '0' && next[0] <= '9' {
			return number, err
		}

		return invalid, incompatibleKindErr{}
	}
}

func ParseNumber(r *bufio.Reader) (float64, error) {
	var next byte
	var err error
	var numStr []rune

	for {
		if c, err := r.Peek(1); err == nil {
			if c[0] == ',' || c[0] == '}' || c[0] == '\n' || c[0] == '\r' || c[0] == '\t' || c[0] == ' ' || c[0] == ']' {
				break
			}
		} else if errors.Is(err, io.EOF) {
			break
		} else {
			return 0, err
		}

		next, err = r.ReadByte()

		if err != nil {
			return 0, err
		}

		numStr = append(numStr, rune(next))
	}

	num, err := strconv.ParseFloat(string(numStr), 64)

	if err != nil {
		return 0, err
	}

	return num, err
}

func ParseString(r *bufio.Reader) (string, error) {
	var str []rune

	next, err := r.ReadByte()

	if err != nil {
		return "", err
	}

	err = checkChar('"', next)

	if err != nil {
		return "", err
	}

	next, err = r.ReadByte()

	if err != nil {
		return "", err
	}

	err = handleEscaping(next, &str, r)

	if err != nil {
		return "", err
	}

	return string(str), err
}

func ParseBool(r *bufio.Reader) (bool, error) {
	var boolStr []rune
	var err error
	var next byte

	for {
		if c, err := r.Peek(1); err == nil {
			if c[0] == ',' || c[0] == '}' || c[0] == '\n' || c[0] == '\r' || c[0] == '\t' || c[0] == ' ' || c[0] == ']' {
				break
			}
		} else if errors.Is(err, io.EOF) {
			break
		} else {
			return false, err
		}

		next, err = r.ReadByte()

		if err != nil {
			return false, err
		}

		boolStr = append(boolStr, rune(next))
	}

	if string(boolStr) == "true" {
		return true, err
	} else if string(boolStr) == "false" {
		return false, err
	}

	return false, incompatibleKindErr{}
}

func ParseObject(root *JSONNode, r *bufio.Reader) error {
	err := skipJSONWhitespace(r)

	if err != nil {
		return err
	}

	opening, err := r.ReadByte()

	if err != nil {
		return err
	}

	err = checkChar('{', opening)

	if err != nil {
		return err
	}

	err = skipJSONWhitespace(r)

	if err != nil {
		return err
	}

	if c, err := r.Peek(1); err == nil {
		err = checkChar('"', c[0])

		if err != nil {
			return err
		}
	} else {
		return err
	}

	for {
		key, err := readKey(r)

		if err != nil {
			return err
		}

		root.key = key

		err = skipJSONWhitespace(r)

		if err != nil {
			return err
		}

		colon, err := r.ReadByte()

		if err != nil {
			return err
		}

		err = checkChar(':', colon)

		if err != nil {
			return err
		}

		err = skipJSONWhitespace(r)

		if err != nil {
			return err
		}

		kind, err := checkKind(r)

		if err != nil {
			return err
		}

		root.kind = kind

		switch kind {
		case object:
			root.leftChild = &JSONNode{parent: root}
			err := ParseObject(root.leftChild, r)
			if err != nil {
				return err
			}
		case number:
			num, err := ParseNumber(r)

			if err != nil {
				return err
			}
			root.content = num
		case str:
			str, err := ParseString(r)

			if err != nil {
				return err
			}

			root.content = str
		case boolean:
			boolean, err := ParseBool(r)

			if err != nil {
				return err
			}

			root.content = boolean
		case array:
			arr, err := ParseArray(r)

			if err != nil {
				return err
			}

			root.content = arr
		default:
			return incompatibleKindErr{}
		}

		err = skipJSONWhitespace(r)

		if err != nil {
			return err
		}

		root.rightSibling = &JSONNode{parent: root}

		if next, err := r.Peek(1); err == nil {
			if next[0] == '}' {
				_, err := r.ReadByte()

				if err != nil {
					return err
				}
				break
			} else {
				err = checkChar(',', next[0])

				if err != nil {
					return err
				}

				_, err := r.ReadByte()

				if err != nil {
					return err
				}
			}
		} else {
			return err
		}

		root = root.rightSibling

		err = skipJSONWhitespace(r)

		if err != nil {
			return err
		}
	}

	root.rightSibling = nil

	return nil
}

func ParseArray(r *bufio.Reader) ([]any, error) {
	var next byte
	var err error
	var c []byte
	var arr []any
	var k Kind

	err = skipJSONWhitespace(r)

	if err != nil {
		return nil, err
	}

	if next, err = r.ReadByte(); err == nil {
		err = checkChar('[', next)

		if err != nil {
			return nil, err
		}
	} else {
		return nil, err
	}

	err = skipJSONWhitespace(r)

	if err != nil {
		return nil, err
	}

	for {
		if c, err = r.Peek(1); err == nil {
			if c[0] == ']' {
				break
			}
		} else {
			return nil, err
		}

		k, err = checkKind(r)

		if err != nil {
			return nil, err
		}

		switch k {
		case number:
			num, err := ParseNumber(r)

			if err != nil {
				return nil, err
			}

			arr = append(arr, num)
		case boolean:
			boolean, err := ParseBool(r)

			if err != nil {
				return nil, err
			}

			arr = append(arr, boolean)
		case str:
			str, err := ParseString(r)

			if err != nil {
				return nil, err
			}

			arr = append(arr, str)
		case object:
			root := &JSONNode{
				kind: object,
			}

			err := ParseObject(root, r)

			if err != nil {
				return nil, err
			}

			arr = append(arr, root)
		case array:
			array, err := ParseArray(r)

			if err != nil {
				return nil, err
			}

			arr = append(arr, array)
		default:
			return nil, incompatibleKindErr{}
		}

		err = skipJSONWhitespace(r)

		if err != nil {
			return nil, err
		}

		if c, err = r.Peek(1); err == nil {
			if c[0] != ']' {
				err = checkChar(',', c[0])

				if err != nil {
					return nil, err
				}

				next, err = r.ReadByte()

				if err != nil {
					return nil, err
				}

				err = skipJSONWhitespace(r)

				if err != nil {
					return nil, err
				}
			}
		} else {
			return nil, err
		}
	}

	next, err = r.ReadByte()

	return arr, err
}

func ParseJSON(r *bufio.Reader) (*JSONNode, error) {
	var kind Kind
	root := &JSONNode{}

	err := skipJSONWhitespace(r)

	if err != nil {
		return nil, err
	}

	kind, err = checkKind(r)

	if err != nil {
		return nil, err
	}

	switch kind {
	case number:
		root.kind = number
		root.content, err = ParseNumber(r)

		if err != nil {
			return nil, err
		}
	case str:
		root.kind = str
		root.content, err = ParseString(r)

		if err != nil {
			return nil, err
		}
	case array:
		root.kind = array
		root.content, err = ParseArray(r)

		if err != nil {
			return nil, err
		}
	case boolean:
		root.kind = boolean
		root.content, err = ParseBool(r)

		if err != nil {
			return nil, err
		}
	case object:
		root.kind = object

		root.rightSibling = &JSONNode{parent: root}

		err = ParseObject(root.rightSibling, r)

		if err != nil {
			return nil, err
		}
	default:
		return nil, incompatibleKindErr{}
	}

	err = skipJSONWhitespace(r)

	if !errors.Is(err, io.EOF) && err != nil {
		return nil, err
	}

	_, err = r.Peek(1)

	if err == nil {
		return nil, fmt.Errorf("error: unexpected characters at the end of JSON")
	} else if !errors.Is(err, io.EOF) {
		return nil, err
	}

	return root, nil
}
