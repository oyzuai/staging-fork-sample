package main

import "testing"

func TestHello(t *testing.T) {
	for in, want := range map[string]string{"": "Hello, world!", " Ada ": "Hello, Ada!", "\tGrace\n": "Hello, Grace!"} {
		if got := Hello(in); got != want {
			t.Errorf("Hello(%q) = %q, want %q", in, got, want)
		}
	}
}
