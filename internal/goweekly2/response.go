package goweekly2

import (
	"fmt"
	"math/rand"
	"time"
)

func WebFetcher(url string, results chan<- string) {
	delay := time.Duration(rand.Intn(5)+1) * time.Second
	time.Sleep(delay)

	results <- fmt.Sprintf("Fetched: %s", url)
}
