package main

import (
	"bytes"
	"math"
	"strings"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 0.001
}

func TestCategoryFor(t *testing.T) {
	cases := []struct {
		name string
		bmi  float64
		want string
	}{
		{"underweight upper edge", 18.49, "underweight"},
		{"normal lower edge", 18.5, "normal"},
		{"normal upper edge", 24.99, "normal"},
		{"overweight lower edge", 25, "overweight"},
		{"overweight upper edge", 29.99, "overweight"},
		{"obese lower edge", 30, "obese"},
		{"obese high value", 42.1, "obese"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := categoryFor(tc.bmi); got != tc.want {
				t.Fatalf("categoryFor(%v) = %q, want %q", tc.bmi, got, tc.want)
			}
		})
	}
}

func TestNewInputMetric(t *testing.T) {
	input, err := NewInput(70, 175, -1, -1)
	if err != nil {
		t.Fatalf("NewInput returned error: %v", err)
	}
	if !almostEqual(input.Weight, 70) {
		t.Fatalf("Weight = %v, want 70", input.Weight)
	}
	if !almostEqual(input.Height, 1.75) {
		t.Fatalf("Height = %v, want 1.75", input.Height)
	}
	result := Compute(input)
	if !almostEqual(result.Value, 22.857) {
		t.Fatalf("BMI = %v, want about 22.857", result.Value)
	}
	if result.Label != "normal" {
		t.Fatalf("Label = %q, want normal", result.Label)
	}
}

func TestNewInputImperial(t *testing.T) {
	input, err := NewInput(-1, -1, 154, 69)
	if err != nil {
		t.Fatalf("NewInput returned error: %v", err)
	}
	if !almostEqual(input.Weight, 69.853) {
		t.Fatalf("Weight = %v, want about 69.853", input.Weight)
	}
	if !almostEqual(input.Height, 1.7526) {
		t.Fatalf("Height = %v, want about 1.7526", input.Height)
	}
}

func TestNewInputRejectsInvalidCombinations(t *testing.T) {
	cases := []struct {
		name   string
		kg, cm float64
		lb, in float64
	}{
		{"missing all values", -1, -1, -1, -1},
		{"mixed systems", 70, 175, 154, -1},
		{"metric incomplete", 70, -1, -1, -1},
		{"imperial incomplete", -1, -1, 154, -1},
		{"zero metric weight", 0, 175, -1, -1},
		{"negative imperial weight", -1, -1, -5, 69},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NewInput(tc.kg, tc.cm, tc.lb, tc.in); err == nil {
				t.Fatal("expected an error, got nil")
			}
		})
	}
}

func TestRunMetric(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--kg", "70", "--cm", "175"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run exit code = %d, want 0; stderr = %q", code, stderr.String())
	}
	if got := strings.TrimSpace(stdout.String()); got != "BMI 22.86 (normal)" {
		t.Fatalf("stdout = %q, want BMI 22.86 (normal)", got)
	}
}

func TestRunRejectsMissingHeight(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--kg", "70"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("run exit code = %d, want 2", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
}
