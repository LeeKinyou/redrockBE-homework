package Calculator

import "fmt"

// go语言居然没有栈

type MyStack[T any] struct {
	items []T
}

func NewStack[T any]() *MyStack[T] {
	return &MyStack[T]{items: make([]T, 0)}
}

func (s *MyStack[T]) Push(item T) {
	s.items = append(s.items, item)
}

func (s *MyStack[T]) Pop() (T, error) {
	var zero T
	if s.IsEmpty() {
		return zero, fmt.Errorf("栈为空")
	}
	index := len(s.items) - 1
	item := s.items[index]
	s.items = s.items[:index]
	return item, nil
}

func (s *MyStack[T]) Top() (T, error) {
	var zero T
	if s.IsEmpty() {
		return zero, fmt.Errorf("栈为空")
	}
	return s.items[len(s.items)-1], nil
}

func (s *MyStack[T]) IsEmpty() bool {
	return len(s.items) == 0
}

func (s *MyStack[T]) Size() int {
	return len(s.items)
}
