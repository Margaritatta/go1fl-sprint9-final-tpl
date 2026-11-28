package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements генерирует слайс положительных случайных чисел.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}

	data := make([]int, size)
	maxInt := int(^uint(0) >> 1)

	for i := range data {
		data[i] = rand.Intn(maxInt) + 1
	}

	return data
}

// maximum находит максимальное значение в слайсе.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	max := data[0]

	for _, value := range data[1:] {
		if value > max {
			max = value
		}
	}

	return max
}

// maxChunks находит максимальное значение,
// разделяя слайс на восемь частей и используя горутины.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	if len(data) < CHUNKS {
		return maximum(data)
	}

	partMaxima := make([]int, CHUNKS)

	var wg sync.WaitGroup

	for i := 0; i < CHUNKS; i++ {
		start := i * len(data) / CHUNKS
		end := (i + 1) * len(data) / CHUNKS

		wg.Add(1)

		go func(index, start, end int) {
			defer wg.Done()
			partMaxima[index] = maximum(data[start:end])
		}(i, start, end)
	}

	wg.Wait()

	return maximum(partMaxima)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)

	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")

	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start).Microseconds()

	fmt.Printf(
		"Максимальное значение элемента: %d\nВремя поиска: %d µs\n",
		max,
		elapsed,
	)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)

	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start).Microseconds()

	fmt.Printf(
		"Максимальное значение элемента: %d\nВремя поиска: %d µs\n",
		max,
		elapsed,
	)
}

