package main

import (
	"fmt"

	"github.com/iragsraghu/go-microservices-learning/services/number-service/internal/algorithms"
)

func main() {
	// Program 1: Even or Odd
	number := 10

	if algorithms.IsEven(number) {
		fmt.Println(number, "is even number")
	} else {
		fmt.Println(number, "is odd number")
	}

	// Program 2: Prime or Not prime
	primeNumber := 13

	if algorithms.IsPrime(primeNumber) {
		fmt.Println(primeNumber, "is prime number")
	} else {
		fmt.Println(primeNumber, "is not prime number")
	}
}
