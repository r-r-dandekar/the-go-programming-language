// An IntSet is a set of small non-negative integers.
package main

import (
	"bytes"
	"fmt"
)

const wordSize = 32 << (^uint(0) >> 63)

// An IntSet is a set of small non-negative integers.
// Its zero value represents the empty set.
type IntSet struct {
	words []uint
}

func main() {
	var x, y IntSet
	x.Clear()
	x.AddAll(1, 2, 3, 4)
	y.AddAll(3, 4, 5, 6)
	fmt.Println(x.Elems())
}

// Elems returns a slice containing the elements of the set
func (s *IntSet) Elems() []int {
	var elems []int
	for word := 0; word < len(s.words); word++ {
		for bit := range wordSize {
			if s.words[word]&(1<<bit) != 0 {
				x := wordSize*word + bit
				elems = append(elems, x)
			}
		}
	}
	return elems
}

// AddAll adds the non-negative values in elems to the set.
func (s *IntSet) AddAll(elems ...int) {
	for _, x := range elems {
		s.Add(x)
	}
}

// Len returns the number of elements int the set
func (s *IntSet) Len() int {
	count := 0
	for _, word := range s.words {
		count += PopCount(word)
	}
	return count
}

// Remove removes the element x from the set
func (s *IntSet) Remove(x int) {
	word, bit := x/wordSize, uint(x%wordSize)
	if word >= len(s.words) {
		return
	}
	s.words[word] = s.words[word] & (^(1 << bit))
}

// Clear removes all elements from the set
func (s *IntSet) Clear() {
	s.words = []uint{}
}

// Copy returns a copy of the set
func (s *IntSet) Copy() *IntSet {
	var copy IntSet
	for _, word := range s.words {
		copy.words = append(copy.words, word)
	}
	return &copy
}

// Has reports whether the set contains the non-negative value x.
func (s *IntSet) Has(x int) bool {
	word, bit := x/wordSize, uint(x%wordSize)
	return word < len(s.words) && s.words[word]&(1<<bit) != 0
}

// Add adds the non-negative value x to the set.
func (s *IntSet) Add(x int) {
	word, bit := x/wordSize, uint(x%wordSize)
	for word >= len(s.words) {
		s.words = append(s.words, 0)
	}
	s.words[word] |= 1 << bit
}

// UnionWith sets s to the union of s and t.
func (s *IntSet) UnionWith(t *IntSet) {
	for i, tword := range t.words {
		if i < len(s.words) {
			s.words[i] |= tword
		} else {
			s.words = append(s.words, tword)
		}
	}
}

// IntersectWith sets s to the intersection of s and t.
func (s *IntSet) IntersectWith(t *IntSet) {
	for i, tword := range t.words {
		if i < len(s.words) {
			s.words[i] &= tword
		} else {
			s.words = append(s.words, tword)
		}
	}
}

// DifferenceWith sets s to the difference of s and t.
func (s *IntSet) DifferenceWith(t *IntSet) {
	for i, tword := range t.words {
		if i < len(s.words) {
			s.words[i] &= ^tword
		} else {
			s.words = append(s.words, tword)
		}
	}
}

// SymmetricDifferenceWith sets s to the difference of s and t.
func (s *IntSet) SymmetricDifferenceWith(t *IntSet) {
	for i, tword := range t.words {
		if i < len(s.words) {
			s.words[i] = (s.words[i] | tword) & ^(s.words[i] & tword)
		} else {
			s.words = append(s.words, tword)
		}
	}
}

// String returns the set as a string of the form "{1 2 3}".
func (s *IntSet) String() string {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, word := range s.words {
		if word == 0 {
			continue
		}
		for j := 0; j < wordSize; j++ {
			if word&(1<<uint(j)) != 0 {
				if buf.Len() > len("{") {
					buf.WriteByte(' ')
				}
				fmt.Fprintf(&buf, "%d", 64*i+j)
			}
		}
	}
	buf.WriteByte('}')
	return buf.String()
}
