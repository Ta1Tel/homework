package main

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

type Result struct {
	Level   string
	Message string
}

func check(line string) (Result, bool) {
	first := strings.Index(line, "|")

	if first == -1 {
		return Result{}, false
	}

	last := strings.LastIndex(line, "|")
	return Result{Level: line[:first], Message: line[last+1:]}, true
}

func main() {
	start := time.Now()

	data, err := os.ReadFile("logs.txt")

	if err != nil {
		panic(err)
	}

	results := make(chan Result) // буфер 1000 если что был

	const ChunkSize = 1000

	var wg sync.WaitGroup

	wg.Add(1)

	go func() {
		defer wg.Done()

		n := 0

		for _, line := range strings.Split(string(data), "\n") {
			if line == "" {
				continue
			}

			if r, ok := check(line); ok {
				results <- r
			}

			n++

			if n%ChunkSize == 0 {
				results <- Result{Level: "CHUNK"}
			}
		}
		close(results)
	}()

	counts := make(map[string]int)

	total := 0

	for r := range results {
		if r.Level == "CHUNK" {
			fmt.Printf("INFO=%d WARN=%d ERROR=%d всего=%d\n",
				counts["INFO"], counts["WARN"], counts["ERROR"], total)
			continue
		}
		counts[r.Level]++
		total++
	}

	wg.Wait()

	fmt.Printf("ИТОГ: INFO=%d WARN=%d ERROR=%d всего=%d Ошибок=%.2f%%\n",
		counts["INFO"], counts["WARN"], counts["ERROR"], total,
		float64(counts["ERROR"])/float64(total)*100)
	fmt.Printf("Время: %v\n", time.Since(start))
}
