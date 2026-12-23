package main

import (
	"fmt"
	"time"
)

// Serializable - интерфейс для типов, умеющих превращать себя в словарь.
// Реализация неявная: достаточно иметь метод Serialize() map[string]any.
type Serializable interface {
	Serialize() map[string]any
}

// Методы - value-методы, поэтому интерфейсу удовлетворяют и Address{},
// и &Address{}.

// Serialize для Address.
func (a Address) Serialize() map[string]any {
	return ToMap(a)
}

// Serialize для Product.
func (p Product) Serialize() map[string]any {
	return ToMap(p)
}

// Serialize для User.
func (u User) Serialize() map[string]any {
	return ToMap(u)
}

// describe возвращает описание значения произвольного типа (type switch).
func describe(x any) string {
	switch v := x.(type) {
	case string:
		return "строка: " + v
	case int:
		return fmt.Sprintf("целое число: %d", v)
	case float64:
		return fmt.Sprintf("дробное число: %g", v)
	case bool:
		return fmt.Sprintf("булево значение: %t", v)
	case time.Time:
		return "время: " + v.Format(time.RFC3339)
	case Address:
		return fmt.Sprintf("адрес: %s, %s, %s", v.City, v.Street, v.House)
	default:
		return fmt.Sprintf("неизвестный тип %T: %v", v, v)
	}
}

// safeToInt - безопасная форма type assertion.
// Форма value, ok := x.(int) при несовпадении типа не паникует, а возвращает
// ok == false. Небезопасная форма x.(int) (без ok) при несовпадении вызывает панику.
func safeToInt(x any) (int, bool) {
	value, ok := x.(int)
	if !ok {
		return 0, false
	}
	return value, true
}

// serializeAny сериализует значение через интерфейс Serializable.
// Если тип интерфейс не реализует - возвращает nil.
//
// В Go нельзя добавить метод чужому типу "снаружи", как это делает метакласс
// в Python: каждый тип должен сам иметь метод Serialize.
func serializeAny(x any) map[string]any {
	if s, ok := x.(Serializable); ok {
		return s.Serialize()
	}
	return nil
}
