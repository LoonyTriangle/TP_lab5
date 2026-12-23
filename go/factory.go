package main

import (
	"fmt"
	"reflect"
)

// typeRegistry - реестр: строковое имя типа -> reflect.Type (всегда сам тип
// структуры, не указатель).
var typeRegistry = map[string]reflect.Type{}

func init() {
	// регистрируем модели из models.go
	_ = Register("Address", Address{})
	_ = Register("Product", Product{})
	_ = Register("User", User{})
}

// Register добавляет тип в реестр под заданным именем.
// Принимает значение или указатель на структуру. Если имя уже занято -
// старая запись перезаписывается (так же, как в Python-реестре).
func Register(name string, sample any) error {
	t := reflect.TypeOf(sample)
	if t == nil {
		return fmt.Errorf("Register: sample равен nil")
	}
	if t.Kind() == reflect.Ptr {
		t = t.Elem() // приводим указатель к самому типу
	}
	if t.Kind() != reflect.Struct {
		return fmt.Errorf("Register: %s не является структурой", t)
	}
	typeRegistry[name] = t
	return nil
}

// Create создает новый экземпляр типа по строковому имени.
// Возвращает указатель на новый объект (*Address и т.п.).
func Create(typeName string) (any, error) {
	t, ok := typeRegistry[typeName]
	if !ok {
		return nil, fmt.Errorf("unknown type: %s", typeName)
	}
	if t.Kind() != reflect.Struct {
		return nil, fmt.Errorf("type %s is not a struct", typeName)
	}

	ptr := reflect.New(t) // указатель на новый объект
	fillDemo(ptr.Elem())  // работаем со значением по указателю
	return ptr.Interface(), nil
}

// fillDemo - демонстрация заполнения полей созданного объекта.
func fillDemo(v reflect.Value) {
	if v.Kind() != reflect.Struct {
		return
	}
	nameField := v.FieldByName("Name")
	if nameField.IsValid() && nameField.CanSet() && nameField.Kind() == reflect.String {
		nameField.SetString("заполнено фабрикой")
	}
}
