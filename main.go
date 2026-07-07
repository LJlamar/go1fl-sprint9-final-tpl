package main

import (
	"errors"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) ([]int, error) {
	numbers := []int{}
	if size == 0 {
		err := errors.New("An error occured: given value of parameter \"size\" equals zero, result would be the empty list")

		return numbers, err
	} else {
		for i := 0; i < size; i++ {
			numbers = append(numbers, rand.Int())
			//fmt.Println(numbers)
		}
		return numbers, nil
	}
}

// maximum returns the maximum number of elements.
func maximum(data []int) (int, error) {
	if len(data) == 0 {
		err := errors.New("An error occured: given list is empty, maximum value can't be found, will return -1")
		return -1, err
	}
	if len(data) == 1 {
		return data[0], nil
	}

	max := 0
	for _, v := range data {
		if v > max {
			max = v
		}
	}
	return max, nil
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) (int, error) {
	if len(data) == 0 {
		err := errors.New("An error occured: given list is empty, maximum value can't be found, will return -1")
		return -1, err
	}
	if len(data) == 1 {
		return data[0], nil
	}

	var chunks [][]int
	chunkSize := SIZE / CHUNKS
	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSize
		end := start + chunkSize
		chunks = append(chunks, data[start:end])
		//fmt.Printf("i=%d, начальное значение: %d, конечное: %d, последнее в чанке: %d\n", i, start, end, (chunks[i][12500000-1]))
	}

	maximumsInChunks := make([]int, 8)
	var wg sync.WaitGroup

	for k, v := range chunks {
		wg.Add(1)
		go func(k int, v []int) {
			defer wg.Done()
			maxInChunk, err := maximum(v)
			if err != nil {
				fmt.Printf("error occured with internal list: \" %v\"/ln", err)
			}
			maximumsInChunks[k] = maxInChunk
		}(k, v)
	}
	wg.Wait()
	max, err := maximum(maximumsInChunks)
	if err != nil {
		return -1, err
	}
	return max, nil
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	numbers, err := generateRandomElements(SIZE)
	if err != nil {
		fmt.Println(err)
	}
	//fmt.Println(len(numbers))

	fmt.Println("Ищем максимальное значение в один поток")

	start := time.Now()
	max, err := maximum(numbers)
	if err != nil {
		fmt.Println(err)
	}
	elapsed := time.Since(start).Microseconds()

	//fmt.Printf("Максимальное значение за один поток: %d\n", max)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	//fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)

	start = time.Now()
	max, err = maxChunks(numbers)
	if err != nil {
		fmt.Println(err)
	}
	elapsed = time.Since(start).Microseconds()
	//fmt.Printf("Максимальное значение за чанки: %d\n", max)
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
