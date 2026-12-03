package collections

import (
	"iter"
)

type Ring[T any] struct {
	list []T
}

func (r Ring[T]) Iter() iter.Seq[T] {
	return func(yield func(T) bool) {
		if len(r.list) == 0 {
			return
		} else {
			for i := 0; ; i = (i + 1) % len(r.list) {
				if !yield(r.list[i]) {
					return
				}
			}
		}
	}
}

func (r Ring[T]) Iter2() iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		if len(r.list) == 0 {
			return
		} else {
			for i := 0; ; i = (i + 1) % len(r.list) {
				if !yield(i, r.list[i]) {
					return
				}
			}
		}
	}
}
