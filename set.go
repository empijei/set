// Package set provides a generic set implementation for comparable types.
package set

import (
	"iter"
	"maps"
)

var present = struct{}{}

// Set represents a collection of unique comparable values.
type Set[T comparable] map[T]struct{}

////////////////////////
// Creation operators //
////////////////////////

// New creates a new set and initializes it with the provided elements.
func New[T comparable](elems ...T) Set[T] {
	c := Set[T]{}
	c.Insert(elems...)
	return c
}

// Collect creates a new set from the provided sequence of elements.
// If the sequence is empty, it returns nil.
func Collect[T comparable](elems iter.Seq[T]) Set[T] {
	s := Set[T]{}
	s.InsertAll(elems)
	if len(s) == 0 {
		return nil
	}
	return s
}

// Clone returns a shallow copy of the set.
func (s Set[T]) Clone() Set[T] {
	return maps.Clone(s)
}

/////////////////////
// Write Operators //
/////////////////////

// InsertAll adds all elements from the sequence to the set.
func (s Set[T]) InsertAll(elems iter.Seq[T]) {
	for v := range elems {
		s[v] = present
	}
}

// DeleteAll removes all elements from the sequence from the set.
func (s Set[T]) DeleteAll(elems iter.Seq[T]) {
	for v := range elems {
		delete(s, v)
	}
}

// Insert adds the given elements to the set.
func (s Set[T]) Insert(elems ...T) {
	for _, elem := range elems {
		s[elem] = present
	}
}

// Delete removes the given elements from the set.
func (s Set[T]) Delete(elems ...T) {
	for _, elem := range elems {
		delete(s, elem)
	}
}

////////////////////
// Read Operators //
////////////////////

// Equals reports whether the set and other contain the same elements.
func (s Set[T]) Equals(other Set[T]) bool {
	if len(s) != len(other) {
		return false
	}
	return s.HasSubset(other)
}

// All returns an iterator over the elements in the set.
func (s Set[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range s {
			if !yield(v) {
				return
			}
		}
	}
}

// Len returns the number of elements in the set.
func (s Set[T]) Len() int {
	return len(s)
}

// Has reports whether the element is present in the set.
func (s Set[T]) Has(elem T) bool {
	_, ok := s[elem]
	return ok
}

// HasSubset reports whether other is a subset of the set.
//
// The empty set is a subset of all sets.
func (s Set[T]) HasSubset(other Set[T]) bool {
	for v := range other {
		if !s.Has(v) {
			return false
		}
	}
	return true
}

///////////////////
// Set Operators //
///////////////////

// Union adds all elements from the other set to the receiver set.
func (s Set[T]) Union(more Set[T]) {
	for elem := range more {
		s[elem] = present
	}
}

// Subtract removes all elements present in the other set from the receiver set.
func (s Set[T]) Subtract(other Set[T]) {
	for elem := range other {
		delete(s, elem)
	}
}

// Intersect modifies the receiver set to keep only elements also present in other.
func (s Set[T]) Intersect(other Set[T]) {
	for elem := range s {
		if !other.Has(elem) {
			delete(s, elem)
		}
	}
}
