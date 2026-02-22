package main

import (
	"errors"
	"fmt"
	"math/rand"
	"time"
)

/*
ERRORS
1.
# Задание: Возврат ошибки без дополнительных пакетов

Реализуйте функцию `handle() error`, которая возвращает ошибку,
**не используя дополнительные пакеты** (кроме уже импортированного `fmt`).

## Требования
1. Функция `handle()` должна возвращать тип `error`.
2. Запрещено подключать пакеты, кроме `fmt`.
3. Ошибка должна содержать текст (не `nil`).
*/
func handle() error {
	return fmt.Errorf("вернули ошибку")
}

/*
2.
# Кастомные ошибки в Go

Реализуйте три типа кастомных ошибок:
1. Простую ошибку через `errors.New()`.
2. Ошибку с форматированием через `fmt.Errorf()`.
3. Структуру `MyError`, реализующую интерфейс `error`.

## Требования
1. **Простая ошибка**:
   - Создайте функцию `SimpleError() error`, возвращающую ошибку с текстом "простая ошибка".
*/

func SimpleError() error {
	//var newError = errors.New("простая ошибка")
	return errors.New("простая ошибка")
}

/*
2. **Форматированная ошибка**:
   - Создайте функцию `FormattedError(age int) error`, которая возвращает ошибку в формате:
"ошибка: возраст %d недопустим".
   - Добавьте оборачивание ошибки с `%w`.
*/

func FormattedError(age int) error {
	err := fmt.Errorf("ошибка: возраст %d недопустим", age)
	return fmt.Errorf("ужас: %w", err)
}

/*
3. **Структура `MyError`**:
  - Реализуйте метод `Error() string`.
  - Добавьте поле `Code int` для кода ошибки.
  - Создайте функцию `StructError() error`, возвращающую `MyError{Code: 404, Msg: "не найдено"}`.
*/

type MyError struct {
	code    int
	message string
}

func (e MyError) Error() string {
	return fmt.Sprintf("ошибка: %d, %s ", e.code, e.message)
}
func StructError() error {
	return MyError{
		code:    404,
		message: "не найденно",
	}
}

/*
3.
# Анализ цепочек ошибок в Go error.Is

Напишите функцию `ProcessError(err error)`, которая:
1. Проверяет, содержит ли ошибка в своей цепочке ошибку типа `TimeoutError` (кастомный тип).
2. Если содержит, выводит "Требуется повторная попытка".
3. Проверяет, содержит ли ошибка в своей цепочке ошибку `ErrNotFound` (стандартная ошибка).
4. Если содержит, выводит "Ресурс не найден".
5. Для остальных ошибок выводит "Неизвестная ошибка".

## Требования
1. Определите кастомные ошибки:
   ```go
   var (
       ErrNotFound   = errors.New("ресурс не найден")
       TimeoutError = errors.New("таймаут операции")
   )
2. Создайте функцию SimulateRequest() error, которая:
   - В 50% случаев возвращает TimeoutError, обёрнутую в fmt.Errorf("запрос не выполнен: %w", TimeoutError).
   - В 30% случаев возвращает ErrNotFound, обёрнутую в fmt.Errorf("ошибка: %w", ErrNotFound).
   - В 20% случаев возвращает новую ошибку "неизвестная ошибка".
   - Реализуйте логику анализа ошибок в ProcessError.
3. Реализуйте логику анализа ошибок в ProcessError.

4.## Требования
1. Определите кастомные ошибки:
   ```go
   var (
       ErrNotFound   = errors.New("ресурс не найден")       TimeoutError = errors.New("таймаут операции")   )2. Создайте функцию SimulateRequest() error, которая:
   - В 50% случаев возвращает TimeoutError, обёрнутую в fmt.Errorf("запрос не выполнен: %w", TimeoutError).
   - В 30% случаев возвращает ErrNotFound, обёрнутую в fmt.Errorf("ошибка: %w", ErrNotFound).
   - В 20% случаев возвращает новую ошибку "неизвестная ошибка".
   - Реализуйте логику анализа ошибок в ProcessError.
3. Реализуйте логику анализа ошибок в ProcessError.
*/

var (
	ErrNotFound  = errors.New("ресурс не найден")
	TimeoutError = errors.New("таймаут операции")
)

func ProcessError(err error) {
	if err == nil {
		return
	}
	switch {
	case errors.Is(err, ErrNotFound):

		fmt.Printf("Требуется повторная попытка")
	case errors.Is(err, TimeoutError):

		fmt.Printf("Ресурс не найден")
	default:
		fmt.Printf("неизвестная ошибка")
	}
}

func SimulateRequest() error {
	rand.Seed(time.Now().UnixNano())
	n := rand.Intn(100)

	switch n {
	case 50:
		return fmt.Errorf("запрос не выполнен: %w", TimeoutError)
	case 30:
		return fmt.Errorf("ошибка: %w", ErrNotFound)
	case 20:
		return errors.New("неизвестная ошибка")
	}
	return nil
}

func main() {
	err := SimpleError()
	ProcessError(err)
}
