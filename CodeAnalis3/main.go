package main

/*

# Задание: Анализ кода на Go

Это задание направлено на глубокое понимание работы срезов (interface), их модификации и передачи в функциях Go.
**Ваша задача:** Определить вывод каждой из предложенных программ и зафиксировать ответы
**в сообщениях коммитов** с кратким объяснением логики.
1.
package main

import (
    "fmt"
)

type MyError struct {
    data string
}

func (m *MyError) Error() string {
    return m.data // метод структуры myerror который просто возвращает строку ошибки
// Если правильно понимаю это подобие создание кастомной ошибки с нуля
}
func foo(i int) error {
    var err *MyError // задаём переменную err, что ссылается на нашу структуру
    if i > 5 {
       err = &MyError{data: "i>5"} // выводим нашу кастомную ошибку если достигаем условия
    }
    return err // или просто возращаем ошибку, но по структура будет содержать пустую строку
}
func main() {
    err := foo(4) // создаём переменную err с функцией, что создали до этого и передаём туда
    if err != nil {
       fmt.Println("oops") // тут функция вернет oops т.к мы возращаем поинтер на интерфейс, то есть значение будет пустое
// но не nil
    } else {
       fmt.Println("ok")
    }
}

2.
package main

import (
    "fmt"
)

type errorString struct {
    s string
}

func (e errorString) Error() string {
    return e.s // как и в предыдущем примере метод что помогает реализовать нашу крафтовую ошибку
}

func checkErr(err error) {
    fmt.Println(err == nil) // тут у нас функция что принимает ошибку и проверяет её на нил и выводит bool
}

func main() {
    var e1 error // переменная e1 у нас новосозданная и создана без понитеров - проверка функцией её на nil даст
// nil, то есть выведет - true
    checkErr(e1)

    var e *errorString
    checkErr(e) // тут уже есть поинтер - nil'а не будет, значит false

    e = &errorString{}
    checkErr(e) // вот тут не совсем уверен, т.к разыменовываем ссылку на какой-то участок памяти, но мы туда ничего не ложили
// значит или будет какое-то мусорное значение, или просто пустое значение
// но в любом случае не nil
// напечатем false

    e = nil
    checkErr(e)
}

3.
package main

import "fmt"

type CustomError struct {
	message string
}

func (e *CustomError) Error() string {
	return e.message
}

func returnError(flag bool) error {
	if flag { // передаём флаг
		return &CustomError{"Что-то пошло не так"} // и результат закидываем в нашу структуру напрямую
	}
	var err *CustomError // создаём переменную с поинтером на нашу кастомную структуру и возвращаем её же
	return err
}

func main() {
	err1 := returnError(true)
	err2 := returnError(false)

	fmt.Println("err1 == nil:", err1 == nil) // по идее, вне зависимости от того передадим мы true или false - поинтер всё
// ещё будет присутсвовать, а значит наша кастомная ошибка никогда не будет nil
	fmt.Println("err2 == nil:", err2 == nil) // я полагаю, что тогда и err1 и err2 - вне зависимости от флага, выведут
// false во всех инстансах

}


*/
