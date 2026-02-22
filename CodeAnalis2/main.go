package main

import "fmt"

/*
2.
# Задание: Анализ кода на Go

**Ваша задача:** Определить вывод программы и зафиксировать ответы **в сообщениях коммитов**
с кратким объяснением логики.
Исправьте код так, чтобы defer вывел обновленное значение value.
package main

import "fmt"

	func main() {
	    value := 123
	    defer fmt.Println(value) // выведет в самом конце значение, но сохраняет выводимое значение, а значит - 123
	    changeValue(&value) // меняем значение 123 на 456
	}

	func changeValue(value *int) {
	    *value = 456
	}
*/
func main() {
	value := 123

	defer func() {
		fmt.Println(value) // заключив в отдельную функцию мы вызовем defer всей функции уже в конце, после
		// отработки измеения значения, а значит вывод будет 456
	}()
	changeValue(&value)
}
func changeValue(value *int) {
	*value = 456
}

/*
3.
**Ваша задача:** Определить вывод программы и зафиксировать ответы **в сообщениях коммитов**
с кратким объяснением логики.
package main

import (
	"errors"
	"fmt"
)

func main() {
    println("Case 1")
    case1()
    println()
    println()

    println("Case 2")
    case2()
    println()
    println()

    println("Case 3")
    case3()
    println()
    println()

}

func case1() {
    helperWithDefer := func(isError bool) error {
        var retVal error

        defer func() {
            retVal = errors.New("Extra error")
        }()

        if isError {
            retVal = errors.New("Default error")
        }

        return retVal
    }

    helperWithoutDefer := func(isError bool) error {
        var retVal error

        if isError {
            retVal = errors.New("Default error")
        }

        return retVal
    }

    fmt.Println("\twithout:")
    fmt.Println(helperWithoutDefer(false))
    fmt.Println(helperWithoutDefer(true))
    fmt.Println("\twith:")
    fmt.Println(helperWithDefer(false))
    fmt.Println(helperWithDefer(true))

// Если я правильно понял - в чём я не уврен, то что мы вызываем тут defer в отдельной функции - помогает нам примерно никак
// Значения не возращаются, мы просто остовляем всё в локальных вариантах и имеем что-то вроде:
// without -> nil -> Default error ->  with -> nil -> Default error ???
// и в итоге defer, который выполняется после return retVal - не вляет на финальное значение
}

func case2() {
    helperWithDefer := func(isError bool) (retVal error) {
        defer func() {
            retVal = errors.New("Extra error")
        }()

        if isError {
            retVal = errors.New("Default error")
        }

        return
    }

    helperWithoutDefer := func(isError bool) (retVal error) {
        if isError {
            retVal = errors.New("Default error")
        }

        return
    }

    fmt.Println("\twithout:")
    fmt.Println(helperWithoutDefer(false))
    fmt.Println(helperWithoutDefer(true))
    fmt.Println("\twith:")
    fmt.Println(helperWithDefer(false))
    fmt.Println(helperWithDefer(true))

// В этом примере изменения будут видны - так как мы возращаем результат функции
// то есть схема будет что-то вроде вот такого:
// without -> nil -> Default error -> with -> Extra error
// ну и так как мы возвращаем именованный формат - получаем ожидаемую работу defer

}

func case3() {
    helperWithDefer := func(isError bool) (retVal error) {
        defer func() {
            retVal = errors.New("First Error")
        }()

        defer func() {
            retVal = errors.New("Second Error")
        }()
// два defer сложатся в LIFO цепочку и будут отрабатывать в таком порядке
        if isError {
            retVal = errors.New("Default error")
        }

        return
    }

    helperWithoutDefer := func(isError bool) (retVal error) {
        if isError {
            retVal = errors.New("Default error")
        }

        return
    }

    fmt.Println("\twithout:")
    fmt.Println(helperWithoutDefer(false))
    fmt.Println(helperWithoutDefer(true))
    fmt.Println("\twith:")
    fmt.Println(helperWithDefer(false))
    fmt.Println(helperWithDefer(true))

// То есть у нас в начале выпадет - retVal = errors.New("Second Error"), а уже потом - retVal = errors.New("First Error")
}

*/
