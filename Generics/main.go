package main

/*

GENERICS
# Универсальный стек (LIFO) на Go с дженериками

Реализация простого обобщенного стека с методами `Push`, `Pop`, `Peek` и `IsEmpty`.
Используются дженерики Go (1.18+).

## Требования

1. **Структура `Stack[T]`**:
   - Поле `elements` для хранения элементов (слайс `[]T`).
   - Методы:
        - `NewStack[T]() *Stack[T]`: конструктор.
        - `Push(value T)`: добавление элемента в стек.
        - `Pop() (T, bool)`: удаление и возврат верхнего элемента (с проверкой на пустоту).
        - `Peek() (T, bool)`: возврат верхнего элемента без удаления.
        - `IsEmpty() bool`: проверка стека на пустоту.

2. **Дополнительно**:
   - Гарантировать безопасность операций (например, `Pop` на пустом стеке возвращает `false`).
   - Использовать слайс для эффективного добавления/удаления элементов.

*/

type Stack[T any] struct {
	value []T
}

func (s *Stack[T]) NewStack() *Stack[T] {
	return &Stack[T]{
		value: make([]T, 0),
	}
}

func (s *Stack[T]) Push(value T) {
	s.value = append(s.value, value)
}
func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.value) == 0 {
		return zero, false
	}

	value := s.value[len(s.value)-1]
	s.value = s.value[:len(s.value)-1]
	return value, true
}

func (s *Stack[T]) Peek() (T, bool) {
	// заимствовал формат из прошлых заданий
	var zero T
	if len(s.value) == 0 {
		return zero, false
	}
	return s.value[len(s.value)-1], true
}

func (s *Stack[T]) IsEmpty() bool {
	if len(s.value) == 0 {
		return true
	}
	return false
}
