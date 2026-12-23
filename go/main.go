package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	// go run . bench - запуск бенчмарка
	if len(os.Args) > 1 && os.Args[1] == "bench" {
		runBenchmark()
		return
	}

	demoSerialization()
	demoInterfaces()
	demoFactory()
}

// demoSerialization - ручная проверка из пункта 5.1.
func demoSerialization() {
	fmt.Println("=== ToMap / FromMap ===")
	u := User{
		Name:       "Анна",
		Email:      "anna@mail.ru",
		Address:    Address{"Ставрополь", "Ленина", "1"},
		Registered: time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC),
		Products: []Product{{Name: "Кофе", Price: 350.0,
			Warehouse: Address{"Москва", "Тверская", "7"}}},
	}
	m := ToMap(u)
	fmt.Printf("%v\n", m)

	var u2 User
	if err := FromMap(m, &u2); err != nil {
		fmt.Println("ошибка:", err)
		return
	}
	fmt.Printf("%v\n", u2)
	fmt.Println("время совпало:", u.Registered.Equal(u2.Registered))
	fmt.Println("адрес совпал:", u.Address == u2.Address)
	fmt.Println("товар совпал:", u.Products[0] == u2.Products[0])

	// ошибка типов - не паника
	bad := map[string]any{"city": 123, "street": "Ленина", "house": "1"}
	var a Address
	fmt.Println("плохие данные:", FromMap(bad, &a))
}

// demoInterfaces - ручная проверка из пункта 5.2.
func demoInterfaces() {
	fmt.Println("=== интерфейсы ===")
	fmt.Println(describe("Анна"))
	fmt.Println(describe(42))
	fmt.Println(describe(3.14))
	fmt.Println(describe(true))
	fmt.Println(describe(time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)))
	fmt.Println(describe(Address{"Ставрополь", "Ленина", "1"}))
	fmt.Println(describe([]int{1, 2}))
	fmt.Println(safeToInt("не число"))
	fmt.Println(safeToInt(7))

	var s any = Address{"Ставрополь", "Ленина", "1"}
	fmt.Println(serializeAny(s))
	fmt.Println(serializeAny("строка")) // не реализует интерфейс -> map[]
}

// demoFactory - ручная проверка из пункта 5.3.
func demoFactory() {
	fmt.Println("=== фабрика ===")
	if err := Register("Address", Address{}); err != nil {
		fmt.Println(err)
	}
	obj, err := Create("Address")
	fmt.Println(obj, err)
	obj, err = Create("Product")
	fmt.Println(obj, err) // у Product есть поле Name - заполнится
	_, err = Create("NoSuchType")
	fmt.Println(err)
}
