package passives

import "slices"

// Set holds passives.
type Set struct {
	has  []bool
	size int
}

// NewSet returns a set of some passives.
func NewSet(ids ...ID) *Set {
	s := &Set{has: make([]bool, len(data().nodes))}
	for _, i := range ids {
		s.Add(i)
	}
	return s
}

// Has tells whether a passive is in the set.
func (s *Set) Has(i ID) bool { return s.has[i] }

// Len returns how many passives the set holds.
func (s *Set) Len() int { return s.size }

// Add puts a passive into the set.
func (s *Set) Add(i ID) {
	if !s.has[i] {
		s.has[i] = true
		s.size++
	}
}

// Drop takes a passive out of the set.
func (s *Set) Drop(i ID) {
	if s.has[i] {
		s.has[i] = false
		s.size--
	}
}

// Clone returns a copy.
func (s *Set) Clone() *Set { return &Set{has: slices.Clone(s.has), size: s.size} }

// List returns the passives in the order of their IDs.
func (s *Set) List() []ID {
	out := make([]ID, 0, s.size)
	for i, in := range s.has {
		if in {
			out = append(out, ID(i))
		}
	}
	return out
}

// Minus returns the passives that the other set does not hold.
func (s *Set) Minus(other *Set) *Set {
	out := s.Clone()
	for i, in := range other.has {
		if in {
			out.Drop(ID(i))
		}
	}
	return out
}

// Plus returns the passives of both sets.
func (s *Set) Plus(other *Set) *Set {
	out := s.Clone()
	for i, in := range other.has {
		if in {
			out.Add(ID(i))
		}
	}
	return out
}

// Common returns how many passives both sets hold.
func (s *Set) Common(other *Set) int {
	n := 0
	for i, in := range s.has {
		if in && other.has[i] {
			n++
		}
	}
	return n
}
