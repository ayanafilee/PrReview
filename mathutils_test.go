package main

import "testing"

// TestAdd checks if the Add function correctly adds two integers.
func TestAdd(t *testing.T) {
	result := Add(2, 3)
	if result != 5 {
		t.Errorf("Expected 5, got %d", result)
	}
}

// TestSubtract checks if the Subtract function correctly subtracts one integer from another.
func TestSubtract(t *testing.T) {
	result := Subtract(5, 3)
	if result != 2 {
		t.Errorf("Expected 2, got %d", result)
	}
}

// TestMultiply checks if the Multiply function correctly multiplies two integers.
func TestMultiply(t *testing.T) {
	result := Multiply(3, 4)
	if result != 12 {
		t.Errorf("Expected 12, got %d", result)
	}
}
