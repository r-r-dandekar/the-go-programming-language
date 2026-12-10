package main

import (
	"fmt"
	"strconv"
)

type tree struct {
	value       int
	left, right *tree
}

// Sort sorts values in place.
func Sort(values []int) {
	var root *tree
	for _, v := range values {
		root = add(root, v)
	}
	appendValues(values[:0], root)
}

// appendValues appends the elements of t to values in order
// and returns the resulting slice.
func appendValues(values []int, t *tree) []int {
	if t != nil {
		values = appendValues(values, t.left)
		values = append(values, t.value)
		values = appendValues(values, t.right)
	}
	return values
}

func add(t *tree, value int) *tree {
	if t == nil {
		// Equivalent to return &tree{value: value}.
		t = new(tree)
		t.value = value
		return t
	}
	if value < t.value {
		t.left = add(t.left, value)
	} else {
		t.right = add(t.right, value)
	}
	return t
}

// returns a string representing the in-order traversal of the tree
func (t *tree) String() string {
	var str string
	if t.left != nil {
		str += t.left.String() + ", "
	}
	str += strconv.Itoa(t.value)
	if t.right != nil {
		str += ", " + t.right.String()
	}
	return str
}

func main() {
	var root *tree
	values := []int{8, 4, 13, 5, 2, 63}
	for _, v := range values {
		root = add(root, v)
	}
	fmt.Println(root)
}
