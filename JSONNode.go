package JSONTree

import (
	"fmt"
	"io"
	"strings"
)

type Kind uint8

const (
	invalid Kind = iota
	number
	boolean
	str
	object
	array
)

type JSONNode struct {
	kind         Kind
	content      any
	key          string
	parent       *JSONNode
	leftChild    *JSONNode
	rightSibling *JSONNode
}

type emptyErr struct {
}

func (e emptyErr) Error() string {
	return "error: the tree is empty"
}

type incompatibleKindErr struct {
}

func (e incompatibleKindErr) Error() string {
	return "error: incompatible kind"
}

func NewJSONNode(content any, key string) (*JSONNode, error) {
	node := &JSONNode{key: key}

	switch content.(type) {
	case float64:
		node.kind = number
	case bool:
		node.kind = boolean
	case []any:
		node.kind = array
	case string:
		node.kind = str
	default:
		return nil, incompatibleKindErr{}
	}

	node.content = content

	return node, nil
}

func (j *JSONNode) SetLeftChild(node *JSONNode) error {
	if j == nil {
		return emptyErr{}
	}

	j.leftChild = node

	return nil
}

func (j *JSONNode) SetRightSibling(node *JSONNode) error {
	if j == nil {
		return emptyErr{}
	}

	j.rightSibling = node

	return nil
}

func (j *JSONNode) SetParent(node *JSONNode) error {
	if j == nil {
		return emptyErr{}
	}

	j.parent = node

	return nil
}

func (j *JSONNode) GetContent() (any, error) {
	if j == nil {
		return nil, emptyErr{}
	}

	return j.content, nil
}

func (j *JSONNode) GetChild() *JSONNode {
	if j != nil {
		return j.leftChild
	}

	return nil
}

func (j *JSONNode) GetRightSibling() *JSONNode {
	if j != nil {
		return j.rightSibling
	}

	return nil
}

func (j *JSONNode) GetParent() *JSONNode {
	if j != nil {
		return j.parent
	}

	return nil
}

func (j *JSONNode) SetContent(content any) error {
	if j == nil {
		return emptyErr{}
	}

	switch j.kind {
	case number:
		if _, ok := content.(float64); ok {
			j.content = content
		} else {
			return incompatibleKindErr{}
		}
	case str:
		if _, ok := content.(string); ok {
			j.content = content
		} else {
			return incompatibleKindErr{}
		}
	case boolean:
		if _, ok := content.(bool); ok {
			j.content = content
		} else {
			return incompatibleKindErr{}
		}
	case array:
		if _, ok := content.([]any); ok {
			j.content = content
		} else {
			return incompatibleKindErr{}
		}
	default:
		return incompatibleKindErr{}
	}

	return nil
}

func (j *JSONNode) GetSiblings() []*JSONNode {
	if j == nil {
		return nil
	}

	if j.parent == nil {
		return nil
	}

	var sib []*JSONNode

	it := j.parent.leftChild

	for it != nil {
		if it != j {
			sib = append(sib, it)
		}

		it = it.rightSibling
	}

	return sib
}

func (j *JSONNode) GetKind() (Kind, error) {
	if j == nil {
		return invalid, emptyErr{}
	}

	return j.kind, nil
}

func (j *JSONNode) GetKey() (string, error) {
	if j == nil {
		return "", emptyErr{}
	}

	return j.key, nil
}

func (j *JSONNode) PrintPreorder(w io.Writer) error {
	if j == nil {
		return emptyErr{}
	}

	return printNodePreorder(w, j, 0)
}

func printNodePreorder(w io.Writer, node *JSONNode, depth int) error {
	for current := node; current != nil; current = current.rightSibling {
		indent := strings.Repeat("  ", depth)
		if current.key != "" {
			if _, err := fmt.Fprintf(w, "%s%s: ", indent, current.key); err != nil {
				return err
			}
		} else if _, err := fmt.Fprint(w, indent); err != nil {
			return err
		}

		switch current.kind {
		case object:
			if _, err := fmt.Fprintln(w, "object"); err != nil {
				return err
			}
			if err := printNodePreorder(w, current.leftChild, depth+1); err != nil {
				return err
			}
		case array:
			if _, err := fmt.Fprintln(w, "array"); err != nil {
				return err
			}
			values, ok := current.content.([]any)
			if !ok {
				return incompatibleKindErr{}
			}
			if err := printArrayPreorder(w, values, depth+1); err != nil {
				return err
			}
		case number:
			if _, err := fmt.Fprintln(w, current.content); err != nil {
				return err
			}
		case boolean:
			if _, err := fmt.Fprintln(w, current.content); err != nil {
				return err
			}
		case str:
			if _, err := fmt.Fprintln(w, current.content); err != nil {
				return err
			}
		default:
			return incompatibleKindErr{}
		}
	}

	return nil
}

func printArrayPreorder(w io.Writer, values []any, depth int) error {
	indent := strings.Repeat("  ", depth)
	for _, value := range values {
		switch item := value.(type) {
		case *JSONNode:
			if err := printNodePreorder(w, item, depth); err != nil {
				return err
			}
		case []any:
			if _, err := fmt.Fprintf(w, "%sarray\n", indent); err != nil {
				return err
			}
			if err := printArrayPreorder(w, item, depth+1); err != nil {
				return err
			}
		case string:
			if _, err := fmt.Fprintf(w, "%s- %s\n", indent, item); err != nil {
				return err
			}
		case float64, bool:
			if _, err := fmt.Fprintf(w, "%s- %v\n", indent, item); err != nil {
				return err
			}
		default:
			return incompatibleKindErr{}
		}
	}

	return nil
}
