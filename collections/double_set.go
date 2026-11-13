package collections

// DoubleSet is a set of (T, V) pairs, stored as a map from each first
// element to the Set of second elements paired with it.
//
// It is useful for representing many-to-many relations such as
// "user → roles" or graph adjacency, where lookups by the first element
// are common.
//
// The zero value (a nil DoubleSet) is ready to use: Add lazily allocates
// the outer map and inner sets as needed. Because the methods may need to
// allocate, they use a pointer receiver; call them on an addressable value.
//
// A DoubleSet is not safe for concurrent use.
type DoubleSet[T, V comparable] map[T]Set[V]

// Add inserts the pair (a, b). Adding an existing pair is a no-op.
func (d *DoubleSet[T, V]) Add(a T, b V) {
	if *d == nil {
		*d = make(DoubleSet[T, V])
	}
	s, ok := (*d)[a]
	if !ok {
		s = make(Set[V])
		(*d)[a] = s
	}
	s.Add(b)
}

// Has reports whether the pair (a, b) is in the set.
func (d *DoubleSet[T, V]) Has(a T, b V) bool {
	s, ok := (*d)[a]
	return ok && s.Has(b)
}

// Del removes the pair (a, b). Removing a missing pair is a no-op.
// When the last pair for a is removed, a is removed from the outer map,
// so no empty inner sets are retained.
func (d *DoubleSet[T, V]) Del(a T, b V) {
	s, ok := (*d)[a]
	if !ok {
		return
	}
	s.Del(b)
	if s.Len() == 0 {
		delete(*d, a)
	}
}
