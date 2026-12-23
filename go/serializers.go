package main

import (
	"fmt"
	"reflect"
	"strings"
	"sync"
	"time"
)

// timeType нужен, чтобы отличать time.Time от остальных структур.
var timeType = reflect.TypeOf(time.Time{})

// typeCache - кэш для бонуса 7.3: тип -> список его экспортируемых полей.
// Ключ - reflect.Type, значение - []fieldInfo.
var typeCache sync.Map

// useTypeCache включает и выключает кэш (нужно для сравнения в бенчмарке).
var useTypeCache = true

// fieldInfo - одно поле структуры, которое попадет в результат.
type fieldInfo struct {
	Index int    // номер поля в структуре
	Key   string // ключ в словаре (имя из тега json или имя поля)
}

// computeFields разбирает тип структуры: берет только экспортируемые поля
// и определяет для каждого ключ словаря (бонус 7.2: тег json).
func computeFields(t reflect.Type) []fieldInfo {
	var fields []fieldInfo
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		key := f.Name
		tag := f.Tag.Get("json")
		if tag == "-" {
			continue
		}
		if tag != "" {
			// тег может быть вида "name,omitempty" - берем часть до запятой
			name := strings.Split(tag, ",")[0]
			if name != "" {
				key = name
			}
		}
		fields = append(fields, fieldInfo{Index: i, Key: key})
	}
	return fields
}

// getFields возвращает поля структуры, при включенном кэше - из sync.Map.
func getFields(t reflect.Type) []fieldInfo {
	if useTypeCache {
		if cached, ok := typeCache.Load(t); ok {
			return cached.([]fieldInfo)
		}
	}
	fields := computeFields(t)
	if useTypeCache {
		typeCache.Store(t, fields)
	}
	return fields
}

// ToMap рекурсивно преобразует структуру (или map) в map[string]any.
//
// Правила:
//   - структура -> {"__class__": "<имя типа>", "<ключ>": <значение>, ...};
//   - обрабатываются только экспортируемые поля;
//   - time.Time -> строка RFC 3339;
//   - срезы -> []any, map -> map[string]any (значения обрабатываются рекурсивно);
//   - примитивы возвращаются как есть;
//   - указатели разыменовываются, nil-указатель -> nil.
//
// ToMap(nil) возвращает nil (без паники).
// Если на верхнем уровне передано не структура и не map - паника с понятным
// сообщением (сигнатура не позволяет вернуть ошибку).
func ToMap(obj any) map[string]any {
	if obj == nil {
		return nil
	}
	v := reflect.ValueOf(obj)
	for v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return nil
		}
		v = v.Elem()
	}

	result := toValue(v)
	m, ok := result.(map[string]any)
	if !ok {
		panic(fmt.Sprintf("ToMap: ожидалась структура или map, получен %s", v.Type()))
	}
	return m
}

// toValue - рекурсивная часть ToMap. Решения принимаются по Kind.
func toValue(v reflect.Value) any {
	if !v.IsValid() {
		return nil
	}

	switch v.Kind() {
	case reflect.Ptr, reflect.Interface:
		if v.IsNil() {
			return nil
		}
		return toValue(v.Elem())

	case reflect.Struct:
		// time.Time обрабатываем отдельно ДО общего разбора структур,
		// у него все поля неэкспортируемые
		if v.Type() == timeType {
			return v.Interface().(time.Time).Format(time.RFC3339)
		}
		result := map[string]any{"__class__": v.Type().Name()}
		for _, fi := range getFields(v.Type()) {
			result[fi.Key] = toValue(v.Field(fi.Index))
		}
		return result

	case reflect.Slice, reflect.Array:
		result := make([]any, v.Len())
		for i := 0; i < v.Len(); i++ {
			result[i] = toValue(v.Index(i))
		}
		return result

	case reflect.Map:
		result := map[string]any{}
		for _, key := range v.MapKeys() {
			result[fmt.Sprint(key.Interface())] = toValue(v.MapIndex(key))
		}
		return result

	case reflect.String, reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return v.Interface()

	default:
		panic(fmt.Sprintf("ToMap: тип %s не поддерживается", v.Type()))
	}
}

// FromMap восстанавливает объект obj из словаря, полученного из ToMap.
//
// obj обязан быть указателем на структуру. Все экспортируемые поля считаются
// обязательными: если ключа нет в словаре, возвращается ошибка.
// При несовпадении типов тоже возвращается ошибка (не паника).
func FromMap(m map[string]any, obj any) error {
	if obj == nil {
		return fmt.Errorf("FromMap: obj равен nil")
	}
	v := reflect.ValueOf(obj)
	if v.Kind() != reflect.Ptr || v.IsNil() {
		return fmt.Errorf("FromMap: obj должен быть непустым указателем, получен %s", v.Type())
	}
	v = v.Elem() // без Elem() CanSet() вернул бы false
	if v.Kind() != reflect.Struct {
		return fmt.Errorf("FromMap: obj должен указывать на структуру, а не на %s", v.Kind())
	}
	return fillStruct(m, v)
}

// fillStruct заполняет поля структуры v значениями из словаря m.
func fillStruct(m map[string]any, v reflect.Value) error {
	for _, fi := range getFields(v.Type()) {
		raw, ok := m[fi.Key]
		if !ok {
			return fmt.Errorf("нет обязательного поля %s", fi.Key)
		}
		if err := setValue(v.Field(fi.Index), raw); err != nil {
			return fmt.Errorf("поле %s: %w", fi.Key, err)
		}
	}
	return nil
}

// setValue записывает значение raw в поле field. Тип проверяется по Kind поля.
func setValue(field reflect.Value, raw any) error {
	if !field.CanSet() {
		return fmt.Errorf("поле нельзя изменить")
	}
	if raw == nil {
		field.Set(reflect.Zero(field.Type()))
		return nil
	}

	switch field.Kind() {
	case reflect.Ptr:
		n := reflect.New(field.Type().Elem())
		if err := setValue(n.Elem(), raw); err != nil {
			return err
		}
		field.Set(n)

	case reflect.Struct:
		if field.Type() == timeType {
			s, ok := raw.(string)
			if !ok {
				return fmt.Errorf("ожидалась строка с датой, получен %T", raw)
			}
			t, err := time.Parse(time.RFC3339, s)
			if err != nil {
				return err
			}
			field.Set(reflect.ValueOf(t))
			return nil
		}
		sub, ok := raw.(map[string]any)
		if !ok {
			return fmt.Errorf("ожидался map[string]any, получен %T", raw)
		}
		return fillStruct(sub, field)

	case reflect.Slice:
		items, ok := raw.([]any)
		if !ok {
			return fmt.Errorf("ожидался []any, получен %T", raw)
		}
		slice := reflect.MakeSlice(field.Type(), len(items), len(items))
		for i, item := range items {
			if err := setValue(slice.Index(i), item); err != nil {
				return fmt.Errorf("элемент %d: %w", i, err)
			}
		}
		field.Set(slice)

	case reflect.Map:
		src, ok := raw.(map[string]any)
		if !ok {
			return fmt.Errorf("ожидался map[string]any, получен %T", raw)
		}
		if field.Type().Key().Kind() != reflect.String {
			return fmt.Errorf("ключи map должны быть строками")
		}
		result := reflect.MakeMap(field.Type())
		for k, val := range src {
			elem := reflect.New(field.Type().Elem()).Elem()
			if err := setValue(elem, val); err != nil {
				return fmt.Errorf("ключ %s: %w", k, err)
			}
			result.SetMapIndex(reflect.ValueOf(k).Convert(field.Type().Key()), elem)
		}
		field.Set(result)

	case reflect.String:
		s, ok := raw.(string)
		if !ok {
			return fmt.Errorf("ожидалась строка, получен %T", raw)
		}
		field.SetString(s)

	case reflect.Bool:
		b, ok := raw.(bool)
		if !ok {
			return fmt.Errorf("ожидался bool, получен %T", raw)
		}
		field.SetBool(b)

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, ok := toInt64(raw)
		if !ok {
			return fmt.Errorf("ожидалось целое число, получен %T", raw)
		}
		if field.OverflowInt(n) {
			return fmt.Errorf("число %d не помещается в поле", n)
		}
		field.SetInt(n)

	case reflect.Float32, reflect.Float64:
		f, ok := toFloat64(raw)
		if !ok {
			return fmt.Errorf("ожидалось число, получен %T", raw)
		}
		field.SetFloat(f)

	case reflect.Interface:
		if field.NumMethod() != 0 {
			return fmt.Errorf("интерфейс %s не поддерживается", field.Type())
		}
		field.Set(reflect.ValueOf(raw))

	default:
		return fmt.Errorf("тип %s не поддерживается", field.Type())
	}
	return nil
}

// toInt64 пытается получить целое число из значения словаря.
func toInt64(raw any) (int64, bool) {
	switch n := raw.(type) {
	case int:
		return int64(n), true
	case int64:
		return n, true
	case float64:
		if n == float64(int64(n)) {
			return int64(n), true
		}
	}
	return 0, false
}

// toFloat64 пытается получить дробное число из значения словаря.
func toFloat64(raw any) (float64, bool) {
	switch n := raw.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	}
	return 0, false
}
