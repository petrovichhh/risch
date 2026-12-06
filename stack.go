package main

import "sync"

type Stack[T any] struct {
	v   []T
	mux sync.Mutex
}

func NewStack[T any](capacity int) *Stack[T] {
	return &Stack[T]{
		v: make([]T, 0, capacity),
	}
}

func (s *Stack[T]) Push(v ...T) int {
	s.mux.Lock()
	s.v = append(s.v, v...)
	n := len(s.v)
	s.mux.Unlock()
	return n
}

func (s *Stack[T]) Pop() (T, int) {
	s.mux.Lock()
	defer s.mux.Unlock()

	if len(s.v) == 0 {
		return *new(T), -1
	}
	v := s.v[len(s.v)-1]
	s.v = s.v[:len(s.v)-1]
	return v, len(s.v)
}

func (s *Stack[T]) Len() int {
	return len(s.v)
}
