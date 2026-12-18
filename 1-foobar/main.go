package main

import (
	"fmt"
	"strconv"
	"strings"
)

func isPrime(n int) bool {
	if n < 2 {
		return false
	}

	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}

	return true
}

func main() {
	var numbers [100]int

	for i := 0; i < 100; i++ {
		numbers[i] = i + 1
	}

	var result []string

	for i := 99; i >= 0; i-- {
		n := numbers[i]

		if isPrime(n) {
			continue
		}

		if n%15 == 0 {
			result = append(result, "FooBar")
		} else if n%3 == 0 {
			result = append(result, "Foo")
		} else if n%5 == 0 {
			result = append(result, "Bar")
		} else {
			result = append(result, strconv.Itoa(n))
		}
	}

	fmt.Println(strings.Join(result, ", "))
}
