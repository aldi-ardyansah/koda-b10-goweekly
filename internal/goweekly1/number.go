package goweekly1

import (
	"errors"
	"fmt"
)

func ProcessNum(numbers []int, callback func(int) int) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()

	if numbers == nil {
		return errors.New("No data provided")
	}

	if len(numbers) == 0 {
		panic("empty list provided")
	}

	var results []int

	for _, num := range numbers {
		results = append(results, callback(num))
	}

	fmt.Println("Hasil Transformasi:", results)

	return nil
}
