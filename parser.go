package JSONTree

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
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

func parseNumber(r *bufio.Reader) (float64, error) {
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

func parseString(r *bufio.Reader) (string, error) {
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

func parseBool(r *bufio.Reader) (bool, error) {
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

func parseObject(root *JSONNode, r *bufio.Reader) error {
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
			err := parseObject(root.leftChild, r)
			if err != nil {
				return err
			}
		case number:
			num, err := parseNumber(r)

			if err != nil {
				return err
			}
			root.content = num
		case str:
			str, err := parseString(r)

			if err != nil {
				return err
			}

			root.content = str
		case boolean:
			boolean, err := parseBool(r)

			if err != nil {
				return err
			}

			root.content = boolean
		case array:
			arr, err := parseArray(r)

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

func parseArray(r *bufio.Reader) ([]any, error) {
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
			num, err := parseNumber(r)

			if err != nil {
				return nil, err
			}

			arr = append(arr, num)
		case boolean:
			boolean, err := parseBool(r)

			if err != nil {
				return nil, err
			}

			arr = append(arr, boolean)
		case str:
			str, err := parseString(r)

			if err != nil {
				return nil, err
			}

			arr = append(arr, str)
		case object:
			root := &JSONNode{
				kind: object,
			}

			root.leftChild = &JSONNode{parent: root}

			err := parseObject(root.leftChild, r)

			if err != nil {
				return nil, err
			}

			arr = append(arr, root)
		case array:
			array, err := parseArray(r)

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

func ParseJSON(r io.Reader) (*JSONNode, error) {
	br := bufio.NewReader(r)

	var kind Kind
	root := &JSONNode{}

	err := skipJSONWhitespace(br)

	if err != nil {
		return nil, err
	}

	kind, err = checkKind(br)

	if err != nil {
		return nil, err
	}

	switch kind {
	case number:
		root.kind = number
		root.content, err = parseNumber(br)

		if err != nil {
			return nil, err
		}
	case str:
		root.kind = str
		root.content, err = parseString(br)

		if err != nil {
			return nil, err
		}
	case array:
		root.kind = array
		root.content, err = parseArray(br)

		if err != nil {
			return nil, err
		}
	case boolean:
		root.kind = boolean
		root.content, err = parseBool(br)

		if err != nil {
			return nil, err
		}
	case object:

		root.kind = object

		root.leftChild = &JSONNode{parent: root}

		err = parseObject(root.leftChild, br)

		if err != nil {
			return nil, err
		}
	default:
		return nil, incompatibleKindErr{}
	}

	err = skipJSONWhitespace(br)

	if !errors.Is(err, io.EOF) && err != nil {
		return nil, err
	}

	_, err = br.Peek(1)

	if err == nil {
		return nil, fmt.Errorf("error: unexpected characters at the end of JSON")
	} else if !errors.Is(err, io.EOF) {
		return nil, err
	}

	return root, nil
}

func serializeNumber(root *JSONNode, w *bufio.Writer) error {
	num, ok := root.content.(float64)

	if _, err := w.WriteString(fmt.Sprintf("%f", num)); err != nil && ok {
		return err
	} else if !ok {
		return incompatibleKindErr{}
	}

	return nil
}

func serializeBool(root *JSONNode, w *bufio.Writer) error {
	b, ok := root.content.(bool)

	if _, err := w.WriteString(fmt.Sprintf("%v", b)); err != nil && ok {
		return err
	} else if !ok {
		return incompatibleKindErr{}
	}

	return nil
}

func serializeString(root *JSONNode, w *bufio.Writer) error {
	s, ok := root.content.(string)

	if ok {
		if _, err := w.WriteRune('"'); err != nil {
			return err
		}

		for _, c := range s {
			if c == '"' {
				if _, err := w.WriteString("\\"); err != nil {
					return err
				}
			}

			if _, err := w.WriteRune(c); err != nil {
				return err
			}
		}

		if _, err := w.WriteRune('"'); err != nil {
			return err
		}
	} else {
		return incompatibleKindErr{}
	}

	return nil
}

func serializeObject(root *JSONNode, w *bufio.Writer, depth int, isArrayElem bool) error {
	var err error

	if depth == 0 && !isArrayElem {
		if _, err = w.WriteString(strings.Repeat("\t", depth)); err != nil {
			return err
		}
	}

	if !isArrayElem {
		if _, err = w.WriteString("{\n"); err != nil {
			return err
		}
	} else {
		if _, err = w.WriteRune('{'); err != nil {
			return err
		}
	}

	for root != nil {
		if !isArrayElem {
			if _, err = w.WriteString(strings.Repeat("\t", depth+1)); err != nil {
				return err
			}
		}

		if _, err = w.WriteRune('"'); err != nil {
			return err
		}

		for _, c := range root.key {
			if c == '"' {
				if _, err = w.WriteString("\\\""); err != nil {
					return err
				}
			}

			if _, err = w.WriteRune(c); err != nil {
				return err
			}
		}

		if _, err = w.WriteString("\": "); err != nil {
			return err
		}

		err = serializeNode(root, w, depth+1, isArrayElem)

		if err != nil {
			return err
		}

		root = root.rightSibling

		if root != nil {
			if _, err = w.WriteRune(','); err != nil {
				return err
			}

			if isArrayElem {
				if _, err = w.WriteRune(' '); err != nil {
					return err
				}
			}
		}

		if !isArrayElem {
			if _, err = w.WriteRune('\n'); err != nil {
				return err
			}
		}
	}

	if !isArrayElem {
		if _, err = w.WriteString(strings.Repeat("\t", depth)); err != nil {
			return err
		}
	}

	if _, err = w.WriteRune('}'); err != nil {
		return err
	}

	return nil
}

func serializeArray(root *JSONNode, w *bufio.Writer) error {
	arr, ok := root.content.([]any)

	if ok {
		if _, err := w.WriteRune('['); err != nil {
			return err
		}

		for i, e := range arr {
			switch e.(type) {
			case float64:
				if err := serializeNode(&JSONNode{kind: number, content: e}, w, 0, true); err != nil {
					return err
				}
			case bool:
				if err := serializeNode(&JSONNode{kind: boolean, content: e}, w, 0, true); err != nil {
					return err
				}
			case string:
				if err := serializeNode(&JSONNode{kind: str, content: e}, w, 0, true); err != nil {
					return err
				}
			case *JSONNode:
				n, _ := e.(*JSONNode)

				if err := serializeNode(n, w, 0, true); err != nil {
					return err
				}
			case []any:
				if err := serializeNode(&JSONNode{kind: array, content: e}, w, 0, true); err != nil {
					return err
				}
			default:
				return incompatibleKindErr{}
			}

			if i != len(arr)-1 {
				if _, err := w.WriteRune(','); err != nil {
					return err
				}
			}
		}

		if _, err := w.WriteRune(']'); err != nil {
			return err
		}
	}

	return nil
}

func serializeNode(root *JSONNode, w *bufio.Writer, depth int, isArrayElem bool) error {
	if root == nil {
		return nil
	}

	var err error

	if root.parent == nil && root.rightSibling != nil {
		return fmt.Errorf("error: multiple roots found")
	}

	switch root.kind {
	case number:
		if err = serializeNumber(root, w); err != nil {
			return err
		}
	case boolean:
		if err = serializeBool(root, w); err != nil {
			return err
		}
	case str:
		if err = serializeString(root, w); err != nil {
			return err
		}
	case object:
		if err = serializeObject(root.leftChild, w, depth, isArrayElem); err != nil {
			return err
		}
	case array:
		if err = serializeArray(root, w); err != nil {
			return err
		}
	default:
		return incompatibleKindErr{}
	}

	return nil
}

func SerializeTree(root *JSONNode, w io.Writer) error {
	bw := bufio.NewWriter(w)

	err := serializeNode(root, bw, 0, false)

	if err = bw.Flush(); err != nil {
		return err
	}
	return err
}
