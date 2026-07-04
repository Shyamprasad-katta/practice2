package main

import "testing"

func Test_add(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		a    int
		b    int
		want int
	}{
		{name: "positive numbers", a: 2, b: 10, want: 12},
		{name: "negative numbers", a: -5, b: -3, want: -8},
		{name: "mixed signs", a: 5, b: -3, want: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := add(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("add() = %v, want %v", got, tt.want)
			}
		})
	}
}
