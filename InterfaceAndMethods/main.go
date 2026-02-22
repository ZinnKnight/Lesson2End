package main

import (
	"encoding/json"
	"errors"
	"sync"
	"time"
)

/*
Interface
1.
# Универсальный потокобезопасный кэш с TTL, очисткой и JSON-сериализацией

Реализация in-memory кэша на Go с расширенными возможностями: автоматическое удаление ключей,
очистка и сериализация данных.

---

## **Основные возможности**

**TTL (Time-To-Live)**
- Автоматическое удаление ключей по истечении времени жизни.

**Очистка кэша**
- Мгновенное удаление всех данных одной командой.

**Сериализация в JSON**
- Преобразование актуальных данных в JSON-формат.

**Потокобезопасность**
- Использование `sync.RWMutex` для конкурентного доступа.

**Универсальное хранение**
- Поддержка любых типов данных через `interface{}`.
---

## **Методы**
### **Базовые операции**

  - `Set(key string, value interface{}, ttl time.Duration)` Добавляет значение с указанным TTL
  - `Get(key string) (interface{}, bool)`  Возвращает значение (с проверкой TTL)
  - `Delete(key string)`  Удаляет конкретный ключ
  - `Exists(key string) bool` Проверяет наличие непросроченного ключа

### **Расширенные функции**
  - `Clear()` Полностью очищает кэш
  - `ToJSON() ([]byte, error)` Сериализует данные в JSON
  - `GetAs[T any](key string) (T, error)`  Типизированное получение

---

## **Пример использования**
```go

	func main() {
	    cache := NewCache()
	    // Добавление данных с TTL    cache.Set("user", User{Name: "Alice"}, time.Hour) // Хранится 1 час    cache.Set("temp_data", 42, time.Minute)           // Хранится 1 минуту
	    // Сериализация в JSON    jsonData, _ := cache.ToJSON()    fmt.Println(string(jsonData))    // {"temp_data":42,"user":{"Name":"Alice"}}

	    // Очистка кэша    cache.Clear()    fmt.Println("Exists (user):", cache.Exists("user")) // false}

--------------------
*/
//Определил основу на чём буду метды базировать
type dataPiece struct {
	Data      any
	TimeStamp int64
	// я хотел поставить time.time, но затупил и оставил пока так, как проявится озарение - сделаю по человечески
}

func (dp dataPiece) cashExpired() bool {
	if dp.TimeStamp > 0 && time.Now().UnixNano() > dp.TimeStamp {
		return true
	}
	return false
}

type Casher struct {
	mu       sync.RWMutex // Мютекс для антидатарейса, но я думаю можно как-то лучше сделать, я но я пока не знаю как
	datBits  map[string]dataPiece
	stopChan chan struct{}
	pause    time.Duration
}

// Ниже по порядку по всем базовым методам прошел по порядку

func NewCasher(cleaningTime time.Duration) *Casher {
	cleaning := &Casher{
		datBits:  make(map[string]dataPiece),
		stopChan: make(chan struct{}),
		pause:    cleaningTime,
	}
	// по идее крутить и просто вызывать метод на очистку в горутинке
	go cleaning.startCleanUp()

	return cleaning
}

// Сразу добавлю отчистку, решил что её можно выделить в отлельный метод, но отнести к стандартным
func (c *Casher) startCleanUp() {
	// вот эту штуку взял из иишки, когда делал свои задания, ещё до присоединения к команде
	tic := time.NewTicker(c.pause)
	defer tic.Stop()

	for {
		select {
		case <-tic.C:
			c.deleteOldCashe()
		case <-c.stopChan:
			return
		}
	}
}

func (c *Casher) deleteOldCashe() {
	tStomp := time.Now().UnixNano()

	c.mu.Lock()
	for k, v := range c.datBits {
		if v.TimeStamp > 0 && tStomp > v.TimeStamp {
			delete(c.datBits, k)
		}
	}
}

func (c *Casher) Stop() {
	close(c.stopChan)
}

func (c *Casher) Set(key string, value interface{}, ttl time.Duration) {
	var expire int64

	if ttl > 0 {
		expire = time.Now().Add(ttl).UnixNano()
	}

	c.mu.Lock()
	c.datBits[key] = dataPiece{
		Data:      value,
		TimeStamp: expire,
	}
	c.mu.Unlock()
}

func (c *Casher) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	val, ok := c.datBits[key]
	c.mu.RUnlock()

	if !ok {
		return nil, false
	}

	if val.cashExpired() {
		// зачистка
		return nil, false
	}
	return val.Data, true
}

func (c *Casher) Delete(key string) {
	c.mu.Lock()
	delete(c.datBits, key)
	c.mu.Unlock()
}

func (c *Casher) Exists(key string) bool {
	_, ok := c.Get(key)
	return ok
}

// Ниже расширенные функции, всё так же по порядку

func (c *Casher) Clear() {
	c.mu.Lock()
	c.datBits = make(map[string]dataPiece)
	c.mu.Unlock()
}

func (c *Casher) ToJSON() ([]byte, error) {
	c.mu.RLock()
	res := make(map[string]any, len(c.datBits))
	for k, v := range c.datBits {
		if !v.cashExpired() {
			res[k] = v.Data
		}
	}
	return json.Marshal(res)
}

// я не совсем понял как можно юзать дженерики с методом, есть ответ на стаковерфлоу, но я словил затупор мозговины и не осили
// так что просто сделал GatAs обычной функцией

func GetAs[T any](c *Casher, key string) (T, error) {
	var zero T

	v, ok := c.Get(key)
	if !ok {
		return zero, errors.New("key not found")
	}

	t, ok := v.(T)
	if !ok {
		return zero, errors.New("type asertion failed")
	}

	return t, nil
}
