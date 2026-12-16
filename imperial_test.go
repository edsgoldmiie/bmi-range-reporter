package main

import "testing"

func TestImperialConversionTable(t *testing.T) {
	cases := []struct {
		name string
		lb   float64
		in   float64
		want string
	}{
		{"normal", 130, 70, "normal"},
		{"overweight", 180, 68, "overweight"},
		{"obese", 240, 66, "obese"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input, err := NewInput(-1, -1, tc.lb, tc.in)
			if err != nil {
				t.Fatalf("NewInput returned error: %v", err)
			}
			if got := Compute(input).Label; got != tc.want {
				t.Fatalf("category = %q, want %q", got, tc.want)
			}
		})
	}
}
