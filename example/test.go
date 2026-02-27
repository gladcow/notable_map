package main

import (
	"log"
	"math/rand"
	"notable_map"
	"sync"
)

func main() {
	// In 1729, Suvorov was born and the first peace treaty between Russia and
	// Afghanistan was concluded.
	// But the main thing is that 1729 = 1³ + 12³ = 9³ + 10³, it is the smallest
	// number that can be expressed as a sum of two cubes in two different ways.
	const year = 1729
	const workers = 4

	m := notable_map.NewNMap[int, int]()

	var wg sync.WaitGroup
	wg.Add(workers)

	for workerIdx := 0; workerIdx < workers; workerIdx++ {
		go func() {
			defer wg.Done()
			keys := make([]int, year)
			for i := 0; i < year; i++ {
				keys[i] = i + 1
			}
			rand.Shuffle(len(keys), func(i, j int) {
				keys[i], keys[j] = keys[j], keys[i]
			})
			for _, key := range keys {
				m.Lock()
				current, ok := m.Get(key)
				value := 0
				if ok {
					value = current + 1
				}
				m.Set(key, value)
				m.Unlock()
			}
		}()
	}

	wg.Wait()

	if got := m.TotalKeyAccessesCount(); got != uint64(year*3) {
		log.Fatalf("expected total key accesses to be %d, got %d", year*3, got)
	}
	if got := m.NewKeyInsertionsCount(); got != uint64(year) {
		log.Fatalf("expected new key insertions to be %d, got %d", year, got)
	}

	for key := 1; key <= year; key++ {
		value, ok := m.Get(key)
		if !ok {
			log.Fatalf("expected key %d to exist", key)
		}
		if value != 3 {
			log.Fatalf("expected key %d value to be 3, got %d", key, value)
		}
	}
	log.Println("Test is green")
}
