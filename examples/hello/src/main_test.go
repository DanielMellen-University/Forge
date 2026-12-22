package main

import "testing"

func TestGreeting(t *testing.T) {
	if got := greeting(); got != "hello from forge 0.1.0" {
		t.Fatalf("got %q", got)
	}
}
