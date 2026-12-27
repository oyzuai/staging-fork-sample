package main

import "testing"

func TestSum(t *testing.T) {
	got, err := Sum([]string{"1", "2", "39"})
	if err != nil || got != 42 {
		t.Fatalf("Sum = %d, %v; want 42", got, err)
	}
	if got, err := Sum([]string{"+40", "2"}); err != nil || got != 42 {
		t.Fatalf("Sum with a plus sign = %d, %v; want 42", got, err)
	}
	if _, err := Sum([]string{"x"}); err == nil {
		t.Fatal("Sum accepted x")
	}
}

func TestSumTrimsSpaces(t *testing.T) {
	if got, err := Sum([]string{" 40 ", "\t+2\n"}); err != nil || got != 42 {
		t.Fatalf("Sum with spaces = %d, %v; want 42", got, err)
	}
}
