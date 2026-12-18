package algorithms

// 1. Given number is even or odd
func IsEven(number int) bool {
	return number%2 == 0
}

// 2. Check whether number is prime or not
func IsPrime(number int) bool {
	if number <= 1 {
		return false
	}

	for i := 2; i <= number/i; i++ {
		if number%i == 0 {
			return false
		}
	}
	return true
}
