package algorithms

import (
	"testing"
)

func TestIsEven(t *testing.T) {
	tests := []struct {
		name     string
		input    int
		expected bool
	}{
		{"even number", 10, true},
		{"odd number", 7, false},
		{"zero number", 0, true},
		{"negative even number", -10, true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := IsEven(test.input)
			if result != test.expected {
				t.Errorf("IsEven(%d) = %v; want %v", test.input, result, test.expected)
			}
		})
	}
}

func TestIsPrime(t *testing.T) {
	tests := []struct {
		name     string
		input    int
		expected bool
	}{
		{"prime number 2", 2, true},
		{"prime number 7", 7, true},
		{"prime number 13", 13, true},
		{"not prime 4", 4, false},
		{"not prime 9", 9, false},
		{"not prime 25", 25, false},
		{"zero", 0, false},
		{"one", 1, false},
		{"negative number", -7, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := IsPrime(test.input)
			if result != test.expected {
				t.Errorf("IsPrime(%d) = %v; want %v", test.input, result, test.expected)
			}
		})
	}
}
