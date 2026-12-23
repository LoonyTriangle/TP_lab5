package main

import (
	"fmt"
	"time"
)

const (
	nObjects = 10000
	nRuns    = 3
	warmup   = 200
)

// buildUsers создает n одинаковых пользователей (такие же, как в Python).
func buildUsers(n int) []User {
	users := make([]User, n)
	for i := 0; i < n; i++ {
		products := make([]Product, 3)
		for j := 0; j < 3; j++ {
			products[j] = Product{
				Name:      "Кофе",
				Price:     350.0,
				Warehouse: Address{"Москва", "Тверская", "7"},
			}
		}
		users[i] = User{
			Name:       "Анна",
			Email:      "anna@mail.ru",
			Address:    Address{"Ставрополь", "Ленина", "1"},
			Registered: time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC),
			Products:   products,
		}
	}
	return users
}

// measure возвращает время каждого прогона сериализации.
func measure(users []User, runs int) []time.Duration {
	// прогрев, результат не учитываем
	for i := 0; i < warmup; i++ {
		_ = ToMap(users[i%len(users)])
	}

	times := make([]time.Duration, 0, runs)
	for r := 0; r < runs; r++ {
		start := time.Now()
		for _, u := range users {
			_ = ToMap(u)
		}
		times = append(times, time.Since(start))
	}
	return times
}

// runBenchmark запускается командой: go run . bench
// Замеряет ToMap без кэша типов и с кэшем (бонусы 6.2 и 7.3).
func runBenchmark() {
	users := buildUsers(nObjects)

	for _, cached := range []bool{false, true} {
		useTypeCache = cached
		if cached {
			fmt.Println("--- с кэшем типов (sync.Map) ---")
		} else {
			fmt.Println("--- без кэша ---")
		}

		var sum time.Duration
		for i, d := range measure(users, nRuns) {
			perObject := float64(d.Nanoseconds()) / 1000 / float64(len(users))
			fmt.Printf("прогон %d: %v (%.1f мкс/объект)\n", i+1, d, perObject)
			sum += d
		}
		avg := sum / nRuns
		fmt.Printf("среднее: %v (%.1f мкс/объект)\n",
			avg, float64(avg.Nanoseconds())/1000/float64(len(users)))
	}
	useTypeCache = true
}
