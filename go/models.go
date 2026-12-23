package main

import "time"

// Address - адрес. Только экспортируемые строковые поля.
// Теги json нужны для бонуса 7.2: по ним ToMap берет имена ключей.
type Address struct {
	City   string `json:"city"`
	Street string `json:"street"`
	House  string `json:"house"`
}

// Product - товар. Содержит вложенный Address (адрес склада).
type Product struct {
	Name      string  `json:"name"`
	Price     float64 `json:"price"`
	Warehouse Address `json:"warehouse"`
}

// User - пользователь. Содержит вложенный Address и список Product.
type User struct {
	Name       string    `json:"name"`
	Email      string    `json:"email"`
	Address    Address   `json:"address"`
	Registered time.Time `json:"registered"`
	Products   []Product `json:"products"`
}
